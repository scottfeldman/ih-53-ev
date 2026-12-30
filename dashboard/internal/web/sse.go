package web

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

const (
	sseRetryMS   = 2000
	sseKeepalive = 15 * time.Second
	staleSlack   = 15 * time.Millisecond
)

type sseSection struct {
	kinds    state.ChangeKind
	minGap   time.Duration
	apply    func(*patchBuilder, state.Snapshot)
	lastSent time.Time
	dirty    bool
}

func (s *Server) handleEventsTelemetry(c *fiber.Ctx) error {
	isDash := c.Query("view") == "dash"
	want := state.ChangeOrion | state.ChangeCharger | state.ChangeHyper | state.ChangeGPS
	sections := []sseSection{
		{kinds: want, apply: applyTopbar},
		{kinds: state.ChangeOrion | state.ChangeCharger | state.ChangeHyper, apply: applyFaults},
	}
	if isDash {
		want |= state.ChangeCells
		sections = append(sections,
			sseSection{kinds: state.ChangeOrion, minGap: 100 * time.Millisecond, apply: applyPowerRail},
			sseSection{kinds: state.ChangeOrion | state.ChangeHyper | state.ChangeGPS, minGap: 100 * time.Millisecond, apply: applyDrive},
			sseSection{kinds: state.ChangeOrion | state.ChangeCharger, minGap: 100 * time.Millisecond, apply: applySOC},
			sseSection{kinds: state.ChangeOrion | state.ChangeCharger | state.ChangeHyper | state.ChangeGPS, minGap: 100 * time.Millisecond, apply: applyEnergy},
			sseSection{kinds: state.ChangeHyper, minGap: 250 * time.Millisecond, apply: applyMotor},
			sseSection{kinds: state.ChangeOrion, minGap: 250 * time.Millisecond, apply: applyBMS},
			sseSection{kinds: state.ChangeOrion, minGap: 250 * time.Millisecond, apply: applyRelays},
			sseSection{kinds: state.ChangeOrion | state.ChangeCharger, minGap: 250 * time.Millisecond, apply: applyCharge},
			sseSection{kinds: state.ChangeCells | state.ChangeOrion, minGap: 250 * time.Millisecond, apply: applyCells},
			sseSection{kinds: state.ChangeOrion, minGap: 250 * time.Millisecond, apply: applyPack},
		)
	}

	clientSeq, hasSeq := parseUintQuery(c, "seq")
	setSSEHeaders(c)
	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		sub, unsub := s.State.Subscribe(want)
		defer unsub()

		if _, err := fmt.Fprintf(w, "retry: %d\n\n", sseRetryMS); err != nil {
			return
		}

		prev := newTelemetryState()
		now := time.Now()
		snap := s.State.Snapshot()
		syncAll := !hasSeq || clientSeq != snap.Seq
		if syncAll {
			var patch telemetryPatch
			b := patchBuilder{prev: prev, patch: &patch, emit: true, force: true}
			for i := range sections {
				sections[i].apply(&b, snap)
				sections[i].lastSent = now
			}
			if !patch.empty() {
				if err := writeSSEJSON(w, "p", &patch); err != nil {
					return
				}
			}
		} else {
			b := patchBuilder{prev: prev}
			for i := range sections {
				sections[i].apply(&b, snap)
			}
		}
		if err := w.Flush(); err != nil {
			return
		}

		lastStale, nextStale := staleState(snap, now, want, -1)

		keepalive := time.NewTicker(sseKeepalive)
		defer keepalive.Stop()

		var staleT, flushT *time.Timer
		defer func() {
			stopTimer(staleT)
			stopTimer(flushT)
		}()

		armStale := func(next time.Time) {
			if next.IsZero() {
				stopTimer(staleT)
				staleT = nil
				return
			}
			wait := time.Until(next) + staleSlack
			if wait < staleSlack {
				wait = staleSlack
			}
			staleT = resetTimer(staleT, wait)
		}
		armStale(nextStale)

		armFlush := func(next time.Time) {
			if next.IsZero() {
				stopTimer(flushT)
				flushT = nil
				return
			}
			wait := time.Until(next)
			if wait < time.Millisecond {
				wait = time.Millisecond
			}
			flushT = resetTimer(flushT, wait)
		}

		flushDirty := func(now time.Time, snap state.Snapshot) (time.Time, error) {
			var nextFlush time.Time
			var patch telemetryPatch
			b := patchBuilder{prev: prev, patch: &patch, emit: true}
			var ran []int
			for i := range sections {
				sec := &sections[i]
				if !sec.dirty {
					continue
				}
				if sec.minGap > 0 && !sec.lastSent.IsZero() {
					if due := sec.lastSent.Add(sec.minGap); now.Before(due) {
						if nextFlush.IsZero() || due.Before(nextFlush) {
							nextFlush = due
						}
						continue
					}
				}
				sec.dirty = false
				sec.apply(&b, snap)
				ran = append(ran, i)
			}
			if !patch.empty() {
				for _, i := range ran {
					sections[i].lastSent = now
				}
				if err := writeSSEJSON(w, "p", &patch); err != nil {
					return time.Time{}, err
				}
				if err := w.Flush(); err != nil {
					return time.Time{}, err
				}
			}
			return nextFlush, nil
		}

		markDirty := func(kinds state.ChangeKind) {
			for i := range sections {
				if sections[i].kinds&kinds != 0 {
					sections[i].dirty = true
				}
			}
		}

		for {
			var staleCh, flushCh <-chan time.Time
			if staleT != nil {
				staleCh = staleT.C
			}
			if flushT != nil {
				flushCh = flushT.C
			}
			select {
			case <-s.done:
				return
			case <-sub.Ready():
				kinds := sub.Drain()
				if kinds == 0 {
					continue
				}
				markDirty(kinds)
				now := time.Now()
				snap := s.State.Snapshot()
				nextFlush, err := flushDirty(now, snap)
				if err != nil {
					return
				}
				armFlush(nextFlush)
				lastStale, nextStale = staleState(snap, now, want, -1)
				armStale(nextStale)
			case <-flushCh:
				flushT = nil
				now := time.Now()
				snap := s.State.Snapshot()
				nextFlush, err := flushDirty(now, snap)
				if err != nil {
					return
				}
				armFlush(nextFlush)
			case <-staleCh:
				staleT = nil
				now := time.Now()
				snap := s.State.Snapshot()
				newStale, newNext := staleState(snap, now, want, -1)
				if changed := staleDiffKinds(lastStale, newStale); changed != 0 {
					lastStale = newStale
					markDirty(changed)
					nextFlush, err := flushDirty(now, snap)
					if err != nil {
						return
					}
					armFlush(nextFlush)
				}
				armStale(newNext)
			case <-keepalive.C:
				if _, err := w.WriteString(": keepalive\n\n"); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			}
		}
	})
	return nil
}

