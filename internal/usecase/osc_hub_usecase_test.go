package usecase

import (
	"context"
	"errors"
	"net"
	"strconv"
	"testing"
	"time"
)

func TestOscHubUseCase_Settings_roundtripAndDefaults(t *testing.T) {
	repo := &fakeAppSettingsRepo{m: make(map[string]string)}
	uc := NewOscHubUseCase(repo)
	ctx := context.Background()

	def, err := uc.GetSettings(ctx)
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if def.ListenPort != 9001 || def.ListenHost != "127.0.0.1" || def.AutoStart {
		t.Fatalf("defaults: %+v", def)
	}

	in := OscHubSettings{
		ListenHost: "127.0.0.1",
		ListenPort: 19001,
		AutoStart:  true,
		Targets: []OscHubTarget{
			{Name: "app", Host: "127.0.0.1", Port: 19002, Enabled: true},
		},
	}
	if setErr := uc.SetSettings(ctx, in); setErr != nil {
		t.Fatalf("SetSettings: %v", setErr)
	}
	got, err := uc.GetSettings(ctx)
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if got.ListenPort != 19001 || !got.AutoStart || len(got.Targets) != 1 {
		t.Fatalf("got %+v", got)
	}
	if got.Targets[0].ID == "" {
		t.Error("expected generated target id")
	}
}

func TestOscHubUseCase_validate_rejectsLoopTarget(t *testing.T) {
	repo := &fakeAppSettingsRepo{m: make(map[string]string)}
	uc := NewOscHubUseCase(repo)
	ctx := context.Background()

	err := uc.SetSettings(ctx, OscHubSettings{
		ListenHost: "127.0.0.1",
		ListenPort: 9001,
		Targets: []OscHubTarget{
			{Name: "loop", Host: "localhost", Port: 9001, Enabled: true},
		},
	})
	if !errors.Is(err, ErrOscHubLoopTarget) {
		t.Fatalf("want ErrOscHubLoopTarget, got %v", err)
	}
}

func TestOscHubUseCase_validate_rejectsInvalidPort(t *testing.T) {
	repo := &fakeAppSettingsRepo{m: make(map[string]string)}
	uc := NewOscHubUseCase(repo)
	ctx := context.Background()

	err := uc.SetSettings(ctx, OscHubSettings{
		ListenHost: "127.0.0.1",
		ListenPort: 70000,
	})
	if !errors.Is(err, ErrOscHubInvalidPort) {
		t.Fatalf("want ErrOscHubInvalidPort, got %v", err)
	}
}

func TestOscHubUseCase_validate_rejectsHostname(t *testing.T) {
	repo := &fakeAppSettingsRepo{m: make(map[string]string)}
	uc := NewOscHubUseCase(repo)
	ctx := context.Background()

	err := uc.SetSettings(ctx, OscHubSettings{
		ListenHost: "my-pc.local",
		ListenPort: 9001,
	})
	if !errors.Is(err, ErrOscHubInvalidHost) {
		t.Fatalf("want ErrOscHubInvalidHost, got %v", err)
	}
}

func TestOscHubUseCase_validate_rejectsNonLoopbackListenHost(t *testing.T) {
	repo := &fakeAppSettingsRepo{m: make(map[string]string)}
	uc := NewOscHubUseCase(repo)
	ctx := context.Background()

	for _, host := range []string{"0.0.0.0", "::", "192.168.1.5"} {
		err := uc.SetSettings(ctx, OscHubSettings{
			ListenHost: host,
			ListenPort: 9001,
		})
		if !errors.Is(err, ErrOscHubListenHostNotLoopback) {
			t.Fatalf("listen %q: want ErrOscHubListenHostNotLoopback, got %v", host, err)
		}
	}
}

func TestOscHubUseCase_validate_allowsLoopbackListenAndLanTarget(t *testing.T) {
	repo := &fakeAppSettingsRepo{m: make(map[string]string)}
	uc := NewOscHubUseCase(repo)
	ctx := context.Background()

	if err := uc.SetSettings(ctx, OscHubSettings{
		ListenHost: "::1",
		ListenPort: 9001,
		Targets: []OscHubTarget{
			{Name: "lan-app", Host: "192.168.1.20", Port: 9002, Enabled: true},
		},
	}); err != nil {
		t.Fatalf("SetSettings: %v", err)
	}
	got, err := uc.GetSettings(ctx)
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if got.ListenHost != "::1" || len(got.Targets) != 1 || got.Targets[0].Host != "192.168.1.20" {
		t.Fatalf("got %+v", got)
	}
}

