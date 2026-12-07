//go:build goobdev

package mediasource

import (
	"context"
	"errors"
	"testing"
	"time"
)

// devices: a consumer offers its devices, the source lists them and sends `move` to that consumer only; invalid
// lists are refused, a source without the capability answers unsupported, and the devices go with the consumer.
func TestDevicesAndMove(t *testing.T) {
	ch := make(chan []OfferedDevice, 10)
	s, err := Serve(Config{ID: "dev.goob.music", Name: "GoobMusic", Kind: KindLibrary, Handler: &fakeHandler{},
		Capabilities: []string{CapPlay, CapDevices}, Folder: shortDir(t), Checker: SameUserOnly(),
		DevicesChanged: func(d []OfferedDevice) { ch <- d }})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	link := dial(t, s) // offers a phone
	bar := dial(t, s)  // offers nothing, like GoobBar
	if err := link.OfferDevices(ctx, []Device{{ID: "phone", Name: "Phone", Kind: "phone", Reachable: true, Playing: true}}); err != nil {
		t.Fatal(err)
	}
	var got []OfferedDevice
	select {
	case got = <-ch:
	case <-time.After(3 * time.Second):
		t.Fatal("no DevicesChanged")
	}
	if len(got) != 1 || got[0].ID != "phone" || !got[0].Reachable || !got[0].Playing || got[0].Consumer.Name != "GoobBar" || got[0].Via == "" {
		t.Fatalf("devices: %+v", got)
	}
	if err := s.Move(got[0].Via, "phone", MoveToSource); err != nil {
		t.Fatal(err)
	}
	if err := s.Move(got[0].Via, "watch", MoveToSource); err == nil {
		t.Error("move to a device nobody offers")
	}
	if err := s.Move(got[0].Via, "phone", "sideways"); err == nil {
		t.Error("move with a bad direction")
	}
	select {
	case ev := <-link.Events():
		if m, ok := ParseMove(ev); !ok || m.Device != "phone" || m.To != MoveToSource {
			t.Errorf("event: %v", ev)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no move event")
	}
	select {
	case ev := <-bar.Events():
		t.Errorf("the other consumer got %v", ev)
	case <-time.After(200 * time.Millisecond):
	}
	// invalid lists
	for _, bad := range []any{"phone", []any{map[string]any{"name": "x", "reachable": true}},
		[]any{map[string]any{"id": "a", "name": "x", "reachable": true}, map[string]any{"id": "a", "name": "y", "reachable": true}},
		[]any{map[string]any{"id": "a", "name": "x"}},
		make([]any, MaxDevices+1)} {
		var e *Error
		if err := link.do(ctx, map[string]any{"type": "devices", "devices": bad}); !errors.As(err, &e) || e.Code != CodeInvalid {
			t.Errorf("%v: %v", bad, err)
		}
	}
	// withdrawn, then the consumer goes after offering again
	if err := link.OfferDevices(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if d := <-ch; len(d) != 0 {
		t.Errorf("after withdrawing: %+v", d)
	}
	link.OfferDevices(ctx, []Device{{ID: "phone", Name: "Phone", Reachable: false}})
	<-ch
	link.Close()
	select {
	case d := <-ch:
		if len(d) != 0 {
			t.Errorf("after the consumer left: %+v", d)
		}
	case <-time.After(3 * time.Second):
		t.Error("no change after the consumer left")
	}
	if len(s.Devices()) != 0 {
		t.Error("devices kept")
	}
}

func TestDevicesUnsupported(t *testing.T) {
	s, err := Serve(Config{ID: "dev.goob.music", Name: "GoobMusic", Kind: KindLibrary, Handler: &fakeHandler{},
		Capabilities: []string{CapPlay}, Folder: shortDir(t), Checker: SameUserOnly()})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c := dial(t, s)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var e *Error
	if err := c.OfferDevices(ctx, []Device{{ID: "phone", Name: "Phone", Reachable: true}}); !errors.As(err, &e) || e.Code != CodeUnsupported {
		t.Errorf("%v", err)
	}
	if _, ok := ParseMove(map[string]any{"type": "move", "device": "phone", "to": "elsewhere"}); ok {
		t.Error("a bad move parsed")
	}
}
