package obfuscator

import (
	"bytes"
	"testing"
)

func TestB64_RoundTrip(t *testing.T) {
	ob, err := NewB64("")
	if err != nil {
		t.Fatal(err)
	}
	original := []byte("Hello, World!")
	encoded, _ := ob.Encode(original)
	decoded, _ := ob.Decode(encoded)
	if !bytes.Equal(decoded, original) {
		t.Errorf("roundtrip failed: got %q, want %q", decoded, original)
	}
}

func TestB64_URLVariant(t *testing.T) {
	ob, err := NewB64("url")
	if err != nil {
		t.Fatal(err)
	}
	original := []byte{0xFB, 0xFC, 0xFD, 0xFE, 0xFF}
	enc, _ := ob.Encode(original)
	dec, _ := ob.Decode(enc)
	if !bytes.Equal(dec, original) {
		t.Error("URL-safe base64 roundtrip failed")
	}
}

func TestB64_EmptyInput(t *testing.T) {
	ob, _ := NewB64("")
	enc, _ := ob.Encode([]byte{})
	dec, _ := ob.Decode(enc)
	if len(dec) != 0 {
		t.Error("empty input roundtrip should produce empty output")
	}
}

func TestB64_InvalidVariant(t *testing.T) {
	_, err := NewB64("raw")
	if err == nil {
		t.Error("expected error for unknown variant")
	}
}

func TestB64_BinaryData(t *testing.T) {
	ob, _ := NewB64("")
	original := make([]byte, 256)
	for i := range original {
		original[i] = byte(i)
	}
	enc, _ := ob.Encode(original)
	dec, _ := ob.Decode(enc)
	if !bytes.Equal(dec, original) {
		t.Error("binary data roundtrip failed")
	}
}
