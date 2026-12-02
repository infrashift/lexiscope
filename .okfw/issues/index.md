# issues

<!-- okfw:generated — maintained by okfw; edits here are overwritten -->

## Concepts

* [ISSUE-001: Bootstrap the repository, the gates, the wiki and the docs site](issue-001-bootstrap-the-repository-the-gates-the-wiki-and-the-docs-site--01a1ed42b886.md) - Create the Go module, the package layout, the build files, the OKF wiki, the docs site and the Pages workflow.
* [ISSUE-002: CLI, version and ruleset overrides, and the Go port of nasa-lint](issue-002-cli-version-and-ruleset-overrides-and-the-go-port-of-nasa-lint--01a1ed42b88b.md) - Add the cobra CLI, the version package, golangci-lint and a Go port of nasa-lint.py.
* [ISSUE-003: CUE ruleset engine and the ste-100 ruleset](issue-003-cue-ruleset-engine-and-the-ste-100-ruleset--01a1ed42b891.md) - Add the CUE schema, the loader, the lexicon projection, the overrides and the ste-100 ruleset.
* [ISSUE-004: Prose and comment engine, and parity with ste-check](issue-004-prose-and-comment-engine-and-parity-with-ste-check--01a1ed42b897.md) - Add the Markdown extractor, the comment extractor with ztree, the rule checks and the parity test against the oracle.
* [ISSUE-005: SARIF reports and the self-check](issue-005-sarif-reports-and-the-self-check--01a1ed42b89d.md) - Add the SARIF 2.1.0 and 2.2 reports and run the self-check on the repository.
* [ISSUE-006: ztree comment coverage](issue-006-ztree-comment-coverage--01a1f474ef49.md) - Test the comments of each ztree grammar that lexis reads, and record what lexis does when ztree cannot parse a file.
* [ISSUE-007: C++ comments](issue-007-c-comments--01a1f4750b43.md) - lexis does not read the comments of C++ files, although ztree has a C++ grammar.
* [ISSUE-008: semscope in the lint task](issue-008-semscope-in-the-lint-task--01a1f5142ec2.md) - zmake lint checks the Power of 10 rules with cmd/nasa-lint only, and lexis has no semscope overlay.
* [ISSUE-009: The tool is lexiscope](issue-009-the-tool-is-lexiscope--01a1f543cb30.md) - The tool gets the official name lexiscope, and lexis stays as a short alias.
* [ISSUE-010: C# comments](issue-010-c-sharp-comments--01a1fec6a21f.md) - lexiscope does not read the comments of C# files, and it skips the prose in the XML doc tags of a C# doc comment.
* [ISSUE-011: Term checks ignore exceptions](issue-011-term-checks-ignore-exceptions--01a22e52ec9c.md) - The term checks banned_terms and term_substitution ignore the exceptions parameter, so a user file cannot keep a phrase such as supply chain from a finding.
* [ISSUE-012: Find misspellings with a spelling ruleset](issue-012-find-misspellings-with-a-spelling-ruleset--01a234e0fb36.md) - lexiscope has no spell check, so a misspelling in a document or a comment gives no finding; a spelling ruleset with a CUE word list adds one.
* [ISSUE-013: The release task writes no license and no third-party notices](issue-013-the-release-task-writes-no-license-and-no-third-party-notices--01a234fe476f.md) - zmake release writes the binaries and the checksums into dist/ without LICENSE and without the notices of the MIT, BSD and Apache code that each binary links.
* [ISSUE-014: Legal text gives findings that a project cannot fix](issue-014-legal-text-gives-findings-that-a-project-cannot-fix--01a2357f48fe.md) - lexiscope reports the sentences of license headers, copyright notices and license files, but only a legal authority can change that text, so lexiscope must suppress those findings by default and count them.

