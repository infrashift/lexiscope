---
x-okfw-id: "01a23575-7ef0-7aa9-a87a-3338ccd2623d"
title: "ADR-0019: The release task writes the license and the third-party notices"
type: "ADR"
tags:
  - "adr"
  - "release"
  - "license"
x-okfw-created: "2026-12-02T00:33:42-06:00"
x-okfw-timestamp: "2026-12-02T00:33:42-06:00"
description: "scripts/release.sh copies LICENSE into dist/ and writes THIRD-PARTY-NOTICES from the build information of the binary, the ztree export and the Zig install, so each release gives the notices of the code that it contains."
---

# ADR-0019: The release task writes the license and the third-party notices

**Status:** Accepted
**Date:** 2026-12-02
**Source:** [ISSUE-013](/issues/issue-013-the-release-task-writes-no-license-and-no-third-party-notices--01a234fe476f.md). User request on 2026-12-02. The user selected the Apache License 2.0 for semscope on the same day.

## Context
- [ADR-0016](/decisions/adr-0016-the-release-task-builds-static-linux-binaries-with-zig-cc--01a22ee4b81c.md) added the release task. It wrote the two binaries and the SHA-256 sums only.
- Each binary contains MIT and BSD code ([ADR-0018](/decisions/adr-0018-lexiscope-uses-the-apache-license-2-0--01a234e402f5.md)). These licenses need their notices with each copy. The v0.3.0 release attached `LICENSE` and a notices file by hand.
- The notices of v0.3.0 did not name two parts of the static binary: the Zig standard library and compiler-rt in `libztree.a`, and musl libc. Both use the MIT license.
- semscope keeps the same copy of `scripts/release.sh`.

## Decision
- `scripts/release.sh` copies `LICENSE` into `dist/`. A program without `LICENSE` stops the script before the build. lexiscope, ztree and semscope use the Apache License 2.0.
- The script writes `dist/THIRD-PARTY-NOTICES`. Each section has a title and the full license file. The sections are, in this order:
  1. The Go standard library: `$(go env GOROOT)/LICENSE`, with the Go version of the binary.
  2. Each Go module that `go version -m` lists for the amd64 binary, with its replacement if it has one. The license file is in the module cache. The ztree binding is not in this list.
  3. ztree: `LICENSE` of the exported ztree commit.
  4. Each grammar in `third_party/grammars/` of that commit.
  5. The Zig standard library and compiler-rt: `LICENSE` of the Zig install.
  6. musl libc: `lib/libc/musl/COPYRIGHT` of the Zig install.
  7. Each file in `third_party/notices/` of the program. The first line is the title. lexiscope has `typos-dict.txt` for the list of misspellings.
- The script stops when it finds no license file, or an empty one, or when a module has a local replacement that is not ztree. A ztree commit without `LICENSE` stops the release.
- A release that stops removes `dist/`, so `dist/*` never holds a part of a release.
- `lexiscope-SHA256SUMS` lists the two binaries, `THIRD-PARTY-NOTICES` and `LICENSE`.
- semscope gets the same copy of the script.

## Consequences
- `gh release create … dist/*` publishes the license and the notices with the binaries. Nobody writes them by hand.
- A change of a Go module, of ztree or of Zig changes the notices in the next release without a change to the script.
- A release of lexiscope needs a ztree commit with `LICENSE`, so ztree pull request 2 must be on the commit that the release builds.
- The notices file is the same for two builds of one commit, so the release stays reproducible.

## Alternatives considered
- **A Go tool such as go-licenses.** Rejected: it is a new dependency ([ADR-0002](/decisions/adr-0002-go-1-26-a-small-set-of-dependencies-and-comments-from-ztree-through-cgo--01a1ed42b868.md)), and it does not know the C code of ztree, Zig or musl.
- **A Python script, as for v0.3.0.** Rejected: the release script is POSIX sh, and the build information, the module cache and the Zig install give all the data.
- **A notices file in the repository.** Rejected: it gets old when a dependency changes.

## Related
- [ADR-0016](/decisions/adr-0016-the-release-task-builds-static-linux-binaries-with-zig-cc--01a22ee4b81c.md)
- [ADR-0018](/decisions/adr-0018-lexiscope-uses-the-apache-license-2-0--01a234e402f5.md)
- [ISSUE-013](/issues/issue-013-the-release-task-writes-no-license-and-no-third-party-notices--01a234fe476f.md)
