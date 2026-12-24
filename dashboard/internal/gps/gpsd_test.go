package gps

import (
	"math"
	"testing"
	"time"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

func TestApplyLineTPVAndSKY(t *testing.T) {
	vs := &state.VehicleState{}
	now := time.Now()

	if !ApplyLine(vs, []byte(`{"class":"SKY","uSat":8}`), now) {
		t.Fatal("SKY not applied")
	}
	if !ApplyLine(vs, []byte(`{"class":"TPV","mode":3,"speed":13.4112}`), now) {
		t.Fatal("TPV not applied")
	}

	snap := vs.Snapshot()
	if !snap.GPS.HasFix() {
		t.Fatal("expected GPS fix")
	}
	if snap.GPS.Satellites != 8 {
		t.Errorf("sats=%d", snap.GPS.Satellites)
	}
	if math.Abs(snap.GPS.SpeedMPH-30.0) > 0.05 {
		t.Errorf("mph=%v want ~30.0", snap.GPS.SpeedMPH)
	}
	mph, src, ok := snap.Speed()
	if !ok || src != "GPS" || math.Abs(mph-30.0) > 0.05 {
		t.Errorf("Speed()=%v,%q,%v", mph, src, ok)
	}
}

func TestApplyLineNoFixFallsBackToHyper(t *testing.T) {
	vs := &state.VehicleState{}
	now := time.Now()
	ApplyLine(vs, []byte(`{"class":"TPV","mode":1}`), now)
	vs.UpdateHyper(func(h *state.HyperState) {
		h.SpeedMPH = 22.5
		h.SeenAt = now
	})
	mph, src, ok := vs.Snapshot().Speed()
	if !ok || src != "X1" || mph != 22.5 {
		t.Fatalf("Speed()=%v,%q,%v want 22.5,X1,true", mph, src, ok)
	}
}

func TestApplyLineLowSpeedJitterClampsZero(t *testing.T) {
	vs := &state.VehicleState{}
	now := time.Now()
	ApplyLine(vs, []byte(`{"class":"TPV","mode":3,"speed":0.05}`), now)
	if got := vs.Snapshot().GPS.SpeedMPH; got != 0 {
		t.Fatalf("got %v want 0", got)
	}
	// 0.9 m/s is about 2.0 mph, inside the stationary GPS noise band.
	ApplyLine(vs, []byte(`{"class":"TPV","mode":3,"speed":0.9}`), now)
	if got := vs.Snapshot().GPS.SpeedMPH; got != 0 {
		t.Fatalf("stationary noise got %v want 0", got)
	}
	ApplyLine(vs, []byte(`{"class":"TPV","mode":3,"speed":2.0}`), now)
	if got := vs.Snapshot().GPS.SpeedMPH; got < 4 {
		t.Fatalf("moving speed got %v, want it kept", got)
	}
}

func TestConnectedWithoutPuckFallsBackToHyper(t *testing.T) {
	vs := &state.VehicleState{}
	now := time.Now()
	// gpsd running with no BU-353N attached: Connected=true, no TPV received.
	vs.UpdateGPS(func(g *state.GPSState) { g.Connected = true })
	vs.UpdateHyper(func(h *state.HyperState) {
		h.SpeedMPH = 34.0
		h.SeenAt = now
	})
	snap := vs.Snapshot()
	if !snap.GPS.Stale() || snap.GPS.HasFix() {
		t.Fatalf("expected stale/no-fix GPS when no puck attached: %+v", snap.GPS)
	}
	mph, src, ok := snap.Speed()
	if !ok || src != "X1" || mph != 34.0 {
		t.Fatalf("Speed()=%v,%q,%v want 34,X1,true", mph, src, ok)
	}
}
