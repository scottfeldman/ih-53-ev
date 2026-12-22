package web

import (
	"encoding/binary"
	"fmt"
	"strings"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/charger"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/orion"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

func decodeCAN(f state.CANFrame) string {
	data := f.Data[:f.Len]
	if f.Ext {
		return decodeExt(f.ID, data)
	}
	switch f.ID {
	case 0x6B0:
		return decode6B0Pack(data)
	case 0x6B1:
		return decode6B1Limits(data)
	case 0x6B2:
		return decode6B2Health(data)
	case 0x6B3:
		return decode6B3Voltages(data)
	case 0x6B4:
		return decode6B4J1772(data)
	case 0x36:
		return decodeCell(0x36, data)
	case 0x76:
		return "thermistor broadcast"
	case 0x190:
		return decodeTPDO190(data)
	case 0x191:
		return decodeTPDO191(data)
	case 0x192:
		return decodeTPDO192(data)
	case 0x7E3, 0x7DF:
		return "OBD2 request"
	case 0x7E8, 0x7E9, 0x7EA, 0x7EB, 0x7EC, 0x7ED, 0x7EE, 0x7EF:
		return "OBD2 reply"
	default:
		return ""
	}
}

func decode6B0Pack(data []byte) string {
	if len(data) < 5 {
		return ""
	}
	a := float64(int16(binary.BigEndian.Uint16(data[0:2]))) * 0.1
	v := float64(binary.BigEndian.Uint16(data[2:4])) * 0.1
	soc := float64(data[4]) * 0.5
	base := fmt.Sprintf("pack  %.1f A  %.1f V  SOC %.0f%%", a, v, soc)
	if len(data) >= 7 {
		rel := binary.BigEndian.Uint16(data[5:7])
		if rel != 0 {
			return fmt.Sprintf("%s  rel 0x%04X", base, rel)
		}
	}
	return base
}

func decode6B1Limits(data []byte) string {
	if len(data) < 6 {
		return ""
	}
	dcl := binary.BigEndian.Uint16(data[0:2])
	ccl := binary.BigEndian.Uint16(data[2:4])
	hi := int8(data[4])
	lo := int8(data[5])
	return fmt.Sprintf("DCL %d A  CCL %d A  T %d…%d °C", dcl, ccl, lo, hi)
}

func decode6B2Health(data []byte) string {
	if len(data) < 7 {
		return ""
	}
	ah := float64(binary.BigEndian.Uint16(data[0:2])) * 0.1
	dod := float64(data[2]) * 0.5
	soh := data[3]
	cyc := binary.BigEndian.Uint16(data[4:6])
	avg := int8(data[6])
	return fmt.Sprintf("Ah %.1f  DOD %.0f%%  SOH %d%%  cycles %d  Tavg %d°C", ah, dod, soh, cyc, avg)
}

func decode6B3Voltages(data []byte) string {
	if len(data) < 7 {
		return ""
	}
	openV := float64(binary.BigEndian.Uint16(data[0:2])) * 0.1
	sumV := float64(binary.BigEndian.Uint16(data[2:4])) * 0.01
	rOhm := float64(binary.BigEndian.Uint16(data[4:6])) * 0.001
	sup := float64(data[6]) * 0.1
	return fmt.Sprintf("open %.1f V  sum %.2f V  R %.3f Ω  12V %.1f V", openV, sumV, rOhm, sup)
}

func decode6B4J1772(data []byte) string {
	if len(data) < 7 {
		return ""
	}
	st := data[0]
	names := []string{"err", "disc", "abort", "ready", "charging"}
	stName := fmt.Sprintf("state %d", st)
	if int(st) < len(names) {
		stName = fmt.Sprintf("S%d %s", st, names[st])
	}
	acA := binary.BigEndian.Uint16(data[1:3])
	acW := binary.BigEndian.Uint16(data[3:5])
	acV := float64(binary.BigEndian.Uint16(data[5:7])) * 0.1
	return fmt.Sprintf("J1772  %s  %d A  %d W  %.1f V", stName, acA, acW, acV)
}

func decodeCell(id uint32, data []byte) string {
	cell, ok := orion.DecodeCellBroadcast(id, data)
	if !ok {
		return "cell broadcast (bad checksum)"
	}
	sh := ""
	if cell.Shunting {
		sh = "  shunt"
	}
	return fmt.Sprintf("cell %d  %.3f V  %.2f mΩ%s", cell.ID, cell.VoltageV, cell.ResistancemOhm, sh)
}

func decodeTPDO190(data []byte) string {
	if len(data) < 7 {
		return "X1 TPDO"
	}
	rpm := int16(binary.LittleEndian.Uint16(data[0:2]))
	inv := int(data[5]) - 40
	mot := int(data[6]) - 40
	return fmt.Sprintf("X1  %d rpm  thr %d%%  inv %d°C  mot %d°C", rpm, data[2], inv, mot)
}

func decodeTPDO191(data []byte) string {
	if len(data) < 4 {
		return "X1 TPDO"
	}
	v := float64(int16(binary.LittleEndian.Uint16(data[0:2]))) * 0.1
	a := float64(int16(binary.LittleEndian.Uint16(data[2:4]))) * 0.1
	return fmt.Sprintf("X1  bus %.1f V  %.1f A", v, a)
}

func decodeTPDO192(data []byte) string {
	if len(data) < 4 {
		return "X1 TPDO"
	}
	mph := float64(int16(binary.LittleEndian.Uint16(data[0:2]))) * 0.1
	key := float64(int16(binary.LittleEndian.Uint16(data[2:4]))) * 0.01
	return fmt.Sprintf("X1  %.1f mph  key %.2f V", mph, key)
}

func decodeExt(id uint32, data []byte) string {
	pf := (id >> 16) & 0xFF
	ps := (id >> 8) & 0xFF
	sa := id & 0xFF
	if pf == 0xEB && sa == 0x40 {
		cs, err := charger.DecodeStatus(data)
		if err != nil {
			return "TSM2500 status"
		}
		st := "idle"
		if cs.Charging {
			st = "charging"
		}
		return fmt.Sprintf("TSM2500  %s  %.1f V  %.1f A  %.0f°C", st, cs.OutputV, cs.OutputA, cs.TempC)
	}
	if pf == 0xE5 && ps == 0x40 {
		return "BMS→charger setpoint"
	}
	return fmt.Sprintf("ext PF %02X dest %02X src %02X", pf, ps, sa)
}

func formatCANLine(f state.CANFrame) string {
	id := fmt.Sprintf("%03X", f.ID)
	if f.Ext {
		id = fmt.Sprintf("%08X", f.ID)
	}
	var hex strings.Builder
	for i := 0; i < f.Len; i++ {
		if i > 0 {
			hex.WriteByte(' ')
		}
		fmt.Fprintf(&hex, "%02X", f.Data[i])
	}
	return fmt.Sprintf("%s   [%d]  %s", id, f.Len, hex.String())
}