func (s *Server) handleEventsCell(c *fiber.Ctx) error {
	idx, err := strconv.Atoi(c.Params("id"))
	if err != nil || idx < 0 || idx >= 120 {
		return c.Status(http.StatusBadRequest).SendString("invalid cell id")
	}
	clientSeq, hasSeq := parseUintQuery(c, "seq")
	setSSEHeaders(c)
	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		sub, unsub := s.State.Subscribe(state.ChangeCells)
		defer unsub()

		if _, err := fmt.Fprintf(w, "retry: %d\n\n", sseRetryMS); err != nil {
			return
		}

		now := time.Now()
		snap := s.State.Snapshot()
		last := computeCellPopup(snap, idx)
		var lastSent time.Time
		if !hasSeq || clientSeq != snap.Seq {
			if err := writeSSEJSON(w, "c", &last); err != nil {
				return
			}
			lastSent = now
		}
		if err := w.Flush(); err != nil {
			return
		}

		const minGap = 250 * time.Millisecond
		lastStale, nextStale := staleState(snap, now, state.ChangeCells, idx)
		keepalive := time.NewTicker(sseKeepalive)
		defer keepalive.Stop()

		var staleT, flushT *time.Timer
		defer func() {
			stopTimer(staleT)
			stopTimer(flushT)
		}()

		armStale := func(next time.Time) {
			if next.IsZero() {
				stopTimer(staleT)
				staleT = nil
				return
			}
			wait := time.Until(next) + staleSlack
			if wait < staleSlack {
				wait = staleSlack
			}
			staleT = resetTimer(staleT, wait)
		}
		armStale(nextStale)

		dirty := false
		push := func(now time.Time, snap state.Snapshot) bool {
			if !lastSent.IsZero() {
				if due := lastSent.Add(minGap); now.Before(due) {
					flushT = resetTimer(flushT, due.Sub(now))
					return true
				}
			}
			dirty = false
			stopTimer(flushT)
			flushT = nil
			cur := computeCellPopup(snap, idx)
			if cur == last {
				return true
			}
			last = cur
			lastSent = now
			if err := writeSSEJSON(w, "c", &cur); err != nil {
				return false
			}
			return w.Flush() == nil
		}

		for {
			var staleCh, flushCh <-chan time.Time
			if staleT != nil {
				staleCh = staleT.C
			}
			if flushT != nil {
				flushCh = flushT.C
			}
			select {
			case <-s.done:
				return
			case <-sub.Ready():
				if sub.Drain() == 0 {
					continue
				}
				dirty = true
				now := time.Now()
				snap := s.State.Snapshot()
				if !push(now, snap) {
					return
				}
				lastStale, nextStale = staleState(snap, now, state.ChangeCells, idx)
				armStale(nextStale)
			case <-flushCh:
				flushT = nil
				if dirty {
					if !push(time.Now(), s.State.Snapshot()) {
						return
					}
				}
			case <-staleCh:
				staleT = nil
				now := time.Now()
				snap := s.State.Snapshot()
				newStale, newNext := staleState(snap, now, state.ChangeCells, idx)
				if staleDiffKinds(lastStale, newStale) != 0 {
					lastStale = newStale
					dirty = true
					if !push(now, snap) {
						return
					}
				}
				armStale(newNext)
			case <-keepalive.C:
				if _, err := w.WriteString(": keepalive\n\n"); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			}
		}
	})
	return nil
}

