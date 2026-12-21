package web

import (
	"bufio"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	. "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/orion"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

type Server struct {
	State *state.VehicleState
	Orion *orion.Clearer
	app   *fiber.App
}

func New(vs *state.VehicleState, oc *orion.Clearer) *Server {
	s := &Server{State: vs, Orion: oc}
	app := fiber.New(fiber.Config{
		DisableStartupMessage: false,
		AppName:               "IH-53 EV Dashboard",
	})
	app.Use(logger.New(logger.Config{
		Format: "${time} ${status} ${method} ${path} ${latency}\n",
	}))
	app.Get("/", s.handleDrive)
	app.Get("/charge", s.handleCharge)
	app.Get("/detail", s.handleDetail)
	app.Get("/can", s.handleCAN)
	app.Get("/partials/banner", s.handleBanner)
	app.Get("/partials/gauges", s.handleGauges)
	app.Get("/partials/charge", s.handleChargePartial)
	app.Get("/partials/detail", s.handleDetailPartial)
	app.Get("/partials/can", s.handleCANPartial)
	app.Get("/events", s.handleSSE)
	app.Post("/api/clear-faults", s.handleClearFaults)
	app.Post("/api/desktop", s.handleDesktop)
	app.Get("/static/htmx.min.js", s.handleHTMX)
	s.app = app
	return s
}

func (s *Server) Listen(addr string) error {
	return s.app.Listen(addr)
}

func (s *Server) Shutdown() error {
	return s.app.Shutdown()
}

func render(c *fiber.Ctx, n Node) error {
	c.Set("Content-Type", "text/html; charset=utf-8")
	var b []byte
	w := &byteWriter{}
	if err := n.Render(w); err != nil {
		return err
	}
	b = w.b
	return c.Send(b)
}

type byteWriter struct{ b []byte }

func (w *byteWriter) Write(p []byte) (int, error) {
	w.b = append(w.b, p...)
	return len(p), nil
}

func (s *Server) handleDrive(c *fiber.Ctx) error {
	return render(c, pageShell("Drive", "drive",
		Div(ID("banner"), Attr("hx-get", "/partials/banner"), Attr("hx-trigger", "load, every 400ms, sse:tick from:#sse"),
			Banner(s.State.Snapshot()),
		),
		Div(ID("gauges"), Attr("hx-get", "/partials/gauges"), Attr("hx-trigger", "load, every 400ms, sse:tick from:#sse"),
			DriveGauges(s.State.Snapshot()),
		),
	))
}

func (s *Server) handleCharge(c *fiber.Ctx) error {
	return render(c, pageShell("Charge", "charge",
		Div(ID("banner"), Attr("hx-get", "/partials/banner"), Attr("hx-trigger", "load, every 400ms"),
			Banner(s.State.Snapshot()),
		),
		Div(ID("gauges"), Attr("hx-get", "/partials/charge"), Attr("hx-trigger", "load, every 400ms"),
			ChargePanel(s.State.Snapshot()),
		),
	))
}

func (s *Server) handleDetail(c *fiber.Ctx) error {
	return render(c, pageShell("Detail", "detail",
		Div(ID("banner"), Attr("hx-get", "/partials/banner"), Attr("hx-trigger", "load, every 400ms"),
			Banner(s.State.Snapshot()),
		),
		Div(ID("gauges"), Attr("hx-get", "/partials/detail"), Attr("hx-trigger", "load, every 500ms"),
			DetailPanel(s.State.Snapshot()),
		),
		cellPopup(),
	))
}

func (s *Server) handleBanner(c *fiber.Ctx) error {
	return render(c, Banner(s.State.Snapshot()))
}
func (s *Server) handleGauges(c *fiber.Ctx) error {
	return render(c, DriveGauges(s.State.Snapshot()))
}
func (s *Server) handleChargePartial(c *fiber.Ctx) error {
	return render(c, ChargePanel(s.State.Snapshot()))
}
func (s *Server) handleDetailPartial(c *fiber.Ctx) error {
	return render(c, DetailPanel(s.State.Snapshot()))
}

func (s *Server) handleCAN(c *fiber.Ctx) error {
	frames, total, hz := s.State.CANDump()
	return render(c, pageShell("CAN", "can",
		CANDump(frames, total, hz, true),
	))
}

func (s *Server) handleCANPartial(c *fiber.Ctx) error {
	frames, total, hz := s.State.CANDump()
	return render(c, CANDump(frames, total, hz, c.Query("live") != "0"))
}

func (s *Server) handleClearFaults(c *fiber.Ctx) error {
	confirm := c.FormValue("confirm")
	if confirm != "yes" {
		return c.Status(http.StatusBadRequest).SendString("confirm=yes required")
	}
	if s.Orion != nil {
		s.Orion.RequestClearFaults()
	}
	return c.Redirect("/detail", http.StatusSeeOther)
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

var sseClientsMu sync.Mutex
var sseClients = map[chan struct{}]struct{}{}

func (s *Server) handleSSE(c *fiber.Ctx) error {
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")

	ch := make(chan struct{}, 1)
	sseClientsMu.Lock()
	sseClients[ch] = struct{}{}
	sseClientsMu.Unlock()
	defer func() {
		sseClientsMu.Lock()
		delete(sseClients, ch)
		sseClientsMu.Unlock()
	}()

	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		ticker := time.NewTicker(400 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				_, _ = fmt.Fprintf(w, "event: tick\ndata: 1\n\n")
				if err := w.Flush(); err != nil {
					return
				}
			case <-ch:
				return
			}
		}
	})
	return nil
}

