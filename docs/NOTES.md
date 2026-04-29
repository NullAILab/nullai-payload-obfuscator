# Design Notes — Payload Obfuscation Engine

## Architecture

The engine is split into three layers:

```
pkg/obfuscator/   ← encoding primitives + pipeline combiner
pkg/stub/         ← decoder stub template renderer
cmd/obfuscate/    ← CLI front-end
```

The CLI contains no business logic — it only parses arguments, calls the
library, and writes output. The library is fully usable without the CLI.

---

## The Obfuscator Interface

```go
type Obfuscator interface {
    Name()           string
    Encode([]byte) ([]byte, error)
    Decode([]byte) ([]byte, error)
}
```

Every technique must be symmetric: `Decode(Encode(data)) == data`. This
invariant is tested for all six techniques. The chain relies on this
property to reverse the pipeline automatically.

---

## Registry Pattern

Each technique file registers itself via `init()`:

```go
func init() {
    Register("xor", func(param string) (Obfuscator, error) { return NewXOR(param) })
}
```

The CLI imports the `obfuscator` package, which triggers all `init()` functions.
Adding a new technique only requires adding a new file with an `init()` call —
the registry, chain, and CLI pick it up automatically with no other changes.

---

## Chain Decode Order

Given a chain `zlib,xor=AA,b64`:

```
Encode: data → zlib.Encode → xor.Encode → b64.Encode → output
Decode: output → b64.Decode → xor.Decode → zlib.Decode → data
```

The chain stores steps in encode order and iterates them in reverse for decode.
This is the correct semantics: each layer wraps the previous one, so to unwrap
you must peel them in reverse.

---

## UUID Encoding Details

UUIDs hold exactly 16 bytes each in the format `xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx`.
The 32 hex digits = 128 bits = 16 bytes. The dashes are structural, not data.

Padding: if the input length is not a multiple of 16, the last chunk is zero-padded.
The decoder returns the padded bytes — it cannot know the original length.

**Limitation**: for exact-length recovery, the input should be length-prefixed
before UUID encoding. In practice, loaders know the target allocation size from
other metadata, so this is a non-issue in real implementations.

---

## Stub Generation

Stubs are rendered from `text/template`. The template receives a `Params` struct
with the encoded payload as hex, as a raw Go byte literal, and as metadata about
the primary technique (for inserting the correct decode snippet).

The template approach keeps the Go source clean and makes it easy to add new
languages: just add a new template constant and a new `Lang` case in `Render`.

**Stubs only print decoded bytes.** They do not call any OS API to execute or
inject the decoded content. This is a deliberate design decision to keep the
tool clearly educational.

---

## Adding a New Technique

1. Create `pkg/obfuscator/mytech.go`
2. Implement the `Obfuscator` interface
3. Call `Register("mytech", func(param string) (Obfuscator, error) { ... })` in `init()`
4. Add tests in `mytech_test.go`
5. Add a description to the `descs` map in `cmd/obfuscate/main.go`

No other files need to change.

---

## Known Limitations

- **UUID decode padding**: trailing zero bytes cannot be distinguished from original zeros
- **Chain spec escaping**: technique names and params cannot contain commas or equals signs
- **Stub completeness**: multi-step pipeline stubs include a comment placeholder rather than
  fully inlined decode code for each combination — single-technique stubs (xor, caesar) are
  fully functional; chains require the caller to implement multi-step logic
