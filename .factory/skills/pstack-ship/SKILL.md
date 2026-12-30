---
name: pstack-ship
description: Headless push-only delivery procedure for the Shipper stage that verifies a clean prepared commit, pushes to origin, and emits the ship_pr stub.
metadata:
  source_repo: "cursor/plugins/pstack"
  source_version: "0.15.51"
  source_rev: "af458a9b16b38f5777f6961c27cd628910380dfa"
---

# pstack ship

Push the approved prepared commit to `origin` and emit the `ship_pr` stub without editing files or opening the pull request yourself.

## Pre-push checks

1. Run `git status --porcelain` and verify the output is empty.
2. Run `git branch --show-current` and `git rev-parse HEAD` to record the active branch (`runs.branch_name`) and prepared commit SHA.
3. Confirm you do not edit files, create commits, amend commits, rebase, or run `gh pr create`.

## Push procedure

1. Check the remote ref with `git ls-remote origin refs/heads/<branch>`.
2. If the remote branch does not exist yet, push with `git push origin HEAD:refs/heads/<branch>`.
3. If the remote branch already exists from a prior retry, push with `git push --force-with-lease=refs/heads/<branch>:<remote-sha> origin HEAD:refs/heads/<branch>` using the exact SHA from step 1.
4. Re-check `git status --porcelain` is empty and `git rev-parse HEAD` still equals the prepared commit SHA.

## Output contract

Return one JSON object matching the `ship_pr` output schema (`draft: false` and `pull_requests` stub):

```json
{
  "draft": false,
  "pull_requests": [
    {
      "code_forge": "github",
      "owner": "hieu-nv",
      "name": "poteto-factory-smoke-test",
      "source_branch": "<branch>",
      "target_branch": "main",
      "merge_order": 1
    }
  ]
}
```

The server populates `pr_number` and `pr_url` and enforces `prove_review`'s verbatim `pr_title` and `pr_body` before enqueueing the PR into `MergeQueue`.
