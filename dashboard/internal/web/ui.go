package web

import (
	"fmt"
	"math"

	. "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/canmap"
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
		tab("/views/schematic", "/schematic", "Schematic", "schematic"),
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

	dot := func(name, key string, ok bool, warnOnly bool) Node {
		cls := dotClass(ok, warnOnly)
		return Span(Class("bus-chip"), Span(Attr("data-c", key), Class(cls)), Text(name))
	}

	parts := []Node{
		Span(Class(pillCls), Attr("data-t", "top.pill"), Attr("data-c", "top.pill"), Text(pillText)),
		Div(Class("bus-dots"),
			dot("BMS", "top.bms", !s.Orion.Stale(), false),
			dot("TSM2500", "top.chg", !s.Charger.Stale(), true),
			dot("X1", "top.x1", !s.Hyper.Stale(), true),
			dot("GPS", "top.gps", !s.GPS.Stale(), true),
		),
	}
	return Div(Class("top-status"), Group(parts))
}

func dotClass(ok, warnOnly bool) string {
	if ok {
		return "dot ok"
	}
	if warnOnly {
		return "dot idle"
	}
	return "dot bad"
}

// DashView renders the fullscreen 1920x1200 Tesla-inspired main driving + diagnosis cockpit.
func DashView(s state.Snapshot) Node {
	engCardCls := "card energy-card " + energyStateClasses(diagnoseEnergy(s))
	return Div(Class("cockpit"),
		Attr("data-live-view", "dash"),
		Attr("data-live-seq", fmt.Sprintf("%d", s.Seq)),
		// Left edge: Tesla-style vertical power bar
		Aside(ID("power-rail"), Class("power-rail"),
			PowerRail(s),
		),

		// Left column: Speedometer + RPM, SOC + Battery icon, overhead energy flow, X1 / relays / BMS
		Section(Class("col-left"),
			Div(ID("drive-cluster"), Class("card drive-card"),
				DriveCluster(s),
			),
			Div(ID("soc-card"), Class("card soc-card"),
				SOCStrip(s),
			),
			Div(ID("energy-card"), Class(engCardCls),
				Attr("data-c", "eng.card"),
				EnergyCard(s),
			),
			Div(Class("diag-grid"),
				Div(Class("diag-col"),
					El("details", Class("exp-card"),
						Summary(Class("exp-sum"),
							Div(Class("exp-sum-inner"),
								MotorSummary(s),
							),
						),
						Div(Class("exp-body"),
							Div(Class("exp-body-inner"),
								MotorDetail(s),
							),
						),
					),
					El("details", Class("exp-card"),
						Summary(Class("exp-sum"),
							Div(Class("exp-sum-inner"),
								BMSSummary(s),
							),
						),
						Div(Class("exp-body"),
							Div(Class("exp-body-inner"),
								BMSDetail(s),
							),
						),
					),
				),
				Div(Class("diag-col"),
					El("details", Class("exp-card"),
						Summary(Class("exp-sum"),
							Div(Class("exp-sum-inner"),
								RelaysSummary(s),
							),
						),
						Div(Class("exp-body"),
							Div(Class("exp-body-inner"),
								RelaysDetail(s),
							),
						),
					),
				),
			),
		),

		// Right column: J1772, 5x6 Battery Cell Array, Pack Health
		Section(Class("col-right"),
			Div(ID("charge-panel"), Class("fix-card"),
				Div(Class("fix-head"),
					Div(Class("exp-sum-inner"),
						ChargeSummary(s),
					),
				),
				Div(Class("exp-body"),
					Div(Class("exp-body-inner"),
						J1772Diagram(s),
					),
				),
			),
			Div(ID("cells-card"), Class("card cells-card"),
				CellsCard(s),
			),
			Div(ID("pack-panel"), Class("fix-card"),
				Div(Class("fix-head"),
					Div(Class("exp-sum-inner"),
						PackSummary(s),
					),
				),
				Div(Class("exp-body"),
					Div(Class("exp-body-inner"),
						PackDetail(s),
					),
				),
			),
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

	// A GPS fix needs no badge. Otherwise say why GPS speed is unavailable.
	srcBadge, srcCls := "", ""
	if src != "GPS" {
		srcCls = "src-pill"
		switch {
		case s.GPS.Stale():
			srcBadge = "GPS OFFLINE"
		default:
			srcBadge = "GPS NO FIX"
		}
		if src == "X1" {
			srcBadge += " · HYPER X1"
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

	srcAttrs := []Node{Attr("data-t", "drv.src"), Attr("data-c", "drv.src"), Attr("data-h", "drv.src")}
	if srcCls != "" {
		srcAttrs = append(srcAttrs, Class(srcCls))
	}
	if srcBadge == "" {
		srcAttrs = append(srcAttrs, Attr("hidden", "hidden"))
	} else {
		srcAttrs = append(srcAttrs, Text(srcBadge))
	}

	return Div(Class("drive-grid"),
		Div(Class("speedo-pane"),
			Div(Class("speedo-top"),
				Span(Class("card-label"), Text("SPEED")),
				Span(srcAttrs...),
			),
			Div(Class("speed-hero"),
				Span(Class(speedCls), Attr("data-t", "drv.mph"), Attr("data-c", "drv.mph"), Text(speedText)),
				Span(Class("speed-unit"), Text("MPH")),
			),
			Div(Class("speed-meta"),
				Div(Class("mini-kv"),
					Span(Class("mini-k"), Text("DCL / CCL")),
					Span(Class("mini-v tnum"), Attr("data-t", "drv.lim"), Text(limStr)),
				),
				Div(Class("mini-kv"),
					Span(Class("mini-k"), Text("PACK TEMP")),
					Span(Class("mini-v tnum"), Attr("data-t", "drv.temp"), Text(tempStr)),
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
		packA := displayPackA(s.Orion.PackA)
		vStr = fmt.Sprintf("%.1f V", s.Orion.PackV)
		aStr = fmt.Sprintf("%.1f A", packA)
		kw := s.Orion.PackV * packA / 1000.0
		if math.Abs(kw) < 0.05 {
			kw = 0
		}
		kwStr = fmt.Sprintf("%.1f kW", kw)
	}

	return Div(Class("soc-strip"),
		Div(Class("soc-left"),
			Div(Class("soc-num tnum"), Attr("data-t", "soc.pct"), Text(socText)),
			SOCBatterySVG(s.Orion.SOCPct, s.IsCharging(), stale),
		),
		Div(Class("soc-metrics"),
			kvItemBind("PACK V", vStr, "", "soc.v", false),
			kvItemBind("CURRENT", aStr, "", "soc.a", false),
			kvItemBind("POWER", kwStr, "", "soc.kw", false),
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
			Span(Class("badge tone-"+string(d.BadgeTone)), Attr("data-t", "chg.badge"), Attr("data-c", "chg.badge"), Text(d.Badge)),
		),
		Span(Class("sum-meta tnum"), Attr("data-t", "chg.meta"), Text(extra)),
	)
}

// MotorSummary renders the collapsed Motor / HyPer X1 card header.
func MotorSummary(s state.Snapshot) Node {
	badge, tone := "ONLINE", "ok"
	if s.Hyper.Stale() {
		badge, tone = "OFFLINE", "idle"
	} else if s.Hyper.HasFault() {
		badge, tone = fmt.Sprintf("FAULT %d", s.Hyper.FaultCode), "fault"
	}
	metaAttrs := []Node{Attr("data-t", "mot.meta"), Attr("data-c", "mot.meta"), Attr("data-h", "mot.meta")}
	if s.Hyper.Stale() {
		metaAttrs = append(metaAttrs, Attr("hidden", "hidden"))
	} else {
		metaAttrs = append(metaAttrs, Class("sum-meta tnum"), Text(fmt.Sprintf("Inv %.0f°C · Mot %.0f°C", s.Hyper.InverterTempC, s.Hyper.MotorTempC)))
	}
	return Div(Class("sum-row"),
		Div(Class("sum-title"),
			Span(Class("card-label"), Text("MOTOR & X1")),
			Span(Class("badge tone-"+tone), Attr("data-t", "mot.badge"), Attr("data-c", "mot.badge"), Text(badge)),
		),
		Span(metaAttrs...),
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
		kvItemBind("INV TEMP", fmtUnit(s.Hyper.InverterTempC, "°C", 0, st), "", "mot.invt", false),
		kvItemBind("MOT TEMP", fmtUnit(s.Hyper.MotorTempC, "°C", 0, st), "", "mot.mott", false),
		kvItemBind("DC BUS V", fmtUnit(s.Hyper.DCBusV, "V", 1, st), "", "mot.busv", false),
		kvItemBind("DC BUS A", fmtUnit(s.Hyper.DCBusA, "A", 1, st), "", "mot.busa", false),
		kvItemBind("KEY 12V", fmtUnit(s.Hyper.KeySwitchV, "V", 2, st), "", "mot.keyv", false),
		kvItemBind("FAULT", faultStr, faultCls, "mot.fault", true),
		kvItemBind("FLAGS", fmtHex16(s.Hyper.SystemFlags, st), "", "mot.flags", false),
	)
}

// RelaysSummary renders the collapsed Orion relay / contactor header.
func RelaysSummary(s state.Snapshot) Node {
	badge, tone := "OK", "ok"
	if s.Orion.Stale() {
		badge, tone = "NO DATA", "warn"
	}
	pst := s.Orion.PackStale()
	pillsAttrs := []Node{Class("pill-strip summary-pills"), Attr("data-h", "rel.pills")}
	if pst {
		pillsAttrs = append(pillsAttrs, Attr("hidden", "hidden"))
	}
	pillsAttrs = append(pillsAttrs,
		relayPillBind("Discharge Enable", !pst && s.Orion.DischargeRelay(), "rel.s.dis"),
		relayPillBind("Charge Enable", !pst && s.Orion.ChargeRelay(), "rel.s.chg"),
		relayPillBind("Charger Safety", !pst && s.Orion.ChargerSafety(), "rel.s.safe"),
	)
	return Div(Class("sum-row"),
		Div(Class("sum-title"),
			Span(Class("card-label"), Text("RELAYS")),
			Span(Class("badge tone-"+tone), Attr("data-t", "rel.badge"), Attr("data-c", "rel.badge"), Text(badge)),
		),
		Div(pillsAttrs...),
	)
}

// RelaysDetail renders expanded Orion relay outputs and inferred vehicle contactors.
func RelaysDetail(s state.Snapshot) Node {
	o := s.Orion
	pst := o.PackStale()
	return Div(Class("relays-detail"),
		relayGroup("RELAY STATUS",
			relayPillBind("Discharge Enable", !pst && o.DischargeRelay(), "rel.d.dis"),
			relayPillBind("Charge Enable", !pst && o.ChargeRelay(), "rel.d.chg"),
			relayPillBind("Charger Safety", !pst && o.ChargerSafety(), "rel.d.safe"),
		),
		Div(Class("relay-group"),
			Div(Class("relay-group-label"), Text("VEHICLE")),
			Div(Class("pill-strip wrap relay-vehicle"),
				relayItemBind("K1", "Charger AC", !pst && o.T92Closed(), "rel.d.k1"),
				relayItemBind("K2", "Precharge", !pst && o.K2Closed(), "rel.d.k2"),
				relayItemBind("K3", "Switched 12V", !pst && o.K3Closed(), "rel.d.k3"),
				relayItemBind("K4", "DC-DC key", !pst && o.K4Closed(), "rel.d.k4"),
			),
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
	pst := o.PackStale()
	pillsAttrs := []Node{Class("pill-strip wrap summary-pills"), Attr("data-h", "bms.pills")}
	if pst {
		pillsAttrs = append(pillsAttrs, Attr("hidden", "hidden"))
	}
	pillsAttrs = append(pillsAttrs,
		relayPillBind("Always-On Power", !pst && o.AlwaysOn(), "bms.s.aon"),
		relayPillBind("Ready Power", !pst && o.IsReadyInput(), "bms.s.rdy"),
		relayPillBind("Charge Power", !pst && o.IsChargingInput(), "bms.s.chg"),
	)
	return Div(Class("bms-sum"),
		Div(Class("sum-row"),
			Div(Class("sum-title"),
				Span(Class("card-label"), Text("BMS")),
				Span(Class("badge tone-"+tone), Attr("data-t", "bms.badge"), Attr("data-c", "bms.badge"), Text(badge)),
			),
			Span(Class("sum-meta tnum bms-sum-v"), Attr("data-t", "bms.v"), Text(meta)),
		),
		Div(pillsAttrs...),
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
			relayPillBind("Always-On Power", !pst && o.AlwaysOn(), "bms.d.aon"),
			relayPillBind("Ready Power", !pst && o.IsReadyInput(), "bms.d.rdy"),
			relayPillBind("Charge Power", !pst && o.IsChargingInput(), "bms.d.chg"),
			relayPillBind("Charge Mode", !pst && o.ChargeMode(), "bms.d.mode"),
		),
		Div(Class("kv-grid compact"),
			kvItemBind("BMS 12V", fmtUnit(o.SupplyV, "V", 1, o.Stale()), supCls, "bms.d.v", true),
		),
	)
}

// FaultBanner renders the read-only navbar fault indication.
func FaultBanner(s state.Snapshot) Node {
	mil := !s.Orion.PackStale() && s.Orion.MILActive()
	if !s.AnyFault() && !mil {
		return nil
	}
	return Div(Class("fault-banner tone-fault"),
		Span(Class("fault-banner-text"), Text(faultBannerDetail(s, mil))),
	)
}

func faultBannerDetail(s state.Snapshot, mil bool) string {
	parts := []string{}
	if !s.Orion.FaultsStale() && len(s.Orion.DTCs) > 0 {
		label := s.Orion.DTCs[0]
		if extra := len(s.Orion.DTCs) - 1; extra > 0 {
			label = fmt.Sprintf("%s +%d", label, extra)
		}
		parts = append(parts, label)
	} else if mil {
		msg := "Orion fault, code not on CAN: check Orion utility"
		if s.Orion.FaultsStale() {
			msg = "Orion fault, trouble code broadcast missing"
		}
		parts = append(parts, msg)
	}
	if !s.Charger.Stale() && (s.Charger.CommError || s.Charger.HardwareError || s.Charger.HighTempProt) {
		parts = append(parts, "TSM2500")
	}
	if !s.Hyper.Stale() && s.Hyper.HasFault() {
		parts = append(parts, fmt.Sprintf("X1 %d", s.Hyper.FaultCode))
	}
	if len(parts) == 0 {
		return "Active fault"
	}
	out := parts[0]
	for _, p := range parts[1:] {
		out += " · " + p
	}
	return out
}

// PackSummary renders the Pack Health & Voltages header strip.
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
		Span(Class("sum-meta tnum"), Attr("data-t", "pack.meta"), Text(meta)),
	)
}

// PackDetail renders the Pack Health & Voltages grid.
func PackDetail(s state.Snapshot) Node {
	o := s.Orion
	st := o.Stale()
	return Div(Class("kv-grid four"),
		kvItemBind("PACK AH", fmtUnit(o.PackAh, "Ah", 1, st), "", "pack.ah", false),
		kvItemBind("DOD", fmtUnit(o.DODPct, "%", 1, st), "", "pack.dod", false),
		kvItemBind("SOH", fmtUnit(o.SOHPct, "%", 0, st), "", "pack.soh", false),
		kvItemBind("CYCLES", fmtUnit(o.PackCycles, "", 0, st), "", "pack.cyc", false),
		kvItemBind("OPEN V", fmtUnit(o.PackOpenV, "V", 1, st), "", "pack.openv", false),
		kvItemBind("SUMMED V", fmtUnit(o.PackSummedV, "V", 1, st), "", "pack.sumv", false),
		kvItemBind("PACK R", fmtUnit(o.PackResOhm*1000, "mΩ", 1, st), "", "pack.res", false),
	)
}

// CellsCard renders the 5x6 battery cell array with HTMX tap-for-details buttons.
func CellsCard(s state.Snapshot) Node {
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

	balAttrs := []Node{Class("badge tone-fault"), Attr("data-t", "cells.bal"), Attr("data-h", "cells.bal")}
	if balCount > 0 {
		balAttrs = append(balAttrs, Text(fmt.Sprintf("BAL %d", balCount)))
	} else {
		balAttrs = append(balAttrs, Attr("hidden", "hidden"))
	}

	return Div(Class("cells-inner"),
		Div(Class("cells-head"),
			Span(Class("card-label"), Text("BATTERY CELL ARRAY (5 × 6)")),
			Div(Class("cells-head-r"),
				Span(Class("cells-summary tnum"), Attr("data-t", "cells.sum"), Text(summary)),
				Span(balAttrs...),
			),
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
			tapsNodes = append(tapsNodes, Button(
				Type("button"),
				Class(cls),
				Attr("data-id", fmt.Sprintf("%d", idx)),
				Attr("data-t", key),
				Attr("data-c", key),
				Attr("hx-get", fmt.Sprintf("/partials/cell/%d", idx)),
				Attr("hx-target", "#cell-pop"),
				Attr("hx-swap", "innerHTML"),
				Text(label),
			))
		}
		deltaText := ""
		deltaCls := "cell-delta"
		if modHave {
			deltaText = fmt.Sprintf("Δ%.0f", (modMax-modMin)*1000)
			deltaCls = "cell-delta tnum"
		}
		tapsNodes = append(tapsNodes, Div(Class(deltaCls), Attr("data-t", fmt.Sprintf("mod.%d", m)), Text(deltaText)))
		rows = append(rows, Div(Class("cell-row"), Group(tapsNodes)))
	}
	return Div(Class("cell-grid"), Group(rows))
}

// CellPopupCard renders the compact SSE-updated floating card for one cell tap.
func CellPopupCard(s state.Snapshot, idx int) Node {
	taps := s.Orion.CellTaps
	if taps == 0 {
		taps = 6
	}
	mod := idx/taps + 1
	tap := idx%taps + 1
	title := fmt.Sprintf("CELL %d · M%d TAP %d", idx, mod, tap)

	return Div(
		Class("cell-pop-card"),
		Attr("data-cell-id", fmt.Sprintf("%d", idx)),
		Attr("data-cell-seq", fmt.Sprintf("%d", s.Seq)),
		Button(Type("button"), Class("cell-pop-x"), Attr("data-close", "1"), Attr("aria-label", "Close"), Text("×")),
		Div(Class("card-label"), Text(title)),
		CellPopupBody(s, idx),
	)
}

type cellPopupStrings struct {
	V   string `json:"v"`
	OCV string `json:"ocv"`
	Sag string `json:"sag"`
	IR  string `json:"ir"`
	Bal string `json:"bal"`
}

func computeCellPopup(s state.Snapshot, idx int) cellPopupStrings {
	out := cellPopupStrings{
		V:   "NO DATA",
		OCV: "Open: —",
		Sag: "Sag: —",
		IR:  "IR: —",
		Bal: "Balance: —",
	}
	if idx >= 0 && idx < len(s.Orion.Cells) {
		c := s.Orion.Cells[idx]
		if c.Fresh(state.CellStale) && c.VoltageV >= 0.5 {
			out.V = fmt.Sprintf("%.3f V", c.VoltageV)
			out.OCV = fmt.Sprintf("Open: %.3f V", c.OpenVoltageV)
			out.Sag = fmt.Sprintf("Sag: %.1f mV", (c.OpenVoltageV-c.VoltageV)*1000)
			out.IR = fmt.Sprintf("IR: %.2f mΩ", c.ResistancemOhm)
			if c.Shunting {
				out.Bal = "Balance: YES"
			} else {
				out.Bal = "Balance: no"
			}
		}
	}
	return out
}

// CellPopupBody renders the live telemetry lines inside CellPopupCard.
func CellPopupBody(s state.Snapshot, idx int) Node {
	p := computeCellPopup(s, idx)
	return Div(Class("cell-pop-body"),
		Div(Class("cell-pop-v tnum"), Attr("data-ct", "v"), Text(p.V)),
		Div(Class("cell-pop-line tnum"), Attr("data-ct", "ocv"), Text(p.OCV)),
		Div(Class("cell-pop-line tnum"), Attr("data-ct", "sag"), Text(p.Sag)),
		Div(Class("cell-pop-line tnum"), Attr("data-ct", "ir"), Text(p.IR)),
		Div(Class("cell-pop-line"), Attr("data-ct", "bal"), Text(p.Bal)),
	)
}

func canStatusText(frames []state.CANFrame, total uint64, hz float64, live bool) string {
	ids := map[uint32]struct{}{}
	for _, f := range frames {
		ids[f.ID] = struct{}{}
	}
	status := fmt.Sprintf("%.0f /s · %d IDs · %d frames", hz, len(ids), total)
	if !live {
		status = "PAUSED · " + status
	}
	return status
}

// CANDumpBody renders the decoded CAN frame table (or empty notice).
func CANDumpBody(frames []state.CANFrame, cm *canmap.File) Node {
	if len(frames) == 0 {
		return Div(Class("can-empty"), Text("Waiting for frames…"))
	}
	lines := make([]Node, 0, len(frames)+1)
	lines = append(lines, Div(Class("can-line can-cols"),
		Span(Class("can-raw"), Text("ID          DLC  data")),
		Span(Class("can-dec"), Text("decode")),
	))
	for _, f := range frames {
		dec := cm.Describe(f.ID, f.Ext, f.Data[:f.Len])
		if dec == "" {
			dec = "—"
		}
		lines = append(lines, Div(Class("can-line"),
			Span(Class("can-raw"), Text(formatCANLine(f))),
			Span(Class("can-dec"), Text(dec)),
		))
	}
	return Div(Class("can-dump"), Group(lines))
}

// CANDump renders the full-width live decoded CAN bus monitor tab.
func CANDump(frames []state.CANFrame, total uint64, hz float64, live bool, cm *canmap.File) Node {
	status := canStatusText(frames, total, hz, live)
	stopCls, goCls := "btn sm", "btn sm can-btn-on"
	if !live {
		stopCls, goCls = "btn sm can-btn-on", "btn sm"
	}
	wrap := []Node{ID("can-live"), Class("can-view")}
	if live {
		wrap = append(wrap, Attr("data-can-total", fmt.Sprintf("%d", total)))
	}
	return Div(append(wrap,
		Div(Class("card can-card"),
			Div(Class("can-head"),
				Div(
					Div(Class("card-label"), Text("LIVE CAN BUS (can0 · 250 kbps)")),
					Div(ID("can-sub"), Class("can-sub tnum"), Text(status)),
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
			Div(ID("can-body"), CANDumpBody(frames, cm)),
		),
	)...)
}

func kvItemBind(label, val, valCls, key string, bindCls bool) Node {
	cls := "kv-v tnum"
	if valCls != "" {
		cls += " " + valCls
	}
	attrs := []Node{Class(cls), Attr("data-t", key)}
	if bindCls {
		attrs = append(attrs, Attr("data-c", key))
	}
	attrs = append(attrs, Text(val))
	return Div(Class("kv"),
		Span(Class("kv-k"), Text(label)),
		Span(attrs...),
	)
}

func relayPillClass(on bool) string {
	if on {
		return "rpill on"
	}
	return "rpill"
}

func relayPillBind(label string, on bool, key string) Node {
	return Span(Attr("data-c", key), Class(relayPillClass(on)), Text(label))
}

// relayItemBind is a relay pill with a short caption naming what it controls.
func relayItemBind(label, controls string, on bool, key string) Node {
	return Div(Class("relay-item"),
		relayPillBind(label, on, key),
		Span(Class("relay-fn"), Text(controls)),
	)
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
