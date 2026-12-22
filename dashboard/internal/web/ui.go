package web

import (
	"fmt"
	"math"
	"time"

	. "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/orion"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

// NavTabs renders the SPA tab switcher (also used OOB on /views/* swaps).
func NavTabs(active string, oob bool) Node {
	tab := func(viewURL, pushURL, label, key string) Node {
		cls := "tab"
		if key == active {
			cls = "tab active"
		}
		return Button(
			Type("button"),
			Class(cls),
			Attr("hx-get", viewURL),
			Attr("hx-target", "#app-view"),
			Attr("hx-swap", "innerHTML"),
			Attr("hx-push-url", pushURL),
			Text(label),
		)
	}
	attrs := []Node{ID("nav-tabs"), Class("nav-tabs")}
	if oob {
		attrs = append(attrs, Attr("hx-swap-oob", "true"))
	}
	attrs = append(attrs,
		tab("/views/dash", "/", "Dash", "dash"),
		tab("/views/can", "/can", "CAN", "can"),
	)
	return Div(attrs...)
}

// TopbarStatus renders the live status pill, bus dots, and 12V low warning in the top bar.
func TopbarStatus(s state.Snapshot) Node {
	pillText, pillCls := "READY", "status-pill ok"
	switch {
	case s.AnyFault():
		pillText, pillCls = "FAULT", "status-pill fault"
	case s.Orion.Stale():
		pillText, pillCls = "BMS NO DATA", "status-pill warn"
	case s.IsCharging():
		pillText, pillCls = "CHARGING", "status-pill charge"
	}

	dot := func(name string, ok bool, warnOnly bool) Node {
		cls := "dot bad"
		if ok {
			cls = "dot ok"
		} else if warnOnly {
			cls = "dot idle"
		}
		return Span(Class("bus-chip"), Span(Class(cls)), Text(name))
	}

	parts := []Node{
		Span(Class(pillCls), Text(pillText)),
		Div(Class("bus-dots"),
			dot("BMS", !s.Orion.Stale(), false),
			dot("TSM2500", !s.Charger.Stale(), true),
			dot("X1", !s.Hyper.Stale(), true),
			dot("GPS", s.GPS.HasFix(), true),
		),
	}
	return Div(Class("top-status"), Group(parts))
}

// DashView renders the fullscreen 1920x1200 Tesla-inspired main driving + diagnosis cockpit.
func DashView(s state.Snapshot, packOpen bool) Node {
	packAttrs := []Node{
		ID("pack-panel"),
		Class("exp-card"),
		Attr("hx-post", "/api/pack-open"),
		Attr("hx-trigger", "toggle"),
		Attr("hx-swap", "none"),
		Attr("hx-vals", `js:{open: document.getElementById('pack-panel').open ? '1' : '0'}`),
	}
	if packOpen {
		packAttrs = append(packAttrs, Attr("open", "open"))
	}
	packAttrs = append(packAttrs,
		Summary(Class("exp-sum"),
			Div(Class("exp-sum-inner"),
				Attr("hx-get", "/partials/pack-sum"),
				Attr("hx-trigger", "every 500ms"),
				PackSummary(s),
			),
		),
		Div(Class("exp-body"),
			Div(Class("exp-body-inner"),
				Attr("hx-get", "/partials/pack-detail"),
				Attr("hx-trigger", "every 500ms"),
				PackDetail(s),
			),
		),
	)

	return Div(Class("cockpit"),
		// Left edge: Tesla-style vertical power bar
		Aside(ID("power-rail"), Class("power-rail"),
			Attr("hx-get", "/partials/power-rail"),
			Attr("hx-trigger", "every 250ms"),
			PowerRail(s),
		),

		// Left column: Speedometer + RPM, SOC + Battery icon, overhead energy flow, X1 / relays / BMS / faults
		Section(Class("col-left"),
			Div(ID("drive-cluster"), Class("card drive-card"),
				Attr("hx-get", "/partials/drive"),
				Attr("hx-trigger", "every 250ms"),
				DriveCluster(s),
			),
			Div(ID("soc-card"), Class("card soc-card"),
				Attr("hx-get", "/partials/soc"),
				Attr("hx-trigger", "every 400ms"),
				SOCStrip(s),
			),
			Div(ID("energy-card"), Class("card energy-card"),
				EnergyCard(s),
			),
			Div(Class("diag-grid"),
				Div(Class("diag-col"),
					El("details", Class("exp-card"),
						Summary(Class("exp-sum"),
							Div(Class("exp-sum-inner"),
								Attr("hx-get", "/partials/motor-sum"),
								Attr("hx-trigger", "every 500ms"),
								MotorSummary(s),
							),
						),
						Div(Class("exp-body"),
							Div(Class("exp-body-inner"),
								Attr("hx-get", "/partials/motor-detail"),
								Attr("hx-trigger", "every 500ms"),
								MotorDetail(s),
							),
						),
					),
					El("details", Class("exp-card"),
						Summary(Class("exp-sum"),
							Div(Class("exp-sum-inner"),
								Attr("hx-get", "/partials/bms-sum"),
								Attr("hx-trigger", "every 500ms"),
								BMSSummary(s),
							),
						),
						Div(Class("exp-body"),
							Div(Class("exp-body-inner"),
								Attr("hx-get", "/partials/bms-detail"),
								Attr("hx-trigger", "every 500ms"),
								BMSDetail(s),
							),
						),
					),
				),
				Div(Class("diag-col"),
					El("details", Class("exp-card"),
						Summary(Class("exp-sum"),
							Div(Class("exp-sum-inner"),
								Attr("hx-get", "/partials/relays-sum"),
								Attr("hx-trigger", "every 500ms"),
								RelaysSummary(s),
							),
						),
						Div(Class("exp-body"),
							Div(Class("exp-body-inner"),
								Attr("hx-get", "/partials/relays-detail"),
								Attr("hx-trigger", "every 500ms"),
								RelaysDetail(s),
							),
						),
					),
					El("details", Class("exp-card"),
						Summary(Class("exp-sum"),
							Div(Class("exp-sum-inner"),
								Attr("hx-get", "/partials/faults-sum"),
								Attr("hx-trigger", "every 500ms"),
								FaultsSummary(s),
							),
						),
						Div(Class("exp-body"),
							Div(Class("exp-body-inner"),
								Attr("hx-get", "/partials/faults-detail"),
								Attr("hx-trigger", "every 500ms"),
								FaultsDetail(s),
							),
						),
					),
				),
			),
		),

		// Right column: J1772, 5x6 Battery Cell Array, Pack Health
		Section(Class("col-right"),
			El("details", Class("exp-card"), Attr("open", "open"),
				Summary(Class("exp-sum"),
					Div(Class("exp-sum-inner"),
						Attr("hx-get", "/partials/charge-sum"),
						Attr("hx-trigger", "every 500ms"),
						ChargeSummary(s),
					),
				),
				Div(Class("exp-body"),
					Div(Class("exp-body-inner"),
						Attr("hx-get", "/partials/charge-flow"),
						Attr("hx-trigger", "every 500ms"),
						J1772Diagram(s),
					),
				),
			),
			Div(ID("cells-card"), Class("card cells-card"),
				Attr("hx-get", "/partials/cells"),
				Attr("hx-trigger", "every 500ms"),
				CellsCard(s),
			),
			El("details", packAttrs...),
		),
	)
}

// DriveCluster renders the hero speedometer + Motor RPM SVG arc gauge.
func DriveCluster(s state.Snapshot) Node {
	mph, src, ok := s.Speed()
	speedText := "—"
	speedCls := "speed-val nodata"
	if ok {
		speedText = fmt.Sprintf("%.0f", math.Round(mph))
		speedCls = "speed-val"
	}

	srcBadge := "SPEED TBD"
	srcCls := "src-pill"
	switch src {
	case "GPS":
		srcBadge = fmt.Sprintf("GPS · %d SAT", s.GPS.Satellites)
		srcCls = "src-pill ok"
	case "X1":
		srcBadge = "HYPER X1"
		srcCls = "src-pill ok"
	default:
		if !s.GPS.Stale() {
			srcBadge = fmt.Sprintf("GPS NO FIX · %d SAT", s.GPS.Satellites)
		}
	}

	tempStr := "—"
	if !s.Orion.Stale() {
		tempStr = fmt.Sprintf("%.0f °C", s.Orion.AvgTempC)
	}
	limStr := "—"
	if !s.Orion.Stale() {
		limStr = fmt.Sprintf("%.0f / %.0f A", s.Orion.DCL, s.Orion.CCL)
	}

	return Div(Class("drive-grid"),
		Div(Class("speedo-pane"),
			Div(Class("speedo-top"),
				Span(Class("card-label"), Text("SPEED")),
				Span(Class(srcCls), Text(srcBadge)),
			),
			Div(Class("speed-hero"),
				Span(Class(speedCls), Text(speedText)),
				Span(Class("speed-unit"), Text("MPH")),
			),
			Div(Class("speed-meta"),
				Div(Class("mini-kv"),
					Span(Class("mini-k"), Text("DCL / CCL")),
					Span(Class("mini-v tnum"), Text(limStr)),
				),
				Div(Class("mini-kv"),
					Span(Class("mini-k"), Text("PACK TEMP")),
					Span(Class("mini-v tnum"), Text(tempStr)),
				),
			),
		),
		Div(Class("rpm-pane"),
			RPMGaugeSVG(s),
		),
	)
}

// SOCStrip renders %SOC next to the horizontal Tesla-style battery graphic + inline pack V/A/kW.
func SOCStrip(s state.Snapshot) Node {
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
		vStr = fmt.Sprintf("%.1f V", s.Orion.PackV)
		aStr = fmt.Sprintf("%.1f A", s.Orion.PackA)
		kw := s.Orion.PackKW()
		if math.Abs(kw) < 0.05 {
			kw = 0
		}
		kwStr = fmt.Sprintf("%.1f kW", kw)
	}

	return Div(Class("soc-strip"),
		Div(Class("soc-left"),
			Div(Class("soc-num tnum"), Text(socText)),
			SOCBatterySVG(s.Orion.SOCPct, s.IsCharging(), stale),
		),
		Div(Class("soc-metrics"),
			kvItem("PACK V", vStr, ""),
			kvItem("CURRENT", aStr, ""),
			kvItem("POWER", kwStr, ""),
		),
	)
}

