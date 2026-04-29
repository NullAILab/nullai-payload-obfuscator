package obfuscator

import (
	"fmt"
	"strconv"
)

// Caesar encodes bytes by adding a fixed shift value (mod 256).
//
// In the classical Caesar cipher the shift is applied to letters only;
// here it applies to raw bytes so it works on arbitrary binary data.
// The name is a historical nod — byte-rotation appears in real-world
// obfuscated loaders alongside XOR.
type Caesar struct {
	shift byte
}

// NewCaesar creates a Caesar obfuscator. param is a decimal shift in [0,255].
// If empty, defaults to 13 (ROT-13 equivalent for bytes).
func NewCaesar(param string) (Obfuscator, error) {
	if param == "" {
		param = "13"
	}
	n, err := strconv.ParseUint(param, 10, 16)
	if err != nil {
		return nil, fmt.Errorf("caesar: invalid shift %q: must be 0–255", param)
	}
	return &Caesar{shift: byte(n % 256)}, nil
}

func (c *Caesar) Name() string { return "caesar" }

func (c *Caesar) Encode(data []byte) ([]byte, error) {
	out := make([]byte, len(data))
	for i, b := range data {
		out[i] = b + c.shift
	}
	return out, nil
}

func (c *Caesar) Decode(data []byte) ([]byte, error) {
	out := make([]byte, len(data))
	for i, b := range data {
		out[i] = b - c.shift
	}
	return out, nil
}

// Shift returns the byte shift value (for stub generation).
func (c *Caesar) Shift() byte { return c.shift }

func init() {
	Register("caesar", func(param string) (Obfuscator, error) { return NewCaesar(param) })
}
