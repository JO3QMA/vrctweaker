package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"

	"github.com/google/uuid"
	"vrchat-tweaker/internal/infrastructure/oschub"
)

const keyOscHubSettings = "osc_hub_settings"

// ErrOscHubPortInUse is returned when the listen UDP port cannot be bound.
var ErrOscHubPortInUse = errors.New("oscHubPortInUse")

// ErrOscHubInvalidHost is returned when a host string is invalid.
var ErrOscHubInvalidHost = errors.New("oscHubInvalidHost")

// ErrOscHubListenHostNotLoopback is returned when the listen host is not a loopback address.
var ErrOscHubListenHostNotLoopback = errors.New("oscHubListenHostNotLoopback")

// ErrOscHubInvalidPort is returned when a port is out of range.
var ErrOscHubInvalidPort = errors.New("oscHubInvalidPort")

// ErrOscHubLoopTarget is returned when a target equals the listen address.
var ErrOscHubLoopTarget = errors.New("oscHubLoopTarget")

// ErrOscHubAlreadyRunning is returned when Start is called while running.
var ErrOscHubAlreadyRunning = errors.New("oscHubAlreadyRunning")

// ErrOscHubNotRunning is returned when Stop is called while idle.
var ErrOscHubNotRunning = errors.New("oscHubNotRunning")

const (
	defaultOscHubListenHost = "127.0.0.1"
	defaultOscHubListenPort = 9001
	maxOscHubTargets        = 32
)

// OscHubTarget is a persisted forward destination.
type OscHubTarget struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Host    string `json:"host"`
	Port    int    `json:"port"`
	Enabled bool   `json:"enabled"`
}

// OscHubSettings is persisted hub configuration.
type OscHubSettings struct {
	ListenHost string         `json:"listenHost"`
	ListenPort int            `json:"listenPort"`
	AutoStart  bool           `json:"autoStart"`
	Targets    []OscHubTarget `json:"targets"`
}

// OscHubStatus is runtime hub state for the UI (JSON field names match Wails DTO).
type OscHubStatus struct {
	Running          bool                  `json:"running"`
	ListenHost       string                `json:"listenHost"`
	ListenPort       int                   `json:"listenPort"`
	ListenAddress    string                `json:"listenAddress"`
	PacketsReceived  uint64                `json:"packetsReceived"`
	PacketsForwarded uint64                `json:"packetsForwarded"`
	LastError        string                `json:"lastError,omitempty"`
	Targets          []oschub.TargetStatus `json:"targets"`
}

// OscHubUseCase manages OSC hub settings and lifecycle.
type OscHubUseCase struct {
	settings appSettingsRepo

	mu     sync.Mutex
	hub    *oschub.Hub
	cancel context.CancelFunc
}

// NewOscHubUseCase creates an OscHubUseCase.
func NewOscHubUseCase(settings appSettingsRepo) *OscHubUseCase {
	return &OscHubUseCase{settings: settings}
}

// DefaultOscHubSettings returns factory defaults.
func DefaultOscHubSettings() OscHubSettings {
	return OscHubSettings{
		ListenHost: defaultOscHubListenHost,
		ListenPort: defaultOscHubListenPort,
		AutoStart:  false,
		Targets:    nil,
	}
}

// GetSettings loads persisted hub settings (defaults when unset).
func (uc *OscHubUseCase) GetSettings(ctx context.Context) (OscHubSettings, error) {
	if uc == nil || uc.settings == nil {
		return DefaultOscHubSettings(), nil
	}
	raw, err := uc.settings.Get(ctx, keyOscHubSettings)
	if err != nil {
		return OscHubSettings{}, err
	}
	if strings.TrimSpace(raw) == "" {
		return DefaultOscHubSettings(), nil
	}
	var s OscHubSettings
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return OscHubSettings{}, fmt.Errorf("osc hub settings: parse: %w", err)
	}
	return normalizeOscHubSettings(s), nil
}

// SetSettings validates and persists hub settings. Running hub is restarted when listen config changes.
func (uc *OscHubUseCase) SetSettings(ctx context.Context, in OscHubSettings) error {
	if uc == nil || uc.settings == nil {
		return errors.New("osc hub: settings unavailable")
	}
	if err := validateOscHubSettingsRaw(in); err != nil {
		return err
	}
	normalized := normalizeOscHubSettings(in)
	if err := validateOscHubSettings(normalized); err != nil {
		return err
	}
	b, err := json.Marshal(normalized)
	if err != nil {
		return fmt.Errorf("osc hub settings: marshal: %w", err)
	}
	if err := uc.settings.Set(ctx, keyOscHubSettings, string(b)); err != nil {
		return err
	}

	uc.mu.Lock()
	running := uc.hub != nil
	uc.mu.Unlock()
	if running {
		if err := uc.Stop(ctx); err != nil && !errors.Is(err, ErrOscHubNotRunning) {
			return err
		}
		return uc.Start(ctx)
	}
	return nil
}

