package stub

import (
	"strings"
	"testing"
)

func sampleParams(technique string) Params {
	return BuildParams(
		[]byte{0xDE, 0xAD, 0xBE, 0xEF},
		technique,
		technique,
		[]byte{0x41},
		0,
	)
}

func TestRender_GoStub_XOR(t *testing.T) {
	p := sampleParams("xor")
	out, err := Render(LangGo, p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "package main") {
		t.Error("go stub should contain 'package main'")
	}
	if !strings.Contains(out, "0xde") {
		t.Error("go stub should contain encoded bytes")
	}
	if !strings.Contains(out, "key[i%len(key)]") {
		t.Error("go stub should contain XOR decode logic")
	}
}

func TestRender_PythonStub_XOR(t *testing.T) {
	p := sampleParams("xor")
	out, err := Render(LangPython, p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "#!/usr/bin/env python3") {
		t.Error("python stub should have shebang")
	}
	if !strings.Contains(out, "deadbeef") {
		// Note: hex of {0xDE, 0xAD, 0xBE, 0xEF} = "deadbeef"
		t.Error("python stub should contain hex payload")
	}
}

func TestRender_BashStub(t *testing.T) {
	p := sampleParams("xor")
	out, err := Render(LangBash, p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "#!/usr/bin/env bash") {
		t.Error("bash stub should have shebang")
	}
	if !strings.Contains(out, "python3") {
		t.Error("bash stub should use python3")
	}
}

func TestRender_CaesarStub(t *testing.T) {
	p := BuildParams([]byte{0xAA, 0xBB}, "caesar", "caesar", nil, 13)
	out, err := Render(LangGo, p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "13") {
		t.Error("go stub should contain caesar shift value")
	}
}

func TestRender_UnknownLang(t *testing.T) {
	_, err := Render(Lang("rust"), sampleParams("xor"))
	if err == nil {
		t.Error("expected error for unknown language")
	}
}

func TestBuildParams_EncodedHex(t *testing.T) {
	p := BuildParams([]byte{0xAB, 0xCD}, "xor", "xor", []byte{0x41}, 0)
	if p.EncodedHex != "abcd" {
		t.Errorf("expected 'abcd', got %q", p.EncodedHex)
	}
}

func TestBuildParams_RawBytes(t *testing.T) {
	p := BuildParams([]byte{0x0A, 0xFF}, "xor", "xor", []byte{}, 0)
	if !strings.Contains(p.RawBytes, "0x0a") {
		t.Errorf("RawBytes should contain 0x0a, got %q", p.RawBytes)
	}
	if !strings.Contains(p.RawBytes, "0xff") {
		t.Errorf("RawBytes should contain 0xff, got %q", p.RawBytes)
	}
}
