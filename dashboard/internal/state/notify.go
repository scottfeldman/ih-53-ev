package state

import (
	"slices"
	"sync"
	"time"
)

// ChangeKind identifies which slice of VehicleState changed so SSE streams only
// re-render and push widgets affected by the incoming CAN/GPS update.
type ChangeKind uint32

const (
	ChangeOrion   ChangeKind = 1 << iota // Orion custom broadcasts (0x6B0..0x6B5) or BMS stale/fresh transition
	ChangeCells                          // Orion cell broadcast (0x36)
	ChangeCharger                        // TSM2500 charger status (0x18EBF340)
	ChangeHyper                          // HyPer X1 status (0x190..0x192)
	ChangeGPS                            // gpsd TPV/SKY update
	ChangeCAN                            // Raw CAN frame appended to ring buffer
)

// Subscription receives coalesced change notifications without ever blocking
// the CAN receive loop.
type Subscription struct {
	want ChangeKind
	mu   sync.Mutex
	mask ChangeKind
	ch   chan struct{}
}

// Ready is signaled whenever one or more wanted ChangeKinds occur.
func (s *Subscription) Ready() <-chan struct{} {
	return s.ch
}

// Drain returns and clears the accumulated ChangeKind mask since the last call.
func (s *Subscription) Drain() ChangeKind {
	s.mu.Lock()
	m := s.mask
	s.mask = 0
	s.mu.Unlock()
	return m
}

func (s *Subscription) deliver(kind ChangeKind) {
	if s.want&kind == 0 {
		return
	}
	s.mu.Lock()
	s.mask |= kind
	s.mu.Unlock()
	select {
	case s.ch <- struct{}{}:
	default:
	}
}

// Subscribe registers a listener for the given ChangeKind bitmask and returns
// an unsubscribe function that must be called when the stream closes.
func (s *VehicleState) Subscribe(want ChangeKind) (*Subscription, func()) {
	sub := &Subscription{
		want: want,
		ch:   make(chan struct{}, 1),
	}
	s.subMu.Lock()
	s.subs = append(s.subs, sub)
	s.subMu.Unlock()
	unsub := func() {
		s.subMu.Lock()
		for i, cur := range s.subs {
			if cur == sub {
				s.subs[i] = s.subs[len(s.subs)-1]
				s.subs[len(s.subs)-1] = nil
				s.subs = s.subs[:len(s.subs)-1]
				break
			}
		}
		s.subMu.Unlock()
	}
	return sub, unsub
}

func (s *VehicleState) notify(kind ChangeKind) {
	if kind == 0 {
		return
	}
	if kind&^ChangeCAN != 0 {
		s.seq.Add(1)
	}
	s.subMu.Lock()
	for _, sub := range s.subs {
		sub.deliver(kind)
	}
	s.subMu.Unlock()
}

func (c CellTap) freshAt(now time.Time, maxAge time.Duration) bool {
	return !c.SeenAt.IsZero() && now.Sub(c.SeenAt) <= maxAge
}

func (o OrionState) staleAt(now time.Time) bool {
	return o.SeenAt.IsZero() || now.Sub(o.SeenAt) > OrionStale
}

func (o OrionState) packStaleAt(now time.Time) bool {
	return o.PackSeenAt.IsZero() || now.Sub(o.PackSeenAt) > OrionStale
}

func (o OrionState) j1772StaleAt(now time.Time) bool {
	return o.J1772SeenAt.IsZero() || now.Sub(o.J1772SeenAt) > OrionStale
}

func (o OrionState) faultsStaleAt(now time.Time) bool {
	return o.FaultsSeenAt.IsZero() || now.Sub(o.FaultsSeenAt) > OrionStale
}

func (c ChargerState) staleAt(now time.Time) bool {
	return c.SeenAt.IsZero() || now.Sub(c.SeenAt) > ChargerStale
}

func (h HyperState) staleAt(now time.Time) bool {
	return h.SeenAt.IsZero() || now.Sub(h.SeenAt) > HyperStale
}

func (g GPSState) staleAt(now time.Time) bool {
	return g.SeenAt.IsZero() || now.Sub(g.SeenAt) > GPSStale
}

func orionFieldsEqual(a, b OrionState) bool {
	return a.SOCPct == b.SOCPct &&
		a.PackV == b.PackV &&
		a.PackA == b.PackA &&
		a.CCL == b.CCL &&
		a.DCL == b.DCL &&
		a.HighTempC == b.HighTempC &&
		a.LowTempC == b.LowTempC &&
		a.AvgTempC == b.AvgTempC &&
		a.PackAh == b.PackAh &&
		a.DODPct == b.DODPct &&
		a.SOHPct == b.SOHPct &&
		a.PackCycles == b.PackCycles &&
		a.PackOpenV == b.PackOpenV &&
		a.PackSummedV == b.PackSummedV &&
		a.PackResOhm == b.PackResOhm &&
		a.SupplyV == b.SupplyV &&
		a.RelayState == b.RelayState &&
		a.J1772PlugState == b.J1772PlugState &&
		a.J1772ACLimitA == b.J1772ACLimitA &&
		a.J1772ACPowerW == b.J1772ACPowerW &&
		a.J1772ACV == b.J1772ACV &&
		a.CellMinV == b.CellMinV &&
		a.CellMaxV == b.CellMaxV &&
		a.CellDeltaV == b.CellDeltaV &&
		a.CellModules == b.CellModules &&
		a.CellTaps == b.CellTaps &&
		slices.Equal(a.DTCs, b.DTCs)
}

func cellFieldsEqual(a, b CellTap) bool {
	return a.ID == b.ID &&
		a.VoltageV == b.VoltageV &&
		a.OpenVoltageV == b.OpenVoltageV &&
		a.ResistancemOhm == b.ResistancemOhm &&
		a.Shunting == b.Shunting
}

func cellsEqual(a, b []CellTap, now time.Time) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !cellFieldsEqual(a[i], b[i]) || a[i].freshAt(now, CellStale) != b[i].freshAt(now, CellStale) {
			return false
		}
	}
	return true
}

func chargerFieldsEqual(a, b ChargerState) bool {
	return a.OutputV == b.OutputV &&
		a.OutputA == b.OutputA &&
		a.TempC == b.TempC &&
		a.Charging == b.Charging &&
		a.BatteryConn == b.BatteryConn &&
		a.CommError == b.CommError &&
		a.HardwareError == b.HardwareError &&
		a.InputVoltageErr == b.InputVoltageErr &&
		a.HighTempProt == b.HighTempProt
}

func hyperFieldsEqual(a, b HyperState) bool {
	return a.MotorRPM == b.MotorRPM &&
		a.ThrottlePct == b.ThrottlePct &&
		a.FaultCode == b.FaultCode &&
		a.FaultLevel == b.FaultLevel &&
		a.InverterTempC == b.InverterTempC &&
		a.MotorTempC == b.MotorTempC &&
		a.DCBusV == b.DCBusV &&
		a.DCBusA == b.DCBusA &&
		a.SystemFlags == b.SystemFlags &&
		a.SpeedMPH == b.SpeedMPH &&
		a.KeySwitchV == b.KeySwitchV
}

func gpsFieldsEqual(a, b GPSState) bool {
	return a.SpeedMPH == b.SpeedMPH &&
		a.FixMode == b.FixMode &&
		a.Satellites == b.Satellites &&
		a.Connected == b.Connected
}
