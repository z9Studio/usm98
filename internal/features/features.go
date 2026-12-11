// Package features holds compile-time feature flags from features.json (next
// to this file). The file is embedded into every binary (and imported by the
// frontend at build time), so a shipped app can never pick up a stray
// features file from its working directory.
package features

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed features.json
var featuresJSON []byte

// Default returns the flags embedded at build time.
func Default() Set {
	set, err := Parse(featuresJSON)
	if err != nil {
		panic(err) // embedded at build time: a bad file is a programming error
	}
	return set
}

// Set maps flag names to on/off. The zero value has everything off.
type Set map[string]bool

// Parse decodes a flat JSON object of booleans.
func Parse(data []byte) (Set, error) {
	var set Set
	if err := json.Unmarshal(data, &set); err != nil {
		return nil, fmt.Errorf("parse features.json: %w", err)
	}
	return set, nil
}

// Enabled reports whether a flag is on; unknown flags are off.
func (s Set) Enabled(name string) bool {
	return s[name]
}
