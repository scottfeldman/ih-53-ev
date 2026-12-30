package web

import (
	"fmt"
	"math"
	"strings"

	. "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

// ThemeIconSVG renders a crisp Sun (currently dark -> switch to light)
// or Moon (currently light -> switch to dark) icon for the top-right toggle.
func ThemeIconSVG(dark bool) Node {
	if dark {
		return Raw(`<svg class="ico" viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41"/></svg>`)
	}
	return Raw(`<svg class="ico" viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/></svg>`)
}

// displayPackA zeros out 1-LSB Orion current-sensor noise (±0.1–0.2 A) when
// idle so zero-current displays don't flicker between 0.0 A and -0.1 A.
func displayPackA(a float64) float64 {
	if math.Abs(a) < 0.25 {
		return 0
	}
	return a
}

type powerRailView struct {
	disY     string
	disH     string
	disColor string
	chgH     string
	kwText   string
	kwCls    string
	ampText  string
	dclLabel string
	cclLabel string
}

func computePowerRail(s state.Snapshot) powerRailView {
	stale := s.Orion.PackStale()
	dcl := s.Orion.DCL
	if dcl < 20 {
		dcl = 100
	}
	ccl := s.Orion.CCL
	if ccl <= 0 {
		ccl = 50
	}

	packA := displayPackA(s.Orion.PackA)
	var disFrac, chgFrac float64
	if !stale {
		if packA > 0.1 {
			disFrac = clamp01(packA / dcl)
			if disFrac < 0.02 {
				disFrac = 0.02
			}
		} else if packA < -0.1 {
			chgFrac = clamp01((-packA) / ccl)
			if chgFrac < 0.02 {
				chgFrac = 0.02
			}
		}
	}

	// SVG coordinates: height 600, center y = 300, half-travel = 276 (y=24..300 discharge, 300..576 charge).
	const midY = 300.0
	const halfH = 276.0
	disH := disFrac * halfH
	chgH := chgFrac * halfH
	disColor := "var(--pwr-dis)"
	if disFrac >= 0.80 {
		disColor = "var(--warn)"
	}

	kwText := "—"
	ampText := "— A"
	kwCls := "rail-kw"
	if !stale {
		kw := s.Orion.PackV * packA / 1000.0
		if math.Abs(kw) < 0.05 {
			kw = 0
		}
		kwText = fmt.Sprintf("%.1f", kw)
		ampText = fmt.Sprintf("%.1f A", packA)
		if packA < -0.5 {
			kwCls += " chg"
		} else if disFrac >= 0.80 {
			kwCls += " warn"
		}
	}

	dclLabel := "DCL —"
	cclLabel := "CCL —"
	if !s.Orion.Stale() {
		dclLabel = fmt.Sprintf("%.0fA", s.Orion.DCL)
		cclLabel = fmt.Sprintf("%.0fA", s.Orion.CCL)
	}

	return powerRailView{
		disY:     fmt.Sprintf("%.1f", midY-disH),
		disH:     fmt.Sprintf("%.1f", disH),
		disColor: disColor,
		chgH:     fmt.Sprintf("%.1f", chgH),
		kwText:   kwText,
		kwCls:    kwCls,
		ampText:  ampText,
		dclLabel: dclLabel,
		cclLabel: cclLabel,
	}
}

// PowerRail renders the Tesla-style vertical discharging/charging power bar on the left edge.
// Centerline is 0 kW; discharge grows upward (white -> amber near DCL), charge/regen grows downward (green).
func PowerRail(s state.Snapshot) Node {
	v := computePowerRail(s)

	var svg strings.Builder
	svg.WriteString(`<svg class="rail-svg" viewBox="0 0 64 600" preserveAspectRatio="none" aria-label="Power meter">`)
	// Track background
	svg.WriteString(`<rect x="26" y="24" width="12" height="552" rx="6" fill="var(--track)"/>`)
	// Subtle quarter ticks
	for _, ty := range []int{93, 162, 231, 369, 438, 507} {
		fmt.Fprintf(&svg, `<line x1="16" y1="%d" x2="23" y2="%d" stroke="var(--border-hi)" stroke-width="1.5"/>`, ty, ty)
	}
	// Limit end-caps (DCL top, CCL bottom)
	svg.WriteString(`<line x1="14" y1="24" x2="50" y2="24" stroke="var(--muted)" stroke-width="2" stroke-linecap="round"/>`)
	svg.WriteString(`<line x1="14" y1="576" x2="50" y2="576" stroke="var(--pwr-chg)" stroke-width="2" stroke-linecap="round" opacity="0.65"/>`)
	// Active discharge bar (up from center)
	fmt.Fprintf(&svg, `<rect data-a="rail.dis" x="26" y="%s" width="12" height="%s" rx="4" fill="%s"/>`, v.disY, v.disH, v.disColor)
	// Active charge/regen bar (down from center)
	fmt.Fprintf(&svg, `<rect data-a="rail.chg" x="26" y="300.0" width="12" height="%s" rx="4" fill="var(--pwr-chg)"/>`, v.chgH)
	// Zero centerline
	svg.WriteString(`<line x1="10" y1="300" x2="54" y2="300" stroke="var(--text)" stroke-width="2.5" stroke-linecap="round"/>`)
	svg.WriteString(`</svg>`)

	return Div(Class("rail-inner"),
		Div(Class("rail-head"),
			Div(Class("rail-tag"), Text("DIS")),
			Div(Class("rail-lim"), Attr("data-t", "rail.dcl"), Text(v.dclLabel)),
		),
		Div(Class("rail-track"), Raw(svg.String())),
		Div(Class("rail-foot"),
			Div(Class("rail-lim chg"), Attr("data-t", "rail.ccl"), Text(v.cclLabel)),
			Div(Class("rail-tag chg"), Text("CHG")),
			Div(Class(v.kwCls), Attr("data-t", "rail.kw"), Attr("data-c", "rail.kw"), Text(v.kwText)),
			Div(Class("rail-unit"), Text("kW")),
			Div(Class("rail-amp"), Attr("data-t", "rail.amp"), Text(v.ampText)),
		),
	)
}

type rpmGaugeView struct {
	arcD     string
	arcColor string
	arcVis   string
	valText  string
	subText  string
	valFill  string
	thrW     string
	thrVis   string
	thrLabel string
}

func computeRPMGauge(s state.Snapshot) rpmGaugeView {
	stale := s.Hyper.Stale()
	const maxRPM = 6000.0
	const cx, cy, r = 135.0, 134.0, 98.0
	const startDeg = 160.0 // lower-left
	const sweepDeg = 220.0 // clockwise to 380° (lower-right)

	rpm := 0.0
	if !stale {
		rpm = math.Abs(s.Hyper.MotorRPM)
	}
	frac := clamp01(rpm / maxRPM)

	arcColor := "var(--rpm-arc)"
	if rpm >= 5200 {
		arcColor = "var(--fault)"
	} else if rpm >= 4400 {
		arcColor = "var(--warn)"
	}

	arcD := ""
	arcVis := "hidden"
	if !stale && frac > 0.005 {
		arcD = arcPath(cx, cy, r, startDeg, startDeg+sweepDeg*frac)
		arcVis = "visible"
	}

	valText := "—"
	subText := "X1 OFFLINE"
	valFill := "var(--muted)"
	if !stale {
		valText = fmt.Sprintf("%.0f", s.Hyper.MotorRPM)
		subText = "MOTOR RPM"
		valFill = "var(--text)"
	}

	thr := 0.0
	thrLabel := "THR —"
	if !stale {
		thr = clamp01(s.Hyper.ThrottlePct / 100.0)
		thrLabel = fmt.Sprintf("THR %.0f%%", s.Hyper.ThrottlePct)
	}
	thrW := "0.0"
	thrVis := "hidden"
	if !stale && thr > 0 {
		thrW = fmt.Sprintf("%.1f", 160.0*thr)
		thrVis = "visible"
	}

	return rpmGaugeView{
		arcD:     arcD,
		arcColor: arcColor,
		arcVis:   arcVis,
		valText:  valText,
		subText:  subText,
		valFill:  valFill,
		thrW:     thrW,
		thrVis:   thrVis,
		thrLabel: thrLabel,
	}
}

// RPMGaugeSVG renders a Tesla-inspired clean 240-degree SVG motor RPM arc gauge (0-6000 RPM).
func RPMGaugeSVG(s state.Snapshot) Node {
	const maxRPM = 6000.0
	const cx, cy, r = 135.0, 134.0, 98.0
	const startDeg = 160.0 // lower-left
	const sweepDeg = 220.0 // clockwise to 380° (lower-right)

	v := computeRPMGauge(s)
	bgPath := arcPath(cx, cy, r, startDeg, startDeg+sweepDeg)
	redStart := startDeg + sweepDeg*(5000.0/maxRPM)
	redPath := arcPath(cx, cy, r, redStart, startDeg+sweepDeg)

	var svg strings.Builder
	svg.WriteString(`<svg class="rpm-svg" viewBox="0 0 270 218" aria-label="Motor RPM gauge">`)
	fmt.Fprintf(&svg, `<path d="%s" fill="none" stroke="var(--track)" stroke-width="14" stroke-linecap="round"/>`, bgPath)
	fmt.Fprintf(&svg, `<path d="%s" fill="none" stroke="var(--fault)" stroke-width="14" stroke-linecap="round" opacity="0.28"/>`, redPath)
	fmt.Fprintf(&svg, `<path data-a="rpm.arc" d="%s" fill="none" stroke="%s" stroke-width="14" stroke-linecap="round" visibility="%s"/>`, v.arcD, v.arcColor, v.arcVis)

	// Major ticks 0..6 (×1000)
	for i := 0; i <= 6; i++ {
		deg := startDeg + sweepDeg*(float64(i)/6.0)
		rad := deg * math.Pi / 180.0
		x1 := cx + (r-15)*math.Cos(rad)
		y1 := cy + (r-15)*math.Sin(rad)
		x2 := cx + (r-24)*math.Cos(rad)
		y2 := cy + (r-24)*math.Sin(rad)
		tx := cx + (r-36)*math.Cos(rad)
		ty := cy + (r-36)*math.Sin(rad) + 4
		stroke := "var(--muted)"
		if i >= 5 {
			stroke = "var(--fault)"
		}
		fmt.Fprintf(&svg, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="2" stroke-linecap="round"/>`, x1, y1, x2, y2, stroke)
		fmt.Fprintf(&svg, `<text x="%.1f" y="%.1f" text-anchor="middle" fill="%s" font-size="13" font-weight="700">%d</text>`, tx, ty, stroke, i)
	}

	fmt.Fprintf(&svg, `<text data-t="rpm.val" data-a="rpm.val" x="%.1f" y="132" text-anchor="middle" fill="%s" font-size="42" font-weight="700" class="tnum">%s</text>`, cx, v.valFill, v.valText)
	fmt.Fprintf(&svg, `<text data-t="rpm.sub" x="%.1f" y="154" text-anchor="middle" fill="var(--muted)" font-size="11" font-weight="700" letter-spacing="1">%s</text>`, cx, v.subText)

	// Throttle bar along bottom of RPM dial
	svg.WriteString(`<rect x="55" y="182" width="160" height="8" rx="4" fill="var(--track)"/>`)
	fmt.Fprintf(&svg, `<rect data-a="rpm.thr" x="55" y="182" width="%s" height="8" rx="4" fill="var(--accent)" visibility="%s"/>`, v.thrW, v.thrVis)
	fmt.Fprintf(&svg, `<text data-t="rpm.thrlbl" x="135" y="208" text-anchor="middle" fill="var(--muted)" font-size="12" font-weight="600">%s</text>`, v.thrLabel)
	svg.WriteString(`</svg>`)

	return Raw(svg.String())
}

const socBoltPath = "M55 10 L43 26 H52 L47 38 L61 21 H52 Z"

type socBatteryView struct {
	fillW     string
	fillColor string
	fillVis   string
	boltD     string
}

func computeSOCBattery(pct float64, charging, stale bool) socBatteryView {
	p := clamp01(pct / 100.0)
	fillColor := "var(--accent)"
	if stale {
		fillColor = "var(--muted)"
		p = 0
	} else if pct <= 10 {
		fillColor = "var(--fault)"
	} else if pct <= 20 {
		fillColor = "var(--warn)"
	}

	fillW := 86.0 * p
	wStr := "0.0"
	fillVis := "hidden"
	if fillW > 0 {
		w := fillW
		if w < 6 {
			w = 6
		}
		wStr = fmt.Sprintf("%.1f", w)
		fillVis = "visible"
	}
	boltD := ""
	if charging && !stale {
		boltD = socBoltPath
	}
	return socBatteryView{
		fillW:     wStr,
		fillColor: fillColor,
		fillVis:   fillVis,
		boltD:     boltD,
	}
}

// SOCBatterySVG renders a sleek horizontal Tesla-style battery graphic next to %SOC.
func SOCBatterySVG(pct float64, charging, stale bool) Node {
	v := computeSOCBattery(pct, charging, stale)
	var svg strings.Builder
	svg.WriteString(`<svg class="batt-svg" viewBox="0 0 116 48" width="116" height="48" aria-label="Battery level">`)
	// Outer shell
	svg.WriteString(`<rect x="2" y="4" width="98" height="40" rx="10" fill="var(--track)" stroke="var(--border-hi)" stroke-width="2.5"/>`)
	// Positive terminal cap
	svg.WriteString(`<rect x="103" y="15" width="9" height="18" rx="3.5" fill="var(--border-hi)"/>`)
	// Charge fill
	fmt.Fprintf(&svg, `<rect data-a="soc.fill" x="8" y="10" width="%s" height="28" rx="6" fill="%s" visibility="%s"/>`, v.fillW, v.fillColor, v.fillVis)
	// Charging bolt overlay (high-contrast at any SOC in both dark & light themes)
	fmt.Fprintf(&svg, `<path data-a="soc.bolt" d="%s" fill="var(--text)" stroke="var(--bg)" stroke-width="1.5" stroke-linejoin="round"/>`, v.boltD)
	svg.WriteString(`</svg>`)
	return Raw(svg.String())
}

// J1772 charging chain diagnostic model.
type nodeStatus string

const (
	stIdle   nodeStatus = "idle"
	stOK     nodeStatus = "ok"
	stActive nodeStatus = "active"
	stWarn   nodeStatus = "warn"
	stFault  nodeStatus = "fault"
)

type j1772Stage struct {
	Name   string
	Detail string
	Status nodeStatus
}

type j1772Diag struct {
	PlugState   int    // 0..4 when 0x6B4 live, -1 when fallback
	Badge       string // e.g. "STATE 4 · CHARGING"
	BadgeTone   nodeStatus
	Callout     string
	CalloutTone nodeStatus
	Stages      [5]j1772Stage
	Has0x6B4    bool
}

func diagnoseJ1772(s state.Snapshot) j1772Diag {
	o := s.Orion
	c := s.Charger
	has6B4 := !o.J1772Stale()
	hasRelays := !o.PackStale()
	chgOnline := !c.Stale()

	d := j1772Diag{
		PlugState: -1,
		Has0x6B4:  has6B4,
		Stages: [5]j1772Stage{
			{Name: "J1772 INLET", Detail: "CP / PP", Status: stIdle},
			{Name: "ORION BMS", Detail: "NO DATA", Status: stIdle},
			{Name: "K1 RELAY", Detail: "AC L1/L2", Status: stIdle},
			{Name: "TSM2500", Detail: "OFFLINE", Status: stIdle},
			{Name: "HV PACK", Detail: "—", Status: stIdle},
		},
	}

	// Fill live telemetry labels on stages first.
	if !o.Stale() {
		d.Stages[1].Detail = fmt.Sprintf("CCL %.0f A", o.CCL)
		d.Stages[1].Status = stOK
	} else {
		d.Stages[1].Status = stFault
	}
	if hasRelays {
		if o.ChargerSafety() {
			d.Stages[2].Detail = "SAFE ON"
			d.Stages[2].Status = stOK
		} else {
			d.Stages[2].Detail = "SAFE OFF"
			d.Stages[2].Status = stIdle
		}
	}
	if chgOnline {
		d.Stages[3].Detail = fmt.Sprintf("%.1fV %.1fA", c.OutputV, c.OutputA)
		d.Stages[3].Status = stOK
		if c.Charging {
			d.Stages[3].Status = stActive
		}
	}
	if !o.PackStale() {
		pa := displayPackA(o.PackA)
		d.Stages[4].Detail = fmt.Sprintf("%.1fV %.1fA", o.PackV, pa)
		if pa < -0.5 {
			d.Stages[4].Status = stActive
		} else {
			d.Stages[4].Status = stOK
		}
	}

	// Charger fault helper.
	chargerFault := ""
	if chgOnline {
		switch {
		case c.HardwareError:
			chargerFault = "TSM2500 hardware error"
		case c.HighTempProt:
			chargerFault = "TSM2500 over-temperature protection"
		case c.InputVoltageErr:
			chargerFault = "TSM2500 AC input voltage error (check L1/L2 & K1)"
		case c.CommError:
			chargerFault = "TSM2500 CAN comm timeout (check CAN1)"
		case !c.BatteryConn:
			chargerFault = "TSM2500 reports battery disconnected (check SB50 & 32 A breaker)"
		}
	}

	if has6B4 {
		ps := int(o.J1772PlugState)
		d.PlugState = ps
		switch ps {
		case 0:
			d.Badge = "STATE 0 · PLUG ERROR"
			d.BadgeTone = stFault
			d.Stages[0].Detail = "PP/CP ERR"
			d.Stages[0].Status = stFault
			d.Callout = "State 0 (Invalid): Proximity/Pilot out of range — check PP (brown/white), CP (orange/white), and J1772 ground bond to BMS GND."
			d.CalloutTone = stFault
		case 1:
			d.Badge = "STATE 1 · UNPLUGGED"
			d.BadgeTone = stIdle
			d.Stages[0].Detail = "OPEN"
			d.Stages[0].Status = stIdle
			d.Callout = "State 1: J1772 plug disconnected. Ready to drive."
			d.CalloutTone = stIdle
		case 2:
			d.Badge = "STATE 2 · ABORT"
			d.BadgeTone = stWarn
			d.Stages[0].Detail = "LATCH HELD"
			d.Stages[0].Status = stWarn
			d.Callout = "State 2 (Abort): J1772 plug inserted with release button depressed — release handle latch to start charging."
			d.CalloutTone = stWarn
		case 3:
			d.Badge = "STATE 3 · READY"
			d.BadgeTone = stWarn
			d.Stages[0].Detail = "LATCHED"
			d.Stages[0].Status = stOK
			if o.CCL <= 0 {
				d.Stages[1].Detail = "CCL 0 A"
				d.Stages[1].Status = stWarn
				d.Callout = "State 3 (Ready): Plug latched, but BMS CCL is 0 A (pack full, cold/hot, or fault)."
				d.CalloutTone = stWarn
			} else if hasRelays && !o.AlwaysOn() && !o.IsChargingInput() {
				d.Stages[1].Detail = "NO PWR"
				d.Stages[1].Status = stWarn
				d.Callout = "State 3 (Ready): BMS lacks Always-On / Charge 12 V power to activate EVSE."
				d.CalloutTone = stWarn
			} else {
				d.Stages[1].Status = stWarn
				d.Callout = fmt.Sprintf("State 3 (Ready): Plug latched, negotiating with EVSE (AC limit %.0f A) — waiting for State 4.", o.J1772ACLimitA)
				d.CalloutTone = stWarn
			}
		case 4:
			d.Badge = "STATE 4 · CHARGING"
			d.BadgeTone = stActive
			d.Stages[0].Detail = fmt.Sprintf("%.0fA AC", o.J1772ACLimitA)
			d.Stages[0].Status = stActive
			d.Stages[1].Status = stActive
			if chargerFault != "" {
				d.Stages[3].Status = stFault
				d.Callout = "State 4 active, fault at charger: " + chargerFault
				d.CalloutTone = stFault
			} else if hasRelays && !o.ChargerSafety() {
				d.Stages[2].Status = stWarn
				d.Callout = "State 4 (EVSE active), but K1 Charger Safety output is OFF — check BMS Charge Power (RAC02 12 V) and CCL."
				d.CalloutTone = stWarn
			} else {
				d.Stages[2].Status = stActive
				if chgOnline {
					d.Stages[3].Status = stActive
					d.Callout = fmt.Sprintf("State 4: J1772 connected & charging (EVSE %.0f A / %.0f V / %.1f kW · Charger %.1f V %.1f A).",
						o.J1772ACLimitA, o.J1772ACV, o.J1772ACPowerW/1000.0, c.OutputV, c.OutputA)
					d.CalloutTone = stActive
				} else if !o.PackStale() && o.PackA < -0.5 {
					d.Stages[3].Detail = "BENCH / NO CAN"
					d.Stages[3].Status = stWarn
					d.Callout = fmt.Sprintf("State 4: J1772 connected & pack charging at %.1f A (TSM2500 CAN not seen).", -o.PackA)
					d.CalloutTone = stActive
				} else {
					d.Stages[3].Status = stWarn
					d.Callout = "State 4: EVSE active & K1 closed, waiting on TSM2500 CAN status (check charger AC/CAN1)."
					d.CalloutTone = stWarn
				}
			}
		default:
			d.Badge = fmt.Sprintf("STATE %d · UNKNOWN", ps)
			d.BadgeTone = stWarn
			d.Stages[0].Status = stWarn
			d.Callout = fmt.Sprintf("Unexpected J1772 Plug State %d from Orion 0x6B4.", ps)
			d.CalloutTone = stWarn
		}
		return d
	}

	// Fallback when 0x6B4 is not yet broadcasting: infer chain from 0x6B0 Relay_State + TSM2500 + PackA.
	d.Stages[0].Detail = "NO 0x6B4"
	switch {
	case o.Stale():
		d.Badge = "BMS OFFLINE"
		d.BadgeTone = stFault
		d.Callout = "No Orion BMS frames on can0."
		d.CalloutTone = stFault
	case chargerFault != "":
		d.Badge = "CHARGER FAULT"
		d.BadgeTone = stFault
		d.Stages[3].Status = stFault
		d.Callout = chargerFault + " (add 0x6B4 in Orion for J1772 plug states 0–4)."
		d.CalloutTone = stFault
	case s.IsCharging():
		d.Badge = "CHARGING · NO 0x6B4"
		d.BadgeTone = stActive
		d.Stages[0].Status = stOK
		d.Stages[1].Status = stActive
		if hasRelays && o.ChargerSafety() {
			d.Stages[2].Status = stActive
		}
		if chgOnline {
			d.Stages[3].Status = stActive
			d.Callout = fmt.Sprintf("Charging via TSM2500 (%.1f V · %.1f A). Add 0x6B4 in Orion utility to show J1772 states 0–4.", c.OutputV, c.OutputA)
			d.CalloutTone = stActive
		} else {
			d.Stages[3].Detail = "NO CAN"
			d.Stages[3].Status = stWarn
			d.Callout = fmt.Sprintf("Pack charging at %.1f A (K1 Charger Safety %s, TSM2500 offline — bench supply?). Add 0x6B4 in Orion for J1772 states 0–4.",
				-o.PackA, onOff(hasRelays && o.ChargerSafety()))
			d.CalloutTone = stActive
		}
	case hasRelays && o.IsChargingInput() && !o.ChargerSafety():
		d.Badge = "CHARGE BLOCKED"
		d.BadgeTone = stWarn
		d.Stages[1].Status = stWarn
		d.Stages[2].Status = stWarn
		d.Callout = "Charge 12 V (RAC02) is present, but K1 Charger Safety is OFF — check CCL, faults, or pack full."
		d.CalloutTone = stWarn
	default:
		d.Badge = "IDLE · ADD 0x6B4"
		d.BadgeTone = stIdle
		d.Callout = "Not charging. Program custom message 0x6B4 in Orion utility to display live J1772 plug states (0–4)."
		d.CalloutTone = stIdle
	}
	return d
}

func onOff(b bool) string {
	if b {
		return "ON"
	}
	return "OFF"
}

// J1772Diagram renders the inline SVG charging state schematic, 0-4 state stepper, and diagnostic callout.
func J1772Diagram(s state.Snapshot) Node {
	return renderJ1772Diagram(diagnoseJ1772(s))
}

func j1772ArrowColor(cur, next nodeStatus) string {
	if cur == stActive && (next == stActive || next == stOK) {
		return "var(--pwr-chg)"
	}
	if cur == stFault || next == stFault {
		return "var(--fault)"
	}
	if cur == stWarn || next == stWarn {
		return "var(--warn)"
	}
	return "var(--border-hi)"
}

func j1772StepClass(plugState, n int) string {
	cls := "jstep"
	if plugState == n {
		switch n {
		case 0:
			cls += " fault"
		case 2, 3:
			cls += " warn"
		case 4:
			cls += " active"
		default:
			cls += " on"
		}
	}
	return cls
}

func renderJ1772Diagram(d j1772Diag) Node {
	var svg strings.Builder
	svg.WriteString(`<svg class="j1772-svg" viewBox="0 0 820 112" aria-label="J1772 charging state diagram">`)
	// 5 boxes across 820 px: width 140, gap 24 -> 5*140 + 4*24 = 796, left margin 12.
	const boxW, boxH, gap, startX, boxY = 140, 82, 24, 12, 15
	for i, st := range d.Stages {
		x := startX + i*(boxW+gap)
		stroke, fill, dot := stageColors(st.Status)
		fmt.Fprintf(&svg, `<rect data-a="j.box%d" x="%d" y="%d" width="%d" height="%d" rx="12" fill="%s" stroke="%s" stroke-width="2"/>`,
			i, x, boxY, boxW, boxH, fill, stroke)
		fmt.Fprintf(&svg, `<circle data-a="j.dot%d" cx="%d" cy="%d" r="5" fill="%s"/>`, i, x+16, boxY+20, dot)
		fmt.Fprintf(&svg, `<text x="%d" y="%d" fill="var(--muted)" font-size="11" font-weight="700" letter-spacing="0.6">%s</text>`,
			x+28, boxY+24, xmlEsc(st.Name))
		fmt.Fprintf(&svg, `<text data-t="j.det%d" x="%d" y="%d" text-anchor="middle" fill="var(--text)" font-size="14" font-weight="700" class="tnum">%s</text>`,
			i, x+boxW/2, boxY+56, xmlEsc(st.Detail))
		if i < 4 {
			ax1 := x + boxW + 2
			ax2 := x + boxW + gap - 4
			ay := boxY + boxH/2
			arrowStroke := j1772ArrowColor(st.Status, d.Stages[i+1].Status)
			fmt.Fprintf(&svg, `<line data-a="j.ln%d" x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-width="2.5" stroke-linecap="round"/>`, i, ax1, ay, ax2-4, ay, arrowStroke)
			fmt.Fprintf(&svg, `<path data-a="j.hd%d" d="M%d %d L%d %d L%d %d Z" fill="%s"/>`, i, ax2-5, ay-5, ax2+1, ay, ax2-5, ay+5, arrowStroke)
		}
	}
	svg.WriteString(`</svg>`)

	// State 0..4 stepper strip
	stateLabels := []struct {
		n    int
		text string
	}{
		{0, "0 ERR"},
		{1, "1 DISC"},
		{2, "2 ABORT"},
		{3, "3 READY"},
		{4, "4 CHG"},
	}
	steps := make([]Node, 0, len(stateLabels))
	for _, sl := range stateLabels {
		cls := j1772StepClass(d.PlugState, sl.n)
		steps = append(steps, Span(Class(cls), Attr("data-c", fmt.Sprintf("j.s%d", sl.n)), Text(sl.text)))
	}

	return Div(Class("j1772-wrap"),
		Div(Class("j1772-steps"), Group(steps)),
		Raw(svg.String()),
		Div(Class("j1772-callout tone-"+string(d.CalloutTone)),
			Attr("data-t", "j.call"),
			Attr("data-c", "j.call"),
			Text(d.Callout),
		),
	)
}

func stageColors(st nodeStatus) (stroke, fill, dot string) {
	switch st {
	case stActive:
		return "var(--pwr-chg)", "var(--tint-ok)", "var(--pwr-chg)"
	case stOK:
		return "var(--border-hi)", "var(--surface)", "var(--accent)"
	case stWarn:
		return "var(--warn)", "var(--tint-warn)", "var(--warn)"
	case stFault:
		return "var(--fault)", "var(--tint-fault)", "var(--fault)"
	default:
		return "var(--border)", "var(--surface)", "var(--muted)"
	}
}

func arcPath(cx, cy, r, startDeg, endDeg float64) string {
	sRad := startDeg * math.Pi / 180.0
	eRad := endDeg * math.Pi / 180.0
	x1 := cx + r*math.Cos(sRad)
	y1 := cy + r*math.Sin(sRad)
	x2 := cx + r*math.Cos(eRad)
	y2 := cy + r*math.Sin(eRad)
	large := 0
	if endDeg-startDeg > 180 {
		large = 1
	}
	return fmt.Sprintf("M %.2f %.2f A %.2f %.2f 0 %d 1 %.2f %.2f", x1, y1, r, r, large, x2, y2)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func xmlEsc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
