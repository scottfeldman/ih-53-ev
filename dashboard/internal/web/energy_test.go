package web

import (
	"testing"
	"time"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

func TestDiagnoseEnergyModes(t *testing.T) {
	now := time.Now()
	live := func() state.Snapshot {
		return state.Snapshot{
			Orion: state.OrionState{
				SOCPct: 60, PackV: 120, PackA: 0,
				SeenAt: now, PackSeenAt: now,
			},
			Hyper: state.HyperState{SeenAt: now},
		}
	}

	idle := diagnoseEnergy(live())
	if idle.Mode != energyIdle || idle.Badge != "IDLE" {
		t.Fatalf("idle got %+v", idle)
	}

	drive := live()
	drive.Orion.PackA = 80
	drive.Hyper.MotorRPM = 1800
	d := diagnoseEnergy(drive)
	if d.Mode != energyDrive || !d.Moving {
		t.Fatalf("drive got %+v", d)
	}

	regen := live()
	regen.Orion.PackA = -25
	regen.Hyper.MotorRPM = 1600
	r := diagnoseEnergy(regen)
	if r.Mode != energyRegen {
		t.Fatalf("regen got %+v", r)
	}

	chg := live()
	chg.Orion.PackA = -18
	chg.Orion.J1772PlugState = 4
	chg.Orion.J1772SeenAt = now
	chg.Hyper = state.HyperState{}
	c := diagnoseEnergy(chg)
	if c.Mode != energyCharge || !c.X1Offline {
		t.Fatalf("charge got %+v", c)
	}

	bench := live()
	bench.Orion.PackA = -3
	bench.Hyper = state.HyperState{} // X1 offline
	b := diagnoseEnergy(bench)
	if b.Mode != energyCharge {
		t.Fatalf("bench charge got %+v", b)
	}

	stale := diagnoseEnergy(state.Snapshot{})
	if stale.Badge != "NO DATA" || stale.Mode != energyIdle {
		t.Fatalf("stale got %+v", stale)
	}

	always := live()
	always.Orion.RelayState = 1 << 5 // Always-On Power, Discharge Enable off
	if diagnoseEnergy(always).DCDC {
		t.Fatal("DC-DC must stay off when Discharge Enable is off")
	}
	charge := live()
	charge.Orion.RelayState = (1 << 5) | (1 << 0) // Always-On + Discharge Enable, READY off
	if !diagnoseEnergy(charge).DCDC {
		t.Fatal("DC-DC must run when K4 coil is Always-On Power and Discharge Enable")
	}
	readyOnly := live()
	readyOnly.Orion.RelayState = (1 << 5) | (1 << 6) // Always-On + READY, Discharge Enable off
	if diagnoseEnergy(readyOnly).DCDC {
		t.Fatal("DC-DC must stay off when Discharge Enable is off")
	}
}
