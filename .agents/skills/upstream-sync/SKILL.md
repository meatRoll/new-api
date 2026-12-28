---
name: upstream-sync
description: >-
  Synchronize this long-lived fork with upstream while preserving fork-owned
  features, verifying database/frontend changes, and recording rollback-safe
  releases. Use for any task that inspects or plans an upstream upgrade, fetches
  or merges upstream, rebases/cherry-picks/ports fork commits, consolidates the
  private commit stack, resolves sync conflicts, or moves/tags the fork main
  branch. Load this skill before running git merge, rebase, cherry-pick, or
  force-updating main against upstream.
---

# Fork Upstream Sync Workflow

## Mandatory Preflight

- Read this entire `SKILL.md` before planning or running Git commands for an upstream sync.
- Inspect before mutating: current branch, worktree cleanliness, remotes, `main`, `upstream/main`, tags, and whether a deployment record references the current commit.
- Do not push, force-push, build/upload images, deploy, change remote state, or delete backup branches/tags unless the user explicitly requests that specific action. Updating local `main` is not permission to push it.
- Never start with `git pull`, `git merge upstream/main`, or merging the old `main` into a candidate branch built from new upstream. Use the linear overlay workflow below unless the merge-mode conditions are met and that choice is explicit.
- Do not rewrite a commit that is already deployed or pinned by a pending deployment record while preserving only a movable branch. Archive it with a branch/tag first, then consolidate on a separate branch and revalidate.
- Do not use `git reset --hard`, `git clean -fdx`, or destructive conflict shortcuts before checking backups and ignored local artifacts. Builds must use a clean commit (`git archive`), never the dirty working tree.

## Fork Model and Invariants

This repository is a private fork of `QuantumNous/new-api`. Keep the fork history as:

- `upstream/main`: read-only input. Pin a commit or upstream tag for each sync; never push to upstream.
- `main`: verified fork integration line. Prefer linear history: upstream baseline followed by a small set of semantic fork commits.
- `sync/upstream-YYYYMMDD`: candidate branch created from the pinned upstream target.
- `feat/*`: feature branches merged into `main` with squash/rebase; do not add merge commits to the linear overlay line.
- `backup/main-before-sync-YYYYMMDD` and immutable `fork/...` tags: recovery and release records.

Preserve these fork-owned behaviors unless the user explicitly changes them:

- Token usage statistics: `users.used_tokens`, `channels.used_tokens`, `quota_data` input/output/cache-read/cache-creation aggregates, batch updater behavior, API exposure, Dashboard model/user analytics, and Users/Channels usage displays.
- Dashboard metrics: Quota/Tokens/Calls switch where present, with token usage as the configured default metric.
- Currency/token separation: `QuotaDisplayTypeTokens` stays removed; historical `TOKENS` display settings fall back to `USD`; currency/display behavior and tests remain consistent.
- Frontend i18n keys across all seven locales: `en`, `zh`, `zh-TW`, `fr`, `ru`, `ja`, `vi`.
- Legacy database compatibility: old `quota_data.cache_write_tokens` data must not be silently lost after upstream switched to `cache_creation_tokens`.

Keep the private commit stack small and semantic: token-usage backend, dashboard/UI + i18n, currency/token separation, and any truly independent fixes. Do not leave a permanent catch-all `chore: upstream sync adaptations` commit; fold compatibility fixes into the feature commit that owns them. Each durable private commit should represent complete, testable behavior.

## Standard Synchronization Procedure

1. **Freeze and verify state**

   Require a clean tracked worktree (`git status --short`). Confirm remotes and refs. If `upstream` is not configured, add it only as needed. Pick and record the exact upstream target SHA/tag.

   ```bash
   git status --short --branch
   git remote -v
   git log --oneline --decorate -n 20 main
   git log --oneline "$(git merge-base main upstream/main)"..main
   ```

2. **Create recoverable backups before rewriting**

   Use unique names; never overwrite an existing backup branch or tag.

   ```bash
   SYNC_DATE=$(date +%Y%m%d)
   OLD_MAIN=$(git rev-parse main)
   TARGET=$(git rev-parse <pinned-upstream-tag-or-commit>)
   OLD_BASE=$(git merge-base "$OLD_MAIN" "$TARGET")

   git branch "backup/main-before-sync-$SYNC_DATE" "$OLD_MAIN"
   git tag -a "backup/pre-sync-$SYNC_DATE" "$OLD_MAIN" \
     -m "main before upstream sync $SYNC_DATE"
   ```

   List the private commits before replaying them. Only ask to push the backup branch/tag when the user authorizes remote changes.

3. **Build a candidate from pinned upstream**

   ```bash
   git switch --no-track -c "sync/upstream-$SYNC_DATE" "$TARGET"
   git cherry-pick "$OLD_BASE".."$OLD_MAIN"
   ```

   This requires a linear private history. If `main` contains merge commits, stop and use merge mode or obtain a user decision; do not blindly cherry-pick a merged range.

4. **Resolve conflicts semantically**

   For each conflict, read the old commit's diff and intent, inspect upstream's new structure, and reimplement the behavior against upstream. Do not blindly choose `ours`/`theirs` or restore obsolete files. Run targeted tests at each stop.

   ```bash
   git add <resolved-files>
   git cherry-pick --continue
   ```

   If a commit is already fully covered upstream, record why and use `git cherry-pick --skip`. If adaptation needs follow-up changes, commit a fixup and fold it into the owning feature commit:

   ```bash
   git commit --fixup <feature-commit>
   git rebase -i --autosquash "$TARGET"
   ```