func TestOscHubUseCase_Start_rejectsPersistedNonLoopbackListenHost(t *testing.T) {
	hubPort := freeUDPPortHelper(t)
	repo := &fakeAppSettingsRepo{m: map[string]string{
		keyOscHubSettings: `{"listenHost":"0.0.0.0","listenPort":` + strconv.Itoa(hubPort) + `,"autoStart":true,"targets":[]}`,
	}}
	uc := NewOscHubUseCase(repo)
	ctx := context.Background()

	got, err := uc.GetSettings(ctx)
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if got.ListenHost != "0.0.0.0" {
		t.Fatalf("GetSettings should return stored listen host, got %q", got.ListenHost)
	}

	err = uc.Start(ctx)
	if !errors.Is(err, ErrOscHubListenHostNotLoopback) {
		t.Fatalf("Start: want ErrOscHubListenHostNotLoopback, got %v", err)
	}
	if uc.Status(ctx).Running {
		t.Fatal("hub must not listen on a non-loopback address")
	}
}

func TestOscHubUseCase_validate_rejectsNewlinesInHost(t *testing.T) {
	repo := &fakeAppSettingsRepo{m: make(map[string]string)}
	uc := NewOscHubUseCase(repo)
	ctx := context.Background()

	err := uc.SetSettings(ctx, OscHubSettings{
		ListenHost: "127.0.0.1",
		ListenPort: 9001,
		Targets: []OscHubTarget{
			{Name: "app\n", Host: "127.0.0.1", Port: 9002, Enabled: true},
		},
	})
	if !errors.Is(err, ErrOscHubInvalidHost) {
		t.Fatalf("want ErrOscHubInvalidHost, got %v", err)
	}
}

func TestOscHubUseCase_StartStop_forwardsPacket(t *testing.T) {
	receiver, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 0})
	if err != nil {
		t.Fatalf("ListenUDP: %v", err)
	}
	defer receiver.Close()
	recvPort := receiver.LocalAddr().(*net.UDPAddr).Port

	hubPort := freeUDPPortHelper(t)

	repo := &fakeAppSettingsRepo{m: make(map[string]string)}
	uc := NewOscHubUseCase(repo)
	ctx := context.Background()
	if setErr := uc.SetSettings(ctx, OscHubSettings{
		ListenHost: "127.0.0.1",
		ListenPort: hubPort,
		Targets: []OscHubTarget{
			{Name: "sink", Host: "127.0.0.1", Port: recvPort, Enabled: true},
		},
	}); setErr != nil {
		t.Fatalf("SetSettings: %v", setErr)
	}
	if startErr := uc.Start(ctx); startErr != nil {
		t.Fatalf("Start: %v", startErr)
	}
	defer func() { _ = uc.Stop(ctx) }()

	st := uc.Status(ctx)
	if !st.Running {
		t.Fatal("expected running")
	}

	client, err := net.DialUDP("udp", nil, &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: hubPort})
	if err != nil {
		t.Fatalf("DialUDP: %v", err)
	}
	defer client.Close()
	payload := []byte("/test\x00")
	if _, writeErr := client.Write(payload); writeErr != nil {
		t.Fatalf("Write: %v", writeErr)
	}

	buf := make([]byte, 512)
	_ = receiver.SetReadDeadline(time.Now().Add(3 * time.Second))
	n, _, err := receiver.ReadFromUDP(buf)
	if err != nil {
		t.Fatalf("ReadFromUDP: %v", err)
	}
	if string(buf[:n]) != string(payload) {
		t.Fatalf("payload mismatch")
	}
}

func freeUDPPortHelper(t *testing.T) int {
	t.Helper()
	c, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	p := c.LocalAddr().(*net.UDPAddr).Port
	_ = c.Close()
	return p
}
