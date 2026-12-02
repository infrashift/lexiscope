// Package spelling embeds the CUE source of the spelling ruleset: the rule
// SPELL-01 (spelling.cue) and the list of misspellings (misspellings.cue).
// internal/ruleset loads it.
package spelling

import (
	_ "embed"
	"slices"

	"github.com/infrashift/lexiscope/internal/assert"
)

// Name is the name of the built-in ruleset.
const Name = "spelling"

// MaxMisspellings bounds the built-in list, so the CUE load stays short
// (ADR-0017).
const MaxMisspellings = 4096

//go:embed spelling.cue
var rules []byte

//go:embed misspellings.cue
var list []byte

// Rules returns a copy of the CUE source of the rules.
func Rules() []byte {
	assert.True(len(rules) > 0, "the build embeds spelling.cue")
	out := slices.Clone(rules)
	assert.True(len(out) == len(rules), "the copy is complete")
	return out
}

// List returns a copy of the CUE source of the misspellings list.
func List() []byte {
	assert.True(len(list) > 0, "the build embeds misspellings.cue")
	out := slices.Clone(list)
	assert.True(len(out) == len(list), "the copy is complete")
	return out
}