type canEventPayload struct {
	Sub  string      `json:"sub,omitempty"`
	Rows [][2]string `json:"rows,omitempty"`
}

func (s *Server) buildCANRows(frames []state.CANFrame) [][2]string {
	rows := make([][2]string, len(frames))
	for i, f := range frames {
		dec := s.CANMap.Describe(f.ID, f.Ext, f.Data[:f.Len])
		if dec == "" {
			dec = "—"
		}
		rows[i] = [2]string{formatCANLine(f), dec}
	}
	return rows
}

func (s *Server) handleEventsCAN(c *fiber.Ctx) error {
	clientTotal, hasTotal := parseUintQuery(c, "total")
	setSSEHeaders(c)
	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		sub, unsub := s.State.Subscribe(state.ChangeCAN)
		defer unsub()

		if _, err := fmt.Fprintf(w, "retry: %d\n\n", sseRetryMS); err != nil {
			return
		}

		frames, total, hz := s.State.CANDump()
		lastTotal := total
		lastHz := int(math.Round(hz))
		var lastSent time.Time
		if !hasTotal || clientTotal != total {
			p := canEventPayload{
				Sub:  canStatusText(frames, total, hz, true),
				Rows: s.buildCANRows(frames),
			}
			if err := writeSSEJSON(w, "can", &p); err != nil {
				return
			}
			lastSent = time.Now()
		}
		if err := w.Flush(); err != nil {
			return
		}

		const minGap = 250 * time.Millisecond
		keepalive := time.NewTicker(sseKeepalive)
		defer keepalive.Stop()

		var flushT, decayT *time.Timer
		defer func() {
			stopTimer(flushT)
			stopTimer(decayT)
		}()

		armDecay := func(frames []state.CANFrame, hz float64) {
			if hz == 0 || len(frames) == 0 {
				stopTimer(decayT)
				decayT = nil
				return
			}
			wait := time.Until(frames[0].At.Add(time.Second + staleSlack))
			if wait < staleSlack {
				wait = staleSlack
			}
			decayT = resetTimer(decayT, wait)
		}
		armDecay(frames, hz)

		dirty := false
		push := func(now time.Time) bool {
			if !lastSent.IsZero() {
				if due := lastSent.Add(minGap); now.Before(due) {
					flushT = resetTimer(flushT, due.Sub(now))
					return true
				}
			}
			dirty = false
			stopTimer(flushT)
			flushT = nil

			frames, total, hz := s.State.CANDump()
			armDecay(frames, hz)
			curHz := int(math.Round(hz))
			framesChanged := total != lastTotal
			subChanged := framesChanged || curHz != lastHz
			if !subChanged && !framesChanged {
				return true
			}
			var p canEventPayload
			if subChanged {
				p.Sub = canStatusText(frames, total, hz, true)
				lastHz = curHz
			}
			if framesChanged {
				p.Rows = s.buildCANRows(frames)
				lastTotal = total
			}
			lastSent = now
			if err := writeSSEJSON(w, "can", &p); err != nil {
				return false
			}
			return w.Flush() == nil
		}

		for {
			var flushCh, decayCh <-chan time.Time
			if flushT != nil {
				flushCh = flushT.C
			}
			if decayT != nil {
				decayCh = decayT.C
			}
			select {
			case <-s.done:
				return
			case <-sub.Ready():
				if sub.Drain() == 0 {
					continue
				}
				dirty = true
				if !push(time.Now()) {
					return
				}
			case <-flushCh:
				flushT = nil
				if dirty {
					if !push(time.Now()) {
						return
					}
				}
			case <-decayCh:
				decayT = nil
				dirty = true
				if !push(time.Now()) {
					return
				}
			case <-keepalive.C:
				if _, err := w.WriteString(": keepalive\n\n"); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			}
		}
	})
	return nil
}

