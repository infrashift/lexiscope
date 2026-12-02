---
title: Make Targets
description: The targets of the lexiscope ZMakefile and Makefile.
sidebar:
  order: 2
---

The `ZMakefile` and the `Makefile` have the same targets. zmake reads the `ZMakefile`. GNU Make reads the `Makefile`.

| Target | Command | Part of `check` |
|---|---|---|
| `check` | Runs `lint`, `test`, `wiki`, `docs-style` and `self-check` | default goal |
| `ztree` | Builds `libztree.a` in `../ztree`, or in `ZTREE_DIR` | through `build`, `test` and `lint` |
| `build` | `go build` with the version from git, into `bin/lexiscope`. It also makes the link `bin/lexis`, the short alias. | no |
| `install` | Runs `build`, then copies `bin/lexiscope` into `$(PREFIX)/bin` and makes the link `lexis` there. `PREFIX` is `~/.local` by default. | no |
| `release` | `scripts/release.sh` with `VERSION=vX.Y.Z`: static Linux binaries for amd64 and arm64, `LICENSE`, `THIRD-PARTY-NOTICES` and `lexiscope-SHA256SUMS`, into `dist/`. See [Release](#release). | no |
| `test` | `go test -race -count=1 ./...` | yes |
| `lint` | `gofmt -l`, `go vet ./...`, golangci-lint 2.15.0 and `go run ./cmd/nasa-lint` | yes |
| `fmt` | `gofmt -w` on the Go directories | no |
| `wiki` | `okfw validate --all` and `okfw validate --okf` | yes |
| `docs-style` | `scripts/ste-check.py` | yes |
| `self-check` | `bin/lexiscope scan` on the documents and the Go comments of lexiscope, with the `ste-100` and `spelling` rulesets and `vocabulary.cue`. It also writes `lexiscope-self.sarif` and `lexiscope-self-v22.sarif`. Each finding fails it. | yes |
| `docs-dev` | Runs this site locally, by default at `http://localhost:4321/lexiscope/` | no |
| `docs-build` | Builds this site into `docs/dist/` | no |

The `check` target does not build this site, so the Go gates do not need bun.
The `docs-dev` and `docs-build` targets install packages with `--frozen-lockfile`. To change a package version, edit `docs/package.json` and run `bun install` in `docs/`.

`scripts/nasa-lint.py` reads Zig files only. `cmd/nasa-lint` is its Go port.

## Release

`zmake release VERSION=vX.Y.Z` builds the binaries of a release. It does not make the tag or the GitHub release.

1. Merge the release changes into `main`, and run `zmake check` on `main`.
2. Run `zmake release VERSION=vX.Y.Z`. The work tree must have no changes.
3. Read the output. It gives the ztree commit and the SHA-256 sums. On an x86-64 host, it runs `lexiscope --version` with the amd64 binary.
4. Make the tag: `git tag -a vX.Y.Z -m "lexiscope vX.Y.Z"` and `git push origin vX.Y.Z`.
5. Make the release: `gh release create vX.Y.Z --verify-tag --title "lexiscope vX.Y.Z" --notes-file <notes> dist/*`.

The task needs Zig 0.17.1 and a ztree checkout. It builds the ztree commit `ZTREE_REF`, `HEAD` by default, from a copy in `.release/`. It does not change the ztree checkout or `go.mod`.

`THIRD-PARTY-NOTICES` gives the license of each part of a binary that lexiscope does not own:

- The Go standard library and each Go module that `go version -m` lists.
- ztree and each grammar in its `third_party/grammars/`.
- The Zig standard library, compiler-rt and musl libc, from the Zig install.
- Each file in `third_party/notices/`. The first line of the file is the title of its section.

The task stops if it does not find a license file. The ztree commit must have a `LICENSE` file.
The binaries are static musl binaries without symbols. Zig cross-compiles both. The task does not run the arm64 binary.
