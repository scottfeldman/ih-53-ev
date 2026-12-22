package orion

import "fmt"

// Official Orion BMS DTC names (utility defaults). Source:
// https://www.orionbms.com/faultcodes/ and troubleshooting DTC pages.
var dtcNames = map[string]string{
	"P0560": "Redundant Power Supply Fault",
	"P0A01": "Pack Voltage Sensor Fault",
	"P0A02": "Weak Pack Fault",
	"P0A03": "Pack Voltage Mismatch Error",
	"P0A04": "Open Wiring Fault",
	"P0A05": "Input Power Supply Fault",
	"P0A06": "Charge Limit Enforcement Fault",
	"P0A07": "Discharge Limit Enforcement Fault",
	"P0A08": "Charger Safety Relay Fault",
	"P0A09": "Internal Hardware Fault",
	"P0A0A": "Internal Heatsink Thermistor Fault",
	"P0A0B": "Internal Software Fault",
	"P0A0C": "Highest Cell Voltage Too High Fault",
	"P0A0D": "Cell Voltage Over 5V Fault",
	"P0A0E": "Lowest Cell Voltage Too Low Fault",
	"P0A0F": "Cell ASIC Fault",
	"P0A10": "Pack Too Hot Fault",
	"P0A11": "Abnormal State of Charge Behavior",
	"P0A12": "Cell Balancing Stuck Off",
	"P0A1F": "Internal Cell Communication Fault",
	"P0A80": "Weak Cell Fault",
	"P0A81": "Fan Monitor Fault",
	"P0A95": "High Voltage Interlock Signal Fault",
	"P0A9C": "Battery Thermistor Fault",
	"P0AA1": "Precharge Circuit Malfunction",
	"P0AA6": "High Voltage Isolation Fault",
	"P0AC0": "Current Sensor Fault",
	"P0ACA": "Charge Interlock Fault",
	"P0AFA": "Low Cell Voltage Fault",
	"U0100": "External Communication Fault",
}

// FormatDTC encodes two OBD2 DTC bytes as P0ACA / U0100 / etc.
func FormatDTC(hi, lo byte) string {
	prefix := [...]byte{'P', 'C', 'B', 'U'}
	return fmt.Sprintf("%c%X%X%02X", prefix[hi>>6], (hi>>4)&0x3, hi&0x0F, lo)
}

// DTCName returns the official Orion fault text, or empty if unknown.
func DTCName(code string) string {
	return dtcNames[code]
}

// DTCLabel is "P0ACA · Charge Interlock Fault" when the code is known.
func DTCLabel(code string) string {
	if name := DTCName(code); name != "" {
		return code + " · " + name
	}
	return code
}

// ParseDTCPayload reads a Mode $03 ($43) or Mode $07 ($47) positive response.
func ParseDTCPayload(payload []byte, modeResp byte) ([]string, error) {
	if len(payload) < 2 {
		return nil, fmt.Errorf("short DTC payload")
	}
	if payload[0] == 0x7F {
		return nil, fmt.Errorf("OBD2 negative response mode 0x%02X nrc 0x%02X", payload[1], nrcByte(payload))
	}
	if payload[0] != modeResp {
		return nil, fmt.Errorf("unexpected DTC mode 0x%02X", payload[0])
	}
	n := int(payload[1])
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		off := 2 + i*2
		if off+1 >= len(payload) {
			break
		}
		if payload[off] == 0 && payload[off+1] == 0 {
			continue
		}
		out = append(out, FormatDTC(payload[off], payload[off+1]))
	}
	return out, nil
}

func nrcByte(payload []byte) byte {
	if len(payload) > 2 {
		return payload[2]
	}
	return 0
}

func mergeDTCs(parts ...[]string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, list := range parts {
		for _, c := range list {
			if c == "" {
				continue
			}
			if _, ok := seen[c]; ok {
				continue
			}
			seen[c] = struct{}{}
			out = append(out, c)
		}
	}
	return out
}
