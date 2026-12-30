package state

import (
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// CAN data older than this is shown as no data. main sets these from the
// stale_timeout_ms values in canmap.yaml before anything reads them.
var (
	OrionStale   = 2 * time.Second
	ChargerStale = 2 * time.Second
	HyperStale   = 1 * time.Second
	CellStale    = 3 * time.Second
)

const GPSStale = 3 * time.Second

// Flags in OrionState.RelayState. These are the dashboard's own; the decoder
// sets them from the bit positions in canmap.yaml.
const (
	RelayDischarge     uint16 = 1 << 0
	RelayCharge        uint16 = 1 << 1
	RelayChargerSafety uint16 = 1 << 2
	RelayMIL           uint16 = 1 << 3
	RelayAlwaysOn      uint16 = 1 << 5
	RelayReadyPower    uint16 = 1 << 6
	RelayChargePower   uint16 = 1 << 7
	RelayChargeMode    uint16 = 1 << 10
)

// VehicleState holds the latest decoded telemetry from the CAN bus.
type VehicleState struct {
	mu sync.RWMutex

	orion   OrionState
	charger ChargerState
	hyper   HyperState
	gps     GPSState
	updated time.Time

	canLog   [canLogCap]CANFrame
	canHead  int
	canN     int
	canTotal uint64

	seq   atomic.Uint64
	subMu sync.Mutex
	subs  []*Subscription
}

// Snapshot is a mutex-free copy for UI / readers.
type Snapshot struct {
	Orion     OrionState
	Charger   ChargerState
	Hyper     HyperState
	GPS       GPSState
	UpdatedAt time.Time
	Seq       uint64
}

type OrionState struct {
	SOCPct         float64
	PackV          float64
	PackA          float64
	CCL            float64
	DCL            float64
	HighTempC      float64
	LowTempC       float64
	AvgTempC       float64
	PackAh         float64
	DODPct         float64
	SOHPct         float64
	PackCycles     float64
	PackOpenV      float64
	PackSummedV    float64
	PackResOhm     float64
	SupplyV        float64
	RelayState     uint16
	J1772PlugState uint8
	J1772ACLimitA  float64
	J1772ACPowerW  float64
	J1772ACV       float64
	J1772SeenAt    time.Time
	CellMinV       float64
	CellMaxV       float64
	CellDeltaV     float64
	Cells          []CellTap // per-tap from Orion cell broadcast (30 = 5×6)
	CellModules    int
	CellTaps       int
	CellsSeenAt    time.Time
	DTCs           []string // active trouble codes, "P0ACA · Charge Interlock Fault"
	SeenAt         time.Time
	PackSeenAt     time.Time // last pack V/A/SOC broadcast (0x6B0)
	BroadcastAt    time.Time // last matching canmap broadcast
	FaultsSeenAt   time.Time // last trouble code broadcast
}

// CellTap is one Orion voltage-sense group (Tesla module tap).
type CellTap struct {
	ID             uint8
	VoltageV       float64
	OpenVoltageV   float64
	ResistancemOhm float64
	Shunting       bool
	SeenAt         time.Time
}

func (c CellTap) Fresh(maxAge time.Duration) bool {
	return !c.SeenAt.IsZero() && time.Since(c.SeenAt) <= maxAge
}

func (o OrionState) Stale() bool {
	return o.SeenAt.IsZero() || time.Since(o.SeenAt) > OrionStale
}

func (o OrionState) PackStale() bool {
	return o.PackSeenAt.IsZero() || time.Since(o.PackSeenAt) > OrionStale
}

func (o OrionState) J1772Stale() bool {
	return o.J1772SeenAt.IsZero() || time.Since(o.J1772SeenAt) > OrionStale
}

func (o OrionState) FaultsStale() bool {
	return o.FaultsSeenAt.IsZero() || time.Since(o.FaultsSeenAt) > OrionStale
}

func (o OrionState) DischargeRelay() bool  { return o.RelayState&RelayDischarge != 0 }
func (o OrionState) ChargeRelay() bool     { return o.RelayState&RelayCharge != 0 }
func (o OrionState) ChargerSafety() bool   { return o.RelayState&RelayChargerSafety != 0 }
func (o OrionState) MILActive() bool       { return o.RelayState&RelayMIL != 0 }
func (o OrionState) AlwaysOn() bool        { return o.RelayState&RelayAlwaysOn != 0 }
func (o OrionState) IsReadyInput() bool    { return o.RelayState&RelayReadyPower != 0 }
func (o OrionState) IsChargingInput() bool { return o.RelayState&RelayChargePower != 0 }
func (o OrionState) ChargeMode() bool      { return o.RelayState&RelayChargeMode != 0 }

// Vehicle contactor coils inferred from Orion Relay_State.
// K2: Ready Power AND Discharge Enable.
// K4: Always-On Power AND Discharge Enable (DCIS key).
// T92: Charge Power AND Charger Safety.
// K3: Ready Power — Ready/Precharge sits on the Blue Sea switched bus.
func (o OrionState) K2Closed() bool  { return o.IsReadyInput() && o.DischargeRelay() }
func (o OrionState) K4Closed() bool  { return o.AlwaysOn() && o.DischargeRelay() }
func (o OrionState) T92Closed() bool { return o.IsChargingInput() && o.ChargerSafety() }
func (o OrionState) K3Closed() bool  { return o.IsReadyInput() }

func (o OrionState) PackKW() float64 {
	return o.PackV * o.PackA / 1000.0
}

type ChargerState struct {
	OutputV         float64
	OutputA         float64
	TempC           float64
	Charging        bool
	BatteryConn     bool
	CommError       bool
	HardwareError   bool
	InputVoltageErr bool
	HighTempProt    bool
	SeenAt          time.Time
}

func (c ChargerState) Stale() bool {
	return c.SeenAt.IsZero() || time.Since(c.SeenAt) > ChargerStale
}

type HyperState struct {
	MotorRPM      float64
	ThrottlePct   float64
	FaultCode     uint8
	FaultLevel    uint8
	InverterTempC float64
	MotorTempC    float64
	DCBusV        float64
	DCBusA        float64
	SystemFlags   uint16
	SpeedMPH      float64
	KeySwitchV    float64
	SeenAt        time.Time
}

func (h HyperState) Stale() bool {
	return h.SeenAt.IsZero() || time.Since(h.SeenAt) > HyperStale
}

func (h HyperState) HasFault() bool {
	return h.FaultCode != 0
}

type GPSState struct {
	SpeedMPH   float64
	FixMode    int // 0/1 = no fix, 2 = 2D, 3 = 3D
	Satellites int
	Connected  bool
	SeenAt     time.Time
}

func (g GPSState) Stale() bool {
	return g.SeenAt.IsZero() || time.Since(g.SeenAt) > GPSStale
}

func (g GPSState) HasFix() bool {
	return !g.Stale() && g.FixMode >= 2
}

func (s *VehicleState) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := Snapshot{
		Orion:     s.orion,
		Charger:   s.charger,
		Hyper:     s.hyper,
		GPS:       s.gps,
		UpdatedAt: s.updated,
		Seq:       s.seq.Load(),
	}
	if s.orion.Cells != nil {
		out.Orion.Cells = append([]CellTap(nil), s.orion.Cells...)
	}
	if s.orion.DTCs != nil {
		out.Orion.DTCs = append([]string(nil), s.orion.DTCs...)
	}
	return out
}

