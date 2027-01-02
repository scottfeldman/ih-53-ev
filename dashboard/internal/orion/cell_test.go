package orion

import (
	"encoding/binary"
	"testing"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/canbus"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

func TestDecodeCellBroadcast(t *testing.T) {
	d := NewDecoder(testBroadcastMap(t))
	vs := &state.VehicleState{}
	in := state.CellTap{
		ID: 22, VoltageV: 4.0500, OpenVoltageV: 4.0600,
		ResistancemOhm: 1.25, Shunting: true,
	}
	if !d.Apply(vs, canbus.Frame{ID: 0x36, Data: encodeCellBroadcast(0x36, in)}) {
		t.Fatal("decode failed")
	}
	out := vs.Snapshot().Orion.Cells[22]
	if out.VoltageV < 4.049 || out.VoltageV > 4.051 {
		t.Errorf("V=%v", out.VoltageV)
	}
	if out.OpenVoltageV < 4.059 || out.OpenVoltageV > 4.061 {
		t.Errorf("open V=%v", out.OpenVoltageV)
	}
	if !out.Shunting {
		t.Error("expected shunt")
	}
	if out.ResistancemOhm < 1.2 || out.ResistancemOhm > 1.3 {
		t.Errorf("IR=%v", out.ResistancemOhm)
	}
}

func TestCellBroadcastBadChecksum(t *testing.T) {
	d := NewDecoder(testBroadcastMap(t))
	data := encodeCellBroadcast(0x36, state.CellTap{ID: 1, VoltageV: 3.95})
	data[7] ^= 0xFF
	if d.Apply(&state.VehicleState{}, canbus.Frame{ID: 0x36, Data: data}) {
		t.Fatal("bad checksum should fail")
	}
}

func TestDecoderAppliesCellBroadcast(t *testing.T) {
	m := testBroadcastMap(t)
	d := NewDecoder(m)
	vs := &state.VehicleState{}
	for i := 0; i < 30; i++ {
		c := state.CellTap{ID: uint8(i), VoltageV: 3.90 + float64(i)*0.001, OpenVoltageV: 3.91}
		f := canbus.Frame{ID: 0x36, Data: encodeCellBroadcast(0x36, c)}
		if !d.Apply(vs, f) {
			t.Fatalf("apply cell %d", i)
		}
	}
	snap := vs.Snapshot()
	if len(snap.Orion.Cells) != 30 {
		t.Fatalf("cells=%d", len(snap.Orion.Cells))
	}
	if snap.Orion.CellModules != 5 || snap.Orion.CellTaps != 6 {
		t.Errorf("layout %d×%d", snap.Orion.CellModules, snap.Orion.CellTaps)
	}
	if snap.Orion.CellMinV > snap.Orion.CellMaxV {
		t.Errorf("min/max inverted")
	}
	if snap.Orion.Cells[0].VoltageV < 3.89 {
		t.Errorf("cell0=%v", snap.Orion.Cells[0].VoltageV)
	}
}

// encodeCellBroadcast builds a frame with a valid checksum.
func encodeCellBroadcast(canID uint32, cell state.CellTap) []byte {
	data := make([]byte, 8)
	data[0] = cell.ID
	binary.BigEndian.PutUint16(data[1:3], uint16(cell.VoltageV/0.0001+0.5))
	ir := uint16(cell.ResistancemOhm/0.01 + 0.5)
	if ir > 0x7FFF {
		ir = 0x7FFF
	}
	if cell.Shunting {
		ir |= 0x8000
	}
	binary.BigEndian.PutUint16(data[3:5], ir)
	binary.BigEndian.PutUint16(data[5:7], uint16(cell.OpenVoltageV/0.0001+0.5))
	sum := int(canID) + 8
	for i := 0; i < 7; i++ {
		sum += int(data[i])
	}
	data[7] = byte(sum & 0xFF)
	return data
}
