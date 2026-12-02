---
title: Write a Ruleset
description: Change the ste-100 ruleset with a CUE file, or write a ruleset of your own team.
sidebar:
  order: 2
---

A ruleset is CUE data. lexiscope unifies the schema, the built-in ruleset and each file that `--ruleset` names. The [ruleset schema](../../reference/ruleset-schema/) lists each field.

## How changes combine

CUE unification does not depend on the order of the files. A field can get one concrete value only. The built-in ruleset writes each value that a user can change as a CUE default, for example `max_words: *20 | int`. A user file replaces a default. Two files that give two different values for one field fail with the path of the field and the position in each file.

## Change the built-in ruleset

1. Write a file, for example `house.cue`.
2. Add the changes below that the project needs.
3. Run `lexiscope rules list -r ste-100,house.cue` to see the result.

Turn off a rule:

```cue
rules: "STE-100-07": enabled: false
```

Change a word limit:

```cue
rules: "STE-100-01": params: max_words: 15
```

Change a severity:

```cue
rules: "STE-100-05": severity: "error"
```

Add approved technical terms. STE-100-06 and STE-100-07 do not report them:

```cue
vocabulary: {okfw: true, zmake: true}
```

Add a concept to the lexicon. STE-100-05 then reports each unapproved term, and STE-100-06 reports each noun form:

```cue
lexicon: tell2: {approved: "tell", unapproved: ["apprise"], nominalizations: ["apprisal"]}
```

A user file can add a concept, but it can not change the lists of a built-in concept. CUE lists do not merge.

## Keep a vocabulary file

A project can keep its technical terms in one file, for example `vocabulary.cue`, and load it with each scan. The lexiscope repository does this for its self-check:

```cue
vocabulary: {
	unification: true // CUE unification
	trailing:    true // a trailing comment
}
```

```sh
bin/lexiscope scan --ruleset ste-100 --ruleset vocabulary.cue .
```

Add a term only when it names a concept of the project, a tool or a standard. Rewrite other text. The vocabulary applies to STE-100-06 and STE-100-07 only. The load fails when a vocabulary term is also an unapproved term of the lexicon or a banned term, for example of STE-100-04 or STE-100-09.

## Check the spelling

The built-in ruleset `spelling` holds the rule SPELL-01 and a list of 4,096 common misspellings. Load it next to `ste-100`:

```sh
lexiscope scan --ruleset ste-100 --ruleset spelling docs/
```

Add a misspelling and its correct word. Each key is one lower-case word:

```cue
misspellings: {wrogn: "wrong", recieves: "receives"}
```

Keep a word of the list, for example a product name. The exception matches without case:

```cue
rules: "SPELL-01": params: exceptions: {tilda: true}
```

A user file can add entries, but it can not remove an entry of the built-in list. Use an exception for a word of the list.

## Legal text

A license header, a copyright notice and a license file are legal text. Only a legal authority can change their words, so lexiscope does not report their findings. lexiscope checks legal text, then marks each finding there as suppressed. A suppressed finding does not change the exit status. The summary line counts the suppressed findings:

```text
lexiscope: 0 error(s), 0 warning(s), 0 note(s) in 2 file(s), ruleset ste-100; legal text: 18 finding(s) suppressed in 7 block(s)
```

lexiscope finds legal text in three places:

- **License files.** Each block of a file with the base name `LICENSE`, `LICENCE`, `COPYING`, `NOTICE` or `THIRD-PARTY-NOTICES` is legal text, with or without an extension. For example: `LICENSE.md`.
- **Source comments.** A comment with a legal phrase or a copyright notice is legal text, from its first line to its last line. A comment is a block comment, or line comments on adjacent lines.
- **Markdown.** A paragraph with a legal phrase or a copyright notice is legal text. Each paragraph after it, up to the next heading, is legal text too.

A copyright notice starts with `Copyright` and a year, `(c)` or `©`. The built-in legal phrases mark the common licenses, for example `SPDX-License-Identifier`, `Licensed under the Apache License` and `Permission is hereby granted, free of charge`. Run `lexiscope rules inspect ste-100` to see each phrase.

:::caution[Keep project text out of a legal section]
In Markdown, lexiscope suppresses each paragraph after a legal phrase up to the next heading. A paragraph of project text in that section gets no reported findings. Put legal text under its own heading. Write the text of the project before the legal text, or under a new heading.
:::

In a Go file, put a blank line without `//` between the license header and the package comment. Then the package comment is a separate comment, and lexiscope checks it.

To see the suppressed findings, add `--show-suppressed`. Each suppressed finding ends with `(suppressed: legal text)`:

```sh
lexiscope scan --show-suppressed docs/
```

Add a legal phrase, for example the confidential notice of a company. A phrase matches without case and at word boundaries:

```cue
legal_text: phrases: {"Proprietary and confidential": true}
```

Report the findings of legal text, for example when you write a license:

```cue
legal_text: suppress: false
```

A user file can add a phrase, but it can not remove a built-in phrase.

## Add a rule

A new rule needs each field of `#Rule`. The ID has capital letters, digits and hyphens:

```cue
rules: "DOC-CUSTOM-01": {
	severity: "error"
	scope:    "any_sentence"
	check:    "regex_ban"
	title:    "Do not write TODO in documentation"
	message:  "Remove \"{term}\"."
	params: pattern: "\\bTODO\\b"
}
```

## Write a ruleset without ste-100

A file or a directory alone is a complete ruleset. It needs a `name` and its rules:

```cue
name: "house-style"
rules: "HS-01": {
	severity: "warning"
	scope:    "heading"
	check:    "max_words"
	title:    "Limit the length of a heading"
	message:  "The heading has {words} words."
	params: max_words: 8
}
```

Run `lexiscope rules list -r house/` to load each `.cue` file of the directory `house/`.

## Errors that the schema finds

- A parameter name that the schema does not know: `max_wrods: field not allowed`.
- A check without its required parameter, for example a `regex_ban` rule without `pattern`.
- A term in two roles: approved, and also unapproved or banned. The error names the term, for example `conflict.just: ... approved and also banned by STE-100-04`.
- A rule ID with lowercase letters or spaces.
- A misspelling key with a capital letter, a space or a digit: `field not allowed`.
- A misspelling that is also a vocabulary term or an approved term, for example `conflict.recieve`.
