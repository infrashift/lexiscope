---
title: Ruleset Schema
description: The fields of a lexiscope ruleset, a rule and its parameters.
sidebar:
  order: 3
---

`internal/ruleset/schema.cue` defines the schema. The schema closes each definition, so a field that the schema does not list fails.

## `#Ruleset`

| Field | Type | Meaning |
|---|---|---|
| `name` | string | The name of the ruleset. A load without a name gets the names of its sources, for example `spelling`. |
| `description` | string | Optional. |
| `legal_text` | `#LegalText` | The legal text setting. The schema gives its value, so a ruleset does not have to set it. |
| `lexicon` | map of `#Concept` | One approved term for each concept. |
| `vocabulary` | set of terms | Approved technical terms. STE-100-06 and STE-100-07 do not report them. |
| `misspellings` | map from a word to a word | Known misspellings and their correct words. Each key is one lower-case word. The `misspellings` check reports each key. |
| `rules` | map of `#Rule` | The rules, with the rule ID as the key. |

A set of terms is a CUE struct with `true` values: `{okfw: true}`. A file adds a term to a set. It can not remove a term.

## `#LegalText`

| Field | Type | Meaning |
|---|---|---|
| `suppress` | bool | `true` by default: each finding of legal text is suppressed. Set `false` to report the findings of legal text. |
| `phrases` | set of terms | The legal phrases. The schema holds the built-in phrases. A file can add a phrase. It can not remove a phrase. |

Legal text is a license file, or a source comment or a Markdown paragraph with a phrase or a copyright notice. In Markdown, each paragraph after a legal paragraph is legal text up to the next heading. Keep project text out of a legal section. [Legal text](../../guides/rulesets/#legal-text) in the rulesets guide tells more.

## `#Concept`

| Field | Type | Meaning |
|---|---|---|
| `approved` | string | The approved term. |
| `unapproved` | list of strings | Synonyms. STE-100-05 replaces each with the approved term. |
| `nominalizations` | list of strings | Noun forms. STE-100-06 replaces each with the approved verb. |

## `#Rule`

| Field | Type | Meaning |
|---|---|---|
| `id` | string | The key of the rule. lexiscope sets it. |
| `enabled` | bool | `true` by default. |
| `severity` | `error`, `warning` or `note` | Required. |
| `scope` | see below | The text that the rule reads. |
| `check` | see below | The check function. |
| `title` | string | A short name of the rule. |
| `message` | string | The text of a finding. The engine replaces `{words}`, `{max_words}`, `{term}` and `{replacement}`. |
| `params` | `#Params` | The parameters of the check. |

Scopes: `procedural_sentence`, `descriptive_sentence`, `any_sentence`, `heading`, `comment` and `token`.

## Checks and their parameters

| Check | Required | Optional |
|---|---|---|
| `max_words` | `max_words` | `procedural_markers` |
| `banned_terms` | `tokens` | `exceptions` |
| `term_substitution` | `swap` | `exceptions` |
| `passive_voice` | `auxiliaries` | `suffixes`, `participles`, `exceptions` |
| `nominalizations` | `suffixes` | `swap`, `exceptions` |
| `ambiguous_gerunds` | none | `exceptions` |
| `possessive_pronouns` | `tokens` | `exceptions` |
| `one_instruction_per_sentence` | `verbs` | `joiners` |
| `regex_ban` | `pattern` | none |
| `misspellings` | none | `exceptions` |

## `#Params`

| Parameter | Type |
|---|---|
| `max_words` | integer above 0 |
| `procedural_markers` | list of `numbered` and `bullet` |
| `tokens`, `exceptions`, `suffixes`, `auxiliaries`, `participles`, `verbs`, `joiners` | set of terms |
| `swap` | map from a term to its replacement |
| `pattern` | regular expression (RE2 syntax) |

For `banned_terms`, `term_substitution` and `possessive_pronouns`, each exception is a phrase. The engine matches a phrase without case and at word boundaries. It removes each term match inside a phrase match. For example, `rules: "STE-100-05": params: exceptions: {"supply chain": true}` keeps the phrase `supply chain` from a finding. The sentence `Supply the key.` still gives a finding. The `misspellings` check reads its exceptions in the same way. For the other word checks, an exception is one word that the check skips.

A word check skips code names, for example `skipFenceOrComment`: a word with a capital letter after its first letter, a digit or an underscore.

A misspelling that is also an approved term of the lexicon or a vocabulary term makes the load fail. The error names the word, for example `conflict.recieve`.
