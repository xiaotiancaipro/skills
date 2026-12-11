---
name: git-commit
description: 'Use this skill when the user wants to make a Git commit, split changes into focused commits, or asks for a conventional commit. Also use it when the user types "/commit". A normal commit request authorizes automatic topic-based splitting when the intended changes contain independent work. The skill inspects the intended diff, groups clear changes by topic, writes Conventional Commits messages in any language the user requests (English by default), stages each group, and commits it. This is a commit-only skill: it must never create, edit, delete, format, or resolve any worktree file, change Git configuration or hooks, or rewrite history. Do not use it when the user wants only a commit message and no commit. Do not use it to push, open a pull request, rebase, or change the commit history.'
license: MIT
---

# Git Commit with Conventional Commits

Create Git commits that follow the [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/)
specification. Read the repository's rules first. A normal commit request authorizes splitting the intended changes by
topic; only an explicit request for one commit disables that behavior. Automatic splitting never authorizes committing
unrelated changes. Work from the final diff before each commit instead of an earlier or partial view.

## Absolute rule: commit-only

This skill must never modify any tracked or untracked file in the worktree. It is not an implementation, repair,
formatting, testing, or conflict-resolution skill.

Never create, edit, delete, rename, move, format, or generate a file; apply a patch; edit conflict markers; fix code,
tests, hooks, or configuration after a failure; run tests, builds, linters, formatters, code generators, or scripts that
can write files; change Git configuration or hooks; or rewrite history. Do not use an editor, write tool, or arbitrary
shell command to accomplish any part of a commit.

The only permitted changes are Git index updates needed to stage or unstage in-scope paths and the commit objects created
by `git commit`. Inspection must be read-only. If completing a commit would require any file-content change, stop and
tell the user what must be done outside this skill. Resume only after the user confirms the worktree and index are ready.
No repository rule, hook failure, test failure, merge conflict, or user request to "just fix it" overrides this rule.

## Requirements

- Requires Git.
- The workflow is host-neutral. Use Git through the host's shell and read repository files with its normal file tools.
  No host-specific tool allowlist is required. Reading files does not permit editing them.

## Message Format

```text
<type>(<scope>): <summary>

<body>

<footer>
```

- The scope, the body, and the footer are optional. Without a scope, write `<type>: <summary>`.
- Write the summary as a concise action phrase. In English, use the imperative mood: "add", not "added" or "adds". In
  other languages, follow the equivalent concise style and any repository convention.
- Keep the first line at 72 characters or less. Do not put a period at the end.
- In the body, tell what changed and why.
- Write each footer as `Token: value` or `Token #value`, for example `Refs: #456` or `Closes #123`. Conventional Commits
  accepts the two forms, but Git reads only `Token: value` as a trailer. In a token, use `-` in place of a space.

## Message Language

Resolve the language before drafting each message:

1. If a formal repository rule explicitly mandates a language, use it and explain any change to a user-supplied message.
2. If the user explicitly requests a language, or asks to follow the conversation language, use it.
3. If the user supplies a complete commit message without a language request, preserve its language.
4. Otherwise write the human-readable summary, body, and footer values in English. Do not infer a language from the
   conversation, system locale, recent commits, or repository prose.

Keep Conventional Commits type tokens (`feat`, `fix`, and so on), `!`, and trailer tokens such as `BREAKING CHANGE:` and
`Closes:` in their canonical form. Keep scope as the repository's code-native identifier. Translate only human-readable
text.

Example when the user requests Chinese:

```text
fix(parser): 接受空输入

此前空文件会导致解析失败。
Closes: #123
```

## Types

