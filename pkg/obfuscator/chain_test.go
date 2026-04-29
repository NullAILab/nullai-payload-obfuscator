package obfuscator

import (
	"bytes"
	"testing"
)

func TestChain_SingleStep(t *testing.T) {
	c, err := NewChain("xor=41")
	if err != nil {
		t.Fatal(err)
	}
	original := []byte("Hello")
	enc, _ := c.Encode(original)
	dec, _ := c.Decode(enc)
	if !bytes.Equal(dec, original) {
		t.Errorf("single-step chain roundtrip failed")
	}
}

func TestChain_ThreeSteps(t *testing.T) {
	c, err := NewChain("caesar=7,xor=AA,b64")
	if err != nil {
		t.Fatal(err)
	}
	original := []byte("Payload data 1234")
	enc, _ := c.Encode(original)
	dec, _ := c.Decode(enc)
	if !bytes.Equal(dec, original) {
		t.Errorf("three-step chain roundtrip failed: got %q want %q", dec, original)
	}
}

func TestChain_ZlibXorB64(t *testing.T) {
	c, err := NewChain("zlib,xor=deadbeef,b64")
	if err != nil {
		t.Fatal(err)
	}
	original := bytes.Repeat([]byte("ABCDE"), 20)
	enc, _ := c.Encode(original)
	dec, _ := c.Decode(enc)
	if !bytes.Equal(dec, original) {
		t.Error("zlib+xor+b64 chain roundtrip failed")
	}
}

func TestChain_EncodedDiffersFromOriginal(t *testing.T) {
	c, _ := NewChain("xor=41")
	original := []byte("Test payload")
	enc, _ := c.Encode(original)
	if bytes.Equal(enc, original) {
		t.Error("encoded output should differ from original")
	}
}

func TestChain_EmptySpec(t *testing.T) {
	c, err := NewChain("")
	if err != nil {
		t.Fatal(err)
	}
	if c.Len() != 0 {
		t.Error("empty spec should produce empty chain")
	}
}

func TestChain_UnknownTechnique(t *testing.T) {
	_, err := NewChain("nosuchtech")
	if err == nil {
		t.Error("expected error for unknown technique")
	}
}

func TestChain_ReversePlusXor(t *testing.T) {
	c, err := NewChain("reverse,xor=FF")
	if err != nil {
		t.Fatal(err)
	}
	original := []byte{0x01, 0x02, 0x03, 0x04}
	enc, _ := c.Encode(original)
	dec, _ := c.Decode(enc)
	if !bytes.Equal(dec, original) {
		t.Errorf("reverse+xor roundtrip failed: got %v, want %v", dec, original)
	}
}

func TestChain_Len(t *testing.T) {
	c, _ := NewChain("xor=41,b64,caesar=3")
	if c.Len() != 3 {
		t.Errorf("expected Len()=3, got %d", c.Len())
	}
}

func TestRegistry_GetUnknown(t *testing.T) {
	_, err := Get("doesnotexist", "")
	if err == nil {
		t.Error("expected error for unknown technique name")
	}
}

func TestRegistry_Names(t *testing.T) {
	names := Names()
	if len(names) == 0 {
		t.Error("expected at least one registered technique")
	}
	seen := map[string]bool{}
	for _, n := range names {
		if seen[n] {
			t.Errorf("duplicate name: %q", n)
		}
		seen[n] = true
	}
}
