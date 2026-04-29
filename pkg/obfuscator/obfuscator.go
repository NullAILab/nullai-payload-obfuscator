// Package obfuscator provides composable byte-level encoding schemes
// used in security research to study payload obfuscation techniques.
//
// Each technique implements the Obfuscator interface and can be stacked
// into a Chain for multi-layer encoding. The registry maps technique
// names to constructors so callers can build pipelines from strings.
package obfuscator

import "fmt"

// Obfuscator is the interface all encoding schemes implement.
// Encode and Decode must be inverses: Decode(Encode(data)) == data.
type Obfuscator interface {
	// Name returns the short identifier used in pipeline specs (e.g. "xor").
	Name() string

	// Encode applies the obfuscation transformation.
	Encode(data []byte) ([]byte, error)

	// Decode reverses the transformation.
	Decode(data []byte) ([]byte, error)
}

// ─── Registry ─────────────────────────────────────────────────────────────────

// Constructor builds an Obfuscator from an optional parameter string.
// For example, the XOR constructor accepts a hex key ("0x41" or "41").
type Constructor func(param string) (Obfuscator, error)

var registry = map[string]Constructor{}

// Register adds a named constructor to the global registry.
// Panics if the name is already registered (programmer error).
func Register(name string, ctor Constructor) {
	if _, exists := registry[name]; exists {
		panic("obfuscator: duplicate registration: " + name)
	}
	registry[name] = ctor
}

// Get returns the Obfuscator for the given name + optional parameter.
// Returns an error if the name is not registered.
func Get(name, param string) (Obfuscator, error) {
	ctor, ok := registry[name]
	if !ok {
		return nil, fmt.Errorf("obfuscator: unknown technique %q (run 'list' to see available)", name)
	}
	return ctor(param)
}

// Names returns all registered technique names in sorted order.
func Names() []string {
	out := make([]string, 0, len(registry))
	for k := range registry {
		out = append(out, k)
	}
	return out
}
