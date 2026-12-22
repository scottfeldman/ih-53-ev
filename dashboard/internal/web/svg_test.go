package web

import (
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
		"/partials/cells", "/partials/cell/0", "/partials/can",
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
}
