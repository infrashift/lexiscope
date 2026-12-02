---
x-okfw-id: "01a2357f-0772-7f20-9e0a-814044fbc278"
title: "ADR-0020: lexiscope suppresses the findings of legal text by default"
type: "ADR"
tags:
  - "adr"
  - "legal"
  - "ruleset"
  - "parser"
x-okfw-created: "2026-12-02T00:44:07-06:00"
x-okfw-timestamp: "2026-12-02T01:01:35-06:00"
description: "A license header, a copyright notice or a license file is legal text that a project cannot change, so lexiscope finds it with built-in phrases and reports its findings as suppressed, with a count, unless a ruleset sets legal_text.suppress to false."
status: "stable"
---

# ADR-0020: lexiscope suppresses the findings of legal text by default

**Status:** Accepted
**Date:** 2026-12-02
**Source:** [ISSUE-014](/issues/issue-014-legal-text-gives-findings-that-a-project-cannot-fix--01a2357f48fe.md). User request on 2026-12-02: lexiscope often reports license blocks, but only a legal authority can change them. The user then asked for a count of the suppressed text, and for a clear warning about prose after legal text in Markdown.

## Context
- A license header, a copyright notice and a license file are legal text. Their words have legal force, so a project cannot rewrite them to satisfy ASD-STE100.
- On 2026-12-02, a scan of an Apache License 2.0 header in a Go file and an MIT `LICENSE.md` gave 18 findings, 4 of them errors. One MIT sentence has 66 words.
- The header of the Apache License 2.0 has three paragraphs in one comment. Most findings are in the third paragraph ("Unless required by applicable law…"), and it has no phrase that names a license. So the unit of legal text is the full comment, not the paragraph.
- An exception of [ADR-0015](/decisions/adr-0015-an-exception-phrase-keeps-a-term-check-from-a-finding--01a22e52eca7.md) keeps one phrase from the findings of one term rule. It does not stop a sentence-length finding or a passive-voice finding. A default list of exceptions cannot cover a license text.
- An inline comment that turns off the check adds text into a legal block or next to it. Many projects do not want that. Each file then needs the comment.
- `--exclude` skips a full file only. A source file has a license header and code comments that lexiscope must check.
- `scripts/ste-check.py`, the oracle of STE-100-01 to STE-100-04, has no rule for legal text ([ADR-0005](/decisions/adr-0005-the-ste-100-rule-ids-with-a-core-group-that-matches-the-oracle-and-an-extended-group--01a1ed42b876.md)).

## Decision
- The schema gets a field `legal_text` in `#Ruleset`, with two fields:
  - `suppress: *true | bool`. The default suppresses the findings of legal text. A ruleset file sets `legal_text: suppress: false` to report them.
  - `phrases`, a set of terms. The schema gives the built-in phrases. A ruleset file adds a phrase, for example the confidential notice of a company. A file cannot remove a built-in phrase.
- The built-in phrases mark the common licenses:
  - `SPDX-License-Identifier` and `SPDX-FileCopyrightText`
  - `Licensed under the Apache License`
  - `Permission is hereby granted, free of charge` and `The above copyright notice and this permission notice` (MIT)
  - `Redistribution and use in source and binary forms` (BSD)
  - `This program is free software` and `This library is free software` (GPL and LGPL)
  - `This Source Code Form is subject to the terms of the Mozilla Public License` (MPL)
  - `THE SOFTWARE IS PROVIDED` and `WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND`
- A copyright notice is legal text too: a paragraph that starts with "Copyright" and a year, "(c)" or "©", or with "©" and a year. lexiscope finds it with a fixed pattern in Go.
- lexiscope matches a phrase without case and at word boundaries, as for an exception phrase. A line break in the source is one space.

### The legal blocks
- A file with the base name `LICENSE`, `LICENCE`, `COPYING`, `NOTICE` or `THIRD-PARTY-NOTICES`, with or without an extension and in any case, is legal text. For example: `LICENSE.md`.
- A source comment with a phrase or a copyright notice is legal text. A comment is a block comment, or a run of line comments on adjacent lines ([ADR-0002](/decisions/adr-0002-go-1-26-a-small-set-of-dependencies-and-comments-from-ztree-through-cgo--01a1ed42b868.md)).
- In Markdown, a paragraph with a phrase or a copyright notice is legal text. The paragraphs after it, up to the next heading, are legal text too. The heading and the paragraphs before the phrase are not.
- `internal/parser` does not read the ruleset. It gives each block the number of its unit: the comment in a source file, or the section in Markdown. `internal/engine` marks the legal blocks.

