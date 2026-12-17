package launcher

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseLaunchArgsForGUI(t *testing.T) {
	tests := []struct {
		name       string
		args       string
		wantNoVR   bool
		wantScreen string
		wantCustom string
	}{
		{
			name:       "empty",
			args:       "",
			wantNoVR:   false,
			wantScreen: "",
			wantCustom: "",
		},
		{
			name:       "no-vr parsed as NoVR",
			args:       "-no-vr",
			wantNoVR:   true,
			wantScreen: "",
			wantCustom: "",
		},
		{
			name:       "clear-cache goes to custom",
			args:       "--clear-cache",
			wantNoVR:   false,
			wantScreen: "",
			wantCustom: "--clear-cache",
		},
		{
			name:       "fullscreen on",
			args:       "-screen-fullscreen 1",
			wantNoVR:   false,
			wantScreen: ScreenModeFullscreen,
			wantCustom: "",
		},
		{
			name:       "fullscreen off",
			args:       "-screen-fullscreen 0",
			wantNoVR:   false,
			wantScreen: "",
			wantCustom: "",
		},
		{
			name:       "custom only",
			args:       "-batchmode",
			wantNoVR:   false,
			wantScreen: "",
			wantCustom: "-batchmode",
		},
		{
			name:       "nographics goes to custom",
			args:       "-batchmode -nographics",
			wantNoVR:   false,
			wantScreen: "",
			wantCustom: "-batchmode -nographics",
		},
		{
			name:       "mixed no-vr screen and custom",
			args:       "--no-vr -screen-fullscreen 1 -batchmode",
			wantNoVR:   true,
			wantScreen: ScreenModeFullscreen,
			wantCustom: "-batchmode",
		},
		{
			name:       "windowed",
			args:       "-windowed",
			wantNoVR:   false,
			wantScreen: ScreenModeWindowed,
			wantCustom: "",
		},
		{
			name:       "popupwindow",
			args:       "-popupwindow",
			wantNoVR:   false,
			wantScreen: ScreenModePopupWindow,
			wantCustom: "",
		},
		{
			name:       "adapter goes to custom",
			args:       "-adapter 0",
			wantNoVR:   false,
			wantScreen: "",
			wantCustom: "-adapter 0",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseLaunchArgsForGUI(tt.args)
			if got.NoVR != tt.wantNoVR {
				t.Errorf("ParseLaunchArgsForGUI().NoVR = %v, want %v", got.NoVR, tt.wantNoVR)
			}
			if got.ScreenMode != tt.wantScreen {
				t.Errorf("ParseLaunchArgsForGUI().ScreenMode = %q, want %q", got.ScreenMode, tt.wantScreen)
			}
			if got.Custom != tt.wantCustom {
				t.Errorf("ParseLaunchArgsForGUI().Custom = %q, want %q", got.Custom, tt.wantCustom)
			}
		})
	}
}

