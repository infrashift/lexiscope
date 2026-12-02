---
x-okfw-id: "01a2357f-48fe-7f08-a492-185123dd5dce"
title: "ISSUE-014: Legal text gives findings that a project cannot fix"
type: "issue"
x-okfw-kind: "issue"
tags:
  - "issue"
  - "phase-13"
  - "legal"
  - "closed"
x-okfw-created: "2026-12-02T00:44:23-06:00"
x-okfw-timestamp: "2026-12-02T01:01:35-06:00"
description: "lexiscope reports the sentences of license headers, copyright notices and license files, but only a legal authority can change that text, so lexiscope must suppress those findings by default and count them."
---

# ISSUE-014: Legal text gives findings that a project cannot fix

**Status:** closed · **Phase:** 13

## Description
lexiscope checks each source comment and each Markdown paragraph. A license header, a copyright notice and a license file such as `LICENSE.md` are legal text. A project cannot change their words without a legal authority. On 2026-12-02, an Apache License 2.0 header in a Go file and an MIT `LICENSE.md` gave 18 findings, 4 of them errors. An exception list cannot stop a sentence-length finding, and an inline marker changes the legal block. [ADR-0020](/decisions/adr-0020-lexiscope-suppresses-the-findings-of-legal-text-by-default--01a2357f0772.md) suppresses the findings of legal text by default. The report counts them, and the parity with the oracle stays complete.

## Acceptance Criteria
- [x] The schema has the field `legal_text` with `suppress: *true | bool` and the set `phrases`. The schema holds the built-in phrases, and a ruleset file can add a phrase.
- [x] A file with the base name `LICENSE`, `LICENCE`, `COPYING`, `NOTICE` or `THIRD-PARTY-NOTICES`, with any extension and in any case, is legal text.
- [x] A source comment with a phrase or a copyright notice is legal text. The other comments of the file are not.
- [x] A Markdown paragraph with a phrase or a copyright notice is legal text, and so are the paragraphs after it up to the next heading. The text before it is not.
- [x] lexiscope matches a phrase without case and at word boundaries, across line breaks.
- [x] The engine runs each rule on legal text and marks each finding there as suppressed, `SPELL-01` too. A suppressed finding does not count for `--fail-on` and the exit status.
- [x] The text summary adds `legal text: N finding(s) suppressed in M block(s)` when a scan has legal text. A scan without legal text keeps the current summary line.
- [x] `scan --show-suppressed` shows each suppressed finding with the mark `(suppressed: legal text)`.
- [x] The JSON report adds the array `suppressed` and the counts `suppressed` and `legal_blocks`. The array `findings` does not change.
- [x] The SARIF report gives each suppressed finding a `suppressions` entry: kind `external`, status `accepted`, `justification` `legal text (ADR-0020)`.
- [x] `legal_text: suppress: false` reports the findings of legal text again.
- [x] `internal/parser` gives each block the number of its unit, and does not read the ruleset.
- [x] The parity tests compare the oracle with the reported and the suppressed findings together. The fixture `violations/t_legal.md` has MIT text under a heading.
- [x] `TestLegalText` covers an Apache header in Go, an SPDX line in Zig and a copyright line in Rust. It also covers MIT text in a Markdown section, prose after it, `LICENSE.md`, a user phrase and `suppress: false`.
- [x] `rules inspect` shows `legal_text`.
- [x] The rulesets guide has a section on legal text with a caution box. The box tells users to put legal text under its own heading, because lexiscope suppresses the prose after it. The ruleset schema page has `legal_text`, and the CLI pages have `--show-suppressed` and the summary counts.
- [x] `zmake check` and `make check` pass.

## Notes
- The parity of STE-100-01 to STE-100-04 stays complete: the reported findings and the suppressed findings together match the oracle.
- A copyright notice starts with "Copyright" and a year, "(c)" or "©", or with "©" and a year.
- The spec of the known differences gets a note on the sum, not a row.

## Resolution
[ADR-0020](/decisions/adr-0020-lexiscope-suppresses-the-findings-of-legal-text-by-default--01a2357f0772.md) records the design.

- `internal/ruleset/schema.cue` has `#LegalText` with `suppress` and 11 built-in phrases. The REUSE tag `SPDX-FileCopyrightText` is a phrase too.
- `internal/parser` gives each block its unit: the comment group of a source file, or the section of a Markdown file. A heading line separates two sections, so the paragraph splits of the oracle do not change.
- `internal/engine/legal.go` marks the legal blocks. `Engine.Check` returns a `Result` with each finding, the suppressed findings too, and the count of the legal blocks.
- `internal/report` leaves the suppressed findings out of the severity counts. The text summary adds the counts when a scan has legal text. The JSON report has a `suppressed` list, and SARIF has a `suppressions` entry for each suppressed result.
- On 2026-12-02, an Apache header in Go and an MIT `LICENSE.md` gave 0 reported findings and 18 suppressed findings in 7 blocks. With `suppress: false`, they gave the 4 errors and 14 warnings of before.
- The parity tests pass with the fixture `t_legal.md`: the reported and the suppressed findings together match the oracle.
