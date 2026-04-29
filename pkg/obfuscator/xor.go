package obfuscator

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// XOR encodes bytes by XOR-ing every byte with a repeating key.
// The key can be a single byte or a multi-byte sequence.
//
// This is the most common obfuscation primitive in shellcode loaders:
// the payload is stored XOR-encoded; the loader XORs it back in memory
// immediately before execution. AV scanners must know the key to see
// the original bytes.
type XOR struct {
	key []byte
}

// NewXOR creates an XOR obfuscator. param is a hex string representing
// the key (e.g. "41", "deadbeef", or "0x41"). If empty, defaults to 0xAA.
func NewXOR(param string) (Obfuscator, error) {
	if param == "" {
		param = "AA"
	}
	param = strings.TrimPrefix(strings.TrimPrefix(param, "0x"), "0X")
	if len(param)%2 != 0 {
		param = "0" + param
	}
	key, err := hex.DecodeString(param)
	if err != nil {
		return nil, fmt.Errorf("xor: invalid key %q: %w", param, err)
	}
	if len(key) == 0 {
		return nil, fmt.Errorf("xor: key must not be empty")
	}
	return &XOR{key: key}, nil
}

func (x *XOR) Name() string { return "xor" }

func (x *XOR) Encode(data []byte) ([]byte, error) {
	return x.apply(data), nil
}

func (x *XOR) Decode(data []byte) ([]byte, error) {
	return x.apply(data), nil // XOR is its own inverse
}

func (x *XOR) apply(data []byte) []byte {
	out := make([]byte, len(data))
	for i, b := range data {
		out[i] = b ^ x.key[i%len(x.key)]
	}
	return out
}

// Key returns the XOR key (for stub generation).
func (x *XOR) Key() []byte { return x.key }

func init() {
	Register("xor", func(param string) (Obfuscator, error) { return NewXOR(param) })
}
