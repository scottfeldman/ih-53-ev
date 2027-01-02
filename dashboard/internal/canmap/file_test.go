package canmap

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

var path = filepath.Join("..", "..", "canmap.yaml")

func load(t *testing.T) *File {
	t.Helper()
	m, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func describe(t *testing.T, f state.CANFrame) string {
	t.Helper()
	return load(t).Describe(f.ID, f.Ext, f.Data[:f.Len])
}

func TestDecode6B0Pack(t *testing.T) {
	var f state.CANFrame
	f.ID = 0x6B0
	f.Len = 8
	binary.BigEndian.PutUint16(f.Data[0:2], uint16(int16(420)))
	binary.BigEndian.PutUint16(f.Data[2:4], 1184)
	f.Data[4] = 146
	got := describe(t, f)
	if got != "pack  42.0 A  118.4 V  SOC 73%  rel 0x0000" {
		t.Fatalf("%q", got)
	}
}

func TestDecode6B1Limits(t *testing.T) {
	var f state.CANFrame
	f.ID = 0x6B1
	f.Len = 8
	copy(f.Data[:], []byte{0x01, 0x0D, 0x00, 0x2F, 0x10, 0x10, 0x00, 0x16})
	got := describe(t, f)
	if got != "DCL 269 A  CCL 47 A  T 16…16 °C" {
		t.Fatalf("%q", got)
	}
}

func TestDecode6B2Health(t *testing.T) {
	var f state.CANFrame
	f.ID = 0x6B2
	f.Len = 8
	copy(f.Data[:], []byte{0x00, 0x54, 0x5E, 0x64, 0x00, 0x00, 0x10, 0x26})
	got := describe(t, f)
	if got != "Ah 8.4  DOD 47%  SOH 100%  cycles 0  Tavg 16°C" {
		t.Fatalf("%q", got)
	}
}

func TestDecode6B3Voltages(t *testing.T) {
	var f state.CANFrame
	f.ID = 0x6B3
	f.Len = 8
	copy(f.Data[:], []byte{0x00, 0xED, 0x09, 0x42, 0x00, 0x04, 0x6E, 0xAA})
	got := describe(t, f)
	if got != "open 23.7 V  sum 23.70 V  R 0.004 Ω  12V 11.0 V" {
		t.Fatalf("%q", got)
	}
}

func TestDecode6B4J1772(t *testing.T) {
	var f state.CANFrame
	f.ID = 0x6B4
	f.Len = 8
	copy(f.Data[:], []byte{0x04, 0x00, 0x20, 0x1E, 0x00, 0x09, 0x60, 0x00})
	got := describe(t, f)
	if got != "J1772  S4 charging  32 A  7680 W  240.0 V" {
		t.Fatalf("%q", got)
	}
}

func TestDecodeCell(t *testing.T) {
	var f state.CANFrame
	f.ID = 0x36
	f.Len = 8
	copy(f.Data[:], []byte{12, 0x9A, 0x4C, 0x80, 0x50, 0x9A, 0xB0, 0x4A})
	if got := describe(t, f); got != "cell 12  3.950 V  0.80 mΩ  shunt" {
		t.Fatalf("%q", got)
	}
	f.Data[7]++
	if got := describe(t, f); got != "bad checksum" {
		t.Fatalf("%q", got)
	}
}

func TestDescribeOtherFrames(t *testing.T) {
	m := load(t)
	for _, c := range []struct {
		id   uint32
		ext  bool
		data []byte
		want string
	}{
		{0x190, false, []byte{0x3A, 0x07, 35, 0, 0, 88, 82, 0}, "X1  1850 rpm  thr 35%  inv 48°C  mot 42°C"},
		{0x191, false, []byte{0x9A, 0x04, 0x9F, 0x01, 0, 2, 0, 0}, "X1  bus 117.8 V  41.5 A"},
		{0x192, false, []byte{0x1C, 0x01, 0xEC, 0x04, 0, 0, 0, 0}, "X1  28.4 mph  key 12.60 V"},
		{0x18EBF340, true, []byte{0, 0, 0x9C, 0x04, 0x0F, 0x7D, 80, 0}, "TSM2500  charging  118.0 V  1.5 A  40°C"},
		{0x18E540F3, true, nil, "BMS→charger setpoint"},
		{0x76, false, nil, "thermistor broadcast"},
		{0x7E3, false, nil, "OBD2 request"},
		{0x7EB, false, nil, "OBD2 reply"},
		{0x6B5, false, []byte{0, 1, 0, 0x10, 1, 0, 0, 0}, "DTC  P0A07 P0A04 P0ACA"},
		{0x6B5, false, make([]byte, 8), "DTC  none"},
		{0x123, false, nil, ""},
	} {
		if got := m.Describe(c.id, c.ext, c.data); got != c.want {
			t.Errorf("0x%X: %q, want %q", c.id, got, c.want)
		}
	}
}

func TestLoadRejectsMistakes(t *testing.T) {
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]string{
		{"name: soc_pct,", "name: soc_pc,"},
		{"stale_timeout_ms: 1000", "stale_timeout: 1000"},
		{"id: 0x6B1", "id: 0x6B0"},
		{"bit: 10", "bit: 16"},
		{"{dcl:d}", "{dlc:d}"},
	} {
		bad := strings.Replace(string(b), c[0], c[1], 1)
		if bad == string(b) {
			t.Fatalf("%q not in canmap.yaml", c[0])
		}
		p := filepath.Join(t.TempDir(), "canmap.yaml")
		if err := os.WriteFile(p, []byte(bad), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(p); err == nil {
			t.Errorf("%q should be rejected", c[1])
		} else {
			t.Log(err)
		}
	}
}
