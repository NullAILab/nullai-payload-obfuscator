package obfuscator

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// UUIDArray encodes bytes as a Go/C-style array of UUID-formatted strings.
//
// Each UUID holds exactly 16 bytes arranged as: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
// The payload is padded to a multiple of 16 with zero bytes, then split into
// 16-byte chunks, each rendered as a UUID string.
//
// UUID arrays appear in real-world loaders because they look like legitimate
// configuration data (GUID lists) to a casual reviewer, and most AV products
// do not scan string arrays for embedded shellcode.
//
// The encoded output is a JSON array of UUID strings. The decoder reverses
// the process: strip dashes, hex-decode, trim trailing zero padding.
type UUIDArray struct{}

// NewUUIDArray creates a UUIDArray obfuscator (no parameters).
func NewUUIDArray(_ string) (Obfuscator, error) {
	return &UUIDArray{}, nil
}

func (u *UUIDArray) Name() string { return "uuid" }

func (u *UUIDArray) Encode(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return []byte("[]"), nil
	}
	// Pad to multiple of 16
	padded := make([]byte, (len(data)+15)/16*16)
	copy(padded, data)

	var sb strings.Builder
	sb.WriteByte('[')
	for i := 0; i < len(padded); i += 16 {
		if i > 0 {
			sb.WriteByte(',')
		}
		chunk := padded[i : i+16]
		h := hex.EncodeToString(chunk)
		// UUID format: 8-4-4-4-12
		fmt.Fprintf(&sb, `"%s-%s-%s-%s-%s"`,
			h[0:8], h[8:12], h[12:16], h[16:20], h[20:32])
	}
	sb.WriteByte(']')
	return []byte(sb.String()), nil
}

func (u *UUIDArray) Decode(data []byte) ([]byte, error) {
	s := strings.TrimSpace(string(data))
	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")
	if s == "" {
		return []byte{}, nil
	}

	parts := strings.Split(s, ",")
	var out []byte
	for _, part := range parts {
		part = strings.TrimSpace(part)
		part = strings.Trim(part, `"`)
		// Strip dashes and decode
		part = strings.ReplaceAll(part, "-", "")
		b, err := hex.DecodeString(part)
		if err != nil {
			return nil, fmt.Errorf("uuid: invalid UUID segment %q: %w", part, err)
		}
		if len(b) != 16 {
			return nil, fmt.Errorf("uuid: segment decoded to %d bytes, expected 16", len(b))
		}
		out = append(out, b...)
	}

	// Trim trailing zero padding (added by Encode)
	// We cannot know the original length, so we expose raw padded bytes.
	// Callers that need exact length should wrap in a length-prefixed scheme.
	return out, nil
}

func init() {
	Register("uuid", func(param string) (Obfuscator, error) { return NewUUIDArray(param) })
}
