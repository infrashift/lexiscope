---
x-okfw-id: "01a234e0-fb36-7d50-9776-763f1067dfed"
title: "ISSUE-012: Find misspellings with a spelling ruleset"
type: "Issue"
x-okfw-kind: "issue"
tags:
  - "issue"
  - "phase-12"
  - "ruleset"
  - "spelling"
  - "closed"
x-okfw-created: "2026-12-01T21:51:29-06:00"
x-okfw-timestamp: "2026-12-01T22:23:02-06:00"
description: "lexiscope has no spell check, so a misspelling in a document or a comment gives no finding; a spelling ruleset with a CUE word list adds one."
---

# ISSUE-012: Find misspellings with a spelling ruleset

**Status:** closed · **Phase:** 12

## Description
lexiscope reports style problems, but a misspelling such as `recieve` gives no finding. A project then needs a second tool, for example codespell or typos, with its own configuration and its own report. [ADR-0017](/decisions/adr-0017-a-spelling-ruleset-finds-misspellings-from-a-word-list-in-cue--01a234e0cfa6.md) adds a second built-in ruleset, `spelling`. Its rule `SPELL-01` reports each word of a CUE list of known misspellings, with the correct word.

## Acceptance Criteria
- [x] The schema has the field `misspellings`. Each key is one lower-case word of letters only, and each value is not empty.
- [x] A misspelling that is also an approved term or a vocabulary term makes the load fail, and the error names the word.
- [x] The new check `misspellings` looks up each word in a Go map and skips code names. Its time does not grow with the list size.
- [x] The replacement starts with a capital letter when the word starts with a capital letter.
- [x] `exceptions` keeps a word of the list from a finding, as ADR-0015 tells.
- [x] `rules/spelling/` embeds `spelling.cue` and `misspellings.cue`. `ruleset.Builtins` returns `ste-100` and `spelling`.
- [x] The header of `misspellings.cue` names the source of the list, its version and its license.
- [x] A test fails when the built-in list has more than `MaxMisspellings` (4,096) entries.
- [x] A load without a concrete `name` gets its name from its sources. `-r ste-100 -r spelling` and `-r spelling` both load.
- [x] `TestMisspellings` covers a Markdown sentence, a heading, a Go comment, a code name, a capital letter and an exception.
- [x] The self-check loads `spelling` in `ZMakefile` and in `Makefile`, and the repository has no misspelling of the list.
- [x] The docs site has the `spelling` ruleset on the rules page and the field `misspellings` on the ruleset schema page.
- [x] `zmake check` and `make check` pass.

## Notes
- lexiscope uses the Apache License 2.0 ([ADR-0018](/decisions/adr-0018-lexiscope-uses-the-apache-license-2-0--01a234e402f5.md)). Select a list with a license that fits it, for example MIT or Apache-2.0. The list of the typos project is a candidate. Read its license before the import.
- Select the most frequent misspellings first. Each key is one word.
- The parity of STE-100-01 to STE-100-04 with `scripts/ste-check.py` does not change.

## Resolution
- `internal/ruleset/schema.cue` has the field `misspellings` with the key pattern `^[a-z]+$`, the check `misspellings` and the conflict with the approved terms and the vocabulary.
- `rules/spelling/` embeds `spelling.cue` (SPELL-01) and `misspellings.cue` (4,096 entries). `ruleset.Builtins` returns `ste-100` and `spelling`.
- `ruleset.Load` names a load without a concrete name after its `--ruleset` names. A built-in default or a name of a user file stays.
- The engine check `misspelled` looks up each word in a map, skips code names, and keeps the capital letter of a word. `outside` removes the words of an exception phrase ([ADR-0015](/decisions/adr-0015-an-exception-phrase-keeps-a-term-check-from-a-finding--01a22e52eca7.md)).
- `rules inspect` prints the misspellings. The self-check loads `spelling` in `ZMakefile` and `Makefile`. The repository had no misspelling of the list, other than one example in a code comment.
- The CUE load of the list takes 0.12 s. A scan of the docs of eight other projects gave 36 findings, all of them real misspellings.

### The selection of the entries
lexiscope uses the `words.csv` of typos-dict at commit `b41eb62e9a8096c9ba6636e2365d3f56018a203c` (MIT OR Apache-2.0, [ADR-0018](/decisions/adr-0018-lexiscope-uses-the-apache-license-2-0--01a234e402f5.md)). The list has 95,924 entries. An entry stays when each of these conditions is true:
1. It has one correct word, and the key has 4 letters or more.
2. The key is within 2 edits of the correct word.
3. The Go 1.27.3 source tree has no key, and it has the correct word 50 times or more.
4. No system dictionary of English, French, German, Italian, Portuguese or Spanish contains the key.

Then the entries in two Go modules or more of a module cache come first (346 entries). The keys of 5 letters or more fill the remainder. The frequency of the correct word sets their order, with 2 keys for each word at most. A person read the result and removed 17 entries, for example the code names `smove` and `udid` and the product name `canva`. The dictionaries and the corpora only select entries. lexiscope copies no text from them.

## Related
- [ADR-0004](/decisions/adr-0004-cue-rulesets-and-one-lexicon-as-the-source-of-the-substitution-rules--01a1ed42b872.md)
- [ADR-0009](/decisions/adr-0009-the-self-check-fails-on-each-finding-with-a-repository-vocabulary--01a1ee772cc7.md)
- [ADR-0015](/decisions/adr-0015-an-exception-phrase-keeps-a-term-check-from-a-finding--01a22e52eca7.md)