func (s *VehicleState) UpdateOrion(fn func(*OrionState)) {
	s.mu.Lock()
	now := time.Now()
	prev := s.orion
	prev.DTCs = slices.Clone(s.orion.DTCs)
	wasStale := prev.staleAt(now)
	wasPackStale := prev.packStaleAt(now)
	wasJ1772Stale := prev.j1772StaleAt(now)
	wasFaultsStale := prev.faultsStaleAt(now)
	fn(&s.orion)
	s.updated = now
	now2 := time.Now()
	var kind ChangeKind
	if !orionFieldsEqual(prev, s.orion) ||
		wasStale != s.orion.staleAt(now2) ||
		wasPackStale != s.orion.packStaleAt(now2) ||
		wasJ1772Stale != s.orion.j1772StaleAt(now2) ||
		wasFaultsStale != s.orion.faultsStaleAt(now2) {
		kind |= ChangeOrion
	}
	if len(prev.Cells) != len(s.orion.Cells) ||
		prev.CellMinV != s.orion.CellMinV ||
		prev.CellMaxV != s.orion.CellMaxV ||
		prev.CellDeltaV != s.orion.CellDeltaV {
		kind |= ChangeCells
	}
	s.mu.Unlock()
	s.notify(kind)
}

// UpdateOrionCell updates one cell tap (0x36) and notifies ChangeCells only when
// that tap or the pack cell summary changed, plus ChangeOrion only if BMS
// transitioned between stale and fresh.
func (s *VehicleState) UpdateOrionCell(idx int, fn func(*OrionState)) {
	s.mu.Lock()
	now := time.Now()
	wasStale := s.orion.staleAt(now)
	prevMin, prevMax, prevDelta := s.orion.CellMinV, s.orion.CellMaxV, s.orion.CellDeltaV
	prevLen, prevMod, prevTaps := len(s.orion.Cells), s.orion.CellModules, s.orion.CellTaps
	var prevCell CellTap
	var hadCell, prevFresh bool
	if idx >= 0 && idx < len(s.orion.Cells) {
		prevCell = s.orion.Cells[idx]
		hadCell = true
		prevFresh = prevCell.freshAt(now, CellStale)
	}
	fn(&s.orion)
	s.updated = now
	now2 := time.Now()
	var kind ChangeKind
	if wasStale != s.orion.staleAt(now2) {
		kind |= ChangeOrion
	}
	cellsChanged := len(s.orion.Cells) != prevLen ||
		s.orion.CellModules != prevMod ||
		s.orion.CellTaps != prevTaps ||
		s.orion.CellMinV != prevMin ||
		s.orion.CellMaxV != prevMax ||
		s.orion.CellDeltaV != prevDelta
	if !cellsChanged && idx >= 0 && idx < len(s.orion.Cells) {
		cur := s.orion.Cells[idx]
		if !hadCell || prevFresh != cur.freshAt(now2, CellStale) || !cellFieldsEqual(prevCell, cur) {
			cellsChanged = true
		}
	}
	if cellsChanged {
		kind |= ChangeCells
	}
	s.mu.Unlock()
	s.notify(kind)
}

