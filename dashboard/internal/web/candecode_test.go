package web

import (
	"encoding/binary"
	"testing"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/orion"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

func TestDecode6B0Pack(t *testing.T) {
	var f state.CANFrame
	f.ID = 0x6B0
	f.Len = 8
	binary.BigEndian.PutUint16(f.Data[0:2], uint16(int16(420)))
	binary.BigEndian.PutUint16(f.Data[2:4], 1184)
	f.Data[4] = 146
	got := decodeCAN(f)
	if got != "pack  42.0 A  118.4 V  SOC 73%" {
		t.Fatalf("%q", got)
	}
}

func TestDecode6B1Limits(t *testing.T) {
	var f state.CANFrame
	f.ID = 0x6B1
	f.Len = 8
	copy(f.Data[:], []byte{0x01, 0x0D, 0x00, 0x2F, 0x10, 0x10, 0x00, 0x16})
	got := decodeCAN(f)
	if got != "DCL 269 A  CCL 47 A  T 16…16 °C" {
		t.Fatalf("%q", got)
	}
}

func TestDecode6B2Health(t *testing.T) {
	var f state.CANFrame
	f.ID = 0x6B2
	f.Len = 8
	copy(f.Data[:], []byte{0x00, 0x54, 0x5E, 0x64, 0x00, 0x00, 0x10, 0x26})
	got := decodeCAN(f)
	if got != "Ah 8.4  DOD 47%  SOH 100%  cycles 0  Tavg 16°C" {
		t.Fatalf("%q", got)
	}
}

func TestDecode6B3Voltages(t *testing.T) {
	var f state.CANFrame
	f.ID = 0x6B3
	f.Len = 8
	copy(f.Data[:], []byte{0x00, 0xED, 0x09, 0x42, 0x00, 0x04, 0x6E, 0xAA})
	got := decodeCAN(f)
	if got != "open 23.7 V  sum 23.70 V  R 0.004 Ω  12V 11.0 V" {
		t.Fatalf("%q", got)
	}
}

func TestDecode6B4J1772(t *testing.T) {
	var f state.CANFrame
	f.ID = 0x6B4
	f.Len = 8
	copy(f.Data[:], []byte{0x04, 0x00, 0x20, 0x1E, 0x00, 0x09, 0x60, 0x00})
	got := decodeCAN(f)
	if got != "J1772  S4 charging  32 A  7680 W  240.0 V" {
		t.Fatalf("%q", got)
	}
}

func TestDecodeCell(t *testing.T) {
	var f state.CANFrame
	f.ID = 0x36
	f.Len = 8
	c := state.CellTap{ID: 12, VoltageV: 3.95, OpenVoltageV: 3.96, ResistancemOhm: 0.8}
	copy(f.Data[:], orion.EncodeCellBroadcast(0x36, c))
	got := decodeCAN(f)
	if got == "" || got == "cell broadcast (bad checksum)" {
		t.Fatalf("%q", got)
	}
}
