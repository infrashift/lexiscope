package engine

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	ztree "github.com/infrashift/ztree/bindings/go"

	"github.com/infrashift/lexiscope/internal/ruleset"
)

func engineFor(t *testing.T, o ruleset.Options) *Engine {
	t.Helper()
	if len(o.Rulesets) == 0 {
		o.Rulesets = []string{"ste-100"}
	}
	rs, err := ruleset.Load(o)
	if err != nil {
		t.Fatal(err)
	}
	e, err := New(rs)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// brief formats findings as "line:col RULE term>replacement".
func brief(fs []Finding) []string {
	out := make([]string, len(fs))
	for i, f := range fs {
		out[i] = fmt.Sprintf("%d:%d %s %s", f.Line, f.Column, f.RuleID, f.Term)
		if f.Replacement != "" {
			out[i] += ">" + f.Replacement
		}
	}
	return out
}

func check(t *testing.T, e *Engine, path, src string) []string {
	t.Helper()
	r, err := e.Check(path, []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return brief(r.Findings)
}

func TestExtendedRules(t *testing.T) {
	e := engineFor(t, ruleset.Options{})
	src := "Utilize the tool.\n\n" + // 05
		"The verification takes time and the usage is low.\n\n" + // 06
		"Processing the string is slow.\n\n" + // 07, "string" is an exception
		"Open your file.\n\n" + // 08
		"The tool is seamless.\n\n" + // 09
		"The code is written.\n\n" + // 10
		"1. Run the build and copy the file.\n" // 11
	want := []string{
		"1:1 STE-100-05 Utilize>use",
		"3:5 STE-100-06 verification>verify",
		"3:37 STE-100-06 usage>use",
		"5:1 STE-100-07 Processing",
		"7:6 STE-100-08 your",
		"9:13 STE-100-09 seamless",
		"11:10 STE-100-10 is written",
		"13:4 STE-100-11 ",
	}
	if got := check(t, e, "x.md", src); !slices.Equal(got, want) {
		t.Fatalf("findings:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestVocabularyAndExceptions(t *testing.T) {
	e := engineFor(t, ruleset.Options{AllowTerms: []string{"logging2", "Rendering"}})
	got := check(t, e, "x.md", "The rendering and the configuration and the string stay.\n")
	if len(got) != 0 {
		t.Fatalf("findings = %q, want none: vocabulary and exceptions", got)
	}
}

func TestPositions(t *testing.T) {
	e := engineFor(t, ruleset.Options{})
	// A UTF-16 column counts an astral character as 2 units.
	got := check(t, e, "x.md", "# Title\n\n\U0001F600 é you should go.\n")
	if want := []string{"3:10 STE-100-04 should"}; !slices.Equal(got, want) {
		t.Fatalf("findings = %q, want %q", got, want)
	}
	r, err := e.Check("x.md", []byte("A line that\nwill wrap.\n"))
	if err != nil {
		t.Fatal(err)
	}
	fs := r.Findings
	if len(fs) != 1 || fs[0].Line != 2 || fs[0].Column != 1 || fs[0].EndLine != 2 || fs[0].EndColumn != 5 || fs[0].BlockLine != 1 {
		t.Fatalf("finding = %+v", fs)
	}
	if fs[0].Message != `Do not use "will".` {
		t.Fatalf("message = %q", fs[0].Message)
	}
}

func TestMessages(t *testing.T) {
	e := engineFor(t, ruleset.Options{})
	r, err := e.Check("x.md", []byte("1. "+strings.Repeat("go ", 21)+"\n"))
	if err != nil {
		t.Fatal(err)
	}
	fs := r.Findings
	if len(fs) != 1 || fs[0].Message != "The step has 21 words. Use 20 words or fewer." || fs[0].Severity != "error" {
		t.Fatalf("findings = %+v", fs)
	}
}

func TestScopes(t *testing.T) {
	dir := t.TempDir()
	rule := `rules: "H-01": {severity: "note", scope: "%s", check: "regex_ban", title: "t", message: "found {term}", params: pattern: "XYZ"}`
	cases := map[string][]string{
		"heading":      {"1:3 H-01 XYZ"},
		"comment":      {"7:4 H-01 XYZ"},
		"any_sentence": {"3:1 H-01 XYZ", "7:4 H-01 XYZ"},
		"token":        {"1:3 H-01 XYZ", "3:1 H-01 XYZ", "7:4 H-01 XYZ"},
	}
	md := "# XYZ\n\nXYZ text.\n"
	goSrc := "package p\n\n// XYZ text.\n"
	for scope, want := range cases {
		p := filepath.Join(dir, scope+".cue")
		if err := os.WriteFile(p, []byte(fmt.Sprintf("name: \"s\"\n"+rule, scope)), 0o644); err != nil {
			t.Fatal(err)
		}
		e := engineFor(t, ruleset.Options{Rulesets: []string{p}})
		got := append(check(t, e, "x.md", md), check(t, e, "x.go", strings.Repeat("\n", 4)+goSrc)...)
		if !slices.Equal(got, want) {
			t.Errorf("scope %s: findings = %q, want %q", scope, got, want)
		}
	}
}

func TestBulletSteps(t *testing.T) {
	src := "- " + strings.Repeat("go ", 21) + "\n"
	if got := check(t, engineFor(t, ruleset.Options{}), "x.md", src); len(got) != 0 {
		t.Fatalf("a bullet is not a step by default: %q", got)
	}
	e := engineFor(t, ruleset.Options{Overrides: []ruleset.Override{
		{RuleID: "STE-100-01", Param: "procedural_markers", Value: `["numbered", "bullet"]`},
	}})
	if got := check(t, e, "x.md", src); !slices.Equal(got, []string{"1:3 STE-100-01 "}) {
		t.Fatalf("a bullet with the bullet marker: %q", got)
	}
}

func TestSourceComments(t *testing.T) {
	e := engineFor(t, ruleset.Options{})
	src := `package p

//go:generate stringer should not count
// The parser will read
// the file.
//
//	code will not count
func f() {
	x := 1 // A side note should count.
	_ = x  // nasa-lint: allow(R7) the test needs it.
}

/* A block comment
 * will count. */
`
	want := []string{"4:15 STE-100-04 will", "9:24 STE-100-04 should", "14:4 STE-100-04 will"}
	if got := check(t, e, "x.go", src); !slices.Equal(got, want) {
		t.Fatalf("findings = %q, want %q", got, want)
	}
	if got := check(t, e, "x.py", "# The script should run.\nx = '# not a comment, will'\n"); !slices.Equal(got, []string{"1:14 STE-100-04 should"}) {
		t.Fatalf("python findings = %q", got)
	}
	if got := check(t, e, "x.txt", "This should not count.\n"); len(got) != 0 {
		t.Fatalf("a text file has findings: %q", got)
	}
}

// TestGrammarComments reads the comment forms of each ztree grammar that
// lexiscope reads, other than Go and Python (ISSUE-006). A comment marker in a
// string is not a comment.
func TestGrammarComments(t *testing.T) {
	e := engineFor(t, ruleset.Options{})
	cases := []struct{ path, src string }{
		{"x.zig", "//! The module will load.\nconst std = @import(\"std\");\n\n/// The function should return.\nfn f() void {\n    const s = \"// will not count\";\n    _ = s; // A side note will count.\n}\n"},
		{"x.c", "/* The header will hold\n * the types. */\n#include <stdio.h>\n// The macro should expand.\nconst char *s = \"/* will not count */\";\nint x; // A side note will count.\n"},
		{"x.rs", "//! The crate will build.\n/// The function should return.\nfn f() {\n    let s = \"// will not count\";\n    /* A block will count. */\n}\n"},
		{"x.cpp", "/* The class will hold\n * the state. */\n#include <string>\n// The method should return.\nconst char *s = R\"(// will not count)\";\nint x; // A side note will count.\n"},
	}
	want := [][]string{
		{"1:16 STE-100-04 will", "4:18 STE-100-04 should", "7:27 STE-100-04 will"},
		{"1:15 STE-100-04 will", "4:14 STE-100-04 should", "6:23 STE-100-04 will"},
		{"1:15 STE-100-04 will", "2:18 STE-100-04 should", "5:16 STE-100-04 will"},
		{"1:14 STE-100-04 will", "4:15 STE-100-04 should", "6:23 STE-100-04 will"},
	}
	for i, c := range cases {
		if got := check(t, e, c.path, c.src); !slices.Equal(got, want[i]) {
			t.Errorf("%s: findings = %q, want %q", c.path, got, want[i])
		}
	}
	// lexiscope reads each C++ file extension of semscope (ISSUE-007). A .h file
	// stays C.
	for _, ext := range []string{".cc", ".cpp", ".cxx", ".hh", ".hpp", ".hxx"} {
		src := "// The method should return.\ntemplate <typename T> T f(T x);\n"
		if got := check(t, e, "z"+ext, src); !slices.Equal(got, []string{"1:15 STE-100-04 should"}) {
			t.Errorf("z%s: findings = %q", ext, got)
		}
	}
	// A Rust doc comment ends after its line break. Two adjacent lines are
	// still one comment, so the sentence has 27 words.
	long := "/// The parser reads each line of the file and keeps the offset of each byte\n" +
		"/// so that a finding names the exact line and the exact column.\nfn g() {}\n"
	if got := check(t, e, "y.rs", long); !slices.Equal(got, []string{"1:5 STE-100-02 "}) {
		t.Errorf("y.rs: findings = %q", got)
	}
}

// TestCSharpComments reads the comments of a C# file (ISSUE-010). A ///
// line loses the XML doc tags at its start, so the prose in the tags counts. The
// lines of a <code> block and the comment markers in strings do not count.
func TestCSharpComments(t *testing.T) {
	e := engineFor(t, ruleset.Options{})
	src := "/// <summary>The class will hold the state.</summary>\n" +
		"/// <param name=\"x\">The value should be positive.</param>\n" +
		"/// <example>\n/// <code>\n/// var s = \"will not count\";\n/// </code>\n/// </example>\n" +
		"class C {\n" +
		"    string s = @\"// will not count\";\n" +
		"    string r = \"\"\"// will not count\"\"\";\n" +
		"    /* A block will count. */\n" +
		"    int x; // A side note will count.\n" +
		"    /// <returns>The sum.</returns> <see cref=\"Add\"/> should not hide this.\n" +
		"}\n"
	want := []string{"1:24 STE-100-04 will", "2:31 STE-100-04 should", "11:16 STE-100-04 will", "12:27 STE-100-04 will", "13:55 STE-100-04 should"}
	if got := check(t, e, "x.cs", src); !slices.Equal(got, want) {
		t.Fatalf("findings = %q, want %q", got, want)
	}
	// A comment that starts with another tag is not prose, as before.
	if got := check(t, e, "y.cs", "// <auto-generated> The tool will write it.\nclass D {}\n"); len(got) != 0 {
		t.Fatalf("an unknown tag: findings = %q", got)
	}
}

// TestContinuedLineComment reads a C or C++ line comment that ends in a
// backslash. The comment continues on the next line, so one span holds more
// lines (ISSUE-007). The V8 sources draw diagrams that way.
func TestContinuedLineComment(t *testing.T) {
	e := engineFor(t, ruleset.Options{})
	src := "// The diagram will show the graph: \\\n//    a --> b \\\n// The next line should count.\n" +
		"int x; // The value will \\\nshould be zero.\n"
	want := []string{"1:16 STE-100-04 will", "3:18 STE-100-04 should", "4:21 STE-100-04 will", "5:1 STE-100-04 should"}
	for _, path := range []string{"x.c", "x.h", "x.cpp"} {
		if got := check(t, e, path, src); !slices.Equal(got, want) {
			t.Errorf("%s: findings = %q, want %q", path, got, want)
		}
	}
}

// TestManyStackHeads reads the comment of a .h file with C++ code that
// needs 71 GLR stack heads in ztree. ztree failed on it with 64 heads
// (ztree ADR-0013); the input comes from the ztree parser tests.
func TestManyStackHeads(t *testing.T) {
	e := engineFor(t, ruleset.Options{})
	src := "(a,b&c(d,e&,f(g,h&,i(const,const j&);/* The note will count. */\n&"
	if got := check(t, e, "x.h", src); !slices.Equal(got, []string{"1:50 STE-100-04 will"}) {
		t.Fatalf("findings = %q", got)
	}
}

// TestParseLimit proves that a ztree error names the file and wraps the
// ztree error (ADR-0010). A table of 1.5 million items reaches a ztree
// limit.
func TestParseLimit(t *testing.T) {
	e := engineFor(t, ruleset.Options{})
	src := "package p\n\n// The table will not parse.\nvar t = []int{" + strings.Repeat("1,", 1_500_000) + "}\n"
	_, err := e.Check("big.go", []byte(src))
	if !errors.Is(err, ztree.ErrLimitReached) || !strings.HasPrefix(err.Error(), "big.go: ") {
		t.Fatalf("err = %v, want big.go and ztree.ErrLimitReached", err)
	}
}

func TestBadInput(t *testing.T) {
	e := engineFor(t, ruleset.Options{})
	if _, err := e.Check("x.md", []byte{0xff, 0xfe}); err == nil || !strings.Contains(err.Error(), "UTF-8") {
		t.Fatalf("invalid UTF-8: err = %v", err)
	}
	o := ruleset.Options{Rulesets: []string{"ste-100"}, Overrides: []ruleset.Override{{RuleID: "STE-100-04", Param: "pattern", Value: `"("`}}}
	rs, err := ruleset.Load(o)
	if err != nil {
		t.Fatal(err)
	}
	rs.Rules["STE-100-04"] = func() ruleset.Rule { r := rs.Rules["STE-100-04"]; r.Check = "regex_ban"; return r }()
	if _, err := New(rs); err == nil || !strings.Contains(err.Error(), "STE-100-04: pattern") {
		t.Fatalf("bad pattern: err = %v", err)
	}
}

func TestCollect(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"a.md", "b.go", "c.txt", "sub/d.mdx", ".hidden/e.md", "node_modules/f.md", "testdata/g.md", "skip/h.md", "sub/index.md"} {
		p := filepath.Join(dir, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	got, err := Collect([]string{".", ".hidden"}, []string{"skip", "index.md"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{".hidden/e.md", "a.md", "b.go", "sub/d.mdx"}; !slices.Equal(got, want) {
		t.Fatalf("Collect = %q, want %q", got, want)
	}
	if _, err := Collect([]string{"c.txt"}, nil); err == nil {
		t.Fatal("a named text file gives no error")
	}
	if _, err := Collect([]string{"."}, []string{"["}); err == nil {
		t.Fatal("a bad pattern gives no error")
	}
	if _, err := Collect([]string{"missing"}, nil); err == nil {
		t.Fatal("a missing path gives no error")
	}
}

func TestIdentifiersAreNotWords(t *testing.T) {
	e := engineFor(t, ruleset.Options{})
	got := check(t, e, "x.go", "package p\n\n// skipFenceOrComment and TestLexiconProjection and max_mapping2 stay.\n")
	if len(got) != 0 {
		t.Fatalf("findings = %q, want none for code names", got)
	}
	if got := check(t, e, "x.md", "The Processing step is slow.\n"); len(got) != 1 {
		t.Fatalf("a capital first letter is a word: %q", got)
	}
}

func TestTermExceptions(t *testing.T) {
	dir := t.TempDir()
	overlay := filepath.Join(dir, "overlay.cue")
	src := `rules: "STE-100-05": params: exceptions: {"supply chain": true}
rules: "STE-100-04": params: exceptions: {"will-o'-the-wisp": true}
`
	if err := os.WriteFile(overlay, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	e := engineFor(t, ruleset.Options{Rulesets: []string{"ste-100", overlay}})
	got := check(t, e, "x.md", "The Supply Chain stays. Supply the key. The will-o'-the-wisp stays. It will go.\n")
	want := []string{"1:25 STE-100-05 Supply>give", "1:72 STE-100-04 will"}
	if !slices.Equal(got, want) {
		t.Fatalf("findings = %q, want %q", got, want)
	}
}

// TestMisspellings checks SPELL-01 in prose, a heading, a step and a Go
// comment. It skips code names, inline code and an exception, and keeps the
// capital letter of a word (ADR-0017).
func TestMisspellings(t *testing.T) {
	dir := t.TempDir()
	overlay := filepath.Join(dir, "overlay.cue")
	src := "misspellings: {wrogn: \"wrong\"}\nrules: \"SPELL-01\": params: exceptions: {tilda: true}\n"
	if err := os.WriteFile(overlay, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	e := engineFor(t, ruleset.Options{Rulesets: []string{"spelling", overlay}})
	md := "# Seperate parts\n\nWe recieve the Tilda key. The `recieve` code and recieveData stay.\n\n1. Wrogn input.\n"
	want := []string{"1:3 SPELL-01 Seperate>Separate", "3:4 SPELL-01 recieve>receive", "5:4 SPELL-01 Wrogn>Wrong"}
	if got := check(t, e, "x.md", md); !slices.Equal(got, want) {
		t.Fatalf("markdown findings = %q, want %q", got, want)
	}
	goSrc := "package p\n\n// The paramter is optional. recieve_x stays.\nvar x = \"occured\"\n"
	if got := check(t, e, "x.go", goSrc); !slices.Equal(got, []string{"3:8 SPELL-01 paramter>parameter"}) {
		t.Fatalf("go findings = %q", got)
	}
	r, err := e.Check("x.md", []byte("It occured.\n"))
	fs := r.Findings
	if err != nil || len(fs) != 1 || fs[0].Message != `"occured" is a misspelling. Use "occurred".` {
		t.Fatalf("findings = %+v, err = %v", fs, err)
	}
}

// TestMisspellingsNeedTheRuleset checks that ste-100 alone has no SPELL-01.
func TestMisspellingsNeedTheRuleset(t *testing.T) {
	e := engineFor(t, ruleset.Options{})
	if got := check(t, e, "x.md", "We recieve it.\n"); len(got) != 0 {
		t.Fatalf("ste-100 alone reports %q", got)
	}
}
