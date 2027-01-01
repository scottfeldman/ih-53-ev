package state

import "time"

const CANLogCap = 32
const canLogCap = CANLogCap

// CANFrame is one received bus frame for the live dump tab.
type CANFrame struct {
	At   time.Time
	ID   uint32
	Ext  bool
	Len  int
	Data [8]byte
}

func (s *VehicleState) RecordCAN(id uint32, ext bool, data []byte) {
	now := time.Now()
	var row CANFrame
	row.At = now
	row.ID = id
	row.Ext = ext
	n := len(data)
	if n > 8 {
		n = 8
	}
	row.Len = n
	copy(row.Data[:], data[:n])

	s.mu.Lock()
	s.canLog[s.canHead] = row
	s.canHead = (s.canHead + 1) % canLogCap
	if s.canN < canLogCap {
		s.canN++
	}
	s.canTotal++
	s.mu.Unlock()
}

// CANDump is newest-first frames plus totals for the CAN tab.
func (s *VehicleState) CANDump() (frames []CANFrame, total uint64, hz float64) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	frames = make([]CANFrame, s.canN)
	for i := 0; i < s.canN; i++ {
		idx := (s.canHead - 1 - i + canLogCap) % canLogCap
		frames[i] = s.canLog[idx]
	}
	cutoff := time.Now().Add(-time.Second)
	for _, f := range frames {
		if f.At.After(cutoff) {
			hz++
		}
	}
	return frames, s.canTotal, hz
}
