package web

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

type sseFrame struct {
	Event string
	Data  string
}

func startTestServer(t *testing.T, vs *state.VehicleState) (*Server, string) {
	t.Helper()
	srv := New(vs)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.app.Listener(ln)
	}()
	t.Cleanup(func() {
		_ = srv.Shutdown()
		<-errCh
	})
	return srv, "http://" + ln.Addr().String()
}

func openSSE(t *testing.T, url string) (<-chan sseFrame, func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		cancel()
		t.Fatalf("new req %s: %v", url, err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		cancel()
		t.Fatalf("GET %s: %v", url, err)
	}
	if resp.StatusCode != http.StatusOK {
		cancel()
		resp.Body.Close()
		t.Fatalf("GET %s status=%d", url, resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		cancel()
		resp.Body.Close()
		t.Fatalf("GET %s Content-Type=%q want text/event-stream", url, ct)
	}

	frames := make(chan sseFrame, 64)
	go func() {
		defer close(frames)
		defer resp.Body.Close()
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		var cur sseFrame
		var dataLines []string
		hasData := false
		for sc.Scan() {
			line := sc.Text()
			if line == "" {
				if cur.Event != "" || hasData {
					cur.Data = strings.Join(dataLines, "\n")
					frames <- cur
				}
				cur = sseFrame{}
				dataLines = nil
				hasData = false
				continue
			}
			if strings.HasPrefix(line, ":") || strings.HasPrefix(line, "retry:") {
				continue
			}
			if v, ok := strings.CutPrefix(line, "event:"); ok {
				cur.Event = strings.TrimPrefix(v, " ")
			} else if v, ok := strings.CutPrefix(line, "data:"); ok {
				dataLines = append(dataLines, strings.TrimPrefix(v, " "))
				hasData = true
			}
		}
	}()
	return frames, cancel
}

func collectEvents(ch <-chan sseFrame, wait time.Duration) []sseFrame {
	var out []sseFrame
	timer := time.NewTimer(wait)
	defer timer.Stop()
	for {
		select {
		case f, ok := <-ch:
			if !ok {
				return out
			}
			out = append(out, f)
		case <-timer.C:
			return out
		}
	}
}

func drainEvents(ch <-chan sseFrame) {
	deadline := time.NewTimer(time.Second)
	defer deadline.Stop()
	idle := time.NewTimer(200 * time.Millisecond)
	defer idle.Stop()
	got := false
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
			got = true
			if !idle.Stop() {
				select {
				case <-idle.C:
				default:
				}
			}
			idle.Reset(200 * time.Millisecond)
		case <-idle.C:
			if got {
				return
			}
			idle.Reset(200 * time.Millisecond)
		case <-deadline.C:
			return
		}
	}
}

func eventMap(frames []sseFrame) map[string]string {
	out := map[string]string{}
	for _, f := range frames {
		out[f.Event] = f.Data
	}
	return out
}

