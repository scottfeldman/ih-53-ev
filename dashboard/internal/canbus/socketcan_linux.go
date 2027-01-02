//go:build linux

package canbus

import (
	"encoding/binary"
	"fmt"
	"net"
	"syscall"
	"unsafe"
)

const (
	afCAN   = 29
	sockRaw = 3
	canRaw  = 1
	canMTU  = 16
)

type sockaddrCAN struct {
	Family  uint16
	IfIndex int32
	_       [8]byte
}

type socketBus struct {
	fd int
}

func openSocketCAN(iface string) (Bus, error) {
	ifi, err := net.InterfaceByName(iface)
	if err != nil {
		return nil, fmt.Errorf("can interface %q: %w", iface, err)
	}
	fd, err := syscall.Socket(afCAN, sockRaw, canRaw)
	if err != nil {
		return nil, fmt.Errorf("socket can: %w", err)
	}
	addr := sockaddrCAN{
		Family:  afCAN,
		IfIndex: int32(ifi.Index),
	}
	_, _, errno := syscall.Syscall(
		syscall.SYS_BIND,
		uintptr(fd),
		uintptr(unsafe.Pointer(&addr)),
		unsafe.Sizeof(addr),
	)
	if errno != 0 {
		syscall.Close(fd)
		return nil, fmt.Errorf("bind %s: %w", iface, errno)
	}
	return &socketBus{fd: fd}, nil
}

func (b *socketBus) Receive() (Frame, error) {
	buf := make([]byte, canMTU)
	n, err := syscall.Read(b.fd, buf)
	if err != nil {
		return Frame{}, err
	}
	if n < 8 {
		return Frame{}, fmt.Errorf("short can frame: %d", n)
	}
	canID := binary.LittleEndian.Uint32(buf[0:4])
	dlc := int(buf[4] & 0x0F)
	if dlc > 8 {
		dlc = 8
	}
	if n < 8+dlc {
		dlc = n - 8
	}
	data := make([]byte, dlc)
	copy(data, buf[8:8+dlc])
	return FrameFromRaw(canID, data), nil
}

func (b *socketBus) Close() error {
	return syscall.Close(b.fd)
}
