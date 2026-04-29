package obfuscator

import (
	"strings"
	"testing"
)

func TestUUID_RoundTrip16Bytes(t *testing.T) {
	ob, _ := NewUUIDArray("")
	// Exactly 16 bytes — no padding needed
	original := []byte{
		0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07,
		0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f,
	}
	enc, err := ob.Encode(original)
	if err != nil {
		t.Fatal(err)
	}
	dec, err := ob.Decode(enc)
	if err != nil {
		t.Fatal(err)
	}
	// First 16 bytes should match exactly
	if len(dec) < 16 {
		t.Fatalf("decoded too short: %d bytes", len(dec))
	}
	for i, b := range original {
		if dec[i] != b {
			t.Errorf("byte %d: got 0x%02x, want 0x%02x", i, dec[i], b)
		}
	}
}

func TestUUID_OutputLooksLikeUUIDs(t *testing.T) {
	ob, _ := NewUUIDArray("")
	enc, _ := ob.Encode([]byte("Hello, World!!!"))
	s := string(enc)
	if !strings.HasPrefix(s, "[") || !strings.HasSuffix(s, "]") {
		t.Error("output should be a JSON array")
	}
	// Should contain UUID-format entries with dashes
	if !strings.Contains(s, "-") {
		t.Error("output should contain UUID dashes")
	}
}

func TestUUID_EmptyInput(t *testing.T) {
	ob, _ := NewUUIDArray("")
	enc, err := ob.Encode([]byte{})
	if err != nil {
		t.Fatal(err)
	}
	if string(enc) != "[]" {
		t.Errorf("empty input should produce [], got %q", enc)
	}
	dec, _ := ob.Decode(enc)
	if len(dec) != 0 {
		t.Error("decoded empty array should be empty")
	}
}

func TestUUID_MultipleChunks(t *testing.T) {
	ob, _ := NewUUIDArray("")
	original := make([]byte, 32) // exactly 2 UUIDs
	for i := range original {
		original[i] = byte(i)
	}
	enc, _ := ob.Encode(original)
	s := string(enc)
	// Count commas — 2 UUIDs means 1 comma
	if strings.Count(s, ",") != 1 {
		t.Errorf("expected 1 comma for 2 UUIDs, got: %s", s)
	}
}

func TestUUID_InvalidDecode(t *testing.T) {
	ob, _ := NewUUIDArray("")
	_, err := ob.Decode([]byte(`["not-a-valid-uuid"]`))
	if err == nil {
		t.Error("expected error for invalid UUID segment")
	}
}
