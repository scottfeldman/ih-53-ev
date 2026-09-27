package state

import "testing"

func TestCANDumpNewestFirst(t *testing.T) {
	vs := &VehicleState{}
	vs.RecordCAN(0x6B0, false, []byte{1})
	vs.RecordCAN(0x6B1, false, []byte{2, 3})
	frames, total, _ := vs.CANDump()
	if total != 2 || len(frames) != 2 {
		t.Fatalf("n=%d total=%d", len(frames), total)
	}
	if frames[0].ID != 0x6B1 || frames[1].ID != 0x6B0 {
		t.Fatalf("order %X %X", frames[0].ID, frames[1].ID)
	}
	if frames[0].Len != 2 || frames[0].Data[1] != 3 {
		t.Fatalf("data %+v", frames[0])
	}
}

func TestCANDumpWrap(t *testing.T) {
	vs := &VehicleState{}
	for i := 0; i < canLogCap+5; i++ {
		vs.RecordCAN(uint32(i), false, []byte{byte(i)})
	}
	frames, total, _ := vs.CANDump()
	if total != uint64(canLogCap+5) {
		t.Fatalf("total=%d", total)
	}
	if len(frames) != canLogCap {
		t.Fatalf("len=%d", len(frames))
	}
	if frames[0].ID != uint32(canLogCap+4) {
		t.Fatalf("newest=%X", frames[0].ID)
	}
}
