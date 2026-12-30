---
name: pstack-prove
description: Headless independent verification and adversarial review procedure for Proof and Review, uploading Markdown proof reports via artifact_upload.
metadata:
  source_repo: "cursor/plugins/pstack"
  source_version: "0.15.51"
  source_rev: "af458a9b16b38f5777f6961c27cd628910380dfa"
---

# pstack prove

Verify the applied build patch independently in a read-only context. Reject any defect you can prove with a run.

## Verification steps

1. Read `git status -s` and `git diff` against the base commit. Inspect every added, changed, and deleted line.
2. Check blast radius beyond the diff:
   - Check callers, JSON field names, HTTP status codes, CLI flags, exit codes, and error contracts.
   - Reject weakened, deleted, or skipped assertions in `*_test.go`.
   - Flag any touch to `.factory/**`, `.github/**`, `go.mod`, `go.sum`, or `internal/auth/**` in `blast_radius_notes`.
3. Confirm `go vet ./... && go test -race ./...` passes or note the exact failure.
4. Exercise the real built artifact (`go build -o /tmp/tasksvc ./cmd/tasksvc` or `go run ./cmd/tasksvc`):
   - For HTTP changes, start the server on an ephemeral port, hit the relevant endpoints with real requests, check status codes and bodies, and stop the server before returning.
   - For CLI changes, test with a temporary `--store-file` path so tracked files stay clean.
   - Confirm `git status -s` shows zero tracked edits or untracked non-ignored files after verification.
5. Apply an adversarial lens. Only include a finding in `critical_findings` when you have a concrete file, line, and reproduction command or test output showing wrong behavior.

## Proof artifact upload

Before returning your final JSON, upload one Markdown proof report using the `artifact_upload` MCP tool with:

- `kind`: `"markdown"`
- `retention_class`: `"pr_evidence"`
- `content`: concise report containing the intent, commands run with exit codes and key output, blast-radius notes, and review verdict.

Store the returned artifact ID string in `proof_artifacts`. Never invent placeholder IDs.

## Pull request metadata (on pass)

When `verdict` is `"pass"`, draft concise, plain-language outbound metadata rendered verbatim in gate preview and enforced server-side:

- `pr_title`: `type(scope): subject` under 72 characters.
- `pr_body`: under 40 lines using `## Why`, `## What changed`, `## Blast Radius`, and `## Verification` headings (drop empty headings).

When `verdict` is `"reject"`, set `pr_title` and `pr_body` to `""`, `proof_artifacts` to `[]` (or uploaded failure report IDs), and populate `critical_findings` with at least one proven finding (`file`, `line`, `repro`).

## Output contract

Return one JSON object matching the `prove_review` schema with no extra fields.
