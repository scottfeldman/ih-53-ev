package orion

import (
	"testing"
)

func TestFormatDTC(t *testing.T) {
	if got := FormatDTC(0x0A, 0xCA); got != "P0ACA" {
		t.Fatalf("P0ACA got %s", got)
	}
	if got := FormatDTC(0x0A, 0x01); got != "P0A01" {
		t.Fatalf("P0A01 got %s", got)
	}
	if got := FormatDTC(0xC1, 0x00); got != "U0100" {
		t.Fatalf("U0100 got %s", got)
	}
}

func TestDTCLabelInterlock(t *testing.T) {
	if got := DTCLabel("P0ACA"); got != "P0ACA · Charge Interlock Fault" {
		t.Fatalf("label %q", got)
	}
}

func TestParseDTCPayload(t *testing.T) {
	codes, err := ParseDTCPayload([]byte{0x43, 0x02, 0x0A, 0x01, 0x0A, 0x02}, 0x43)
	if err != nil {
		t.Fatal(err)
	}
	if len(codes) != 2 || codes[0] != "P0A01" || codes[1] != "P0A02" {
		t.Fatalf("got %v", codes)
	}
	empty, err := ParseDTCPayload([]byte{0x43, 0x00}, 0x43)
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty got %v %v", empty, err)
	}
	one, err := ParseDTCPayload([]byte{0x43, 0x01, 0x0A, 0xCA}, 0x43)
	if err != nil || len(one) != 1 || one[0] != "P0ACA" {
		t.Fatalf("interlock got %v %v", one, err)
	}
}
