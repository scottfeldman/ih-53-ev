package gps

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"time"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

const mpsToMPH = 2.2369362920544

// stationaryMPH is the GPS speed below which a stopped vehicle is shown as 0.
// A stationary BU-353 fix commonly reports about 0–2 mph of noise.
const stationaryMPH = 3.0

// Client streams JSON TPV and SKY reports from a local gpsd daemon.
type Client struct {
	Addr  string
	State *state.VehicleState
}

// Run connects to gpsd and updates VehicleState until ctx is canceled.
// If gpsd is not running, it retries quietly every 5 seconds.
func (c *Client) Run(ctx context.Context) {
	if c == nil || c.Addr == "" || c.State == nil {
		return
	}
	dialer := &net.Dialer{Timeout: 2 * time.Second}
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		conn, err := dialer.DialContext(ctx, "tcp", c.Addr)
		if err != nil {
			c.State.UpdateGPS(func(g *state.GPSState) { g.Connected = false })
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Second):
				continue
			}
		}
		c.serveConn(ctx, conn)
		_ = conn.Close()
		c.State.UpdateGPS(func(g *state.GPSState) { g.Connected = false })
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

func (c *Client) serveConn(ctx context.Context, conn net.Conn) {
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	c.State.UpdateGPS(func(g *state.GPSState) { g.Connected = true })
	_, err := conn.Write([]byte("?WATCH={\"enable\":true,\"json\":true}\n"))
	if err != nil {
		return
	}
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 0, 16*1024), 64*1024)
	for sc.Scan() {
		ApplyLine(c.State, sc.Bytes(), time.Now())
	}
}

type gpsdMsg struct {
	Class      string   `json:"class"`
	Mode       int      `json:"mode"`
	Speed      *float64 `json:"speed"` // m/s
	USat       *int     `json:"uSat"`
	Satellites []struct {
		Used bool `json:"used"`
	} `json:"satellites"`
}

// ApplyLine parses one gpsd JSON line (TPV or SKY) and applies it to VehicleState.
func ApplyLine(vs *state.VehicleState, line []byte, now time.Time) bool {
	if vs == nil || len(line) == 0 {
		return false
	}
	var m gpsdMsg
	if err := json.Unmarshal(line, &m); err != nil {
		return false
	}
	switch m.Class {
	case "TPV":
		vs.UpdateGPS(func(g *state.GPSState) {
			g.Connected = true
			g.FixMode = m.Mode
			if m.Mode >= 2 && m.Speed != nil {
				mph := *m.Speed * mpsToMPH
				if mph < stationaryMPH {
					mph = 0
				}
				g.SpeedMPH = mph
			}
			g.SeenAt = now
		})
		return true
	case "SKY":
		used := 0
		if m.USat != nil {
			used = *m.USat
		} else {
			for _, sat := range m.Satellites {
				if sat.Used {
					used++
				}
			}
		}
		vs.UpdateGPS(func(g *state.GPSState) {
			g.Connected = true
			g.Satellites = used
			if g.SeenAt.IsZero() {
				g.SeenAt = now
			}
		})
		return true
	default:
		return false
	}
}
