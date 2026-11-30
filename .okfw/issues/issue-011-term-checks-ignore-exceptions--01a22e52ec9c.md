---
x-okfw-id: "01a22e52-ec9c-79c2-9726-5317143e3074"
title: "ISSUE-011: Term checks ignore exceptions"
type: "Issue"
x-okfw-kind: "issue"
tags:
  - "issue"
  - "phase-11"
  - "engine"
  - "closed"
x-okfw-created: "2026-11-30T15:18:36-06:00"
x-okfw-timestamp: "2026-11-30T15:18:36-06:00"
description: "The term checks banned_terms and term_substitution ignore the exceptions parameter, so a user file cannot keep a phrase such as supply chain from a finding."
---

# ISSUE-011: Term checks ignore exceptions

**Status:** closed · **Phase:** 11

## Description
The ruleset schema page lists `exceptions` as an optional parameter of `banned_terms` and `term_substitution`. The engine reads `exceptions` only for the passive voice, the noun forms and the -ing forms. So a user file cannot keep a fixed phrase from a term finding. For example, STE-100-05 changes `supply` to `give`, and a project that writes `supply chain` cannot keep the phrase. The vocabulary does not help: a term that the lexicon lists as unapproved cannot also be a vocabulary term.

## Acceptance Criteria
- [x] `banned_terms` and `term_substitution` (and `possessive_pronouns`) skip a term match inside a phrase of `exceptions`. The same term outside the phrase is still a finding.
- [x] An exception matches without case and at word boundaries, as a term does.
- [x] The built-in ruleset sets no exceptions for these rules, so the parity of STE-100-01 to STE-100-04 with `scripts/ste-check.py` stays.
- [x] `TestTermExceptions` covers a phrase of STE-100-05 and a phrase of STE-100-04.
- [x] The ruleset schema page tells how an exception works for a term check.
- [x] `zmake check` and `make check` pass.

## Resolution
- `engine.New` keeps the exceptions of a term check, longest first, in `compiled.phrases`.
- `outside` removes each term match that a match of an exception phrase contains ([ADR-0015](/decisions/adr-0015-an-exception-phrase-keeps-a-term-check-from-a-finding--01a22e52eca7.md)).

## Related
- [ADR-0005](/decisions/adr-0005-the-ste-100-rule-ids-with-a-core-group-that-matches-the-oracle-and-an-extended-group--01a1ed42b876.md)
