package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/canbus"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/canmap"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/charger"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/gps"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/hyper"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/orion"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/pipeline"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/web"
)

func main() {
	iface := flag.String("iface", "can0", "SocketCAN interface (use vcan0 for testing)")
	listen := flag.String("listen", ":10000", "HTTP listen address")
	demo := flag.Bool("demo", false, "Synthetic telemetry; no CAN (Mac/dev UI)")
	canmapPath := flag.String("canmap", "", "Path to canmap.yaml (default: beside binary or ./canmap.yaml)")
	gpsdAddr := flag.String("gpsd", "127.0.0.1:2947", "Optional gpsd TCP address for GPS speedometer (empty disables)")
	logAll := flag.Bool("log-can", false, "Log every received CAN frame")
	flag.Parse()

	vs := &state.VehicleState{}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	mapPath := *canmapPath
	if mapPath == "" {
		mapPath = findCanmap()
	}
	cm, err := canmap.Load(mapPath)
	if err != nil {
		log.Fatalf("canmap %s: %v", mapPath, err)
	}
	cm.ApplyStaleTimeouts()

	if *demo {
		log.Printf("demo mode: synthetic state, no CAN")
		vs.Demo()
		go func() {
			t := time.NewTicker(500 * time.Millisecond)
			defer t.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-t.C:
					vs.Demo()
				}
			}
		}()
	} else {
		bus, err := canbus.Open(*iface)
		if err != nil {
			log.Fatalf("open %s: %v (use --demo on non-Linux)", *iface, err)
		}
		defer bus.Close()

		od := orion.NewDecoder(&cm.Orion)
		hd := hyper.NewDecoder(&cm.Hyper)

		demux := &pipeline.Demux{
			Bus:     bus,
			State:   vs,
			Orion:   od,
			Hyper:   hd,
			Charger: charger.NewDecoder(&cm.Charger),
			LogAll:  *logAll,
		}
		go demux.Run(ctx)
		log.Printf("can %s @ 250 kbps: listen-only", *iface)
		if *gpsdAddr != "" {
			gc := &gps.Client{Addr: *gpsdAddr, State: vs}
			go gc.Run(ctx)
		}
	}

	srv := web.New(vs)
	srv.CANMap = cm
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown()
	}()

	log.Printf("IH-53 dashboard http://0.0.0.0%s", *listen)
	if err := srv.Listen(*listen); err != nil {
		log.Printf("server stopped: %v", err)
	}
}

func findCanmap() string {
	candidates := []string{
		"canmap.yaml",
		filepath.Join("dashboard", "canmap.yaml"),
	}
	if exe, err := os.Executable(); err == nil {
		candidates = append([]string{filepath.Join(filepath.Dir(exe), "canmap.yaml")}, candidates...)
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return "canmap.yaml"
}