// ChargeSummary renders the summary header of the J1772 charging card.
func ChargeSummary(s state.Snapshot) Node {
	d := diagnoseJ1772(s)
	extra := "TSM2500 offline"
	if !s.Charger.Stale() {
		extra = fmt.Sprintf("TSM %.1f V · %.1f A", s.Charger.OutputV, s.Charger.OutputA)
	} else if d.Has0x6B4 && s.Orion.J1772ACLimitA > 0 {
		extra = fmt.Sprintf("EVSE %.0f A", s.Orion.J1772ACLimitA)
	}
	return Div(Class("sum-row"),
		Div(Class("sum-title"),
			Span(Class("card-label"), Text("J1772 CHARGING")),
			Span(Class("badge tone-"+string(d.BadgeTone)), Text(d.Badge)),
		),
		Span(Class("sum-meta tnum"), Text(extra)),
	)
}

// MotorSummary renders the collapsed Motor / HyPer X1 card header.
func MotorSummary(s state.Snapshot) Node {
	badge, tone := "ONLINE", "ok"
	meta := "—"
	if s.Hyper.Stale() {
		badge, tone = "OFFLINE", "idle"
	} else if s.Hyper.HasFault() {
		badge, tone = fmt.Sprintf("FAULT %d", s.Hyper.FaultCode), "fault"
		meta = fmt.Sprintf("Inv %.0f°C · Mot %.0f°C", s.Hyper.InverterTempC, s.Hyper.MotorTempC)
	} else {
		meta = fmt.Sprintf("Inv %.0f°C · Mot %.0f°C", s.Hyper.InverterTempC, s.Hyper.MotorTempC)
	}
	return Div(Class("sum-row"),
		Div(Class("sum-title"),
			Span(Class("card-label"), Text("MOTOR & X1")),
			Span(Class("badge tone-"+tone), Text(badge)),
		),
		Span(Class("sum-meta tnum"), Text(meta)),
	)
}

