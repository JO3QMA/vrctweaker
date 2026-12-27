package oschub

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"
)

func TestHub_Start_rejectsNonLoopbackListenHost(t *testing.T) {
	t.Parallel()

	hubPort := freeUDPPort(t)
	hub := New(Config{
		ListenHost: "0.0.0.0",
		ListenPort: hubPort,
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := hub.Start(ctx); err == nil {
		hub.Stop()
		t.Fatal("Start should reject non-loopback listen host")
	}
	if hub.Status().Running {
		t.Fatal("hub must not be running after rejected listen host")
	}
}

func TestHub_forwardsPacketsToEnabledTargets(t *testing.T) {
	t.Parallel()

	receiver1 := startUDPReceiver(t)
	receiver2 := startUDPReceiver(t)
	defer receiver1.close()
	defer receiver2.close()

	hubPort := freeUDPPort(t)
	cfg := Config{
		ListenHost: "127.0.0.1",
		ListenPort: hubPort,
		Targets: []Target{
			{ID: "a", Name: "one", Host: "127.0.0.1", Port: receiver1.port, Enabled: true},
			{ID: "b", Name: "two", Host: "127.0.0.1", Port: receiver2.port, Enabled: true},
			{ID: "c", Name: "off", Host: "127.0.0.1", Port: receiver2.port, Enabled: false},
		},
	}
	hub := New(cfg)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := hub.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer hub.Stop()

	clientConn, err := net.DialUDP("udp", nil, &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: hubPort})
	if err != nil {
		t.Fatalf("DialUDP: %v", err)
	}
	defer clientConn.Close()

	payload := []byte("/avatar/parameters/Test\x00,f\x001\x00\x00\x00")
	if _, err := clientConn.Write(payload); err != nil {
		t.Fatalf("Write: %v", err)
	}

	waitForPayload(t, receiver1, payload)
	waitForPayload(t, receiver2, payload)

	st := hub.Status()
	if st.PacketsReceived != 1 {
		t.Errorf("PacketsReceived: got %d want 1", st.PacketsReceived)
	}
	if st.PacketsForwarded != 2 {
		t.Errorf("PacketsForwarded: got %d want 2", st.PacketsForwarded)
	}
}

func TestHub_forwardsOSCBundleUnchanged(t *testing.T) {
	t.Parallel()
	receiver := startUDPReceiver(t)
	defer receiver.close()

	hubPort := freeUDPPort(t)
	hub := New(Config{
		ListenHost: "127.0.0.1",
		ListenPort: hubPort,
		Targets: []Target{
			{ID: "a", Name: "bundle", Host: "127.0.0.1", Port: receiver.port, Enabled: true},
		},
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := hub.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer hub.Stop()

	clientConn, err := net.DialUDP("udp", nil, &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: hubPort})
	if err != nil {
		t.Fatalf("DialUDP: %v", err)
	}
	defer clientConn.Close()

	// Minimal OSC bundle header (#bundle\0 + timetag).
	bundle := []byte("#bundle\x00\x00\x00\x00\x00\x00\x00\x01\x00\x00\x00\x10/osc/test\x00\x00\x00\x00\x00\x00\x00\x00")
	if _, err := clientConn.Write(bundle); err != nil {
		t.Fatalf("Write: %v", err)
	}
	waitForPayload(t, receiver, bundle)
}

type udpReceiver struct {
	conn   *net.UDPConn
	port   int
	mu     sync.Mutex
	pkts   [][]byte
	closed bool
}

func startUDPReceiver(t *testing.T) *udpReceiver {
	t.Helper()
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 0})
	if err != nil {
		t.Fatalf("ListenUDP: %v", err)
	}
	r := &udpReceiver{conn: conn, port: conn.LocalAddr().(*net.UDPAddr).Port}
	go func() {
		buf := make([]byte, 65535)
		for {
			_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
			n, _, err := conn.ReadFromUDP(buf)
			if err != nil {
				r.mu.Lock()
				closed := r.closed
				r.mu.Unlock()
				if closed {
					return
				}
				continue
			}
			cp := make([]byte, n)
			copy(cp, buf[:n])
			r.mu.Lock()
			r.pkts = append(r.pkts, cp)
			r.mu.Unlock()
		}
	}()
	return r
}

func (r *udpReceiver) close() {
	r.mu.Lock()
	r.closed = true
	r.mu.Unlock()
	_ = r.conn.Close()
}

func waitForPayload(t *testing.T, r *udpReceiver, want []byte) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		r.mu.Lock()
		for _, p := range r.pkts {
			if string(p) == string(want) {
				r.mu.Unlock()
				return
			}
		}
		r.mu.Unlock()
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for payload %q", want)
}

func freeUDPPort(t *testing.T) int {
	t.Helper()
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 0})
	if err != nil {
		t.Fatalf("ListenUDP: %v", err)
	}
	port := conn.LocalAddr().(*net.UDPAddr).Port
	_ = conn.Close()
	return port
}
