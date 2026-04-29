package obfuscator

import (
	"bytes"
	"testing"
)

func TestCaesar_RoundTrip(t *testing.T) {
	ob, err := NewCaesar("13")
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

func TestCaesar_WrapAround(t *testing.T) {
	ob, _ := NewCaesar("1")
	// 0xFF + 1 should wrap to 0x00
	encoded, _ := ob.Encode([]byte{0xFF})
	if encoded[0] != 0x00 {
		t.Errorf("expected 0x00 wrap, got 0x%02x", encoded[0])
	}
	decoded, _ := ob.Decode(encoded)
	if decoded[0] != 0xFF {
		t.Errorf("expected 0xFF on decode, got 0x%02x", decoded[0])
	}
}

func TestCaesar_DefaultShift(t *testing.T) {
	ob, err := NewCaesar("")
	if err != nil {
		t.Fatal(err)
	}
	data := []byte("test")
	enc, _ := ob.Encode(data)
	dec, _ := ob.Decode(enc)
	if !bytes.Equal(dec, data) {
		t.Error("default shift roundtrip failed")
	}
}

func TestCaesar_ZeroShift(t *testing.T) {
	ob, _ := NewCaesar("0")
	data := []byte("abc")
	enc, _ := ob.Encode(data)
	if !bytes.Equal(enc, data) {
		t.Error("zero shift should produce identical output")
	}
}

func TestCaesar_EmptyInput(t *testing.T) {
	ob, _ := NewCaesar("42")
	enc, err := ob.Encode([]byte{})
	if err != nil || len(enc) != 0 {
		t.Error("empty input should produce empty output")
	}
}

func TestCaesar_InvalidParam(t *testing.T) {
	_, err := NewCaesar("notanumber")
	if err == nil {
		t.Error("expected error for non-numeric param")
	}
}
