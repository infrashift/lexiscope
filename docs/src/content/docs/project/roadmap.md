---
title: Roadmap
description: The phases of the lexiscope plan and their status.
sidebar:
  order: 1
---

`PLAN.md` in the repository holds the full plan. Each phase has a mirror issue in the wiki.

| Phase | Content | Status |
|---|---|---|
| 1 | Bootstrap: Go module, gates, wiki and this site | done |
| 2 | CLI, version and ruleset overrides, and the Go port of `nasa-lint.py` | done |
| 3 | CUE ruleset engine and the `ste-100` ruleset | done |
| 4 | Prose and comment engine, and parity with `scripts/ste-check.py` | done |
| 5 | SARIF reports and the self-check | done |
| 6 | Comment tests for each ztree grammar, and a ztree error fails the scan | done |
| 7 | C++ comments | done |
| 8 | semscope in the lint task | done |
| 9 | The tool is `lexiscope`, with the short alias `lexis` | done |
| 10 | C# comments and the text of XML doc tags | done |
| 11 | Exception phrases for the term checks | done |
| 12 | The `spelling` ruleset: SPELL-01 and a CUE list of misspellings | done |
| 13 | Legal text: lexiscope suppresses and counts the findings of license headers, copyright notices and license files | done |

## Releases

| Version | Date | Content |
|---|---|---|
| [v0.1.0](https://github.com/infrashift/lexiscope/releases/tag/v0.1.0) | 2026-11-21 | Phases 1 to 10. Static Linux binaries for amd64 and arm64. |
| [v0.2.0](https://github.com/infrashift/lexiscope/releases/tag/v0.2.0) | 2026-11-30 | Phase 11: the term checks read exception phrases. The build scans for secret leaks with whac. Static Linux binaries for amd64 and arm64. |
| [v0.3.0](https://github.com/infrashift/lexiscope/releases/tag/v0.3.0) | 2026-12-01 | Phase 12: the `spelling` ruleset. lexiscope and ztree use the Apache License 2.0. Static Linux binaries for amd64 and arm64. |
| [v0.4.0](https://github.com/infrashift/lexiscope/releases/tag/v0.4.0) | 2026-12-02 | Phase 13: lexiscope suppresses and counts the findings of legal text. The release task writes `LICENSE` and `THIRD-PARTY-NOTICES`. Static Linux binaries for amd64 and arm64. |
