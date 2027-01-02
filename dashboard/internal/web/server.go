package web

import (
	"bytes"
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
	CANMap       *canmap.File
	app          *fiber.App
	hub          *hub
	schematicPDF string
	done         chan struct{}
	closeOnce    sync.Once
}

func New(vs *state.VehicleState, cm *canmap.File) *Server {
	s := &Server{
		State:        vs,
		CANMap:       cm,
		hub:          newHub(),
		schematicPDF: findSchematicPDF(),
		done:         make(chan struct{}),
	}
	app := fiber.New(fiber.Config{
		DisableStartupMessage: false,
		AppName:               "IH-53 EV Dashboard",
	})

	app.Get("/", s.handleDashPage)
	app.Get("/can", s.handleCANPage)
	app.Get("/schematic", s.handleSchematicPage)

	app.Get("/sse/dash", s.handleSSE("dash"))
	app.Get("/sse/can", s.handleSSE("can"))
	app.Get("/sse/schematic", s.handleSSE("schematic"))

	app.Get("/partials/cell/:id", s.handleCellPopupPartial)
	app.Get("/partials/can", s.handleCANPartial)

	app.Post("/api/theme", s.handleThemeToggle)
	app.Post("/api/desktop", s.handleDesktop)
	app.Get("/api/health", s.handleHealth)
	app.Get("/static/htmx.min.js", s.handleHTMX)
	app.Get("/static/sse.js", s.handleSSEJS)
	app.Get("/schematic.pdf", s.handleSchematicPDF)

	s.app = app
	go s.uiLoop()
	return s
}

func (s *Server) Listen(addr string) error {
	return s.app.Listen(addr)
}

func (s *Server) Shutdown() error {
	s.closeOnce.Do(func() { close(s.done) })
	return s.app.Shutdown()
}

func (s *Server) currentView() View {
	frames, total, hz := s.State.CANDump()
	return buildView(s.State.Snapshot(), frames, total, hz, s.CANMap)
}

func render(c *fiber.Ctx, nodes ...Node) error {
	c.Set("Content-Type", "text/html; charset=utf-8")
	var buf bytes.Buffer
	for _, n := range nodes {
		if n == nil {
			continue
		}
		if err := n.Render(&buf); err != nil {
			return err
		}
	}
	return c.Send(buf.Bytes())
}

func currentTheme(c *fiber.Ctx) string {
	if c.Cookies("theme") == "light" {
		return "light"
	}
	return "dark"
}

func (s *Server) handleDashPage(c *fiber.Ctx) error {
	v := s.currentView()
	return render(c, pageShell("Dash", "dash", currentTheme(c), v, dashView(v)))
}

func (s *Server) handleCANPage(c *fiber.Ctx) error {
	frames, total, hz := s.State.CANDump()
	v := s.currentView()
	return render(c, pageShell("CAN", "can", currentTheme(c), v, CANDump(frames, total, hz, true, s.CANMap)))
}

func (s *Server) handleSchematicPage(c *fiber.Ctx) error {
	return render(c, pageShell("Schematic", "schematic", currentTheme(c), s.currentView(), SchematicView(s.schematicPDF != "")))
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

func (s *Server) handleSSEJS(c *fiber.Ctx) error {
	c.Set("Content-Type", "application/javascript")
	return c.SendString(sseJS)
}

const dashClientJS = `
(function () {
  var PROBE_MS = 1000, RETRY_MS = 600, TIMEOUT_MS = 1500, FAILS_TO_LOST = 2;
  var fails = 0, lost = false, probeTimer = null, inflight = false;

  function setConnStatus(text) {
    var el = document.getElementById("conn-lost-status");
    if (el) el.textContent = text;
  }
  function markLost() {
    if (lost) return;
    lost = true;
    document.body.classList.add("dash-lost");
    var o = document.getElementById("conn-lost");
    if (o) o.hidden = false;
    setConnStatus("Waiting for the dashboard server…");
  }
  function scheduleProbe(ms) {
    clearTimeout(probeTimer);
    probeTimer = setTimeout(probeHealth, ms);
  }
  function probeHealth() {
    if (inflight) return;
    inflight = true;
    var ctl = new AbortController();
    var to = setTimeout(function () { ctl.abort(); }, TIMEOUT_MS);
    fetch("/api/health", { cache: "no-store", signal: ctl.signal })
      .then(function (r) {
        if (!r.ok) throw new Error("status " + r.status);
        fails = 0;
        if (lost) {
          setConnStatus("Dashboard is back. Reloading…");
          location.reload();
        }
      })
      .catch(function () {
        fails++;
        if (fails >= FAILS_TO_LOST) markLost();
        scheduleProbe(lost ? PROBE_MS : RETRY_MS);
      })
      .then(function () {
        clearTimeout(to);
        inflight = false;
      });
  }
  function checkConn() {
    if (!lost) scheduleProbe(0);
  }

  var anchorRect = null;
  function closePop() {
    anchorRect = null;
    var p = document.getElementById("cell-pop");
    if (!p) return;
    p.hidden = true;
    p.innerHTML = "";
  }
  function placePop(r) {
    var p = document.getElementById("cell-pop");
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
    if (cell) {
      anchorRect = cell.getBoundingClientRect();
      htmx.ajax("GET", "/partials/cell/" + cell.getAttribute("data-id"), { target: "#cell-pop", swap: "innerHTML" });
      return;
    }
    closePop();
  });
  document.addEventListener("keydown", function (e) {
    if (e.key === "Escape") closePop();
  });
  document.body.addEventListener("htmx:afterSwap", function (e) {
    var tid = e.detail.target ? e.detail.target.id : "";
    if (tid === "cell-pop" && anchorRect) placePop(anchorRect);
    var faults = document.getElementById("topbar-faults");
    document.body.classList.toggle("has-fault", !!(faults && faults.querySelector(".fault-banner")));
  });
  document.body.addEventListener("htmx:sseError", checkConn);
  document.body.addEventListener("htmx:sendError", checkConn);
  window.addEventListener("offline", checkConn);
  window.addEventListener("pageshow", function (e) {
    if (e.persisted) scheduleProbe(0);
  });
})();
`

func pageShell(title, active, theme string, v View, view Node) Node {
	dark := theme != "light"
	themeLabel := "Switch to light mode"
	if !dark {
		themeLabel = "Switch to dark mode"
	}
	ssePath := "/sse/" + active
	return HTML(
		Lang("en"),
		Attr("data-theme", theme),
		Head(
			Meta(Charset("utf-8")),
			Meta(Name("viewport"), Content("width=device-width, initial-scale=1, maximum-scale=1, user-scalable=no")),
			TitleEl(Text("IH-53 · "+title)),
			StyleEl(Type("text/css"), Raw(css)),
			Script(Src("/static/htmx.min.js")),
			Script(Src("/static/sse.js")),
		),
		Body(
			Attr("hx-ext", "sse"),
			Attr("sse-connect", ssePath),
			If(v.fault != "", Class("has-fault")),
			Header(Class("top"),
				Div(Class("top-left"),
					H1(Class("brand"), Text("IH-53 EV")),
					Div(ID("topbar-status"),
						topbarStatus(v.topbar),
					),
				),
				Div(ID("topbar-faults"), Class("top-center"),
					Attr("sse-swap", "faults"),
					FaultBannerText(v.fault),
				),
				Div(Class("top-right"),
					NavTabs(active),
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
			Script(Raw(dashClientJS)),
		),
	)
}
