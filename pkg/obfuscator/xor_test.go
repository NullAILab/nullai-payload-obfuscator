package obfuscator

import (
	"bytes"
	"testing"
)

func TestXOR_RoundTrip(t *testing.T) {
	ob, err := NewXOR("41")
	if err != nil {
		t.Fatal(err)
	}
	original := []byte("Hello, World!")
	encoded, err := ob.Encode(original)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := ob.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(decoded, original) {
		t.Errorf("roundtrip failed: got %x, want %x", decoded, original)
	}
}

func TestXOR_MultiByteKey(t *testing.T) {
	ob, err := NewXOR("deadbeef")
	if err != nil {
		t.Fatal(err)
	}
	original := []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07}
	encoded, _ := ob.Encode(original)
	decoded, _ := ob.Decode(encoded)
	if !bytes.Equal(decoded, original) {
		t.Errorf("multi-byte key roundtrip failed")
	}
}

func TestXOR_EmptyInput(t *testing.T) {
	ob, _ := NewXOR("41")
	encoded, err := ob.Encode([]byte{})
	if err != nil {
		t.Fatal(err)
	}
	if len(encoded) != 0 {
		t.Errorf("expected empty output for empty input, got %d bytes", len(encoded))
	}
}

func TestXOR_DefaultKey(t *testing.T) {
	ob, err := NewXOR("")
	if err != nil {
		t.Fatalf("NewXOR with empty param should use default key: %v", err)
	}
	data := []byte("test")
	enc, _ := ob.Encode(data)
	dec, _ := ob.Decode(enc)
	if !bytes.Equal(dec, data) {
		t.Errorf("default key roundtrip failed")
	}
}

func TestXOR_InvalidKey(t *testing.T) {
	_, err := NewXOR("notHex!")
	if err == nil {
		t.Error("expected error for invalid hex key")
	}
}

func TestXOR_EncodedDiffersFromOriginal(t *testing.T) {
	ob, _ := NewXOR("FF")
	original := []byte{0x00, 0x01, 0x02}
	encoded, _ := ob.Encode(original)
	if bytes.Equal(encoded, original) {
		t.Error("encoded output should differ from original")
	}
}

func TestXOR_0xPrefixKey(t *testing.T) {
	ob, err := NewXOR("0x41")
	if err != nil {
		t.Fatalf("0x-prefixed key should be accepted: %v", err)
	}
	data := []byte("abc")
	enc, _ := ob.Encode(data)
	dec, _ := ob.Decode(enc)
	if !bytes.Equal(dec, data) {
		t.Error("0x-prefixed key roundtrip failed")
	}
}
