---
x-okfw-id: "01a22e52-eca7-7845-9049-30c9cdf724a3"
title: "ADR-0015: An exception phrase keeps a term check from a finding"
type: "ADR"
tags:
  - "adr"
  - "engine"
  - "ruleset"
x-okfw-created: "2026-11-30T15:18:36-06:00"
x-okfw-timestamp: "2026-11-30T15:18:36-06:00"
description: "banned_terms and term_substitution skip a term match inside a phrase of the exceptions parameter, so a user file can keep a fixed phrase such as supply chain."
---

# ADR-0015: An exception phrase keeps a term check from a finding

**Status:** Accepted
**Date:** 2026-11-30
**Source:** [ISSUE-011](/issues/issue-011-term-checks-ignore-exceptions--01a22e52ec9c.md). User decision on 2026-11-30: change lexiscope, so that the cuix project can keep the phrase `supply chain`.

## Context
STE-100-05 changes each unapproved word of the lexicon to its approved word, for example `supply` to `give`. Some fixed phrases contain such a word and have no STE replacement, for example `supply chain`. A user file can only add to the lexicon and to the term sets, so it cannot remove `supply` from the rule. A vocabulary term that the lexicon lists as unapproved makes the load fail. The schema already allows `exceptions` for `banned_terms` and `term_substitution`, and the docs list it, but the engine ignored it.

## Decision
- `banned_terms`, `term_substitution` and `possessive_pronouns` read `exceptions` as a set of phrases.
- The engine matches the phrases in the text as it matches the terms: without case and at word boundaries.
- The engine removes each term match that a phrase match contains. The same term outside a phrase stays a finding.
- The built-in ruleset sets no exceptions for these rules.

A user file keeps a phrase like this:

```cue
rules: "STE-100-05": params: exceptions: {"supply chain": true}
```

## Consequences
- A project can keep a fixed phrase and still get a finding for each other use of the term.
- An exception matches only its exact words. The plural `supply chains` needs its own entry.
- The parity of STE-100-01 to STE-100-04 with `scripts/ste-check.py` stays, because the built-in ruleset sets no exceptions.

## Alternatives considered
- **Turn STE-100-05 off in the project.** Rejected: the project then loses each other approved-word check.
- **Let a vocabulary term remove an unapproved word.** Rejected: the vocabulary holds single words for STE-100-06 and STE-100-07, and a phrase is more exact than a word.

## Related
- [ADR-0005](/decisions/adr-0005-the-ste-100-rule-ids-with-a-core-group-that-matches-the-oracle-and-an-extended-group--01a1ed42b876.md)
