package state

import (
	"testing"
	"time"
)

func TestNotifyOnlyOnActualChange(t *testing.T) {
	vs := &VehicleState{}
	sub, unsub := vs.Subscribe(ChangeOrion | ChangeCells | ChangeCharger | ChangeHyper | ChangeGPS | ChangeCAN)
	defer unsub()

	now := time.Now()
	vs.UpdateOrion(func(o *OrionState) {
		o.PackV = 120.0
		o.PackA = 10.0
		o.SOCPct = 80.0
		o.SeenAt = now
		o.PackSeenAt = now
	})
	select {
	case <-sub.Ready():
		if got := sub.Drain(); got != ChangeOrion {
			t.Fatalf("first UpdateOrion got %v want ChangeOrion", got)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("expected notification on first UpdateOrion")
	}
	seq1 := vs.Snapshot().Seq

	// Same values, newer timestamps -> must NOT notify or bump Seq.
	vs.UpdateOrion(func(o *OrionState) {
		o.PackV = 120.0
		o.PackA = 10.0
		o.SOCPct = 80.0
		o.SeenAt = time.Now()
		o.PackSeenAt = time.Now()
	})
	select {
	case <-sub.Ready():
		t.Fatalf("unexpected notification on unchanged UpdateOrion: %v", sub.Drain())
	case <-time.After(20 * time.Millisecond):
	}
	if got := vs.Snapshot().Seq; got != seq1 {
		t.Fatalf("Seq changed on identical Orion update: %d -> %d", seq1, got)
	}

	// Cell broadcast updates ChangeCells only (Orion is already fresh).
	vs.UpdateOrionCell(0, func(o *OrionState) {
		o.Cells = make([]CellTap, 6)
		o.CellModules = 1
		o.CellTaps = 6
		o.Cells[0] = CellTap{ID: 0, VoltageV: 3.95, OpenVoltageV: 3.96, SeenAt: time.Now()}
		o.CellMinV, o.CellMaxV = 3.95, 3.95
		o.SeenAt = time.Now()
	})
	select {
	case <-sub.Ready():
		if got := sub.Drain(); got != ChangeCells {
			t.Fatalf("cell update while Orion fresh got %v want ChangeCells", got)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("expected ChangeCells notification")
	}

	// Repeating the exact same cell tap -> must NOT notify.
	vs.UpdateOrionCell(0, func(o *OrionState) {
		o.Cells[0] = CellTap{ID: 0, VoltageV: 3.95, OpenVoltageV: 3.96, SeenAt: time.Now()}
		o.SeenAt = time.Now()
	})
	select {
	case <-sub.Ready():
		t.Fatalf("unexpected notification on unchanged cell tap: %v", sub.Drain())
	case <-time.After(20 * time.Millisecond):
	}

	// Hyper update -> ChangeHyper only, unchanged repeat -> silent.
	vs.UpdateHyper(func(h *HyperState) {
		h.MotorRPM = 1200
		h.SeenAt = time.Now()
	})
	select {
	case <-sub.Ready():
		if got := sub.Drain(); got != ChangeHyper {
			t.Fatalf("hyper update got %v want ChangeHyper", got)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("expected ChangeHyper notification")
	}
	vs.UpdateHyper(func(h *HyperState) {
		h.MotorRPM = 1200
		h.SeenAt = time.Now()
	})
	select {
	case <-sub.Ready():
		t.Fatalf("unexpected notification on unchanged hyper: %v", sub.Drain())
	case <-time.After(20 * time.Millisecond):
	}

	// Stale -> fresh with identical data MUST notify.
	vs.UpdateHyper(func(h *HyperState) {
		h.SeenAt = time.Now().Add(-HyperStale - time.Second)
	})
	select {
	case <-sub.Ready():
		_ = sub.Drain()
	case <-time.After(100 * time.Millisecond):
		t.Fatal("expected notification when hyper became stale")
	}
	vs.UpdateHyper(func(h *HyperState) {
		h.MotorRPM = 1200
		h.SeenAt = time.Now()
	})
	select {
	case <-sub.Ready():
		if got := sub.Drain(); got != ChangeHyper {
			t.Fatalf("stale->fresh hyper got %v want ChangeHyper", got)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("expected notification when hyper became fresh again")
	}

	// RecordCAN notifies ChangeCAN without bumping telemetry Seq.
	seqBeforeCAN := vs.Snapshot().Seq
	vs.RecordCAN(0x6B0, false, []byte{1, 2, 3, 4})
	select {
	case <-sub.Ready():
		if got := sub.Drain(); got != ChangeCAN {
			t.Fatalf("RecordCAN got %v want ChangeCAN", got)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("expected ChangeCAN notification")
	}
	if got := vs.Snapshot().Seq; got != seqBeforeCAN {
		t.Fatalf("RecordCAN should not bump telemetry Seq: %d -> %d", seqBeforeCAN, got)
	}

	// Unsubscribe stops delivery.
	unsub()
	vs.UpdateGPS(func(g *GPSState) {
		g.SpeedMPH = 30
		g.FixMode = 3
		g.SeenAt = time.Now()
	})
	select {
	case <-sub.Ready():
		t.Fatal("unsubscribed listener should not receive events")
	case <-time.After(20 * time.Millisecond):
	}
}