func setSSEHeaders(c *fiber.Ctx) {
	c.Set("Content-Type", "text/event-stream; charset=utf-8")
	c.Set("Cache-Control", "no-cache, no-store")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no")
}

func parseUintQuery(c *fiber.Ctx, key string) (uint64, bool) {
	raw := c.Query(key)
	if raw == "" {
		return 0, false
	}
	v, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

func writeSSEJSON(w *bufio.Writer, event string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := w.WriteString("event: "); err != nil {
		return err
	}
	if _, err := w.WriteString(event); err != nil {
		return err
	}
	if _, err := w.WriteString("\ndata: "); err != nil {
		return err
	}
	if _, err := w.Write(raw); err != nil {
		return err
	}
	_, err = w.WriteString("\n\n")
	return err
}

// staleState records which currently-fresh sources match want (1 bit each) and
// returns the earliest upcoming stale deadline so an idle stream only wakes
// when a source can actually transition to stale.
func staleState(snap state.Snapshot, now time.Time, want state.ChangeKind, cellOnly int) (flags [2]uint64, next time.Time) {
	check := func(bit uint, seen time.Time, timeout time.Duration) {
		if seen.IsZero() {
			return
		}
		exp := seen.Add(timeout)
		if !exp.After(now) {
			return
		}
		if bit < 64 {
			flags[0] |= 1 << bit
		} else if bit < 128 {
			flags[1] |= 1 << (bit - 64)
		}
		if next.IsZero() || exp.Before(next) {
			next = exp
		}
	}
	if want&state.ChangeOrion != 0 {
		check(0, snap.Orion.SeenAt, state.OrionStale)
		check(1, snap.Orion.PackSeenAt, state.OrionStale)
		check(2, snap.Orion.J1772SeenAt, state.OrionStale)
		check(3, snap.Orion.FaultsSeenAt, state.OrionStale)
	}
	if want&state.ChangeCharger != 0 {
		check(4, snap.Charger.SeenAt, state.ChargerStale)
	}
	if want&state.ChangeHyper != 0 {
		check(5, snap.Hyper.SeenAt, state.HyperStale)
	}
	if want&state.ChangeGPS != 0 {
		check(6, snap.GPS.SeenAt, state.GPSStale)
	}
	if want&state.ChangeCells != 0 {
		if cellOnly >= 0 {
			if cellOnly < len(snap.Orion.Cells) && cellOnly < 120 {
				check(7+uint(cellOnly), snap.Orion.Cells[cellOnly].SeenAt, state.CellStale)
			}
		} else {
			for i, cell := range snap.Orion.Cells {
				if i >= 120 {
					break
				}
				check(7+uint(i), cell.SeenAt, state.CellStale)
			}
		}
	}
	return flags, next
}

func staleDiffKinds(prev, cur [2]uint64) state.ChangeKind {
	d0 := prev[0] ^ cur[0]
	d1 := prev[1] ^ cur[1]
	var kind state.ChangeKind
	if d0&0x0F != 0 {
		kind |= state.ChangeOrion
	}
	if d0&(1<<4) != 0 {
		kind |= state.ChangeCharger
	}
	if d0&(1<<5) != 0 {
		kind |= state.ChangeHyper
	}
	if d0&(1<<6) != 0 {
		kind |= state.ChangeGPS
	}
	if (d0&^0x7F) != 0 || d1 != 0 {
		kind |= state.ChangeCells
	}
	return kind
}

func stopTimer(t *time.Timer) {
	if t == nil {
		return
	}
	if !t.Stop() {
		select {
		case <-t.C:
		default:
		}
	}
}

func resetTimer(t *time.Timer, d time.Duration) *time.Timer {
	if t == nil {
		return time.NewTimer(d)
	}
	stopTimer(t)
	t.Reset(d)
	return t
}
