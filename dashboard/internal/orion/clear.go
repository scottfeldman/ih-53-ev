package orion

import (
	"fmt"
	"sync"
	"time"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/canbus"
	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

const (
	DefaultECUID  = 0x7E3
	DefaultRespID = 0x7EB
	obd2Timeout   = 800 * time.Millisecond
	dtcPollEvery  = time.Second
	utilityHold   = 2 * time.Second
)

func isOBD2Response(id uint32) bool {
	return id >= 0x7E8 && id <= 0x7EF
}

// Clearer talks OBD2 to the Orion BMS: periodic Mode $03/$07 DTC reads and
// a one-shot Mode $04 clear. Broadcast telemetry stays listen-only.
// Do not use while the Orion utility is connected (shared OBD2 ECU).
type Clearer struct {
	bus    canbus.Bus
	ecuID  uint32
	respID uint32
	vs     *state.VehicleState

	mu           sync.Mutex
	pending      chan []byte
	clearReq     chan struct{}
	stop         chan struct{}
	utilityUntil time.Time
	wg           sync.WaitGroup
}

func NewClearer(bus canbus.Bus, vs *state.VehicleState) *Clearer {
	return &Clearer{
		bus:      bus,
		ecuID:    DefaultECUID,
		respID:   DefaultRespID,
		vs:       vs,
		pending:  make(chan []byte, 16),
		clearReq: make(chan struct{}, 1),
		stop:     make(chan struct{}),
	}
}

// HandleFrame accepts OBD2 replies for an in-flight request.
func (c *Clearer) HandleFrame(f canbus.Frame) bool {
	if f.Ext || !isOBD2Response(f.ID) || len(f.Data) < 1 {
		return false
	}
	c.sniff(f.Data)
	select {
	case c.pending <- append([]byte(nil), f.Data...):
	default:
	}
	return true
}

func (c *Clearer) sniff(data []byte) {
	if c.vs == nil || len(data) < 2 || data[0]>>4 != 0 {
		return
	}
	n := int(data[0] & 0x0F)
	if n < 1 || 1+n > len(data) {
		return
	}
	payload := data[1 : 1+n]
	switch payload[0] {
	case 0x41:
		if len(payload) >= 3 && payload[1] == 0x01 {
			count := int(payload[2] & 0x7F)
			c.vs.UpdateOrion(func(o *state.OrionState) {
				if len(o.DTCs) == 0 {
					o.FaultCount = count
				}
			})
		}
	case 0x43, 0x47:
		codes, err := ParseDTCPayload(payload, payload[0])
		if err != nil {
			return
		}
		c.vs.UpdateOrion(func(o *state.OrionState) {
			if payload[0] == 0x43 {
				o.DTCs = codes
			} else {
				o.DTCs = mergeDTCs(o.DTCs, codes)
			}
			o.FaultCount = len(o.DTCs)
			o.FaultsSeenAt = time.Now()
		})
	}
}

// NoteUtility pauses DTC polling while another tool is talking OBD2.
func (c *Clearer) NoteUtility() {
	c.mu.Lock()
	c.utilityUntil = time.Now().Add(utilityHold)
	c.mu.Unlock()
}

func (c *Clearer) utilityBusy() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return time.Now().Before(c.utilityUntil)
}

func (c *Clearer) RequestClearFaults() {
	select {
	case c.clearReq <- struct{}{}:
	default:
	}
}

func (c *Clearer) Start() {
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		c.pollDTCs()
		tick := time.NewTicker(dtcPollEvery)
		defer tick.Stop()
		for {
			select {
			case <-c.stop:
				return
			case <-c.clearReq:
				_ = c.clearFaults()
				c.pollDTCs()
			case <-tick.C:
				c.pollDTCs()
			}
		}
	}()
}

func (c *Clearer) Stop() {
	close(c.stop)
	c.wg.Wait()
}

func (c *Clearer) drainPending() {
	for {
		select {
		case <-c.pending:
		default:
			return
		}
	}
}

func pad8(payload []byte) []byte {
	out := make([]byte, 8)
	copy(out, payload)
	return out
}

