package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/infrashift/lexiscope/internal/ruleset"
)

// legalCheck checks src and returns each finding as "line reported" or
// "line suppressed", and the count of the blocks of legal text. The tests
// load the spelling ruleset and plant the misspelling `recieve`, so each
// finding is a SPELL-01 finding.
func legalCheck(t *testing.T, e *Engine, path, src string) ([]string, int) {
	t.Helper()
	r, err := e.Check(path, []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(r.Findings))
	for _, f := range r.Findings {
		state := "reported"
		if f.Suppressed != "" {
			if f.Suppressed != LegalText {
				t.Fatalf("reason = %q, want %q", f.Suppressed, LegalText)
			}
			state = "suppressed"
		}
		out = append(out, fmt.Sprintf("%d %s", f.Line, state))
	}
	return out, r.LegalBlocks
}

func spellingEngine(t *testing.T, cue string) *Engine {
	t.Helper()
	sources := []string{"spelling"}
	if cue != "" {
		p := filepath.Join(t.TempDir(), "legal.cue")
		if err := os.WriteFile(p, []byte(cue), 0o600); err != nil {
			t.Fatal(err)
		}
		sources = append(sources, p)
	}
	return engineFor(t, ruleset.Options{Rulesets: sources})
}

// TestLegalText checks that lexiscope suppresses the findings of legal text
// and checks the other text (ADR-0020).
func TestLegalText(t *testing.T) {
	apache := `// Copyright 2026 Example Authors
//
// Licensed under the Apache License, Version 2.0 (the "License"); we recieve
// it here.
//
// Unless required by applicable law, we recieve no warranty.

// Package p shows that we recieve a finding here.
package p
`
	markdown := `# Guide

We recieve a finding before the legal section.

## License

We recieve a finding before the phrase too.

Permission is hereby granted, free of charge, to each person who will recieve a copy.

The other users recieve the same rights.

## Next

We recieve a finding after the legal section.
`
	cases := []struct {
		name, path, cue, src string
		want                 []string
		blocks               int
	}{
		{"apache header in go", "x.go", "", apache, []string{"3 suppressed", "6 suppressed", "8 reported"}, 3},
		{"spdx line in zig", "x.zig", "", "// SPDX-License-Identifier: MIT\n// We recieve it.\n\nconst a = 1; // We recieve a finding.\n",
			[]string{"2 suppressed", "4 reported"}, 1},
		{"copyright line in rust", "x.rs", "", "// Copyright (c) 2026 Example. We recieve the rights.\nfn main() {}\n// We recieve a finding.\n",
			[]string{"1 suppressed", "3 reported"}, 1},
		{"mit text in a markdown section", "x.md", "", markdown,
			[]string{"3 reported", "7 reported", "9 suppressed", "11 suppressed", "15 reported"}, 2},
		{"license file", "LICENSE.md", "", "# Recieve\n\nWe recieve the text.\n", []string{"1 suppressed", "3 suppressed"}, 2},
		{"user phrase", "x.md", "legal_text: phrases: {\"Proprietary and confidential\": true}\n",
			"PROPRIETARY AND CONFIDENTIAL. We recieve it.\n\nWe recieve it.\n", []string{"1 suppressed", "3 suppressed"}, 2},
		{"suppress false", "x.go", "legal_text: suppress: false\n", apache, []string{"3 reported", "6 reported", "8 reported"}, 0},
		{"no legal text", "x.md", "", "We recieve a finding.\n\nThe copyright of the text stays.\n", []string{"1 reported"}, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, blocks := legalCheck(t, spellingEngine(t, c.cue), c.path, c.src)
			if !slices.Equal(got, c.want) || blocks != c.blocks {
				t.Fatalf("findings = %q, %d legal blocks; want %q, %d", got, blocks, c.want, c.blocks)
			}
		})
	}
}

// TestLegalFile checks the base names of the license files.
func TestLegalFile(t *testing.T) {
	for _, p := range []string{"LICENSE", "docs/License.md", "COPYING.LESSER", "LICENSE-MIT", "NOTICE", "a/THIRD-PARTY-NOTICES", "licence.txt"} {
		if !legalFile(p) {
			t.Errorf("legalFile(%q) = false, want true", p)
		}
	}
	for _, p := range []string{"README.md", "licenses.md", "noticeboard.md", "docs/license-faq/x.md", "my-license.md"} {
		if legalFile(p) {
			t.Errorf("legalFile(%q) = true, want false", p)
		}
	}
}

// TestLegalFixture checks the parity fixture t_legal.md. The parity tests
// compare the oracle with the reported and the suppressed findings
// together. This test proves that lexiscope suppresses the findings of the
// legal section and reports the findings of the text around it.
func TestLegalFixture(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("testdata", "ste100", "violations", "t_legal.md"))
	if err != nil {
		t.Fatal(err)
	}
	r, err := coreEngine(t, ruleset.Options{}).Check("t_legal.md", src)
	if err != nil {
		t.Fatal(err)
	}
	suppressed := 0
	for _, f := range r.Findings {
		legal := f.Line >= 7 && f.Line < 15
		if (f.Suppressed != "") != legal {
			t.Errorf("line %d %s: suppressed = %q", f.Line, f.RuleID, f.Suppressed)
		}
		if legal {
			suppressed++
		}
	}
	if suppressed < 4 || len(r.Findings)-suppressed != 4 || r.LegalBlocks != 4 {
		t.Fatalf("%d suppressed, %d reported, %d legal blocks; want 4 or more, 4, 4", suppressed, len(r.Findings)-suppressed, r.LegalBlocks)
	}
}
