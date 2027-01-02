package pipeline

import (
	"context"
	"log"
	"time"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/canbus"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/charger"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/hyper"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/orion"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

// Demux runs the receive loop and routes frames to decoders.
type Demux struct {
	Bus     canbus.Bus
	State   *state.VehicleState
	Orion   *orion.Decoder
	Hyper   *hyper.Decoder
	Charger *charger.Decoder
	LogAll  bool
}

func (d *Demux) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		f, err := d.Bus.Receive()
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
			}
			log.Printf("can rx: %v", err)
			time.Sleep(100 * time.Millisecond)
			continue
		}
		d.State.RecordCAN(f.ID, f.Ext, f.Data)
		if d.LogAll {
			log.Printf("can %s", canbus.FormatFrame(f))
		}
		switch {
		case d.Orion.Has(f):
			d.Orion.Apply(d.State, f)
		case d.Charger.Has(f):
			d.Charger.Apply(d.State, f)
		case d.Hyper.Has(f):
			d.Hyper.Apply(d.State, f)
		}
	}
}