func (c *Clearer) send(payload []byte) error {
	return c.bus.Send(canbus.Frame{ID: c.ecuID, Data: pad8(payload), Ext: false})
}

func expectedReply(req []byte) (byte, bool) {
	if len(req) < 2 {
		return 0, false
	}
	return req[1] + 0x40, true
}

func (c *Clearer) transact(payload []byte) ([]byte, error) {
	want, _ := expectedReply(payload)
	c.drainPending()
	if err := c.send(payload); err != nil {
		return nil, err
	}
	deadline := time.Now().Add(obd2Timeout)
	var assembled []byte
	need := 0
	nextSeq := byte(1)
	for {
		remain := time.Until(deadline)
		if remain <= 0 {
			return nil, fmt.Errorf("orion OBD2 timeout")
		}
		timer := time.NewTimer(remain)
		var data []byte
		select {
		case <-c.stop:
			timer.Stop()
			return nil, fmt.Errorf("stopped")
		case <-timer.C:
			return nil, fmt.Errorf("orion OBD2 timeout")
		case data = <-c.pending:
			timer.Stop()
		}
		if len(data) < 1 {
			continue
		}
		switch data[0] >> 4 {
		case 0: // single frame
			n := int(data[0] & 0x0F)
			if n < 1 || 1+n > len(data) {
				continue
			}
			got := data[1 : 1+n]
			if got[0] != want && !(got[0] == 0x7F && len(got) > 1 && got[1] == payload[1]) {
				continue
			}
			return append([]byte(nil), got...), nil
		case 1: // first frame
			if len(data) < 3 {
				continue
			}
			need = int(data[0]&0x0F)<<8 | int(data[1])
			assembled = append([]byte(nil), data[2:]...)
			nextSeq = 1
			if err := c.send([]byte{0x30, 0x00, 0x00}); err != nil {
				return nil, err
			}
			deadline = time.Now().Add(obd2Timeout)
			if need > 0 && len(assembled) >= need {
				return assembled[:need], nil
			}
		case 2: // consecutive frame
			if need == 0 {
				continue
			}
			if data[0]&0x0F != nextSeq&0x0F {
				continue
			}
			nextSeq++
			assembled = append(assembled, data[1:]...)
			if len(assembled) >= need {
				return assembled[:need], nil
			}
			deadline = time.Now().Add(obd2Timeout)
		}
	}
}

func (c *Clearer) requestDTCs(mode byte) ([]string, error) {
	resp, err := c.transact([]byte{0x01, mode})
	if err != nil {
		return nil, err
	}
	return ParseDTCPayload(resp, mode+0x40)
}

func (c *Clearer) pollDTCs() {
	if c.vs == nil {
		return
	}
	busy := c.utilityBusy()
	c.vs.UpdateOrion(func(o *state.OrionState) {
		o.OBD2Busy = busy
	})
	if busy {
		return
	}
	if c.vs.Snapshot().Orion.Stale() {
		return
	}
	stored, errStored := c.requestDTCs(0x03)
	var pending []string
	var errPending error
	mil := c.vs.Snapshot().Orion.MILActive()
	if errStored != nil || (mil && len(stored) == 0) {
		pending, errPending = c.requestDTCs(0x07)
	}
	if errStored != nil && errPending != nil {
		return
	}
	if errStored != nil {
		stored = nil
	}
	codes := mergeDTCs(stored, pending)
	c.vs.UpdateOrion(func(o *state.OrionState) {
		o.DTCs = codes
		o.FaultCount = len(codes)
		o.FaultsSeenAt = time.Now()
	})
}

func (c *Clearer) clearFaults() error {
	resp, err := c.transact([]byte{0x01, 0x04})
	if err != nil {
		return err
	}
	if len(resp) < 1 || resp[0] != 0x44 {
		return fmt.Errorf("orion clear-faults unexpected reply")
	}
	c.vs.UpdateOrion(func(o *state.OrionState) {
		o.DTCs = nil
		o.FaultCount = 0
		o.FaultsSeenAt = time.Now()
	})
	return nil
}
