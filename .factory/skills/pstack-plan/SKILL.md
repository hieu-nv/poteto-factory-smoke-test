---
name: pstack-plan
description: Headless planning procedure for the Intake and Plan stage that designs data shapes, scopes affected files, and emits intake_plan JSON.
metadata:
  source_repo: "cursor/plugins/pstack"
  source_version: "0.15.51"
  source_rev: "af458a9b16b38f5777f6961c27cd628910380dfa"
---

# pstack plan

Produce a concrete, minimal implementation plan without modifying any file.

## Inputs to inspect

1. Read the work item title, body, and acceptance criteria.
2. Read `ScopeInputs.steering_notes` when present. Treat steering notes as priority corrections from an operator retry.
3. Read every repository file likely to change, plus its existing tests and callers.

## Design steps

1. Restate the goal in one sentence and define the smallest change that meets it.
2. Name the core data shape and type boundaries before describing control flow. Keep state owned by one package.
3. Check whether an existing helper or package already handles the task. Reuse it instead of introducing a duplicate path.
4. Identify the exact files to create or modify. Keep changes confined to the required packages.
5. Check risk boundaries:
   - Note any touched path matching `.factory/**`, `.github/**`, `go.mod`, `go.sum`, or `internal/auth/**`.
   - Note whether the change alters public HTTP routes, CLI flags, JSON field names, or error values.
   - Note if the expected diff approaches 8 files or 250 lines.
   - Return `risk_notes: []` when no elevated risk applies.
6. List concrete verification commands that prove the requested behavior. Include `go vet ./... && go test -race ./...` plus targeted CLI or HTTP checks when behavior changes.

## Output contract

Return one JSON object matching the `intake_plan` schema with no extra fields:

- `goal_summary`: non-empty single-sentence goal statement.
- `data_shape`: non-empty description of types, fields, and state ownership.
- `affected_files`: repo-relative paths expected to change.
- `verification_commands`: non-empty list of exact commands to run.
- `risk_notes`: list of concrete risks, or `[]` when none apply.

## Boundaries

- Do not edit files, create commits, run destructive commands, or emit speculative redesigns outside the work item.
- Do not decide unattended gate skipping yourself. Server-side post-diff guards evaluate the actual diff after `build`.
