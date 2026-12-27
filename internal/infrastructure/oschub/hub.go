package oschub

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// Target is one UDP forward destination.
type Target struct {
	ID      string
	Name    string
	Host    string
	Port    int
	Enabled bool
}

// Config is the active hub listen address and forward targets.
type Config struct {
	ListenHost string
	ListenPort int
	Targets    []Target
}

// TargetStatus is runtime health for one forward target.
type TargetStatus struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Host         string `json:"host"`
	Port         int    `json:"port"`
	Enabled      bool   `json:"enabled"`
	LastError    string `json:"lastError,omitempty"`
	ForwardFails uint64 `json:"forwardFails"`
}

// Status is hub runtime state for the UI.
type Status struct {
	Running          bool           `json:"running"`
	ListenHost       string         `json:"listenHost"`
	ListenPort       int            `json:"listenPort"`
	ListenAddress    string         `json:"listenAddress"`
	PacketsReceived  uint64         `json:"packetsReceived"`
	PacketsForwarded uint64         `json:"packetsForwarded"`
	LastError        string         `json:"lastError,omitempty"`
	Targets          []TargetStatus `json:"targets"`
}

// Hub receives OSC UDP datagrams on one address and forwards copies to targets.
type Hub struct {
	cfg Config

	mu        sync.RWMutex
	running   bool
	lastErr   string
	conn      *net.UDPConn
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	recvCount atomic.Uint64
	fwdCount  atomic.Uint64
	targetMu  sync.RWMutex
	targets   []targetRuntime
}

type targetRuntime struct {
	target       Target
	addr         *net.UDPAddr
	lastError    string
	forwardFails uint64
}

// New builds a hub from config (does not start listening).
func New(cfg Config) *Hub {
	return &Hub{cfg: cfg}
}

// Start binds the listen address and begins forwarding until ctx is cancelled or Stop is called.
func (h *Hub) Start(ctx context.Context) error {
	if h == nil {
		return errors.New("osc hub: nil receiver")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.running {
		return errors.New("osc hub: already running")
	}
	addr, err := net.ResolveUDPAddr("udp", net.JoinHostPort(h.cfg.ListenHost, fmt.Sprintf("%d", h.cfg.ListenPort)))
	if err != nil {
		return fmt.Errorf("osc hub: resolve listen address: %w", err)
	}
	if addr.IP == nil || !addr.IP.IsLoopback() {
		return errors.New("osc hub: listen host must be a loopback address")
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return err
	}
	runtimes, err := buildTargetRuntimes(h.cfg.Targets)
	if err != nil {
		_ = conn.Close()
		return err
	}
	runCtx, cancel := context.WithCancel(ctx)
	h.conn = conn
	h.cancel = cancel
	h.running = true
	h.lastErr = ""
	h.recvCount.Store(0)
	h.fwdCount.Store(0)
	h.targetMu.Lock()
	h.targets = runtimes
	h.targetMu.Unlock()

	h.wg.Add(1)
	go func() {
		defer h.wg.Done()
		h.readLoop(runCtx, conn)
	}()

	return nil
}

func buildTargetRuntimes(targets []Target) ([]targetRuntime, error) {
	out := make([]targetRuntime, 0, len(targets))
	for _, t := range targets {
		if !t.Enabled {
			out = append(out, targetRuntime{target: t})
			continue
		}
		ua, err := net.ResolveUDPAddr("udp", net.JoinHostPort(t.Host, fmt.Sprintf("%d", t.Port)))
		if err != nil {
			return nil, fmt.Errorf("osc hub: target %q: %w", t.Name, err)
		}
		out = append(out, targetRuntime{target: t, addr: ua})
	}
	return out, nil
}

func (h *Hub) readLoop(ctx context.Context, conn *net.UDPConn) {
	buf := make([]byte, 65535)
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		_ = conn.SetReadDeadline(time.Now().Add(250 * time.Millisecond))
		n, _, err := conn.ReadFromUDP(buf)
		if err != nil {
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				continue
			}
			if ctx.Err() != nil {
				return
			}
			h.mu.Lock()
			h.lastErr = err.Error()
			h.mu.Unlock()
			continue
		}
		if n <= 0 {
			continue
		}
		payload := make([]byte, n)
		copy(payload, buf[:n])
		h.recvCount.Add(1)
		h.forward(conn, payload)
	}
}

func (h *Hub) forward(conn *net.UDPConn, payload []byte) {
	h.targetMu.RLock()
	targets := append([]targetRuntime(nil), h.targets...)
	h.targetMu.RUnlock()

	var forwarded uint64
	for i := range targets {
		tr := &targets[i]
		if !tr.target.Enabled || tr.addr == nil {
			continue
		}
		_, err := conn.WriteToUDP(payload, tr.addr)
		if err != nil {
			tr.forwardFails++
			tr.lastError = err.Error()
			h.targetMu.Lock()
			if i < len(h.targets) {
				h.targets[i].forwardFails = tr.forwardFails
				h.targets[i].lastError = tr.lastError
			}
			h.targetMu.Unlock()
			continue
		}
		forwarded++
	}
	if forwarded > 0 {
		h.fwdCount.Add(forwarded)
	}
}

// Stop closes the listener and waits for the read loop to exit.
func (h *Hub) Stop() {
	if h == nil {
		return
	}
	h.mu.Lock()
	cancel := h.cancel
	conn := h.conn
	h.cancel = nil
	h.conn = nil
	h.running = false
	h.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if conn != nil {
		_ = conn.Close()
	}
	h.wg.Wait()
}

// Status returns a snapshot of hub runtime state.
func (h *Hub) Status() Status {
	if h == nil {
		return Status{}
	}
	h.mu.RLock()
	running := h.running
	lastErr := h.lastErr
	host := h.cfg.ListenHost
	port := h.cfg.ListenPort
	h.mu.RUnlock()

	st := Status{
		Running:          running,
		ListenHost:       host,
		ListenPort:       port,
		ListenAddress:    net.JoinHostPort(host, fmt.Sprintf("%d", port)),
		PacketsReceived:  h.recvCount.Load(),
		PacketsForwarded: h.fwdCount.Load(),
		LastError:        lastErr,
	}
	h.targetMu.RLock()
	defer h.targetMu.RUnlock()
	st.Targets = make([]TargetStatus, len(h.targets))
	for i, tr := range h.targets {
		st.Targets[i] = TargetStatus{
			ID:           tr.target.ID,
			Name:         tr.target.Name,
			Host:         tr.target.Host,
			Port:         tr.target.Port,
			Enabled:      tr.target.Enabled,
			LastError:    tr.lastError,
			ForwardFails: tr.forwardFails,
		}
	}
	return st
}
