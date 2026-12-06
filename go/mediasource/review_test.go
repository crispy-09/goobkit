//go:build goobdev

package mediasource

import (
	"net"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// A connection that never says hello is closed after HelloWithin.
func TestHelloTimeout(t *testing.T) {
	old := helloWithin
	helloWithin = 300 * time.Millisecond
	defer func() { helloWithin = old }()
	s := serve(t, nil, nil)
	nc, err := net.Dial("unix", s.SocketPath())
	if err != nil {
		t.Fatal(err)
	}
	defer nc.Close()
	nc.SetReadDeadline(time.Now().Add(3 * time.Second))
	start := time.Now()
	_, err = nc.Read(make([]byte, 1))
	if err == nil || time.Since(start) > 2*time.Second {
		t.Errorf("silent connection not closed: %v after %v", err, time.Since(start))
	}
}

// At most MaxConnections connections are kept; more are closed at once.
func TestConnectionCap(t *testing.T) {
	s := serve(t, nil, nil)
	var conns []net.Conn
	for i := 0; i < MaxConnections; i++ {
		nc, err := net.Dial("unix", s.SocketPath())
		if err != nil {
			t.Fatal(err)
		}
		conns = append(conns, nc)
	}
	defer func() {
		for _, c := range conns {
			c.Close()
		}
	}()
	time.Sleep(200 * time.Millisecond)
	extra, err := net.Dial("unix", s.SocketPath())
	if err != nil {
		t.Fatal(err)
	}
	defer extra.Close()
	extra.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := extra.Read(make([]byte, 1)); err == nil || isTimeout(err) {
		t.Errorf("connection %d not closed: %v", MaxConnections+1, err)
	}
	// one of the first ones still works
	conns[0].SetReadDeadline(time.Now().Add(300 * time.Millisecond))
	if _, err := conns[0].Read(make([]byte, 1)); !isTimeout(err) {
		t.Errorf("an accepted connection was closed: %v", err)
	}
}

func isTimeout(err error) bool {
	ne, ok := err.(net.Error)
	return ok && ne.Timeout()
}

// Close returns only after handler calls in progress have finished (their context cancelled).
func TestCloseWaitsForHandlers(t *testing.T) {
	h := &fakeHandler{delay: 30 * time.Second}
	s, err := Serve(Config{ID: "dev.goob.music", Name: "GoobMusic", Kind: KindLibrary, Capabilities: []string{CapPlay},
		Handler: h, Folder: shortDir(t), Checker: SameUserOnly()})
	if err != nil {
		t.Fatal(err)
	}
	c := dial(t, s)
	go c.Request(t.Context(), map[string]any{"type": "play"})
	time.Sleep(200 * time.Millisecond)
	var closed atomic.Bool
	start := time.Now()
	s.Close()
	closed.Store(true)
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("Close took %v", d)
	}
	h.mu.Lock()
	n := len(h.commands)
	h.mu.Unlock()
	if n != 0 {
		t.Errorf("the handler finished a command after Close: %d", n)
	}
	_ = filepath.Join
}