func (s *VehicleState) UpdateCharger(fn func(*ChargerState)) {
	s.mu.Lock()
	now := time.Now()
	prev := s.charger
	wasStale := prev.staleAt(now)
	fn(&s.charger)
	s.updated = now
	var kind ChangeKind
	if !chargerFieldsEqual(prev, s.charger) || wasStale != s.charger.staleAt(time.Now()) {
		kind = ChangeCharger
	}
	s.mu.Unlock()
	s.notify(kind)
}

func (s *VehicleState) UpdateHyper(fn func(*HyperState)) {
	s.mu.Lock()
	now := time.Now()
	prev := s.hyper
	wasStale := prev.staleAt(now)
	fn(&s.hyper)
	s.updated = now
	var kind ChangeKind
	if !hyperFieldsEqual(prev, s.hyper) || wasStale != s.hyper.staleAt(time.Now()) {
		kind = ChangeHyper
	}
	s.mu.Unlock()
	s.notify(kind)
}

func (s *VehicleState) UpdateGPS(fn func(*GPSState)) {
	s.mu.Lock()
	now := time.Now()
	prev := s.gps
	wasStale := prev.staleAt(now)
	fn(&s.gps)
	s.updated = now
	var kind ChangeKind
	if !gpsFieldsEqual(prev, s.gps) || wasStale != s.gps.staleAt(time.Now()) {
		kind = ChangeGPS
	}
	s.mu.Unlock()
	s.notify(kind)
}

func (s Snapshot) Speed() (mph float64, source string, ok bool) {
	if s.GPS.HasFix() {
		return s.GPS.SpeedMPH, "GPS", true
	}
	if !s.Hyper.Stale() {
		return s.Hyper.SpeedMPH, "X1", true
	}
	return 0, "TBD", false
}

func (s Snapshot) AnyFault() bool {
	if !s.Orion.Stale() && ((!s.Orion.FaultsStale() && len(s.Orion.DTCs) > 0) || (!s.Orion.PackStale() && s.Orion.MILActive())) {
		return true
	}
	if !s.Charger.Stale() && (s.Charger.CommError || s.Charger.HardwareError || s.Charger.HighTempProt) {
		return true
	}
	if !s.Hyper.Stale() && s.Hyper.HasFault() {
		return true
	}
	return false
}

func (s Snapshot) IsCharging() bool {
	if !s.Charger.Stale() && s.Charger.Charging {
		return true
	}
	if !s.Orion.J1772Stale() && s.Orion.J1772PlugState == 4 {
		return true
	}
	if !s.Orion.PackStale() && s.Orion.PackA < -1.0 {
		return true
	}
	return false
}

