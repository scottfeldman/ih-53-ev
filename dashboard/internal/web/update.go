package web

import (
	"bytes"
	"strconv"

	g "github.com/maragudk/gomponents"
)

func updateTab(tab string, prev, curr View) []sseEvent {
	out := updateChrome(prev, curr)
	switch tab {
	case "dash":
		out = append(out, updateDash(prev, curr)...)
	case "can":
		out = append(out, updateCAN(prev, curr)...)
	}
	return out
}

func updateChrome(prev, curr View) []sseEvent {
	var out []sseEvent
	out = append(out, styled("top.pill", "top.pillhtml", curr.topbar.pillText, prev.topbar.pillText, curr.topbar.pillCls, prev.topbar.pillCls, pillHTML(curr.topbar))...)
	out = append(out, htmlIf("top.bms", curr.topbar.bms, prev.topbar.bms, dotHTML("top.bms", curr.topbar.bms))...)
	out = append(out, htmlIf("top.chg", curr.topbar.chg, prev.topbar.chg, dotHTML("top.chg", curr.topbar.chg))...)
	out = append(out, htmlIf("top.x1", curr.topbar.x1, prev.topbar.x1, dotHTML("top.x1", curr.topbar.x1))...)
	out = append(out, htmlIf("top.gps", curr.topbar.gpsCls, prev.topbar.gpsCls, dotHTML("top.gps", curr.topbar.gpsCls))...)
	if curr.fault != prev.fault {
		out = append(out, sseEvent{name: "faults", data: renderNode(FaultBannerText(curr.fault))})
	}
	return out
}

