package charger

import (
	"fmt"
	"time"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/canbus"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/layout"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

// Map is the charger: section of canmap.yaml (TSM2500 status, listen-only).
type Map struct {
	StaleTimeoutMS int              `yaml:"stale_timeout_ms"`
	Messages       []layout.Message `yaml:"messages"`
}

var statusFields = []string{
	"high_temp_prot", "input_voltage_err", "hardware_error", "comm_error",
	"battery_connected", "charging", "output_v", "output_a", "temp_c",
}

func (m *Map) Normalize() error {
	if m.StaleTimeoutMS <= 0 {
		return fmt.Errorf("stale_timeout_ms is required")
	}
	for i := range m.Messages {
		if err := m.Messages[i].Normalize("le", statusFields); err != nil {
			return err
		}
	}
	return nil
}

// Decoder applies TSM2500 status frames to VehicleState.
type Decoder struct {
	byID map[uint32]*layout.Message
}

func NewDecoder(m *Map) *Decoder {
	d := &Decoder{byID: make(map[uint32]*layout.Message, len(m.Messages))}
	for i := range m.Messages {
		d.byID[m.Messages[i].ID] = &m.Messages[i]
	}
	return d
}

func (d *Decoder) Has(f canbus.Frame) bool {
	msg, ok := d.byID[f.ID]
	return ok && f.Ext == msg.Ext
}

// Apply updates VehicleState from a received frame if it is a charger message.
func (d *Decoder) Apply(vs *state.VehicleState, f canbus.Frame) bool {
	msg, ok := d.byID[f.ID]
	if !ok || f.Ext != msg.Ext {
		return false
	}
	vals, err := msg.Decode(f.Data)
	if err != nil {
		return false
	}
	now := time.Now()
	vs.UpdateCharger(func(c *state.ChargerState) {
		setFlag := func(dst *bool, name string) {
			if v, ok := vals[name]; ok {
				*dst = v != 0
			}
		}
		setFlag(&c.HighTempProt, "high_temp_prot")
		setFlag(&c.InputVoltageErr, "input_voltage_err")
		setFlag(&c.HardwareError, "hardware_error")
		setFlag(&c.CommError, "comm_error")
		setFlag(&c.BatteryConn, "battery_connected")
		setFlag(&c.Charging, "charging")
		if v, ok := vals["output_v"]; ok {
			c.OutputV = v
		}
		if v, ok := vals["output_a"]; ok {
			c.OutputA = v
		}
		if v, ok := vals["temp_c"]; ok {
			c.TempC = v
		}
		c.SeenAt = now
	})
	return true
}