// MotorDetail renders expanded HyPer X1 telemetry.
func MotorDetail(s state.Snapshot) Node {
	st := s.Hyper.Stale()
	faultStr := "None"
	faultCls := ""
	if st {
		faultStr = "NO DATA"
	} else if s.Hyper.HasFault() {
		faultStr = fmt.Sprintf("Code %d · Lvl %d", s.Hyper.FaultCode, s.Hyper.FaultLevel)
		faultCls = "val-fault"
	}
	return Div(Class("kv-grid"),
		kvItem("INV TEMP", fmtUnit(s.Hyper.InverterTempC, "°C", 0, st), ""),
		kvItem("MOT TEMP", fmtUnit(s.Hyper.MotorTempC, "°C", 0, st), ""),
		kvItem("DC BUS V", fmtUnit(s.Hyper.DCBusV, "V", 1, st), ""),
		kvItem("DC BUS A", fmtUnit(s.Hyper.DCBusA, "A", 1, st), ""),
		kvItem("KEY 12V", fmtUnit(s.Hyper.KeySwitchV, "V", 2, st), ""),
		kvItem("FAULT", faultStr, faultCls),
		kvItem("FLAGS", fmtHex16(s.Hyper.SystemFlags, st), ""),
	)
}

// RelaysSummary renders the collapsed Orion relay / contactor header.
func RelaysSummary(s state.Snapshot) Node {
	badge, tone := "OK", "ok"
	if s.Orion.Stale() {
		badge, tone = "NO DATA", "warn"
	}
	pills := []Node{}
	if !s.Orion.PackStale() {
		pills = append(pills,
			relayPill("Discharge Enable", s.Orion.DischargeRelay()),
			relayPill("Charge Enable", s.Orion.ChargeRelay()),
			relayPill("Charger Safety", s.Orion.ChargerSafety()),
		)
	}
	return Div(Class("sum-row"),
		Div(Class("sum-title"),
			Span(Class("card-label"), Text("RELAYS")),
			Span(Class("badge tone-"+tone), Text(badge)),
		),
		Div(Class("pill-strip summary-pills"), Group(pills)),
	)
}