// Start begins listening and forwarding with the persisted settings.
func (uc *OscHubUseCase) Start(ctx context.Context) error {
	if uc == nil {
		return errors.New("osc hub: unavailable")
	}
	uc.mu.Lock()
	if uc.hub != nil {
		uc.mu.Unlock()
		return ErrOscHubAlreadyRunning
	}
	uc.mu.Unlock()

	settings, err := uc.GetSettings(ctx)
	if err != nil {
		return err
	}
	if err := validateOscHubSettings(settings); err != nil {
		return err
	}
	cfg := oschub.Config{
		ListenHost: settings.ListenHost,
		ListenPort: settings.ListenPort,
		Targets:    toOschubTargets(settings.Targets),
	}
	hub := oschub.New(cfg)
	runCtx, cancel := context.WithCancel(context.Background())
	if err := hub.Start(runCtx); err != nil {
		cancel()
		if isAddrInUse(err) {
			return ErrOscHubPortInUse
		}
		return err
	}
	uc.mu.Lock()
	uc.hub = hub
	uc.cancel = cancel
	uc.mu.Unlock()
	return nil
}

// Stop shuts down the hub listener.
func (uc *OscHubUseCase) Stop(_ context.Context) error {
	if uc == nil {
		return errors.New("osc hub: unavailable")
	}
	uc.mu.Lock()
	hub := uc.hub
	cancel := uc.cancel
	if hub == nil {
		uc.mu.Unlock()
		return ErrOscHubNotRunning
	}
	uc.hub = nil
	uc.cancel = nil
	uc.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	hub.Stop()
	return nil
}

// Status returns current runtime hub state.
func (uc *OscHubUseCase) Status(_ context.Context) OscHubStatus {
	uc.mu.Lock()
	hub := uc.hub
	uc.mu.Unlock()
	if hub == nil {
		s := DefaultOscHubSettings()
		return OscHubStatus{
			Running:       false,
			ListenHost:    s.ListenHost,
			ListenPort:    s.ListenPort,
			ListenAddress: net.JoinHostPort(s.ListenHost, fmt.Sprintf("%d", s.ListenPort)),
			Targets:       nil,
		}
	}
	st := hub.Status()
	return OscHubStatus{
		Running:          st.Running,
		ListenHost:       st.ListenHost,
		ListenPort:       st.ListenPort,
		ListenAddress:    st.ListenAddress,
		PacketsReceived:  st.PacketsReceived,
		PacketsForwarded: st.PacketsForwarded,
		LastError:        st.LastError,
		Targets:          st.Targets,
	}
}

func normalizeOscHubSettings(s OscHubSettings) OscHubSettings {
	s.ListenHost = strings.TrimSpace(s.ListenHost)
	if s.ListenHost == "" {
		s.ListenHost = defaultOscHubListenHost
	}
	if s.ListenPort <= 0 {
		s.ListenPort = defaultOscHubListenPort
	}
	if s.Targets == nil {
		s.Targets = []OscHubTarget{}
	}
	outTargets := make([]OscHubTarget, 0, len(s.Targets))
	for _, t := range s.Targets {
		t.ID = strings.TrimSpace(t.ID)
		if t.ID == "" {
			t.ID = uuid.NewString()
		}
		t.Name = strings.TrimSpace(t.Name)
		t.Host = strings.TrimSpace(t.Host)
		outTargets = append(outTargets, t)
	}
	s.Targets = outTargets
	return s
}

func validateOscHubSettingsRaw(s OscHubSettings) error {
	for _, t := range s.Targets {
		if strings.ContainsAny(t.Name, "\n\r") {
			return ErrOscHubInvalidHost
		}
	}
	return nil
}

func validateOscHubSettings(s OscHubSettings) error {
	if err := validateOscHubListenHost(s.ListenHost); err != nil {
		return err
	}
	if err := validateOscHubPort(s.ListenPort); err != nil {
		return err
	}
	if len(s.Targets) > maxOscHubTargets {
		return fmt.Errorf("osc hub: too many targets")
	}
	listenKey := hostPortKey(s.ListenHost, s.ListenPort)
	for _, t := range s.Targets {
		if err := validateOscHubHost(t.Host); err != nil {
			return err
		}
		if err := validateOscHubPort(t.Port); err != nil {
			return err
		}
		if t.Enabled && hostPortKey(t.Host, t.Port) == listenKey {
			return ErrOscHubLoopTarget
		}
	}
	return nil
}

func validateOscHubHost(host string) error {
	if _, err := parseOscHubHostIP(host); err != nil {
		return err
	}
	return nil
}

func validateOscHubListenHost(host string) error {
	ip, err := parseOscHubHostIP(host)
	if err != nil {
		return err
	}
	if !ip.IsLoopback() {
		return ErrOscHubListenHostNotLoopback
	}
	return nil
}

func validateOscHubPort(port int) error {
	if port < 1 || port > 65535 {
		return ErrOscHubInvalidPort
	}
	return nil
}

func hostPortKey(host string, port int) string {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "localhost" {
		h = "127.0.0.1"
	}
	return net.JoinHostPort(h, fmt.Sprintf("%d", port))
}

func toOschubTargets(in []OscHubTarget) []oschub.Target {
	out := make([]oschub.Target, len(in))
	for i, t := range in {
		out[i] = oschub.Target{
			ID:      t.ID,
			Name:    t.Name,
			Host:    t.Host,
			Port:    t.Port,
			Enabled: t.Enabled,
		}
	}
	return out
}

func isAddrInUse(err error) bool {
	if err == nil {
		return false
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		return strings.Contains(strings.ToLower(opErr.Err.Error()), "address already in use") ||
			strings.Contains(strings.ToLower(opErr.Err.Error()), "only one usage")
	}
	return strings.Contains(strings.ToLower(err.Error()), "address already in use")
}
