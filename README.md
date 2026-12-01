# Agent Skills

Reusable [Agent Skills](https://agentskills.io/specification) for coding agents, organized with the same collection layout used by [anthropics/skills](https://github.com/anthropics/skills).

Each skill is self-contained under `skills/<name>/` and can be installed independently. The repository adds a shared template, the upstream specification pointer, and a Claude Code marketplace manifest so the collection is ready to grow without changing its top-level structure.

## Available skills

| Skill | Purpose |
| --- | --- |
| [`go-logging-standard`](./skills/go-logging-standard/SKILL.md) | Apply or review a portable plain-text logging standard for Go services, including system logs, Gin access logs, GORM query logs, panic recovery, redaction, and format tests. |

## Repository layout

```text
.
├── .claude-plugin/
│   └── marketplace.json
├── skills/
│   └── go-logging-standard/
│       ├── SKILL.md
│       ├── agents/
│       ├── assets/
│       │   └── logging/
│       ├── references/
│       │   └── format-spec.md
│       ├── go.mod
│       └── go.sum
├── spec/
│   └── agent-skills-spec.md
├── template/
│   └── SKILL.md
└── README.md
```

`SKILL.md` is the entrypoint. Detailed guidance belongs in `references/`, executable helpers in `scripts/`, and files copied or transformed into output in `assets/`. Add `agents/openai.yaml` only when the skill needs Codex UI metadata.

## Use

### Manual installation

Copy the skill folder into the skills directory used by your agent. For Codex and Claude, that is commonly:

```bash
cp -R skills/go-logging-standard "${CODEX_HOME:-$HOME/.codex}/skills/"
cp -R skills/go-logging-standard "$HOME/.claude/skills/"
```

Then invoke it by name, for example: `Use $go-logging-standard to standardize logging in this Go service.`

### Claude Code marketplace

```text
/plugin marketplace add xiaotiancaipro/skill
/plugin install go-logging-standard@xiaotiancaipro-skills
```

## Add another skill

1. Copy `template/SKILL.md` into `skills/<new-skill>/SKILL.md` and rename the frontmatter `name` to match the folder.
2. Add only the resource directories the skill needs: `references/`, `scripts/`, `assets/`, or `agents/`.
3. Keep shared workflow and safety constraints in `SKILL.md`; move conditional detail into focused references.
4. Add the new path to `.claude-plugin/marketplace.json` and the table above.
5. Validate the frontmatter and exercise every bundled script or test suite.

See [`spec/agent-skills-spec.md`](./spec/agent-skills-spec.md) for the repository contract.

## Validation

The Go skill includes its own module and tests:

```bash
cd skills/go-logging-standard
go test ./...
go vet ./...
```

Before publishing, also verify that `name` in each `SKILL.md` matches its folder name, all relative links resolve, and every file listed in the marketplace exists.