// RelaysDetail renders expanded Orion relay outputs and inferred vehicle contactors.
func RelaysDetail(s state.Snapshot) Node {
	o := s.Orion
	pst := o.PackStale()
	return Div(Class("relays-detail"),
		relayGroup("RELAY STATUS",
			relayPill("Discharge Enable", !pst && o.DischargeRelay()),
			relayPill("Charge Enable", !pst && o.ChargeRelay()),
			relayPill("Charger Safety", !pst && o.ChargerSafety()),
		),
		relayGroup("VEHICLE",
			relayPill("K2", !pst && o.K2Closed()),
			relayPill("K4", !pst && o.K4Closed()),
			relayPill("T92", !pst && o.T92Closed()),
			relayPill("K3", !pst && o.K3Closed()),
		),
	)
}

// BMSSummary renders the collapsed Orion BMS header with the 12 V supply.
func BMSSummary(s state.Snapshot) Node {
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
	pills := []Node{}
	if !o.PackStale() {
		pills = append(pills,
			relayPill("Always-On Power", o.AlwaysOn()),
			relayPill("Ready Power", o.IsReadyInput()),
			relayPill("Charge Power", o.IsChargingInput()),
		)
	}
	return Div(Class("sum-row"),
		Div(Class("sum-title"),
			Span(Class("card-label"), Text("BMS")),
			Span(Class("badge tone-"+tone), Text(badge)),
		),
		Div(Class("sum-right"),
			Span(Class("sum-meta tnum"), Text(meta)),
			Div(Class("pill-strip summary-pills"), Group(pills)),
		),
	)
}