func updateDash(prev, curr View) []sseEvent {
	var out []sseEvent
	if curr.rail != prev.rail {
		out = append(out, sseEvent{name: "rail", data: renderNode(renderPowerRail(curr.rail))})
	}
	out = append(out, styled("drv.mph", "drv.mphhtml", curr.drive.speedText, prev.drive.speedText, curr.drive.speedCls, prev.drive.speedCls, speedHTML(curr.drive))...)
	out = append(out, styled("drv.src", "drv.srchtml", curr.drive.srcBadge, prev.drive.srcBadge, curr.drive.srcCls+"|"+hiddenFlag(curr.drive.srcBadge), prev.drive.srcCls+"|"+hiddenFlag(prev.drive.srcBadge), srcHTML(curr.drive))...)
	out = append(out, textIf("drv.lim", curr.drive.limStr, prev.drive.limStr)...)
	out = append(out, textIf("drv.temp", curr.drive.tempStr, prev.drive.tempStr)...)
	if curr.rpm != prev.rpm {
		out = append(out, sseEvent{name: "rpm", data: renderNode(renderRPMGauge(curr.rpm))})
	}
	out = append(out, textIf("soc.pct", curr.soc.socText, prev.soc.socText)...)
	out = append(out, textIf("soc.v", curr.soc.vStr, prev.soc.vStr)...)
	out = append(out, textIf("soc.a", curr.soc.aStr, prev.soc.aStr)...)
	out = append(out, textIf("soc.kw", curr.soc.kwStr, prev.soc.kwStr)...)
	if curr.batt != prev.batt {
		out = append(out, sseEvent{name: "batt", data: renderNode(renderSOCBattery(curr.batt))})
	}
	if energyStateClasses(curr.energy) != energyStateClasses(prev.energy) {
		out = append(out, sseEvent{name: "energycard", data: renderNode(energyCardShell(curr.energy))})
	} else {
		out = append(out, textIf("eng.meta", curr.energy.Meta, prev.energy.Meta)...)
		out = append(out, styled("eng.badge", "eng.badgehtml", curr.energy.Badge, prev.energy.Badge, "badge "+curr.energy.Tone, "badge "+prev.energy.Tone, energyBadgeHTML(curr.energy))...)
	}

	out = append(out, styled("mot.badge", "mot.badgehtml", curr.motor.badge, prev.motor.badge, curr.motor.badgeCls, prev.motor.badgeCls, badgeHTML("mot.badge", curr.motor.badgeCls, curr.motor.badge))...)
	if curr.motor.metaHidden != prev.motor.metaHidden || curr.motor.metaCls != prev.motor.metaCls {
		out = append(out, sseEvent{name: "mot.methtml", data: renderNode(motorMetaHTML(curr.motor))})
	} else {
		out = append(out, textIf("mot.meta", curr.motor.meta, prev.motor.meta)...)
	}
	out = append(out, textIf("mot.invt", curr.motor.invT, prev.motor.invT)...)
	out = append(out, textIf("mot.mott", curr.motor.motT, prev.motor.motT)...)
	out = append(out, textIf("mot.busv", curr.motor.busV, prev.motor.busV)...)
	out = append(out, textIf("mot.busa", curr.motor.busA, prev.motor.busA)...)
	out = append(out, textIf("mot.keyv", curr.motor.keyV, prev.motor.keyV)...)
	out = append(out, styled("mot.fault", "mot.faulthtml", curr.motor.faultStr, prev.motor.faultStr, curr.motor.faultCls, prev.motor.faultCls, kvValHTML("mot.fault", curr.motor.faultCls, curr.motor.faultStr))...)
	out = append(out, textIf("mot.flags", curr.motor.flags, prev.motor.flags)...)

	out = append(out, styled("bms.badge", "bms.badgehtml", curr.bms.badge, prev.bms.badge, curr.bms.badgeCls, prev.bms.badgeCls, badgeHTML("bms.badge", curr.bms.badgeCls, curr.bms.badge))...)
	out = append(out, textIf("bms.v", curr.bms.meta, prev.bms.meta)...)
	if curr.bms.pillsHidden != prev.bms.pillsHidden {
		out = append(out, sseEvent{name: "bms.pills", data: renderNode(bmsPills(curr.bms, "bms.s"))})
	} else {
		out = append(out, pillIf("bms.s.aon", "Always-On Power", curr.bms.aon, prev.bms.aon)...)
		out = append(out, pillIf("bms.s.rdy", "Ready Power", curr.bms.rdy, prev.bms.rdy)...)
		out = append(out, pillIf("bms.s.chg", "Charge Power", curr.bms.chg, prev.bms.chg)...)
	}
	out = append(out, pillIf("bms.d.aon", "Always-On Power", curr.bms.aon, prev.bms.aon)...)
	out = append(out, pillIf("bms.d.rdy", "Ready Power", curr.bms.rdy, prev.bms.rdy)...)
	out = append(out, pillIf("bms.d.chg", "Charge Power", curr.bms.chg, prev.bms.chg)...)
	out = append(out, pillIf("bms.d.mode", "Charge Mode", curr.bms.mode, prev.bms.mode)...)
	out = append(out, styled("bms.d.v", "bms.d.vhtml", curr.bms.supV, prev.bms.supV, curr.bms.supCls, prev.bms.supCls, kvValHTML("bms.d.v", curr.bms.supCls, curr.bms.supV))...)

	out = append(out, styled("rel.badge", "rel.badgehtml", curr.relays.badge, prev.relays.badge, curr.relays.badgeCls, prev.relays.badgeCls, badgeHTML("rel.badge", curr.relays.badgeCls, curr.relays.badge))...)
	if curr.relays.pillsHidden != prev.relays.pillsHidden {
		out = append(out, sseEvent{name: "rel.pills", data: renderNode(relayPills(curr.relays))})
	} else {
		out = append(out, pillIf("rel.s.dis", "Discharge Enable", curr.relays.dis, prev.relays.dis)...)
		out = append(out, pillIf("rel.s.chg", "Charge Enable", curr.relays.chg, prev.relays.chg)...)
		out = append(out, pillIf("rel.s.safe", "Charger Safety", curr.relays.safe, prev.relays.safe)...)
	}
	out = append(out, pillIf("rel.d.dis", "Discharge Enable", curr.relays.dis, prev.relays.dis)...)
	out = append(out, pillIf("rel.d.chg", "Charge Enable", curr.relays.chg, prev.relays.chg)...)
	out = append(out, pillIf("rel.d.safe", "Charger Safety", curr.relays.safe, prev.relays.safe)...)
	out = append(out, pillIf("rel.d.k1", "K1", curr.relays.k1, prev.relays.k1)...)
	out = append(out, pillIf("rel.d.k2", "K2", curr.relays.k2, prev.relays.k2)...)
	out = append(out, pillIf("rel.d.k3", "K3", curr.relays.k3, prev.relays.k3)...)
	out = append(out, pillIf("rel.d.k4", "K4", curr.relays.k4, prev.relays.k4)...)

	out = append(out, styled("chg.badge", "chg.badgehtml", curr.charge.badge, prev.charge.badge, curr.charge.badgeCls, prev.charge.badgeCls, badgeHTML("chg.badge", curr.charge.badgeCls, curr.charge.badge))...)
	out = append(out, textIf("chg.meta", curr.charge.meta, prev.charge.meta)...)
	if curr.j1772 != prev.j1772 {
		out = append(out, sseEvent{name: "j1772", data: renderNode(renderJ1772Diagram(curr.j1772))})
	}

	if curr.cells.cellCount != prev.cells.cellCount || curr.cells.modules != prev.cells.modules || curr.cells.taps != prev.cells.taps {
		out = append(out, sseEvent{name: "cells", data: renderNode(cellsInner(curr.cells))})
	} else {
		out = append(out, textIf("cells.sum", curr.cells.summary, prev.cells.summary)...)
		if curr.cells.balCount != prev.cells.balCount {
			out = append(out, sseEvent{name: "cells.balhtml", data: renderNode(cellsBalHTML(curr.cells))})
		}
		for i, tile := range curr.cells.tiles {
			var prevTile cellTileView
			if i < len(prev.cells.tiles) {
				prevTile = prev.cells.tiles[i]
			}
			name := "cell." + strconv.Itoa(tile.idx)
			out = append(out, styled(name, name+"html", tile.label, prevTile.label, tile.cls, prevTile.cls, cellHTML(tile))...)
		}
		for m, delta := range curr.cells.modDeltas {
			prevDelta := ""
			if m < len(prev.cells.modDeltas) {
				prevDelta = prev.cells.modDeltas[m]
			}
			out = append(out, textIf("mod."+strconv.Itoa(m), delta, prevDelta)...)
		}
	}

	out = append(out, textIf("pack.meta", curr.pack.meta, prev.pack.meta)...)
	out = append(out, textIf("pack.ah", curr.pack.ah, prev.pack.ah)...)
	out = append(out, textIf("pack.dod", curr.pack.dod, prev.pack.dod)...)
	out = append(out, textIf("pack.soh", curr.pack.soh, prev.pack.soh)...)
	out = append(out, textIf("pack.cyc", curr.pack.cyc, prev.pack.cyc)...)
	out = append(out, textIf("pack.openv", curr.pack.openV, prev.pack.openV)...)
	out = append(out, textIf("pack.sumv", curr.pack.sumV, prev.pack.sumV)...)
	out = append(out, textIf("pack.res", curr.pack.res, prev.pack.res)...)
	return out
}

