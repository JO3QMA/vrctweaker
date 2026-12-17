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
	worldIDPattern    = regexp.MustCompile(`^wrld_[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	userIDPattern     = regexp.MustCompile(`^usr_[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	groupIDPattern    = regexp.MustCompile(`^grp_[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	instanceIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

	validInstanceRegions = map[string]bool{
		RegionJapan:  true,
		RegionUSEast: true,
		RegionUSWest: true,
		RegionEU:     true,
	}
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
	instanceID := strings.TrimSpace(p.InstanceID)
	if instanceID != "" && !instanceIDPattern.MatchString(instanceID) {
		return errors.New("invalid instance id")
	}
	region := strings.TrimSpace(p.InstanceRegion)
	if region != "" && !validInstanceRegions[region] {
		return errors.New("invalid instance region")
	}
	owner := strings.TrimSpace(p.InstanceOwnerID)
	switch instType {
	case InstanceTypePublic:
		return nil
	case InstanceTypeFriendsPlus, InstanceTypeFriends, InstanceTypeInvitePlus, InstanceTypeInvite:
		if !userIDPattern.MatchString(owner) {
			return errors.New("invalid owner user id")
		}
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
		return errors.New("invalid instance type")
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
	if instanceID != "" && !instanceIDPattern.MatchString(instanceID) {
		return "", errors.New("invalid instance id")
	}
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
	world := loc[:colon]
	if !worldIDPattern.MatchString(world) {
		return out, errors.New("invalid world id")
	}
	out.JoinWorldID = world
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
	if !instanceIDPattern.MatchString(short) {
		return out, errors.New("invalid instance short name")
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
			r := strings.TrimSpace(lower[len("region(") : len(lower)-1])
			if r == "us" {
				r = RegionUSEast
			}
			if validInstanceRegions[r] {
				out.InstanceRegion = r
			}
			continue
		}
		if lower == "canrequestinvite" || strings.HasPrefix(lower, "canrequestinvite(") {
			hasCanRequest = true
			continue
		}
		if strings.HasPrefix(lower, "hidden(") {
			owner := extractParenContent(seg)
			if !userIDPattern.MatchString(owner) {
				return out, errors.New("invalid owner user id")
			}
			out.InstanceType = InstanceTypeFriendsPlus
			out.InstanceOwnerID = owner
			continue
		}
		if strings.HasPrefix(lower, "friends(") {
			owner := extractParenContent(seg)
			if !userIDPattern.MatchString(owner) {
				return out, errors.New("invalid owner user id")
			}
			out.InstanceType = InstanceTypeFriends
			out.InstanceOwnerID = owner
			continue
		}
		if strings.HasPrefix(lower, "private(") {
			hasPrivate = true
			owner := extractParenContent(seg)
			if !userIDPattern.MatchString(owner) {
				return out, errors.New("invalid owner user id")
			}
			out.InstanceType = InstanceTypeInvite
			out.InstanceOwnerID = owner
			continue
		}
		if strings.HasPrefix(lower, "group(") {
			owner := extractParenContent(seg)
			if !groupIDPattern.MatchString(owner) {
				return out, errors.New("invalid group id")
			}
			out.InstanceType = InstanceTypeGroup
			out.InstanceOwnerID = owner
			continue
		}
		if strings.HasPrefix(lower, "groupaccesstype(") && out.InstanceType == InstanceTypeGroup {
			access := strings.TrimSpace(strings.ToLower(extractParenContent(seg)))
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
	if out.InstanceType != InstanceTypeGroup {
		out.GroupAccessType = ""
	} else if out.GroupAccessType == "" {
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
		u, err := url.Parse(s)
		if err != nil {
			return LaunchJoinFields{}, err
		}
		if !strings.EqualFold(u.Scheme, "vrchat") || !strings.EqualFold(u.Host, "launch") {
			return LaunchJoinFields{}, errors.New("unrecognized launch url")
		}
		id := strings.TrimSpace(u.Query().Get("id"))
		if id == "" {
			return LaunchJoinFields{}, errors.New("missing id")
		}
		return ParseLaunchJoinLocation(id)
	}
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		u, err := url.Parse(s)
		if err != nil {
			return LaunchJoinFields{}, err
		}
		if strings.EqualFold(u.Host, "vrchat.com") && strings.HasPrefix(u.Path, "/home/launch") {
			world := u.Query().Get("worldId")
			inst := u.Query().Get("instanceId")
			if world == "" || inst == "" {
				return LaunchJoinFields{}, errors.New("missing query params")
			}
			return ParseLaunchJoinLocation(world + ":" + inst)
		}
		return LaunchJoinFields{}, errors.New("unrecognized launch url")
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

// IsUnparsedLaunchURLToken reports vrchat://launch tokens that were not extracted to join-world fields.
func IsUnparsedLaunchURLToken(tok string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(tok)), "vrchat://launch")
}

func tryParseLaunchURLToken(tok string, p *LaunchArgsParsed) bool {
	t := strings.TrimSpace(tok)
	if !strings.HasPrefix(strings.ToLower(t), "vrchat://launch") {
		return false
	}
	f, err := ParseLaunchJoinInput(t)
	if err != nil {
		// Malformed launch URLs stay in custom args instead of failing the whole parse.
		return false
	}
	applyLaunchJoinFields(p, f)
	return true
}
