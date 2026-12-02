---
x-okfw-id: "01a1ed42-b85f-748e-ba6a-49ec6bae2e7d"
title: "lexiscope architecture overview"
type: "Architecture"
tags:
  - "architecture"
x-okfw-created: "2026-11-18T00:05:35-06:00"
x-okfw-timestamp: "2026-11-19T13:25:02-06:00"
description: "The packages of lexiscope, the data flow from a file to a report, and the boundaries to CUE, ztree and SARIF."
---

# lexiscope architecture overview

lexiscope is a documentation linter in Go. It checks Markdown files and source code comments against rulesets in CUE. This overview describes the plan. Each phase updates it when the code exists. `lexis` is a short alias of the tool, a symbolic link to the `lexiscope` binary ([ADR-0012](/decisions/adr-0012-the-tool-is-lexiscope-with-lexis-as-a-short-alias--01a1f543cb28.md)).

## Data flow
1. `cmd/lexiscope` reads the flags and the paths.
2. `internal/ruleset` loads the ruleset, applies the user overlays and the CLI overrides, and makes rules from the lexicon.
3. `internal/parser` reads each file. It gives the prose of a Markdown file, or the comments of a source file.
4. `internal/engine` splits the prose into sentences and runs each active rule. Each rule gives findings.
5. `internal/report` writes the findings as SARIF, text or JSON.

## Packages
| Package | Contents | Phase |
|---|---|---|
| `cmd/lexiscope` | The entry point. It calls `internal/cli`. | 2 |
| `internal/cli` | The cobra commands, the flag checks and the exit statuses ([ADR-0008](/decisions/adr-0008-cli-exit-statuses-output-errors-and-commands-of-later-phases--01a1ee1490ca.md)). | 2 |
| `internal/output` | A writer that keeps the first write error. | 2 |
| `cmd/nasa-lint` and `internal/nasalint` | The Go port of `scripts/nasa-lint.py`. | 2 |
| `internal/assert` | `assert.True` for rule R5, and `assert.Recover` for the command boundary. | 1 |
| `internal/version` | The version, commit and build date, and the SARIF versions. | 2 |
| `internal/ruleset` | The CUE schema (`schema.cue`), the loader, the sources and the CLI changes. `lexiscope rules list` and `lexiscope rules inspect` print its result. | 3 |
| `rules/ste100` | The CUE source of the `ste-100` ruleset, embedded in the binary. | 3 |
| `rules/spelling` | The CUE source of the `spelling` ruleset: SPELL-01 and the list of misspellings, embedded in the binary ([ADR-0017](/decisions/adr-0017-a-spelling-ruleset-finds-misspellings-from-a-word-list-in-cue--01a234e0cfa6.md)). | 12 |
| `internal/parser` | The Markdown extractor (the line rules of the oracle) and the comment extractor (ztree). Each block keeps the source offset of each byte, and the number of its unit: its comment or its Markdown section. | 4, 13 |
| `internal/engine` | The sentence split, the word count, the term matcher, the ten checks, the file walk and the parity test. The `misspellings` check looks up each word in a map. `legal.go` marks the blocks of legal text, and `Check` marks their findings as suppressed ([ADR-0020](/decisions/adr-0020-lexiscope-suppresses-the-findings-of-legal-text-by-default--01a2357f0772.md)). | 4, 12, 13 |
| `internal/report` | The text and JSON reports (Phase 4), and the SARIF 2.1.0 and 2.2 reports (Phase 5). The severity counts leave out the suppressed findings. The summary counts them, and SARIF marks them with `suppressions`. | 4, 5, 13 |

## Boundaries
- **CUE:** `cuelang.org/go` loads and unifies the rulesets ([ADR-0004](/decisions/adr-0004-cue-rulesets-and-one-lexicon-as-the-source-of-the-substitution-rules--01a1ed42b872.md)).
- **ztree:** the Go binding `github.com/infrashift/ztree/bindings/go` gives the comment spans of Go, Zig, Python, C, C++, Rust and C# files through cgo ([ADR-0002](/decisions/adr-0002-go-1-26-a-small-set-of-dependencies-and-comments-from-ztree-through-cgo--01a1ed42b868.md)). A ztree error, such as a parse limit, fails the scan ([ADR-0010](/decisions/adr-0010-a-ztree-error-fails-the-scan--01a1f4789ef0.md)). The span of a Rust doc comment ends after the line break, so the extractor removes the line break. In C and C++, a backslash continues a `//` comment on the next line, so the extractor reads each line of a line comment separately. In C#, the extractor removes the XML doc tags at the start of a `///` line. It skips the lines of a `<code>` block ([ADR-0013](/decisions/adr-0013-lexiscope-checks-the-text-in-the-xml-doc-tags-of-c-sharp--01a1fec6a230.md)).
- **SARIF:** `github.com/owenrumney/go-sarif/v3` writes SARIF 2.1.0 and 2.2 ([ADR-0006](/decisions/adr-0006-sarif-2-1-0-and-2-2-reports-with-go-sarif-v3--01a1ed42b87b.md)). `internal/report` builds a 2.1.0 report, converts it to 2.2 when the user asks, and validates it before it writes it.
- **Docs site:** `docs/` is a separate bun project. The Go module does not include it ([ADR-0007](/decisions/adr-0007-document-lexis-with-astro-starlight-on-github-pages--01a1ed42b880.md)).
