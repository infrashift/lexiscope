---
x-okfw-id: "01a234e4-02f5-7ce8-80c4-08c44998ed35"
title: "ADR-0018: lexiscope uses the Apache License 2.0"
type: "ADR"
tags:
  - "adr"
  - "license"
x-okfw-created: "2026-12-01T21:54:47-06:00"
x-okfw-timestamp: "2026-12-01T21:54:47-06:00"
description: "The repository gets the Apache License 2.0 in LICENSE, so a user knows the terms and the spelling ruleset can copy a word list with a license that fits."
---

# ADR-0018: lexiscope uses the Apache License 2.0

**Status:** Accepted
**Date:** 2026-12-01
**Source:** User decision on 2026-12-01. [ISSUE-012](/issues/issue-012-find-misspellings-with-a-spelling-ruleset--01a234e0fb36.md) needs a license before the import of a misspelling list.

## Context
- The repository had no `LICENSE` file, so a user had no right to copy or change lexiscope.
- [ADR-0017](/decisions/adr-0017-a-spelling-ruleset-finds-misspellings-from-a-word-list-in-cue--01a234e0cfa6.md) copies a word list of another project into `rules/spelling/`. The license of that list must fit the license of lexiscope.
- The Go dependencies use Apache-2.0, BSD, MIT and Unlicense terms. Each of them fits the Apache License 2.0.

## Decision
- `LICENSE` holds the text of the Apache License 2.0, without changes. Its SHA-256 is `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`, the hash of `LICENSE-2.0.txt` from apache.org.
- `README.md` names the license.
- A word list that lexiscope copies has a license that fits Apache-2.0, for example MIT or Apache-2.0. The header of the CUE file names the source and its license.

## Consequences
- A user can use, copy, change and distribute lexiscope under the terms of the Apache License 2.0, with its patent grant.
- A word list under CC BY-SA or a GPL license does not fit, because these licenses add share-alike terms.
- The release task ([ADR-0016](/decisions/adr-0016-the-release-task-builds-static-linux-binaries-with-zig-cc--01a22ee4b81c.md)) writes the binaries without `LICENSE`. A later change can put `LICENSE` into `dist/`.
- ztree also uses the Apache License 2.0 (ADR-0021 of ztree). lexiscope links `libztree.a` into each binary, and `libztree.a` contains the MIT code of the vendored grammars. A binary release must give the MIT notices of `third_party/grammars/` in ztree with the binary.

## Alternatives considered
- **MIT.** Rejected: the user selected Apache-2.0. Apache-2.0 also has an explicit patent grant.
- **No license.** Rejected: without a license, a user has no right to use the code, and the import of a word list has no clear terms.

## Related
- [ADR-0002](/decisions/adr-0002-go-1-26-a-small-set-of-dependencies-and-comments-from-ztree-through-cgo--01a1ed42b868.md)
