package web

import (
	"fmt"
	"strconv"

	. "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/canmap"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

func NavTabs(active string) Node {
	tab := func(href, label, key string) Node {
		cls := "tab"
		if key == active {
			cls = "tab active"
		}
		return A(Href(href), Class(cls), Text(label))
	}
	return Div(ID("nav-tabs"), Class("nav-tabs"),
		tab("/", "Dash", "dash"),
		tab("/can", "CAN", "can"),
		tab("/schematic", "Schematic", "schematic"),
	)
}

func TopbarStatus(s state.Snapshot) Node {
	return topbarStatus(computeTopbar(s))
}

func topbarStatus(v topbarView) Node {
	return Div(Class("top-status"),
		Span(Attr("sse-swap", "top.pillhtml"), pillHTML(v)),
		Div(Class("bus-dots"),
			Span(Class("bus-chip"), dotNode("top.bms", v.bms), Text("BMS")),
			Span(Class("bus-chip"), dotNode("top.chg", v.chg), Text("TSM2500")),
			Span(Class("bus-chip"), dotNode("top.x1", v.x1), Text("X1")),
			Span(Class("bus-chip"), dotNode("top.gps", v.gpsCls), Text("GPS")),
		),
	)
}

func pillHTML(v topbarView) Node {
	return Span(Class(v.pillCls), Attr("sse-swap", "top.pill"), Attr("hx-swap", "textContent"), Text(v.pillText))
}

func dotNode(name, cls string) Node {
	return Span(Attr("sse-swap", name), Attr("hx-swap", "outerHTML"), Class(cls))
}

func dotHTML(name, cls string) string {
	return renderNode(dotNode(name, cls))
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

func DashView(s state.Snapshot) Node {
	return dashView(buildView(s, nil, 0, 0, nil))
}

func dashView(v View) Node {
	return Div(Class("cockpit"),
		Aside(ID("power-rail"), Class("power-rail"), Attr("sse-swap", "rail"),
			renderPowerRail(v.rail),
		),
		Section(Class("col-left"),
			Div(ID("drive-cluster"), Class("card drive-card"),
				driveCluster(v),
			),
			Div(ID("soc-card"), Class("card soc-card"),
				socStrip(v),
			),
			energyCardShell(v.energy),
			Div(Class("diag-grid"),
				Div(Class("diag-col"),
					El("details", Class("exp-card"),
						Summary(Class("exp-sum"), Div(Class("exp-sum-inner"), motorSummary(v.motor))),
						Div(Class("exp-body"), Div(Class("exp-body-inner"), motorDetail(v.motor))),
					),
					El("details", Class("exp-card"),
						Summary(Class("exp-sum"), Div(Class("exp-sum-inner"), bmsSummary(v.bms))),
						Div(Class("exp-body"), Div(Class("exp-body-inner"), bmsDetail(v.bms))),
					),
				),
				Div(Class("diag-col"),
					El("details", Class("exp-card"),
						Summary(Class("exp-sum"), Div(Class("exp-sum-inner"), relaysSummary(v.relays))),
						Div(Class("exp-body"), Div(Class("exp-body-inner"), relaysDetail(v.relays))),
					),
				),
			),
		),
		Section(Class("col-right"),
			Div(ID("charge-panel"), Class("fix-card"),
				Div(Class("fix-head"), Div(Class("exp-sum-inner"), chargeSummary(v.charge))),
				Div(Class("exp-body"), Div(Class("exp-body-inner"),
					Div(Attr("sse-swap", "j1772"), renderJ1772Diagram(v.j1772)),
				)),
			),
			Div(ID("cells-card"), Class("card cells-card"), Attr("sse-swap", "cells"),
				cellsInner(v.cells),
			),
			Div(ID("pack-panel"), Class("fix-card"),
				Div(Class("fix-head"), Div(Class("exp-sum-inner"), packSummary(v.pack))),
				Div(Class("exp-body"), Div(Class("exp-body-inner"), packDetail(v.pack))),
			),
		),
	)
}

func energyCardShell(v energyView) Node {
	return Div(ID("energy-card"), Class("card energy-card "+energyStateClasses(v)),
		Attr("sse-swap", "energycard"),
		Attr("hx-swap", "outerHTML"),
		EnergyCard(v),
	)
}

func energyBadgeHTML(v energyView) Node {
	return Span(Class("badge "+v.Tone), Attr("sse-swap", "eng.badge"), Attr("hx-swap", "textContent"), Text(v.Badge))
}

func DriveCluster(s state.Snapshot) Node { return driveCluster(buildView(s, nil, 0, 0, nil)) }

func driveCluster(v View) Node {
	return Div(Class("drive-grid"),
		Div(Class("speedo-pane"),
			Div(Class("speedo-top"),
				Span(Class("card-label"), Text("SPEED")),
				Span(Attr("sse-swap", "drv.srchtml"), srcHTML(v.drive)),
			),
			Div(Class("speed-hero"),
				Span(Attr("sse-swap", "drv.mphhtml"), speedHTML(v.drive)),
				Span(Class("speed-unit"), Text("MPH")),
			),
			Div(Class("speed-meta"),
				Div(Class("mini-kv"),
					Span(Class("mini-k"), Text("DCL / CCL")),
					textSwap("drv.lim", v.drive.limStr, "mini-v tnum"),
				),
				Div(Class("mini-kv"),
					Span(Class("mini-k"), Text("PACK TEMP")),
					textSwap("drv.temp", v.drive.tempStr, "mini-v tnum"),
				),
			),
		),
		Div(Class("rpm-pane"), Attr("sse-swap", "rpm"),
			renderRPMGauge(v.rpm),
		),
	)
}

func speedHTML(v driveView) Node {
	return Span(Class(v.speedCls), Attr("sse-swap", "drv.mph"), Attr("hx-swap", "textContent"), Text(v.speedText))
}

func srcHTML(v driveView) Node {
	attrs := []Node{Attr("sse-swap", "drv.src"), Attr("hx-swap", "textContent")}
	if v.srcCls != "" {
		attrs = append(attrs, Class(v.srcCls))
	}
	if v.srcBadge == "" {
		attrs = append(attrs, Attr("hidden", "hidden"))
	} else {
		attrs = append(attrs, Text(v.srcBadge))
	}
	return Span(attrs...)
}

func SOCStrip(s state.Snapshot) Node { return socStrip(buildView(s, nil, 0, 0, nil)) }

func socStrip(v View) Node {
	return Div(Class("soc-strip"),
		Div(Class("soc-left"),
			Div(Class("soc-num tnum"), Attr("sse-swap", "soc.pct"), Attr("hx-swap", "textContent"), Text(v.soc.socText)),
			Span(Attr("sse-swap", "batt"), renderSOCBattery(v.batt)),
		),
		Div(Class("soc-metrics"),
			kvItem("PACK V", v.soc.vStr, "kv-v tnum", "soc.v", false),
			kvItem("CURRENT", v.soc.aStr, "kv-v tnum", "soc.a", false),
			kvItem("POWER", v.soc.kwStr, "kv-v tnum", "soc.kw", false),
		),
	)
}

func ChargeSummary(s state.Snapshot) Node {
	return chargeSummary(buildView(s, nil, 0, 0, nil).charge)
}

func chargeSummary(v chargeView) Node {
	return Div(Class("sum-row"),
		Div(Class("sum-title"),
			Span(Class("card-label"), Text("J1772 CHARGING")),
			Span(Attr("sse-swap", "chg.badgehtml"), badgeHTML("chg.badge", v.badgeCls, v.badge)),
		),
		textSwap("chg.meta", v.meta, "sum-meta tnum"),
	)
}

func MotorSummary(s state.Snapshot) Node { return motorSummary(computeMotor(s)) }

func motorSummary(v motorView) Node {
	return Div(Class("sum-row"),
		Div(Class("sum-title"),
			Span(Class("card-label"), Text("MOTOR & X1")),
			Span(Attr("sse-swap", "mot.badgehtml"), badgeHTML("mot.badge", v.badgeCls, v.badge)),
		),
		Span(Attr("sse-swap", "mot.methtml"), motorMetaHTML(v)),
	)
}

func motorMetaHTML(v motorView) Node {
	attrs := []Node{Attr("sse-swap", "mot.meta"), Attr("hx-swap", "textContent")}
	if v.metaHidden {
		attrs = append(attrs, Attr("hidden", "hidden"))
	} else {
		attrs = append(attrs, Class(v.metaCls), Text(v.meta))
	}
	return Span(attrs...)
}

func MotorDetail(s state.Snapshot) Node { return motorDetail(computeMotor(s)) }

func motorDetail(v motorView) Node {
	return Div(Class("kv-grid"),
		kvItem("INV TEMP", v.invT, "kv-v tnum", "mot.invt", false),
		kvItem("MOT TEMP", v.motT, "kv-v tnum", "mot.mott", false),
		kvItem("DC BUS V", v.busV, "kv-v tnum", "mot.busv", false),
		kvItem("DC BUS A", v.busA, "kv-v tnum", "mot.busa", false),
		kvItem("KEY 12V", v.keyV, "kv-v tnum", "mot.keyv", false),
		kvItem("FAULT", v.faultStr, v.faultCls, "mot.fault", true),
		kvItem("FLAGS", v.flags, "kv-v tnum", "mot.flags", false),
	)
}

func RelaysSummary(s state.Snapshot) Node { return relaysSummary(computeRelays(s)) }

func relaysSummary(v relaysView) Node {
	return Div(Class("sum-row"),
		Div(Class("sum-title"),
			Span(Class("card-label"), Text("RELAYS")),
			Span(Attr("sse-swap", "rel.badgehtml"), badgeHTML("rel.badge", v.badgeCls, v.badge)),
		),
		Span(Attr("sse-swap", "rel.pills"), relayPills(v)),
	)
}

func relayPills(v relaysView) Node {
	attrs := []Node{Class("pill-strip summary-pills")}
	if v.pillsHidden {
		attrs = append(attrs, Attr("hidden", "hidden"))
	}
	attrs = append(attrs,
		pillNode("rel.s.dis", "Discharge Enable", v.dis),
		pillNode("rel.s.chg", "Charge Enable", v.chg),
		pillNode("rel.s.safe", "Charger Safety", v.safe),
	)
	return Div(attrs...)
}

func RelaysDetail(s state.Snapshot) Node { return relaysDetail(computeRelays(s)) }

func relaysDetail(v relaysView) Node {
	return Div(Class("relays-detail"),
		relayGroup("RELAY STATUS",
			pillNode("rel.d.dis", "Discharge Enable", v.dis),
			pillNode("rel.d.chg", "Charge Enable", v.chg),
			pillNode("rel.d.safe", "Charger Safety", v.safe),
		),
		Div(Class("relay-group"),
			Div(Class("relay-group-label"), Text("VEHICLE")),
			Div(Class("pill-strip wrap relay-vehicle"),
				relayItem("K1", "Charger AC", v.k1, "rel.d.k1"),
				relayItem("K2", "Precharge", v.k2, "rel.d.k2"),
				relayItem("K3", "Switched 12V", v.k3, "rel.d.k3"),
				relayItem("K4", "DC-DC key", v.k4, "rel.d.k4"),
			),
		),
	)
}

func BMSSummary(s state.Snapshot) Node { return bmsSummary(computeBMS(s)) }

func bmsSummary(v bmsView) Node {
	return Div(Class("bms-sum"),
		Div(Class("sum-row"),
			Div(Class("sum-title"),
				Span(Class("card-label"), Text("BMS")),
				Span(Attr("sse-swap", "bms.badgehtml"), badgeHTML("bms.badge", v.badgeCls, v.badge)),
			),
			textSwap("bms.v", v.meta, "sum-meta tnum bms-sum-v"),
		),
		Span(Attr("sse-swap", "bms.pills"), bmsPills(v, "bms.s")),
	)
}

func bmsPills(v bmsView, prefix string) Node {
	attrs := []Node{Class("pill-strip wrap summary-pills")}
	if v.pillsHidden {
		attrs = append(attrs, Attr("hidden", "hidden"))
	}
	attrs = append(attrs,
		pillNode(prefix+".aon", "Always-On Power", v.aon),
		pillNode(prefix+".rdy", "Ready Power", v.rdy),
		pillNode(prefix+".chg", "Charge Power", v.chg),
	)
	return Div(attrs...)
}

func BMSDetail(s state.Snapshot) Node { return bmsDetail(computeBMS(s)) }

func bmsDetail(v bmsView) Node {
	return Div(Class("bms-detail"),
		relayGroup("BMS FLAGS",
			pillNode("bms.d.aon", "Always-On Power", v.aon),
			pillNode("bms.d.rdy", "Ready Power", v.rdy),
			pillNode("bms.d.chg", "Charge Power", v.chg),
			pillNode("bms.d.mode", "Charge Mode", v.mode),
		),
		Div(Class("kv-grid compact"),
			kvItem("BMS 12V", v.supV, v.supCls, "bms.d.v", true),
		),
	)
}

func FaultBanner(s state.Snapshot) Node {
	return FaultBannerText(faultText(s))
}

func FaultBannerText(text string) Node {
	if text == "" {
		return nil
	}
	return Div(Class("fault-banner tone-fault"),
		Span(Class("fault-banner-text"), Text(text)),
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

func PackSummary(s state.Snapshot) Node { return packSummary(computePack(s)) }

func packSummary(v packView) Node {
	return Div(Class("sum-row"),
		Div(Class("sum-title"),
			Span(Class("card-label"), Text("PACK HEALTH & VOLTAGES")),
		),
		textSwap("pack.meta", v.meta, "sum-meta tnum"),
	)
}

func PackDetail(s state.Snapshot) Node { return packDetail(computePack(s)) }

func packDetail(v packView) Node {
	return Div(Class("kv-grid four"),
		kvItem("PACK AH", v.ah, "kv-v tnum", "pack.ah", false),
		kvItem("DOD", v.dod, "kv-v tnum", "pack.dod", false),
		kvItem("SOH", v.soh, "kv-v tnum", "pack.soh", false),
		kvItem("CYCLES", v.cyc, "kv-v tnum", "pack.cyc", false),
		kvItem("OPEN V", v.openV, "kv-v tnum", "pack.openv", false),
		kvItem("SUMMED V", v.sumV, "kv-v tnum", "pack.sumv", false),
		kvItem("PACK R", v.res, "kv-v tnum", "pack.res", false),
	)
}

func CellsCard(s state.Snapshot) Node { return cellsInner(computeCells(s)) }

func cellsInner(v cellsView) Node {
	return Div(Class("cells-inner"),
		Div(Class("cells-head"),
			Span(Class("card-label"), Text("BATTERY CELL ARRAY (5 × 6)")),
			Div(Class("cells-head-r"),
				textSwap("cells.sum", v.summary, "cells-summary tnum"),
				Span(Attr("sse-swap", "cells.balhtml"), cellsBalHTML(v)),
			),
		),
		cellGrid(v),
		P(Class("note"), Text("Tap any cell for open V, sag, IR, and balance · Red = balancing · Lowest cell outlined when Δ > 10 mV")),
	)
}

func cellsBalHTML(v cellsView) Node {
	attrs := []Node{Class("badge tone-fault"), Attr("sse-swap", "cells.bal"), Attr("hx-swap", "textContent")}
	if v.balCount > 0 {
		attrs = append(attrs, Text(fmt.Sprintf("BAL %d", v.balCount)))
	} else {
		attrs = append(attrs, Attr("hidden", "hidden"))
	}
	return Span(attrs...)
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
			tapsNodes = append(tapsNodes, cellHost(tile))
		}
		deltaCls := "cell-delta"
		if v.modDeltas[m] != "" {
			deltaCls = "cell-delta tnum"
		}
		tapsNodes = append(tapsNodes, Div(Class(deltaCls), Attr("sse-swap", fmt.Sprintf("mod.%d", m)), Attr("hx-swap", "textContent"), Text(v.modDeltas[m])))
		rows = append(rows, Div(Class("cell-row"), Group(tapsNodes)))
	}
	return Div(Class("cell-grid"), Group(rows))
}

func cellHost(tile cellTileView) Node {
	name := fmt.Sprintf("cell.%d", tile.idx)
	return Span(Class("cell-slot"), Attr("sse-swap", name+"html"), Attr("hx-swap", "innerHTML"), cellHTML(tile))
}

func cellHTML(tile cellTileView) Node {
	name := fmt.Sprintf("cell.%d", tile.idx)
	return Button(
		Type("button"),
		Class(tile.cls),
		Attr("data-id", fmt.Sprintf("%d", tile.idx)),
		Attr("sse-swap", name),
		Attr("hx-swap", "textContent"),
		Text(tile.label),
	)
}

func CellPopupCard(s state.Snapshot, idx int) Node {
	taps := s.Orion.CellTaps
	if taps == 0 {
		taps = 6
	}
	mod := idx/taps + 1
	tap := idx%taps + 1
	title := fmt.Sprintf("CELL %d · M%d TAP %d", idx, mod, tap)
	p := computeCellPopup(s, idx)
	id := strconv.Itoa(idx)
	return Div(
		Class("cell-pop-card"),
		Attr("data-cell-id", id),
		Button(Type("button"), Class("cell-pop-x"), Attr("data-close", "1"), Attr("aria-label", "Close"), Text("×")),
		Div(Class("card-label"), Text(title)),
		Div(Class("cell-pop-body"),
			Div(Class("cell-pop-v tnum"), Text(p.V)),
			Div(Class("cell-pop-line tnum"), Text(p.OCV)),
			Div(Class("cell-pop-line tnum"), Text(p.Sag)),
			Div(Class("cell-pop-line tnum"), Text(p.IR)),
			Div(Class("cell-pop-line"), Text(p.Bal)),
		),
	)
}

type cellPopupStrings struct {
	V   string
	OCV string
	Sag string
	IR  string
	Bal string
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

func CANDumpBody(frames []state.CANFrame, cm *canmap.File) Node {
	return canDumpBody(buildView(state.Snapshot{}, frames, 0, 0, cm), false)
}

func canDumpBody(v View, live bool) Node {
	if v.canN <= 0 {
		return Div(Class("can-empty"), Text("Waiting for frames…"))
	}
	lines := make([]Node, 0, v.canN+1)
	lines = append(lines, Div(Class("can-line can-cols"),
		Span(Class("can-raw"), Text("ID          DLC  data")),
		Span(Class("can-dec"), Text("decode")),
	))
	for i := 0; i < v.canN; i++ {
		raw := Node(Span(Class("can-raw"), Text(v.can[i].raw)))
		dec := Node(Span(Class("can-dec"), Text(v.can[i].dec)))
		if live {
			raw = Span(Class("can-raw"), Attr("sse-swap", "canraw"+strconv.Itoa(i)), Attr("hx-swap", "textContent"), Text(v.can[i].raw))
			dec = Span(Class("can-dec"), Attr("sse-swap", "candec"+strconv.Itoa(i)), Attr("hx-swap", "textContent"), Text(v.can[i].dec))
		}
		lines = append(lines, Div(Class("can-line"), raw, dec))
	}
	return Div(Class("can-dump"), Group(lines))
}

func CANDump(frames []state.CANFrame, total uint64, hz float64, live bool, cm *canmap.File) Node {
	v := buildView(state.Snapshot{}, frames, total, hz, cm)
	status := canStatusText(frames, total, hz, live)
	stopCls, goCls := "btn sm", "btn sm can-btn-on"
	if !live {
		stopCls, goCls = "btn sm can-btn-on", "btn sm"
	}
	sub := Node(Div(ID("can-sub"), Class("can-sub tnum"), Text(status)))
	body := Node(Div(ID("can-body"), canDumpBody(v, live)))
	if live {
		sub = Div(ID("can-sub"), Class("can-sub tnum"), Attr("sse-swap", "can.sub"), Attr("hx-swap", "textContent"), Text(status))
		body = Div(ID("can-body"), Attr("sse-swap", "canbody"), canDumpBody(v, true))
	}
	return Div(ID("can-live"), Class("can-view"),
		Div(Class("card can-card"),
			Div(Class("can-head"),
				Div(
					Div(Class("card-label"), Text("LIVE CAN BUS (can0 · 250 kbps)")),
					sub,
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
			body,
		),
	)
}

func textSwap(name, value, cls string) Node {
	attrs := []Node{Attr("sse-swap", name), Attr("hx-swap", "textContent"), Text(value)}
	if cls != "" {
		attrs = append([]Node{Class(cls)}, attrs...)
	}
	return Span(attrs...)
}

func badgeHTML(textEvent, cls, value string) Node {
	return Span(Class(cls), Attr("sse-swap", textEvent), Attr("hx-swap", "textContent"), Text(value))
}

func kvValHTML(name, cls, val string) Node {
	return Span(Class(cls), Attr("sse-swap", name), Attr("hx-swap", "textContent"), Text(val))
}

func kvItem(label, val, cls, key string, bindCls bool) Node {
	valNode := Node(textSwap(key, val, cls))
	if bindCls {
		valNode = Span(Attr("sse-swap", key+"html"), kvValHTML(key, cls, val))
	}
	return Div(Class("kv"),
		Span(Class("kv-k"), Text(label)),
		valNode,
	)
}

func relayPillClass(on bool) string {
	if on {
		return "rpill on"
	}
	return "rpill"
}

func pillNode(name, label string, on bool) Node {
	return Span(Attr("sse-swap", name), Attr("hx-swap", "outerHTML"), Class(relayPillClass(on)), Text(label))
}

func relayItem(label, controls string, on bool, key string) Node {
	return Div(Class("relay-item"),
		pillNode(key, label, on),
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
