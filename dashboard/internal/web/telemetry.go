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

// Shared view models computed once and used by both initial SSR (ui.go) and
// live JSON-diff SSE patches (below) so initial HTML and live updates cannot drift.

type topbarView struct {
	pillText, pillCls      string
	bms, chg, x1, gpsCls   string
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

func applyTopbar(b *patchBuilder, s state.Snapshot) {
	v := computeTopbar(s)
	b.setT("top.pill", v.pillText)
	b.setC("top.pill", v.pillCls)
	b.setC("top.bms", v.bms)
	b.setC("top.chg", v.chg)
	b.setC("top.x1", v.x1)
	b.setC("top.gps", v.gpsCls)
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
	// A GPS fix needs no badge. Otherwise say why GPS speed is unavailable.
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

func applyDrive(b *patchBuilder, s state.Snapshot) {
	v := computeDrive(s)
	b.setT("drv.src", v.srcBadge)
	b.setC("drv.src", v.srcCls)
	b.setH("drv.src", v.srcBadge == "")
	b.setT("drv.mph", v.speedText)
	b.setC("drv.mph", v.speedCls)
	b.setT("drv.lim", v.limStr)
	b.setT("drv.temp", v.tempStr)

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

func applySOC(b *patchBuilder, s state.Snapshot) {
	v := computeSOC(s)
	b.setT("soc.pct", v.socText)
	b.setT("soc.v", v.vStr)
	b.setT("soc.a", v.aStr)
	b.setT("soc.kw", v.kwStr)

	bat := computeSOCBattery(s.Orion.SOCPct, s.IsCharging(), v.stale)
	b.setA("soc.fill", "width", bat.fillW)
	b.setA("soc.fill", "fill", bat.fillColor)
	b.setA("soc.fill", "visibility", bat.fillVis)
	b.setA("soc.bolt", "d", bat.boltD)
}

func applyEnergy(b *patchBuilder, s state.Snapshot) {
	v := diagnoseEnergy(s)
	b.setC("eng.card", "card energy-card "+energyStateClasses(v))
	b.setT("eng.meta", v.Meta)
	b.setT("eng.badge", v.Badge)
	b.setC("eng.badge", "badge "+v.Tone)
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

func applyMotor(b *patchBuilder, s state.Snapshot) {
	v := computeMotor(s)
	b.setT("mot.badge", v.badge)
	b.setC("mot.badge", v.badgeCls)
	b.setT("mot.meta", v.meta)
	b.setC("mot.meta", v.metaCls)
	b.setH("mot.meta", v.metaHidden)
	b.setT("mot.invt", v.invT)
	b.setT("mot.mott", v.motT)
	b.setT("mot.busv", v.busV)
	b.setT("mot.busa", v.busA)
	b.setT("mot.keyv", v.keyV)
	b.setT("mot.fault", v.faultStr)
	b.setC("mot.fault", v.faultCls)
	b.setT("mot.flags", v.flags)
}

type bmsView struct {
	badge, badgeCls      string
	meta                 string
	pillsHidden          bool
	aon, rdy, chg, mode  bool
	supV, supCls         string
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

func applyBMS(b *patchBuilder, s state.Snapshot) {
	v := computeBMS(s)
	b.setT("bms.badge", v.badge)
	b.setC("bms.badge", v.badgeCls)
	b.setT("bms.v", v.meta)
	b.setH("bms.pills", v.pillsHidden)
	aon := relayPillClass(v.aon)
	rdy := relayPillClass(v.rdy)
	chg := relayPillClass(v.chg)
	b.setC("bms.s.aon", aon)
	b.setC("bms.s.rdy", rdy)
	b.setC("bms.s.chg", chg)
	b.setC("bms.d.aon", aon)
	b.setC("bms.d.rdy", rdy)
	b.setC("bms.d.chg", chg)
	b.setC("bms.d.mode", relayPillClass(v.mode))
	b.setT("bms.d.v", v.supV)
	b.setC("bms.d.v", v.supCls)
}

type relaysView struct {
	badge, badgeCls      string
	pillsHidden          bool
	dis, chg, safe       bool
	k1, k2, k3, k4       bool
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

func applyRelays(b *patchBuilder, s state.Snapshot) {
	v := computeRelays(s)
	b.setT("rel.badge", v.badge)
	b.setC("rel.badge", v.badgeCls)
	b.setH("rel.pills", v.pillsHidden)
	dis := relayPillClass(v.dis)
	chg := relayPillClass(v.chg)
	safe := relayPillClass(v.safe)
	b.setC("rel.s.dis", dis)
	b.setC("rel.s.chg", chg)
	b.setC("rel.s.safe", safe)
	b.setC("rel.d.dis", dis)
	b.setC("rel.d.chg", chg)
	b.setC("rel.d.safe", safe)
	b.setC("rel.d.k1", relayPillClass(v.k1))
	b.setC("rel.d.k2", relayPillClass(v.k2))
	b.setC("rel.d.k3", relayPillClass(v.k3))
	b.setC("rel.d.k4", relayPillClass(v.k4))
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

func applyCharge(b *patchBuilder, s state.Snapshot) {
	d := diagnoseJ1772(s)
	b.setT("chg.badge", d.Badge)
	b.setC("chg.badge", "badge tone-"+string(d.BadgeTone))
	b.setT("chg.meta", computeChargeMeta(s, d))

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

func applyCells(b *patchBuilder, s state.Snapshot) {
	v := computeCells(s)
	b.setT("cells.sum", v.summary)
	if v.balCount > 0 {
		b.setT("cells.bal", fmt.Sprintf("BAL %d", v.balCount))
		b.setH("cells.bal", false)
	} else {
		b.setT("cells.bal", "")
		b.setH("cells.bal", true)
	}

	prevN := b.prev.cellCount
	b.prev.cellCount = v.cellCount
	if b.emit && prevN != v.cellCount {
		b.patch.ReloadCells = true
	}
	for _, tile := range v.tiles {
		key := fmt.Sprintf("cell.%d", tile.idx)
		b.setT(key, tile.label)
		b.setC(key, tile.cls)
	}
	for m, delta := range v.modDeltas {
		b.setT(fmt.Sprintf("mod.%d", m), delta)
	}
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

func applyPack(b *patchBuilder, s state.Snapshot) {
	v := computePack(s)
	b.setT("pack.meta", v.meta)
	b.setT("pack.ah", v.ah)
	b.setT("pack.dod", v.dod)
	b.setT("pack.soh", v.soh)
	b.setT("pack.cyc", v.cyc)
	b.setT("pack.openv", v.openV)
	b.setT("pack.sumv", v.sumV)
	b.setT("pack.res", v.res)
}
