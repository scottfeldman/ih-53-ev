package web

import (
	"fmt"
	"math"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/canmap"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

// View is the display snapshot compared on each UI tick.
// Equality is the displayed value, so raw sensor noise that still formats
// to the same digits does not cause an update.
type View struct {
	topbar topbarView
	fault  string

	rail   powerRailView
	drive  driveView
	rpm    rpmGaugeView
	soc    socView
	batt   socBatteryView
	energy energyView
	motor  motorView
	bms    bmsView
	relays relaysView
	charge chargeView
	j1772  j1772Diag
	cells  cellsView
	pack   packView

	canSub string
	canN   int
	can    [state.CANLogCap]canRow
}

type canRow struct {
	raw, dec string
}

type chargeView struct {
	badge, badgeCls, meta string
}

func unshownView() View {
	return View{canN: -1, cells: cellsView{cellCount: -1}}
}

func buildView(s state.Snapshot, frames []state.CANFrame, total uint64, hz float64, cm *canmap.File) View {
	soc := computeSOC(s)
	j := diagnoseJ1772(s)
	v := View{
		topbar: computeTopbar(s),
		fault:  faultText(s),
		rail:   computePowerRail(s),
		drive:  computeDrive(s),
		rpm:    computeRPMGauge(s),
		soc:    soc,
		batt:   computeSOCBattery(s.Orion.SOCPct, s.IsCharging(), soc.stale),
		energy: diagnoseEnergy(s),
		motor:  computeMotor(s),
		bms:    computeBMS(s),
		relays: computeRelays(s),
		charge: chargeView{
			badge:    j.Badge,
			badgeCls: "badge tone-" + string(j.BadgeTone),
			meta:     computeChargeMeta(s, j),
		},
		j1772:  j,
		cells:  computeCells(s),
		pack:   computePack(s),
		canSub: canStatusText(frames, total, hz, true),
		canN:   len(frames),
	}
	for i, f := range frames {
		if i >= state.CANLogCap {
			break
		}
		dec := "—"
		if cm != nil {
			if d := cm.Describe(f.ID, f.Ext, f.Data[:f.Len]); d != "" {
				dec = d
			}
		}
		v.can[i] = canRow{raw: formatCANLine(f), dec: dec}
	}
	return v
}

func faultText(s state.Snapshot) string {
	mil := !s.Orion.PackStale() && s.Orion.MILActive()
	if !s.AnyFault() && !mil {
		return ""
	}
	return faultBannerDetail(s, mil)
}

type topbarView struct {
	pillText, pillCls    string
	bms, chg, x1, gpsCls string
}

func computeTopbar(s state.Snapshot) topbarView {
	pillText, pillCls := "READY", "status-pill ok"
	switch {
	case s.AnyFault():
		pillText, pillCls = "FAULT", "status-pill fault"
	case s.Orion.Stale():
		pillText, pillCls = "BMS NO DATA", "status-pill warn"
	case s.IsCharging():
		pillText, pillCls = "CHARGING", "status-pill charge"
	}
	return topbarView{
		pillText: pillText,
		pillCls:  pillCls,
		bms:      dotClass(!s.Orion.Stale(), false),
		chg:      dotClass(!s.Charger.Stale(), true),
		x1:       dotClass(!s.Hyper.Stale(), true),
		gpsCls:   dotClass(!s.GPS.Stale(), true),
	}
}

type driveView struct {
	speedText, speedCls string
	srcBadge, srcCls    string
	limStr, tempStr     string
}

func computeDrive(s state.Snapshot) driveView {
	mph, src, ok := s.Speed()
	speedText := "—"
	speedCls := "speed-val nodata"
	if ok {
		speedText = fmt.Sprintf("%.0f", math.Round(mph))
		speedCls = "speed-val"
	}
	srcBadge, srcCls := "", ""
	if src != "GPS" {
		srcCls = "src-pill"
		if s.GPS.Stale() {
			srcBadge = "GPS OFFLINE"
		} else {
			srcBadge = "GPS NO FIX"
		}
		if src == "X1" {
			srcBadge += " · HYPER X1"
		}
	}
	tempStr, limStr := "—", "—"
	if !s.Orion.Stale() {
		tempStr = fmt.Sprintf("%.0f °C", s.Orion.AvgTempC)
		limStr = fmt.Sprintf("%.0f / %.0f A", s.Orion.DCL, s.Orion.CCL)
	}
	return driveView{
		speedText: speedText,
		speedCls:  speedCls,
		srcBadge:  srcBadge,
		srcCls:    srcCls,
		limStr:    limStr,
		tempStr:   tempStr,
	}
}

type socView struct {
	socText, vStr, aStr, kwStr string
	stale                      bool
}

func computeSOC(s state.Snapshot) socView {
	stale := s.Orion.PackStale()
	if stale {
		return socView{socText: "—", vStr: "—", aStr: "—", kwStr: "—", stale: true}
	}
	pct := s.Orion.SOCPct
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	packA := displayPackA(s.Orion.PackA)
	kw := s.Orion.PackV * packA / 1000.0
	if math.Abs(kw) < 0.05 {
		kw = 0
	}
	return socView{
		socText: fmt.Sprintf("%.0f%%", pct),
		vStr:    fmt.Sprintf("%.1f V", s.Orion.PackV),
		aStr:    fmt.Sprintf("%.1f A", packA),
		kwStr:   fmt.Sprintf("%.1f kW", kw),
	}
}

type motorView struct {
	badge, badgeCls              string
	meta, metaCls                string
	metaHidden                   bool
	invT, motT, busV, busA, keyV string
	faultStr, faultCls, flags    string
}

func computeMotor(s state.Snapshot) motorView {
	st := s.Hyper.Stale()
	badge, tone := "ONLINE", "ok"
	if st {
		badge, tone = "OFFLINE", "idle"
	} else if s.Hyper.HasFault() {
		badge, tone = fmt.Sprintf("FAULT %d", s.Hyper.FaultCode), "fault"
	}
	v := motorView{
		badge:      badge,
		badgeCls:   "badge tone-" + tone,
		metaHidden: st,
		invT:       fmtUnit(s.Hyper.InverterTempC, "°C", 0, st),
		motT:       fmtUnit(s.Hyper.MotorTempC, "°C", 0, st),
		busV:       fmtUnit(s.Hyper.DCBusV, "V", 1, st),
		busA:       fmtUnit(s.Hyper.DCBusA, "A", 1, st),
		keyV:       fmtUnit(s.Hyper.KeySwitchV, "V", 2, st),
		faultStr:   "None",
		faultCls:   "kv-v tnum",
		flags:      fmtHex16(s.Hyper.SystemFlags, st),
	}
	if !st {
		v.meta = fmt.Sprintf("Inv %.0f°C · Mot %.0f°C", s.Hyper.InverterTempC, s.Hyper.MotorTempC)
		v.metaCls = "sum-meta tnum"
	}
	if st {
		v.faultStr = "NO DATA"
	} else if s.Hyper.HasFault() {
		v.faultStr = fmt.Sprintf("Code %d · Lvl %d", s.Hyper.FaultCode, s.Hyper.FaultLevel)
		v.faultCls = "kv-v tnum val-fault"
	}
	return v
}

type bmsView struct {
	badge, badgeCls     string
	meta                string
	pillsHidden         bool
	aon, rdy, chg, mode bool
	supV, supCls        string
}

func computeBMS(s state.Snapshot) bmsView {
	o := s.Orion
	badge, tone := "OK", "ok"
	meta := "—"
	if o.Stale() {
		badge, tone = "NO DATA", "warn"
	} else {
		meta = fmt.Sprintf("%.1f V", o.SupplyV)
		if o.SupplyV > 0 && o.SupplyV < 11.5 {
			badge, tone = "LOW 12V", "warn"
		}
	}
	pst := o.PackStale()
	supCls := "kv-v tnum"
	if !o.Stale() && o.SupplyV > 0 && o.SupplyV < 11.5 {
		supCls = "kv-v tnum val-warn"
	}
	return bmsView{
		badge:       badge,
		badgeCls:    "badge tone-" + tone,
		meta:        meta,
		pillsHidden: pst,
		aon:         !pst && o.AlwaysOn(),
		rdy:         !pst && o.IsReadyInput(),
		chg:         !pst && o.IsChargingInput(),
		mode:        !pst && o.ChargeMode(),
		supV:        fmtUnit(o.SupplyV, "V", 1, o.Stale()),
		supCls:      supCls,
	}
}

type relaysView struct {
	badge, badgeCls string
	pillsHidden     bool
	dis, chg, safe  bool
	k1, k2, k3, k4  bool
}

func computeRelays(s state.Snapshot) relaysView {
	o := s.Orion
	badge, tone := "OK", "ok"
	if o.Stale() {
		badge, tone = "NO DATA", "warn"
	}
	pst := o.PackStale()
	return relaysView{
		badge:       badge,
		badgeCls:    "badge tone-" + tone,
		pillsHidden: pst,
		dis:         !pst && o.DischargeRelay(),
		chg:         !pst && o.ChargeRelay(),
		safe:        !pst && o.ChargerSafety(),
		k1:          !pst && o.T92Closed(),
		k2:          !pst && o.K2Closed(),
		k3:          !pst && o.K3Closed(),
		k4:          !pst && o.K4Closed(),
	}
}

func computeChargeMeta(s state.Snapshot, d j1772Diag) string {
	if !s.Charger.Stale() {
		return fmt.Sprintf("TSM %.1f V · %.1f A", s.Charger.OutputV, s.Charger.OutputA)
	}
	if d.Has0x6B4 && s.Orion.J1772ACLimitA > 0 {
		return fmt.Sprintf("EVSE %.0f A", s.Orion.J1772ACLimitA)
	}
	return "TSM2500 offline"
}

type cellTileView struct {
	idx   int
	label string
	cls   string
}

type cellsView struct {
	summary   string
	balCount  int
	modules   int
	taps      int
	cellCount int
	tiles     []cellTileView
	modDeltas []string
}

func computeCells(s state.Snapshot) cellsView {
	summary := "NO DATA"
	balCount := 0
	for _, c := range s.Orion.Cells {
		if c.Fresh(state.CellStale) && c.VoltageV >= 0.5 && c.Shunting {
			balCount++
		}
	}
	if !s.Orion.Stale() && (s.Orion.CellMinV > 0 || s.Orion.CellMaxV > 0 || len(s.Orion.Cells) > 0) {
		summary = fmt.Sprintf("min %.3f V · max %.3f V · Δ %.0f mV",
			s.Orion.CellMinV, s.Orion.CellMaxV, s.Orion.CellDeltaV*1000)
	}
	modules, taps := s.Orion.CellModules, s.Orion.CellTaps
	if modules == 0 {
		modules = 5
	}
	if taps == 0 {
		taps = 6
	}
	v := cellsView{
		summary:   summary,
		balCount:  balCount,
		modules:   modules,
		taps:      taps,
		cellCount: len(s.Orion.Cells),
	}
	if v.cellCount == 0 {
		return v
	}

	v.tiles = make([]cellTileView, 0, modules*taps)
	v.modDeltas = make([]string, modules)
	packMin, packMax := s.Orion.CellMinV, s.Orion.CellMaxV
	markLow := packMin > 0 && (packMax-packMin)*1000 > 10
	for m := 0; m < modules; m++ {
		var modMin, modMax float64
		modHave := false
		for t := 0; t < taps; t++ {
			idx := m*taps + t
			cls := "cell"
			label := "—"
			if idx < v.cellCount {
				cell := s.Orion.Cells[idx]
				if cell.Fresh(state.CellStale) && cell.VoltageV >= 0.5 {
					label = fmt.Sprintf("%.3f", cell.VoltageV)
					if cell.Shunting {
						cls += " bal"
					}
					if markLow && cell.VoltageV <= packMin+0.0005 {
						cls += " lo"
					}
					if !modHave || cell.VoltageV < modMin {
						modMin = cell.VoltageV
					}
					if !modHave || cell.VoltageV > modMax {
						modMax = cell.VoltageV
					}
					modHave = true
				} else {
					cls += " stale"
				}
			} else {
				cls += " stale"
			}
			v.tiles = append(v.tiles, cellTileView{idx: idx, label: label, cls: cls})
		}
		if modHave {
			v.modDeltas[m] = fmt.Sprintf("Δ%.0f", (modMax-modMin)*1000)
		}
	}
	return v
}

type packView struct {
	meta, ah, dod, soh, cyc, openV, sumV, res string
}

func computePack(s state.Snapshot) packView {
	o := s.Orion
	st := o.Stale()
	meta := "NO DATA"
	if !st {
		meta = fmt.Sprintf("%.1f Ah · SOH %.0f%% · T %.0f…%.0f °C",
			o.PackAh, o.SOHPct, o.LowTempC, o.HighTempC)
	}
	return packView{
		meta:  meta,
		ah:    fmtUnit(o.PackAh, "Ah", 1, st),
		dod:   fmtUnit(o.DODPct, "%", 1, st),
		soh:   fmtUnit(o.SOHPct, "%", 0, st),
		cyc:   fmtUnit(o.PackCycles, "", 0, st),
		openV: fmtUnit(o.PackOpenV, "V", 1, st),
		sumV:  fmtUnit(o.PackSummedV, "V", 1, st),
		res:   fmtUnit(o.PackResOhm*1000, "mΩ", 1, st),
	}
}
