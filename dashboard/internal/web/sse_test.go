package web

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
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

func TestNoPollingTriggersAndHasInPlaceBindings(t *testing.T) {
	vs := &state.VehicleState{}
	vs.Demo()
	srv := New(vs)

	routes := []string{
		"/", "/can", "/schematic",
		"/views/dash", "/views/can", "/views/schematic",
		"/partials/cell/0", "/partials/can?live=1", "/partials/can?live=0",
	}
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
		if strings.Contains(html, "hx-sse=") {
			t.Errorf("GET %s should not use HTML-swapping hx-sse", r)
		}
	}

	for _, tc := range []struct {
		route string
		want  []string
	}{
		{"/", []string{`data-live-view="dash"`, `data-t="top.pill"`, `data-t="soc.a"`, `data-a="rail.dis"`, `data-t="cell.0"`, `/events/telemetry`}},
		{"/can", []string{`data-can-total=`, `id="can-sub"`, `id="can-body"`}},
		{"/partials/cell/3", []string{`data-cell-id="3"`, `data-ct="v"`, `data-ct="ir"`}},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.route, nil)
		resp, err := srv.app.Test(req, -1)
		if err != nil {
			t.Fatalf("GET %s: %v", tc.route, err)
		}
		body, _ := io.ReadAll(resp.Body)
		html := string(body)
		for _, w := range tc.want {
			if !strings.Contains(html, w) {
				t.Errorf("GET %s missing %q", tc.route, w)
			}
		}
	}
}

func TestSSEDashJSONDiffsOnlyChangedFields(t *testing.T) {
	vs := &state.VehicleState{}
	vs.Demo()
	// Start at idle 0 A to verify zero-current noise deadband too.
	vs.UpdateOrion(func(o *state.OrionState) {
		o.PackA = 0
		o.SeenAt = time.Now()
		o.PackSeenAt = time.Now()
	})
	_, base := startTestServer(t, vs)

	seq := vs.Snapshot().Seq
	dashCh, closeDash := openSSE(t, fmt.Sprintf("%s/events/telemetry?view=dash&seq=%d", base, seq))
	defer closeDash()
	topCh, closeTop := openSSE(t, fmt.Sprintf("%s/events/telemetry?view=topbar&seq=%d", base, seq))
	defer closeTop()

	// Matching seq -> 0 initial events.
	if got := collectEvents(dashCh, 60*time.Millisecond); len(got) != 0 {
		t.Fatalf("expected 0 initial events with matching seq, got %v", got)
	}
	if got := collectEvents(topCh, 40*time.Millisecond); len(got) != 0 {
		t.Fatalf("expected 0 initial topbar events, got %v", got)
	}

	// 1-LSB idle current noise (0.0 -> -0.1 A) is deadbanded -> 0 pushes!
	vs.UpdateOrion(func(o *state.OrionState) {
		o.PackA = -0.1
		o.SeenAt = time.Now()
		o.PackSeenAt = time.Now()
	})
	if got := collectEvents(dashCh, 120*time.Millisecond); len(got) != 0 {
		t.Fatalf("0.1 A idle noise should push 0 events, got %v", got)
	}

	// Real current change (0 -> 55.0 A) pushes compact JSON diff with only changed keys.
	vs.UpdateOrion(func(o *state.OrionState) {
		o.PackA = 55.0
		o.SeenAt = time.Now()
		o.PackSeenAt = time.Now()
	})
	got := collectEvents(dashCh, 150*time.Millisecond)
	if len(got) == 0 {
		t.Fatal("expected JSON patch after PackA -> 55.0 A")
	}
	mergedT := map[string]string{}
	mergedA := map[string]map[string]string{}
	for _, f := range got {
		if f.Event != "p" {
			t.Fatalf("unexpected event name %q", f.Event)
		}
		var p telemetryPatch
		if err := json.Unmarshal([]byte(f.Data), &p); err != nil {
			t.Fatalf("invalid json patch %q: %v", f.Data, err)
		}
		for k, v := range p.T {
			mergedT[k] = v
		}
		for k, v := range p.A {
			mergedA[k] = v
		}
	}
	if mergedT["soc.a"] != "55.0 A" || mergedT["rail.amp"] != "55.0 A" {
		t.Fatalf("expected soc.a and rail.amp = 55.0 A, got T=%v", mergedT)
	}
	if _, ok := mergedA["rail.dis"]; !ok {
		t.Fatalf("expected rail.dis SVG attribute update, got A=%v", mergedA)
	}
	for _, unwanted := range []string{"drv.mph", "mot.invt", "pack.ah", "cell.0"} {
		if _, ok := mergedT[unwanted]; ok {
			t.Errorf("unexpected unchanged key %q in patch", unwanted)
		}
	}
	if topGot := collectEvents(topCh, 50*time.Millisecond); len(topGot) != 0 {
		t.Errorf("PackA change while driving should not push topbar, got %v", topGot)
	}

	// Single cell voltage change -> pushes ONLY cell.5 (and cell popup 5, not cell 12).
	cell5Ch, close5 := openSSE(t, fmt.Sprintf("%s/events/cell/5?seq=%d", base, vs.Snapshot().Seq))
	defer close5()
	cell12Ch, close12 := openSSE(t, fmt.Sprintf("%s/events/cell/12?seq=%d", base, vs.Snapshot().Seq))
	defer close12()
	_ = collectEvents(cell5Ch, 30*time.Millisecond)
	_ = collectEvents(cell12Ch, 30*time.Millisecond)

	vs.UpdateOrionCell(5, func(o *state.OrionState) {
		o.Cells[5].VoltageV = 3.912
		o.Cells[5].SeenAt = time.Now()
		o.SeenAt = time.Now()
	})
	cellEvs := collectEvents(dashCh, 150*time.Millisecond)
	if len(cellEvs) != 1 {
		t.Fatalf("expected 1 compact patch for cell 5 change, got %d: %v", len(cellEvs), cellEvs)
	}
	var cp telemetryPatch
	if err := json.Unmarshal([]byte(cellEvs[0].Data), &cp); err != nil {
		t.Fatal(err)
	}
	if cp.T["cell.5"] != "3.912" {
		t.Fatalf("expected cell.5=3.912, got %+v", cp)
	}
	if _, ok := cp.T["cell.4"]; ok {
		t.Fatalf("unchanged cell.4 should not be in patch: %+v", cp.T)
	}
	if cp.ReloadCells {
		t.Fatal("existing 30-cell grid should update in place without reloadCells")
	}

	c5Evs := collectEvents(cell5Ch, 120*time.Millisecond)
	if len(c5Evs) != 1 || c5Evs[0].Event != "c" || !strings.Contains(c5Evs[0].Data, `"v":"3.912 V"`) {
		t.Fatalf("cell 5 popup got %v want 3.912 V", c5Evs)
	}
	if c12Evs := collectEvents(cell12Ch, 60*time.Millisecond); len(c12Evs) != 0 {
		t.Fatalf("cell 12 popup should receive 0 events, got %v", c12Evs)
	}
	if topGot := collectEvents(topCh, 50*time.Millisecond); len(topGot) != 0 {
		t.Fatalf("cell 5 change should not wake topbar, got %v", topGot)
	}
}

