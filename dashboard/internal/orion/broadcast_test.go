package orion

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/canbus"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
	"gopkg.in/yaml.v3"
)

func testBroadcastMap(t *testing.T) *BroadcastMap {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	path := filepath.Join(filepath.Dir(file), "..", "..", "canmap.yaml")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var root struct {
		Orion BroadcastMap `yaml:"orion"`
	}
	if err := yaml.Unmarshal(b, &root); err != nil {
		t.Fatal(err)
	}
	if err := root.Orion.Normalize(); err != nil {
		t.Fatal(err)
	}
	return &root.Orion
}

func TestBroadcastDrive(t *testing.T) {
	d := NewDecoder(testBroadcastMap(t))
	vs := &state.VehicleState{}
	data := make([]byte, 8)
	binary.BigEndian.PutUint16(data[0:2], uint16(int16(420)))
	binary.BigEndian.PutUint16(data[2:4], 1184)
	data[4] = 146 // 73% at 0.5%/bit

	if !d.Apply(vs, canbus.Frame{ID: 0x6B0, Data: data}) {
		t.Fatal("apply")
	}
	o := vs.Snapshot().Orion
	if o.SOCPct != 73 {
		t.Errorf("SOC=%v", o.SOCPct)
	}
	if o.PackV < 118.3 || o.PackV > 118.5 {
		t.Errorf("V=%v", o.PackV)
	}
	if o.PackA != 42 {
		t.Errorf("A=%v", o.PackA)
	}
}

func TestBroadcastLimits(t *testing.T) {
	d := NewDecoder(testBroadcastMap(t))
	vs := &state.VehicleState{}

	lim := make([]byte, 8)
	binary.BigEndian.PutUint16(lim[0:2], 400)
	binary.BigEndian.PutUint16(lim[2:4], 28)
	lim[4] = 24
	if !d.Apply(vs, canbus.Frame{ID: 0x6B1, Data: lim}) {
		t.Fatal("6B1")
	}

	o := vs.Snapshot().Orion
	if o.DCL != 400 {
		t.Errorf("DCL=%v", o.DCL)
	}
	if o.HighTempC != 28 {
		t.Errorf("high=%v", o.HighTempC)
	}
	if o.LowTempC != 24 {
		t.Errorf("low=%v", o.LowTempC)
	}
}

func TestUnknownID(t *testing.T) {
	d := NewDecoder(testBroadcastMap(t))
	vs := &state.VehicleState{}
	if d.Apply(vs, canbus.Frame{ID: 0x7E3, Data: make([]byte, 8)}) {
		t.Fatal("must ignore OBD2 IDs")
	}
}
