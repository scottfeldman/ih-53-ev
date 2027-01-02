package canbus

import (
	"errors"
	"fmt"
)

// Frame is a SocketCAN-compatible CAN frame.
type Frame struct {
	ID   uint32
	Data []byte
	Ext  bool // 29-bit extended ID
}

const (
	canEFFFlag = 0x80000000 // extended frame format
	canEFFMask = 0x1FFFFFFF
	canSFFMask = 0x000007FF
)

// Bus is a listen-only SocketCAN interface.
type Bus interface {
	Receive() (Frame, error)
	Close() error
}

// DecodeCANID unpacks SocketCAN can_id.
func DecodeCANID(canID uint32) (id uint32, ext bool) {
	ext = canID&canEFFFlag != 0
	if ext {
		return canID & canEFFMask, true
	}
	return canID & canSFFMask, false
}

// FrameFromRaw builds a Frame from SocketCAN wire fields.
func FrameFromRaw(canID uint32, data []byte) Frame {
	id, ext := DecodeCANID(canID)
	d := make([]byte, len(data))
	copy(d, data)
	return Frame{ID: id, Data: d, Ext: ext}
}

var ErrNotSocketCAN = errors.New("socketcan only available on linux")

// Open opens a SocketCAN interface (linux) or returns ErrNotSocketCAN.
func Open(iface string) (Bus, error) {
	return openSocketCAN(iface)
}

func FormatFrame(f Frame) string {
	kind := "S"
	if f.Ext {
		kind = "E"
	}
	return fmt.Sprintf("%s %03X [%d] %X", kind, f.ID, len(f.Data), f.Data)
}