func TestPagesUseHTMXSSE(t *testing.T) {
	vs := &state.VehicleState{}
	vs.Demo()
	srv := New(vs)
	defer srv.Shutdown()

	routes := []string{"/", "/can", "/schematic", "/partials/cell/0", "/partials/can?live=1", "/partials/can?live=0"}
	for _, r := range routes {
		req := httptest.NewRequest(http.MethodGet, r, nil)
		resp, err := srv.app.Test(req, -1)
		if err != nil {
			t.Fatalf("GET %s: %v", r, err)
		}
		body, _ := io.ReadAll(resp.Body)
		html := string(body)
		if strings.Contains(html, "hx-trigger=") {
			t.Errorf("GET %s still contains polling hx-trigger", r)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := srv.app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	html := string(body)
	for _, want := range []string{`sse-connect="/sse/dash"`, `sse-swap="top.pill"`, `sse-swap="soc.a"`, `sse-swap="rail"`, `sse-swap="cell.0"`} {
		if !strings.Contains(html, want) {
			t.Errorf("GET / missing %q", want)
		}
	}
}

func TestSSEDashSendsOnlyChangedFields(t *testing.T) {
	vs := &state.VehicleState{}
	vs.Demo()
	keepFresh := func() {
		now := time.Now()
		vs.UpdateOrion(func(o *state.OrionState) {
			o.SeenAt = now
			o.PackSeenAt = now
			o.J1772SeenAt = now
			o.FaultsSeenAt = now
			for i := range o.Cells {
				o.Cells[i].SeenAt = now
			}
		})
		vs.UpdateHyper(func(h *state.HyperState) { h.SeenAt = now })
		vs.UpdateGPS(func(g *state.GPSState) { g.SeenAt = now })
	}
	vs.UpdateOrion(func(o *state.OrionState) {
		o.PackA = 0
	})
	keepFresh()
	_, base := startTestServer(t, vs)

	dashCh, closeDash := openSSE(t, base+"/sse/dash")
	defer closeDash()
	drainEvents(dashCh)

	vs.UpdateOrion(func(o *state.OrionState) {
		o.PackA = -0.1
	})
	keepFresh()
	if got := collectEvents(dashCh, 700*time.Millisecond); len(got) != 0 {
		t.Fatalf("0.1 A idle noise should push 0 events, got %v", got)
	}

	vs.UpdateOrion(func(o *state.OrionState) {
		o.PackA = 55.0
	})
	keepFresh()
	got := eventMap(collectEvents(dashCh, 800*time.Millisecond))
	if got["soc.a"] != "55.0 A" {
		t.Fatalf("expected soc.a = 55.0 A, got %v", got)
	}
	if _, ok := got["rail"]; !ok {
		t.Fatalf("expected rail HTML update, got %v", got)
	}
	for _, unwanted := range []string{"drv.mph", "mot.invt", "pack.ah", "cell.0", "cell.0html"} {
		if _, ok := got[unwanted]; ok {
			t.Errorf("unexpected unchanged key %q in %v", unwanted, got)
		}
	}

	vs.UpdateOrion(func(o *state.OrionState) {
		o.Cells[5].VoltageV = 3.912
	})
	keepFresh()
	got = eventMap(collectEvents(dashCh, 800*time.Millisecond))
	if got["cell.5"] != "3.912" {
		t.Fatalf("expected cell.5=3.912, got %v", got)
	}
	if _, ok := got["cell.5html"]; ok {
		t.Fatalf("voltage-only change should text-swap cell.5, got %v", got)
	}
	if _, ok := got["cell.4"]; ok {
		t.Fatalf("unchanged cell.4 should not be sent: %v", got)
	}
	for name := range got {
		if strings.HasPrefix(name, "pop.") {
			t.Fatalf("dash SSE should not push popup fields, got %v", got)
		}
	}
}

func TestSSEFaultSetAndClear(t *testing.T) {
	vs := &state.VehicleState{}
	vs.Demo()
	_, base := startTestServer(t, vs)

	ch, closeSSE := openSSE(t, base+"/sse/schematic")
	defer closeSSE()
	drainEvents(ch)

	vs.UpdateOrion(func(o *state.OrionState) {
		o.RelayState |= state.RelayMIL
		o.DTCs = []string{"P0ACA · Charge Interlock Fault"}
		o.FaultsSeenAt = time.Now()
		o.SeenAt = time.Now()
		o.PackSeenAt = time.Now()
	})
	got := eventMap(collectEvents(ch, 800*time.Millisecond))
	if got["top.pill"] != "FAULT" && !strings.Contains(got["top.pillhtml"], "FAULT") {
		t.Fatalf("expected FAULT pill, got %v", got)
	}
	if !strings.Contains(got["faults"], "P0ACA · Charge Interlock Fault") {
		t.Fatalf("expected fault banner, got %v", got)
	}

	vs.UpdateOrion(func(o *state.OrionState) {
		o.RelayState &^= state.RelayMIL
		o.DTCs = nil
		o.FaultsSeenAt = time.Now()
		o.SeenAt = time.Now()
		o.PackSeenAt = time.Now()
	})
	got = eventMap(collectEvents(ch, 800*time.Millisecond))
	if got["top.pill"] != "READY" && !strings.Contains(got["top.pillhtml"], "READY") {
		t.Fatalf("expected READY pill, got %v", got)
	}
	if _, ok := got["faults"]; !ok {
		t.Fatalf("expected fault clear, got %v", got)
	}
}

func TestSSEStaleTransitionWithoutCAN(t *testing.T) {
	origOrion := state.OrionStale
	state.OrionStale = 80 * time.Millisecond
	t.Cleanup(func() { state.OrionStale = origOrion })

	vs := &state.VehicleState{}
	now := time.Now()
	vs.UpdateOrion(func(o *state.OrionState) {
		o.PackV = 120
		o.PackA = 5
		o.SOCPct = 70
		o.SeenAt = now
		o.PackSeenAt = now
	})
	_, base := startTestServer(t, vs)

	ch, closeSSE := openSSE(t, base+"/sse/schematic")
	defer closeSSE()

	got := eventMap(collectEvents(ch, 900*time.Millisecond))
	if got["top.pill"] != "BMS NO DATA" && !strings.Contains(got["top.pillhtml"], "BMS NO DATA") {
		t.Fatalf("expected BMS NO DATA push on stale transition, got %v", got)
	}
}

func TestSSECANStreamAndShutdown(t *testing.T) {
	vs := &state.VehicleState{}
	srv, base := startTestServer(t, vs)

	canCh, closeCAN := openSSE(t, base+"/sse/can")
	defer closeCAN()
	drainEvents(canCh)

	vs.RecordCAN(0x6B0, false, []byte{0, 10, 0x04, 0xB0, 0x90, 0x00, 0x63, 0})
	got := eventMap(collectEvents(canCh, 800*time.Millisecond))
	if !strings.Contains(got["can.sub"], "1 frames") {
		t.Fatalf("expected can status update, got %v", got)
	}
	if !strings.Contains(got["canbody"], "6B0") {
		t.Fatalf("expected can body with 6B0, got %v", got)
	}

	done := make(chan error, 1)
	go func() { done <- srv.Shutdown() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Shutdown: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Shutdown hung with open SSE connection")
	}
}

func TestUpdateTabNoEventsWhenUnchanged(t *testing.T) {
	vs := &state.VehicleState{}
	vs.Demo()
	frames, total, hz := vs.CANDump()
	v := buildView(vs.Snapshot(), frames, total, hz, nil)
	if ev := updateTab("dash", v, v); len(ev) != 0 {
		t.Fatalf("want no events, got %#v", ev)
	}
}