func (s *Server) handleHTMX(c *fiber.Ctx) error {
	c.Set("Content-Type", "application/javascript")
	return c.SendString(htmxMinJS)
}

func cellPopup() Node {
	return Div(ID("cell-pop"), Class("cell-pop"), Attr("hidden", "hidden"),
		Div(Class("cell-pop-card"),
			Button(Type("button"), Class("cell-pop-x"), Attr("data-close", "1"), Attr("aria-label", "Close"), Text("×")),
			Div(Class("label"), ID("cell-pop-title"), Text("Cell")),
			Div(Class("big"), ID("cell-pop-v"), Text("—")),
			Div(Class("line"), ID("cell-pop-ocv"), Text("Open: —")),
			Div(Class("line"), ID("cell-pop-sag"), Text("Sag: —")),
			Div(Class("line"), ID("cell-pop-ir"), Text("IR: —")),
			Div(Class("line"), ID("cell-pop-bal"), Text("Balance: —")),
		),
	)
}

const cellPopupJS = `
(function () {
  var selected = null;
  function pop() { return document.getElementById("cell-pop"); }
  function setText(id, text) {
    var el = document.getElementById(id);
    if (el) el.textContent = text;
  }
  function fill(el) {
    if (!el) return;
    var id = el.getAttribute("data-id");
    var mod = el.getAttribute("data-mod");
    var tap = el.getAttribute("data-tap");
    setText("cell-pop-title", "Cell " + id + "  ·  M" + mod + " tap " + tap);
    if (el.getAttribute("data-stale") === "1") {
      setText("cell-pop-v", "NO DATA");
      setText("cell-pop-ocv", "Open: —");
      setText("cell-pop-sag", "Sag: —");
      setText("cell-pop-ir", "IR: —");
      setText("cell-pop-bal", "Balance: —");
      return;
    }
    var v = parseFloat(el.getAttribute("data-v"));
    var ocv = parseFloat(el.getAttribute("data-ocv"));
    var ir = parseFloat(el.getAttribute("data-ir"));
    var bal = el.getAttribute("data-bal") === "1";
    setText("cell-pop-v", v.toFixed(3) + " V");
    setText("cell-pop-ocv", "Open: " + ocv.toFixed(3) + " V");
    setText("cell-pop-sag", "Sag: " + ((ocv - v) * 1000).toFixed(1) + " mV");
    setText("cell-pop-ir", "IR: " + ir.toFixed(2) + " mΩ");
    setText("cell-pop-bal", "Balance: " + (bal ? "YES" : "no"));
  }
  function place(el) {
    var p = pop();
    if (!p || !el) return;
    var r = el.getBoundingClientRect();
    p.hidden = false;
    var w = p.offsetWidth;
    var h = p.offsetHeight;
    var left = r.right + 8;
    var top = r.top;
    if (left + w > window.innerWidth - 8) left = r.left - w - 8;
    if (left < 8) left = 8;
    if (top + h > window.innerHeight - 8) top = window.innerHeight - h - 8;
    if (top < 8) top = 8;
    p.style.left = left + "px";
    p.style.top = top + "px";
  }
  function openCell(el) {
    selected = el.getAttribute("data-id");
    fill(el);
    place(el);
  }
  function closePop() {
    selected = null;
    var p = pop();
    if (p) p.hidden = true;
  }
  document.addEventListener("click", function (e) {
    if (e.target.closest("#cell-pop [data-close]")) {
      closePop();
      return;
    }
    if (e.target.closest("#cell-pop")) return;
    var cell = e.target.closest(".cell[data-id]");
    if (cell) {
      openCell(cell);
      return;
    }
    closePop();
  });
  document.addEventListener("keydown", function (e) {
    if (e.key === "Escape") closePop();
  });
  document.body.addEventListener("htmx:afterSwap", function () {
    if (selected == null) return;
    var el = document.querySelector('.cell[data-id="' + selected + '"]');
    if (el) fill(el);
  });
})();
`

func pageShell(title, active string, body ...Node) Node {
	nav := func(href, label, key string) Node {
		cls := "nav"
		if key == active {
			cls = "nav active"
		}
		return A(Href(href), Class(cls), Text(label))
	}
	return HTML(
		Lang("en"),
		Head(
			Meta(Charset("utf-8")),
			Meta(Name("viewport"), Content("width=device-width, initial-scale=1, maximum-scale=1, user-scalable=no")),
			TitleEl(Text("IH-53 · "+title)),
			StyleEl(Type("text/css"), Raw(css)),
			Script(Src("/static/htmx.min.js"), Defer()),
			Script(Raw(cellPopupJS)),
		),
		Body(
			Div(ID("sse"), Attr("hx-ext", "sse"), Attr("sse-connect", "/events"), Style("display:none")),
			Header(
				Class("top"),
				H1(Text("IH-53 EV")),
				Nav(
					nav("/", "Drive", "drive"),
					nav("/charge", "Charge", "charge"),
					nav("/detail", "Detail", "detail"),
					nav("/can", "CAN", "can"),
					Form(Method("post"), Action("/api/desktop"), Class("desktop-form"),
						Input(Type("hidden"), Name("confirm"), Value("yes")),
						Button(Type("submit"), Class("nav desktop"), Text("Desktop"),
							Attr("onclick", "return confirm('Show the desktop? Open IH-53 EV Dashboard from the menu to return.');"),
						),
					),
				),
			),
			Main(Class("content"), Group(body)),
		),
	)
}
