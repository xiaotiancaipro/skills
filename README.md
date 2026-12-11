# Agent Skills

Reusable [Agent Skills](https://agentskills.io/specification) for coding agents, organized with the same collection layout used by [anthropics/skills](https://github.com/anthropics/skills).

Each skill is self-contained under `skills/<name>/` and can be installed independently. The collection includes an authoring skill that consolidates the repository contract and starter scaffold, plus a Claude Code marketplace manifest so the collection is ready to grow without changing its top-level structure.

## Available skills

| Skill | Purpose |
| --- | --- |
| [`new-skill`](./skills/new-skill/SKILL.md) | Create, scaffold, review, or revise Agent Skills using valid frontmatter, the correct resource layout, synchronized collection metadata, and a reusable validation checklist. |
| [`frontend-design`](./skills/frontend-design/SKILL.md) | Apply or review a token-driven product UI system for typography, spacing, component sizing, responsive layout, interaction states, and accessibility. |
| [`git-commit`](./skills/git-commit/SKILL.md) | Create Conventional Commits from the intended changes, automatically split clear topics into focused commits, write messages in the requested language (English by default), and preserve Git's prepared merge messages. This is a commit-only workflow: it never edits code or resolves conflicts. |
| [`image-captcha-auth-go`](./skills/image-captcha-auth-go/SKILL.md) | Implement or review server-verified image CAPTCHA flows, including secure generation, one-time verification, shared storage, rate limiting, and web login integration. |
| [`logging-standard-go`](./skills/logging-standard-go/SKILL.md) | Apply or review a portable plain-text logging standard for Go services, including system logs, Gin access logs, GORM query logs, panic recovery, redaction, and format tests. |
| [`project-structure-go`](./skills/project-structure-go/SKILL.md) | Choose, scaffold, or review a proportional enterprise Go repository layout, including package responsibilities, dependency direction, layered or modular evolution, migrations, and multi-binary boundaries. |

## Repository layout

```text
.
├── .claude-plugin/
│   └── marketplace.json
├── skills/
│   ├── new-skill/
│   │   └── SKILL.md
│   ├── frontend-design/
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
│   ├── git-commit/
│   │   ├── SKILL.md
│   │   └── references/
│   │       └── operations-and-conflicts.md
│   ├── image-captcha-auth-go/
│   │   ├── SKILL.md
│   │   ├── agents/
│   │   │   └── openai.yaml
│   │   ├── assets/
│   │   │   └── go/
│   │   │       └── captcha/
│   │   │           ├── captcha.go
│   │   │           └── captcha_test.go
│   │   ├── references/
│   │   │   ├── implementation-guide.md
│   │   │   └── security-and-operations.md
│   │   └── go.mod
│   └── logging-standard-go/
│       ├── SKILL.md
│       ├── agents/
│       │   └── openai.yaml
│       ├── assets/
│       │   └── logging/
│       │       ├── gin.go
│       │       ├── gin_test.go
│       │       ├── gorm.go
│       │       ├── gorm_test.go
│       │       ├── logger.go
│       │       ├── logger_test.go
│       │       └── test_helpers_test.go
│       ├── references/
│       │   └── format-spec.md
│       ├── go.mod
│       └── go.sum
│   └── project-structure-go/
│       ├── SKILL.md
│       └── references/
│           ├── layout-profiles.md
│           └── package-boundaries.md
├── .gitignore
└── README.md
```

`SKILL.md` is the entrypoint. Detailed guidance belongs in `references/`, executable helpers in `scripts/`, and files copied or transformed into output in `assets/`. The `console-case-study.md` reference is non-normative: it records a production console and must not be treated as a requirement for other projects. Add `agents/openai.yaml` only when the skill needs Codex UI metadata.

## Use

### Manual installation

Copy the skill folder into the skills directory used by your agent. For Codex and Claude, that is commonly:

```bash
cp -R skills/new-skill "${CODEX_HOME:-$HOME/.codex}/skills/"
cp -R skills/new-skill "$HOME/.claude/skills/"
cp -R skills/frontend-design "${CODEX_HOME:-$HOME/.codex}/skills/"
cp -R skills/frontend-design "$HOME/.claude/skills/"
cp -R skills/git-commit "${CODEX_HOME:-$HOME/.codex}/skills/"
cp -R skills/git-commit "$HOME/.claude/skills/"
cp -R skills/image-captcha-auth-go "${CODEX_HOME:-$HOME/.codex}/skills/"
cp -R skills/image-captcha-auth-go "$HOME/.claude/skills/"
cp -R skills/logging-standard-go "${CODEX_HOME:-$HOME/.codex}/skills/"
cp -R skills/logging-standard-go "$HOME/.claude/skills/"
cp -R skills/project-structure-go "${CODEX_HOME:-$HOME/.codex}/skills/"
cp -R skills/project-structure-go "$HOME/.claude/skills/"
```

Then invoke it by name, for example: `Use $logging-standard-go to standardize logging in this Go service.`

For a Go repository, invoke `Use $project-structure-go to design or review this backend layout, package boundaries, and migration path.`

To create or revise a skill, invoke `Use $new-skill to create a new self-contained skill and synchronize its README and marketplace metadata.`

For UI work, invoke `Use $frontend-design to audit this interface against its existing design tokens and fix typography, spacing, responsive behavior, states, and accessibility.`

For commits, invoke `Use $git-commit to automatically split the current changes into focused Conventional Commits.` Add `用中文提交` when Chinese commit messages are required instead of the default English. The skill only stages and commits; it never edits code or resolves conflicts.

For authentication UI, invoke `Use $image-captcha-auth-go to implement a server-verified image CAPTCHA flow with secure generation, one-time verification, storage, rate limiting, and login integration.`

### Claude Code marketplace

```text
/plugin marketplace add xiaotiancaipro/skills
/plugin install new-skill@xiaotiancaipro-skills
/plugin install frontend-design@xiaotiancaipro-skills
/plugin install git-commit@xiaotiancaipro-skills
/plugin install image-captcha-auth-go@xiaotiancaipro-skills
/plugin install logging-standard-go@xiaotiancaipro-skills
/plugin install project-structure-go@xiaotiancaipro-skills
```

## Add another skill

Use [`new-skill`](./skills/new-skill/SKILL.md) as the repository's single authoring contract. It contains the starter scaffold, resource-routing rules, collection metadata updates, and validation checklist. The former separate spec and template files are no longer needed.

## Validation

Apply the validation checklist in [`new-skill`](./skills/new-skill/SKILL.md#validation-checklist) before publishing.

The executable Go skills include their own modules and tests:

```bash
(cd skills/image-captcha-auth-go && go test ./... && go vet ./...)

(cd skills/logging-standard-go && go test ./... && go vet ./...)
```

The project-structure skill is guidance-only; validate it by applying it to a target repository and running `gofmt`, `go test ./...`, `go vet ./...`, and `go build ./...` there.

Validate skill frontmatter with the skill-creator `quick_validate.py` script when available. Before publishing, also verify that `name` in each `SKILL.md` matches its folder name, all relative links and reference anchors resolve, every file listed in the marketplace exists, and `references/console-case-study.md` is not linked as a general baseline.
