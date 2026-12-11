# Git Commit Operations and Conflicts

Read this reference only when status or a ref check reports an in-progress Git operation or an unmerged path. It defines
the conditional paths that must not be improvised in the main commit workflow. This skill remains strictly commit-only:
nothing in this reference permits editing, formatting, testing, resolving, or otherwise changing worktree files.

## Operation detection

Run each command alone. Do not chain them with `&&`. In a subdirectory, run every command as `git -C <root> ...`.

```bash
git status --long
git status --short
git status --porcelain=v2
git diff --name-only --diff-filter=U --no-relative
git diff --no-relative
git rev-parse -q --verify --symbolic-full-name MERGE_HEAD
git rev-parse -q --verify --symbolic-full-name CHERRY_PICK_HEAD
git rev-parse -q --verify --symbolic-full-name REVERT_HEAD
```

The `rev-parse` commands print a ref name when that operation is in progress. If the operation is absent, they print
nothing and exit with status 1.

## Routing and stop policy

- A merge with `MERGE_HEAD` and no unmerged files is the only in-progress operation this skill may complete. It may only
  commit the already-prepared index; it must not modify any file.
- A merge with unmerged files must stop this workflow. Do not resolve, edit, test, stage, or commit the conflict. The user
  must resolve and stage it outside this skill, then return when the index has no unmerged paths.
- `CHERRY_PICK_HEAD`, `REVERT_HEAD`, rebase, `git am`, and other sequencer operations are outside this workflow. Do not
  stage, split, or commit them from the normal workflow.
- A request to commit is not permission to change code, resolve a conflict, or stage unmerged paths. No user instruction
  can authorize this skill to edit files; any requested content change must be performed outside it.
- If the operation is not covered by the clean-merge path, stop and tell the user which operation is in progress and
  what must be finished or aborted outside this skill.

## Complete a clean merge

Use this path only when `MERGE_HEAD` exists and `git diff --name-only --diff-filter=U --no-relative` is empty.

1. Do not modify any file, unstage files, split the merge, or stage unrelated paths.
2. Read the staged merge content:

   ```bash
   git diff --staged --name-status
   git diff --staged
   ```

3. Commit Git's prepared merge message without replacing or cleaning it:

   ```bash
   git commit --no-edit
   ```

   Pass no paths and no `--cleanup` option. Do not write a new `-m` message. Keep any `Conflicts:` comment lines that
   Git prepared.

   If a configured hook is known to modify worktree files, do not run `git commit` with that hook. Stop and ask the user
   to complete the merge outside this skill rather than bypassing the hook or allowing it to rewrite code.

4. Verify the result with the main workflow's verification step.

## Unmerged paths

Stop. Report the unmerged paths and relevant status, but do not edit any file to resolve them. Never choose a side,
remove conflict markers, run tests, use `git add --resolved`, or stage an unresolved path. This applies to text, binary,
delete/modify, submodule, rename, and every other conflict type.

Ask the user to resolve the conflict and stage the result outside this skill. Resume only after the user confirms that
the conflict is resolved and `git diff --name-only --diff-filter=U --no-relative` returns no paths.

- If a merge is still in progress and the index is now clean, use [Complete a clean merge](#complete-a-clean-merge).
- If no operation was in progress, return to the main workflow only after the index has no unmerged paths.
- Never continue a cherry-pick or revert from this skill, even after its conflicts are resolved outside it.

## Cherry-pick, revert, rebase, and git am

- Do not continue a cherry-pick or revert, and do not use `git commit --no-edit` to complete either operation.
- Do not continue a rebase, `git am`, or another sequencer operation from this skill.
- Stop and tell the user to finish or abort the operation outside this skill before requesting another commit.
- Do not use `--amend`, `git reset --hard`, `git rebase`, or the experimental `git history` command to work around an
  operation.

## Return to the main workflow

Return to the main `SKILL.md` workflow only when no operation marker remains and there are no unmerged paths. If the
clean merge has been committed, run the main verification step and stop. If normal in-scope changes remain, resume the
main workflow at its inspection step.