### Suppressed findings
- The engine runs each rule on a legal block, as on each other block. It marks each finding of a legal block as suppressed, with the reason `legal text`. This applies to each rule of each ruleset, `SPELL-01` too.
- A suppressed finding does not count for `--fail-on` and the exit status.
- The text report does not show a suppressed finding. When a scan has a legal block, the summary line adds the counts, for example `legal text: 18 finding(s) suppressed in 3 block(s)`. A scan without legal text keeps the current summary line.
- `scan --show-suppressed` shows each suppressed finding in the text report, with the mark `(suppressed: legal text)`.
- The JSON report keeps `findings` as now. It adds the array `suppressed`, and the counts `suppressed` and `legal_blocks` in the summary.
- The SARIF report gives each suppressed finding a `suppressions` entry with the kind `external`, the status `accepted` and the `justification` text `legal text (ADR-0020)`. GitHub code scanning does not show a suppressed result as an alert.
- `rules inspect` shows `legal_text`.

### Parity with the oracle
- The oracle has no rule for legal text, so it reports the findings that lexiscope suppresses. The parity tests compare the oracle with the reported findings and the suppressed findings together.
- The fixture `violations/t_legal.md` has MIT text under a heading. The parity test proves the sum. `TestLegalFixture` proves that lexiscope suppresses the findings of that section only.
- The spec [Known differences from ste-check](/specs/known-differences-from-ste-check--01a1ee352a3c.md) gets no row. It gets a note on the sum.

### Prose after legal text in Markdown
- lexiscope suppresses each paragraph after a phrase up to the next heading. So a paragraph of prose after legal text in one section gets no reported findings.
- A caution box in the rulesets guide tells this risk. It tells users to put legal text under its own heading. Other text goes before it or under a new heading.
- The ruleset schema page and the help of `--show-suppressed` give the same rule.
- The count in the summary line and `--show-suppressed` show the suppressed text, so a user can find prose in a legal section.

## Consequences
- A license header or a license file gives no reported findings without a configuration. A project does not change legal text, and it does not keep a list of exceptions for it.
- The summary line and `--show-suppressed` make the suppressed text visible. No finding disappears without a count.
- The reported findings and the suppressed findings together match the oracle, so the parity of STE-100-01 to STE-100-04 stays complete.
- A project that writes its own legal text, for example a lawyer who edits a license, sets `suppress: false` to see the findings.
- lexiscope suppresses a comment that mixes legal text and prose. In Go, a blank line without `//` keeps the package comment separate from the license header, as `go doc` needs.
- Prose after legal text in one Markdown section gets no reported findings. The docs tell users to put legal text under its own heading.
- The engine checks legal text too, so a scan of legal text takes the same time as now.
- A tool that reads the JSON report and counts `findings` gets the same count as before for text that is not legal text.

## Alternatives considered
- **A default list of exceptions.** Rejected: an exception is a phrase of one term rule. It cannot stop the findings of STE-100-01, STE-100-02 or STE-100-03. The list must also hold each sentence of each license.
- **An inline comment that turns off the check.** Rejected: it adds text into a legal block or next to it, and each file needs it.
- **Skip legal text without a check.** Rejected: a count of skipped blocks cannot match the finding count of the oracle. Suppressed findings give the count, the parity and the SARIF `suppressions`.
- **Put suppressed findings in the JSON `findings` array with a flag.** Rejected: a tool that counts the array gets a different count.
- **A finding for each paragraph without a phrase after a legal paragraph.** Rejected: the full text of a license has many such paragraphs, so the finding is noise. The caution box and the count tell the risk.
- **Mark only the paragraph with the phrase.** Rejected: most findings of an Apache header are in a paragraph without a license phrase.
- **Mark only the first comment of a source file.** Rejected: a license notice can come after a build tag or a shebang line. An SPDX line can come later in the file.
- **A CLI flag for the setting.** Rejected for now: a ruleset field keeps the setting with the other settings of a project. A one-line CUE file sets it.

## Related
- [ADR-0004](/decisions/adr-0004-cue-rulesets-and-one-lexicon-as-the-source-of-the-substitution-rules--01a1ed42b872.md)
- [ADR-0015](/decisions/adr-0015-an-exception-phrase-keeps-a-term-check-from-a-finding--01a22e52eca7.md)
- [ADR-0018](/decisions/adr-0018-lexiscope-uses-the-apache-license-2-0--01a234e402f5.md)
