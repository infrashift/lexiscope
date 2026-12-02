---
title: Contributing
description: The work loop and the gates of the lexiscope repository.
sidebar:
  order: 2
---

## Work loop

1. Pick the next task in `PLAN.md`.
2. Do the task.
3. Run `zmake check`.
4. Fix each error and each warning, then run `zmake check` again.
5. Go to the next task when the check reports zero errors and zero warnings.

At the end of a phase, update the wiki in `.okfw/` and the pages of this site. Then make one commit for the phase.

## Writing style

All documentation follows ASD-STE100: the Markdown files, the wiki pages, these pages, the CLI help text and the code comments. `zmake docs-style` checks the Markdown files and the wiki pages. `zmake self-check` runs lexiscope on its own documentation and comments with the `ste-100` and `spelling` rulesets, and each finding fails it. Add a technical term of the project to `vocabulary.cue`. Rewrite other text.

## Code rules

The Go source follows the NASA Power of 10 rules. See [Rules](../../reference/rules/) for the checks. `zmake lint` also runs golangci-lint. It needs version 2.15.0 exactly.
