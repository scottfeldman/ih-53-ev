package web

import (
	"io"
	"net/http"
	"net/http/httptest"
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
	srv := New(vs, nil)

	routes := []string{
		"/", "/can", "/views/dash", "/views/can",
		"/partials/topbar", "/partials/power-rail", "/partials/drive", "/partials/soc",
		"/partials/charge-sum", "/partials/charge-flow",
		"/partials/motor-sum", "/partials/motor-detail",
		"/partials/relays-sum", "/partials/relays-detail",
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
	energyAt := strings.Index(html, `id="energy-card"`)
	motorAt := strings.Index(html, "MOTOR &amp; X1")
	relaysAt := strings.Index(html, "RELAYS &amp; FAULTS")
	cellsAt := strings.Index(html, `id="cells-card"`)
	if energyAt < 0 || motorAt < 0 || relaysAt < 0 || cellsAt < 0 || !(energyAt < motorAt && motorAt < relaysAt && relaysAt < cellsAt) {
		t.Fatal("X1 and relays panels should sit under the energy animation")
	}

	req = httptest.NewRequest(http.MethodGet, "/partials/relays-detail", nil)
	resp, err = srv.app.Test(req, -1)
	if err != nil {
		t.Fatalf("GET relays-detail: %v", err)
	}
	body, _ = io.ReadAll(resp.Body)
	if strings.Contains(string(body), "see Orion utility") {
		t.Fatal("relays detail should not defer DTCs to the utility")
	}
	detail := string(body)
	for _, want := range []string{
		"BMS FLAGS", "RELAY STATUS", "VEHICLE",
		"Always-On Power", "Ready Power", "Charge Power", "Charge Mode", "Malfunction Indicator",
		"Discharge Enable", "Charge Enable", "Charger Safety",
		">K2<", ">K4<", ">T92<", ">K3<",
	} {
		if !strings.Contains(detail, want) {
			t.Fatalf("relays detail missing %q: %s", want, detail)
		}
	}
	if strings.Contains(detail, "DISCHARGE") || strings.Contains(detail, "READY IN") || strings.Contains(detail, "CHG SAFE") {
		t.Fatal("relays detail should use full BMS signal names")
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

func TestRelaysDetailShowsInterlockDTC(t *testing.T) {
	vs := &state.VehicleState{}
	vs.Demo()
	vs.UpdateOrion(func(o *state.OrionState) {
		o.RelayState |= 1 << 3
		o.DTCs = []string{"P0ACA"}
		o.FaultCount = 1
		o.FaultsSeenAt = time.Now()
	})
	srv := New(vs, nil)
	req := httptest.NewRequest(http.MethodGet, "/partials/relays-detail", nil)
	resp, err := srv.app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	html := string(body)
	if !strings.Contains(html, "P0ACA · Charge Interlock Fault") {
		t.Fatalf("missing official interlock DTC text: %s", html)
	}
	if strings.Contains(html, "see Orion utility") {
		t.Fatal("should not defer DTCs to the utility")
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
	srv := New(vs, nil)
	req := httptest.NewRequest(http.MethodGet, "/partials/relays-detail", nil)
	resp, err := srv.app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	html := string(body)
	for _, want := range []string{
		`class="rpill on">Always-On Power<`,
		`class="rpill">Ready Power<`,
		`class="rpill on">Charge Power<`,
		`class="rpill on">Discharge Enable<`,
		`class="rpill on">Charge Enable<`,
		`class="rpill on">Charger Safety<`,
		`class="rpill">K2<`,
		`class="rpill on">K4<`,
		`class="rpill on">T92<`,
		`class="rpill">K3<`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("key-off charge missing %s: %s", want, html)
		}
	}
}
