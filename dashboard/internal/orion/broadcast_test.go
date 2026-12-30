package orion

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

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
	binary.BigEndian.PutUint16(data[5:7], 0x01B7)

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
	if !o.DischargeRelay() || !o.ChargeRelay() || !o.ChargerSafety() || !o.AlwaysOn() || !o.IsChargingInput() || o.MILActive() {
		t.Errorf("relay bit helpers wrong for 0x%04X", o.RelayState)
	}
	if o.PackSeenAt.IsZero() {
		t.Error("PackSeenAt not set")
	}
}

func TestBroadcastJ1772(t *testing.T) {
	d := NewDecoder(testBroadcastMap(t))
	vs := &state.VehicleState{}
	data := make([]byte, 8)
	data[0] = 4 // Charging
	binary.BigEndian.PutUint16(data[1:3], 32)
	binary.BigEndian.PutUint16(data[3:5], 7680)
	binary.BigEndian.PutUint16(data[5:7], 2400) // 240.0 V
	if !d.Apply(vs, canbus.Frame{ID: 0x6B4, Data: data}) {
		t.Fatal("6B4")
	}
	o := vs.Snapshot().Orion
	if o.J1772Stale() {
		t.Error("J1772 should be fresh")
	}
	if o.J1772PlugState != 4 {
		t.Errorf("plug=%d", o.J1772PlugState)
	}
	if o.J1772ACLimitA != 32 {
		t.Errorf("acA=%v", o.J1772ACLimitA)
	}
	if o.J1772ACPowerW != 7680 {
		t.Errorf("acW=%v", o.J1772ACPowerW)
	}
	if o.J1772ACV < 239.9 || o.J1772ACV > 240.1 {
		t.Errorf("acV=%v", o.J1772ACV)
	}
}

func TestBroadcastLimits(t *testing.T) {
	d := NewDecoder(testBroadcastMap(t))
	vs := &state.VehicleState{}

	lim := make([]byte, 8)
	binary.BigEndian.PutUint16(lim[0:2], 269)
	binary.BigEndian.PutUint16(lim[2:4], 47)
	lim[4] = 16
	lim[5] = 16
	if !d.Apply(vs, canbus.Frame{ID: 0x6B1, Data: lim}) {
		t.Fatal("6B1")
	}

	o := vs.Snapshot().Orion
	if o.DCL != 269 {
		t.Errorf("DCL=%v", o.DCL)
	}
	if o.CCL != 47 {
		t.Errorf("CCL=%v", o.CCL)
	}
	if o.HighTempC != 16 {
		t.Errorf("high=%v", o.HighTempC)
	}
	if o.LowTempC != 16 {
		t.Errorf("low=%v", o.LowTempC)
	}
	if o.AvgTempC != 16 {
		t.Errorf("avg=%v", o.AvgTempC)
	}
	if !o.PackStale() {
		t.Error("0x6B1 must not mark pack V/A/SOC as fresh")
	}
}

func TestBroadcastHealthAndVoltages(t *testing.T) {
	d := NewDecoder(testBroadcastMap(t))
	vs := &state.VehicleState{}

	health := make([]byte, 8)
	binary.BigEndian.PutUint16(health[0:2], 84) // 8.4 Ah
	health[2] = 94                              // 47% DOD
	health[3] = 100                             // SOH
	binary.BigEndian.PutUint16(health[4:6], 0)
	health[6] = 16
	if !d.Apply(vs, canbus.Frame{ID: 0x6B2, Data: health}) {
		t.Fatal("6B2")
	}

	volt := make([]byte, 8)
	binary.BigEndian.PutUint16(volt[0:2], 237)  // 23.7 V open
	binary.BigEndian.PutUint16(volt[2:4], 2370) // 23.70 V summed
	binary.BigEndian.PutUint16(volt[4:6], 4)    // 0.004 ohm
	volt[6] = 110                               // 11.0 V
	if !d.Apply(vs, canbus.Frame{ID: 0x6B3, Data: volt}) {
		t.Fatal("6B3")
	}

	o := vs.Snapshot().Orion
	if o.PackAh < 8.3 || o.PackAh > 8.5 {
		t.Errorf("Ah=%v", o.PackAh)
	}
	if o.DODPct != 47 {
		t.Errorf("DOD=%v", o.DODPct)
	}
	if o.SOHPct != 100 {
		t.Errorf("SOH=%v", o.SOHPct)
	}
	if o.PackCycles != 0 {
		t.Errorf("cycles=%v", o.PackCycles)
	}
	if o.AvgTempC != 16 {
		t.Errorf("avg=%v", o.AvgTempC)
	}
	if o.PackOpenV < 23.6 || o.PackOpenV > 23.8 {
		t.Errorf("open=%v", o.PackOpenV)
	}
	if o.PackSummedV < 23.69 || o.PackSummedV > 23.71 {
		t.Errorf("sum=%v", o.PackSummedV)
	}
	if o.PackResOhm < 0.0039 || o.PackResOhm > 0.0041 {
		t.Errorf("R=%v", o.PackResOhm)
	}
	if o.SupplyV < 10.9 || o.SupplyV > 11.1 {
		t.Errorf("12V=%v", o.SupplyV)
	}
}

func TestUnknownID(t *testing.T) {
	d := NewDecoder(testBroadcastMap(t))
	vs := &state.VehicleState{}
	if d.Apply(vs, canbus.Frame{ID: 0x7E3, Data: make([]byte, 8)}) {
		t.Fatal("must ignore OBD2 IDs")
	}
}

func TestBroadcastTroubleCodes(t *testing.T) {
	d := NewDecoder(testBroadcastMap(t))
	vs := &state.VehicleState{}
	apply := func(data ...byte) []string {
		t.Helper()
		if !d.Apply(vs, canbus.Frame{ID: 0x6B5, Data: data}) {
			t.Fatal("6B5")
		}
		return vs.Snapshot().Orion.DTCs
	}

	// P0A07 is DTC Status #1 bit 1, P0A06 is DTC Status #2 bit 16.
	got := apply(0x00, 0x01, 0x80, 0x00, 0x01, 0, 0, 0)
	want := []string{
		"P0A07 · Discharge Limit Enforcement Fault",
		"P0A06 · Charge Limit Enforcement Fault",
		"P0ACA · Charge Interlock Fault",
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %v", got)
	}
	if !vs.Snapshot().AnyFault() {
		t.Fatal("active code should be a fault")
	}
	if got := apply(0, 0, 0, 0, 0, 0, 0, 0); len(got) != 0 {
		t.Fatalf("cleared codes still shown: %v", got)
	}
	if vs.Snapshot().AnyFault() {
		t.Fatal("no fault expected")
	}
	if got := apply(0x07, 0xFF, 0xFF, 0xFF, 0x01, 0, 0, 0); len(got) != 28 {
		t.Fatalf("%d codes, want 28", len(got))
	}

	// Codes must not outlive the broadcast.
	vs.UpdateOrion(func(o *state.OrionState) { o.FaultsSeenAt = time.Now().Add(-time.Minute) })
	if vs.Snapshot().AnyFault() {
		t.Fatal("stale codes should not count as a fault")
	}
}
