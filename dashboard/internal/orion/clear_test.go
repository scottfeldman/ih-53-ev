package orion

import (
	"sync"
	"testing"
	"time"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/canbus"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

type replyBus struct {
	mu   sync.Mutex
	rx   chan canbus.Frame
	done chan struct{}
}

func newReplyBus() *replyBus {
	return &replyBus{rx: make(chan canbus.Frame, 8), done: make(chan struct{})}
}

func (b *replyBus) Receive() (canbus.Frame, error) {
	select {
	case f := <-b.rx:
		return f, nil
	case <-b.done:
		return canbus.Frame{}, errClosed
	}
}

func (b *replyBus) Send(f canbus.Frame) error {
	if f.ID != DefaultECUID || len(f.Data) < 2 {
		return nil
	}
	mode := f.Data[1]
	var payload []byte
	switch mode {
	case 0x03:
		payload = []byte{0x04, 0x43, 0x01, 0x0A, 0xCA, 0, 0, 0}
	case 0x07:
		payload = []byte{0x02, 0x47, 0x00, 0, 0, 0, 0, 0}
	case 0x04:
		payload = []byte{0x01, 0x44, 0, 0, 0, 0, 0, 0}
	default:
		return nil
	}
	b.rx <- canbus.Frame{ID: DefaultRespID, Data: payload}
	return nil
}

func (b *replyBus) Close() error {
	select {
	case <-b.done:
	default:
		close(b.done)
	}
	return nil
}

var errClosed = errString("closed")

type errString string

func (e errString) Error() string { return string(e) }

func TestPollDTCsReadsChargeInterlock(t *testing.T) {
	bus := newReplyBus()
	vs := &state.VehicleState{}
	now := time.Now()
	vs.UpdateOrion(func(o *state.OrionState) {
		o.SeenAt = now
		o.PackSeenAt = now
		o.RelayState = 1 << 3
	})
	c := NewClearer(bus, vs)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			f, err := bus.Receive()
			if err != nil {
				return
			}
			c.HandleFrame(f)
		}
	}()
	c.pollDTCs()
	_ = bus.Close()
	<-done

	o := vs.Snapshot().Orion
	if len(o.DTCs) != 1 || o.DTCs[0] != "P0ACA" {
		t.Fatalf("DTCs=%v", o.DTCs)
	}
	if DTCName(o.DTCs[0]) != "Charge Interlock Fault" {
		t.Fatalf("name=%q", DTCName(o.DTCs[0]))
	}
}
