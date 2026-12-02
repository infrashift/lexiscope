// Package report writes the findings of a scan as text or JSON. Phase 5 of
// PLAN.md adds SARIF.
package report

import (
	"encoding/json"

	"github.com/infrashift/lexiscope/internal/assert"
	"github.com/infrashift/lexiscope/internal/engine"
	"github.com/infrashift/lexiscope/internal/output"
)

// Summary counts the files and the findings of a scan. The severity counts
// leave out the suppressed findings. Suppressed counts them, and LegalBlocks
// counts the blocks of legal text (ADR-0020).
type Summary struct {
	Ruleset     string `json:"ruleset"`
	Files       int    `json:"files"`
	Errors      int    `json:"errors"`
	Warnings    int    `json:"warnings"`
	Notes       int    `json:"notes"`
	Suppressed  int    `json:"suppressed"`
	LegalBlocks int    `json:"legal_blocks"`
}

// Summarize counts the findings by severity, and the suppressed findings.
func Summarize(ruleset string, files, legalBlocks int, findings []engine.Finding) Summary {
	assert.True(ruleset != "", "the ruleset has a name")
	assert.True(files >= 0 && legalBlocks >= 0, "a count is not negative")
	s := Summary{Ruleset: ruleset, Files: files, LegalBlocks: legalBlocks}
	for _, f := range findings {
		switch {
		case f.Suppressed != "":
			s.Suppressed++
		case f.Severity == "error":
			s.Errors++
		case f.Severity == "warning":
			s.Warnings++
		default:
			s.Notes++
		}
	}
	return s
}

// Text writes one line for each finding, then the summary:
//
//	path:line:column: severity: RULE-ID: message
//
// It leaves out a suppressed finding, unless showSuppressed is true. Then
// the line ends with the mark "(suppressed: reason)". When the scan found
// legal text, the summary line counts it.
func Text(out *output.Writer, findings []engine.Finding, s Summary, showSuppressed bool) {
	assert.True(out != nil, "the writer exists")
	assert.True(s.Errors+s.Warnings+s.Notes+s.Suppressed == len(findings), "the summary counts each finding")
	for _, f := range findings {
		switch {
		case f.Suppressed == "":
			out.Printf("%s:%d:%d: %s: %s: %s\n", f.Path, f.Line, f.Column, f.Severity, f.RuleID, f.Message)
		case showSuppressed:
			out.Printf("%s:%d:%d: %s: %s: %s (suppressed: %s)\n", f.Path, f.Line, f.Column, f.Severity, f.RuleID, f.Message, f.Suppressed)
		}
	}
	out.Printf("lexiscope: %d error(s), %d warning(s), %d note(s) in %d file(s), ruleset %s",
		s.Errors, s.Warnings, s.Notes, s.Files, s.Ruleset)
	if s.LegalBlocks > 0 {
		out.Printf("; legal text: %d finding(s) suppressed in %d block(s)", s.Suppressed, s.LegalBlocks)
	}
	out.Printf("\n")
}

// jsonReport is the document of the JSON format. Findings holds the
// findings that count, and Suppressed holds the suppressed findings.
type jsonReport struct {
	Summary    Summary          `json:"summary"`
	Findings   []engine.Finding `json:"findings"`
	Suppressed []engine.Finding `json:"suppressed"`
}

// JSON writes the findings and the summary as one JSON document.
func JSON(out *output.Writer, findings []engine.Finding, s Summary) error {
	assert.True(out != nil, "the writer exists")
	assert.True(s.Errors+s.Warnings+s.Notes+s.Suppressed == len(findings), "the summary counts each finding")
	doc := jsonReport{Summary: s, Findings: []engine.Finding{}, Suppressed: []engine.Finding{}}
	for _, f := range findings {
		if f.Suppressed == "" {
			doc.Findings = append(doc.Findings, f)
		} else {
			doc.Suppressed = append(doc.Suppressed, f)
		}
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	out.Printf("%s\n", data)
	return nil
}
