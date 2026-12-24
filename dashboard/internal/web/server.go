package web

import (
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	. "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

type Server struct {
	State        *state.VehicleState
	app          *fiber.App
	schematicPDF string
}

func New(vs *state.VehicleState) *Server {
	s := &Server{State: vs, schematicPDF: findSchematicPDF()}
	app := fiber.New(fiber.Config{
		DisableStartupMessage: false,
		AppName:               "IH-53 EV Dashboard",
	})
	app.Use(logger.New(logger.Config{
		Format: "${time} ${status} ${method} ${path} ${latency}\n",
	}))

	// Full-page SPA shell routes
	app.Get("/", s.handleDashPage)
	app.Get("/can", s.handleCANPage)
	app.Get("/schematic", s.handleSchematicPage)

	// HTMX SPA view swaps (swaps #app-view + OOB #nav-tabs)
	app.Get("/views/dash", s.handleDashView)
	app.Get("/views/can", s.handleCANView)
	app.Get("/views/schematic", s.handleSchematicView)

	// Targeted HTMX polling partials
	app.Get("/partials/topbar", s.handleTopbar)
	app.Get("/partials/clock", s.handleClock)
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
	app.Post("/api/pack-open", s.handlePackOpen)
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

func currentPackOpen(c *fiber.Ctx) bool {
	return c.Cookies("pack_open") == "1"
}

func (s *Server) handleDashPage(c *fiber.Ctx) error {
	snap := s.State.Snapshot()
	return render(c, pageShell("Dash", "dash", currentTheme(c), snap, DashView(snap, currentPackOpen(c))))
}

func (s *Server) handleCANPage(c *fiber.Ctx) error {
	snap := s.State.Snapshot()
	frames, total, hz := s.State.CANDump()
	return render(c, pageShell("CAN", "can", currentTheme(c), snap, CANDump(frames, total, hz, true)))
}

func (s *Server) handleDashView(c *fiber.Ctx) error {
	snap := s.State.Snapshot()
	return render(c, NavTabs("dash", true), DashView(snap, currentPackOpen(c)))
}

func (s *Server) handleCANView(c *fiber.Ctx) error {
	frames, total, hz := s.State.CANDump()
	return render(c, NavTabs("can", true), CANDump(frames, total, hz, true))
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
func (s *Server) handleClock(c *fiber.Ctx) error  { return render(c, NavClock(time.Now())) }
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
	return render(c, CANDump(frames, total, hz, c.Query("live") != "0"))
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

func (s *Server) handlePackOpen(c *fiber.Ctx) error {
	val := "0"
	if c.FormValue("open") == "1" {
		val = "1"
	}
	c.Cookie(&fiber.Cookie{
		Name:   "pack_open",
		Value:  val,
		Path:   "/",
		MaxAge: 365 * 24 * 3600,
	})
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
    var p = pop();
    if (p) { p.hidden = true; p.innerHTML = ""; }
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

// Watches the dashboard server. When it stops answering, the page is covered by
// #conn-lost and animations stop. The page keeps probing and reloads once the server is back.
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
          return;
        }
        schedule(PROBE_MS);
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
  document.body.addEventListener("htmx:sendError", function () {
    if (!lost) schedule(0);
  });
  document.body.addEventListener("htmx:beforeRequest", function (e) {
    if (lost) e.preventDefault();
  });
  window.addEventListener("pageshow", function (e) {
    if (e.persisted) schedule(0);
  });
  schedule(PROBE_MS);
})();
`

func pageShell(title, active, theme string, snap state.Snapshot, view Node) Node {
	dark := theme != "light"
	themeLabel := "Switch to light mode"
	if !dark {
		themeLabel = "Switch to dark mode"
	}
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
			Header(Class("top"),
				Div(Class("top-left"),
					Div(Class("brand-block"),
						H1(Class("brand"), Text("IH-53 EV")),
						Div(ID("nav-clock"),
							Attr("hx-get", "/partials/clock"),
							Attr("hx-trigger", "every 1s"),
							NavClock(time.Now()),
						),
					),
					Div(ID("topbar-status"),
						Attr("hx-get", "/partials/topbar"),
						Attr("hx-trigger", "every 500ms"),
						TopbarStatus(snap),
					),
				),
				Div(ID("topbar-faults"), Class("top-center"),
					Attr("hx-get", "/partials/fault-banner"),
					Attr("hx-trigger", "every 500ms"),
					FaultBanner(snap),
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
		),
	)
}
