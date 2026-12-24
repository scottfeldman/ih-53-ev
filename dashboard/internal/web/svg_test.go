package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

func TestDiagnoseJ1772States(t *testing.T) {
	now := time.Now()
	base := func(plug uint8) state.Snapshot {
		return state.Snapshot{
			Orion: state.OrionState{
				PackV:          118.4,
				PackA:          -18.0,
				CCL:            30,
				RelayState:     0x00A7, // DIS + CHG + SAFE + AlwaysOn + IsCharging
				J1772PlugState: plug,
				J1772ACLimitA:  32,
				J1772ACPowerW:  7680,
				J1772ACV:       240,
				SeenAt:         now,
				PackSeenAt:     now,
				J1772SeenAt:    now,
			},
			Charger: state.ChargerState{
				OutputV:     119.0,
				OutputA:     18.0,
				Charging:    true,
				BatteryConn: true,
				SeenAt:      now,
			},
		}
	}

	d4 := diagnoseJ1772(base(4))
	if d4.BadgeTone != stActive || !strings.Contains(d4.Callout, "connected & charging") {
		t.Fatalf("state 4 got %+v", d4)
	}
	for i, st := range d4.Stages {
		if st.Status != stActive {
			t.Errorf("state 4 stage %d (%s) = %s, want active", i, st.Name, st.Status)
		}
	}

	d0 := diagnoseJ1772(base(0))
	if d0.BadgeTone != stFault || d0.Stages[0].Status != stFault || !strings.Contains(d0.Callout, "Proximity/Pilot") {
		t.Fatalf("state 0 got %+v", d0)
	}

	d2 := diagnoseJ1772(base(2))
	if d2.BadgeTone != stWarn || d2.Stages[0].Status != stWarn || !strings.Contains(d2.Callout, "release") {
		t.Fatalf("state 2 got %+v", d2)
	}

	s3 := base(3)
	s3.Orion.CCL = 0
	d3 := diagnoseJ1772(s3)
	if d3.BadgeTone != stWarn || d3.Stages[1].Status != stWarn || !strings.Contains(d3.Callout, "CCL is 0 A") {
		t.Fatalf("state 3 got %+v", d3)
	}

	// Charger fault during State 4 calls out exact TSM2500 error.
	s4f := base(4)
	s4f.Charger.InputVoltageErr = true
	d4f := diagnoseJ1772(s4f)
	if d4f.CalloutTone != stFault || d4f.Stages[3].Status != stFault || !strings.Contains(d4f.Callout, "AC input voltage") {
		t.Fatalf("state 4 charger fault got %+v", d4f)
	}
}