// BMSDetail renders Orion BMS flags and the 12 V supply readout.
func BMSDetail(s state.Snapshot) Node {
	o := s.Orion
	pst := o.PackStale()
	supCls := ""
	if !o.Stale() && o.SupplyV > 0 && o.SupplyV < 11.5 {
		supCls = "val-warn"
	}
	return Div(Class("bms-detail"),
		relayGroup("BMS FLAGS",
			relayPill("Always-On Power", !pst && o.AlwaysOn()),
			relayPill("Ready Power", !pst && o.IsReadyInput()),
			relayPill("Charge Power", !pst && o.IsChargingInput()),
			relayPill("Charge Mode", !pst && o.ChargeMode()),
		),
		Div(Class("kv-grid compact"),
			kvItem("BMS 12V", fmtUnit(o.SupplyV, "V", 1, o.Stale()), supCls),
		),
	)
}

// FaultsSummary renders the collapsed Orion DTC / MIL header.
func FaultsSummary(s state.Snapshot) Node {
	badge, tone := "OK", "ok"
	meta := ""
	if s.Orion.Stale() {
		badge, tone = "NO DATA", "warn"
	} else if s.Orion.FaultCount > 0 || len(s.Orion.DTCs) > 0 || (!s.Orion.PackStale() && s.Orion.MILActive()) {
		badge, tone = "FAULT", "fault"
		if len(s.Orion.DTCs) > 0 {
			meta = orion.DTCLabel(s.Orion.DTCs[0])
			if extra := len(s.Orion.DTCs) - 1; extra > 0 {
				meta = fmt.Sprintf("%s +%d", meta, extra)
			}
		}
	}
	right := []Node{}
	if meta != "" {
		right = append(right, Span(Class("sum-meta"), Text(meta)))
	}
	if !s.Orion.PackStale() {
		right = append(right, Div(Class("pill-strip summary-pills"), relayPillMIL(s.Orion.MILActive())))
	}
	return Div(Class("sum-row"),
		Div(Class("sum-title"),
			Span(Class("card-label"), Text("FAULTS")),
			Span(Class("badge tone-"+tone), Text(badge)),
		),
		Div(Class("sum-right"), Group(right)),
	)
}

// FaultsDetail renders Orion DTCs, MIL state, and the clear-faults action.
func FaultsDetail(s state.Snapshot) Node {
	o := s.Orion
	pst := o.PackStale()
	return Div(Class("faults-detail"),
		Div(Class("pill-strip wrap"), relayPillMIL(!pst && o.MILActive())),
		dtcBlock(o),
		Form(Method("post"), Action("/api/clear-faults"), Class("clear-form"),
			Input(Type("hidden"), Name("confirm"), Value("yes")),
			Button(Type("submit"), Class("btn danger sm"),
				Attr("onclick", "return confirm('Clear Orion fault codes via OBD2 Mode $04? Unplug CANdapter utility first.');"),
				Text("Clear Orion Faults"),
			),
			Span(Class("note inline"), Text("Unplug CANdapter utility before DTC poll or clear")),
		),
	)
}

