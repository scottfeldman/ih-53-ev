package web

import (
	"bufio"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

const uiTick = 500 * time.Millisecond

type sseEvent struct {
	name string
	data string
}

type client struct {
	tab  string
	w    *bufio.Writer
	mu   sync.Mutex
	done chan struct{}
}

func (c *client) sendEvents(events []sseEvent) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, event := range events {
		if err := writeSSE(c.w, event.name, event.data); err != nil {
			c.close()
			return err
		}
	}
	if err := c.w.Flush(); err != nil {
		c.close()
		return err
	}
	return nil
}

func (c *client) close() {
	select {
	case <-c.done:
	default:
		close(c.done)
	}
}

func writeSSE(w *bufio.Writer, name, data string) error {
	if _, err := fmt.Fprintf(w, "event: %s\n", name); err != nil {
		return err
	}
	for _, line := range strings.Split(data, "\n") {
		if _, err := fmt.Fprintf(w, "data: %s\n", line); err != nil {
			return err
		}
	}
	_, err := fmt.Fprint(w, "\n")
	return err
}

type hub struct {
	mu      sync.Mutex
	clients []*client
	shown   View
}

func newHub() *hub {
	return &hub{shown: unshownView()}
}

func (h *hub) add(c *client) {
	h.mu.Lock()
	h.clients = append(h.clients, c)
	h.mu.Unlock()
}

func (h *hub) remove(c *client) {
	h.mu.Lock()
	out := h.clients[:0]
	for _, x := range h.clients {
		if x != c {
			out = append(out, x)
		}
	}
	h.clients = out
	h.mu.Unlock()
}

func (h *hub) remember(curr View) {
	h.mu.Lock()
	if h.shown.canN < 0 {
		h.shown = curr
	}
	h.mu.Unlock()
}

func (h *hub) notify(curr View) {
	h.mu.Lock()
	prev := h.shown
	clients := append([]*client(nil), h.clients...)
	h.mu.Unlock()

	for _, c := range clients {
		events := updateTab(c.tab, prev, curr)
		if len(events) == 0 {
			continue
		}
		if err := c.sendEvents(events); err != nil {
			h.remove(c)
		}
	}

	h.mu.Lock()
	h.shown = curr
	h.mu.Unlock()
}

func (s *Server) uiLoop() {
	ticker := time.NewTicker(uiTick)
	defer ticker.Stop()
	for {
		select {
		case <-s.done:
			return
		case <-ticker.C:
			s.hub.notify(s.currentView())
		}
	}
}

func (s *Server) handleSSE(tab string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/event-stream; charset=utf-8")
		c.Set("Cache-Control", "no-cache, no-store")
		c.Set("Connection", "keep-alive")
		c.Set("X-Accel-Buffering", "no")
		c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
			cl := &client{tab: tab, w: w, done: make(chan struct{})}
			s.hub.add(cl)
			defer s.hub.remove(cl)
			curr := s.currentView()
			if err := cl.sendEvents(updateTab(tab, unshownView(), curr)); err != nil {
				return
			}
			s.hub.remember(curr)
			select {
			case <-cl.done:
			case <-s.done:
			}
		})
		return nil
	}
}
