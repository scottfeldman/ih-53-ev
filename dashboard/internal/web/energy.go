package web

import (
	"fmt"
	"math"
	"strings"

	. "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

type energyMode string

const (
	energyIdle   energyMode = "idle"
	energyDrive  energyMode = "drive"
	energyRegen  energyMode = "regen"
	energyCharge energyMode = "charge"
)

type energyView struct {
	Mode      energyMode
	Badge     string
	Tone      string
	Meta      string
	DCDC      bool
	Moving    bool
	Flowing   bool
	PackStale bool
	X1Offline bool
}

func diagnoseEnergy(s state.Snapshot) energyView {
	o := s.Orion
	h := s.Hyper
	c := s.Charger
	packStale := o.PackStale()
	rpm := 0.0
	if !h.Stale() {
		rpm = h.MotorRPM
		if rpm < 0 {
			rpm = -rpm
		}
	}
	mph, _, speedOK := s.Speed()

	plugged := (!o.J1772Stale() && o.J1772PlugState >= 3) || (!c.Stale() && c.Charging)
	motorSpin := !h.Stale() && rpm >= 50

	mode := energyIdle
	switch {
	case packStale:
		mode = energyIdle
	case plugged || (!c.Stale() && c.Charging):
		mode = energyCharge
	case o.PackA < -0.5 && motorSpin:
		mode = energyRegen
	case o.PackA < -0.5 && !motorSpin:
		// Bench charge / charger without 0x6B4: negative pack current and motor stopped.
		mode = energyCharge
	case o.PackA > 0.5:
		mode = energyDrive
	}

	packA := displayPackA(o.PackA)
	v := energyView{
		Mode:      mode,
		PackStale: packStale,
		DCDC:      !packStale && o.K4Closed(),
		Moving:    motorSpin || (speedOK && mph >= 1),
		Flowing:   !packStale && math.Abs(packA) >= 0.25,
		X1Offline: h.Stale(),
	}
	switch mode {
	case energyDrive:
		v.Badge, v.Tone = "DRIVE", "tone-ok"
	case energyRegen:
		v.Badge, v.Tone = "REGEN", "tone-active"
	case energyCharge:
		v.Badge, v.Tone = "CHARGING", "tone-active"
	default:
		if packStale {
			v.Badge, v.Tone = "NO DATA", "tone-warn"
		} else {
			v.Badge, v.Tone = "IDLE", "tone-idle"
		}
	}
	if packStale {
		v.Meta = "—"
	} else {
		kw := o.PackV * packA / 1000.0
		if math.Abs(kw) < 0.05 {
			kw = 0
		}
		v.Meta = fmt.Sprintf("%.1f kW · %.0f%%", kw, o.SOCPct)
	}
	return v
}

func energyStateClasses(v energyView) string {
	cls := "mode-" + string(v.Mode)
	if v.DCDC {
		cls += " dcdc-on"
	}
	if v.Flowing {
		cls += " flowing"
	}
	if v.Moving {
		cls += " moving"
	}
	if v.X1Offline {
		cls += " x1-off"
	}
	return cls
}

// EnergyCard renders the overhead vehicle energy-flow monitor.
func EnergyCard(s state.Snapshot) Node {
	return Div(Class("energy-inner"),
		EnergyState(s),
		EnergyDiagramSVG(),
	)
}

// EnergyState renders the mode/label strip inside EnergyCard.
func EnergyState(s state.Snapshot) Node {
	return renderEnergyState(diagnoseEnergy(s))
}

func renderEnergyState(v energyView) Node {
	cls := "energy-state " + energyStateClasses(v)
	return Div(
		ID("energy-state"),
		Class(cls),
		Attr("data-c", "eng.state"),
		Div(Class("energy-head"),
			Span(Class("card-label"), Text("ENERGY FLOW")),
			Div(Class("energy-head-r"),
				Span(Class("sum-meta tnum"), Attr("data-t", "eng.meta"), Text(v.Meta)),
				Span(Class("badge "+v.Tone), Attr("data-t", "eng.badge"), Attr("data-c", "eng.badge"), Text(v.Badge)),
			),
		),
	)
}

// EnergyDiagramSVG draws a top-down IH pickup: front facing left, motor in the front, pack in the rear.
func EnergyDiagramSVG() Node {
	var b strings.Builder
	b.WriteString(`<svg class="energy-svg" viewBox="0 0 680 248" role="img" aria-label="Vehicle energy flow, overhead view, front facing left">`)

	// Pickup silhouette, front at left.
	b.WriteString(`<g class="ef-truck" fill="var(--surface)" stroke="var(--border-hi)" stroke-width="2.4" stroke-linejoin="round">`)
	b.WriteString(`<path d="M78 78 H174 L194 58 H294 L312 78 H574 Q598 78 598 100 V148 Q598 170 574 170 H312 L294 190 H194 L174 170 H78 Q54 170 54 148 V100 Q54 78 78 78 Z"/>`)
	b.WriteString(`<rect x="202" y="78" width="96" height="92" rx="8" fill="var(--track)" stroke="var(--border)"/>`)
	b.WriteString(`<rect x="326" y="88" width="236" height="72" rx="8" fill="var(--bg)" stroke="var(--border)"/>`)
	b.WriteString(`</g>`)

	wheel := func(x, y float64, rear bool) {
		cls := "ef-wheel"
		if rear {
			cls += " rear"
		}
		fmt.Fprintf(&b, `<g transform="translate(%.1f %.1f)"><g class="%s">`, x, y, cls)
		b.WriteString(`<rect x="-24" y="-12" width="48" height="24" rx="8" fill="var(--track)" stroke="var(--border-hi)" stroke-width="2"/>`)
		b.WriteString(`<rect x="-11" y="-4.5" width="22" height="9" rx="2" fill="var(--border-hi)"/>`)
		b.WriteString(`</g></g>`)
	}
	wheel(134, 44, false)
	wheel(134, 204, false)
	wheel(526, 44, true)
	wheel(526, 204, true)

	rail := func(d string) {
		fmt.Fprintf(&b, `<path class="ef-rail" d="%s"/>`, d)
	}
	rail("M222 214 V186")           // J1772 -> charger
	rail("M262 168 H318 V124 H426") // charger -> pack
	rail("M426 124 H174")           // pack <-> motor
	rail("M486 124 H526")           // pack to rear axle
	rail("M526 44 V204")            // rear axle
	rail("M456 108 V62 H318")       // pack -> DC-DC
	rail("M318 46 V28")             // DC-DC -> 12V

	flow := func(d, cls string) {
		fmt.Fprintf(&b, `<path class="ef-flow %s" d="%s"/>`, cls, d)
	}
	flow("M222 214 V186", "ef-ac")
	flow("M262 168 H318 V124 H426", "ef-chg")
	flow("M426 124 H174", "ef-hv ef-drive")
	flow("M174 124 H426", "ef-hv ef-regen")
	flow("M174 124 H526 V204", "ef-mech ef-drive")
	flow("M526 204 V124 H174", "ef-mech ef-regen")
	flow("M456 108 V62 H318 V28", "ef-lv")

	comp := func(x, y, w, h float64, cls, title, sub string) {
		fmt.Fprintf(&b, `<g class="ef-comp %s">`, cls)
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="8"/>`, x, y, w, h)
		titleY := y + h/2 + 4
		if sub != "" {
			titleY = y + h/2 - 2
		}
		fmt.Fprintf(&b, `<text class="ef-title" x="%.1f" y="%.1f">%s</text>`, x+w/2, titleY, xmlEsc(title))
		if sub != "" {
			fmt.Fprintf(&b, `<text class="ef-sub" x="%.1f" y="%.1f">%s</text>`, x+w/2, y+h/2+13, xmlEsc(sub))
		}
		b.WriteString(`</g>`)
	}
	comp(74, 100, 100, 48, "ef-motor", "MOTOR", "X1")
	comp(194, 156, 78, 34, "ef-chg-box", "CHARGER", "TSM2500")
	comp(194, 210, 56, 28, "ef-j1772", "J1772", "")
	comp(426, 98, 120, 52, "ef-pack", "PACK", "BT2–BT6")
	comp(284, 40, 68, 32, "ef-dcdc", "DC-DC", "")
	comp(294, 8, 48, 24, "ef-12v", "12V", "")

	b.WriteString(`<text class="ef-end ef-front" x="8" y="128">FRONT</text>`)
	b.WriteString(`<text class="ef-end ef-rear" x="672" y="128">REAR</text>`)
	b.WriteString(`</svg>`)
	return Raw(b.String())
}