func updateCAN(prev, curr View) []sseEvent {
	var out []sseEvent
	out = append(out, textIf("can.sub", curr.canSub, prev.canSub)...)
	if curr.canN != prev.canN {
		out = append(out, sseEvent{name: "canbody", data: renderNode(canDumpBody(curr, true))})
		return out
	}
	for i := 0; i < curr.canN; i++ {
		if curr.can[i] == prev.can[i] {
			continue
		}
		out = append(out, sseEvent{name: "canraw" + strconv.Itoa(i), data: curr.can[i].raw})
		out = append(out, sseEvent{name: "candec" + strconv.Itoa(i), data: curr.can[i].dec})
	}
	return out
}

func textIf(name, curr, prev string) []sseEvent {
	if curr == prev {
		return nil
	}
	return []sseEvent{{name: name, data: curr}}
}

func htmlIf(name, curr, prev, html string) []sseEvent {
	if curr == prev {
		return nil
	}
	return []sseEvent{{name: name, data: html}}
}

func styled(textEvent, htmlEvent, currText, prevText, currLook, prevLook string, html g.Node) []sseEvent {
	if currLook != prevLook {
		return []sseEvent{{name: htmlEvent, data: renderNode(html)}}
	}
	return textIf(textEvent, currText, prevText)
}

func pillIf(name, label string, curr, prev bool) []sseEvent {
	if curr == prev {
		return nil
	}
	return []sseEvent{{name: name, data: renderNode(pillNode(name, label, curr))}}
}

func hiddenFlag(s string) string {
	if s == "" {
		return "1"
	}
	return "0"
}

func renderNode(n g.Node) string {
	if n == nil {
		return ""
	}
	var buf bytes.Buffer
	_ = n.Render(&buf)
	return buf.String()
}
