package canmap

import (
	"bytes"
	"fmt"
	"os"
	"time"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/charger"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/hyper"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/layout"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/orion"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
	"gopkg.in/yaml.v3"
)

// File is the on-disk canmap.yaml.
type File struct {
	Orion   orion.BroadcastMap `yaml:"orion"`
	Charger charger.Map        `yaml:"charger"`
	Hyper   hyper.Map          `yaml:"hyper"`
	Labels  []layout.Message   `yaml:"labels"`

	byID map[frameID]*layout.Message
}

type frameID struct {
	id  uint32
	ext bool
}

func Load(path string) (*File, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f File
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil {
		return nil, err
	}
	if err := f.Orion.Normalize(); err != nil {
		return nil, fmt.Errorf("orion: %w", err)
	}
	if err := f.Charger.Normalize(); err != nil {
		return nil, fmt.Errorf("charger: %w", err)
	}
	if err := f.Hyper.Normalize(); err != nil {
		return nil, fmt.Errorf("hyper: %w", err)
	}
	for i := range f.Labels {
		if err := f.Labels[i].Normalize("be", nil); err != nil {
			return nil, fmt.Errorf("labels: %w", err)
		}
	}
	if err := f.index(); err != nil {
		return nil, err
	}
	return &f, nil
}

func (f *File) index() error {
	f.byID = map[frameID]*layout.Message{}
	all := []*layout.Message{&f.Orion.CellBroadcast.Message}
	for _, list := range [][]layout.Message{f.Orion.Messages, f.Charger.Messages, f.Hyper.TPDOs, f.Labels} {
		for i := range list {
			all = append(all, &list[i])
		}
	}
	for _, m := range all {
		key := frameID{m.ID, m.Ext}
		if f.byID[key] != nil {
			return fmt.Errorf("id 0x%X is listed twice", m.ID)
		}
		f.byID[key] = m
	}
	return nil
}

// ApplyStaleTimeouts sets the stale limits in state. Call once at startup.
func (f *File) ApplyStaleTimeouts() {
	ms := func(n int) time.Duration { return time.Duration(n) * time.Millisecond }
	state.OrionStale = ms(f.Orion.StaleTimeoutMS)
	state.CellStale = ms(f.Orion.CellBroadcast.StaleTimeoutMS)
	state.ChargerStale = ms(f.Charger.StaleTimeoutMS)
	state.HyperStale = ms(f.Hyper.StaleTimeoutMS)
}

// Describe is the CAN tab's decode text for a frame, or empty if unknown.
func (f *File) Describe(id uint32, ext bool, data []byte) string {
	if f == nil {
		return ""
	}
	if m := f.byID[frameID{id, ext}]; m != nil {
		return m.Describe(data)
	}
	if ext {
		return fmt.Sprintf("ext PF %02X dest %02X src %02X", id>>16&0xFF, id>>8&0xFF, id&0xFF)
	}
	return ""
}
