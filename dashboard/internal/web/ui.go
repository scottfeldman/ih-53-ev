package web

import (
	"fmt"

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

// TopbarStatus renders the live status pill and bus dots in the top bar.
func TopbarStatus(s state.Snapshot) Node {
	v := computeTopbar(s)
	dot := func(name, key, cls string) Node {
		return Span(Class("bus-chip"), Span(Attr("data-c", key), Class(cls)), Text(name))
	}
	return Div(Class("top-status"),
		Span(Class(v.pillCls), Attr("data-t", "top.pill"), Attr("data-c", "top.pill"), Text(v.pillText)),
		Div(Class("bus-dots"),
			dot("BMS", "top.bms", v.bms),
			dot("TSM2500", "top.chg", v.chg),
			dot("X1", "top.x1", v.x1),
			dot("GPS", "top.gps", v.gpsCls),
		),
	)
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
	eng := diagnoseEnergy(s)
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
			Div(ID("energy-card"), Class("card energy-card "+energyStateClasses(eng)),
				Attr("data-c", "eng.card"),
				EnergyCard(eng),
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
	v := computeDrive(s)
	srcAttrs := []Node{Attr("data-t", "drv.src"), Attr("data-c", "drv.src"), Attr("data-h", "drv.src")}
	if v.srcCls != "" {
		srcAttrs = append(srcAttrs, Class(v.srcCls))
	}
	if v.srcBadge == "" {
		srcAttrs = append(srcAttrs, Attr("hidden", "hidden"))
	} else {
		srcAttrs = append(srcAttrs, Text(v.srcBadge))
	}

	return Div(Class("drive-grid"),
		Div(Class("speedo-pane"),
			Div(Class("speedo-top"),
				Span(Class("card-label"), Text("SPEED")),
				Span(srcAttrs...),
			),
			Div(Class("speed-hero"),
				Span(Class(v.speedCls), Attr("data-t", "drv.mph"), Attr("data-c", "drv.mph"), Text(v.speedText)),
				Span(Class("speed-unit"), Text("MPH")),
			),
			Div(Class("speed-meta"),
				Div(Class("mini-kv"),
					Span(Class("mini-k"), Text("DCL / CCL")),
					Span(Class("mini-v tnum"), Attr("data-t", "drv.lim"), Text(v.limStr)),
				),
				Div(Class("mini-kv"),
					Span(Class("mini-k"), Text("PACK TEMP")),
					Span(Class("mini-v tnum"), Attr("data-t", "drv.temp"), Text(v.tempStr)),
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
	v := computeSOC(s)
	return Div(Class("soc-strip"),
		Div(Class("soc-left"),
			Div(Class("soc-num tnum"), Attr("data-t", "soc.pct"), Text(v.socText)),
			SOCBatterySVG(s.Orion.SOCPct, s.IsCharging(), v.stale),
		),
		Div(Class("soc-metrics"),
			kvItemBind("PACK V", v.vStr, "kv-v tnum", "soc.v", false),
			kvItemBind("CURRENT", v.aStr, "kv-v tnum", "soc.a", false),
			kvItemBind("POWER", v.kwStr, "kv-v tnum", "soc.kw", false),
		),
	)
}

// ChargeSummary renders the summary header of the J1772 charging card.
func ChargeSummary(s state.Snapshot) Node {
	d := diagnoseJ1772(s)
	return Div(Class("sum-row"),
		Div(Class("sum-title"),
			Span(Class("card-label"), Text("J1772 CHARGING")),
			Span(Class("badge tone-"+string(d.BadgeTone)), Attr("data-t", "chg.badge"), Attr("data-c", "chg.badge"), Text(d.Badge)),
		),
		Span(Class("sum-meta tnum"), Attr("data-t", "chg.meta"), Text(computeChargeMeta(s, d))),
	)
}

// MotorSummary renders the collapsed Motor / HyPer X1 card header.
func MotorSummary(s state.Snapshot) Node {
	v := computeMotor(s)
	metaAttrs := []Node{Attr("data-t", "mot.meta"), Attr("data-c", "mot.meta"), Attr("data-h", "mot.meta")}
	if v.metaHidden {
		metaAttrs = append(metaAttrs, Attr("hidden", "hidden"))
	} else {
		metaAttrs = append(metaAttrs, Class(v.metaCls), Text(v.meta))
	}
	return Div(Class("sum-row"),
		Div(Class("sum-title"),
			Span(Class("card-label"), Text("MOTOR & X1")),
			Span(Class(v.badgeCls), Attr("data-t", "mot.badge"), Attr("data-c", "mot.badge"), Text(v.badge)),
		),
		Span(metaAttrs...),
	)
}

// MotorDetail renders expanded HyPer X1 telemetry.
func MotorDetail(s state.Snapshot) Node {
	v := computeMotor(s)
	return Div(Class("kv-grid"),
		kvItemBind("INV TEMP", v.invT, "kv-v tnum", "mot.invt", false),
		kvItemBind("MOT TEMP", v.motT, "kv-v tnum", "mot.mott", false),
		kvItemBind("DC BUS V", v.busV, "kv-v tnum", "mot.busv", false),
		kvItemBind("DC BUS A", v.busA, "kv-v tnum", "mot.busa", false),
		kvItemBind("KEY 12V", v.keyV, "kv-v tnum", "mot.keyv", false),
		kvItemBind("FAULT", v.faultStr, v.faultCls, "mot.fault", true),
		kvItemBind("FLAGS", v.flags, "kv-v tnum", "mot.flags", false),
	)
}

// RelaysSummary renders the collapsed Orion relay / contactor header.
func RelaysSummary(s state.Snapshot) Node {
	v := computeRelays(s)
	pillsAttrs := []Node{Class("pill-strip summary-pills"), Attr("data-h", "rel.pills")}
	if v.pillsHidden {
		pillsAttrs = append(pillsAttrs, Attr("hidden", "hidden"))
	}
	pillsAttrs = append(pillsAttrs,
		relayPillBind("Discharge Enable", v.dis, "rel.s.dis"),
		relayPillBind("Charge Enable", v.chg, "rel.s.chg"),
		relayPillBind("Charger Safety", v.safe, "rel.s.safe"),
	)
	return Div(Class("sum-row"),
		Div(Class("sum-title"),
			Span(Class("card-label"), Text("RELAYS")),
			Span(Class(v.badgeCls), Attr("data-t", "rel.badge"), Attr("data-c", "rel.badge"), Text(v.badge)),
		),
		Div(pillsAttrs...),
	)
}

// RelaysDetail renders expanded Orion relay outputs and inferred vehicle contactors.
func RelaysDetail(s state.Snapshot) Node {
	v := computeRelays(s)
	return Div(Class("relays-detail"),
		relayGroup("RELAY STATUS",
			relayPillBind("Discharge Enable", v.dis, "rel.d.dis"),
			relayPillBind("Charge Enable", v.chg, "rel.d.chg"),
			relayPillBind("Charger Safety", v.safe, "rel.d.safe"),
		),
		Div(Class("relay-group"),
			Div(Class("relay-group-label"), Text("VEHICLE")),
			Div(Class("pill-strip wrap relay-vehicle"),
				relayItemBind("K1", "Charger AC", v.k1, "rel.d.k1"),
				relayItemBind("K2", "Precharge", v.k2, "rel.d.k2"),
				relayItemBind("K3", "Switched 12V", v.k3, "rel.d.k3"),
				relayItemBind("K4", "DC-DC key", v.k4, "rel.d.k4"),
			),
		),
	)
}

// BMSSummary renders the collapsed Orion BMS header with the 12 V supply.
func BMSSummary(s state.Snapshot) Node {
	v := computeBMS(s)
	pillsAttrs := []Node{Class("pill-strip wrap summary-pills"), Attr("data-h", "bms.pills")}
	if v.pillsHidden {
		pillsAttrs = append(pillsAttrs, Attr("hidden", "hidden"))
	}
	pillsAttrs = append(pillsAttrs,
		relayPillBind("Always-On Power", v.aon, "bms.s.aon"),
		relayPillBind("Ready Power", v.rdy, "bms.s.rdy"),
		relayPillBind("Charge Power", v.chg, "bms.s.chg"),
	)
	return Div(Class("bms-sum"),
		Div(Class("sum-row"),
			Div(Class("sum-title"),
				Span(Class("card-label"), Text("BMS")),
				Span(Class(v.badgeCls), Attr("data-t", "bms.badge"), Attr("data-c", "bms.badge"), Text(v.badge)),
			),
			Span(Class("sum-meta tnum bms-sum-v"), Attr("data-t", "bms.v"), Text(v.meta)),
		),
		Div(pillsAttrs...),
	)
}

// BMSDetail renders Orion BMS flags and the 12 V supply readout.
func BMSDetail(s state.Snapshot) Node {
	v := computeBMS(s)
	return Div(Class("bms-detail"),
		relayGroup("BMS FLAGS",
			relayPillBind("Always-On Power", v.aon, "bms.d.aon"),
			relayPillBind("Ready Power", v.rdy, "bms.d.rdy"),
			relayPillBind("Charge Power", v.chg, "bms.d.chg"),
			relayPillBind("Charge Mode", v.mode, "bms.d.mode"),
		),
		Div(Class("kv-grid compact"),
			kvItemBind("BMS 12V", v.supV, v.supCls, "bms.d.v", true),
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
	v := computePack(s)
	return Div(Class("sum-row"),
		Div(Class("sum-title"),
			Span(Class("card-label"), Text("PACK HEALTH & VOLTAGES")),
		),
		Span(Class("sum-meta tnum"), Attr("data-t", "pack.meta"), Text(v.meta)),
	)
}

// PackDetail renders the Pack Health & Voltages grid.
func PackDetail(s state.Snapshot) Node {
	v := computePack(s)
	return Div(Class("kv-grid four"),
		kvItemBind("PACK AH", v.ah, "kv-v tnum", "pack.ah", false),
		kvItemBind("DOD", v.dod, "kv-v tnum", "pack.dod", false),
		kvItemBind("SOH", v.soh, "kv-v tnum", "pack.soh", false),
		kvItemBind("CYCLES", v.cyc, "kv-v tnum", "pack.cyc", false),
		kvItemBind("OPEN V", v.openV, "kv-v tnum", "pack.openv", false),
		kvItemBind("SUMMED V", v.sumV, "kv-v tnum", "pack.sumv", false),
		kvItemBind("PACK R", v.res, "kv-v tnum", "pack.res", false),
	)
}

// CellsCard renders the 5x6 battery cell array with HTMX tap-for-details buttons.
func CellsCard(s state.Snapshot) Node {
	v := computeCells(s)
	balAttrs := []Node{Class("badge tone-fault"), Attr("data-t", "cells.bal"), Attr("data-h", "cells.bal")}
	if v.balCount > 0 {
		balAttrs = append(balAttrs, Text(fmt.Sprintf("BAL %d", v.balCount)))
	} else {
		balAttrs = append(balAttrs, Attr("hidden", "hidden"))
	}

	return Div(Class("cells-inner"),
		Div(Class("cells-head"),
			Span(Class("card-label"), Text("BATTERY CELL ARRAY (5 × 6)")),
			Div(Class("cells-head-r"),
				Span(Class("cells-summary tnum"), Attr("data-t", "cells.sum"), Text(v.summary)),
				Span(balAttrs...),
			),
		),
		cellGrid(v),
		P(Class("note"), Text("Tap any cell for open V, sag, IR, and balance · Red = balancing · Lowest cell outlined when Δ > 10 mV")),
	)
}

func cellGrid(v cellsView) Node {
	if v.cellCount == 0 {
		return Div(Class("cell-empty"), Text("Waiting for Orion cell broadcast (ID 0x36 on CAN1)…"))
	}
	rows := make([]Node, 0, v.modules)
	for m := 0; m < v.modules; m++ {
		tapsNodes := make([]Node, 0, v.taps+2)
		tapsNodes = append(tapsNodes, Div(Class("cell-mod"), Text(fmt.Sprintf("M%d", m+1))))
		for t := 0; t < v.taps; t++ {
			tile := v.tiles[m*v.taps+t]
			key := fmt.Sprintf("cell.%d", tile.idx)
			tapsNodes = append(tapsNodes, Button(
				Type("button"),
				Class(tile.cls),
				Attr("data-id", fmt.Sprintf("%d", tile.idx)),
				Attr("data-t", key),
				Attr("data-c", key),
				Attr("hx-get", fmt.Sprintf("/partials/cell/%d", tile.idx)),
				Attr("hx-target", "#cell-pop"),
				Attr("hx-swap", "innerHTML"),
				Text(tile.label),
			))
		}
		deltaCls := "cell-delta"
		if v.modDeltas[m] != "" {
			deltaCls = "cell-delta tnum"
		}
		tapsNodes = append(tapsNodes, Div(Class(deltaCls), Attr("data-t", fmt.Sprintf("mod.%d", m)), Text(v.modDeltas[m])))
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

func kvItemBind(label, val, cls, key string, bindCls bool) Node {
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
