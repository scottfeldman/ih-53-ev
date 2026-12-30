package web

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"

	"github.com/gofiber/fiber/v2"
	. "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/canmap"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

type Server struct {
	State        *state.VehicleState
	CANMap       *canmap.File // CAN tab decode text; nil leaves it blank
	app          *fiber.App
	schematicPDF string
	done         chan struct{}
	closeOnce    sync.Once
}

func New(vs *state.VehicleState) *Server {
	s := &Server{
		State:        vs,
		schematicPDF: findSchematicPDF(),
		done:         make(chan struct{}),
	}
	app := fiber.New(fiber.Config{
		DisableStartupMessage: false,
		AppName:               "IH-53 EV Dashboard",
	})

	// Full-page SPA shell routes
	app.Get("/", s.handleDashPage)
	app.Get("/can", s.handleCANPage)
	app.Get("/schematic", s.handleSchematicPage)

	// HTMX SPA view swaps (swaps #app-view + OOB #nav-tabs)
	app.Get("/views/dash", s.handleDashView)
	app.Get("/views/can", s.handleCANView)
	app.Get("/views/schematic", s.handleSchematicView)

	// Server-Sent Events JSON-diff streams (in-place DOM updates)
	app.Get("/events/telemetry", s.handleEventsTelemetry)
	app.Get("/events/can", s.handleEventsCAN)
	app.Get("/events/cell/:id", s.handleEventsCell)

	// On-demand HTML partials (cell popup, CAN pause/resume, direct inspection)
	app.Get("/partials/topbar", s.handleTopbar)
	app.Get("/partials/power-rail", s.handlePowerRail)
	app.Get("/partials/drive", s.handleDrivePartial)
	app.Get("/partials/soc", s.handleSOCPartial)
	app.Get("/partials/charge-sum", s.handleChargeSum)
	app.Get("/partials/charge-flow", s.handleChargeFlow)
	app.Get("/partials/motor-sum", s.handleMotorSum)
	app.Get("/partials/motor-detail", s.handleMotorDetail)
	app.Get("/partials/relays-sum", s.handleRelaysSum)
	app.Get("/partials/relays-detail", s.handleRelaysDetail)
	app.Get("/partials/bms-sum", s.handleBMSSum)
	app.Get("/partials/bms-detail", s.handleBMSDetail)
	app.Get("/partials/fault-banner", s.handleFaultBanner)
	app.Get("/partials/pack-sum", s.handlePackSum)
	app.Get("/partials/pack-detail", s.handlePackDetail)
	app.Get("/partials/energy", s.handleEnergyPartial)
	app.Get("/partials/cells", s.handleCellsPartial)
	app.Get("/partials/cell/:id", s.handleCellPopupPartial)
	app.Get("/partials/can", s.handleCANPartial)

	// Actions & assets
	app.Post("/api/theme", s.handleThemeToggle)
	app.Post("/api/desktop", s.handleDesktop)
	app.Get("/api/health", s.handleHealth)
	app.Get("/static/htmx.min.js", s.handleHTMX)
	app.Get("/schematic.pdf", s.handleSchematicPDF)

	s.app = app
	return s
}

func (s *Server) Listen(addr string) error {
	return s.app.Listen(addr)
}

func (s *Server) Shutdown() error {
	s.closeOnce.Do(func() { close(s.done) })
	return s.app.Shutdown()
}

func render(c *fiber.Ctx, nodes ...Node) error {
	c.Set("Content-Type", "text/html; charset=utf-8")
	w := &byteWriter{}
	for _, n := range nodes {
		if n == nil {
			continue
		}
		if err := n.Render(w); err != nil {
			return err
		}
	}
	return c.Send(w.b)
}

type byteWriter struct{ b []byte }

func (w *byteWriter) Write(p []byte) (int, error) {
	w.b = append(w.b, p...)
	return len(p), nil
}

func currentTheme(c *fiber.Ctx) string {
	if c.Cookies("theme") == "light" {
		return "light"
	}
	return "dark"
}

func (s *Server) handleDashPage(c *fiber.Ctx) error {
	snap := s.State.Snapshot()
	return render(c, pageShell("Dash", "dash", currentTheme(c), snap, DashView(snap)))
}

func (s *Server) handleCANPage(c *fiber.Ctx) error {
	snap := s.State.Snapshot()
	frames, total, hz := s.State.CANDump()
	return render(c, pageShell("CAN", "can", currentTheme(c), snap, CANDump(frames, total, hz, true, s.CANMap)))
}