func dtcBlock(o state.OrionState) Node {
	if o.Stale() {
		return Div(Class("dtc-list"), Div(Class("dtc-ok"), Text("NO DATA")))
	}
	if len(o.DTCs) > 0 {
		items := make([]Node, 0, len(o.DTCs))
		for _, code := range o.DTCs {
			items = append(items, Div(Class("dtc-item"), Text(orion.DTCLabel(code))))
		}
		return Div(Class("dtc-list"), Group(items))
	}
	if !o.PackStale() && o.MILActive() {
		msg := "MIL active · reading Orion DTCs…"
		if o.OBD2Busy {
			msg = "MIL active · close CANdapter utility to read DTCs"
		} else if !o.FaultsSeenAt.IsZero() {
			msg = "MIL active · no stored DTC"
		}
		return Div(Class("dtc-list"), Div(Class("dtc-item"), Text(msg)))
	}
	return Div(Class("dtc-list"), Div(Class("dtc-ok"), Text("No active faults")))
}

// PackSummary renders the collapsed Pack Health & Voltages summary strip.
func PackSummary(s state.Snapshot) Node {
	st := s.Orion.Stale()
	meta := "NO DATA"
	if !st {
		meta = fmt.Sprintf("%.1f Ah · SOH %.0f%% · T %.0f…%.0f °C",
			s.Orion.PackAh, s.Orion.SOHPct, s.Orion.LowTempC, s.Orion.HighTempC)
	}
	return Div(Class("sum-row"),
		Div(Class("sum-title"),
			Span(Class("card-label"), Text("PACK HEALTH & VOLTAGES")),
		),
		Span(Class("sum-meta tnum"), Text(meta)),
	)
}

// PackDetail renders the expanded Pack Health & Voltages grid.
func PackDetail(s state.Snapshot) Node {
	o := s.Orion
	st := o.Stale()
	return Div(Class("kv-grid four"),
		kvItem("PACK AH", fmtUnit(o.PackAh, "Ah", 1, st), ""),
		kvItem("DOD", fmtUnit(o.DODPct, "%", 1, st), ""),
		kvItem("SOH", fmtUnit(o.SOHPct, "%", 0, st), ""),
		kvItem("CYCLES", fmtUnit(o.PackCycles, "", 0, st), ""),
		kvItem("OPEN V", fmtUnit(o.PackOpenV, "V", 1, st), ""),
		kvItem("SUMMED V", fmtUnit(o.PackSummedV, "V", 2, st), ""),
		kvItem("PACK R", fmtUnit(o.PackResOhm*1000, "mΩ", 1, st), ""),
	)
}

// CellsCard renders the 5x6 battery cell array with HTMX tap-for-details buttons.
func CellsCard(s state.Snapshot) Node {
	summary := "NO DATA"
	balCount := 0
	for _, c := range s.Orion.Cells {
		if c.Fresh(3*time.Second) && c.VoltageV >= 0.5 && c.Shunting {
			balCount++
		}
	}
	if !s.Orion.Stale() && (s.Orion.CellMinV > 0 || s.Orion.CellMaxV > 0 || len(s.Orion.Cells) > 0) {
		summary = fmt.Sprintf("min %.3f V · max %.3f V · Δ %.0f mV",
			s.Orion.CellMinV, s.Orion.CellMaxV, s.Orion.CellDeltaV*1000)
	}

	headRight := []Node{Span(Class("cells-summary tnum"), Text(summary))}
	if balCount > 0 {
		headRight = append(headRight, Span(Class("badge tone-fault"), Text(fmt.Sprintf("BAL %d", balCount))))
	}

	return Div(Class("cells-inner"),
		Div(Class("cells-head"),
			Span(Class("card-label"), Text("BATTERY CELL ARRAY (5 × 6)")),
			Div(Class("cells-head-r"), Group(headRight)),
		),
		cellGrid(s),
		P(Class("note"), Text("Tap any cell for open V, sag, IR, and balance · Red = balancing · Lowest cell outlined when Δ > 10 mV")),
	)
}

