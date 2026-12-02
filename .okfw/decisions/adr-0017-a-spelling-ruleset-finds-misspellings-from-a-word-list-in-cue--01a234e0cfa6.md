---
x-okfw-id: "01a234e0-cfa6-70b4-aed0-10009893eb28"
title: "ADR-0017: A spelling ruleset finds misspellings from a word list in CUE"
type: "ADR"
tags:
  - "adr"
  - "ruleset"
  - "engine"
  - "spelling"
x-okfw-created: "2026-12-01T21:51:18-06:00"
x-okfw-timestamp: "2026-12-01T22:23:02-06:00"
description: "A second built-in ruleset, spelling, reports each word of a CUE list of known misspellings with its correct word, in the same scan and the same report as ste-100."
status: "stable"
---

# ADR-0017: A spelling ruleset finds misspellings from a word list in CUE

**Status:** Accepted
**Date:** 2026-12-01
**Source:** [ISSUE-012](/issues/issue-012-find-misspellings-with-a-spelling-ruleset--01a234e0fb36.md). User request on 2026-12-01: add a spell check to lexiscope, and keep the word lists in CUE.

## Context
- lexiscope finds style problems, but not misspellings. Tools such as codespell and typos find misspellings. They add a second tool, a second configuration and a second report.
- A dictionary check reports each word that is not in its dictionary. Comments contain code names, short forms, URLs and product names, so a dictionary check gives many false findings.
- A list of known misspellings reports only the words that it lists. Each entry maps a misspelling to the correct word, as the `swap` of STE-100-05 maps an unapproved term to its approved term.
- `matchTerms` tries each term at each word boundary. Its time grows with the text length times the term count, so it cannot use a list of thousands of words.
- Each built-in ruleset sets `name` as a CUE default. Two built-in rulesets in one load give two defaults. Then `name` has no concrete value, and the load fails.
- On 2026-12-01 a test measured the CUE load of the schema, `ste-100` and a generated list (CUE v0.17.1). The load of 4,096 entries took 0.12 s. The load of 8,192 entries took 0.38 s, and the load of 30,000 entries took 2.7 to 4.8 s. The time grows faster than the entry count.

## Decision
- lexiscope gets a second built-in ruleset, `spelling`, in `rules/spelling/`. Its rule `SPELL-01` reports each word of the list.
- The schema gets a top-level field `misspellings`: a map from a misspelling to its correct word. Each key is one lower-case word of letters only, because the word split of the engine ends a word at an apostrophe. A user file adds an entry with `misspellings: {wrogn: "wrong"}`.
- `SPELL-01` uses a new check, `misspellings`. The check reads the top-level field directly, so the rule has no `swap` copy of the list. It splits a block into words and skips code names, as `identifier` tells. It looks up each lower-case word in a Go map. So the time grows with the word count, and not with the list size.
- When a word starts with a capital letter, the replacement starts with a capital letter too.
- `SPELL-01` reads `exceptions` as [ADR-0015](/decisions/adr-0015-an-exception-phrase-keeps-a-term-check-from-a-finding--01a22e52eca7.md) tells. A project keeps a word of the list, for example the name `Tilda`, with `rules: "SPELL-01": params: exceptions: {tilda: true}`.
- A misspelling that is also an approved term or a vocabulary term makes the load fail. The conflicts of the lexicon work the same way.
- `SPELL-01` has the scope `token`, so it checks each block: sentences, steps, headings and comments. Its severity is `*"warning"`.
- The `spelling` ruleset sets no `name` and no `description`. When the load gives no concrete `name`, the loader sets `name` from the `--ruleset` names, joined with ` + `. A load of `ste-100` and `spelling` keeps the name `ste-100`.
- The built-in list has `spelling.MaxMisspellings` (4,096) entries or fewer, so the CUE load stays near 0.12 s. A test fails when the built-in list has more entries. A load accepts `ruleset.MaxTerms` (65,536) misspellings or fewer in all.
- The first list comes from the `words.csv` of the typos project (MIT OR Apache-2.0), commit `b41eb62`. lexiscope uses it under the Apache License 2.0 ([ADR-0018](/decisions/adr-0018-lexiscope-uses-the-apache-license-2-0--01a234e402f5.md)). The header of `misspellings.cue` names the source, the commit, the license and the changes. After the import, the project keeps the list in CUE by hand. No script makes the list again. [ISSUE-012](/issues/issue-012-find-misspellings-with-a-spelling-ruleset--01a234e0fb36.md) records the selection of the entries.
- A scan runs `spelling` only when a `--ruleset` flag names it, for example `lexiscope scan -r ste-100 -r spelling`.
- The findings of all rulesets of one load go into one report. A SARIF report has one run. The prefix of the rule ID (`STE-100` or `SPELL`) tells the ruleset of each finding.

## Consequences
- A project gets the spell check in the same scan, the same SARIF file and the same CUE files as the style checks.
- The check finds only the misspellings of the list. A new misspelling needs a new entry.
- Each key is one word. A misspelling of two words, or a misspelling with an apostrophe, can not be a key.
- `lexiscope rules inspect spelling` prints the full list.
- The self-check loads `spelling`, so each misspelling in the repository fails `zmake check`.
- STE-100-01 to STE-100-04 do not change, so the parity with `scripts/ste-check.py` stays.
- A project file with thousands of entries makes each load slow. If a project needs a longer list, a later phase can decode `misspellings` outside the schema.

## Alternatives considered
- **A dictionary check, with Hunspell or a full word list.** Rejected for this phase: it reports each unknown word, so comments give many false findings. The approved-word check of ASD-STE100 needs the same lookup, so a later phase can add both.
- **A rule `STE-100-12` in `ste-100`.** Rejected: ASD-STE100 does not define a spell check. A separate ruleset lets a project turn on one of the two.
- **Use `term_substitution` for the list.** Rejected: `matchTerms` tries each term at each word boundary, so the time grows with the list size.
- **Run codespell or typos next to lexiscope.** Rejected: the project then has a second tool, a second configuration and a second report.
- **Keep the list in a text file.** Rejected: the user keeps the word lists in CUE. CUE also gives the schema check, the conflict check and the user overrides of the other rulesets.
- **Write one SARIF file for each ruleset.** Rejected: the rule IDs already tell the ruleset of each finding. A split adds output flags and file names, but no new data. A project that wants two files runs lexiscope two times, with a different `--ruleset` and `-o` each time.
- **Run each ruleset on its own, at the same time.** Rejected: the rulesets of one load share the vocabulary, and the conflict check needs all of them in one CUE value. The engine runs all rules in one pass over each block, so lexiscope parses each file one time. If a scan needs more speed, the unit of parallel work is the file, not the ruleset. ztree allows calls from more than one goroutine ([ADR-0002](/decisions/adr-0002-go-1-26-a-small-set-of-dependencies-and-comments-from-ztree-through-cgo--01a1ed42b868.md)).

## Related
- [ADR-0004](/decisions/adr-0004-cue-rulesets-and-one-lexicon-as-the-source-of-the-substitution-rules--01a1ed42b872.md)
- [ADR-0005](/decisions/adr-0005-the-ste-100-rule-ids-with-a-core-group-that-matches-the-oracle-and-an-extended-group--01a1ed42b876.md)
- [ADR-0009](/decisions/adr-0009-the-self-check-fails-on-each-finding-with-a-repository-vocabulary--01a1ee772cc7.md)
- [ADR-0015](/decisions/adr-0015-an-exception-phrase-keeps-a-term-check-from-a-finding--01a22e52eca7.md)