func TestSSETopbarFaultSetAndClear(t *testing.T) {
	vs := &state.VehicleState{}
	vs.Demo()
	_, base := startTestServer(t, vs)

	topCh, closeTop := openSSE(t, fmt.Sprintf("%s/events/telemetry?view=topbar&seq=%d", base, vs.Snapshot().Seq))
	defer closeTop()
	_ = collectEvents(topCh, 30*time.Millisecond)

	vs.UpdateOrion(func(o *state.OrionState) {
		o.RelayState |= state.RelayMIL
		o.DTCs = []string{"P0ACA · Charge Interlock Fault"}
		o.FaultsSeenAt = time.Now()
		o.SeenAt = time.Now()
		o.PackSeenAt = time.Now()
	})
	evs := collectEvents(topCh, 120*time.Millisecond)
	if len(evs) != 1 {
		t.Fatalf("expected 1 fault patch, got %v", evs)
	}
	var p telemetryPatch
	if err := json.Unmarshal([]byte(evs[0].Data), &p); err != nil {
		t.Fatal(err)
	}
	if p.T["top.pill"] != "FAULT" || p.Fault == nil || !strings.Contains(*p.Fault, "P0ACA · Charge Interlock Fault") {
		t.Fatalf("unexpected fault patch: %+v", p)
	}

	vs.UpdateOrion(func(o *state.OrionState) {
		o.RelayState &^= state.RelayMIL
		o.DTCs = nil
		o.FaultsSeenAt = time.Now()
		o.SeenAt = time.Now()
		o.PackSeenAt = time.Now()
	})
	evs = collectEvents(topCh, 120*time.Millisecond)
	if len(evs) != 1 {
		t.Fatalf("expected 1 fault-clear patch, got %v", evs)
	}
	p = telemetryPatch{}
	if err := json.Unmarshal([]byte(evs[0].Data), &p); err != nil {
		t.Fatal(err)
	}
	if p.T["top.pill"] != "READY" || p.Fault == nil || *p.Fault != "" {
		t.Fatalf("unexpected fault-clear patch: %+v", p)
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

	topCh, closeTop := openSSE(t, fmt.Sprintf("%s/events/telemetry?view=topbar&seq=%d", base, vs.Snapshot().Seq))
	defer closeTop()

	evs := collectEvents(topCh, 250*time.Millisecond)
	found := false
	for _, f := range evs {
		var p telemetryPatch
		if json.Unmarshal([]byte(f.Data), &p) == nil && p.T["top.pill"] == "BMS NO DATA" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected BMS NO DATA push on stale transition, got %v", evs)
	}
}

func TestSSECANStreamAndShutdown(t *testing.T) {
	vs := &state.VehicleState{}
	srv, base := startTestServer(t, vs)

	canCh, closeCAN := openSSE(t, fmt.Sprintf("%s/events/can?total=0", base))
	defer closeCAN()
	_ = collectEvents(canCh, 30*time.Millisecond)

	vs.RecordCAN(0x6B0, false, []byte{0, 10, 0x04, 0xB0, 0x90, 0x00, 0x63, 0})
	evs := collectEvents(canCh, 120*time.Millisecond)
	if len(evs) != 1 || evs[0].Event != "can" {
		t.Fatalf("expected 1 can JSON event, got %v", evs)
	}
	var cp canEventPayload
	if err := json.Unmarshal([]byte(evs[0].Data), &cp); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cp.Sub, "1 frames") || len(cp.Rows) != 1 || !strings.Contains(cp.Rows[0][0], "6B0") {
		t.Fatalf("unexpected can payload: %+v", cp)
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