func (s *Server) handleDashView(c *fiber.Ctx) error {
	snap := s.State.Snapshot()
	return render(c, NavTabs("dash", true), DashView(snap))
}

func (s *Server) handleCANView(c *fiber.Ctx) error {
	frames, total, hz := s.State.CANDump()
	return render(c, NavTabs("can", true), CANDump(frames, total, hz, true, s.CANMap))
}

func (s *Server) handleSchematicPage(c *fiber.Ctx) error {
	snap := s.State.Snapshot()
	return render(c, pageShell("Schematic", "schematic", currentTheme(c), snap, SchematicView(s.schematicPDF != "")))
}

func (s *Server) handleSchematicView(c *fiber.Ctx) error {
	return render(c, NavTabs("schematic", true), SchematicView(s.schematicPDF != ""))
}

func (s *Server) handleSchematicPDF(c *fiber.Ctx) error {
	if s.schematicPDF == "" {
		return c.SendStatus(http.StatusNotFound)
	}
	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", "inline; filename=\"IH53EV_schematic.pdf\"")
	c.Set("Cache-Control", "no-cache")
	return c.SendFile(s.schematicPDF, false)
}

// findSchematicPDF locates the exported schematic PDF in the repo's schematic
// directory, looking beside the binary and in each parent of the working directory.
func findSchematicPDF() string {
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Join(filepath.Dir(exe), "..", "schematic"))
	}
	if wd, err := os.Getwd(); err == nil {
		for d := wd; ; d = filepath.Dir(d) {
			dirs = append(dirs, filepath.Join(d, "schematic"))
			if filepath.Dir(d) == d {
				break
			}
		}
	}
	for _, name := range []string{"IH53EV_schematic.pdf", "ih-53-ev.pdf"} {
		for _, d := range dirs {
			p := filepath.Join(d, name)
			if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() {
				return p
			}
		}
	}
	return ""
}

// SchematicView shows the exported schematic PDF in the browser's PDF viewer.
func SchematicView(available bool) Node {
	if !available {
		return Div(Class("schematic-view"),
			P(Class("note"), Text("Schematic PDF not found (schematic/IH53EV_schematic.pdf).")),
		)
	}
	return Div(Class("schematic-view"),
		El("iframe", Class("schematic-pdf"),
			Src("/schematic.pdf#navpanes=0&view=Fit"),
			Title("Vehicle schematic"),
		),
	)
}

func (s *Server) handleTopbar(c *fiber.Ctx) error { return render(c, TopbarStatus(s.State.Snapshot())) }
func (s *Server) handleFaultBanner(c *fiber.Ctx) error {
	return render(c, FaultBanner(s.State.Snapshot()))
}
func (s *Server) handlePowerRail(c *fiber.Ctx) error { return render(c, PowerRail(s.State.Snapshot())) }
func (s *Server) handleDrivePartial(c *fiber.Ctx) error {
	return render(c, DriveCluster(s.State.Snapshot()))
}
func (s *Server) handleSOCPartial(c *fiber.Ctx) error { return render(c, SOCStrip(s.State.Snapshot())) }
func (s *Server) handleChargeSum(c *fiber.Ctx) error {
	return render(c, ChargeSummary(s.State.Snapshot()))
}
func (s *Server) handleChargeFlow(c *fiber.Ctx) error {
	return render(c, J1772Diagram(s.State.Snapshot()))
}
func (s *Server) handleMotorSum(c *fiber.Ctx) error {
	return render(c, MotorSummary(s.State.Snapshot()))
}
func (s *Server) handleMotorDetail(c *fiber.Ctx) error {
	return render(c, MotorDetail(s.State.Snapshot()))
}
func (s *Server) handleRelaysSum(c *fiber.Ctx) error {
	return render(c, RelaysSummary(s.State.Snapshot()))
}
func (s *Server) handleRelaysDetail(c *fiber.Ctx) error {
	return render(c, RelaysDetail(s.State.Snapshot()))
}
func (s *Server) handleBMSSum(c *fiber.Ctx) error    { return render(c, BMSSummary(s.State.Snapshot())) }
func (s *Server) handleBMSDetail(c *fiber.Ctx) error { return render(c, BMSDetail(s.State.Snapshot())) }
func (s *Server) handlePackSum(c *fiber.Ctx) error   { return render(c, PackSummary(s.State.Snapshot())) }
func (s *Server) handlePackDetail(c *fiber.Ctx) error {
	return render(c, PackDetail(s.State.Snapshot()))
}
func (s *Server) handleEnergyPartial(c *fiber.Ctx) error {
	return render(c, EnergyState(s.State.Snapshot()))
}
func (s *Server) handleCellsPartial(c *fiber.Ctx) error {
	return render(c, CellsCard(s.State.Snapshot()))
}