// Demo fills synthetic live data for Mac UI development (--demo).
func (s *VehicleState) Demo() {
	now := time.Now()
	s.mu.Lock()
	prevOrion := s.orion
	prevOrion.DTCs = slices.Clone(s.orion.DTCs)
	prevCells := slices.Clone(s.orion.Cells)
	prevCharger := s.charger
	prevHyper := s.hyper
	prevGPS := s.gps
	wasOrionStale := prevOrion.staleAt(now)
	wasPackStale := prevOrion.packStaleAt(now)
	wasJ1772Stale := prevOrion.j1772StaleAt(now)
	wasFaultsStale := prevOrion.faultsStaleAt(now)
	wasChargerStale := prevCharger.staleAt(now)
	wasHyperStale := prevHyper.staleAt(now)
	wasGPSStale := prevGPS.staleAt(now)
	cells := make([]CellTap, 30)
	var minV, maxV float64
	for i := range cells {
		v := 3.95 + float64(i%6)*0.01 - float64(i/6)*0.005
		if i == 3 {
			v = 3.90 // pack low
		}
		if i == 22 {
			v = 4.05 // pack high
		}
		cells[i] = CellTap{
			ID: uint8(i), VoltageV: v, OpenVoltageV: v + 0.01,
			ResistancemOhm: 0.8 + float64(i%5)*0.05, SeenAt: now,
		}
		if i == 22 {
			cells[i].Shunting = true
		}
		if i == 0 || v < minV {
			minV = v
		}
		if i == 0 || v > maxV {
			maxV = v
		}
	}
	s.orion = OrionState{
		SOCPct:         72.5,
		PackV:          118.4,
		PackA:          42.0,
		CCL:            20.0,
		DCL:            400.0,
		HighTempC:      28,
		LowTempC:       24,
		AvgTempC:       26,
		PackAh:         48.0,
		DODPct:         27.5,
		SOHPct:         98,
		PackCycles:     12,
		PackOpenV:      118.2,
		PackSummedV:    118.35,
		PackResOhm:     0.012,
		SupplyV:        13.2,
		RelayState:     0x0063, // Discharge + Charge + AlwaysOn + IsReady
		J1772PlugState: 1,      // Disconnected while driving
		J1772SeenAt:    now,
		CellMinV:       minV,
		CellMaxV:       maxV,
		CellDeltaV:     maxV - minV,
		Cells:          cells,
		CellModules:    5,
		CellTaps:       6,
		CellsSeenAt:    now,
		DTCs:           nil,
		SeenAt:         now,
		PackSeenAt:     now,
		BroadcastAt:    now,
		FaultsSeenAt:   now,
	}
	s.charger = ChargerState{
		OutputV: 0, OutputA: 0, TempC: 35,
		Charging: false, BatteryConn: true,
		SeenAt: now.Add(-3 * time.Second),
	}
	s.hyper = HyperState{
		MotorRPM: 1850, ThrottlePct: 35, FaultCode: 0, FaultLevel: 0,
		InverterTempC: 48, MotorTempC: 42,
		DCBusV: 117.8, DCBusA: 41.5, SystemFlags: 1 << 9,
		SpeedMPH: 28.4, KeySwitchV: 12.6,
		SeenAt: now,
	}
	s.gps = GPSState{
		SpeedMPH: 29.1, FixMode: 3, Satellites: 9, Connected: true, SeenAt: now,
	}
	s.updated = now
	now2 := time.Now()
	var kind ChangeKind
	if !orionFieldsEqual(prevOrion, s.orion) ||
		wasOrionStale != s.orion.staleAt(now2) ||
		wasPackStale != s.orion.packStaleAt(now2) ||
		wasJ1772Stale != s.orion.j1772StaleAt(now2) ||
		wasFaultsStale != s.orion.faultsStaleAt(now2) {
		kind |= ChangeOrion
	}
	if !cellsEqual(prevCells, s.orion.Cells, now2) {
		kind |= ChangeCells
	}
	if !chargerFieldsEqual(prevCharger, s.charger) || wasChargerStale != s.charger.staleAt(now2) {
		kind |= ChangeCharger
	}
	if !hyperFieldsEqual(prevHyper, s.hyper) || wasHyperStale != s.hyper.staleAt(now2) {
		kind |= ChangeHyper
	}
	if !gpsFieldsEqual(prevGPS, s.gps) || wasGPSStale != s.gps.staleAt(now2) {
		kind |= ChangeGPS
	}
	s.mu.Unlock()
	s.notify(kind)
}
