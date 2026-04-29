package obfuscator

import (
	"bytes"
	"testing"
)

func TestReverse_RoundTrip(t *testing.T) {
	ob, _ := NewReverse("")
	original := []byte("Hello, World!")
	enc, _ := ob.Encode(original)
	dec, _ := ob.Decode(enc)
	if !bytes.Equal(dec, original) {
		t.Errorf("roundtrip failed: got %q, want %q", dec, original)
	}
}

func TestReverse_ActuallyReversed(t *testing.T) {
	ob, _ := NewReverse("")
	enc, _ := ob.Encode([]byte{1, 2, 3})
	want := []byte{3, 2, 1}
	if !bytes.Equal(enc, want) {
		t.Errorf("got %v, want %v", enc, want)
	}
}

func TestReverse_SingleByte(t *testing.T) {
	ob, _ := NewReverse("")
	enc, _ := ob.Encode([]byte{0xAB})
	if !bytes.Equal(enc, []byte{0xAB}) {
		t.Error("single byte should be unchanged")
	}
}

func TestReverse_Empty(t *testing.T) {
	ob, _ := NewReverse("")
	enc, _ := ob.Encode([]byte{})
	if len(enc) != 0 {
		t.Error("empty should stay empty")
	}
}
