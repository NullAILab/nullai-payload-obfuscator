// Package stub generates self-contained decoder programs from encoded payloads.
//
// A stub is a small program that contains the encoded payload as a literal
// and, when run, decodes it back to the original bytes (printing the result
// or writing it to a file). This demonstrates how loaders embed and decode
// obfuscated shellcode — for educational and defensive analysis purposes.
package stub

import (
	"encoding/hex"
	"fmt"
	"strings"
	"text/template"
	"bytes"
)

// Lang identifies the target language of a generated stub.
type Lang string

const (
	LangGo     Lang = "go"
	LangPython Lang = "python"
	LangBash   Lang = "bash"
)

// Params holds everything the template needs to render a stub.
type Params struct {
	Pipeline    string // human description of the decode steps
	EncodedHex  string // hex representation of the encoded payload
	EncodedB64  string // base64 representation (for text-friendly stubs)
	RawBytes    string // Go-style byte literal: 0xAA, 0xBB, ...
	XORKey      string // hex key, if XOR is the sole technique
	CaesarShift int    // shift value, if Caesar is the sole technique
	Technique   string // primary technique name
}

// BuildParams populates a Params struct from an encoded payload and description.
func BuildParams(encoded []byte, pipeline, technique string, xorKey []byte, caesarShift byte) Params {
	rawBytes := make([]string, len(encoded))
	for i, b := range encoded {
		rawBytes[i] = fmt.Sprintf("0x%02x", b)
	}
	return Params{
		Pipeline:    pipeline,
		EncodedHex:  hex.EncodeToString(encoded),
		RawBytes:    strings.Join(rawBytes, ", "),
		XORKey:      hex.EncodeToString(xorKey),
		CaesarShift: int(caesarShift),
		Technique:   technique,
	}
}

// Render generates a decoder stub in the requested language.
func Render(lang Lang, p Params) (string, error) {
	var tmplStr string
	switch lang {
	case LangGo:
		tmplStr = goStubTemplate
	case LangPython:
		tmplStr = pythonStubTemplate
	case LangBash:
		tmplStr = bashStubTemplate
	default:
		return "", fmt.Errorf("stub: unknown language %q", lang)
	}

	tmpl, err := template.New("stub").Parse(tmplStr)
	if err != nil {
		return "", fmt.Errorf("stub: template parse error: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, p); err != nil {
		return "", fmt.Errorf("stub: template execute error: %w", err)
	}
	return buf.String(), nil
}

// ─── Go stub ─────────────────────────────────────────────────────────────────

const goStubTemplate = `// AUTO-GENERATED decoder stub — NullAI Lab payload-obfuscation-engine
// Pipeline: {{.Pipeline}}
// This stub decodes the embedded payload and prints it as hex.
// Replace the final fmt.Printf with your own handler.
package main

import (
	"encoding/hex"
	"fmt"
)

func main() {
	encoded := []byte{ {{.RawBytes}} }
	decoded := decode(encoded)
	fmt.Printf("Decoded %d bytes:\n%s\n", len(decoded), hex.EncodeToString(decoded))
}

func decode(data []byte) []byte {
	{{if eq .Technique "xor" -}}
	key, _ := hex.DecodeString("{{.XORKey}}")
	out := make([]byte, len(data))
	for i, b := range data {
		out[i] = b ^ key[i%len(key)]
	}
	return out
	{{- else if eq .Technique "caesar" -}}
	out := make([]byte, len(data))
	for i, b := range data {
		out[i] = b - {{.CaesarShift}}
	}
	return out
	{{- else -}}
	// Multi-step pipeline: {{.Pipeline}}
	// Implement each step in reverse order.
	return data
	{{- end}}
}
`

// ─── Python stub ─────────────────────────────────────────────────────────────

const pythonStubTemplate = `#!/usr/bin/env python3
# AUTO-GENERATED decoder stub — NullAI Lab payload-obfuscation-engine
# Pipeline: {{.Pipeline}}

import binascii

ENCODED = bytes.fromhex("{{.EncodedHex}}")

def decode(data: bytes) -> bytes:
{{- if eq .Technique "xor"}}
    key = bytes.fromhex("{{.XORKey}}")
    return bytes(b ^ key[i % len(key)] for i, b in enumerate(data))
{{- else if eq .Technique "caesar"}}
    return bytes((b - {{.CaesarShift}}) % 256 for b in data)
{{- else}}
    # Multi-step pipeline: {{.Pipeline}}
    # Implement each decode step in reverse order here.
    return data
{{- end}}

if __name__ == "__main__":
    result = decode(ENCODED)
    print(f"Decoded {len(result)} bytes:")
    print(binascii.hexlify(result).decode())
`

// ─── Bash stub ────────────────────────────────────────────────────────────────

const bashStubTemplate = `#!/usr/bin/env bash
# AUTO-GENERATED decoder stub — NullAI Lab payload-obfuscation-engine
# Pipeline: {{.Pipeline}}
# Requires: python3

ENCODED="{{.EncodedHex}}"

python3 - <<'EOF'
import sys, binascii

encoded = bytes.fromhex("{{.EncodedHex}}")

{{- if eq .Technique "xor"}}
key = bytes.fromhex("{{.XORKey}}")
decoded = bytes(b ^ key[i % len(key)] for i, b in enumerate(encoded))
{{- else if eq .Technique "caesar"}}
decoded = bytes((b - {{.CaesarShift}}) % 256 for b in encoded)
{{- else}}
# Pipeline: {{.Pipeline}} — implement decode steps in reverse
decoded = encoded
{{- end}}

print(f"Decoded {len(decoded)} bytes: {binascii.hexlify(decoded).decode()}")
EOF
`
