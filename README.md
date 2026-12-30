# poteto-factory-smoke-test

This repository runs a four-worker Open Factory Spec 0.2.0 `pstack` software factory (`.factory/`) against `tasksvc`, a zero-dependency Go standard library service.

The pre-`pstack` 20-leaf-stage baseline is archived on Git tag `archive/satirical-smoke-v1`.

## Factory workflow

The blueprint in `.factory/factory.yaml` defines four scoped workers and five distilled OFS-native skills under `.factory/skills/`:

1. `intake_plan` (`Intake and Plan`, foreman, read-only): inspects the repository and emits typed `intake_plan` JSON.
2. `build` (`Builder`, writable, no push): implements the smallest change, runs local Go checks, and exits through the `go_vet_test` check gate (`go vet ./... && go test -race ./...`).
3. `prove_review` (`Proof and Review`, read-only): exercises the built binary, uploads a Markdown proof report via `artifact_upload`, drafts `pr_title` and `pr_body`, and exits through `human_approval_gate`.
4. `ship` (`Shipper`, push-only, `outputContract: ship_pr`): pushes `HEAD` to `origin` without editing files so Fabrikon creates or updates the pull request and enqueues it into `MergeQueue`.

Protected paths (`.factory/**`, `.github/**`, `go.mod`, `go.sum`, and `internal/auth/**`) and diffs exceeding 8 files or 250 lines always hold at `human_approval_gate`, even in `unattended` mode.

## Sample app

`tasksvc` requires Go 1.26 or newer and has no external dependencies:

```sh
go vet ./... && go test -race ./...
go run ./cmd/tasksvc add --title "Verify local CLI"
go run ./cmd/tasksvc list
go run ./cmd/tasksvc serve --addr :8080
```

HTTP endpoints are `GET /healthz`, `GET /tasks`, and `POST /tasks`. Both the CLI and server default `--store-file` to `./.tasksvc-store.json`, which `.gitignore` excludes.

## Runner profiles and overlays

`.factory/runners/default.yaml` targets portable Linux runners (`golang:1.26`, `slots: 1`, `harnessTags: [antigravity]`).

Local macOS 27 Apple Silicon settings live in `.factory/overlays/local-macos/runners/default.yaml`. Pass `--env local-macos` for offline CLI checks:

```sh
fabrikon ofs validate --dir . --strict-spec --env local-macos
fabrikon ofs verify --dir . --strict --env local-macos
fabrikon ofs test --dir . --env local-macos
```

On live macOS smoke hosts, apply the same runner override through Fabrikon's control-plane overlay API (`PUT /api/v1/factories/{id}/ofs-overlay`) with `linux: null` so `platform.mac` replaces `platform.linux`.

## End-to-end verification scenarios

1. **Low-risk unattended merge**: run an `unattended` work item editing `internal/tasks/` within 8 files and 250 lines. `human_approval_gate` skips, `ship` pushes the branch, `ci` passes, and `MergeQueue` merges the pull request.
2. **Protected-path overnight hold**: run an `unattended` work item modifying `internal/auth/token.go` or `.factory/factory.yaml`. `human_approval_gate` holds with `protected_path: <path>` for up to 12 hours without tripping `approval_overdue`.
3. **Rework exhaustion and recovery**: trigger three failing reviews or check runs on `build` and `prove_review`. The run fails with `maxVisits: 3` before `ship`, pushes no branch, and recovers cleanly through a new root run from `main` via `POST /api/v1/work-items/{id}/runs`.
