# Agent Skills

Reusable [Agent Skills](https://agentskills.io/specification) for coding agents, organized with the same collection layout used by [anthropics/skills](https://github.com/anthropics/skills).

Each skill is self-contained under `skills/<name>/` and can be installed independently. The repository adds a shared template, the upstream specification pointer, and a Claude Code marketplace manifest so the collection is ready to grow without changing its top-level structure.

## Available skills

| Skill | Purpose |
| --- | --- |
| [`front-end-design`](./skills/front-end-design/SKILL.md) | Apply or review a token-driven product UI system for typography, spacing, component sizing, responsive layout, interaction states, and accessibility. |
| [`logging-standard-go`](./skills/logging-standard-go/SKILL.md) | Apply or review a portable plain-text logging standard for Go services, including system logs, Gin access logs, GORM query logs, panic recovery, redaction, and format tests. |

## Repository layout

```text
.
├── .claude-plugin/
│   └── marketplace.json
├── skills/
│   ├── front-end-design/
│   │   ├── SKILL.md
│   │   ├── agents/
│   │   │   └── openai.yaml
│   │   ├── assets/
│   │   │   └── starter/
│   │   │       └── tokens.css
│   │   └── references/
│   │       ├── accessibility-and-states.md
│   │       ├── components.md
│   │       ├── console-case-study.md
│   │       ├── data-table.md
│   │       ├── review-rubric.md
│   │       └── tokens-and-layout.md
│   └── logging-standard-go/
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

`SKILL.md` is the entrypoint. Detailed guidance belongs in `references/`, executable helpers in `scripts/`, and files copied or transformed into output in `assets/`. The `console-case-study.md` reference is non-normative: it records a production console and must not be treated as a requirement for other projects. Add `agents/openai.yaml` only when the skill needs Codex UI metadata.

## Use

### Manual installation

Copy the skill folder into the skills directory used by your agent. For Codex and Claude, that is commonly:

```bash
cp -R skills/front-end-design "${CODEX_HOME:-$HOME/.codex}/skills/"
cp -R skills/front-end-design "$HOME/.claude/skills/"
cp -R skills/logging-standard-go "${CODEX_HOME:-$HOME/.codex}/skills/"
cp -R skills/logging-standard-go "$HOME/.claude/skills/"
```

Then invoke it by name, for example: `Use $logging-standard-go to standardize logging in this Go service.`

For UI work, invoke `Use $front-end-design to audit this interface against its existing design tokens and fix typography, spacing, responsive behavior, states, and accessibility.`

### Claude Code marketplace

```text
/plugin marketplace add xiaotiancaipro/skill
/plugin install logging-standard-go@xiaotiancaipro-skills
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
cd skills/logging-standard-go
go test ./...
go vet ./...
```

Validate skill frontmatter with the skill-creator `quick_validate.py` script when available. Before publishing, also verify that `name` in each `SKILL.md` matches its folder name, all relative links and reference anchors resolve, every file listed in the marketplace exists, and `references/console-case-study.md` is not linked as a general baseline.
