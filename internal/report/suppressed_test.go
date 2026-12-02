package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/infrashift/lexiscope/internal/engine"
	"github.com/infrashift/lexiscope/internal/output"
)

// legalDoc has one finding in project text and one in a legal section.
const legalDoc = "# Title\n\nIt will work.\n\n## License\n\nPermission is hereby granted, free of charge. It will work.\n"

// TestSuppressedText checks the counts and the marks of the text report
// (ADR-0020).
func TestSuppressedText(t *testing.T) {
	rs, fs, _ := scan(t, legalDoc)
	if len(fs) != 2 || fs[0].Suppressed != "" || fs[1].Suppressed != engine.LegalText {
		t.Fatalf("findings = %+v, want one reported and one suppressed", fs)
	}
	s := Summarize(rs.Name, 1, 1, fs)
	if s.Errors != 1 || s.Suppressed != 1 || s.LegalBlocks != 1 {
		t.Fatalf("summary = %+v", s)
	}
	for _, show := range []bool{false, true} {
		var buf bytes.Buffer
		Text(output.New(&buf), fs, s, show)
		got := buf.String()
		lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
		wantLines := 2
		if show {
			wantLines = 3
		}
		if len(lines) != wantLines || strings.Contains(got, "(suppressed: legal text)") != show ||
			!strings.HasSuffix(lines[len(lines)-1], "; legal text: 1 finding(s) suppressed in 1 block(s)") {
			t.Fatalf("show %v: report =\n%s", show, got)
		}
	}
	var buf bytes.Buffer
	Text(output.New(&buf), nil, Summarize(rs.Name, 1, 0, nil), false)
	if strings.Contains(buf.String(), "legal text") {
		t.Fatalf("a scan without legal text keeps the summary line: %s", buf.String())
	}
}

// TestSuppressedJSON checks that the JSON report keeps the suppressed
// findings out of "findings".
func TestSuppressedJSON(t *testing.T) {
	rs, fs, _ := scan(t, legalDoc)
	var buf bytes.Buffer
	if err := JSON(output.New(&buf), fs, Summarize(rs.Name, 1, 1, fs)); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Summary    Summary
		Findings   []engine.Finding
		Suppressed []engine.Finding
	}
	if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Findings) != 1 || len(doc.Suppressed) != 1 || doc.Suppressed[0].Suppressed != engine.LegalText ||
		doc.Summary.Suppressed != 1 || doc.Summary.LegalBlocks != 1 || doc.Findings[0].Line != 3 {
		t.Fatalf("report = %s", buf.String())
	}
}

// TestSuppressedSARIF checks the suppressions entry of SARIF 2.1.0 and 2.2.
func TestSuppressedSARIF(t *testing.T) {
	rs, fs, root := scan(t, legalDoc)
	for _, version := range []string{"2.1.0", "2.2"} {
		var buf bytes.Buffer
		if err := SARIF(output.New(&buf), version, root, rs, fs); err != nil {
			t.Fatalf("SARIF %s: %v", version, err)
		}
		var doc struct {
			Runs []struct {
				Results []struct {
					Suppressions []struct{ Kind, Status, Justification string }
				}
			}
		}
		if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
			t.Fatal(err)
		}
		rs := doc.Runs[0].Results
		if len(rs) != 2 || len(rs[0].Suppressions) != 0 || len(rs[1].Suppressions) != 1 {
			t.Fatalf("%s: results = %+v", version, rs)
		}
		if s := rs[1].Suppressions[0]; s.Kind != "external" || s.Status != "accepted" || s.Justification != "legal text (ADR-0020)" {
			t.Fatalf("%s: suppression = %+v", version, s)
		}
	}
}
