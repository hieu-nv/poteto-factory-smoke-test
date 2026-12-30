---
name: pstack-core
description: Shared headless engineering rules for all pstack factory stages in poteto-factory-smoke-test.
metadata:
  source_repo: "cursor/plugins/pstack"
  source_version: "0.15.51"
  source_rev: "af458a9b16b38f5777f6961c27cd628910380dfa"
---

# pstack core

Follow these rules on every stage of `poteto-factory-smoke-test`.

## Headless execution constraints

- Do not ask a person a question or wait for chat replies. Make reversible choices inside your stage scope and state what you chose.
- Do not invoke interactive editor commands, external subagent harnesses, or local plugin files outside this repository.
- Stay inside your assigned stage permission boundary. Never push from non-ship stages, never edit tracked files from read-only stages, and never open pull requests outside the server delivery path.
- Never claim a command passed unless you ran it in this attempt and read its exit code and output.

## Engineering principles

- Read existing code before proposing or writing edits. Match repository naming, error types, and package layout.
- Name the data shape before writing control flow. Keep state owned in one place and make illegal states hard to construct.
- Prefer deletion and the smallest change that solves the task. Do not add speculative abstractions, dead parameters, or wrapper layers with one caller.
- Validate untrusted input at system boundaries and trust typed internal structs below them.
- Fix root causes at the first point where behavior diverges. Do not mask failures with broad fallbacks or silent error drops.
- Make operations idempotent where retries can happen. Leave clean state after partial failures.
- Test observable behavior rather than private helpers. Keep unit tests deterministic and race-free.
- Keep comments strictly for non-obvious invariants or external constraints. Remove comments that restate the code.
- Write prose in short declarative sentences with straight quotes, no em dashes, and no filler.

## Repository map

- `cmd/tasksvc/main.go`: stdlib HTTP server (`serve`) and JSON-file CLI (`list`, `add`).
- `internal/tasks/store.go`: low-risk thread-safe task store with JSON file persistence.
- `internal/auth/token.go`: protected bearer-token parser and constant-time verifier.
- `.factory/`, `.github/`, `go.mod`, `go.sum`, and `internal/auth/**` are protected paths that force human approval in unattended runs.
- `.tasksvc-store.json` is gitignored so local CLI verification does not dirty tracked files.

## Verification labels

Report every claim with its evidence level:

- **measured**: verified by running a command in this attempt.
- **inferred**: traced from concrete file and line evidence without executing that path.
- **unproven**: not yet executed or confirmed.
