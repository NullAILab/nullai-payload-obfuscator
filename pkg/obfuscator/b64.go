package obfuscator

import (
	"encoding/base64"
	"fmt"
)

// B64 wraps arbitrary bytes in standard Base64 encoding.
//
// Base64 by itself is not obfuscation — it is trivially reversible — but it
// is frequently layered with XOR or Caesar to make the output look like
// innocuous text strings, evading binary-pattern scanners that look for
// consecutive null bytes or high-entropy regions.
//
// param: "std" (default) or "url" for URL-safe alphabet.
type B64 struct {
	enc *base64.Encoding
	id  string
}

// NewB64 creates a Base64 obfuscator.
func NewB64(param string) (Obfuscator, error) {
	switch param {
	case "", "std":
		return &B64{enc: base64.StdEncoding, id: "b64"}, nil
	case "url":
		return &B64{enc: base64.URLEncoding, id: "b64url"}, nil
	default:
		return nil, fmt.Errorf("b64: unknown variant %q (use 'std' or 'url')", param)
	}
}

func (b *B64) Name() string { return b.id }

func (b *B64) Encode(data []byte) ([]byte, error) {
	dst := make([]byte, b.enc.EncodedLen(len(data)))
	b.enc.Encode(dst, data)
	return dst, nil
}

func (b *B64) Decode(data []byte) ([]byte, error) {
	dst := make([]byte, b.enc.DecodedLen(len(data)))
	n, err := b.enc.Decode(dst, data)
	if err != nil {
		return nil, fmt.Errorf("b64: decode error: %w", err)
	}
	return dst[:n], nil
}

func init() {
	Register("b64", func(param string) (Obfuscator, error) { return NewB64(param) })
	Register("b64url", func(param string) (Obfuscator, error) { return NewB64("url") })
}
