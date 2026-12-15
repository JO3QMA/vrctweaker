package launcher

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"regexp"
	"strings"
)

const launchURLPrefix = "vrchat://launch?id="
const webLaunchHostPath = "vrchat.com/home/launch"

// Instance type constants (GUI values).
const (
	InstanceTypePublic      = "public"
	InstanceTypeFriendsPlus = "friendsPlus"
	InstanceTypeFriends     = "friends"
	InstanceTypeInvitePlus  = "invitePlus"
	InstanceTypeInvite      = "invite"
	InstanceTypeGroup       = "group"
)

// Region codes for ~region(...). Empty string = omit (auto).
const (
	RegionJapan  = "jp"
	RegionUSEast = "use" // legacy VRChat code; equivalent to us in many builds
	RegionUSWest = "usw"
	RegionEU     = "eu"
)

// GroupAccessType when InstanceType is group.
const (
	GroupAccessMembers = "members"
	GroupAccessPublic  = "public"
	GroupAccessPlus    = "plus"
)

var (
	worldIDPattern = regexp.MustCompile(`^wrld_[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	userIDPattern  = regexp.MustCompile(`^usr_[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	groupIDPattern = regexp.MustCompile(`^grp_[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

// LaunchJoinFields is the parsed join-world subset of LaunchArgsParsed.
type LaunchJoinFields struct {
	JoinWorldID     string `json:"joinWorldId"`
	InstanceID      string `json:"instanceId"`
	InstanceType    string `json:"instanceType"`
	InstanceRegion  string `json:"instanceRegion"`
	InstanceOwnerID string `json:"instanceOwnerId"`
	GroupAccessType string `json:"groupAccessType"`
}

// ValidateLaunchJoinFields returns an error when join-world settings are inconsistent.
func ValidateLaunchJoinFields(p *LaunchArgsParsed) error {
	if p == nil {
		return nil
	}
	world := strings.TrimSpace(p.JoinWorldID)
	if world == "" {
		return nil
	}
	if !worldIDPattern.MatchString(world) {
		return errors.New("invalid world id")
	}
	instType := strings.TrimSpace(p.InstanceType)
	if instType == "" {
		instType = InstanceTypePublic
	}
	owner := strings.TrimSpace(p.InstanceOwnerID)
	switch instType {
	case InstanceTypePublic:
		return nil
	case InstanceTypeGroup:
		if !groupIDPattern.MatchString(owner) {
			return errors.New("invalid group id")
		}
		access := strings.TrimSpace(p.GroupAccessType)
		if access == "" {
			access = GroupAccessMembers
		}
		switch access {
		case GroupAccessMembers, GroupAccessPublic, GroupAccessPlus:
			return nil
		default:
			return errors.New("invalid group access type")
		}
	default:
		if !userIDPattern.MatchString(owner) {
			return errors.New("invalid owner user id")
		}
		return nil
	}
}

func generateInstanceShortName() (string, error) {
	// VRChat often uses numeric public instance names; five digits match common keys in logs.
	n, err := rand.Int(rand.Reader, big.NewInt(90000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d", n.Int64()+10000), nil
}

// BuildLaunchJoinID builds the `id` parameter for vrchat://launch (wrld:instance~tags).
func BuildLaunchJoinID(p *LaunchArgsParsed) (string, error) {
	if p == nil {
		return "", nil
	}
	world := strings.TrimSpace(p.JoinWorldID)
	if world == "" {
		return "", nil
	}
	if err := ValidateLaunchJoinFields(p); err != nil {
		return "", err
	}
	instanceID := strings.TrimSpace(p.InstanceID)
	if instanceID == "" {
		var err error
		instanceID, err = generateInstanceShortName()
		if err != nil {
			return "", err
		}
	}
	instType := strings.TrimSpace(p.InstanceType)
	if instType == "" {
		instType = InstanceTypePublic
	}
	owner := strings.TrimSpace(p.InstanceOwnerID)

	var tags []string
	switch instType {
	case InstanceTypeFriendsPlus:
		tags = append(tags, "hidden("+owner+")")
	case InstanceTypeFriends:
		tags = append(tags, "friends("+owner+")")
	case InstanceTypeInvite:
		tags = append(tags, "private("+owner+")")
	case InstanceTypeInvitePlus:
		tags = append(tags, "private("+owner+")", "canRequestInvite")
	case InstanceTypeGroup:
		tags = append(tags, "group("+owner+")")
		switch strings.TrimSpace(p.GroupAccessType) {
		case GroupAccessPublic:
			tags = append(tags, "groupAccessType(public)")
		case GroupAccessPlus:
			tags = append(tags, "groupAccessType(plus)")
		}
	}

	region := strings.TrimSpace(p.InstanceRegion)
	if region != "" {
		tags = append(tags, "region("+region+")")
	}

	loc := world + ":" + instanceID
	if len(tags) > 0 {
		loc += "~" + strings.Join(tags, "~")
	}
	return loc, nil
}

func buildLaunchURLArgFromID(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return ""
	}
	return launchURLPrefix + id
}

// ParseLaunchJoinLocation parses a wrld:instance~tags location string.
func ParseLaunchJoinLocation(location string) (LaunchJoinFields, error) {
	var out LaunchJoinFields
	loc := strings.TrimSpace(location)
	if loc == "" {
		return out, errors.New("empty location")
	}
	if !strings.HasPrefix(loc, "wrld_") {
		return out, errors.New("not a world location")
	}
	colon := strings.Index(loc, ":")
	if colon <= 0 {
		return out, errors.New("missing instance")
	}
	out.JoinWorldID = loc[:colon]
	rest := strings.TrimSpace(loc[colon+1:])
	if rest == "" {
		return out, errors.New("missing instance id")
	}
	tilde := strings.Index(rest, "~")
	var short string
	var segmentPart string
	if tilde < 0 {
		short = rest
	} else {
		short = strings.TrimSpace(rest[:tilde])
		segmentPart = rest[tilde+1:]
	}
	if short == "" {
		return out, errors.New("empty instance short name")
	}
	out.InstanceID = short
	out.InstanceType = InstanceTypePublic

	segments := []string{}
	if segmentPart != "" {
		segments = strings.Split(segmentPart, "~")
	}
	hasPrivate := false
	hasCanRequest := false
	for _, seg := range segments {
		lower := strings.TrimSpace(strings.ToLower(seg))
		if lower == "" {
			continue
		}
		if strings.HasPrefix(lower, "region(") && strings.HasSuffix(lower, ")") {
			out.InstanceRegion = strings.TrimSpace(lower[len("region(") : len(lower)-1])
			continue
		}
		if lower == "canrequestinvite" || strings.HasPrefix(lower, "canrequestinvite(") {
			hasCanRequest = true
			continue
		}
		if strings.HasPrefix(lower, "hidden(") {
			out.InstanceType = InstanceTypeFriendsPlus
			out.InstanceOwnerID = extractParenContent(seg)
			continue
		}
		if strings.HasPrefix(lower, "friends(") {
			out.InstanceType = InstanceTypeFriends
			out.InstanceOwnerID = extractParenContent(seg)
			continue
		}
		if strings.HasPrefix(lower, "private(") {
			hasPrivate = true
			out.InstanceType = InstanceTypeInvite
			out.InstanceOwnerID = extractParenContent(seg)
			continue
		}
		if lower == "grp" || strings.HasPrefix(lower, "group(") {
			out.InstanceType = InstanceTypeGroup
			if strings.HasPrefix(lower, "group(") {
				out.InstanceOwnerID = extractParenContent(seg)
			}
			continue
		}
		if strings.HasPrefix(lower, "groupaccesstype(") {
			access := strings.TrimSpace(extractParenContent(seg))
			switch access {
			case "public":
				out.GroupAccessType = GroupAccessPublic
			case "plus":
				out.GroupAccessType = GroupAccessPlus
			default:
				out.GroupAccessType = GroupAccessMembers
			}
		}
	}
	if hasCanRequest && hasPrivate {
		out.InstanceType = InstanceTypeInvitePlus
	}
	if out.InstanceType == InstanceTypeGroup && out.GroupAccessType == "" {
		out.GroupAccessType = GroupAccessMembers
	}
	if out.InstanceRegion == "us" {
		out.InstanceRegion = RegionUSEast
	}
	return out, nil
}

func extractParenContent(seg string) string {
	start := strings.Index(seg, "(")
	end := strings.LastIndex(seg, ")")
	if start < 0 || end <= start {
		return ""
	}
	return strings.TrimSpace(seg[start+1 : end])
}

// ParseLaunchJoinInput accepts a location id, vrchat://launch URL, or website launch URL.
func ParseLaunchJoinInput(raw string) (LaunchJoinFields, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return LaunchJoinFields{}, errors.New("empty input")
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "vrchat://launch") {
		idx := strings.Index(lower, "id=")
		if idx < 0 {
			return LaunchJoinFields{}, errors.New("missing id")
		}
		id := strings.TrimSpace(s[idx+3:])
		return ParseLaunchJoinLocation(id)
	}
	if strings.Contains(lower, webLaunchHostPath) {
		u, err := url.Parse(s)
		if err != nil {
			return LaunchJoinFields{}, err
		}
		world := u.Query().Get("worldId")
		inst := u.Query().Get("instanceId")
		if world == "" || inst == "" {
			return LaunchJoinFields{}, errors.New("missing query params")
		}
		return ParseLaunchJoinLocation(world + ":" + inst)
	}
	return ParseLaunchJoinLocation(s)
}

func applyLaunchJoinFields(p *LaunchArgsParsed, f LaunchJoinFields) {
	p.JoinWorldID = f.JoinWorldID
	p.InstanceID = f.InstanceID
	p.InstanceType = f.InstanceType
	p.InstanceRegion = f.InstanceRegion
	p.InstanceOwnerID = f.InstanceOwnerID
	p.GroupAccessType = f.GroupAccessType
}

func tryParseLaunchURLToken(tok string, p *LaunchArgsParsed) bool {
	t := strings.TrimSpace(tok)
	if !strings.HasPrefix(strings.ToLower(t), "vrchat://launch") {
		return false
	}
	f, err := ParseLaunchJoinInput(t)
	if err != nil {
		return false
	}
	applyLaunchJoinFields(p, f)
	return true
}