func (s *Server) handleCellPopupPartial(c *fiber.Ctx) error {
	idx, err := strconv.Atoi(c.Params("id"))
	if err != nil || idx < 0 || idx >= 120 {
		return c.Status(http.StatusBadRequest).SendString("invalid cell id")
	}
	return render(c, CellPopupCard(s.State.Snapshot(), idx))
}

func (s *Server) handleCANPartial(c *fiber.Ctx) error {
	frames, total, hz := s.State.CANDump()
	return render(c, CANDump(frames, total, hz, c.Query("live") != "0", s.CANMap))
}

func (s *Server) handleThemeToggle(c *fiber.Ctx) error {
	next := "light"
	if currentTheme(c) == "light" {
		next = "dark"
	}
	c.Cookie(&fiber.Cookie{
		Name:   "theme",
		Value:  next,
		Path:   "/",
		MaxAge: 365 * 24 * 3600,
	})
	c.Set("HX-Refresh", "true")
	return c.SendStatus(http.StatusNoContent)
}

func (s *Server) handleDesktop(c *fiber.Ctx) error {
	if c.FormValue("confirm") != "yes" {
		return c.Status(http.StatusBadRequest).SendString("confirm=yes required")
	}
	cmd := exec.Command("systemctl", "--no-block", "stop", "ih53ev-browser.service")
	out, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("stop kiosk: %v: %s", err, out)
		return c.Status(http.StatusInternalServerError).SendString("could not leave kiosk")
	}
	return c.SendStatus(http.StatusNoContent)
}

func (s *Server) handleHealth(c *fiber.Ctx) error {
	c.Set("Cache-Control", "no-store")
	return c.SendStatus(http.StatusNoContent)
}

func (s *Server) handleHTMX(c *fiber.Ctx) error {
	c.Set("Content-Type", "application/javascript")
	return c.SendString(htmxMinJS)
}

// Minimal glue solely for positioning the HTMX-loaded #cell-pop next to the tapped cell
// and dismissing it on ×, Escape, or any outside click.
const cellPopupGlueJS = `
(function () {
  var anchorRect = null;
  function pop() { return document.getElementById("cell-pop"); }
  function closePop() {
    anchorRect = null;
    if (window.__dashCloseCellSSE) window.__dashCloseCellSSE();
    var p = pop();
    if (!p) return;
    p.hidden = true;
    p.innerHTML = "";
  }
  function place(r) {
    var p = pop();
    if (!p || !r) return;
    p.hidden = false;
    var left = r.right + 8, top = r.top;
    if (left + p.offsetWidth > window.innerWidth - 8) left = r.left - p.offsetWidth - 8;
    if (left < 8) left = 8;
    if (top + p.offsetHeight > window.innerHeight - 8) top = window.innerHeight - p.offsetHeight - 8;
    if (top < 8) top = 8;
    p.style.left = left + "px";
    p.style.top = top + "px";
  }
  document.addEventListener("click", function (e) {
    if (e.target.closest("#cell-pop [data-close]")) { closePop(); return; }
    if (e.target.closest("#cell-pop")) return;
    var cell = e.target.closest(".cell[data-id]");
    if (cell) { anchorRect = cell.getBoundingClientRect(); return; }
    closePop();
  });
  document.addEventListener("keydown", function (e) {
    if (e.key === "Escape") closePop();
  });
  document.body.addEventListener("htmx:afterSwap", function (e) {
    if (e.detail.target && e.detail.target.id === "cell-pop" && anchorRect) place(anchorRect);
  });
})();
`

