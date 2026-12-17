package launcher

import (
	"strings"
	"testing"
)

func TestBuildLaunchJoinID_PublicWithRegion(t *testing.T) {
	p := &LaunchArgsParsed{
		JoinWorldID:        "wrld_48cf80e6-15dd-4c17-8667-c5dc01baa5cb",
		InstanceID:         "88577",
		InstanceType:       InstanceTypePublic,
		InstanceRegion:     RegionJapan,
		InstanceOwnerID:    "",
		GroupAccessType:    "",
		Profile:            -1,
		ProcessPriority:    PriorityOmit,
		MainThreadPriority: PriorityOmit,
	}
	got, err := BuildLaunchJoinID(p)
	if err != nil {
		t.Fatal(err)
	}
	want := "wrld_48cf80e6-15dd-4c17-8667-c5dc01baa5cb:88577~region(jp)"
	if got != want {
		t.Fatalf("BuildLaunchJoinID() = %q, want %q", got, want)
	}
}

const testWorldID = "wrld_48cf80e6-15dd-4c17-8667-c5dc01baa5cb"

func TestBuildLaunchJoinID_FriendsPlus(t *testing.T) {
	p := &LaunchArgsParsed{
		JoinWorldID:        testWorldID,
		InstanceID:         "100",
		InstanceType:       InstanceTypeFriendsPlus,
		InstanceOwnerID:    "usr_11111111-1111-4111-8111-111111111111",
		ProcessPriority:    PriorityOmit,
		MainThreadPriority: PriorityOmit,
		Profile:            -1,
	}
	got, err := BuildLaunchJoinID(p)
	if err != nil {
		t.Fatal(err)
	}
	want := testWorldID + ":100~hidden(usr_11111111-1111-4111-8111-111111111111)"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestBuildLaunchJoinID_InvitePlus(t *testing.T) {
	p := &LaunchArgsParsed{
		JoinWorldID:        testWorldID,
		InstanceID:         "64190",
		InstanceType:       InstanceTypeInvitePlus,
		InstanceOwnerID:    "usr_11111111-1111-4111-8111-111111111111",
		ProcessPriority:    PriorityOmit,
		MainThreadPriority: PriorityOmit,
		Profile:            -1,
	}
	got, err := BuildLaunchJoinID(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "~private(") || !strings.Contains(got, "~canRequestInvite") {
		t.Fatalf("invite+ tags missing in %q", got)
	}
}

func TestBuildLaunchJoinID_GroupPublic(t *testing.T) {
	p := &LaunchArgsParsed{
		JoinWorldID:        testWorldID,
		InstanceID:         "mosco1",
		InstanceType:       InstanceTypeGroup,
		InstanceOwnerID:    "grp_22222222-2222-4222-8222-222222222222",
		GroupAccessType:    GroupAccessPublic,
		ProcessPriority:    PriorityOmit,
		MainThreadPriority: PriorityOmit,
		Profile:            -1,
	}
	got, err := BuildLaunchJoinID(p)
	if err != nil {
		t.Fatal(err)
	}
	want := testWorldID + ":mosco1~group(grp_22222222-2222-4222-8222-222222222222)~groupAccessType(public)"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestBuildLaunchJoinID_EmptyInstanceID_Generates(t *testing.T) {
	p := &LaunchArgsParsed{
		JoinWorldID:        testWorldID,
		InstanceID:         "",
		InstanceType:       InstanceTypePublic,
		ProcessPriority:    PriorityOmit,
		MainThreadPriority: PriorityOmit,
		Profile:            -1,
	}
	got, err := BuildLaunchJoinID(p)
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.SplitN(got, ":", 2)
	if len(parts) != 2 || parts[0] != testWorldID || parts[1] == "" {
		t.Fatalf("unexpected id %q", got)
	}
}

func TestParseLaunchJoinLocation_RoundTrip(t *testing.T) {
	cases := []string{
		"wrld_48cf80e6-15dd-4c17-8667-c5dc01baa5cb:88577~region(jp)",
		testWorldID + ":100~hidden(usr_11111111-1111-4111-8111-111111111111)",
		testWorldID + ":64190~private(usr_11111111-1111-4111-8111-111111111111)~canRequestInvite",
		testWorldID + ":100~group(grp_22222222-2222-4222-8222-222222222222)~groupAccessType(plus)",
	}
	for _, loc := range cases {
		f, err := ParseLaunchJoinLocation(loc)
		if err != nil {
			t.Fatalf("ParseLaunchJoinLocation(%q): %v", loc, err)
		}
		p := &LaunchArgsParsed{
			JoinWorldID:        f.JoinWorldID,
			InstanceID:         f.InstanceID,
			InstanceType:       f.InstanceType,
			InstanceRegion:     f.InstanceRegion,
			InstanceOwnerID:    f.InstanceOwnerID,
			GroupAccessType:    f.GroupAccessType,
			Profile:            -1,
			ProcessPriority:    PriorityOmit,
			MainThreadPriority: PriorityOmit,
		}
		got, err := BuildLaunchJoinID(p)
		if err != nil {
			t.Fatalf("BuildLaunchJoinID: %v", err)
		}
		if got != loc {
			t.Fatalf("round trip: got %q want %q", got, loc)
		}
	}
}

func TestParseLaunchJoinInput_URLSchemes(t *testing.T) {
	loc := testWorldID + ":100~hidden(usr_11111111-1111-4111-8111-111111111111)~region(jp)"
	vrchatURL := "vrchat://launch?id=" + loc
	webURL := "https://vrchat.com/home/launch?worldId=" + testWorldID + "&instanceId=100%7Ehidden%28usr_11111111-1111-4111-8111-111111111111%29%7Eregion%28jp%29"

	for _, raw := range []string{vrchatURL, webURL, loc} {
		f, err := ParseLaunchJoinInput(raw)
		if err != nil {
			t.Fatalf("ParseLaunchJoinInput(%q): %v", raw, err)
		}
		if f.JoinWorldID != testWorldID || f.InstanceType != InstanceTypeFriendsPlus {
			t.Fatalf("unexpected fields for %q: %+v", raw, f)
		}
	}
}

func TestMergeLaunchArgsForGUI_IncludesLaunchURLAtEnd(t *testing.T) {
	p := &LaunchArgsParsed{
		NoVR:               true,
		JoinWorldID:        testWorldID,
		InstanceID:         "1",
		InstanceType:       InstanceTypePublic,
		ProcessPriority:    PriorityOmit,
		MainThreadPriority: PriorityOmit,
		Profile:            -1,
	}
	got := MergeLaunchArgsForGUI(p)
	if !strings.HasPrefix(got, "-no-vr") {
		t.Fatalf("expected -no-vr first, got %q", got)
	}
	if !strings.HasSuffix(got, "vrchat://launch?id="+testWorldID+":1") {
		t.Fatalf("expected launch url suffix, got %q", got)
	}
}

func TestParseLaunchArgsForGUI_ExtractsLaunchURL(t *testing.T) {
	args := "-no-vr vrchat://launch?id=" + testWorldID + ":88577~region(jp)"
	p := ParseLaunchArgsForGUI(args)
	if !p.NoVR {
		t.Fatal("expected noVr")
	}
	if p.JoinWorldID != testWorldID || p.InstanceID != "88577" || p.InstanceRegion != RegionJapan {
		t.Fatalf("join fields: %+v", p)
	}
	if strings.Contains(p.Custom, "vrchat://") {
		t.Fatalf("launch url should not be in custom: %q", p.Custom)
	}
}

func TestValidateLaunchJoinFields(t *testing.T) {
	if err := ValidateLaunchJoinFields(&LaunchArgsParsed{JoinWorldID: "bad"}); err == nil {
		t.Fatal("expected world id error")
	}
	if err := ValidateLaunchJoinFields(&LaunchArgsParsed{
		JoinWorldID:     "wrld_11111111-1111-4111-8111-111111111111",
		InstanceType:    InstanceTypeFriends,
		InstanceOwnerID: "",
	}); err == nil {
		t.Fatal("expected owner required")
	}
	if err := ValidateLaunchJoinFields(&LaunchArgsParsed{
		JoinWorldID:  "wrld_11111111-1111-4111-8111-111111111111",
		InstanceType: "friendsPluss",
	}); err == nil {
		t.Fatal("expected invalid instance type")
	}
}

func TestParseLaunchJoinInput_RejectsNonVRChatHTTPS(t *testing.T) {
	_, err := ParseLaunchJoinInput("https://evil.example.com/vrchat.com/home/launch?worldId=x&instanceId=y")
	if err == nil {
		t.Fatal("expected error for hostile host")
	}
}

func TestParseLaunchJoinInput_VRChatSchemeQueryOrder(t *testing.T) {
	loc := testWorldID + ":100~hidden(usr_11111111-1111-4111-8111-111111111111)"
	raw := "vrchat://launch?foo=bar&id=" + loc
	f, err := ParseLaunchJoinInput(raw)
	if err != nil {
		t.Fatal(err)
	}
	if f.JoinWorldID != testWorldID || f.InstanceType != InstanceTypeFriendsPlus {
		t.Fatalf("got %+v", f)
	}
}

func TestParseLaunchJoinLocation_InvalidWorldAndInstance(t *testing.T) {
	if _, err := ParseLaunchJoinLocation("wrld_not-a-uuid:100"); err == nil {
		t.Fatal("expected invalid world id")
	}
	if _, err := ParseLaunchJoinLocation(testWorldID + ":1:2"); err == nil {
		t.Fatal("expected invalid instance short name")
	}
}

func TestValidateLaunchJoinFields_InvalidRegion(t *testing.T) {
	err := ValidateLaunchJoinFields(&LaunchArgsParsed{
		JoinWorldID:    testWorldID,
		InstanceType:   InstanceTypePublic,
		InstanceRegion: "evil",
	})
	if err == nil {
		t.Fatal("expected invalid region")
	}
}

func TestParseLaunchJoinLocation_InvalidOwnerTagErrors(t *testing.T) {
	if _, err := ParseLaunchJoinLocation(testWorldID + ":100~hidden(hello)"); err == nil {
		t.Fatal("expected invalid owner user id")
	}
	if _, err := ParseLaunchJoinLocation(testWorldID + ":100~group(not_a_grp)"); err == nil {
		t.Fatal("expected invalid group id")
	}
}

func TestParseLaunchJoinLocation_GroupAccessTypeCaseInsensitive(t *testing.T) {
	loc := testWorldID + ":100~group(grp_22222222-2222-4222-8222-222222222222)~groupAccessType(PUBLIC)"
	f, err := ParseLaunchJoinLocation(loc)
	if err != nil {
		t.Fatal(err)
	}
	if f.GroupAccessType != GroupAccessPublic {
		t.Fatalf("got %+v", f)
	}
}

func TestParseLaunchJoinLocation_GroupRequiresValidGrp(t *testing.T) {
	f, err := ParseLaunchJoinLocation(testWorldID + ":100~grp")
	if err != nil {
		t.Fatal(err)
	}
	if f.InstanceType == InstanceTypeGroup {
		t.Fatalf("expected not group without id, got %+v", f)
	}
}

func TestParseLaunchArgsForGUI_MalformedLaunchURLStaysCustom(t *testing.T) {
	tok := "vrchat://launch?id=wrld_bad"
	p := ParseLaunchArgsForGUI(tok)
	if p.JoinWorldID != "" {
		t.Fatalf("expected join unset, got %+v", p)
	}
	if !strings.Contains(p.Custom, "vrchat://") {
		t.Fatalf("expected token in custom: %q", p.Custom)
	}
}
