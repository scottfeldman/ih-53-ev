package web

import (
	"fmt"
	"strings"

	"github.com/sfeldma/ih-53-ev/dashboard/internal/state"
)

func formatCANLine(f state.CANFrame) string {
	id := fmt.Sprintf("%03X", f.ID)
	if f.Ext {
		id = fmt.Sprintf("%08X", f.ID)
	}
	var hex strings.Builder
	for i := 0; i < f.Len; i++ {
		if i > 0 {
			hex.WriteByte(' ')
		}
		fmt.Fprintf(&hex, "%02X", f.Data[i])
	}
	return fmt.Sprintf("%s   [%d]  %s", id, f.Len, hex.String())
}