5. **Audit the candidate before testing**

   Confirm only intended private commits remain, no conflict markers, no accidental old upstream merge, and no lost independent fix.

   ```bash
   git status --short
   git log --oneline "$TARGET"..HEAD
   git diff --check "$TARGET"..HEAD
   git diff --stat "$TARGET"..HEAD
   git range-diff "$OLD_BASE".."$OLD_MAIN" "$TARGET"..HEAD
   ```

   `range-diff` applies to 1:1 replay. When commits were intentionally consolidated, make an explicit old-commit-to-new-commit mapping and verify each fork behavior by tests.

6. **Run project verification**

   Do not claim completion while required checks are unrun or failing; report blockers explicitly.

   - **Git/build hygiene:** commit must be clean; build from the exact committed tree via `git archive`, not from ignored local DBs/binaries/test directories.
   - **Go:** format modified files; root `go build ./...` and relevant/full tests. If `relaykit/`, `tokenkit/`, or `pluginkit/` is affected, run `GOWORK=off go build ./...` inside the affected module(s) and their tests. Follow the root `AGENTS.md` rules.
   - **Frontend:** in `web/`, `bun install --frozen-lockfile`, Vitest, `tsgo` typecheck, `bun run build`, and targeted lint/format checks. Record upstream baseline lint failures separately from new ones.
   - **i18n:** follow `.agents/skills/i18n-translate/SKILL.md`. Do not hand-edit locale JSON files. Run `bun web/scripts/add-missing-keys.mjs` to populate all seven locales, then `cd web && bun run i18n:sync`. Preserve upstream-added keys as well as fork keys.
   - **Database:** any schema/model/migration change requires real SQLite, MySQL, and PostgreSQL verification (fresh DB, upgrade from a representative old DB, and repeated startup for idempotency). Use supported versions and minimum versions when behavior is version-sensitive; record exact versions, commands, and results. Cover the configured log database when relevant.
   - **Legacy cache column gate:** before upgrading, run the equivalent of:
     ```sql
     SELECT COUNT(*), COALESCE(SUM(cache_write_tokens), 0)
     FROM quota_data
     WHERE cache_write_tokens IS NOT NULL AND cache_write_tokens <> 0;
     ```
     If any nonzero value exists, pause unless a fresh pre-deploy snapshot exists and the user approves the migration. New code reads/writes `cache_creation_tokens`; backfill only when the new column is null/zero, make the operation idempotent, stop the app container before offline SQL, and verify both column sums afterward. Do not drop the old column or reintroduce it into the GORM model just to keep old data.
   - **Fork regressions:** verify token usage accumulation/API/dashboard, Quota/Tokens/Calls switch, used-token displays, currency separation (`TOKENS` fallback to `USD`, `display_in_currency` semantics), and i18n keys.
   - **Release rehearsal:** restore a fresh real snapshot copy, start the candidate, restart a second time, verify schema additions, row counts, integrity, and logs; run API smoke and key UI flows.

7. **Seal and move branches only after verification**

   Create an immutable annotated tag, then push candidate branch/tag only with explicit authorization. Prefer pushing source before image build/deployment so the deployment record points to a durable commit.

   ```bash
   git tag -a "fork/<date>-<version>-<shortsha>" \
     -m "upstream base: $TARGET; previous main: $OLD_MAIN"
   git push origin "sync/upstream-$SYNC_DATE" "fork/<date>-<version>-<shortsha>"
   ```

   Update `main` only after validation/deployment decision. Because the overlay baseline changed, use `--force-with-lease`; never force-push upstream, and never force-push `origin main` without an existing pushed backup tag.

   ```bash
   git fetch origin
   git branch -f main "sync/upstream-$SYNC_DATE"
   git push --force-with-lease origin main
   ```

8. **Record deployment and rollback**

   Deployment records live in the separate deployment-record repository (currently `/Volumes/meatroll_disk/ops/new-api-deploy`). Follow its existing conventions; do not add source-repo docs under `docs/` unless the user explicitly requests it.

   - Pin upstream base, fork tag/commit, private commit mapping, exact DB migration impact, verification evidence, pre-deploy snapshot, old image, and rollback target.
   - Never overwrite history or mark `planned` as verified without actual deployment checks. Update `state/current.json` only after verification passes.
   - Schema changes require rollback with **both** the old image and the pre-deploy DB snapshot; Git rollback alone is not a production rollback. Preserve rollback assets and record the restore order.

## Merge Mode Exception

Use append-only `git merge upstream/main` mode when private history has merge commits, the fork has many long-lived commits, multiple maintainers track `main`, or force-pushing `main` is unacceptable. State the mode explicitly and do not mix it with linear rebasing.

```bash
git switch main
git fetch upstream
git merge --no-ff --no-commit upstream/main
# resolve conflicts, run verification, then commit
```

In merge mode, preserve existing private commits, resolve compatibility at the final tree, add an adaptation commit if needed, and never rebase or force-push `main`. Do not merge old `main` into a newly created upstream candidate to preserve fork work.

## Stop Conditions

Stop and report instead of guessing when:

- Backups, clean tree, or a pinned upstream target cannot be established.
- Required DB engines, tests, builds, or snapshot rehearsal cannot run.
- Upstream conflict changes product semantics for a fork-owned feature without a clear user decision.
- A push, force-push, image build/upload, or deployment was not explicitly authorized.
- Verification evidence refers to a different commit, upstream base, image, or snapshot.
