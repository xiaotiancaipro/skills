---
name: new-skill
description: Use this skill when creating, scaffolding, revising, or reviewing an Agent Skill in this repository. It unifies the collection contract and starter scaffold into one workflow covering valid SKILL.md frontmatter, naming, self-contained structure, resource routing, README and marketplace updates, and validation. Do not use it merely to invoke an existing skill.
---

# Agent Skill Authoring

Create a reusable, self-contained Agent Skill under `skills/<skill-name>/`. Treat
`SKILL.md` as the entrypoint and this skill as the repository's single authoring
contract. The authoritative external format remains the
[Agent Skills specification](https://agentskills.io/specification).

The model is simple: the repository contract and validation checklist below
define the rules, while the starter scaffold provides the initial skeleton.

## Repository contract

1. Every skill lives in `skills/<skill-name>/` and has a `SKILL.md` entrypoint.
2. Frontmatter is valid YAML and contains only supported fields.
3. `name` is lowercase kebab-case, at most 64 characters, and exactly matches the
   skill directory.
4. `description` is at most 1024 characters, contains no angle brackets, and
   states both what the skill does and when an agent should use it.
5. The skill is self-contained. Do not require another skill unless the
   dependency is explicit and available.
6. Keep purpose, workflow, and shared constraints in `SKILL.md`. Put conditional
   detail in `references/`, deterministic helpers in `scripts/`, and output
   templates or reusable source files in `assets/`.
7. Reference bundled files with paths relative to the skill directory, and say
   when each one should be read or executed.
8. Add an `agents/openai.yaml` file only when Codex UI metadata is needed.
9. Reference files longer than 300 lines include a table of contents near the
   top.
10. Adding, renaming, or removing a skill updates the root `README.md` and
    `.claude-plugin/marketplace.json` in the same change.

## Workflow

1. **Define the behavior.** Write one sentence for the reusable capability and
   one for the user situation that should activate it. If either is vague, the
   skill boundary is not ready.
2. **Choose the folder name.** Use a short lowercase kebab-case name that matches
   the frontmatter `name`.
3. **Scaffold `SKILL.md`.** Start from the template below, then replace every
   placeholder with concrete instructions and completion criteria.
4. **Write for execution.** Include only information the agent needs in order to
   act: triggers, procedure, constraints, resource routing, and verification.
   Keep general essays and conditional detail out of the always-loaded
   entrypoint.
5. **Add resources only when justified.** Create `references/`, `scripts/`, or
   `assets/` only when the skill has material that belongs there. Do not add
   empty directories or speculative helpers.
6. **Synchronize collection metadata.** Add the path and purpose to the README
   skills table and tree, add manual-install and marketplace commands, and add a
   plugin entry whose `source` points to the skill directory.
7. **Validate before finishing.** Apply the checklist below and exercise every
   bundled script or test suite.

## Starter scaffold

```markdown
---
name: <lowercase-kebab-case-name>
description: Use this skill when <specific trigger>. It <what the skill does>
  and <the concrete outcome or deliverable>. Do not use it for <nearby task that
  should not activate this skill>.
---

# <Human-readable title>

State the purpose, default behavior, and expected outcome in one short
paragraph.

## Workflow

1. Inspect the minimum context required to make the decision.
2. Perform the task using the repository's existing tools and conventions.
3. Verify the result and report any limitation that could not be checked.

## Constraints

- State the non-negotiable safety, compatibility, or quality rules.
- State what the skill must not change or invent.

## Resources

Read only the resource needed for the current task:

| Need | Read or run |
| --- | --- |
| <conditional need> | `<relative/path>` |
```

Keep the scaffold proportional. A small skill may need only `SKILL.md`; a large
skill should split detail by task rather than turning the entrypoint into a
reference library.

## Resource routing

| Location             | Use it for                                                          | Keep it out when                           |
|----------------------|---------------------------------------------------------------------|--------------------------------------------|
| `SKILL.md`           | Always-needed purpose, trigger, workflow, guardrails, verification  | The detail is conditional or lengthy       |
| `references/`        | Detailed procedures, standards, examples, rubrics                   | The agent needs the content on every run   |
| `scripts/`           | Deterministic, reusable operations with a clear invocation contract | Reasoning or interpretation is required    |
| `assets/`            | Files copied into or transformed for the output                     | The file is only explanatory documentation |
| `agents/openai.yaml` | Optional Codex UI metadata                                          | No UI metadata is required                 |

## README and marketplace updates

When adding or renaming a skill:

- Add it to the README's **Available skills** table.
- Add its folder and files to the README's **Repository layout** tree.
- Add manual installation commands and an invocation example.
- Add the Claude Code marketplace installation command.
- Add or update the matching plugin in `.claude-plugin/marketplace.json`, with
  `source: "./skills/<skill-name>"` and `skills: ["./"]`.
- Remove stale references when a skill is deleted or renamed.

## Validation checklist

- YAML frontmatter parses and uses only supported fields.
- `name` matches the directory and is valid lowercase kebab-case.
- `description` satisfies the length, angle-bracket, trigger, and outcome rules.
- The workflow is executable without knowledge outside the skill, except for
  explicitly documented dependencies.
- Every relative link resolves, and every resource that should be read or run is
  named when that should happen.
- Scripts have a clear invocation contract and pass their tests.
- Language-specific test suites pass from the skill directory.
- README and marketplace entries point to folders that contain `SKILL.md`.
- The completed skill has no placeholders, empty sections, or unverified claims.
