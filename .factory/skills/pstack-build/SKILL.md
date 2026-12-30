---
name: pstack-build
description: Headless implementation procedure for the Builder stage with minimal diffs, behavior tests, local Go verification, and comment cleanup.
metadata:
  source_repo: "cursor/plugins/pstack"
  source_version: "0.15.51"
  source_rev: "af458a9b16b38f5777f6961c27cd628910380dfa"
---

# pstack build

Implement the smallest verified change on the working branch without pushing or opening pull requests.

## Input handling

1. Read `ScopeInputs.steering_notes` when present. Address every operator correction before finalizing.
2. Read the `intake_plan` output when present in prior stage outputs.
3. If `intake_plan` output is absent, such as on a direct `entry_stage: "build"` recovery run from `main`, inspect the repository directly and work from the work item description and `steering_notes`.
4. If prior `prove_review` rejection findings or `go_vet_test` failures exist in context, fix the root cause of every finding rather than adding surface workarounds.

## Implementation steps

1. Re-read the target files and their tests before editing. Preserve existing package conventions, error variables, and exported signatures unless the task asks to change them.
2. Keep edits minimal and scoped to the task. Avoid touching `.factory/**`, `.github/**`, `go.mod`, `go.sum`, or `internal/auth/**` unless required by the work item.
3. Maintain stdlib-only dependencies. Do not add third-party packages to `go.mod`.
4. Write or update focused behavior tests alongside the code change:
   - Reproduce a bug in a failing test before changing production code when the path is cheap and local.
   - Assert observable return values, errors, HTTP statuses, headers, JSON payloads, or persisted file state.
   - Do not delete, skip, or weaken existing assertions to make a failing check pass.
   - Keep concurrent tests race-free and bounded with explicit timeouts.
5. Run the local verification suite:
   - `go vet ./... && go test -race ./...`
   - Run targeted CLI or binary checks when changing `cmd/tasksvc`.
   - Confirm no stray files remain in `git status -s` (`.tasksvc-store.json` is gitignored).
6. Clean up your diff before returning:
   - Delete dead code, unused variables, and leftover debug prints.
   - Remove comments that restate what the next line does.
   - Rewrite any user-facing strings or docstrings to short, literal, active sentences with straight quotes and no em dashes.

## Output contract

Return one JSON object matching the `build` schema with no extra fields:

- `summary`: concise statement of what changed and why.
- `changed_files`: repo-relative paths modified or added.
- `tests_added_or_updated`: test names or test files added or updated.
- `local_check_passed`: `true` only when `go vet ./... && go test -race ./...` exited `0` in this attempt.

## Boundaries

- Do not push commits or branches.
- Do not modify gate, CI, or policy files to bypass checks.
- Do not report `local_check_passed: true` when any test or vet command failed or was skipped.