func TestSPAPagesAndPartials(t *testing.T) {
	vs := &state.VehicleState{}
	vs.Demo()
	srv := New(vs)

	routes := []string{
		"/", "/can", "/schematic", "/views/dash", "/views/can", "/views/schematic", "/schematic.pdf",
		"/partials/topbar", "/partials/clock", "/partials/power-rail", "/partials/drive", "/partials/soc",
		"/partials/charge-sum", "/partials/charge-flow",
		"/partials/motor-sum", "/partials/motor-detail",
		"/partials/relays-sum", "/partials/relays-detail",
		"/partials/bms-sum", "/partials/bms-detail",
		"/partials/fault-banner",
		"/partials/pack-sum", "/partials/pack-detail",
		"/partials/energy", "/partials/cells", "/partials/cell/0", "/partials/can",
	}
	for _, r := range routes {
		req := httptest.NewRequest(http.MethodGet, r, nil)
		resp, err := srv.app.Test(req, -1)
		if err != nil {
			t.Fatalf("GET %s: %v", r, err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Errorf("GET %s status=%d", r, resp.StatusCode)
		}
	}

	req := httptest.NewRequest(http.MethodPost, "/api/theme", nil)
	resp, err := srv.app.Test(req, -1)
	if err != nil {
		t.Fatalf("POST /api/theme: %v", err)
	}
	if resp.StatusCode != http.StatusNoContent || resp.Header.Get("HX-Refresh") != "true" {
		t.Fatalf("POST /api/theme status=%d hx-refresh=%q", resp.StatusCode, resp.Header.Get("HX-Refresh"))
	}

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err = srv.app.Test(req, -1)
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	html := string(body)
	if !strings.Contains(html, `id="pack-panel"`) {
		t.Fatal("missing pack-panel")
	}
	if !strings.Contains(html, `id="conn-lost"`) || !strings.Contains(html, "Lost connection") || !strings.Contains(html, `fetch("/api/health"`) {
		t.Fatal("page should carry the lost-connection overlay and health probe")
	}
	healthReq := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	healthResp, err := srv.app.Test(healthReq, -1)
	if err != nil {
		t.Fatalf("GET /api/health: %v", err)
	}
	if healthResp.StatusCode != http.StatusNoContent {
		t.Fatalf("GET /api/health status=%d", healthResp.StatusCode)
	}
	energyAt := strings.Index(html, `id="energy-card"`)
	motorAt := strings.Index(html, "MOTOR &amp; X1")
	relaysAt := strings.Index(html, `class="card-label">RELAYS</span>`)
	bmsAt := strings.Index(html, `class="card-label">BMS</span>`)
	cellsAt := strings.Index(html, `id="cells-card"`)
	if energyAt < 0 || motorAt < 0 || relaysAt < 0 || bmsAt < 0 || cellsAt < 0 ||
		!(energyAt < motorAt && motorAt < bmsAt && bmsAt < relaysAt && relaysAt < cellsAt) {
		t.Fatal("X1 and BMS should stack beside relays under the energy animation")
	}
	if strings.Contains(html, `class="card-label">FAULTS</span>`) {
		t.Fatal("faults should live in the navbar, not a dash panel")
	}
	if !strings.Contains(html, `id="topbar-faults"`) {
		t.Fatal("navbar should keep a fault indication slot")
	}
	if strings.Contains(html, "No active faults") || strings.Contains(html, `class="fault-banner`) {
		t.Fatal("healthy dash should hide the navbar fault banner")
	}
	if strings.Contains(html, "Clear Orion Faults") || strings.Contains(html, "/api/clear-faults") {
		t.Fatal("dash should stay read-only for faults")
	}

	req = httptest.NewRequest(http.MethodGet, "/partials/relays-detail", nil)
	resp, err = srv.app.Test(req, -1)
	if err != nil {
		t.Fatalf("GET relays-detail: %v", err)
	}
	body, _ = io.ReadAll(resp.Body)
	detail := string(body)
	for _, want := range []string{
		"RELAY STATUS", "VEHICLE",
		"Discharge Enable", "Charge Enable", "Charger Safety",
		">K1<", ">K2<", ">K3<", ">K4<",
		">Charger AC<", ">Precharge<", ">Switched 12V<", ">DC-DC key<",
	} {
		if !strings.Contains(detail, want) {
			t.Fatalf("relays detail missing %q: %s", want, detail)
		}
	}
	k1, k2, k3, k4 := strings.Index(detail, ">K1<"), strings.Index(detail, ">K2<"), strings.Index(detail, ">K3<"), strings.Index(detail, ">K4<")
	if !(k1 < k2 && k2 < k3 && k3 < k4) {
		t.Fatalf("vehicle relays should be in order K1, K2, K3, K4: %s", detail)
	}
	if strings.Contains(detail, "DISCHARGE") || strings.Contains(detail, "READY IN") || strings.Contains(detail, "CHG SAFE") {
		t.Fatal("relays detail should use full BMS signal names")
	}
	if strings.Contains(detail, "BMS 12V") || strings.Contains(detail, "Clear Orion Faults") || strings.Contains(detail, "Always-On Power") || strings.Contains(detail, "RELAY WORD") {
		t.Fatal("relays detail should only show relay and contactor state")
	}

	req = httptest.NewRequest(http.MethodGet, "/partials/bms-detail", nil)
	resp, err = srv.app.Test(req, -1)
	if err != nil {
		t.Fatalf("GET bms-detail: %v", err)
	}
	body, _ = io.ReadAll(resp.Body)
	bms := string(body)
	for _, want := range []string{"BMS FLAGS", "Always-On Power", "Ready Power", "Charge Power", "Charge Mode", "BMS 12V"} {
		if !strings.Contains(bms, want) {
			t.Fatalf("bms detail missing %q: %s", want, bms)
		}
	}

	req = httptest.NewRequest(http.MethodGet, "/partials/bms-sum", nil)
	resp, err = srv.app.Test(req, -1)
	if err != nil {
		t.Fatalf("GET bms-sum: %v", err)
	}
	body, _ = io.ReadAll(resp.Body)
	bmsSum := string(body)
	if !strings.Contains(bmsSum, `class="bms-sum"`) || !strings.Contains(bmsSum, `class="sum-meta tnum bms-sum-v"`) {
		t.Fatalf("bms summary missing header voltage layout: %s", bmsSum)
	}
	if strings.Contains(bmsSum, "BMS 12V") {
		t.Fatal("bms summary should keep the labeled 12V readout in the expanded body")
	}

	req = httptest.NewRequest(http.MethodGet, "/partials/fault-banner", nil)
	resp, err = srv.app.Test(req, -1)
	if err != nil {
		t.Fatalf("GET fault-banner: %v", err)
	}
	body, _ = io.ReadAll(resp.Body)
	banner := string(body)
	if strings.TrimSpace(banner) != "" {
		t.Fatalf("healthy fault banner should be empty: %s", banner)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/clear-faults", strings.NewReader("confirm=yes"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err = srv.app.Test(req, -1)
	if err != nil {
		t.Fatalf("POST clear-faults: %v", err)
	}
	if resp.StatusCode != http.StatusNotFound && resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("clear-faults should be gone, status=%d", resp.StatusCode)
	}

	req = httptest.NewRequest(http.MethodGet, "/partials/pack-detail", nil)
	resp, err = srv.app.Test(req, -1)
	if err != nil {
		t.Fatalf("GET pack-detail: %v", err)
	}
	body, _ = io.ReadAll(resp.Body)
	if strings.Contains(string(body), "BMS 12V") {
		t.Fatal("pack detail should leave BMS 12V on the BMS panel")
	}

	vsLow := &state.VehicleState{}
	vsLow.Demo()
	vsLow.UpdateOrion(func(o *state.OrionState) { o.SupplyV = 11.0 })
	lowSrv := New(vsLow)
	req = httptest.NewRequest(http.MethodGet, "/partials/topbar", nil)
	resp, err = lowSrv.app.Test(req, -1)
	if err != nil {
		t.Fatalf("GET topbar: %v", err)
	}
	body, _ = io.ReadAll(resp.Body)
	if strings.Contains(string(body), "12V") {
		t.Fatalf("top bar should not duplicate BMS 12V: %s", body)
	}
	if !strings.Contains(string(body), ">TSM2500<") || strings.Contains(string(body), ">CHG<") {
		t.Fatalf("top bar charger LED should be labeled TSM2500: %s", body)
	}
	if strings.Contains(html, `id="pack-panel" class="exp-card" open=`) {
		t.Fatal("pack panel should default collapsed")
	}

	req = httptest.NewRequest(http.MethodPost, "/api/pack-open", strings.NewReader("open=1"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err = srv.app.Test(req, -1)
	if err != nil {
		t.Fatalf("POST /api/pack-open: %v", err)
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("POST /api/pack-open status=%d", resp.StatusCode)
	}
	ck := resp.Header.Get("Set-Cookie")
	if !strings.Contains(ck, "pack_open=1") {
		t.Fatalf("Set-Cookie=%q", ck)
	}

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Cookie", "pack_open=1")
	resp, err = srv.app.Test(req, -1)
	if err != nil {
		t.Fatalf("GET / pack_open=1: %v", err)
	}
	body, _ = io.ReadAll(resp.Body)
	if !strings.Contains(string(body), `id="pack-panel"`) || !strings.Contains(string(body), `open="open"`) {
		t.Fatal("pack panel should render open when pack_open=1")
	}
}

func TestFaultBannerShowsInterlockDTC(t *testing.T) {
	vs := &state.VehicleState{}
	vs.Demo()
	vs.UpdateOrion(func(o *state.OrionState) {
		o.RelayState |= 1 << 3
		o.DTCs = []string{"P0ACA"}
		o.FaultCount = 1
		o.FaultsSeenAt = time.Now()
	})
	srv := New(vs)
	req := httptest.NewRequest(http.MethodGet, "/partials/fault-banner", nil)
	resp, err := srv.app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	html := string(body)
	if !strings.Contains(html, "P0ACA · Charge Interlock Fault") {
		t.Fatalf("missing official interlock DTC text: %s", html)
	}
	if strings.Contains(html, `class="badge tone-fault">FAULT<`) || strings.Contains(html, ">MIL<") {
		t.Fatalf("fault banner should keep the left status pill as the only FAULT label: %s", html)
	}
	if strings.Contains(html, "see Orion utility") || strings.Contains(html, "Clear Orion Faults") {
		t.Fatal("fault banner should stay read-only")
	}

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err = srv.app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(resp.Body)
	page := string(body)
	if !strings.Contains(page, `class="fault-banner tone-fault"`) {
		t.Fatal("faulted dash should render the navbar fault banner")
	}
	if !strings.Contains(page, "body:has(.fault-banner.tone-fault)::after") {
		t.Fatal("faulted dash should tint the page edges red")
	}
}

func TestRelaysDetailKeyOffChargeContactors(t *testing.T) {
	vs := &state.VehicleState{}
	vs.Demo()
	vs.UpdateOrion(func(o *state.OrionState) {
		// Discharge Enable, Charge Enable, Charger Safety, Always-On, Charge Power
		o.RelayState = 0x01A7
		o.SeenAt = time.Now()
		o.PackSeenAt = time.Now()
	})
	srv := New(vs)
	req := httptest.NewRequest(http.MethodGet, "/partials/relays-detail", nil)
	resp, err := srv.app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	html := string(body)
	for _, want := range []string{
		`class="rpill on">Discharge Enable<`,
		`class="rpill on">Charge Enable<`,
		`class="rpill on">Charger Safety<`,
		`class="rpill">K2<`,
		`class="rpill on">K4<`,
		`class="rpill on">K1<`,
		`class="rpill">K3<`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("key-off charge missing %s: %s", want, html)
		}
	}

	req = httptest.NewRequest(http.MethodGet, "/partials/bms-detail", nil)
	resp, err = srv.app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(resp.Body)
	bms := string(body)
	for _, want := range []string{
		`class="rpill on">Always-On Power<`,
		`class="rpill">Ready Power<`,
		`class="rpill on">Charge Power<`,
	} {
		if !strings.Contains(bms, want) {
			t.Fatalf("key-off charge BMS missing %s: %s", want, bms)
		}
	}
}

func TestSOCBatterySVGScaleAndBolt(t *testing.T) {
	render := func(pct float64, charging, stale bool) string {
		t.Helper()
		var b strings.Builder
		if err := SOCBatterySVG(pct, charging, stale).Render(&b); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}

	lowCharge := render(6, true, false)
	if !strings.Contains(lowCharge, `fill="var(--fault)"`) {
		t.Fatalf("6%% charging should keep low-SOC red: %s", lowCharge)
	}
	if !strings.Contains(lowCharge, `M55 10 L43 26`) {
		t.Fatal("charging should keep the lightning bolt")
	}

	lowIdle := render(6, false, false)
	if !strings.Contains(lowIdle, `fill="var(--fault)"`) {
		t.Fatalf("6%% idle should be red: %s", lowIdle)
	}
	if strings.Contains(lowIdle, `M55 10 L43 26`) {
		t.Fatal("idle battery should not show the charging bolt")
	}

	mid := render(15, true, false)
	if !strings.Contains(mid, `fill="var(--warn)"`) {
		t.Fatalf("15%% charging should stay amber: %s", mid)
	}

	ok := render(72, true, false)
	if !strings.Contains(ok, `fill="var(--accent)"`) {
		t.Fatalf("72%% charging should stay green: %s", ok)
	}
}

func TestPowerRailChargeScaleUsesLowCCL(t *testing.T) {
	now := time.Now()
	barH := func(ccl, packA float64) float64 {
		t.Helper()
		s := state.Snapshot{Orion: state.OrionState{
			PackV: 24, PackA: packA, CCL: ccl, DCL: 400,
			SeenAt: now, PackSeenAt: now,
		}}
		var b strings.Builder
		if err := PowerRail(s).Render(&b); err != nil {
			t.Fatal(err)
		}
		m := regexp.MustCompile(`y="300.0" width="12" height="([0-9.]+)"[^>]*fill="var\(--pwr-chg\)"`).FindStringSubmatch(b.String())
		if m == nil {
			t.Fatalf("missing charge bar: %s", b.String())
		}
		h, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}

	h9 := barH(9, -1.4)
	h10 := barH(10, -1.4)
	want9 := 1.4 / 9 * 276
	want10 := 1.4 / 10 * 276
	if h9 < want9-0.2 || h9 > want9+0.2 {
		t.Fatalf("CCL 9 A bar height=%.1f want ~%.1f", h9, want9)
	}
	if h10 < want10-0.2 || h10 > want10+0.2 {
		t.Fatalf("CCL 10 A bar height=%.1f want ~%.1f", h10, want10)
	}
	if h9 < h10 {
		t.Fatalf("CCL 9 A bar %.1f should not shrink below CCL 10 A bar %.1f", h9, h10)
	}
}

func TestMotorSummaryOmitsTempsWhenX1Offline(t *testing.T) {
	online := &state.VehicleState{}
	online.Demo()
	onlineSrv := New(online)
	req := httptest.NewRequest(http.MethodGet, "/partials/motor-sum", nil)
	resp, err := onlineSrv.app.Test(req, -1)
	if err != nil {
		t.Fatalf("GET motor-sum online: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "Inv 48°C · Mot 42°C") {
		t.Fatalf("online motor summary should show temps: %s", body)
	}

	offline := &state.VehicleState{}
	offlineSrv := New(offline)
	req = httptest.NewRequest(http.MethodGet, "/partials/motor-sum", nil)
	resp, err = offlineSrv.app.Test(req, -1)
	if err != nil {
		t.Fatalf("GET motor-sum offline: %v", err)
	}
	body, _ = io.ReadAll(resp.Body)
	html := string(body)
	if !strings.Contains(html, "OFFLINE") {
		t.Fatalf("offline motor summary missing OFFLINE badge: %s", html)
	}
	if strings.Contains(html, "sum-meta") || strings.Contains(html, "—") {
		t.Fatalf("offline motor summary should omit the temp placeholder: %s", html)
	}
}

func TestGPSDotFollowsReceiverOutput(t *testing.T) {
	vs := &state.VehicleState{}
	srv := New(vs)
	get := func(path string) string {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		resp, err := srv.app.Test(req, -1)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		body, _ := io.ReadAll(resp.Body)
		return string(body)
	}

	html := get("/partials/topbar")
	if !strings.Contains(html, `class="dot idle"></span>GPS`) {
		t.Fatalf("GPS dot should be off with no receiver: %s", html)
	}

	vs.UpdateGPS(func(g *state.GPSState) {
		g.Connected = true
		g.FixMode = 1
		g.Satellites = 2
		g.SeenAt = time.Now()
	})
	html = get("/partials/topbar")
	if !strings.Contains(html, `class="dot ok"></span>GPS`) {
		t.Fatalf("GPS dot should be on while the receiver is reporting: %s", html)
	}
	html = get("/partials/drive")
	if !strings.Contains(html, "GPS NO FIX") {
		t.Fatalf("speed panel should show GPS status when there is no fix: %s", html)
	}

	vs.UpdateGPS(func(g *state.GPSState) {
		g.FixMode = 3
		g.SeenAt = time.Now()
	})
	html = get("/partials/drive")
	if strings.Contains(html, "GPS") {
		t.Fatalf("speed panel should hide GPS status when GPS speed is working: %s", html)
	}
}