// In-place JSON-diff SSE client. Applies changed text, classes, hidden flags,
// and SVG attributes inside requestAnimationFrame with zero DOM teardown.
const dashLiveJS = `
(function () {
  var tEls = {}, cEls = {}, hEls = {}, aEls = {};
  var telES = null, telURL = "", canES = null, cellES = null;
  var pending = null, rafId = 0;

  function reindex() {
    tEls = {}; cEls = {}; hEls = {}; aEls = {};
    var i, els;
    els = document.querySelectorAll("[data-t]");
    for (i = 0; i < els.length; i++) tEls[els[i].getAttribute("data-t")] = els[i];
    els = document.querySelectorAll("[data-c]");
    for (i = 0; i < els.length; i++) cEls[els[i].getAttribute("data-c")] = els[i];
    els = document.querySelectorAll("[data-h]");
    for (i = 0; i < els.length; i++) hEls[els[i].getAttribute("data-h")] = els[i];
    els = document.querySelectorAll("[data-a]");
    for (i = 0; i < els.length; i++) aEls[els[i].getAttribute("data-a")] = els[i];
  }

  function applyFault(text) {
    var slot = document.getElementById("topbar-faults");
    if (!text) {
      document.body.classList.remove("has-fault");
      if (slot) slot.innerHTML = "";
      return;
    }
    document.body.classList.add("has-fault");
    if (!slot) return;
    var span = slot.querySelector(".fault-banner-text");
    if (!span) {
      var wrap = document.createElement("div");
      wrap.className = "fault-banner tone-fault";
      span = document.createElement("span");
      span.className = "fault-banner-text";
      wrap.appendChild(span);
      slot.innerHTML = "";
      slot.appendChild(wrap);
    }
    span.textContent = text;
  }

  function flushPatch() {
    rafId = 0;
    var p = pending;
    pending = null;
    if (!p) return;
    var k, el, attrs, ak;
    if (p.t) {
      for (k in p.t) {
        el = tEls[k];
        if (el) el.textContent = p.t[k];
      }
    }
    if (p.c) {
      for (k in p.c) {
        el = cEls[k];
        if (el) el.setAttribute("class", p.c[k]);
      }
    }
    if (p.h) {
      for (k in p.h) {
        el = hEls[k];
        if (el) el.hidden = !!p.h[k];
      }
    }
    if (p.a) {
      for (k in p.a) {
        el = aEls[k];
        if (!el) continue;
        attrs = p.a[k];
        for (ak in attrs) el.setAttribute(ak, attrs[ak]);
      }
    }
    if (p.fault !== undefined) applyFault(p.fault);
    if (p.reloadCells && window.htmx) {
      var cc = document.getElementById("cells-card");
      if (cc) htmx.ajax("GET", "/partials/cells", { target: "#cells-card", swap: "innerHTML" });
    }
  }

  function queuePatch(d) {
    if (!pending) {
      pending = d;
    } else {
      var k, ak;
      if (d.t) { pending.t = pending.t || {}; for (k in d.t) pending.t[k] = d.t[k]; }
      if (d.c) { pending.c = pending.c || {}; for (k in d.c) pending.c[k] = d.c[k]; }
      if (d.h) { pending.h = pending.h || {}; for (k in d.h) pending.h[k] = d.h[k]; }
      if (d.a) {
        pending.a = pending.a || {};
        for (k in d.a) {
          pending.a[k] = pending.a[k] || {};
          for (ak in d.a[k]) pending.a[k][ak] = d.a[k][ak];
        }
      }
      if (d.fault !== undefined) pending.fault = d.fault;
      if (d.reloadCells) pending.reloadCells = true;
    }
    if (!rafId) rafId = requestAnimationFrame(flushPatch);
  }

  function syncTelemetry() {
    var vEl = document.querySelector("#app-view [data-live-view]");
    var view = vEl ? vEl.getAttribute("data-live-view") : "topbar";
    var seq = vEl ? vEl.getAttribute("data-live-seq") : (document.querySelector("header[data-live-seq]") ? document.querySelector("header[data-live-seq]").getAttribute("data-live-seq") : "");
    var url = "/events/telemetry?view=" + encodeURIComponent(view) + (seq ? "&seq=" + encodeURIComponent(seq) : "");
    if (telES && telURL === url) return;
    if (telES) { telES.close(); telES = null; }
    telURL = url;
    telES = new EventSource(url);
    telES.addEventListener("p", function (e) {
      try { queuePatch(JSON.parse(e.data)); } catch (_) {}
    });
    telES.onerror = function () {
      if (window.__dashCheckConn) window.__dashCheckConn();
    };
  }

  function applyCAN(d) {
    if (d.sub !== undefined) {
      var sub = document.getElementById("can-sub");
      if (sub) sub.textContent = d.sub;
    }
    if (!d.rows) return;
    var body = document.getElementById("can-body");
    if (!body) return;
    if (d.rows.length === 0) {
      body.innerHTML = '<div class="can-empty">Waiting for frames…</div>';
      return;
    }
    var dump = body.querySelector(".can-dump");
    if (!dump) {
      dump = document.createElement("div");
      dump.className = "can-dump";
      var hdr = document.createElement("div");
      hdr.className = "can-line can-cols";
      hdr.innerHTML = '<span class="can-raw">ID          DLC  data</span><span class="can-dec">decode</span>';
      dump.appendChild(hdr);
      body.innerHTML = "";
      body.appendChild(dump);
    }
    var need = d.rows.length + 1;
    while (dump.children.length > need) dump.removeChild(dump.lastChild);
    for (var i = 0; i < d.rows.length; i++) {
      var line = dump.children[i + 1];
      if (!line) {
        line = document.createElement("div");
        line.className = "can-line";
        var s1 = document.createElement("span");
        s1.className = "can-raw";
        var s2 = document.createElement("span");
        s2.className = "can-dec";
        line.appendChild(s1);
        line.appendChild(s2);
        dump.appendChild(line);
      }
      line.firstChild.textContent = d.rows[i][0];
      line.lastChild.textContent = d.rows[i][1];
    }
  }

  function syncCAN() {
    var el = document.getElementById("can-live");
    var total = el ? el.getAttribute("data-can-total") : null;
    if (canES) { canES.close(); canES = null; }
    if (total === null) return;
    canES = new EventSource("/events/can?total=" + encodeURIComponent(total));
    canES.addEventListener("can", function (e) {
      try { applyCAN(JSON.parse(e.data)); } catch (_) {}
    });
    canES.onerror = function () {
      if (window.__dashCheckConn) window.__dashCheckConn();
    };
  }

  function closeCellSSE() {
    if (cellES) { cellES.close(); cellES = null; }
  }
  window.__dashCloseCellSSE = closeCellSSE;

  function syncCellPopup() {
    closeCellSSE();
    var card = document.querySelector("#cell-pop .cell-pop-card[data-cell-id]");
    if (!card) return;
    var id = card.getAttribute("data-cell-id");
    var seq = card.getAttribute("data-cell-seq") || "";
    cellES = new EventSource("/events/cell/" + encodeURIComponent(id) + (seq ? "?seq=" + encodeURIComponent(seq) : ""));
    cellES.addEventListener("c", function (e) {
      try {
        var d = JSON.parse(e.data);
        var els = card.querySelectorAll("[data-ct]");
        for (var i = 0; i < els.length; i++) {
          var k = els[i].getAttribute("data-ct");
          if (d[k] !== undefined) els[i].textContent = d[k];
        }
      } catch (_) {}
    });
  }

  document.body.addEventListener("htmx:afterSwap", function (e) {
    var tid = e.detail.target ? e.detail.target.id : "";
    if (tid === "app-view") {
      closeCellSSE();
      reindex();
      syncTelemetry();
      syncCAN();
    } else if (tid === "cells-card") {
      reindex();
    } else if (tid === "can-live" || (e.detail.elt && e.detail.elt.id === "can-live")) {
      syncCAN();
    } else if (tid === "cell-pop") {
      syncCellPopup();
    }
  });
  document.body.addEventListener("htmx:afterSettle", function () {
    var el = document.getElementById("can-live");
    if (el && el.getAttribute("data-can-total") !== null && !canES) syncCAN();
    if (!el && canES) { canES.close(); canES = null; }
  });
  window.addEventListener("beforeunload", function () {
    if (telES) telES.close();
    if (canES) canES.close();
    closeCellSSE();
  });

  reindex();
  syncTelemetry();
  syncCAN();
})();
`

