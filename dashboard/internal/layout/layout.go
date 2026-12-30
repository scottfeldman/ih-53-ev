// Package layout decodes CAN frames from the message layouts in canmap.yaml.
package layout

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
)

// ErrChecksum means the frame matched a layout but its checksum byte is wrong.
var ErrChecksum = errors.New("bad checksum")

// Field is one value in a CAN frame.
//
// With bit set, only width bits (default 1) starting at that bit are read,
// counting from the least significant bit of the byte or word. With is set,
// the value is 1 when the raw bits equal it and 0 otherwise.
type Field struct {
	Name  string   `yaml:"name"`
	Byte  int      `yaml:"byte"`
	Type  string   `yaml:"type"` // u8, i8, u16, i16
	Bit   *int     `yaml:"bit"`
	Width int      `yaml:"width"`
	Is    *int     `yaml:"is"`
	Scale float64  `yaml:"scale"`
	Add   float64  `yaml:"add"`
	Unit  string   `yaml:"unit"`
	Names []string `yaml:"names"` // text for values 0, 1, 2… ({field:name} in format)
	Fault string   `yaml:"fault"` // the bit is a trouble code; this is its description
}

// Message is the layout of one CAN ID.
type Message struct {
	ID       uint32  `yaml:"id"`
	Ext      bool    `yaml:"ext"`      // 29-bit ID
	RateMS   int     `yaml:"rate_ms"`  // informational
	Endian   string  `yaml:"endian"`   // be or le
	Checksum bool    `yaml:"checksum"` // verify byte 7 = ID + 8 + bytes 0-6
	Format   string  `yaml:"format"`   // CAN tab text, e.g. "pack {pack_v:.1f} V"
	Fields   []Field `yaml:"fields"`

	parts []part
}

// part is literal text, a field printed with verb ("name" = Field.Names), or
// the codes of all active faults (verb "faults").
type part struct {
	text  string
	field *Field
	verb  string
}

// Normalize fills defaults and validates the layout. known lists the field
// names the caller understands, so a misspelled name is an error.
func (m *Message) Normalize(defaultEndian string, known []string) error {
	if m.ID == 0 {
		return errors.New("message without an id")
	}
	if m.Endian == "" {
		m.Endian = defaultEndian
	}
	if m.Endian != "be" && m.Endian != "le" {
		return fmt.Errorf("message 0x%X: endian must be be or le", m.ID)
	}
	seen := map[string]bool{}
	for i := range m.Fields {
		f := &m.Fields[i]
		if f.Fault != "" && f.Bit == nil {
			return fmt.Errorf("message 0x%X: %s: fault needs bit", m.ID, f.Name)
		}
		if f.Fault == "" && !contains(known, f.Name) {
			return fmt.Errorf("message 0x%X: unknown field %q", m.ID, f.Name)
		}
		if seen[f.Name] {
			return fmt.Errorf("message 0x%X: duplicate field %q", m.ID, f.Name)
		}
		seen[f.Name] = true
		if err := f.normalize(); err != nil {
			return fmt.Errorf("message 0x%X: %s: %w", m.ID, f.Name, err)
		}
	}
	if err := m.parseFormat(); err != nil {
		return fmt.Errorf("message 0x%X: format: %w", m.ID, err)
	}
	return nil
}

func (f *Field) normalize() error {
	size := f.size()
	if size == 0 {
		return fmt.Errorf("unknown type %q", f.Type)
	}
	if f.Byte < 0 || f.Byte+size > 8 {
		return fmt.Errorf("byte %d is outside the frame", f.Byte)
	}
	if f.Bit == nil && f.Width != 0 {
		return errors.New("width needs bit")
	}
	if f.Bit != nil {
		if f.Width == 0 {
			f.Width = 1
		}
		if f.Type[0] != 'u' {
			return errors.New("bit needs an unsigned type")
		}
		if *f.Bit < 0 || f.Width < 0 || *f.Bit+f.Width > size*8 {
			return fmt.Errorf("bit %d width %d does not fit in %s", *f.Bit, f.Width, f.Type)
		}
	}
	if f.Scale == 0 {
		f.Scale = 1
	}
	return nil
}

func (f *Field) size() int {
	switch f.Type {
	case "u8", "i8":
		return 1
	case "u16", "i16":
		return 2
	}
	return 0
}

