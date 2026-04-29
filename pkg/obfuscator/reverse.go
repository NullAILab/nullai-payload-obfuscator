package obfuscator

// Reverse flips the byte order of the payload.
//
// On its own, reversal is trivially detectable — it is always paired with
// other techniques. When applied after XOR, the resulting byte sequence is
// different from either the raw payload or the XOR-only output, giving
// signature scanners a different fingerprint to miss.
type Reverse struct{}

// NewReverse creates a Reverse obfuscator (no parameters).
func NewReverse(_ string) (Obfuscator, error) {
	return &Reverse{}, nil
}

func (r *Reverse) Name() string { return "reverse" }

func (r *Reverse) Encode(data []byte) ([]byte, error) {
	return r.apply(data), nil
}

func (r *Reverse) Decode(data []byte) ([]byte, error) {
	return r.apply(data), nil // reversal is its own inverse
}

func (r *Reverse) apply(data []byte) []byte {
	out := make([]byte, len(data))
	n := len(data)
	for i, b := range data {
		out[n-1-i] = b
	}
	return out
}

func init() {
	Register("reverse", func(param string) (Obfuscator, error) { return NewReverse(param) })
}