// Watches the dashboard server via SSE / HTMX transport errors. No timer runs
// while healthy; once a stream or request errors, probes /api/health to show
// #conn-lost and reloads as soon as the server comes back.
const connWatchJS = `
(function () {
  var PROBE_MS = 1000, RETRY_MS = 600, TIMEOUT_MS = 1500, FAILS_TO_LOST = 2;
  var fails = 0, lost = false, timer = null, inflight = false;
  function overlay() { return document.getElementById("conn-lost"); }
  function setStatus(text) {
    var el = document.getElementById("conn-lost-status");
    if (el) el.textContent = text;
  }
  function markLost() {
    if (lost) return;
    lost = true;
    document.body.classList.add("dash-lost");
    var o = overlay();
    if (o) o.hidden = false;
    setStatus("Waiting for the dashboard server…");
  }
  function schedule(ms) {
    clearTimeout(timer);
    timer = setTimeout(probe, ms);
  }
  function probe() {
    if (inflight) return;
    inflight = true;
    var ctl = new AbortController();
    var to = setTimeout(function () { ctl.abort(); }, TIMEOUT_MS);
    fetch("/api/health", { cache: "no-store", signal: ctl.signal })
      .then(function (r) {
        if (!r.ok) throw new Error("status " + r.status);
        fails = 0;
        if (lost) {
          setStatus("Dashboard is back. Reloading…");
          location.reload();
        }
      })
      .catch(function () {
        fails++;
        if (fails >= FAILS_TO_LOST) markLost();
        schedule(lost ? PROBE_MS : RETRY_MS);
      })
      .then(function () {
        clearTimeout(to);
        inflight = false;
      });
  }
  function checkSoon() {
    if (!lost) schedule(0);
  }
  window.__dashCheckConn = checkSoon;
  document.body.addEventListener("htmx:sendError", checkSoon);
  document.body.addEventListener("htmx:beforeRequest", function (e) {
    if (lost) e.preventDefault();
  });
  window.addEventListener("offline", checkSoon);
  window.addEventListener("pageshow", function (e) {
    if (e.persisted) schedule(0);
  });
})();
`

