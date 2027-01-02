package orion

import (
	"fmt"
	"time"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/canbus"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/layout"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

// BroadcastMap is the orion: section of canmap.yaml.
type BroadcastMap struct {
	Messages       []layout.Message `yaml:"messages"`
	CellBroadcast  CellBroadcast    `yaml:"cell_broadcast"`
	StaleTimeoutMS int              `yaml:"stale_timeout_ms"`
}

// CellBroadcast is Orion's sequential Battery Cell Broadcast Message.
// Enable in Orion utility → CANBUS Settings → Enable Battery Cell Broadcast.
type CellBroadcast struct {
	layout.Message `yaml:",inline"`
	StaleTimeoutMS int `yaml:"stale_timeout_ms"`
	Modules        int `yaml:"modules"`
	Taps           int `yaml:"taps_per_module"`
}

// relayFlags maps canmap.yaml field names to OrionState.RelayState flags.
var relayFlags = map[string]uint16{
	"discharge_relay": state.RelayDischarge,
	"charge_relay":    state.RelayCharge,
	"charger_safety":  state.RelayChargerSafety,
	"mil_active":      state.RelayMIL,
	"always_on":       state.RelayAlwaysOn,
	"ready_power":     state.RelayReadyPower,
	"charge_power":    state.RelayChargePower,
	"charge_mode":     state.RelayChargeMode,
}

var messageFields = []string{
	"pack_a", "pack_v", "soc_pct", "relay_state",
	"discharge_relay", "charge_relay", "charger_safety", "mil_active",
	"always_on", "ready_power", "charge_power", "charge_mode",
	"dcl", "ccl", "high_temp_c", "low_temp_c", "avg_temp_c",
	"pack_ah", "dod_pct", "soh_pct", "pack_cycles",
	"pack_open_v", "pack_summed_v", "pack_resistance_ohm", "supply_v",
	"j1772_plug_state", "j1772_ac_limit_a", "j1772_ac_power_w", "j1772_ac_v",
	"cell_min_v", "cell_max_v",
}

var cellFields = []string{"cell_id", "cell_v", "cell_shunting", "cell_ir_mohm", "cell_open_v"}

func (m *BroadcastMap) Normalize() error {
	if m.StaleTimeoutMS <= 0 {
		return fmt.Errorf("stale_timeout_ms is required")
	}
	faults := uint32(0)
	for i := range m.Messages {
		if err := m.Messages[i].Normalize("be", messageFields); err != nil {
			return err
		}
		if m.Messages[i].HasFaults() {
			if faults != 0 {
				return fmt.Errorf("messages 0x%X and 0x%X both have fault fields; put them in one", faults, m.Messages[i].ID)
			}
			faults = m.Messages[i].ID
		}
	}
	cb := &m.CellBroadcast
	if cb.StaleTimeoutMS <= 0 || cb.Modules <= 0 || cb.Taps <= 0 {
		return fmt.Errorf("cell_broadcast: stale_timeout_ms, modules and taps_per_module are required")
	}
	if err := cb.Message.Normalize("be", cellFields); err != nil {
		return fmt.Errorf("cell_broadcast: %w", err)
	}
	return nil
}

// Decoder applies Orion custom broadcasts and cell broadcast frames.
type Decoder struct {
	byID map[uint32]*layout.Message
	cell CellBroadcast
}

func NewDecoder(m *BroadcastMap) *Decoder {
	d := &Decoder{
		byID: make(map[uint32]*layout.Message, len(m.Messages)),
		cell: m.CellBroadcast,
	}
	for i := range m.Messages {
		d.byID[m.Messages[i].ID] = &m.Messages[i]
	}
	return d
}

func (d *Decoder) Has(f canbus.Frame) bool {
	if f.Ext {
		return false
	}
	if f.ID == d.cell.ID {
		return true
	}
	_, ok := d.byID[f.ID]
	return ok
}

func (d *Decoder) Apply(vs *state.VehicleState, f canbus.Frame) bool {
	if f.Ext {
		return false
	}
	switch f.ID {
	case d.cell.ID:
		return d.applyCellBroadcast(vs, f)
	}
	msg, ok := d.byID[f.ID]
	if !ok {
		return false
	}
	vals, err := msg.Decode(f.Data)
	if err != nil {
		return false
	}
	now := time.Now()
	vs.UpdateOrion(func(o *state.OrionState) {
		pack := false
		if v, ok := vals["soc_pct"]; ok {
			o.SOCPct = v
			pack = true
		}
		if v, ok := vals["pack_v"]; ok {
			o.PackV = v
			pack = true
		}
		if v, ok := vals["pack_a"]; ok {
			o.PackA = v
			pack = true
		}
		for name, flag := range relayFlags {
			if v, ok := vals[name]; ok {
				o.RelayState &^= flag
				if v != 0 {
					o.RelayState |= flag
				}
			}
		}
		if pack {
			o.PackSeenAt = now
		}
		j1772 := false
		if v, ok := vals["j1772_plug_state"]; ok {
			o.J1772PlugState = uint8(v)
			j1772 = true
		}
		if v, ok := vals["j1772_ac_limit_a"]; ok {
			o.J1772ACLimitA = v
			j1772 = true
		}
		if v, ok := vals["j1772_ac_power_w"]; ok {
			o.J1772ACPowerW = v
			j1772 = true
		}
		if v, ok := vals["j1772_ac_v"]; ok {
			o.J1772ACV = v
			j1772 = true
		}
		if j1772 {
			o.J1772SeenAt = now
		}
		if v, ok := vals["ccl"]; ok {
			o.CCL = v
		}
		if v, ok := vals["dcl"]; ok {
			o.DCL = v
		}
		if v, ok := vals["high_temp_c"]; ok {
			o.HighTempC = v
		}
		if v, ok := vals["low_temp_c"]; ok {
			o.LowTempC = v
		}
		if v, ok := vals["avg_temp_c"]; ok {
			o.AvgTempC = v
		} else if _, hi := vals["high_temp_c"]; hi {
			if _, lo := vals["low_temp_c"]; lo {
				o.AvgTempC = (o.HighTempC + o.LowTempC) / 2
			}
		}
		if v, ok := vals["pack_ah"]; ok {
			o.PackAh = v
		}
		if v, ok := vals["dod_pct"]; ok {
			o.DODPct = v
		}
		if v, ok := vals["soh_pct"]; ok {
			o.SOHPct = v
		}
		if v, ok := vals["pack_cycles"]; ok {
			o.PackCycles = v
		}
		if v, ok := vals["pack_open_v"]; ok {
			o.PackOpenV = v
		}
		if v, ok := vals["pack_summed_v"]; ok {
			o.PackSummedV = v
		}
		if v, ok := vals["pack_resistance_ohm"]; ok {
			o.PackResOhm = v
		}
		if v, ok := vals["supply_v"]; ok {
			o.SupplyV = v
		}
		if v, ok := vals["cell_min_v"]; ok {
			o.CellMinV = v
		}
		if v, ok := vals["cell_max_v"]; ok {
			o.CellMaxV = v
			o.CellDeltaV = o.CellMaxV - o.CellMinV
		}
		if msg.HasFaults() {
			o.DTCs = nil
			for _, f := range msg.Faults(vals) {
				o.DTCs = append(o.DTCs, f.Name+" · "+f.Fault)
			}
			o.FaultsSeenAt = now
		}
		o.SeenAt = now
	})
	return true
}

func (d *Decoder) applyCellBroadcast(vs *state.VehicleState, f canbus.Frame) bool {
	vals, err := d.cell.Decode(f.Data)
	if err != nil {
		return false
	}
	cell := state.CellTap{
		ID:             uint8(vals["cell_id"]),
		VoltageV:       vals["cell_v"],
		OpenVoltageV:   vals["cell_open_v"],
		ResistancemOhm: vals["cell_ir_mohm"],
		Shunting:       vals["cell_shunting"] != 0,
	}
	n := d.cell.Modules * d.cell.Taps
	if int(cell.ID) >= n {
		return false
	}
	now := time.Now()
	idx := int(cell.ID)
	vs.UpdateOrion(func(o *state.OrionState) {
		ensureCells(o, n, d.cell.Modules, d.cell.Taps)
		o.Cells[idx] = cell
		o.Cells[idx].SeenAt = now
		recomputeCellSummary(o)
		// Cell traffic also proves BMS is alive even if custom msgs lag.
		if o.SeenAt.IsZero() || now.After(o.SeenAt) {
			o.SeenAt = now
		}
	})
	return true
}

func ensureCells(o *state.OrionState, n, modules, taps int) {
	if len(o.Cells) != n {
		o.Cells = make([]state.CellTap, n)
		for i := range o.Cells {
			o.Cells[i].ID = uint8(i)
		}
	}
	o.CellModules = modules
	o.CellTaps = taps
}

func recomputeCellSummary(o *state.OrionState) {
	var minV, maxV float64
	have := false
	for _, c := range o.Cells {
		if c.SeenAt.IsZero() || c.VoltageV < 0.5 {
			continue
		}
		if !have {
			minV, maxV = c.VoltageV, c.VoltageV
			have = true
			continue
		}
		if c.VoltageV < minV {
			minV = c.VoltageV
		}
		if c.VoltageV > maxV {
			maxV = c.VoltageV
		}
	}
	if !have {
		return
	}
	o.CellMinV = minV
	o.CellMaxV = maxV
	o.CellDeltaV = maxV - minV
}
