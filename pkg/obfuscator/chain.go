package obfuscator

import (
	"fmt"
	"strings"
)

// Chain applies a sequence of obfuscators in order.
//
// Encode applies them left-to-right: data → step[0] → step[1] → … → output
// Decode applies them right-to-left: output → step[N-1] → … → step[0] → data
//
// Example pipeline: "zlib,xor=41,b64"
//   Encode: compress → XOR with 0x41 → base64
//   Decode: unbase64 → XOR with 0x41 → decompress
type Chain struct {
	steps []Obfuscator
}

// NewChain builds a Chain from a comma-separated spec string.
// Each element is "name" or "name=param" (e.g. "xor=deadbeef").
func NewChain(spec string) (*Chain, error) {
	if spec == "" {
		return &Chain{}, nil
	}
	parts := strings.Split(spec, ",")
	steps := make([]Obfuscator, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		name, param, _ := strings.Cut(part, "=")
		ob, err := Get(name, param)
		if err != nil {
			return nil, fmt.Errorf("chain: %w", err)
		}
		steps = append(steps, ob)
	}
	return &Chain{steps: steps}, nil
}

func (c *Chain) Name() string { return "chain" }

func (c *Chain) Encode(data []byte) ([]byte, error) {
	cur := data
	for _, step := range c.steps {
		var err error
		cur, err = step.Encode(cur)
		if err != nil {
			return nil, fmt.Errorf("chain encode [%s]: %w", step.Name(), err)
		}
	}
	return cur, nil
}

func (c *Chain) Decode(data []byte) ([]byte, error) {
	cur := data
	for i := len(c.steps) - 1; i >= 0; i-- {
		step := c.steps[i]
		var err error
		cur, err = step.Decode(cur)
		if err != nil {
			return nil, fmt.Errorf("chain decode [%s]: %w", step.Name(), err)
		}
	}
	return cur, nil
}

// Steps returns the obfuscators in encode order (for stub generation).
func (c *Chain) Steps() []Obfuscator { return c.steps }

// Len returns the number of steps in the chain.
func (c *Chain) Len() int { return len(c.steps) }
