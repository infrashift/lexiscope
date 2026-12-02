---
x-okfw-id: "01a234fe-476f-7dc8-9c24-84f491aaa6ba"
title: "ISSUE-013: The release task writes no license and no third-party notices"
type: "Issue"
x-okfw-kind: "issue"
tags:
  - "issue"
  - "release"
  - "license"
  - "closed"
x-okfw-created: "2026-12-01T22:23:29-06:00"
x-okfw-timestamp: "2026-12-02T00:34:58-06:00"
description: "zmake release writes the binaries and the checksums into dist/ without LICENSE and without the notices of the MIT, BSD and Apache code that each binary links."
---

# ISSUE-013: The release task writes no license and no third-party notices

**Status:** closed · **Phase:** none

## Description
`zmake release` runs `scripts/release.sh` ([ADR-0016](/decisions/adr-0016-the-release-task-builds-static-linux-binaries-with-zig-cc--01a22ee4b81c.md)). It writes the two binaries and `lexiscope-SHA256SUMS` into `dist/`. Each binary contains ztree and its vendored grammars (MIT). It also contains the Go standard library (BSD) and the Go modules (Apache-2.0, BSD, MIT and Unlicense). The MIT and BSD licenses need their notices with each copy of a binary. The release of v0.3.0 attached `LICENSE` and a notices file by hand.

## Acceptance Criteria
- [x] `zmake release` writes `LICENSE` and `THIRD-PARTY-NOTICES` into `dist/`, and `lexiscope-SHA256SUMS` lists them.
- [x] The notices list each Go module of `go version -m`, the Go standard library and each grammar of ztree, with its license text.
- [x] semscope gets the same change, because it keeps the same copy of `scripts/release.sh`.

## Notes
- [ADR-0018](/decisions/adr-0018-lexiscope-uses-the-apache-license-2-0--01a234e402f5.md) records the license of lexiscope and the duty to give the notices.
- ADR-0021 of ztree records the MIT licenses of its grammars.

## Resolution
[ADR-0019](/decisions/adr-0019-the-release-task-writes-the-license-and-the-third-party-notices--01a235757ef0.md) records the change.

- `scripts/release.sh` copies `LICENSE` and writes `THIRD-PARTY-NOTICES` from the build information of the amd64 binary, the ztree export and the Zig install.
- The notices also name two parts that the notices of v0.3.0 did not name: the Zig standard library with compiler-rt, and musl libc.
- `third_party/notices/typos-dict.txt` gives the notice of the list of misspellings.
- A test release of v0.3.1 on 2026-12-02 wrote 29 sections. `sha256sum -c` passes for the four files. A ztree commit without `LICENSE` stops the task, and the task then removes `dist/`.
- semscope gets the same script and the Apache License 2.0.

## Related
- [ADR-0019](/decisions/adr-0019-the-release-task-writes-the-license-and-the-third-party-notices--01a235757ef0.md)
- [ADR-0016](/decisions/adr-0016-the-release-task-builds-static-linux-binaries-with-zig-cc--01a22ee4b81c.md)
