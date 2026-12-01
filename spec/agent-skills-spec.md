# Agent Skills Spec

The authoritative specification is maintained at <https://agentskills.io/specification>.

## Repository contract

This repository follows these additional collection-level conventions:

1. Every skill lives in its own directory at `skills/<skill-name>/`.
2. Each skill contains a required `SKILL.md` with YAML frontmatter.
3. The frontmatter `name` is lowercase kebab-case and matches the skill directory name.
4. The frontmatter `description` states both what the skill does and when an agent should use it.
5. A skill is self-contained. It must not require files from another skill unless that dependency is explicit and available.
6. `SKILL.md` contains the shared purpose, workflow, and constraints. Keep it concise enough to load directly.
7. Put conditional detail in `references/`, deterministic helpers in `scripts/`, and output templates or reusable source files in `assets/`.
8. Reference bundled files with paths relative to the skill directory, and state when each one should be read or executed.
9. Reference files longer than 300 lines include a table of contents near the top.
10. Adding or removing a skill updates both the root `README.md` and `.claude-plugin/marketplace.json`.

## Validation checklist

- `SKILL.md` starts with valid YAML frontmatter and contains only supported fields.
- The `name` is at most 64 characters and matches the folder.
- The `description` is at most 1024 characters and does not contain angle brackets.
- Every relative link resolves within the skill or repository.
- Every script has a clear invocation contract and is tested in its target environment.
- Language-specific test suites pass from the skill directory.
- Marketplace skill paths exist and point directly to folders containing `SKILL.md`.