func TestMergeLaunchArgsForGUI(t *testing.T) {
	tests := []struct {
		name string
		p    *LaunchArgsParsed
		want string
	}{
		{
			name: "empty",
			p:    &LaunchArgsParsed{Profile: -1, ProcessPriority: PriorityOmit, MainThreadPriority: PriorityOmit},
			want: "",
		},
		{
			name: "no-vr only",
			p:    &LaunchArgsParsed{NoVR: true, Profile: -1, ProcessPriority: PriorityOmit, MainThreadPriority: PriorityOmit},
			want: "-no-vr",
		},
		{
			name: "fullscreen on only",
			p:    &LaunchArgsParsed{ScreenMode: ScreenModeFullscreen, Profile: -1, ProcessPriority: PriorityOmit, MainThreadPriority: PriorityOmit},
			want: "-screen-fullscreen 1",
		},
		{
			name: "fullscreen off",
			p:    &LaunchArgsParsed{ScreenMode: "", Profile: -1, ProcessPriority: PriorityOmit, MainThreadPriority: PriorityOmit},
			want: "",
		},
		{
			name: "custom only",
			p:    &LaunchArgsParsed{Custom: "-batchmode", Profile: -1, ProcessPriority: PriorityOmit, MainThreadPriority: PriorityOmit},
			want: "-batchmode",
		},
		{
			name: "all combined",
			p:    &LaunchArgsParsed{ScreenMode: ScreenModeFullscreen, Custom: "-log", Profile: -1, ProcessPriority: PriorityOmit, MainThreadPriority: PriorityOmit},
			want: "-screen-fullscreen 1 -log",
		},
		{
			name: "nil safe",
			p:    nil,
			want: "",
		},
		{
			name: "detailed options",
			p: &LaunchArgsParsed{
				ScreenMode:  ScreenModePopupWindow,
				ScreenWidth: 1280, ScreenHeight: 720, FPS: 72,
				ProcessPriority: 2, Profile: -1, MainThreadPriority: PriorityOmit,
			},
			want: "-popupwindow -screen-width 1280 -screen-height 720 --fps=72 --process-priority=2",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MergeLaunchArgsForGUI(tt.p)
			if got != tt.want {
				t.Errorf("MergeLaunchArgsForGUI() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseLaunchArgsForGUI_Detailed(t *testing.T) {
	in := "-vr -fpfc -popupwindow -screen-width 1280 -screen-height 720 --fps=72 -safe -nosplash -noaudio --skip-registry-install -force-d3d11 -log --process-priority=2 -adapter 1"
	got := ParseLaunchArgsForGUI(in)
	if got.ScreenMode != ScreenModePopupWindow || got.ScreenWidth != 1280 || got.ScreenHeight != 720 ||
		got.FPS != 72 || !got.SkipRegistry || got.ProcessPriority != 2 {
		t.Errorf("ParseLaunchArgsForGUI(detailed) = %+v, want PopupWindow/ScreenWidth=1280/ScreenHeight=720/FPS=72/SkipRegistry/ProcessPriority=2", got)
	}
	// Removed options (vr, fpfc, safe, nosplash, noaudio, log, adapter, force-d3d11) go to Custom
	if got.Custom != "-vr -fpfc -safe -nosplash -noaudio -force-d3d11 -log -adapter 1" {
		t.Errorf("ParseLaunchArgsForGUI(detailed).Custom = %q, want removed args in Custom", got.Custom)
	}
}

func TestParseLaunchArgsForGUI_NewOptions(t *testing.T) {
	in := "--profile=1 --enable-debug-gui --enable-sdk-log-levels --enable-udon-debug-logging --midi=MyDevice --watch-worlds --watch-avatars --ignore-trackers=a,b --disable-hw-video-decoding --disable-amd-stutter-workaround --osc=9000:127.0.0.1:9001 --affinity=FF -monitor 2 --main-thread-priority=1 --enforce-world-server-checks"
	got := ParseLaunchArgsForGUI(in)
	if got.Profile != 1 || !got.EnableDebugGui || !got.EnableSDKLogLevels || !got.EnableUdonDebugLogging ||
		got.Midi != "MyDevice" || !got.WatchWorlds || !got.WatchAvatars || got.IgnoreTrackers != "a,b" ||
		got.VideoDecoding != VideoDecodingSoftware || !got.DisableAMDStutterWorkaround ||
		got.OSC != "9000:127.0.0.1:9001" || got.Affinity != "FF" || got.Monitor != 2 ||
		got.MainThreadPriority != 1 || !got.EnforceWorldServerChecks {
		t.Errorf("ParseLaunchArgsForGUI(new options) = %+v", got)
	}
}

func TestParseLaunchArgsForGUI_ProcessPriorityRange(t *testing.T) {
	for _, tt := range []struct {
		in   string
		want int
	}{
		{"--process-priority=-2", -2},
		{"--process-priority=-1", -1},
		{"--process-priority=0", 0},
		{"--process-priority=1", 1},
		{"--process-priority=2", 2},
	} {
		got := ParseLaunchArgsForGUI(tt.in)
		if got.ProcessPriority != tt.want {
			t.Errorf("ParseLaunchArgsForGUI(%q).ProcessPriority = %d, want %d", tt.in, got.ProcessPriority, tt.want)
		}
	}
}

func TestMergeLaunchArgsForGUI_NewOptions(t *testing.T) {
	p := &LaunchArgsParsed{
		Profile:                     1,
		EnableDebugGui:              true,
		EnableSDKLogLevels:          true,
		EnableUdonDebugLogging:      true,
		Midi:                        "MyDevice",
		WatchWorlds:                 true,
		WatchAvatars:                true,
		IgnoreTrackers:              "a,b",
		VideoDecoding:               VideoDecodingHardware,
		DisableAMDStutterWorkaround: true,
		OSC:                         "9000:127.0.0.1:9001",
		Affinity:                    "FF",
		Monitor:                     2,
		MainThreadPriority:          1,
		EnforceWorldServerChecks:    true,
		ProcessPriority:             PriorityOmit,
	}
	got := MergeLaunchArgsForGUI(p)
	// Order follows MergeLaunchArgsForGUI output sequence
	want := "-monitor 2 --profile=1 --enable-debug-gui --enable-sdk-log-levels --enable-udon-debug-logging --midi=MyDevice --watch-worlds --watch-avatars --ignore-trackers=a,b --enable-hw-video-decoding --disable-amd-stutter-workaround --osc=9000:127.0.0.1:9001 --affinity=FF --main-thread-priority=1 --enforce-world-server-checks"
	if got != want {
		t.Errorf("MergeLaunchArgsForGUI() = %q, want %q", got, want)
	}
}

func TestParseMergeRoundtrip(t *testing.T) {
	tests := []struct {
		name string
		in   string
	}{
		{"empty", ""},
		{"fullscreen", "-screen-fullscreen 1"},
		{"with custom", "-screen-fullscreen 1 -batchmode -custom value"},
		{"detailed", "-popupwindow -screen-width 1280 -screen-height 720 --fps=72"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed := ParseLaunchArgsForGUI(tt.in)
			merged := MergeLaunchArgsForGUI(parsed)
			reparsed := ParseLaunchArgsForGUI(merged)
			if !reflect.DeepEqual(parsed, reparsed) {
				t.Errorf("roundtrip mismatch: in=%q -> merged=%q, parsed=%+v reparsed=%+v",
					tt.in, merged, parsed, reparsed)
			}
		})
	}
}

func TestOmitLaunchURLTokensFromCustom_PreservesQuotes(t *testing.T) {
	custom := `-batchmode vrchat://launch?id=wrld_bad --name "two words"`
	got := omitLaunchURLTokensFromCustom(custom)
	if strings.Contains(got, "wrld_bad") {
		t.Fatalf("launch url should be removed: %q", got)
	}
	if !strings.Contains(got, `"two words"`) {
		t.Fatalf("quoted custom arg should be preserved: %q", got)
	}
}

func TestMergeLaunchArgsForGUI_OmitsDuplicateLaunchURLInCustom(t *testing.T) {
	p := &LaunchArgsParsed{
		JoinWorldID:  "wrld_11111111-1111-4111-8111-111111111111",
		InstanceType: InstanceTypePublic,
		InstanceID:   "100",
		Custom:       "vrchat://launch?id=wrld_bad",
	}
	got := MergeLaunchArgsForGUI(p)
	if strings.Contains(got, "wrld_bad") {
		t.Fatalf("malformed custom launch url should be omitted: %q", got)
	}
	if !strings.Contains(got, "vrchat://launch?id=wrld_11111111") {
		t.Fatalf("expected built launch url: %q", got)
	}
}

func TestParseLaunchArgsForGUI_DropsMalformedLaunchWhenJoinSet(t *testing.T) {
	args := "-batchmode vrchat://launch?id=wrld_bad " + launchURLPrefix + testWorldID + ":100"
	p := ParseLaunchArgsForGUI(args)
	if p.JoinWorldID != testWorldID {
		t.Fatalf("join world: %+v", p)
	}
	if strings.Contains(p.Custom, "vrld_bad") {
		t.Fatalf("malformed launch should not remain in custom: %q", p.Custom)
	}
}

func TestParseLaunchArgsForGUI_preservesCustomOrdering(t *testing.T) {
	// -batchmode -nographics are unknown to GUI, both go to Custom
	in := "  -batchmode  -nographics  "
	got := ParseLaunchArgsForGUI(in)
	if got.Custom != "-batchmode -nographics" {
		t.Errorf("expected Custom %q, got %q", "-batchmode -nographics", got.Custom)
	}
	// Roundtrip: merge then parse again
	merged := MergeLaunchArgsForGUI(got)
	reparsed := ParseLaunchArgsForGUI(merged)
	if !reflect.DeepEqual(got, reparsed) {
		t.Errorf("parse-merge-parse roundtrip: got %+v, reparsed %+v", got, reparsed)
	}
}

func TestParseMergeLaunchArgsForGUI_IK20Options(t *testing.T) {
	p := &LaunchArgsParsed{
		Profile:                    -1,
		ProcessPriority:            PriorityOmit,
		MainThreadPriority:         PriorityOmit,
		CustomArmRatio:             0.4537,
		DisableShoulderTracking:    true,
		EnableIKDebugLogging:       true,
		CalibrationRange:           0.6,
		FreezeTrackingOnDisconnect: true,
	}
	got := MergeLaunchArgsForGUI(p)
	want := "--custom-arm-ratio=0.4537 --disable-shoulder-tracking --enable-ik-debug-logging --calibration-range=0.6 --freeze-tracking-on-disconnect"
	if got != want {
		t.Errorf("MergeLaunchArgsForGUI(IK) = %q, want %q", got, want)
	}
	reparsed := ParseLaunchArgsForGUI(got)
	if reparsed.CustomArmRatio != 0.4537 || !reparsed.DisableShoulderTracking || !reparsed.EnableIKDebugLogging ||
		reparsed.CalibrationRange != 0.6 || !reparsed.FreezeTrackingOnDisconnect || reparsed.Custom != "" {
		t.Errorf("Parse after Merge IK = %+v", reparsed)
	}
}

func TestParseLaunchArgsForGUI_IK20QuotedValues(t *testing.T) {
	in := `--custom-arm-ratio="0.4537" --calibration-range="0.6"`
	got := ParseLaunchArgsForGUI(in)
	if got.CustomArmRatio != 0.4537 || got.CalibrationRange != 0.6 || got.Custom != "" {
		t.Errorf("ParseLaunchArgsForGUI(quoted IK) = %+v", got)
	}
}

func TestParseLaunchArgsForGUI_IK20QuotedAmongFlags(t *testing.T) {
	in := `--disable-shoulder-tracking --calibration-range="0.6" --enable-ik-debug-logging`
	got := ParseLaunchArgsForGUI(in)
	if !got.DisableShoulderTracking || got.CalibrationRange != 0.6 || !got.EnableIKDebugLogging || got.Custom != "" {
		t.Errorf("ParseLaunchArgsForGUI(quoted among flags) = %+v", got)
	}
	tokens := parseLaunchArgsTokens(normalizeIKQuotedArgs(in))
	wantTokens := []string{"--disable-shoulder-tracking", "--calibration-range=0.6", "--enable-ik-debug-logging"}
	if !reflect.DeepEqual(tokens, wantTokens) {
		t.Errorf("tokens after normalize = %#v, want %#v", tokens, wantTokens)
	}
}

func TestParseLaunchArgsForGUI_IK20InvalidDropped(t *testing.T) {
	in := "--custom-arm-ratio=abc --calibration-range=-1 --disable-shoulder-tracking"
	got := ParseLaunchArgsForGUI(in)
	if got.CustomArmRatio != 0 || got.CalibrationRange != 0 || !got.DisableShoulderTracking || got.Custom != "" {
		t.Errorf("ParseLaunchArgsForGUI(invalid IK) = %+v, want ratio/range omitted, flag kept, Custom empty", got)
	}
}

func TestParseLaunchArgsForGUI_IK20FlagsOnly(t *testing.T) {
	in := "--disable-shoulder-tracking --enable-ik-debug-logging --freeze-tracking-on-disconnect"
	got := ParseLaunchArgsForGUI(in)
	if got.CustomArmRatio != 0 || got.CalibrationRange != 0 ||
		!got.DisableShoulderTracking || !got.EnableIKDebugLogging || !got.FreezeTrackingOnDisconnect {
		t.Errorf("ParseLaunchArgsForGUI(IK flags) = %+v", got)
	}
}

func TestMergeLaunchArgsForGUI_IK20OmitsZeroValues(t *testing.T) {
	p := &LaunchArgsParsed{
		Profile:            -1,
		ProcessPriority:    PriorityOmit,
		MainThreadPriority: PriorityOmit,
		CustomArmRatio:     0,
		CalibrationRange:   0,
	}
	got := MergeLaunchArgsForGUI(p)
	if got != "" {
		t.Errorf("MergeLaunchArgsForGUI(zero IK values) = %q, want empty", got)
	}
}

func TestParseLaunchArgsForGUI_IK20RejectsInf(t *testing.T) {
	got := ParseLaunchArgsForGUI("--custom-arm-ratio=+Inf --calibration-range=+Inf --disable-shoulder-tracking")
	if got.CustomArmRatio != 0 || got.CalibrationRange != 0 || !got.DisableShoulderTracking || got.Custom != "" {
		t.Errorf("ParseLaunchArgsForGUI(+Inf IK) = %+v, want ratio/range omitted", got)
	}
}

func TestParseLaunchArgsForGUI_preservesQuotedCustomArgs(t *testing.T) {
	in := `--foo="a b" --custom-arm-ratio="0.4537"`
	norm := normalizeIKQuotedArgs(in)
	if !strings.Contains(norm, `--foo="a b"`) {
		t.Errorf("normalizeIKQuotedArgs = %q, want --foo=\"a b\" unchanged", norm)
	}
	if !strings.Contains(norm, `--custom-arm-ratio=0.4537`) {
		t.Errorf("normalizeIKQuotedArgs = %q, want IK quotes stripped", norm)
	}
	got := ParseLaunchArgsForGUI(in)
	if got.CustomArmRatio != 0.4537 {
		t.Errorf("CustomArmRatio = %v, want 0.4537", got.CustomArmRatio)
	}
}