func pageShell(title, active, theme string, snap state.Snapshot, view Node) Node {
	dark := theme != "light"
	themeLabel := "Switch to light mode"
	if !dark {
		themeLabel = "Switch to dark mode"
	}
	faultNode := FaultBanner(snap)
	return HTML(
		Lang("en"),
		Attr("data-theme", theme),
		Head(
			Meta(Charset("utf-8")),
			Meta(Name("viewport"), Content("width=device-width, initial-scale=1, maximum-scale=1, user-scalable=no")),
			TitleEl(Text("IH-53 · "+title)),
			StyleEl(Type("text/css"), Raw(css)),
			Script(Src("/static/htmx.min.js"), Defer()),
		),
		Body(
			If(faultNode != nil, Class("has-fault")),
			Header(Class("top"),
				Attr("data-live-seq", fmt.Sprintf("%d", snap.Seq)),
				Div(Class("top-left"),
					H1(Class("brand"), Text("IH-53 EV")),
					Div(ID("topbar-status"),
						TopbarStatus(snap),
					),
				),
				Div(ID("topbar-faults"), Class("top-center"),
					faultNode,
				),
				Div(Class("top-right"),
					NavTabs(active, false),
					Form(Method("post"), Action("/api/desktop"), Class("desktop-form"),
						Input(Type("hidden"), Name("confirm"), Value("yes")),
						Button(Type("submit"), Class("btn-ghost"), Text("Desktop"),
							Attr("onclick", "return confirm('Show the desktop? Open IH-53 EV Dashboard from the menu to return.');"),
						),
					),
					Button(
						Type("button"),
						ID("theme-toggle"),
						Class("theme-btn"),
						Title(themeLabel),
						Attr("aria-label", themeLabel),
						Attr("hx-post", "/api/theme"),
						Attr("hx-swap", "none"),
						ThemeIconSVG(dark),
					),
				),
			),
			Main(ID("app-view"), Class("app-view"), view),
			Div(ID("cell-pop"), Class("cell-pop"), Attr("hidden", "hidden")),
			Div(ID("conn-lost"), Class("conn-lost"), Attr("hidden", "hidden"), Attr("role", "alert"),
				Div(Class("conn-lost-card"),
					Div(Class("conn-lost-brand"), Text("IH-53 EV")),
					H2(Class("conn-lost-title"), Text("Lost connection")),
					P(Class("conn-lost-text"), Text("The dashboard server is not responding.")),
					P(ID("conn-lost-status"), Class("conn-lost-status"), Text("Waiting for the dashboard server…")),
				),
			),
			Script(Raw(cellPopupGlueJS)),
			Script(Raw(connWatchJS)),
			Script(Raw(dashLiveJS)),
		),
	)
}
