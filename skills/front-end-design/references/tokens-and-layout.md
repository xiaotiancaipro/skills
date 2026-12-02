# Tokens, Typography, and Layout

This is the normative baseline for projects that do not already have a usable design system. Replace these values with the target project's tokens whenever compatible tokens exist.

## Contents

- [Token adoption order](#token-adoption-order)
- [Typography](#typography)
- [Spacing and control sizing](#spacing-and-control-sizing)
- [Radius, borders, and elevation](#radius-borders-and-elevation)
- [Color](#color)
- [Icons](#icons)
- [Motion](#motion)
- [Layout and responsive behavior](#layout-and-responsive-behavior)
- [Text roles and overflow](#text-roles-and-overflow)
- [Exception registry](#exception-registry)
- [Maintenance rules](#maintenance-rules)

## Token adoption order

Use tokens in this order:

1. Semantic tokens defined by the target project.
2. Component tokens that already encode the same role.
3. Tailwind theme tokens or CSS custom properties used by the project.
4. The neutral starter in `assets/starter/tokens.css`.
5. A new local value only after confirming no compatible token exists.

Do not use a raw color, arbitrary font size, or arbitrary control height merely because it is faster to write. When a new token is genuinely required, define its role and add it to the project's token source.

## Typography

For Latin product UI, a neutral scale is:

| Role | Size | Typical line height | Typical weight |
| --- | ---: | ---: | --- |
| Micro-label | 10–11px | 14–16px | 500–600 |
| Caption / helper | 12px | 16px | 400–500 |
| UI body / control | 14px | 20px | 400–500 |
| Narrative body | 16px | 24px | 400 |
| Page title | 18–24px | 24–32px | 600–700 |
| Section title | 18–24px | 24–32px | 600–700 |
| Card or dialog title | 16–18px | 20–28px | 500–600 |
| Hero / display | 36–52px | 1.05–1.2× | 700–800 |

Rules:

- Use fewer sizes and distinguish hierarchy with weight, color, spacing, and placement before adding a new size.
- Keep normal product UI to no more than four heading levels.
- Use tabular numerals for tables, counters, durations, and metrics.
- Use a monospace font for code, IDs, keys, timestamps, and technical values.
- Do not use all-caps for long labels. If a micro-label is uppercase, add tracking and keep it short.
- Use `text-wrap: balance` for short headings and `text-wrap: pretty` for narrative text when supported.
- Keep body line length readable; for Latin text, prefer fewer than roughly 80 characters per line.

## Spacing and control sizing

Use a 4px-based spacing scale:

```text
2, 4, 6, 8, 10, 12, 16, 20, 24, 32, 40, 48, 64px
```

The 6px and 10px steps are valid component-level values, not a second spacing system.

Control-height ladder:

| Role | Height |
| --- | ---: |
| Compact | 24px |
| Small | 28px |
| Default | 32px |
| Large | 36px |
| Prominent CTA | 44px |

Rules:

- Keep controls in the same row visually aligned.
- Do not mix a 28px control and a 36px control in the same compact toolbar without a clear hierarchy.
- Expand the hit area when a visually small control is used on touch devices.
- Use the project's density mechanism when one exists. Do not simulate density by arbitrary local scaling.

## Radius, borders, and elevation

The neutral starter uses a 12px base radius:

| Role | Typical value |
| --- | ---: |
| Small control / chip | 8px |
| Medium control | 10px |
| Default control | 12px |
| Card / popover | 16px |
| Large surface | 20px |
| Pill | 9999px |

Rules:

- Use the project's radius scale if one exists. A familiar component may use a different radius by role.
- Do not put a fully rounded control inside a square toolbar unless the shape difference communicates hierarchy.
- Standard borders are 1px.
- Use borders or tonal contrast before adding shadows.
- Reserve stronger shadows for elevated layers such as popovers, menus, and dialogs.
- A card that is not interactive must not receive a clickable hover treatment.

## Color

Use semantic tokens rather than raw visual values:

| Role | Purpose |
| --- | --- |
| `background` / `foreground` | Page surface and default text |
| `card` / `card-foreground` | Card surfaces |
| `popover` / `popover-foreground` | Popovers and menus |
| `primary` / `primary-foreground` | Primary actions and selected states |
| `secondary` / `secondary-foreground` | Secondary actions |
| `muted` / `muted-foreground` | Subdued surfaces and secondary text |
| `accent` / `accent-foreground` | Hover and keyboard highlight |
| `destructive` / `destructive-foreground` | Destructive actions and errors |
| `border`, `input`, `ring` | Borders, field boundaries, focus |
| `success`, `warning`, `info` | Semantic statuses |

Rules:

- Every foreground token must be checked against every surface on which it is used.
- Text should meet at least WCAG AA contrast; non-text UI boundaries and focus indicators should meet at least 3:1.
- Do not use color alone to communicate status, selection, or validation.
- Use the starter palette only when the project has no brand palette. When a brand palette exists, derive semantic tokens from it and verify contrast.
- Brand identity and palette exploration are outside this skill's scope.

## Icons

- Default inline icon: 16px.
- Compact icon: 12–14px.
- Large icon: 20–24px.
- Decorative icons: `aria-hidden="true"`.
- Icon-only controls: a programmatic accessible name, not only a tooltip.
- Use consistent stroke weight within the same visual layer.
- Do not use an icon where a short text label would be clearer and space permits.

## Motion

A neutral timing scale is:

| Role | Duration |
| --- | ---: |
| Fast feedback | 100–150ms |
| Normal transition | 200–250ms |
| Deliberate transition | 300–350ms |

Rules:

- Animate transform and opacity before layout properties.
- Use motion to explain cause and effect, not as ambient decoration on every card.
- Respect `prefers-reduced-motion: reduce`.
- In reduced-motion mode, remove non-essential translation, scaling, blur, parallax, looping, and stagger.
- Do not use flashing or high-frequency animation to communicate required status.

## Layout and responsive behavior

Use the project's shell and breakpoints first. A neutral web baseline uses:

| Breakpoint | Width |
| --- | ---: |
| `sm` | 640px |
| `md` | 768px |
| `lg` | 1024px |
| `xl` | 1280px |
| `2xl` | 1536px |

Layout rules:

- Start with one column and add columns only when the content remains readable.
- Use a single application shell. Do not add a second sidebar or header pattern inside a page.
- For centered product content, 1280px is a safe default maximum width. Use the project's existing width when present.
- Keep actions on the trailing side on desktop and allow them to wrap or become full-width on mobile.
- Use 100svh and safe-area insets for full-height shells, dialogs, and drawers.
- Let tables and other wide content scroll or switch layouts instead of forcing the page wider.
- Use different thresholds for unrelated layout changes. A data table may switch to cards before global navigation changes.
- Test RTL when the product supports it; use logical properties and mirror directional icons.

## Text roles and overflow

| Content | Rule |
| --- | --- |
| Page title | One clear title; do not duplicate the same title in the header and page body |
| Section title | Short and descriptive; no decorative numbering unless the content is sequential |
| Body | Normal weight, readable measure |
| Helper | Muted and concise |
| Table cell | Single line by default; truncate with an accessible full value |
| Long ID, key, URL | Monospace and wrap or scroll |

For truncation:

- Use one or two lines for summaries.
- Provide a tooltip, popover, or detail view when the full value is necessary.
- Do not hide required error text or required field instructions behind truncation.

## Exception registry

All deviations from the type scale or other baseline must be explicit. New exceptions require a scope, a reason, and a removal condition.

| ID | Scope | Allowed | Rule |
| --- | --- | --- | --- |
| `micro-data` | charts, counters, dense metadata | 10–11px | Must not be body copy, form labels, or primary actions |
| `toast` | global toast text | 13px | Allowed only where the toast component uses it as its default |
| `nav-group-label` | navigation group headers | 11px uppercase | Allowed only if the existing system already uses this treatment; 12px is the default |
| `console-case` | the non-normative production-console case study | 9–13px | Not a generic baseline; do not copy without documenting a new exception |

Do not add a new exception merely to preserve a locally chosen arbitrary value.

## Maintenance rules

- When a global type, spacing, radius, color, or breakpoint token changes, update the matching reference in the same change.
- When adding a new global size or exception, document its role, scope, and removal condition.
- When the target project already has a system, its tokens win over this baseline.
- Keep product-specific paths and business-component names out of this file.