func cellGrid(s state.Snapshot) Node {
	modules := s.Orion.CellModules
	taps := s.Orion.CellTaps
	if modules == 0 {
		modules = 5
	}
	if taps == 0 {
		taps = 6
	}
	cells := s.Orion.Cells
	if len(cells) == 0 {
		return Div(Class("cell-empty"), Text("Waiting for Orion cell broadcast (ID 0x36 on CAN1)…"))
	}

	packMin, packMax := s.Orion.CellMinV, s.Orion.CellMaxV
	markLow := packMin > 0 && (packMax-packMin)*1000 > 10
	rows := make([]Node, 0, modules)
	for m := 0; m < modules; m++ {
		tapsNodes := make([]Node, 0, taps+2)
		tapsNodes = append(tapsNodes, Div(Class("cell-mod"), Text(fmt.Sprintf("M%d", m+1))))
		modMin, modMax := 0.0, 0.0
		modHave := false
		for t := 0; t < taps; t++ {
			idx := m*taps + t
			cls := "cell"
			label := "—"
			if idx < len(cells) {
				cell := cells[idx]
				if cell.Fresh(3*time.Second) && cell.VoltageV >= 0.5 {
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
			tapsNodes = append(tapsNodes, Button(
				Type("button"),
				Class(cls),
				Attr("data-id", fmt.Sprintf("%d", idx)),
				Attr("hx-get", fmt.Sprintf("/partials/cell/%d", idx)),
				Attr("hx-target", "#cell-pop"),
				Attr("hx-swap", "innerHTML"),
				Text(label),
			))
		}
		if modHave {
			tapsNodes = append(tapsNodes, Div(Class("cell-delta tnum"),
				Text(fmt.Sprintf("Δ%.0f", (modMax-modMin)*1000))))
		} else {
			tapsNodes = append(tapsNodes, Div(Class("cell-delta"), Text("")))
		}
		rows = append(rows, Div(Class("cell-row"), Group(tapsNodes)))
	}
	return Div(Class("cell-grid"), Group(rows))
}

// CellPopupCard renders the compact HTMX-polled floating card for one cell tap.
func CellPopupCard(s state.Snapshot, idx int) Node {
	taps := s.Orion.CellTaps
	if taps == 0 {
		taps = 6
	}
	mod := idx/taps + 1
	tap := idx%taps + 1
	title := fmt.Sprintf("CELL %d · M%d TAP %d", idx, mod, tap)

	vStr, ocvStr, sagStr, irStr, balStr := "NO DATA", "Open: —", "Sag: —", "IR: —", "Balance: —"
	if idx >= 0 && idx < len(s.Orion.Cells) {
		c := s.Orion.Cells[idx]
		if c.Fresh(3*time.Second) && c.VoltageV >= 0.5 {
			vStr = fmt.Sprintf("%.3f V", c.VoltageV)
			ocvStr = fmt.Sprintf("Open: %.3f V", c.OpenVoltageV)
			sagStr = fmt.Sprintf("Sag: %.1f mV", (c.OpenVoltageV-c.VoltageV)*1000)
			irStr = fmt.Sprintf("IR: %.2f mΩ", c.ResistancemOhm)
			if c.Shunting {
				balStr = "Balance: YES"
			} else {
				balStr = "Balance: no"
			}
		}
	}

	return Div(
		Class("cell-pop-card"),
		Attr("hx-get", fmt.Sprintf("/partials/cell/%d", idx)),
		Attr("hx-trigger", "every 500ms"),
		Attr("hx-swap", "outerHTML"),
		Button(Type("button"), Class("cell-pop-x"), Attr("data-close", "1"), Attr("aria-label", "Close"), Text("×")),
		Div(Class("card-label"), Text(title)),
		Div(Class("cell-pop-v tnum"), Text(vStr)),
		Div(Class("cell-pop-line tnum"), Text(ocvStr)),
		Div(Class("cell-pop-line tnum"), Text(sagStr)),
		Div(Class("cell-pop-line tnum"), Text(irStr)),
		Div(Class("cell-pop-line"), Text(balStr)),
	)
}

// CANDump renders the full-width live decoded CAN bus monitor tab.
func CANDump(frames []state.CANFrame, total uint64, hz float64, live bool) Node {
	ids := map[uint32]struct{}{}
	for _, f := range frames {
		ids[f.ID] = struct{}{}
	}
	status := fmt.Sprintf("%.0f /s · %d IDs · %d frames", hz, len(ids), total)
	if !live {
		status = "PAUSED · " + status
	}
	stopCls, goCls := "btn sm", "btn sm can-btn-on"
	if !live {
		stopCls, goCls = "btn sm can-btn-on", "btn sm"
	}
	body := []Node{Div(Class("can-empty"), Text("Waiting for frames…"))}
	if len(frames) > 0 {
		lines := make([]Node, 0, len(frames)+1)
		lines = append(lines, Div(Class("can-line can-cols"),
			Span(Class("can-raw"), Text("ID          DLC  data")),
			Span(Class("can-dec"), Text("decode")),
		))
		for _, f := range frames {
			dec := decodeCAN(f)
			if dec == "" {
				dec = "—"
			}
			lines = append(lines, Div(Class("can-line"),
				Span(Class("can-raw"), Text(formatCANLine(f))),
				Span(Class("can-dec"), Text(dec)),
			))
		}
		body = []Node{Div(Class("can-dump"), Group(lines))}
	}
	wrap := []Node{ID("can-live"), Class("can-view")}
	if live {
		wrap = append(wrap,
			Attr("hx-get", "/partials/can?live=1"),
			Attr("hx-trigger", "every 250ms"),
			Attr("hx-swap", "outerHTML"),
		)
	}
	return Div(append(wrap,
		Div(Class("card can-card"),
			Div(Class("can-head"),
				Div(
					Div(Class("card-label"), Text("LIVE CAN BUS (can0 · 250 kbps)")),
					Div(Class("can-sub tnum"), Text(status)),
				),
				Div(Class("can-btns"),
					Button(Type("button"), Class(stopCls),
						Attr("hx-get", "/partials/can?live=0"),
						Attr("hx-target", "#can-live"),
						Attr("hx-swap", "outerHTML"),
						Text("Stop"),
					),
					Button(Type("button"), Class(goCls),
						Attr("hx-get", "/partials/can?live=1"),
						Attr("hx-target", "#can-live"),
						Attr("hx-swap", "outerHTML"),
						Text("Continue"),
					),
				),
			),
			Group(body),
		),
	)...)
}

func kvItem(label, val, valCls string) Node {
	cls := "kv-v tnum"
	if valCls != "" {
		cls += " " + valCls
	}
	return Div(Class("kv"),
		Span(Class("kv-k"), Text(label)),
		Span(Class(cls), Text(val)),
	)
}

func relayPill(label string, on bool) Node {
	cls := "rpill"
	if on {
		cls += " on"
	}
	return Span(Class(cls), Text(label))
}

func relayPillMIL(on bool) Node {
	cls := "rpill"
	if on {
		cls += " on fault"
	}
	return Span(Class(cls), Text("Malfunction Indicator"))
}

func relayGroup(label string, pills ...Node) Node {
	return Div(Class("relay-group"),
		Div(Class("relay-group-label"), Text(label)),
		Div(Class("pill-strip wrap"), Group(pills)),
	)
}

func fmtUnit(v float64, unit string, decimals int, stale bool) string {
	if stale {
		return "—"
	}
	f := fmt.Sprintf("%.*f", decimals, v)
	if unit == "" {
		return f
	}
	return f + " " + unit
}

func fmtHex16(v uint16, stale bool) string {
	if stale {
		return "—"
	}
	return fmt.Sprintf("0x%04X", v)
}
