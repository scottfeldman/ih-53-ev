package web

import (
	"fmt"
	"math"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

// telemetryPatch is the compact JSON diff pushed over SSE for in-place DOM updates.
type telemetryPatch struct {
	T           map[string]string            `json:"t,omitempty"`
	C           map[string]string            `json:"c,omitempty"`
	H           map[string]bool              `json:"h,omitempty"`
	A           map[string]map[string]string `json:"a,omitempty"`
	Fault       *string                      `json:"fault,omitempty"`
	ReloadCells bool                         `json:"reloadCells,omitempty"`
}

func (p *telemetryPatch) empty() bool {
	return len(p.T) == 0 && len(p.C) == 0 && len(p.H) == 0 && len(p.A) == 0 && p.Fault == nil && !p.ReloadCells
}

type telemetryState struct {
	t         map[string]string
	c         map[string]string
	h         map[string]bool
	a         map[string]map[string]string
	fault     string
	cellCount int
}

func newTelemetryState() *telemetryState {
	return &telemetryState{
		t: make(map[string]string, 64),
		c: make(map[string]string, 64),
		h: make(map[string]bool, 8),
		a: make(map[string]map[string]string, 24),
	}
}

type patchBuilder struct {
	prev  *telemetryState
	patch *telemetryPatch
	emit  bool
	force bool
}

func (b *patchBuilder) setT(k, v string) {
	if !b.force {
		if cur, ok := b.prev.t[k]; ok && cur == v {
			return
		}
	}
	b.prev.t[k] = v
	if b.emit {
		if b.patch.T == nil {
			b.patch.T = make(map[string]string)
		}
		b.patch.T[k] = v
	}
}

func (b *patchBuilder) setC(k, v string) {
	if !b.force {
		if cur, ok := b.prev.c[k]; ok && cur == v {
			return
		}
	}
	b.prev.c[k] = v
	if b.emit {
		if b.patch.C == nil {
			b.patch.C = make(map[string]string)
		}
		b.patch.C[k] = v
	}
}

func (b *patchBuilder) setH(k string, v bool) {
	if !b.force {
		if cur, ok := b.prev.h[k]; ok && cur == v {
			return
		}
	}
	b.prev.h[k] = v
	if b.emit {
		if b.patch.H == nil {
			b.patch.H = make(map[string]bool)
		}
		b.patch.H[k] = v
	}
}

func (b *patchBuilder) setA(k, attr, v string) {
	m := b.prev.a[k]
	if !b.force && m != nil {
		if cur, ok := m[attr]; ok && cur == v {
			return
		}
	}
	if m == nil {
		m = make(map[string]string, 3)
		b.prev.a[k] = m
	}
	m[attr] = v
	if b.emit {
		if b.patch.A == nil {
			b.patch.A = make(map[string]map[string]string)
		}
		pm := b.patch.A[k]
		if pm == nil {
			pm = make(map[string]string, 3)
			b.patch.A[k] = pm
		}
		pm[attr] = v
	}
}

func (b *patchBuilder) setFault(v string) {
	if !b.force && b.prev.fault == v {
		return
	}
	b.prev.fault = v
	if b.emit {
		val := v
		b.patch.Fault = &val
	}
}

func applyTopbar(b *patchBuilder, s state.Snapshot) {
	pillText, pillCls := "READY", "status-pill ok"
	switch {
	case s.AnyFault():
		pillText, pillCls = "FAULT", "status-pill fault"
	case s.Orion.Stale():
		pillText, pillCls = "BMS NO DATA", "status-pill warn"
	case s.IsCharging():
		pillText, pillCls = "CHARGING", "status-pill charge"
	}
	b.setT("top.pill", pillText)
	b.setC("top.pill", pillCls)
	b.setC("top.bms", dotClass(!s.Orion.Stale(), false))
	b.setC("top.chg", dotClass(!s.Charger.Stale(), true))
	b.setC("top.x1", dotClass(!s.Hyper.Stale(), true))
	b.setC("top.gps", dotClass(!s.GPS.Stale(), true))
}

func applyFaults(b *patchBuilder, s state.Snapshot) {
	mil := !s.Orion.PackStale() && s.Orion.MILActive()
	if !s.AnyFault() && !mil {
		b.setFault("")
		return
	}
	b.setFault(faultBannerDetail(s, mil))
}

func applyPowerRail(b *patchBuilder, s state.Snapshot) {
	v := computePowerRail(s)
	b.setT("rail.dcl", v.dclLabel)
	b.setT("rail.ccl", v.cclLabel)
	b.setA("rail.dis", "y", v.disY)
	b.setA("rail.dis", "height", v.disH)
	b.setA("rail.dis", "fill", v.disColor)
	b.setA("rail.chg", "height", v.chgH)
	b.setT("rail.kw", v.kwText)
	b.setC("rail.kw", v.kwCls)
	b.setT("rail.amp", v.ampText)
}

func applyDrive(b *patchBuilder, s state.Snapshot) {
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
	b.setT("drv.src", srcBadge)
	b.setC("drv.src", srcCls)
	b.setH("drv.src", srcBadge == "")
	b.setT("drv.mph", speedText)
	b.setC("drv.mph", speedCls)
	b.setT("drv.lim", limStr)
	b.setT("drv.temp", tempStr)

	r := computeRPMGauge(s)
	b.setA("rpm.arc", "d", r.arcD)
	b.setA("rpm.arc", "stroke", r.arcColor)
	b.setA("rpm.arc", "visibility", r.arcVis)
	b.setT("rpm.val", r.valText)
	b.setA("rpm.val", "fill", r.valFill)
	b.setT("rpm.sub", r.subText)
	b.setA("rpm.thr", "width", r.thrW)
	b.setA("rpm.thr", "visibility", r.thrVis)
	b.setT("rpm.thrlbl", r.thrLabel)
}

func applySOC(b *patchBuilder, s state.Snapshot) {
	stale := s.Orion.PackStale()
	socText := "—"
	if !stale {
		pct := s.Orion.SOCPct
		if pct < 0 {
			pct = 0
		}
		if pct > 100 {
			pct = 100
		}
		socText = fmt.Sprintf("%.0f%%", pct)
	}
	vStr, aStr, kwStr := "—", "—", "—"
	if !stale {
		packA := displayPackA(s.Orion.PackA)
		vStr = fmt.Sprintf("%.1f V", s.Orion.PackV)
		aStr = fmt.Sprintf("%.1f A", packA)
		kw := s.Orion.PackV * packA / 1000.0
		if math.Abs(kw) < 0.05 {
			kw = 0
		}
		kwStr = fmt.Sprintf("%.1f kW", kw)
	}
	b.setT("soc.pct", socText)
	b.setT("soc.v", vStr)
	b.setT("soc.a", aStr)
	b.setT("soc.kw", kwStr)

	bat := computeSOCBattery(s.Orion.SOCPct, s.IsCharging(), stale)
	b.setA("soc.fill", "width", bat.fillW)
	b.setA("soc.fill", "fill", bat.fillColor)
	b.setA("soc.fill", "visibility", bat.fillVis)
	b.setA("soc.bolt", "d", bat.boltD)
}

func applyEnergy(b *patchBuilder, s state.Snapshot) {
	v := diagnoseEnergy(s)
	cls := energyStateClasses(v)
	b.setC("eng.card", "card energy-card "+cls)
	b.setC("eng.state", "energy-state "+cls)
	b.setT("eng.meta", v.Meta)
	b.setT("eng.badge", v.Badge)
	b.setC("eng.badge", "badge "+v.Tone)
}

func applyMotor(b *patchBuilder, s state.Snapshot) {
	st := s.Hyper.Stale()
	badge, tone := "ONLINE", "ok"
	if st {
		badge, tone = "OFFLINE", "idle"
	} else if s.Hyper.HasFault() {
		badge, tone = fmt.Sprintf("FAULT %d", s.Hyper.FaultCode), "fault"
	}
	b.setT("mot.badge", badge)
	b.setC("mot.badge", "badge tone-"+tone)
	if st {
		b.setT("mot.meta", "")
		b.setC("mot.meta", "")
		b.setH("mot.meta", true)
	} else {
		b.setT("mot.meta", fmt.Sprintf("Inv %.0f°C · Mot %.0f°C", s.Hyper.InverterTempC, s.Hyper.MotorTempC))
		b.setC("mot.meta", "sum-meta tnum")
		b.setH("mot.meta", false)
	}

	faultStr := "None"
	faultCls := "kv-v tnum"
	if st {
		faultStr = "NO DATA"
	} else if s.Hyper.HasFault() {
		faultStr = fmt.Sprintf("Code %d · Lvl %d", s.Hyper.FaultCode, s.Hyper.FaultLevel)
		faultCls = "kv-v tnum val-fault"
	}
	b.setT("mot.invt", fmtUnit(s.Hyper.InverterTempC, "°C", 0, st))
	b.setT("mot.mott", fmtUnit(s.Hyper.MotorTempC, "°C", 0, st))
	b.setT("mot.busv", fmtUnit(s.Hyper.DCBusV, "V", 1, st))
	b.setT("mot.busa", fmtUnit(s.Hyper.DCBusA, "A", 1, st))
	b.setT("mot.keyv", fmtUnit(s.Hyper.KeySwitchV, "V", 2, st))
	b.setT("mot.fault", faultStr)
	b.setC("mot.fault", faultCls)
	b.setT("mot.flags", fmtHex16(s.Hyper.SystemFlags, st))
}

func applyBMS(b *patchBuilder, s state.Snapshot) {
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
	b.setT("bms.badge", badge)
	b.setC("bms.badge", "badge tone-"+tone)
	b.setT("bms.v", meta)
	b.setH("bms.pills", pst)
	aon := relayPillClass(!pst && o.AlwaysOn())
	rdy := relayPillClass(!pst && o.IsReadyInput())
	chg := relayPillClass(!pst && o.IsChargingInput())
	b.setC("bms.s.aon", aon)
	b.setC("bms.s.rdy", rdy)
	b.setC("bms.s.chg", chg)
	b.setC("bms.d.aon", aon)
	b.setC("bms.d.rdy", rdy)
	b.setC("bms.d.chg", chg)
	b.setC("bms.d.mode", relayPillClass(!pst && o.ChargeMode()))
	supCls := "kv-v tnum"
	if !o.Stale() && o.SupplyV > 0 && o.SupplyV < 11.5 {
		supCls = "kv-v tnum val-warn"
	}
	b.setT("bms.d.v", fmtUnit(o.SupplyV, "V", 1, o.Stale()))
	b.setC("bms.d.v", supCls)
}

func applyRelays(b *patchBuilder, s state.Snapshot) {
	o := s.Orion
	badge, tone := "OK", "ok"
	if o.Stale() {
		badge, tone = "NO DATA", "warn"
	}
	pst := o.PackStale()
	b.setT("rel.badge", badge)
	b.setC("rel.badge", "badge tone-"+tone)
	b.setH("rel.pills", pst)
	dis := relayPillClass(!pst && o.DischargeRelay())
	chg := relayPillClass(!pst && o.ChargeRelay())
	safe := relayPillClass(!pst && o.ChargerSafety())
	b.setC("rel.s.dis", dis)
	b.setC("rel.s.chg", chg)
	b.setC("rel.s.safe", safe)
	b.setC("rel.d.dis", dis)
	b.setC("rel.d.chg", chg)
	b.setC("rel.d.safe", safe)
	b.setC("rel.d.k1", relayPillClass(!pst && o.T92Closed()))
	b.setC("rel.d.k2", relayPillClass(!pst && o.K2Closed()))
	b.setC("rel.d.k3", relayPillClass(!pst && o.K3Closed()))
	b.setC("rel.d.k4", relayPillClass(!pst && o.K4Closed()))
}

func applyCharge(b *patchBuilder, s state.Snapshot) {
	d := diagnoseJ1772(s)
	extra := "TSM2500 offline"
	if !s.Charger.Stale() {
		extra = fmt.Sprintf("TSM %.1f V · %.1f A", s.Charger.OutputV, s.Charger.OutputA)
	} else if d.Has0x6B4 && s.Orion.J1772ACLimitA > 0 {
		extra = fmt.Sprintf("EVSE %.0f A", s.Orion.J1772ACLimitA)
	}
	b.setT("chg.badge", d.Badge)
	b.setC("chg.badge", "badge tone-"+string(d.BadgeTone))
	b.setT("chg.meta", extra)

	for i := 0; i < 5; i++ {
		b.setC(fmt.Sprintf("j.s%d", i), j1772StepClass(d.PlugState, i))
		st := d.Stages[i]
		stroke, fill, dot := stageColors(st.Status)
		boxKey := fmt.Sprintf("j.box%d", i)
		b.setA(boxKey, "stroke", stroke)
		b.setA(boxKey, "fill", fill)
		b.setA(fmt.Sprintf("j.dot%d", i), "fill", dot)
		b.setT(fmt.Sprintf("j.det%d", i), st.Detail)
		if i < 4 {
			ac := j1772ArrowColor(st.Status, d.Stages[i+1].Status)
			b.setA(fmt.Sprintf("j.ln%d", i), "stroke", ac)
			b.setA(fmt.Sprintf("j.hd%d", i), "fill", ac)
		}
	}
	b.setT("j.call", d.Callout)
	b.setC("j.call", "j1772-callout tone-"+string(d.CalloutTone))
}

func applyCells(b *patchBuilder, s state.Snapshot) {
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
	b.setT("cells.sum", summary)
	if balCount > 0 {
		b.setT("cells.bal", fmt.Sprintf("BAL %d", balCount))
		b.setH("cells.bal", false)
	} else {
		b.setT("cells.bal", "")
		b.setH("cells.bal", true)
	}

	prevN := b.prev.cellCount
	curN := len(s.Orion.Cells)
	b.prev.cellCount = curN
	if b.emit && prevN != curN {
		b.patch.ReloadCells = true
	}
	if curN == 0 {
		return
	}

	modules := s.Orion.CellModules
	taps := s.Orion.CellTaps
	if modules == 0 {
		modules = 5
	}
	if taps == 0 {
		taps = 6
	}
	packMin, packMax := s.Orion.CellMinV, s.Orion.CellMaxV
	markLow := packMin > 0 && (packMax-packMin)*1000 > 10
	for m := 0; m < modules; m++ {
		var modMin, modMax float64
		modHave := false
		for t := 0; t < taps; t++ {
			idx := m*taps + t
			cls := "cell"
			label := "—"
			if idx < curN {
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
			key := fmt.Sprintf("cell.%d", idx)
			b.setT(key, label)
			b.setC(key, cls)
		}
		if modHave {
			b.setT(fmt.Sprintf("mod.%d", m), fmt.Sprintf("Δ%.0f", (modMax-modMin)*1000))
		} else {
			b.setT(fmt.Sprintf("mod.%d", m), "")
		}
	}
}

func applyPack(b *patchBuilder, s state.Snapshot) {
	o := s.Orion
	st := o.Stale()
	meta := "NO DATA"
	if !st {
		meta = fmt.Sprintf("%.1f Ah · SOH %.0f%% · T %.0f…%.0f °C",
			o.PackAh, o.SOHPct, o.LowTempC, o.HighTempC)
	}
	b.setT("pack.meta", meta)
	b.setT("pack.ah", fmtUnit(o.PackAh, "Ah", 1, st))
	b.setT("pack.dod", fmtUnit(o.DODPct, "%", 1, st))
	b.setT("pack.soh", fmtUnit(o.SOHPct, "%", 0, st))
	b.setT("pack.cyc", fmtUnit(o.PackCycles, "", 0, st))
	b.setT("pack.openv", fmtUnit(o.PackOpenV, "V", 1, st))
	b.setT("pack.sumv", fmtUnit(o.PackSummedV, "V", 1, st))
	b.setT("pack.res", fmtUnit(o.PackResOhm*1000, "mΩ", 1, st))
}