func (m *Message) parseFormat() error {
	m.parts = nil
	rest := m.Format
	for rest != "" {
		open := strings.IndexByte(rest, '{')
		if open < 0 {
			m.parts = append(m.parts, part{text: rest})
			return nil
		}
		end := strings.IndexByte(rest[open:], '}')
		if end < 0 {
			return errors.New("missing }")
		}
		name, verb, _ := strings.Cut(rest[open+1:open+end], ":")
		if name == "faults" {
			m.parts = append(m.parts, part{text: rest[:open]}, part{verb: "faults"})
			rest = rest[open+end+1:]
			continue
		}
		field := m.field(name)
		if field == nil {
			return fmt.Errorf("no field %q in this message", name)
		}
		if verb == "" {
			verb = "d"
		}
		if verb != "name" && !strings.ContainsAny(verb[len(verb)-1:], "fdX") {
			return fmt.Errorf("%s: unknown format %q", name, verb)
		}
		m.parts = append(m.parts, part{text: rest[:open]}, part{field: field, verb: verb})
		rest = rest[open+end+1:]
	}
	return nil
}

func (m *Message) field(name string) *Field {
	for i := range m.Fields {
		if m.Fields[i].Name == name {
			return &m.Fields[i]
		}
	}
	return nil
}

// Decode returns the value of every field, keyed by name.
func (m *Message) Decode(data []byte) (map[string]float64, error) {
	if m.Checksum {
		if len(data) < 8 {
			return nil, errors.New("short frame")
		}
		sum := int(m.ID) + 8
		for _, b := range data[:7] {
			sum += int(b)
		}
		if byte(sum&0xFF) != data[7] {
			return nil, ErrChecksum
		}
	}
	vals := make(map[string]float64, len(m.Fields))
	for i := range m.Fields {
		f := &m.Fields[i]
		v, err := f.read(data, m.Endian)
		if err != nil {
			return nil, err
		}
		vals[f.Name] = v
	}
	return vals, nil
}

func (f *Field) read(data []byte, endian string) (float64, error) {
	size := f.size()
	if f.Byte+size > len(data) {
		return 0, fmt.Errorf("%s: short frame", f.Name)
	}
	var raw int
	b := data[f.Byte : f.Byte+size]
	switch {
	case size == 1:
		raw = int(b[0])
	case endian == "le":
		raw = int(binary.LittleEndian.Uint16(b))
	default:
		raw = int(binary.BigEndian.Uint16(b))
	}
	switch f.Type {
	case "i8":
		raw = int(int8(raw))
	case "i16":
		raw = int(int16(raw))
	}
	if f.Bit != nil {
		raw = raw >> *f.Bit & (1<<f.Width - 1)
	}
	if f.Is != nil {
		if raw == *f.Is {
			return 1, nil
		}
		return 0, nil
	}
	return float64(raw)*f.Scale + f.Add, nil
}

// HasFaults reports whether any field is a trouble code.
func (m *Message) HasFaults() bool {
	for i := range m.Fields {
		if m.Fields[i].Fault != "" {
			return true
		}
	}
	return false
}

// Faults returns the trouble code fields that are set in vals.
func (m *Message) Faults(vals map[string]float64) []Field {
	var out []Field
	for _, f := range m.Fields {
		if f.Fault != "" && vals[f.Name] != 0 {
			out = append(out, f)
		}
	}
	return out
}

// Describe renders a frame as the message's format text for the CAN tab.
func (m *Message) Describe(data []byte) string {
	vals, err := m.Decode(data)
	if errors.Is(err, ErrChecksum) {
		return err.Error()
	}
	if err != nil {
		return ""
	}
	var out strings.Builder
	for _, p := range m.parts {
		if p.verb == "faults" {
			codes := []string{}
			for _, f := range m.Faults(vals) {
				codes = append(codes, f.Name)
			}
			if len(codes) == 0 {
				codes = append(codes, "none")
			}
			out.WriteString(strings.Join(codes, " "))
			continue
		}
		if p.field == nil {
			out.WriteString(p.text)
			continue
		}
		v := vals[p.field.Name]
		switch {
		case p.verb == "name":
			if i := int(v); i >= 0 && i < len(p.field.Names) {
				out.WriteString(p.field.Names[i])
			} else {
				out.WriteString("?")
			}
		case strings.HasSuffix(p.verb, "f"):
			fmt.Fprintf(&out, "%"+p.verb, v)
		default:
			fmt.Fprintf(&out, "%"+p.verb, int(math.Round(v)))
		}
	}
	return strings.TrimRight(out.String(), " ")
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
