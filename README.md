# Payload Obfuscation Engine

![Go](https://img.shields.io/badge/Go-1.21%2B-blue?logo=go)
![Tests](https://img.shields.io/badge/tests-49%20passing-brightgreen)
![License](https://img.shields.io/badge/license-MIT%20%2B%20Responsible%20Use-blue)

Security researchers and malware analysts spend significant time understanding how attackers hide payloads from signature-based detection. This engine implements six composable encoding techniques — XOR, Caesar byte rotation, Base64, zlib compression, byte reversal, and UUID-array encoding — that can be stacked into multi-layer pipelines via a simple comma-separated spec. It also generates self-contained decoder stubs in Go, Python, and Bash, showing exactly how a loader would reconstruct the original payload in memory. The goal is to help defenders recognise obfuscation patterns and understand what they are looking for in suspicious binaries.

## Features

- **Six encoding techniques**: XOR (single or multi-byte key), Caesar byte rotation, Base64 (standard + URL-safe), zlib compression, byte reversal, UUID-array encoding
- **Composable pipeline**: chain any combination with a spec string — `zlib,xor=deadbeef,b64`
- **Decoder stub generator**: outputs a standalone Go, Python, or Bash program embedding the encoded payload and the decode logic — mirrors how real loaders are structured
- **Symmetric encode/decode**: every technique implements a round-trip interface; `Decode(Encode(data)) == data`
- **CLI**: `encode`, `decode`, `stub`, `list` subcommands; pipe-friendly stdin/stdout

## Tech Stack

| Component | Technology |
|-----------|------------|
| Language | Go 1.21+ |
| Compression | `compress/zlib` (stdlib) |
| Encoding | `encoding/base64`, `encoding/hex` (stdlib) |
| Stub generation | `text/template` (stdlib) |
| Testing | `go test` |

## Project Structure

```
24-payload-obfuscation-engine/
├── pkg/
│   ├── obfuscator/
│   │   ├── obfuscator.go    # Obfuscator interface + registry
│   │   ├── xor.go           # XOR encoding
│   │   ├── caesar.go        # Byte rotation
│   │   ├── b64.go           # Base64 (std + URL-safe)
│   │   ├── compress.go      # zlib compression
│   │   ├── reverse.go       # Byte reversal
│   │   ├── uuid.go          # UUID-array encoding
│   │   ├── chain.go         # Pipeline combiner
│   │   └── *_test.go        # 42 technique tests
│   └── stub/
│       ├── stub.go          # Decoder stub generator
│       └── stub_test.go     # 7 stub tests
├── cmd/
│   └── obfuscate/
│       └── main.go          # CLI entry point
├── examples/
│   └── sample.txt
├── docs/
│   └── NOTES.md
└── go.mod
```

## Quick Start

```bash
git clone https://github.com/NullAILab/nullai-payload-obfuscator.git
cd nullai-payload-obfuscator

go test ./pkg/...

go build -o obfuscate ./cmd/obfuscate

# List available techniques
./obfuscate list

# Encode a string with XOR key 0x41
echo -n "Hello, World!" | ./obfuscate encode -t xor=41

# Encode with a three-step pipeline
echo -n "Hello, World!" | ./obfuscate encode -t zlib,xor=deadbeef,b64

# Decode it back
echo -n "Hello, World!" | ./obfuscate encode -t xor=41 | ./obfuscate decode -t xor=41

# Generate a Python decoder stub
echo -n "Hello, World!" | ./obfuscate encode -t xor=41 | ./obfuscate stub -t xor=41 -l python
```

## CLI Reference

### `list` — Show available techniques

```
./obfuscate list

Available obfuscation techniques:

  b64        Base64 standard         (no param needed)
  b64url     Base64 URL-safe         (no param needed)
  caesar     Byte rotation           (param: decimal shift 0-255, e.g. caesar=13)
  reverse    Reverse byte order      (no param needed)
  uuid       UUID-array encoding     (no param needed)
  xor        XOR with repeating key  (param: hex key, e.g. xor=41 or xor=deadbeef)
  zlib       zlib deflate compress   (no param needed)
```

### `encode` / `decode`

```
./obfuscate encode -t SPEC [-i FILE] [-o FILE] [-raw]
./obfuscate decode -t SPEC [-i FILE] [-o FILE] [-raw]
```

Output is hex by default. Use `-raw` for binary output.

```bash
# XOR with single-byte key (A XOR 0x41 = 0x00)
echo -n "AAAA" | ./obfuscate encode -t xor=41
# 00000000

# Three-layer pipeline
echo -n "Confidential data" | ./obfuscate encode -t zlib,xor=FF,b64

# Decode in reverse
echo "..." | ./obfuscate decode -t zlib,xor=FF,b64
```

### `stub` — Generate a decoder stub

```
./obfuscate stub -t SPEC -l LANG [-i FILE] [-o FILE]
```

Embeds the encoded payload and prints the decoded result when the stub is executed:

```bash
echo -n "Hello, World!" | ./obfuscate encode -t xor=41 \
  | ./obfuscate stub -t xor=41 -l go -o decoder.go
go run decoder.go
# Decoded 13 bytes: 48656c6c6f2c20576f726c6421
```

## Encoding Techniques

### XOR — `xor=<hex_key>`

Every byte XOR'd with a repeating key. The same operation both encodes and decodes (XOR is its own inverse). Most common primitive in shellcode loaders.

```
key  = 0x41
data = 0x48 0x65 0x6C 0x6C 0x6F  ("Hello")
enc  = 0x09 0x24 0x2D 0x2D 0x2E
```

### Caesar — `caesar=<shift>`

Each byte shifted by a fixed amount (mod 256). Decode subtracts the same shift.

### Base64 — `b64` / `b64url`

Wraps binary as printable ASCII. Commonly layered over XOR to produce clean-looking strings that bypass binary-pattern scanners.

### zlib — `zlib`

Deflate compression. High-entropy output defeats byte-pattern matching; also reduces payload size.

### Reverse — `reverse`

Flips byte order. Self-inverse. Used in combination chains to change the binary fingerprint without adding a key.

### UUID Array — `uuid`

Encodes bytes as a JSON array of UUID-formatted strings (16 bytes per UUID). The result looks like a GUID configuration list — plausible to a casual reviewer.

```json
["48656c6c-6f2c-2057-6f72-6c6421000000"]
```

## Composing Pipelines

Techniques are applied left-to-right on encode and right-to-left on decode:

```
Encode: data → zlib → xor=AA → b64 → output
Decode: output → b64 → xor=AA → zlib → data
```

The `Chain` struct in `pkg/obfuscator/chain.go` handles this automatically.

## Using as a Library

```go
import "github.com/NullAILab/nullai-payload-obfuscator/pkg/obfuscator"

// Single technique
ob, _ := obfuscator.NewXOR("deadbeef")
encoded, _ := ob.Encode([]byte("payload"))
decoded, _ := ob.Decode(encoded)

// Pipeline
chain, _ := obfuscator.NewChain("zlib,xor=AA,b64")
encoded, _ = chain.Encode([]byte("payload"))
decoded, _ = chain.Decode(encoded)
```

## Running Tests

```bash
go test ./pkg/... -v
# 49 tests, 0 failures
```

## Responsible Use

This tool is built for **security education and defensive research** — understanding how obfuscation works is essential for detection engineers, malware analysts, and red teamers operating within authorised engagements.

- Do **not** use this tool to obfuscate malware or payloads intended for unauthorised use on systems you do not own
- The decoder stubs are educational demonstrations — they decode and print bytes; they do not execute code
- If you are a defender, use this tool to generate obfuscated test cases for your detection pipeline; red teamers should use it only within the scope of a signed engagement

## License

MIT License + Responsible Use Guidelines. See [LICENSE](LICENSE) for full terms.
