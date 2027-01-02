package hyper

import (
	"fmt"
	"time"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/canbus"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/layout"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

// Map is the hyper: section of canmap.yaml.
type Map struct {
	TPDOs          []layout.Message `yaml:"tpdos"`
	StaleTimeoutMS int              `yaml:"stale_timeout_ms"`
}

var tpdoFields = []string{
	"motor_rpm", "throttle_pct", "fault_code", "fault_level",
	"inverter_temp_c", "motor_temp_c", "dc_bus_v", "dc_bus_a", "system_flags",
	"vehicle_speed_mph", "key_switch_v",
}

func (m *Map) Normalize() error {
	if m.StaleTimeoutMS <= 0 {
		return fmt.Errorf("stale_timeout_ms is required")
	}
	for i := range m.TPDOs {
		if err := m.TPDOs[i].Normalize("le", tpdoFields); err != nil {
			return err
		}
	}
	return nil
}

// Decoder applies HyPer TPDO layouts to VehicleState.
type Decoder struct {
	byID map[uint32]*layout.Message
}

func NewDecoder(m *Map) *Decoder {
	d := &Decoder{byID: make(map[uint32]*layout.Message, len(m.TPDOs))}
	for i := range m.TPDOs {
		d.byID[m.TPDOs[i].ID] = &m.TPDOs[i]
	}
	return d
}

func (d *Decoder) Has(f canbus.Frame) bool {
	tpdo, ok := d.byID[f.ID]
	return ok && f.Ext == tpdo.Ext
}

func (d *Decoder) Apply(vs *state.VehicleState, f canbus.Frame) bool {
	tpdo, ok := d.byID[f.ID]
	if !ok || f.Ext != tpdo.Ext {
		return false
	}
	vals, err := tpdo.Decode(f.Data)
	if err != nil {
		return false
	}
	now := time.Now()
	vs.UpdateHyper(func(h *state.HyperState) {
		if v, ok := vals["motor_rpm"]; ok {
			h.MotorRPM = v
		}
		if v, ok := vals["throttle_pct"]; ok {
			h.ThrottlePct = v
		}
		if v, ok := vals["fault_code"]; ok {
			h.FaultCode = uint8(v)
		}
		if v, ok := vals["fault_level"]; ok {
			h.FaultLevel = uint8(v)
		}
		if v, ok := vals["inverter_temp_c"]; ok {
			h.InverterTempC = v
		}
		if v, ok := vals["motor_temp_c"]; ok {
			h.MotorTempC = v
		}
		if v, ok := vals["dc_bus_v"]; ok {
			h.DCBusV = v
		}
		if v, ok := vals["dc_bus_a"]; ok {
			h.DCBusA = v
		}
		if v, ok := vals["system_flags"]; ok {
			h.SystemFlags = uint16(v)
		}
		if v, ok := vals["vehicle_speed_mph"]; ok {
			h.SpeedMPH = v
		}
		if v, ok := vals["key_switch_v"]; ok {
			h.KeySwitchV = v
		}
		h.SeenAt = now
	})
	return true
}