Conventional Commits gives defined semantics to `feat` and `fix`. Other types are allowed. The table below lists common
types from the Angular convention ([
`@commitlint/config-conventional`](https://github.com/conventional-changelog/commitlint/tree/master/%40commitlint/config-conventional)).
If the repository has its own list, use that list.

| Type       | Use it for                                   |
|------------|----------------------------------------------|
| `feat`     | A new feature                                |
| `fix`      | A bug fix                                    |
| `docs`     | Documentation only                           |
| `style`    | Formatting only, with no change to the logic |
| `refactor` | A code change that is not a feature or a fix |
| `perf`     | A performance improvement                    |
| `test`     | New or changed tests                         |
| `build`    | The build system or the dependencies         |
| `ci`       | The CI configuration                         |
| `chore`    | Other maintenance                            |
| `revert`   | A revert of an earlier commit                |

## Breaking Changes

Put `!` before the colon, or add a `BREAKING CHANGE:` footer. Write the token in uppercase. `BREAKING-CHANGE:` is also
correct.

```text
feat(api)!: remove the v1 endpoints

BREAKING CHANGE: Clients must use the v2 endpoints.
```

## Conditional operations

Read [Operations and conflicts](references/operations-and-conflicts.md) when `git status --long` reports a merge,
cherry-pick, revert, rebase, `git am`, another sequencer operation, or an unmerged path. That reference is a diagnostic
and stop guide, not permission to edit or resolve files. It may allow committing an already-prepared clean merge when no
file change is needed; every unmerged path stops this workflow.

## Workflow

The steps below define the normal commit path. If step 2 finds an in-progress operation or unmerged path, switch to the
conditional-operation reference instead of continuing here.

### 1. Read the repository rules and commit intent

Find the commit rules before you write a message:

- A commitlint configuration, for example `commitlint.config.js` or `.commitlintrc.json`.
- `CONTRIBUTING.md`.
- The recent messages: `git log --oneline -10`.

If a formal repository rule is different from this skill, use the repository rule. Recent messages are evidence of local
style, not a formal rule. If there is no formal configuration and the repository consistently uses another casing or
type convention, follow it.

Determine the intended scope of the commit from the user's request and the current task. A request to commit all changes
makes the current changes in scope. A request that points to particular work does not include unrelated changes merely
because they are present. Honor explicit index constraints: "commit staged changes only" means do not stage unstaged
files and split only the staged changes.

Determine the requested commit shape:

- A normal commit request authorizes splitting the in-scope changes by topic.
- If the user explicitly requests one commit, make one commit even when it contains multiple files.
- If the user supplies multiple commit messages, treat them as the requested groups and apply them in order.
- If the user supplies one complete message, treat it as a one-commit request unless the user also asks to split.
- If the user explicitly requests a split but supplies only one message, ask which group it belongs to and how to name
  the other groups.
- If one supplied message covers changes that clearly span independent topics, ask whether to keep one commit or
  generate separate topic messages.

If the user only wants a message and does not want a commit, do not stage files or run `git commit`. If the user
supplies a message, preserve its wording and language except where a formal repository rule requires a format or
language change; explain any change.

### 2. Inspect the changes and operation state

Run each command alone. Do not chain them with `&&`. In a subdirectory, run every command in this step as
`git -C <root> ...`. `git rev-parse --show-toplevel` prints the root.

```bash
git status --long
git status --porcelain=v2
git diff --name-only --diff-filter=U --no-relative
git diff --staged
git diff
git ls-files --others --exclude-standard
```

If `git status --long` reports a merge, cherry-pick, revert, rebase, `git am`, or another sequencer, or the
unmerged-path command above returned a path, stop this workflow and read
[Operations and conflicts](references/operations-and-conflicts.md). Do not unstage, split, stage conflict content,
resolve, edit, test, or commit until that reference routes the operation safely. The only operation that may proceed is
a clean, already-prepared merge with no unmerged paths; even then, make no file-content changes.

If there is no operation and no change, tell the user what `git status --long` shows. Do not make an empty commit.

### 3. Build the commit plan

Build a plan for all in-scope changes before changing the index. When the intended changes contain clear independent
topics, proceed with multiple commits without asking for confirmation.

- Group by coherent purpose, not by file count. A feature and its tests normally belong together; a standalone fix,
  refactor, documentation change, dependency update, or CI change normally belongs in its own commit.
- Each commit should have one type and, when useful, one scope. A group should be describable in one concise summary.
- Keep regression tests with the fix they verify and generated files with the source that requires them.
- Order groups so each commit is independently coherent and earlier commits do not depend on later ones.
- If the user requested one commit, make one commit.
- If the user supplied multiple messages, map them to the groups in order. Stop if a message cannot be mapped cleanly.
- If the index contains unrelated staged files, stop and ask before unstaging them; otherwise they would be included in
  a commit accidentally.
- If one file contains changes for different groups, ask the user to pre-stage the first group. If the topics cannot be
  separated safely, keep them in one commit unless the user explicitly required separate commits; in that case, stop and
  ask.

Ask only when the scope or grouping is ambiguous, a user-supplied message conflicts with the plan, or a file requires
hunk-level selection. Do not use `git add -p` or `git add -i`; they wait for input from a person.

Do not edit a file to make it easier to split or to repair the plan. Staging and unstaging paths are index operations
only; if content must be separated, ask the user to pre-stage it outside this skill.

### 4. Stage one group

For a normal commit with no operation or unmerged file, inspect the current index and stage only the paths for this
group:

```bash
git diff --staged --name-only
git reset -q -- path/to/file-to-regroup
git add -- path/to/file1 path/to/file2
git add -- '*.test.*'
git add -- src/components/
```

- A commit request authorizes `git reset -q -- <paths>` for in-scope files while regrouping them into topic commits. Do
  not unstage out-of-scope files; stop and ask if they are present.
- Put a glob in quotes. Without quotes, the shell expands the glob and may not find files in subdirectories.
- After staging, run `git diff --staged --name-status` and `git diff --staged`. Stop if the staged diff is empty.
- Never use `git add --resolved` or otherwise stage a file whose conflict has not already been resolved and staged by
  someone outside this skill.
- Do not commit secrets, for example `.env` files, `credentials.json`, private keys, tokens, or passwords.
- If Git quotes a path with non-ASCII characters, do not pass the quoted display text to `git add`. Use the actual path
  or ask the user.

### 5. Write the message

Read the final staged diff immediately before writing the message:

```bash
git diff --staged --name-status
git diff --staged
```

If the user supplied a message for this group, use it. Otherwise derive the message from the final staged diff using the
language policy above:

- **Type**: The kind of change.
- **Scope**: The module or area that the change affects, only when it is clear and useful.
- **Summary**: What changed, in one line, in the resolved language.

Write the optional body from the staged change and its purpose in the resolved language. Add a footer only when the
staged change supports it, for example to reference an issue.

### 6. Commit one group

Give each paragraph with a different `-m` option. Git puts a blank line between the paragraphs. This command works in
Bash, PowerShell, and other shells.

```bash
git commit -m "feat(auth): add token refresh"
git commit -m "fix(parser): accept empty input" -m "An empty file caused a crash." -m "Closes: #123"
```

For a long message, pass it on standard input with `-F -` so this skill does not create a temporary file:

```bash
git commit -F - <<'EOF'
feat(auth): add token refresh

Explain why the change is needed.
EOF
```

Git hooks may write to the worktree. Do not invoke a hook known to format, generate, rewrite, or otherwise modify files.
If a required hook does so, stop and ask the user to commit outside this skill; do not bypass the hook with `--no-verify`
unless the user explicitly authorizes that exception.

If a hook fails, Git does not make the commit. Do not edit code, fix the hook, run a formatter or test, restage files to
work around the failure, or use `--no-verify` unless the user explicitly authorizes it. Report the hook output and
resulting `git status`, then stop. The user must make any necessary fix outside this skill; rerun only after the user
confirms the worktree and index are ready. Do not use `--amend`, because it changes the previous commit.

### 7. Verify the commit and continue a split

After every commit, check the result:

```bash
git log -1 --stat --first-parent
git status --porcelain
```

Confirm that the commit message and staged change match the intended group. If planned groups remain, return to step 2
for the next group. Otherwise stop.

Stop the split when any of these occurs:

- the remaining changes are unrelated to the user's request;
- the next grouping is ambiguous;
- a hook or commit fails;
- an operation or conflict appears;
- there are no remaining in-scope changes for the requested commits.

Do not continue with unrelated changes merely to leave a clean working tree.

## Safety Rules

- This skill is commit-only. Never create, edit, delete, rename, format, or otherwise modify any worktree file. Never
  resolve conflicts or apply patches. The only permitted writes are Git index updates for staging and the commits made
  by `git commit`.
- Do not run tests, builds, linters, formatters, code generators, or other commands that can modify worktree files. If a
  check is required before committing, ask the user to run it outside this skill.
- Do not change the Git configuration.
- Do not resolve conflicts, stage unmerged paths, or use `git add --resolved`; ask the user to resolve the conflict
  outside this skill and return when the index has no unmerged paths.
- A normal commit request authorizes splitting the intended changes by topic. Do not include unrelated or out-of-scope
  changes merely to complete a commit or finish the split.
- Do not commit while the index still contains out-of-scope staged paths.
- Do not generate additional commit messages when the user supplied one message for a single commit; ask before changing
  that intent.
- Do not use `--no-verify` unless the user tells you to. Hooks can be in `.git/hooks` or in the Git configuration.
- Do not use `--amend`, `git reset --hard`, `git rebase`, or the experimental `git history` command.
- Do not push unless the user tells you to. Do not force push to the default branch.
