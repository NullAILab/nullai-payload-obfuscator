package obfuscator

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
)

// Compress applies zlib deflate compression.
//
// Compressed payloads have very high entropy — they look like random bytes —
// which makes them harder for signature-based scanners to match against known
// patterns. Compression is commonly chained before XOR in loader stubs:
// Compress → XOR → embed; then in the loader: XOR → Decompress → execute.
type Compress struct{}

// NewCompress creates a Compress obfuscator (no parameters).
func NewCompress(_ string) (Obfuscator, error) {
	return &Compress{}, nil
}

func (c *Compress) Name() string { return "zlib" }

func (c *Compress) Encode(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	w, err := zlib.NewWriterLevel(&buf, zlib.BestCompression)
	if err != nil {
		return nil, fmt.Errorf("zlib: create writer: %w", err)
	}
	if _, err := w.Write(data); err != nil {
		return nil, fmt.Errorf("zlib: write: %w", err)
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("zlib: close: %w", err)
	}
	return buf.Bytes(), nil
}

func (c *Compress) Decode(data []byte) ([]byte, error) {
	r, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("zlib: create reader: %w", err)
	}
	defer r.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("zlib: decompress: %w", err)
	}
	return out, nil
}

func init() {
	Register("zlib", func(param string) (Obfuscator, error) { return NewCompress(param) })
}
