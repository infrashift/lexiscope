package engine

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/infrashift/lexiscope/internal/assert"
	"github.com/infrashift/lexiscope/internal/parser"
)

// LegalText is the reason of a finding in legal text: a license header, a
// copyright notice or a license file (ADR-0020).
const LegalText = "legal text"

// copyrightRE matches a copyright notice at the start of a block:
// "Copyright" and a year, "(c)" or "©", or "©" and a year.
var copyrightRE = regexp.MustCompile(`(?i)^(copyright[` + parser.PySpaceClass + `]+(\(c\)|©|\p{Nd}{4})|©[` + parser.PySpaceClass + `]*\p{Nd}{4})`)

// legalNames are the base names of the license files, without the
// extension, in lower case.
var legalNames = []string{"license", "licence", "copying", "notice", "third-party-notices"}

// legalFile reports whether the base name of path is the name of a license
// file, with or without an extension, in any case. For example: LICENSE.md
// and COPYING.LESSER.
func legalFile(path string) bool {
	assert.True(path != "", "the file has a path")
	base := strings.ToLower(filepath.Base(path))
	assert.True(!strings.Contains(base, "/"), "a base name has no slash")
	for _, n := range legalNames {
		if rest, ok := strings.CutPrefix(base, n); ok && (rest == "" || rest[0] == '.' || rest[0] == '-') {
			return true
		}
	}
	return false
}

// legalBlocks marks the blocks of legal text. Each block of a license file
// is legal text. A source comment with a phrase or a copyright notice is
// legal text. In Markdown, a paragraph with a phrase or a copyright notice
// is legal text, and so is each paragraph after it in the same section.
func (e *Engine) legalBlocks(path string, blocks []parser.Block) []bool {
	assert.True(path != "", "the file has a path")
	assert.True(len(blocks) <= parser.MaxBlocks+parser.MaxLines, "the block count is bounded")
	out := make([]bool, len(blocks))
	if !e.suppressLegal {
		return out
	}
	if legalFile(path) {
		for k := range out {
			out[k] = true
		}
		return out
	}
	// from[u] is the first line of legal text in unit u. A comment is legal
	// text from its first line.
	from := map[int]int{}
	for _, b := range blocks {
		if b.Kind != parser.Paragraph || !e.legalText(b.Text.String()) {
			continue
		}
		first := b.Line
		if b.Comment {
			first = 0
		}
		if f, ok := from[b.Unit]; !ok || first < f {
			from[b.Unit] = first
		}
	}
	for k, b := range blocks {
		f, ok := from[b.Unit]
		out[k] = ok && b.Kind == parser.Paragraph && b.Line >= f
	}
	return out
}

// legalText reports whether the text of a block has a legal phrase or
// starts with a copyright notice.
func (e *Engine) legalText(s string) bool {
	assert.True(len(s) <= parser.MaxBlockBytes, "a block is bounded")
	assert.True(len(e.legalPhrases) <= 1<<16, "the phrase count is bounded")
	return copyrightRE.MatchString(s) || len(matchTerms(s, e.legalPhrases)) > 0
}
