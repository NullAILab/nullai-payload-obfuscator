package obfuscator

import (
	"bytes"
	"testing"
)

func TestCompress_RoundTrip(t *testing.T) {
	ob, err := NewCompress("")
	if err != nil {
		t.Fatal(err)
	}
	original := []byte("AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA")
	encoded, err := ob.Encode(original)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := ob.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(decoded, original) {
		t.Errorf("roundtrip failed")
	}
}

func TestCompress_OutputSmallerForRepetitive(t *testing.T) {
	ob, _ := NewCompress("")
	original := bytes.Repeat([]byte("ABCDE"), 100)
	encoded, _ := ob.Encode(original)
	if len(encoded) >= len(original) {
		t.Errorf("expected compressed output to be smaller: got %d, original %d",
			len(encoded), len(original))
	}
}

func TestCompress_EmptyInput(t *testing.T) {
	ob, _ := NewCompress("")
	enc, err := ob.Encode([]byte{})
	if err != nil {
		t.Fatal(err)
	}
	dec, err := ob.Decode(enc)
	if err != nil {
		t.Fatal(err)
	}
	if len(dec) != 0 {
		t.Errorf("expected empty output, got %d bytes", len(dec))
	}
}

func TestCompress_BinaryData(t *testing.T) {
	ob, _ := NewCompress("")
	original := make([]byte, 512)
	for i := range original {
		original[i] = byte(i % 256)
	}
	enc, _ := ob.Encode(original)
	dec, _ := ob.Decode(enc)
	if !bytes.Equal(dec, original) {
		t.Error("binary data roundtrip failed")
	}
}

func TestCompress_InvalidDecode(t *testing.T) {
	ob, _ := NewCompress("")
	_, err := ob.Decode([]byte("this is not zlib data"))
	if err == nil {
		t.Error("expected error decoding invalid zlib data")
	}
}
