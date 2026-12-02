# Front-end Component Sizing and Typography Standards (Production Console Case Study)

> **Non-normative case study**
>
> This document records the design-system implementation of a production React/Tailwind/shadcn console for provenance and reference.
> Its file paths, product component names, exact dimensions, theme presets, and product-specific exceptions are not hard requirements for other projects.
> Read this document only when the user explicitly asks to inspect this case study or when the target project genuinely uses the same system.
>
> - Source: production console workspace
> - Measurement date: 2026-12-02
> - Scope: the `web/` console, authentication pages, and public pages
> - Normative rules: `SKILL.md` and its general references; this document is only a case study

---

> When the target project already has a design system, reuse its tokens and components first. The file paths and product examples here exist only for provenance and are not external dependencies.

> Scope: general-purpose components, shared product components, and layout components in the `web/` console, authentication pages, and public pages.
>
> Measurement date: 2026-12-02.
> Measurement basis: values calculated from the current workspace source using the default theme, default density, default type scale, and `1rem = 16px`. Browser zoom, the user's system font size, theme density, and radius settings can change the final pixel values.

## Contents

- [1. Usage Guidance and Core Conclusions](#1-usage-guidance-and-core-conclusions)
- [2. Design Tokens](#2-design-tokens)
- [3. Layout Dimensions](#3-layout-dimensions)
- [4. Typography Hierarchy](#4-typography-hierarchy)
- [5. Primitive Component Specifications](#5-primitive-component-specifications)
- [6. Shared Product Component Specifications](#6-shared-product-component-specifications)
- [7. Data Table Specifications](#7-data-table-specifications)
- [8. Responsive Standards](#8-responsive-standards)
- [9. States, Interaction, and Accessibility](#9-states-interaction-and-accessibility)
- [10. Implementation Checklist](#10-implementation-checklist)
- [11. Known Exceptions and Source Index](#11-known-exceptions-and-source-index)

---

## 1. Usage Guidance and Core Conclusions

### 1.1 Why Fixed Pixels Alone Are Not Enough

All standard dimensions in the project are driven by three kinds of CSS variables:

1. **Typography:** `--text-xs`, `--text-sm`, `--text-base`, `--text-lg`, `--text-xl`, `--text-2xl`, and `--text-3xl`.
2. **Spacing and control height:** `--spacing`. Classes such as `h-8`, `px-2.5`, `gap-2`, `p-4`, and `size-8` all scale with it.
3. **Corner radius:** `--radius`. Classes such as `rounded-sm`, `rounded-md`, `rounded-lg`, and `rounded-xl` derive proportionally from it.

As a result, the same `Button size="default"` is 32px high at default density, about 28.8px at compact density, about 35.8px at comfortable density, and about 38.4px at super-large density. Every size table in this document assumes **Default density** unless stated otherwise. Scale the values proportionally when using another density.

The following forms are fixed values and do not change with density:

- Arbitrary pixel values such as `h-[18.4px]`, `h-[52px]`, and `w-[64px]`.
- Arbitrary font sizes such as `text-[10px]`, `text-[11px]`, and `text-[13px]`.
- Rem values such as `text-[0.8rem]` depend only on the root font size, not on the density-driven `--spacing`.

### 1.2 Core Size Conclusions

| Item | Default Standard |
| --- | --- |
| Standard form control height | `h-8`, 32px by default |
| Compact control height | `h-7`, 28px by default; `h-6`, 24px, is the smallest commonly used height |
| Emphasized control height | `h-9`, 36px by default |
| Authentication-page and home-page primary buttons | `h-11`, 44px |
| Standard icon size | 16px (`size-4`) |
| Small icon sizes | 12px, 14px |
| Large icon sizes | 20px, 24px, 32px |
| High-frequency body text | 14px (`text-sm`) |
| Supporting text | 12px (`text-xs`) |
| Standard card padding | 16px (`p-4`) |
| Small-card padding | 12px (`p-3`) |
| Standard form-field spacing | 8px (`gap-2`) |
| Standard horizontal page-content padding | 12px; 16px from the `sm` breakpoint upward |
| Standard dialog padding | 16px; the shared form dialog uses 24px on desktop |
| Standard corner radius | `rounded-lg` for controls; `rounded-xl` for cards and overlays |
| Standard focus ring | 3px, `ring-ring/50` |

### 1.3 Size-Selection Priorities

| Scenario | Recommended Size | Notes |
| --- | --- | --- |
| Table toolbars and dense action areas | `sm` / `icon-sm` / 24–28px | Keep toolbars from becoming too tall while preserving a sufficiently large hit target |
| Standard forms and primary page actions | `default` / 32px | The project's most common standard size |
| Emphasized actions, sign-in, and landing pages | `lg` / 36px, or `h-11` / 44px | Authentication and home-page primary CTAs use 44px |
| Navigation items | 32px by default, 28px for sub-navigation | The sidebar logo item may use 48px |
| Primary mobile actions | At least 40–44px visually | When the visible control is smaller than 44px, expand the hit area with a pseudo-element |

### 1.4 Component-Reuse Priority

New UI must be selected in the following order:

1. Shared product components: `@/components/dialog`, `confirm-dialog`, `copy-button`, `data-table`, `empty-state`, `loading-state`, `error-state`, and similar components.
2. Primitive components: `@/components/ui/*`.
3. Compose existing components.
4. Add a new implementation only when a clear capability gap exists.

Differences in copy, icons, size, color, or page placement are not reasons to create a duplicate component.

---

## 2. Design Tokens

### 2.1 Token Override Order

The final priority for theme customization is:

1. Root default values in `theme.css`.
2. Colors, fonts, and default radii supplied by the `data-theme-preset` theme preset.
3. A user's explicit `data-theme-font`, `data-theme-radius`, and `data-theme-scale` selections.
4. A user's explicit `data-theme-content-layout` selection.
5. Local overrides passed to a component through `className`.

Do not temporarily hard-code a set of font sizes or radii in a product page to "fix" the theme. Prefer `size`, `variant`, and token classes.

### 2.2 Font Families

| Font Axis | Font Stack | Purpose |
| --- | --- | --- |
| Auto / System | Browser `sans-serif` and the operating-system font stack | Default; follows the operating system |
| Explicit Sans | `Public Sans Variable`, `Public Sans`, `sans-serif` | When sans-serif is explicitly selected |
| Serif | `Lora Variable`, `Lora`, Source Serif, Noto Serif, Source Han Serif, SimSun, and other CJK fallbacks | Editorial style; used by the Anthropic preset by default |
| Mono | Tailwind's default monospace stack | IDs, API keys, JSON, code, model names, and technical metrics |

Additional rules for Serif mode:

- Enable `kern`, `liga`, `calt`, and `tnum`.
- Apply `font-weight: 500` and `letter-spacing: -0.012em` consistently to headings and to card, dialog, and drawer titles.
- Use `-0.02em` letter spacing for `h1`, `text-3xl`, `text-4xl`, and `text-5xl`.
- Keep code, `kbd`, `pre`, and `.font-mono` in a monospace font; do not force them to serif.

### 2.3 Type Scale

Font sizes and line heights at default density and a 16px root font size:

| Token | Font Size | Default Line Height | Typical Use |
| --- | ---: | ---: | --- |
| `text-xs` | 12px | 16px | Supporting text, badges, labels, timestamps, and metadata |
| `text-sm` | 14px | 20px | Controls, tables, body text, card descriptions, and dialog descriptions |
| `text-base` | 16px | 24px | Default body text, card titles, and dialog titles |
| `text-lg` | 18px | 28px | Application-page titles and `TitledCard` titles |
| `text-xl` | 20px | 28px | Public-page section headings and desktop `TitledCard` titles |
| `text-2xl` | 24px | 32px | Authentication-page titles, marketing-section headings, and metric values |
| `text-3xl` | 30px | 36px | Marketing-section headings and home-page metric values |
| `text-4xl` | 36px | 40px | Large marketing headings |
| `text-5xl` | 48px | 48px | Oversized metrics and marketing displays |

Actual font sizes after switching density:

| Token | Compact | Default | Comfortable | Super Large |
| --- | ---: | ---: | ---: | ---: |
| `text-xs` | 11.2px | 12px | 13.44px | 14.4px |
| `text-sm` | 12.48px | 14px | 15.2px | 16px |
| `text-base` | 14.08px | 16px | 17.2px | 18px |
| `text-lg` | 16px | 18px | 19.2px | 20px |
| `text-xl` | 18.08px | 20px | 21.6px | 23.2px |
| `text-2xl` | 22.08px | 24px | 26.4px | 28px |
| `text-3xl` | 27.2px | 30px | 32px | 34.4px |
| `text-4xl` | 36px | 36px | 36px | 36px |
| `text-5xl` | 48px | 48px | 48px | 48px |

Notes:

- Line heights use Tailwind's relative line-height ratios, so they scale proportionally with the font size.
- `text-4xl` and `text-5xl` are not overridden by density tokens and remain 36px and 48px.
- The `Simple Large-font` preset bundles its own large-type tokens and produces the same text sizes and `--spacing: 0.3rem` as Super Large. If the user then selects a density explicitly, the density applied later takes precedence.

### 2.4 Font Weight, Line Height, and Letter Spacing

| Role | Font Weight | Line Height / Letter Spacing |
| --- | --- | --- |
| Body text and supporting text | 400 | `leading-normal` or the default |
| Controls, labels, navigation, card titles, and dialog titles | 500 | Headings commonly use `leading-snug` or `leading-none` |
| Emphasized headings, authentication titles, section headings, and numeric values | 600 | Headings use `tracking-tight` |
| Page titles, heroes, and large marketing numbers | 700 | `tracking-tight` |
| All-caps micro-labels | 500 | `tracking-wider` / `tracking-widest` |

Common line heights:

- `leading-none`: single-line UI such as Label, StatusBadge, and DialogTitle.
- `leading-snug`: card titles, Item titles, and compact body text.
- `leading-normal`: FieldDescription and Item descriptions.
- `leading-relaxed`: empty-state copy, Markdown body content, and marketing copy.
- `text-balance`: short text that needs balanced line breaks, such as empty states and dialog descriptions.
- `text-pretty`: desktop supporting text, to reduce orphans.

### 2.5 Spacing System

The default is `--spacing = 0.25rem = 4px`.

| Class | Default Value | Typical Use |
| --- | ---: | --- |
| `0.5` | 2px | Very small inline spacing |
| `1` | 4px | Icon-to-text spacing and compact gaps |
| `1.5` | 6px | Button gaps and badge gaps |
| `2` | 8px | Form fields, menu items, and control gaps |
| `2.5` | 10px | Standard horizontal control padding and overlay padding |
| `3` | 12px | Small cards and compact sections |
| `4` | 16px | Standard card and dialog padding |
| `5` | 20px | Large-card content and FieldGroup |
| `6` | 24px | Page sections and desktop padding for shared dialogs |
| `8` | 32px | Page sections and large gaps |
| `10` | 40px | Large sections |
| `12` | 48px | Page and marketing sections |
| `16` | 64px | Major sections and public pages |

How density affects `--spacing`:

| Density | `--spacing` | Relative to Default |
| --- | ---: | ---: |
| Compact | 3.6px | 90% |
| Default | 4px | 100% |
| Comfortable | 4.48px | 112% |
| Super Large | 4.8px | 120% |

Common height conversions:

| Class | Default | Compact | Comfortable | Super Large |
| --- | ---: | ---: | ---: | ---: |
| `h-5` | 20px | 18px | 22.4px | 24px |
| `h-6` | 24px | 21.6px | 26.88px | 28.8px |
| `h-7` | 28px | 25.2px | 31.36px | 33.6px |
| `h-8` | 32px | 28.8px | 35.84px | 38.4px |
| `h-9` | 36px | 32.4px | 40.32px | 43.2px |
| `h-10` | 40px | 36px | 44.8px | 48px |
| `h-11` | 44px | 39.6px | 49.28px | 52.8px |
| `h-12` | 48px | 43.2px | 53.76px | 57.6px |
| `h-16` | 64px | 57.6px | 71.68px | 76.8px |

### 2.6 Radius System

`--radius` defaults to `1rem = 16px`. A theme preset can change it, and explicit user radius selections override the preset.

| User Option | `--radius` | Typical Source |
| --- | ---: | --- |
| `none` | 0 | Explicitly square |
| `sm` | 4.8px | Explicitly small radius |
| `md` | 8px | Explicitly medium radius |
| `lg` | 12px | Explicitly large radius |
| `xl` | 16px | Explicitly extra-large radius |
| `default` | The preset value; 16px when no preset exists | Inherited default |

Derived values:

| Class | Multiplier | With `--radius: 16px` |
| --- | ---: | ---: |
| `rounded-sm` | 0.6 | 9.6px |
| `rounded-md` | 0.8 | 12.8px |
| `rounded-lg` | 1.0 | 16px |
| `rounded-xl` | 1.4 | 22.4px |
| `rounded-2xl` | 1.8 | 28.8px |
| `rounded-3xl` | 2.2 | 35.2px |
| `rounded-4xl` | 2.6 | 41.6px |

Preset-provided radii:

| Preset | Default `--radius` |
| --- | ---: |
| Default | 16px |
| Anthropic | 10px |
| Simple Large-font | 8px |
| Underground | 8px |
| Rose Garden | 16px |
| Lake View | 12px |
| Sunset Glow | 16px |
| Forest Whisper | 8px |
| Ocean Breeze | 4.8px |
| Lavender Dream | 16px |

Radius usage conventions:

- Controls, buttons, dropdown items, and navigation items: `rounded-lg` or `rounded-md`.
- Cards, dialogs, drawers, Popovers, and floating windows: `rounded-xl` or `rounded-2xl`.
- Chips, badges, and status indicators: `rounded-full` or `rounded-4xl`; when the height is small, the browser visually clamps the radius to a semicircle.
- Avatars: `rounded-full`.
- Table containers: `rounded-lg`.

### 2.7 Borders, Focus Rings, and Shadows

| Item | Standard |
| --- | --- |
| Standard border | 1px; forms use `border-input`, and outlined buttons use `border-border` |
| Divider | 1px |
| Card outline | 1px `ring-foreground/10` |
| Overlay outline | 1px `ring-foreground/10` |
| Focus ring | 3px; `ring-ring/50`; destructive states use `ring-destructive/20` |
| Invalid state | `destructive` border and a 3px destructive-color ring |
| Control shadow | None by default, or `shadow-xs` |
| Card shadow | None by default; on desktop hover, move up 1px and add `0 4px 12px rgb(0 0 0 / 0.06)`; use 30% black in dark mode |
| Dropdown, Select, and Popover shadow | `shadow-md` plus a 1px ring |
| Dialog, Sheet, and Drawer | Primarily use a backdrop and ring; do not add a heavy shadow to the panel |
| Floating windows and bulk-action bars | `shadow-xl` or a more pronounced shadow |

Global card hover:

- Applies only when `min-width: 641px` and `data-card-hover="false"` is not set.
- Transition duration: 150ms.
- Moves up 1px and adds a subtle shadow.
- Cards that are purely presentational or might be mistaken for clickable controls must explicitly disable hover.

### 2.8 Icon Standards

| Scenario | Size |
| --- | --- |
| Default icon inside a button | 16px (`size-4`) |
| `Button size="xs"` | 12px |
| `Button size="sm"` | 14px |
| Status-badge icon | 14px |
| Small-badge and hint icons | 12px |
| Card and empty-state icons | 16–24px |
| Stat-card icon container | 20–28px |
| Heading icon container | 32–36px; icon 16px |
| Close-button icon | 16px |
| LoadingState icons | 16 / 24 / 32px |

Icons use `strokeWidth={2}` by default. Decorative icons must be `aria-hidden`. Interactive controls that contain an icon but no text must provide an `aria-label`.

### 2.9 Z-Index Layers

| Layer | Use |
| ---: | --- |
| 0–1 | Ordinary content and local positioning |
| 10 | Sticky table headers and sidebar containers |
| 20 | Sidebar drag rails |
| 40 | Application Header and public-page mobile navigation |
| 50 | Dialog, Sheet, Drawer, Popover, Tooltip, Dropdown, Select, floating windows, and bulk-action bars |
| 60 | Mobile sidebar |
| 999 | Skip link to main content |

Do not arbitrarily stack higher z-index values inside an overlay. If a higher layer is genuinely necessary, manage it within the same overlay portal.

### 2.10 Motion Standards

| Motion | Duration / Curve |
| --- | --- |
| Standard transition | 250ms, `cubic-bezier(0.33, 1, 0.68, 1)` |
| Fast transition | 150ms |
| Slow transition | 350ms |
| Overlay fade and scale | 100ms; opacity and `scale(0.95 → 1)` |
| Sheet and Drawer | 200ms |
| Accordion and Collapsible | 300ms ease-out |
| Page entrance | 150ms; Y 8px and blur 4px → 0 |
| Table-row entrance | 200ms; Y 4px and opacity 0 → 1 |
| Table-row stagger | 30ms |
| Card stagger | 50ms |
| Sidebar stagger | 30ms, with an initial delay of 50ms |
| Spring | `damping: 20`, `stiffness: 300` |

Every animation must support `prefers-reduced-motion: reduce`. Under reduced-motion preferences, remove translation, scaling, blur, looping animation, and stagger, and show the final state immediately.

### 2.11 Breakpoints and Containers

The project uses Tailwind's default breakpoints:

| Breakpoint | Width |
| --- | ---: |
| `sm` | 640px |
| `md` | 768px |
| `lg` | 1024px |
| `xl` | 1280px |
| `2xl` | 1536px |

Project-specific breakpoint semantics:

| Condition | Width | Use |
| --- | ---: | --- |
| Global mobile | `< 768px` | The sidebar switches to a Sheet, and mobile input font size is forced to 16px |
| Data-table mobile view | `<= 640px` | The table switches to a mobile list |
| Select mobile layout | `<= 640px` | The selection overlay is not portaled to the desktop container |
| Top-navigation desktop display | `>= 1024px` | Header top links are shown |
| Centered content width | `>= 1280px` | `data-theme-content-layout="centered"` takes effect |

Containers:

| Utility Class | Maximum Width | Use |
| --- | ---: | --- |
| `max-w-container` | 1280px | Standard content |
| `max-w-container-lg` | 1536px | Wide content |
| `container` | Automatically centered, with 2rem on each side | Base container for public layouts |
| `@7xl/content` | 1280px | Content width limit for non-Fluid Main |

### 2.12 Color Semantics

Components must not hard-code theme colors. Use the following semantic tokens:

| Token | Use |
| --- | --- |
| `background` / `foreground` | Page background and default text |
| `card` / `card-foreground` | Cards |
| `popover` / `popover-foreground` | Overlays, dropdowns, and Dialogs |
| `primary` / `primary-foreground` | Primary actions and selected states |
| `secondary` / `secondary-foreground` | Secondary buttons and secondary labels |
| `muted` / `muted-foreground` | Subdued backgrounds and supporting text |
| `accent` / `accent-foreground` | Hover and keyboard highlight |
| `destructive` / `destructive-foreground` | Deletion and destructive actions |
| `success` / `success-foreground` | Success, online, and normal states |
| `warning` / `warning-foreground` | Warnings and elevated ratios |
| `info` / `info-foreground` | Information and reduced ratios |
| `neutral` / `neutral-foreground` | Neutral states |
| `border` / `input` / `ring` | Borders, input borders, and focus rings |
| `sidebar-*` | Sidebar-specific semantic colors |
| `chart-1…5` | Chart and category coloring |

The exact OKLCH values for the default theme and the complete palette for every theme preset are defined in `web/src/styles/theme.css` and `web/src/styles/theme-presets.css`.

---

## 3. Layout Dimensions

### 3.1 Application Shell

| Item | Specification |
| --- | --- |
| Minimum page height | `100svh` |
| Application Header height | 48px (`--app-header-height: 3rem`) |
| Header positioning | `sticky top-0`, z-index 40 |
| Desktop sidebar width | 208px (13rem) |
| Collapsed sidebar width | 44px (2.75rem) |
| Mobile sidebar width | 272px (17rem) |
| Sidebar starting position | Below the Header, `top: 48px` |
| Sidebar height | `calc(100svh - 48px)` |
| Default layout style | `inset` |
| Default collapse mode | `icon` |
| Main-content height | `calc(100svh - 48px)` |
| Inset margin | 8px on desktop with 0 on the left; leave another 8px on the left when collapsed |
| Inset radius | `rounded-xl`, 22.4px by default |
| Sidebar-width transition | 200ms linear |

### 3.2 Application Header

| Item | Specification |
| --- | --- |
| Height | 48px |
| Horizontal padding | 8px; 12px from the `sm` breakpoint upward |
| Element gap | 6px; 8px from the `sm` breakpoint upward |
| Left-side Brand row height | 28px; logo 20px; text 14px Medium |
| Maximum Brand text width | 192px; truncate beyond that |
| Right-side action-group gap | 4px; 8px from the `sm` breakpoint upward |
| Search entry | 32px high; width 160/208/256px depending on breakpoint |
| Notification, language, and theme buttons | 36 × 36px |
| Avatar entry | 24 × 24px |
| Top-navigation text | 14px Medium; shown on desktop from 1024px upward |

### 3.3 Sidebar

| Item | Specification |
| --- | --- |
| Width | 208px; 44px collapsed; 272px on mobile |
| Group container | 8px horizontal and 4px vertical padding |
| Group heading | 32px high; 11px Medium, uppercase, `tracking-wider`; truncate when too long |
| Standard menu item | 32px high; 8px horizontal padding; 8px gap; 12.8px radius; 14px text |
| Small menu item | 28px high; 12px text |
| Large menu item | 48px high; 14px text; used for the logo/brand |
| Submenu item | 28px high; 14px text; 12px for the small variant |
| Submenu indentation | Left border; `mx-3.5`, `px-2.5` |
| Menu icon | 16px |
| Trailing menu action | 20 × 20px |
| Menu badge | 20px high; 20px minimum width; 12px text |
| Drag rail | 16px wide; 2px visible line |

### 3.4 Page Content Layout

Standard pages use `SectionPageLayout`:

| Area | Mobile | From `sm` Upward |
| --- | --- | --- |
| Page-header area | `px-3 pt-3 pb-2.5` | `px-4 pt-5 pb-3` |
| Spacing below breadcrumbs | 8px | 12px |
| Page title | 16px Bold | 18px Bold |
| Page-header content gap | 12px horizontal / 8px vertical | 16px horizontal |
| Content area | `px-3 pt-1 pb-3` | `px-4 pt-1.5 pb-4` |
| Fixed footer | `px-3 py-2.5` | `px-4 py-3` |

Scrolling rules:

- Standard pages: the content area uses `overflow-auto`.
- Fixed-height pages: the content area uses `overflow-hidden`, and the table or list scrolls independently.
- `Main` is Fluid by default. With `fluid={false}`, content is limited to `max-w-7xl` once the container reaches 1280px.
- When the theme is set to Centered, direct children of `SidebarInset` are limited to 1280px only after the viewport width reaches `>= 1280px`.

### 3.5 Common Product Grids

| Scenario | Grid and Spacing |
| --- | --- |
| Data-table card view | 1 column → 2 columns at `md` → 3 columns at `lg`; 12px gap, 16px from `sm` upward |
| Model pricing cards | 1 column → 2 columns at `md` → 3 columns at `xl`; 12px gap, 16px from `sm` upward |
| Dashboard primary grid | 1 column with a 16px gap; desktop may switch to 2 columns by section |
| Dashboard summary card | 3 internal groups with a 6px gap, 12px from `sm` upward |
| Profile primary grid | 1 column on mobile; at `xl`, `minmax(0,1fr) minmax(360px,0.46fr)`; 16px/20px gap |
| Payment methods and plan options | Primarily 2 columns; 3–4 columns on desktop; 6–12px gap |
| Two-column forms | 2 columns from `sm` upward; 12px column gap and 16px row gap |

### 3.6 Authentication Pages

| Item | Specification |
| --- | --- |
| Page height | `100svh` |
| Maximum content width | 480px (`sm`) |
| Content padding | 16px/32px on mobile; 32px from `sm` upward |
| Top-left logo | 32 × 32px, fully rounded |
| System name | 20px Medium |
| Page title | 24px Semibold, `tracking-tight` |
| Description text | 14px; 16px from `sm` upward |
| Form-field layout | `grid gap-4` |
| Primary button | `h-11` = 44px, 16px radius |
| Third-party sign-in buttons | `h-11` = 44px |
| Legal text | 12px, `leading-5` |

### 3.7 Public Pages and the Home Page

| Item | Specification |
| --- | --- |
| Public-layout main area | 80px reserved at the top, 16px on each side, and 24px vertical padding |
| Public Header before scrolling | 64px high; `max-w-7xl`; responsive horizontal padding |
| Public Header after scrolling | 48px high; maximum width 832px; 28.8px radius (`rounded-2xl`); translucent frosted glass |
| Public Header desktop links | 14px Medium; 12px/6px padding; 16px radius |
| Hero maximum width | 1152px (`max-w-6xl`) |
| Hero H1 | `clamp(36px, 4.5vw, 52px)`; line height 1.15; Bold |
| Hero body text | 16px; 15px from `md` upward; `leading-relaxed` |
| Hero primary button | 44px high; 20px horizontal padding; 14px Medium |
| Section container | 16px horizontal; 24px vertical → 48px from `sm` → 80px from `md` |
| Marketing-section H2 | 24px → 30px from `md`; Bold, `tracking-tight` |
| Large marketing numbers | 30–48px; 48–60px in some scenarios |
| Footer content | Maximum 1152px; 24px horizontal; 48–64px vertical |

### 3.8 Dialog Width System

| Width Tier | Maximum Width | Typical Use |
| --- | ---: | --- |
| XS | 320px | Standard AlertDialog on mobile |
| SM | 384px | Default size for base Dialog, Confirm, and Command Palette |
| MD | 448px | Theme settings and general medium-sized confirmations |
| LG | 512px | Standard form dialogs |
| XL | 576px | Single-column forms or short lists |
| 2XL | 672px | Default width of the project's shared `Dialog` |
| 3XL | 768px | Two-column forms and configuration dialogs |
| 4XL | 896px | Complex forms |
| 5XL | 1024px | Parameter editors and wide tables |
| 7XL | 1280px | Channel editors and complex administration interfaces |

- The maximum width of a mobile dialog is `calc(100% - 32px)`.
- The maximum dialog height is the viewport height minus the top and bottom safe areas, with at least 16px on each side.
- Use `AlertDialog` for simple confirmations.
- Use the shared `@/components/dialog` for forms or content with multiple sections; it defaults to 672px with 24px padding on desktop.
- Overly wide content should move to a Drawer or a dedicated page rather than continuously enlarging a Dialog.

---

## 4. Typography Hierarchy

### 4.1 Using Type Sizes by Role

| Role | Recommended Classes | Default Size | Weight | Placement |
| --- | --- | ---: | --- | --- |
| Hero heading | `text-[clamp(2.25rem,4.5vw,3.25rem)] leading-[1.15] font-bold tracking-tight` | 36–52px | 700 | Home-page hero |
| Marketing-section heading | `text-2xl md:text-3xl` | 24 → 30px | 700 | Home-page Features / How it works |
| Marketing CTA heading | `text-2xl md:text-4xl` | 24 → 36px | 700 | Home-page bottom CTA |
| Authentication-page heading | `text-2xl font-semibold tracking-tight` | 24px | 600 | Sign-in, registration, and password recovery |
| Application-page heading | `text-base font-bold tracking-tight sm:text-lg` | 16 → 18px | 700 | SectionPageLayout |
| TitledCard heading | `text-lg tracking-tight sm:text-xl` | 18 → 20px | 500 | Settings cards and profile cards |
| Panel heading | `text-sm font-semibold` | 14px | 600 | Dashboard panels |
| CardTitle | `text-base leading-snug font-medium` | 16px | 500 | Standard cards |
| CardTitle for small cards | `text-sm` | 14px | 500 | `Card size="sm"` |
| Dialog / Sheet / Drawer / AlertDialog title | `text-base font-medium` | 16px | 500 | Overlay titles |
| FieldLegend | `text-base font-medium` | 16px | 500 | Field-group headings |
| FieldLegend label | `text-sm font-medium` | 14px | 500 | Small field-group headings |
| Body text | `text-base` | 16px | 400 | Default body text |
| UI body text | `text-sm` | 14px | 400/500 | Most product body text and controls |
| Supporting text | `text-xs text-muted-foreground` | 12px | 400 | Timestamps, help text, and metadata |
| Table headers and cells | `text-sm font-medium` | 14px | 500 | Data tables |
| Secondary table information | `data-table-text="secondary"` | 12px | 400 | Supplementary cell information |
| Tooltip | `text-xs` | 12px | 400/500 | Hover hints |
| Toast | Sonner default `13px` | 13px | 400/500 | Global notifications |
| Micro-label | `text-[10px]` / `text-[11px]` | 10–11px | 500/600 | Chart-axis labels, dense metadata, and stat-card details |

### 4.2 Do Not Let Heading Levels "Drift"

- Page-level headings use 16–18px, not 24px; reserve 24px for authentication pages and marketing sections.
- Card titles are 16px by default. Only large settings cards such as `TitledCard` use 18–20px.
- Dialog, Sheet, and Drawer titles remain fixed at 16px Medium rather than growing with card titles.
- Panel headings and card descriptions both use 14px; express hierarchy through 600/400 weight and color.
- 10px and 11px are exception sizes for data-dense contexts, not sizes for body copy, form labels, or buttons.

### 4.3 Text Overflow

| Scenario | Standard |
| --- | --- |
| Single-line table text | `truncate` or `whitespace-nowrap`; provide a Tooltip when the full value is needed |
| Card title | `line-clamp-1` or `line-clamp-2` |
| Description | `line-clamp-2`, with a Tooltip or Popover when needed |
| ID, key, or model name | `font-mono`; `break-all` or `[overflow-wrap:anywhere]` may be used |
| Numeric column | `tabular-nums`; use the existing formatting utilities for currency and ordinary numbers |
| Long URL or JSON | Monospace font with horizontal scrolling or forced wrapping; do not compress the layout |

### 4.4 Numeric and Code Fonts

- Use `tabular-nums` for table values, amounts, tokens, request counts, and latency.
- Use `font-mono` for model names, IDs, keys, JSON, code, and timestamps.
- Do not use monospace fonts for Chinese body text.
- Prefer `@/lib/currency` for displaying currency and `@/lib/format` for ordinary numbers.

---

## 5. Primitive Component Specifications

> The tables below assume Default density, the Default theme, and a 16px root font size. "Height" means the default height. When using another density, scale values according to Section 2.5.

### 5.1 Actions

#### Button

| Property | Default Value |
| --- | --- |
| Font | `text-sm`, 14px, Medium |
| Border | 1px, transparent by default |
| Gap | 6px; 4px for `xs/sm` |
| Standard height | `default` is 32px |
| Radius | `rounded-lg` for `default`/`lg`, 16px by default; `rounded-md` for `xs/sm`, 12.8px by default |
| Hover | Outline and Ghost use Muted; Destructive uses Destructive/20; link-style Default and Secondary use 80% of their corresponding color |
| Focus | 3px ring, `ring/50` |
| Pressed | Standard buttons use `translate-y-px` when not expanded; global buttons scale to 0.98 in the active state |
| Disabled | 50% opacity and pointer events disabled |
| Icon | 16px by default; 12px for `xs`; 14px for `sm` |

Size table:

| Size | Height | Horizontal Padding | Font Size | Radius | Icon |
| --- | ---: | ---: | ---: | ---: | ---: |
| `xs` | 24px | 8px | 12px | 12.8px | 12px |
| `sm` | 28px | 10px | 12.8px (fixed `0.8rem`) | 12.8px | 14px |
| `default` | 32px | 10px | 14px | 16px | 16px |
| `lg` | 36px | 10px | 14px | 16px | 16px |
| `icon` | 32 × 32px | — | — | 16px | 16px |
| `icon-xs` | 24 × 24px | — | — | 12.8px | 12px |
| `icon-sm` | 28 × 28px | — | — | 12.8px | 16px |
| `icon-lg` | 36 × 36px | — | — | 16px | 16px |

Variants:

- `default`: primary action.
- `outline`: secondary action or tool button.
- `secondary`: secondary action.
- `ghost`: icons, toolbars, and menu triggers.
- `destructive`: soft destructive action with a `destructive/10` background and `/20` on hover.
- `link`: text-style navigation or links.

#### ButtonGroup

- Joins buttons horizontally or vertically.
- Adjacent buttons share a one-pixel border, with duplicate borders removed from middle buttons.
- The first and last buttons follow the Button's `rounded-lg` radius.
- `xs/sm` buttons inside a ButtonGroup switch to `rounded-lg` to avoid inconsistent corners at the joins.
- Text fields inside the group use `px-2.5`, `text-sm`, `font-medium`, and `rounded-lg`.

#### Toggle / ToggleGroup

| Size | Height | Minimum Width | Font Size |
| --- | ---: | ---: | ---: |
| `default` | 32px | 32px | 14px |
| `sm` | 28px | 28px | 12.8px (fixed) |
| `lg` | 36px | 36px | 14px |

- Radius: `rounded-lg` by default and `rounded-md` for the small size.
- Selected state: Muted background; the Outline variant retains its border.
- Focus: 3px ring.
- ToggleGroup has a 0 gap by default; use `spacing` to apply a token-based gap.

### 5.2 Forms

#### Label

- Font size: 14px.
- Weight: 500.
- Line height: `leading-none`.
- Gap: 8px.
- Required asterisk: destructive color.
- Disabled: 50% opacity when the parent has `data-disabled` or the native `disabled` attribute.

#### Input

| Property | Standard |
| --- | --- |
| Height | 32px |
| Horizontal padding | 10px |
| Vertical padding | 4px |
| Font size | 16px; 14px from `md` (≥768px); global rules force 16px at ≤767px |
| Radius | 16px |
| Border | 1px `input` |
| Placeholder | `muted-foreground` |
| Focus | Border becomes a ring with a 3px inset ring |
| Invalid | Destructive border and 3px ring |
| Disabled | 50% background, 50% opacity, and pointer events disabled |

#### Textarea

- Minimum height: 64px (`min-h-16`).
- Maximum height: 384px (`max-h-96`).
- Horizontal padding: 10px; vertical padding: 8px.
- Radius: 16px.
- Font size: 16px on mobile and 14px on desktop.
- Uses `field-sizing-content` to grow automatically, then scrolls vertically after reaching the maximum height.

#### InputGroup

| Property | Standard |
| --- | --- |
| Height | 32px by default; grows automatically when it contains a Block Addon or Textarea |
| Radius | 16px |
| Addon font size | 14px Medium |
| Inline addon padding | 8px on the left and right; 6px top and bottom |
| Block addon padding | 10px left and right; 8px top and bottom |
| Inner Button | `xs` 24px; `icon-xs` 24px; `icon-sm` 32px |
| Focus | When any internal control has focus, the entire Group displays a 3px ring |

#### Select / NativeSelect

| Property | `default` | `sm` |
| --- | ---: | ---: |
| Height | 32px | 28px |
| Horizontal padding | 10px left / 8px right | Same |
| Font size | 14px | 14px |
| Radius | 16px | 12.8px |
| Icon | 16px | 16px |

Select overlay:

- Minimum width 144px; default width is anchored to the trigger.
- Maximum height uses the available viewport height.
- Padding 4px; radius 16px; `shadow-md` plus a 1px ring.
- Item padding is 4px top and bottom, 6px left, and 32px right; font size 14px; radius 12.8px.
- Group Label: 12px, `text-muted-foreground`, 6px left and right, 4px top and bottom.
- Scroll buttons have 4px vertical padding and 16px icons.
- On mobile (≤640px), the overlay is not portaled to the desktop container.

#### Combobox

- The input reuses InputGroup and is 32px high by default.
- The Popup has a minimum width equal to the anchor width plus 28px; with chips, it is at least the anchor width.
- The Popup has a 16px radius, `shadow-md`, and a maximum height equal to the available height.
- The list has 4px padding, hides its scrollbar, and has a maximum height of approximately `min(72×spacing - 9×spacing, available height - 9×spacing)`.
- Item padding: 4px top and bottom, 6px left, and 32px right; font size 14px.
- Group Label: 12px, 8px left and right, 6px top and bottom.
- The chips container has a 32px minimum height, 16px radius, 4px gap, 10px horizontal padding, and 4px vertical padding.
- Chips are 21px high with 12px Medium text and a 9.6px radius.

#### Checkbox / Radio / Switch / Slider

| Control | Visual Size | Internal Size | Radius | Hit Area |
| --- | ---: | ---: | --- | --- |
| Checkbox | 16 × 16px | 14px check icon | 9.6px | Pseudo-element expands the area to about 40 × 32px |
| Radio | 16 × 16px | 8px center dot | Fully round | Pseudo-element expands the area to about 40 × 32px |
| Switch Default | 32 × 18.4px | 16px thumb | Fully round | Pseudo-element expands the area to about 56 × 34.4px |
| Switch SM | 24 × 14px | 12px thumb | Fully round | Pseudo-element expands the hit area |
| Slider horizontal track | 4px high | 12px thumb | Fully round | Expand 8px around the thumb |
| Slider vertical | 4px wide | 160px minimum height | Fully round | Same as above |

State rules:

- Checkbox and Radio checked: primary background and primary foreground.
- Switch checked: primary background.
- Slider: muted track, primary active segment, white thumb, and a ring border.
- All controls support `disabled` with 50% opacity and no interaction.
- All controls use a 3px focus ring.

#### InputOTP

- Each slot is 32 × 32px.
- Font size: 14px.
- The first and last slots have a 16px radius; middle slots are square.
- The active slot uses a 3px ring and a raised z-index.
- Cursor: 1px wide and 16px high, blinking every 1000ms.
- Separator icon: 16px.

#### Calendar / DatePicker

- Container padding: 8px.
- Each day cell is 28px (`--spacing(7)`).
- Cell radius is controlled by `--radius-md` and is 12.8px by default.
- Weekday labels: 12.8px (fixed `0.8rem`).
- Dates and dropdown headings: 14px.
- Month layout gap: 16px; two months are shown side by side on desktop.
- Dates outside the current month use 50% opacity.
- The start and end of a selected range use Primary; dates inside the range use Muted.
- The DatePicker trigger reuses Button Outline and is 32px by default; the time input is 128px wide.

#### Field / Form

| Component | Standard |
| --- | --- |
| FieldSet | 16px vertical gap; 12px gap when it contains a Checkbox/Radio Group |
| FieldLegend | 6px bottom margin; Legend 16px, Label 14px, Medium |
| FieldGroup | 20px vertical gap; 16px between field groups |
| Field | 8px vertical gap; becomes horizontal at the container's `@md` breakpoint |
| FieldContent | 2px gap; `leading-snug` |
| FieldLabel | 8px gap; `leading-snug`; nested Fields use 10px padding, a 16px radius, and a 1px border |
| FieldTitle | 14px Medium, 8px gap |
| FieldDescription | 14px Normal, `leading-normal`, Muted |
| FieldError | 14px, destructive color |
| FormItem | `grid gap-2` |
| FormDescription | 14px, Muted |
| FormMessage | 14px, destructive color |

When form submission fails, `Form` scrolls the first invalid field into the center of the viewport and then focuses the invalid control when possible. If the error message appears before the control, focus the field containing the error message.

#### TagInput

- Minimum height: 36px.
- Horizontal padding: 12px; vertical padding: 8px.
- Gap: 8px.
- Radius: 12.8px.
- Font size: 16px on mobile and 14px on desktop.
- Tags use Secondary Badge; the remove icon is 12px.
- The internal input has a 120px minimum width.

#### PasswordInput / PasswordStrength

- PasswordInput has a 12.8px outer radius.
- The show/hide button is 24 × 24px and inset 4px from the right edge.
- The strength bar has 4 segments with a 6px gap; each segment is 6px high and fully rounded.
- Strength labels and rule text use 12px.
- Rule checkboxes are 14 × 14px with a 10px check icon.

#### MultiSelect

- The outer control is 100% wide.
- Chips are about 21px high with 6px horizontal padding, 12px Medium text, and a 9.6px radius.
- Selected-item text has a 256px maximum width and truncates beyond it.
- Trailing supporting text has a 160px maximum width and uses 12px.
- Dropdown items use 14px text.

---

### 5.3 Display

#### Badge

| Property | Standard |
| --- | --- |
| Height | 20px |
| Horizontal padding | 8px |
| Vertical padding | 2px |
| Font size | 12px Medium |
| Gap | 4px |
| Radius | `rounded-4xl`, nominally 41.6px; visually clamped to a capsule by the 20px height |
| Icon | 12px |
| Variants | Default, Secondary, Destructive, Warning, Outline, Ghost, Link |

#### StatusBadge / GroupBadge / ProviderBadge

| Type | Height | Font Size | Padding | Radius |
| --- | ---: | ---: | --- | --- |
| `sm` | 20px | 14px | 6px left and right, 4px gap | Fully round |
| `md` | 20px | 14px | 6px left and right, 4px gap | Fully round |
| `lg` | 24px | 14px | 8px left and right, 6px gap | Fully round |

- `type="text"`: no background and no padding; retain only the color and gap.
- `type="underline"`: no background, with a 1px CurrentColor underline at the bottom.
- `copyable` is enabled by default; clicking copies the value. Hover slightly adjusts brightness, and active scales to 95%.
- GroupMultiplier has a 48px minimum width, 20px height, 14px text, and a pie-shaped radius.
- ProviderBadge icons are 14px by default, with a 6px gap between icon and text.

#### IconBadge

| Size | Container | Icon | Radius |
| --- | ---: | ---: | --- |
| `xs` | 20px | 12px | 12.8px |
| `sm` | 28px | 14px | 12.8px |
| `md` | 32px | 16px | 16px |
| `title` | 32px; 36px from `sm` upward | 16px | 16px |
| `lg` | 40px | 20px | 22.4px |
| `stat` | 20px; 28px from `sm` upward | 12px; 14px from `sm` upward | 12.8px |

Tones include Neutral, Primary, Success, Warning, Info, Destructive, and Chart 1–5. Neutral uses `bg-muted`; every other tone uses a 10% semantic-color background with matching semantic-color text.

#### Card

| Item | `default` | `sm` |
| --- | ---: | ---: |
| Vertical gap | 16px | 12px |
| Vertical padding | 16px | 12px |
| Header/content horizontal padding | 16px | 12px |
| Footer padding | 16px | 12px |
| Radius | 22.4px | 22.4px |
| Font size | 14px | 14px |
| CardTitle | 16px Medium, `leading-snug` | 14px Medium |
| CardDescription | 14px, Muted | 14px, Muted |
| Footer | `bg-muted/50`, 1px top border | Same |

- Cards use a 1px ring rather than a default border.
- Cards have desktop hover movement by default; purely presentational cards use `data-card-hover="false"`.
- When a Footer exists, the card's bottom padding becomes zero.
- The first image automatically receives a top radius, and the last image receives a bottom radius.

#### TitledCard

| Item | Mobile | From `sm` Upward |
| --- | ---: | ---: |
| Header/content padding | 12px | 20px |
| Heading | 18px Medium, `tracking-tight` | 20px |
| Description | 12px | 14px |
| Header layout | Vertical | Horizontal, with title and actions separated |
| Icon | `title` IconBadge: 32px | 36px |
| Title/action gap | 12px | 12px |

#### Item

| Size | Padding | Gap | Title | Description | Image/Media |
| --- | --- | ---: | ---: | ---: | ---: |
| `default` | 10px top and bottom, 12px left and right | 10px | 14px Medium | 14px | 40px |
| `sm` | 10px top and bottom, 12px left and right | 10px | 14px Medium | 14px | 32px |
| `xs` | 8px top and bottom, 10px left and right | 8px | 14px Medium | 12px | 24px |

- Radius: 16px.
- Transparent border by default; Outline uses a 1px border; Muted uses a `muted/50` background.
- ItemGroup has a 16px default gap; 10px when it contains `sm` items and 8px when it contains `xs` items.

#### Avatar

| Size | Container | Fallback Font Size | Badge |
| --- | ---: | ---: | ---: |
| `sm` | 24px | 12px | 8px |
| `default` | 32px | 14px | 10px |
| `lg` | 40px | 14px | 12px |

- Fully round.
- A 1px outer border; dark mode uses Lighten blending.
- AvatarGroup uses -8px overlap and a 2px ring.
- Group Count matches the corresponding avatar size.

#### Progress

- Track height 4px, fully rounded.
- Label and Value use 14px; Label is Medium; Value is Muted with `tabular-nums`.
- The overall layout uses `flex-wrap` and a 12px gap.

#### Kbd

- Height 20px; minimum width 20px.
- Horizontal padding 4px.
- Font size 12px Medium.
- Radius 9.6px.
- Icon 12px.

#### Table (Primitive Table)

- Table font size 14px, `tabular-nums`.
- Header height 40px, 8px horizontal padding, Medium, single line.
- Body rows are 60px high by default.
- Cell padding 8px, vertically centered, single line.
- Secondary data uses `data-table-text="secondary"` with 12px Normal text.
- The table container scrolls horizontally and hides vertical overflow.
- See Section 7 for full data-table standards.

#### Chart

- The Chart container uses `aspect-video` by default and centers its content.
- Axis labels use 12px, Muted.
- Tooltip minimum width 128px; 10px horizontal and 6px vertical padding; 12px text; `shadow-xl`.
- Tooltip values use `font-mono font-medium tabular-nums`.
- Legend has 12px vertical padding and a 16px gap; legend markers are 8px and icons are 12px.

#### Markdown

| Element | Standard |
| --- | --- |
| Base typography | `prose-sm`, 14px |
| H1 | 24px Semibold, 24px top / 12px bottom |
| H2 | 20px Semibold, 20px top / 12px bottom |
| H3 | 18px Semibold, 16px top / 8px bottom |
| H4 | Default font size Semibold, 16px top / 8px bottom |
| Paragraph | 8px top and bottom, `leading-relaxed` |
| Inline code | Muted background, 4px horizontal and 2px vertical padding, monospace |
| Code block | 12px padding, 12.8px radius, 1px border, 14px font |
| Table | 12px horizontal and 8px vertical padding in headers and cells, 1px border, horizontal scrolling |
| Image | 16px top and bottom, maximum width 100%, 16px radius |
| Blockquote | 12px top and bottom, 2px primary left border, Muted background, 16px left padding |

### 5.4 Navigation

#### Tabs

| Property | Standard |
| --- | --- |
| Tabs Root gap | 8px |
| TabsList height | 32px horizontal; content-driven vertical |
| TabsList padding | 3px |
| TabsList radius | 16px; 0 for the Line variant |
| Trigger height | List height minus 1px |
| Trigger font size | 14px Medium |
| Trigger padding | 6px horizontal, 2px vertical |
| Trigger radius | 12.8px |
| Default selected state | `background` background, `foreground` text, `shadow-sm` |
| Line selected state | No background; 2px foreground indicator at the bottom |
| Icon | 16px |

#### Breadcrumb

- Overall font size 14px, Muted, with automatic wrapping.
- List gap 6px.
- Item gap 4px.
- Separator icon 14px.
- Ellipsis container 20px; icon 16px.
- The current page uses `aria-current="page"`, Foreground, and Normal weight.

#### NavigationMenu

- Trigger height 36px.
- Horizontal padding 10px; vertical padding 6px.
- Font size 14px Medium.
- Radius 16px.
- Gap between the overlay and trigger: 8px.
- Popup radius 16px, a 1px ring, and a shadow.
- Links use 8px padding, an 8px gap, 14px text, and a 16px radius; content areas use 12.8px.
- Open animation: 350ms.

#### Menubar

- Overall height 32px.
- Padding 3px, gap 2px, radius 16px.
- Trigger font size 14px Medium, 6px horizontal and 2px vertical padding, radius 9.6px.
- Content minimum width 144px, padding 4px, radius 16px.
- Items reuse the DropdownMenu specification.

#### DropdownMenu / ContextMenu

| Property | DropdownMenu | ContextMenu |
| --- | ---: | ---: |
| Minimum width | 128px | 144px |
| Padding | 4px | 4px |
| Radius | 16px | 16px |
| Menu-item font size | 14px | 14px |
| Menu-item padding | 6px horizontal, 4px vertical | Same |
| Menu-item gap | 6px | 6px |
| Label font size | 12px Medium | 12px Medium |
| Label padding | 6px horizontal, 4px vertical | Same |
| Shortcut font size | 12px, `tracking-widest` | Same |
| Separator | 4px vertical, 1px | Same |

- Menu-item radius: 12.8px.
- Default row height: about 28px.
- Destructive Items use the destructive color; focus uses a 10% destructive-color background.
- Icons are 16px by default.

#### Pagination

- Page buttons use `size="icon"` by default and are 32 × 32px.
- Navigation buttons use `size="default"` and are 32px high; icons are 16px.
- Item gap: 2px.
- Previous and next labels are hidden below `sm`, leaving only icons.
- Ellipsis is 32 × 32px.

#### Sidebar Navigation

See [3.3 Sidebar](#33-sidebar). Additional interaction states:

- Hover: `bg-muted`.
- Current item: `bg-sidebar-accent` plus Foreground and Medium weight.
- Collapsed icon mode: the sidebar is 44px wide, menu buttons are 32 × 32px, and only 16px icons are shown; show a Tooltip on hover.
- Trailing actions are hidden by default and shown on hover, focus, or expansion.

### 5.5 Overlays

#### Dialog

| Property | Base Dialog | Project Shared Dialog |
| --- | --- | --- |
| Default maximum width | `sm:max-w-sm` = 384px | `sm:max-w-2xl` = 672px |
| Mobile width | `calc(100% - 32px)` | `calc(100% - 32px)` |
| Padding | 16px | 16px; 24px from `sm` upward |
| Gap | 16px | 16px |
| Radius | 22.4px | 22.4px |
| Title | 16px Medium | 16px Medium |
| Description | 14px Muted | 14px Muted |
| Close button | Absolute top-right, 28px Icon Button | Same |
| Maximum height | Viewport height minus safe areas, with at least 16px remaining | Same |

- Backdrop: 10% black plus a 4px background blur when supported.
- Open animation: 100ms fade-in plus 95% scale.
- The shared Dialog Header has an 8px vertical gap; the Body scrolls independently; the Footer is right-aligned on desktop.

#### AlertDialog

- Default size: maximum 320px on mobile; maximum 384px from `sm` upward.
- `size="sm"`: maximum 320px at every breakpoint.
- Padding 16px, gap 16px.
- Title 16px Medium; description 14px Muted.
- Media icon container 40 × 40px, radius 12.8px, icon 24px.
- Footer: vertical and reversed on mobile; horizontal and right-aligned from `sm` upward; with `size="sm"`, the mobile footer uses two equal-width columns.
- Every deletion and destructive confirmation uses `@/components/confirm-dialog`.

#### Sheet

- Left and right sheets use 75% of the viewport width, with a maximum of 384px from `sm` upward.
- Top and bottom sheets are content-sized.
- Header and Footer padding use 16px with gaps of 2px / 8px.
- Panel gap 16px; font size 14px.
- Title 16px Medium; description 14px Muted.
- Close button 28px, inset 12px from the top-right.
- Open and close animation: 200ms; when closing, move 40px along the sheet direction.
- The theme-settings Drawer overrides the maximum width to 448px (`sm:max-w-md`).

#### Drawer

- Left and right drawers use 75% of the viewport width, with a maximum of 384px from `sm` upward.
- Top and bottom drawers have a maximum height of 80vh.
- Edge radius: 22.4px.
- Bottom drawers include a 100 × 4px drag handle at the top.
- Header and Footer padding: 16px.
- Title 16px Medium; description 14px Muted.
- The backdrop is the same as for Sheet.

#### Popover

- Default width 288px.
- Padding 10px, gap 10px.
- Font size 14px, radius 16px, `shadow-md` plus a 1px ring.
- Default gap from the trigger: 4px.
- Title is Medium; description is Muted.
- Common product overrides: the Quota Popover is 288px; the Notification Popover is at most 416px and must not exceed the viewport minus 16px.

#### Tooltip

- Maximum width 320px.
- Horizontal padding 12px; vertical padding 6px; gap 6px.
- Font size 12px.
- Radius 12.8px.
- Foreground background with Background text.
- Arrow: 10px.
- Appears above by default with a 4px offset; default delay is 0.
- Content may scroll, but the scrollbar is hidden.

#### HoverCard

- Width 256px.
- Padding 10px.
- Font size 14px, radius 16px, `shadow-md` plus a 1px ring.
- Appears below by default with a 4px offset.

#### Command / Command Palette

- Command container: `rounded-xl`, 4px padding, 14px font.
- CommandDialog inherits the Dialog's default maximum width of 384px and is positioned about one-third of the way down the viewport.
- Search InputGroup height: 32px.
- List maximum height: 288px.
- Item: 8px horizontal and 6px vertical padding, 14px font; use a 16px radius inside a Dialog and 9.6px elsewhere.
- Group Heading: 12px Medium, 8px horizontal and 6px vertical padding.
- Empty: 24px top and bottom, 14px, centered.
- Shortcut hints use Kbd.

### 5.6 Feedback

#### Alert

- Horizontal padding 10px; vertical padding 8px.
- Title and description gap 2px; font size 14px.
- Radius 16px, border 1px.
- Icon 16px.
- Action is absolutely positioned 8px from the top-right.
- In the Destructive variant, descriptive text uses 90% of the destructive color.

#### EmptyState / Empty

- Empty container: 16px gap, 24px padding, 22.4px radius, and a dashed-border style; the shared EmptyState shows a border only when `bordered` is set.
- EmptyHeader maximum width 384px; gap 8px.
- Icon container 32 × 32px, radius 16px; the primitive EmptyMedia defaults to a 16px icon, while the shared EmptyState explicitly overrides it to 24px.
- Title 14px Medium, `tracking-tight`.
- Description 14px, Muted, `leading-relaxed`.
- Content maximum width 384px; gap 10px.
- The shared EmptyState has a 300px minimum height.
- Empty inside a table is 400px high.

#### LoadingState

| Size | Icon |
| --- | ---: |
| `sm` | 16px |
| `md` | 24px |
| `lg` | 32px |

- Non-inline mode has a 200px minimum height and a 12px gap.
- Default copy is 14px, Muted.
- Inline mode uses an 8px gap.

#### ErrorState

- Minimum height 300px.
- Reuses the Empty layout.
- Icon 24px, destructive color.
- Title 14px Medium; description 14px.
- Retry button uses `size="sm"` and is 28px.

#### Skeleton

- Default background `muted`, radius 12.8px.
- Uses a pulse animation by default.
- The global refined shimmer runs for 1.8s on an infinite loop.
- Under reduced-motion preferences, disable shimmer and use a solid color.
- Table skeleton rows are 52px high.

#### Toaster / Toast

- Uses Sonner.
- Position: top center.
- Duration: 5000ms.
- Includes a close button and rich colors.
- Font size 13px.
- Padding 16px, gap 6px.
- Radius follows the current theme radius and is 16px by default.
- Icon 16px.
- Shadow is approximately `0 4px 12px rgb(0 0 0 / 0.1)`.
- Success, Info, Warning, and Error use their corresponding semantic color at a 16%–18% background mix and a 35%–38% border mix.

#### NavigationProgress

- Top loading bar is 2px high.
- Color is `muted-foreground` with a shadow.
- It loads continuously while a route is pending and finishes when navigation completes.

### 5.7 Other Primitive Components

#### Separator

- Horizontal height 1px; vertical width 1px.
- Background `border`.

#### ScrollArea

- Scrollbar thickness 10px.
- Scrollbar padding 1px.
- Thumb is fully rounded with a `border` background.

#### Resizable

- Visible divider 1px.
- Hover and focus hit area 4px.
- When a handle is shown, display a 24 × 4px capsule.
- In a horizontal layout, the handle automatically rotates 90°.

#### Carousel

- Slide gap 16px.
- Each slide fills one viewport by default.
- Previous and next buttons are 28px.
- Buttons sit 48px outside the content edge.
- Buttons use Outline and `icon-sm`.

#### Collapsible / Accordion

- Collapsible height animation: 300ms ease-out.
- Accordion Trigger has 0 horizontal and 10px vertical padding, 14px Medium text, and a 16px radius.
- Accordion content uses 14px text and 10px bottom padding.
- Expand and collapse icon: 16px.

#### AspectRatio

- No fixed size; the caller supplies the aspect ratio.
- It must use relative positioning, and its content size is determined by the container.

#### DirectionProvider

- Produces no visible dimensions.
- Sets RTL/LTR direction; all directional spacing and positioning must use logical properties.

#### Spinner

- Default 16 × 16px.
- Default stroke width 2.
- Rotating animation.
- `role="status"` with the default `aria-label="Loading"`.

---

## 6. Shared Product Component Specifications

### 6.1 General Dialogs and Confirmations

| Component | Specification | Usage Constraint |
| --- | --- | --- |
| `@/components/dialog` | Maximum 672px on desktop; 16px mobile margin; 16px → 24px padding; 8px Header gap; independently scrolling Body | Forms, configuration, and complex content; do not assemble it directly with `DialogContent` |
| `@/components/confirm-dialog` | Reuses AlertDialog; Default buttons; default width 320px → 384px | Deletions, destructive operations, and ordinary confirmations |
| `AlertDialog size="sm"` | Maximum 320px; two-column Footer | Very short confirmations |

### 6.2 CopyButton

- Defaults to `variant="ghost"` and `size="icon"`, 32 × 32px.
- Icon is 16px by default; `iconClassName` may reduce it to 14px.
- On success, replaces the icon with a green check and updates `aria-label`.
- When it has a Tooltip, the copy switches between "Copy" and "Copied".
- Common table size: 28 × 28px with a 14px icon.

### 6.3 Search

| Breakpoint | Width |
| --- | ---: |
| Default | 100%; 32px may be forced inside the Header |
| `sm` | 160px |
| `md` | Stays at 160px and stops using Flex growth |
| `lg` | 208px |
| `xl` | 256px |

- Height 32px.
- Radius 12.8px.
- Font size 14px Normal.
- Search icon 16px, 6px from the left.
- Shortcut hint 20px high, 10px font, about 5px from the right.

### 6.4 Header Product Entries

| Component | Visual Size | Other Specifications |
| --- | ---: | --- |
| ProfileDropdown | 24 × 24px trigger; 224px-wide content | 32px content avatar; 14px Medium username; 12px role/user-group text |
| LanguageSwitcher | 36 × 36px | 19.2px icon; 14px menu items; 14px selected icon |
| NotificationPopover | 36 × 36px | 19.2px bell; 20px unread badge with 10px text; Popover maximum 416px with 12px padding |
| ThemeSwitch | 36 × 36px | 19.2px sun/moon icon; 14px menu items |
| SystemBrand inline | 28px high | 20px logo; 14px Medium text; 192px maximum width |
| TopNav desktop links | — | 14px Medium; shown from `lg` upward; 16px gap, 24px at `xl` |

### 6.5 ConfigDrawer

- Right-side Sheet at 75% width on mobile, with a maximum of 448px from `sm` upward.
- Header has 12px vertical and 16px horizontal padding; 16px vertical and 24px horizontal from `sm` upward.
- Form area has a 24px gap, 16px/24px horizontal padding, and 16px/20px vertical padding.
- Footer has 12px vertical and 16px horizontal padding; 16px vertical and 24px horizontal from `sm` upward.
- Configuration-preview cards are 48px high with a 12.8px radius.
- Theme, preset, font, radius, density, sidebar, content layout, and direction all use the same preview-card specification.
- Desktop sidebar and layout settings are hidden on mobile.

### 6.6 Side Drawer Layout Utility

`@/components/drawer-layout` provides a consistent side drawer:

| Area | Padding |
| --- | --- |
| Content | 0; full height and 100% width |
| Header | 16px/12px on mobile; 24px/16px from `sm` upward; bottom border, translucent background, and blur |
| Form Body | 16px on mobile; 24px/20px from `sm` upward; 24px gap; independently scrolling |
| Footer | 16px/12px on mobile with a two-column grid; 24px/16px from `sm` upward, horizontally right-aligned |
| Section | 16px gap, bottom border, and 24px bottom padding |
| Section Header | 32px icon + 14px Semibold title + 12px `leading-5` description |
| Switch Item | 64px minimum height; 12px vertical and 0 horizontal padding; vertical border |

### 6.7 Data-Display Product Components

| Component | Specification |
| --- | --- |
| StatusBadge | See 5.3; 20px default height and 14px font |
| GroupBadge | Reuses StatusBadge; multiplier label is 20px high, at least 48px wide, with 14px text |
| ProviderBadge | 14px icon + StatusBadge SM with a 6px gap |
| IconBadge | Six sizes from 20–40px |
| QuotaDetailsPopover | 288px-wide Popover, maximum viewport minus 32px; 12px padding; 12px description |
| MaskedValueDisplay | 28px-high trigger with 12px Mono text; full-value Popover maximum 448px or 90vw; code block maximum 50vh |
| TruncatedText | 200px maximum width by default; Tooltip becomes a Popover on mobile |
| LongText | Truncated by default; Tooltip on desktop and Popover on mobile |
| TableId | Inherits table font size; Muted + Mono + Tabular |

### 6.8 PermissionMatrix

- Outer border 1px, radius 12.8px, and a 1px divider between rows.
- Group header padding: 12px horizontal and 8px vertical.
- Group title 14px Medium; expand icon 16px.
- Group toggle button 28px high with 12px text.
- Resource rows use 8px vertical padding, a fixed 128px label column, and a 12px row gap.
- Resource label 14px; details icon 14px.
- Permission Toggle has a 28px minimum height, wraps automatically, and uses 12.8px (fixed `0.8rem`) text.
- Selected Toggle: primary border, Primary/10 background, and primary text.

### 6.9 FloatingWindow

| Item | Specification |
| --- | --- |
| Minimum width | 280px |
| Minimum height | 200px |
| Header | 16px horizontal and 12px vertical padding; 14px Semibold title |
| Body | 16px horizontal and 12px vertical padding |
| Footer | 16px horizontal and 12px vertical padding |
| Status bar | 32px high, 12px font |
| Radius | 22.4px |
| Shadow | `shadow-xl` |
| Viewport margin | 8px |
| Reachable Header height | 48px |
| Collapsed state | Capsule toolbar |

Dragging and resizing:

- Top and bottom edge hit areas are 6px; left and right edge hit areas are 6px.
- Corner hit areas are 12px; the bottom-right corner is 32px.
- A 16px resize icon is shown in the bottom-right corner.
- Size and position may be persisted to `localStorage`.

### 6.10 ModelGroupSelector

This class of selector is a size exception for a complex product component and internally contains a Popover, Command, and Drawer:

- Trigger height 36px.
- Uses a Drawer on mobile with a 60vh minimum and 80vh maximum height.
- Model-group Popover width is 90vw with a 20em maximum; fixed at 20em on desktop.
- Group list maximum height 300px; fills the Drawer on mobile.
- User-group Popover width is 90vw with a 14em maximum; fixed at 14em on desktop.
- Group-selection Popover has a maximum width of 34rem or the viewport minus 32px.
- Internal micro-labels use 9px, 10px, 11px, and 13px as high-density exceptions.

---

## 7. Data Table Specifications

### 7.1 DataTablePage Outer Layout

| Mode | Layout |
| --- | --- |
| Fixed height | `flex h-full min-h-0 flex-col`, 10px gap, 12px from `sm` upward |
| Non-fixed height | `space-y-2.5 sm:space-y-3` |
| Default pagination placement | Page Footer Portal |
| Pagination outside the Footer | Additional 8px top padding below the table |

### 7.2 Desktop Table

| Item | Specification |
| --- | --- |
| Container | 1px border, 16px radius, hidden overflow |
| Font size | 14px |
| Header | 40px high; 8px horizontal padding; Medium; single line |
| Row height | 60px |
| Cell | 8px padding, vertically centered, single line |
| Secondary text | 12px Normal |
| Numbers | `tabular-nums` |
| Hovered row | 50% Muted blended with Background |
| Selected row | Muted background |
| Expanded row | Same soft background as Hover |
| Loading overlay | 150ms opacity transition |
| Column drag handle | 8px wide; 1px visible line with 8px above and below |
| Sticky header | Z-index 10 |

### 7.3 Table Skeletons and Empty States

- Skeleton row height: 52px.
- Skeleton cell padding: 12px vertical.
- Standard skeleton bars are 16px high and cycle between 35% and 65% width.
- Selection-column skeleton: 16 × 16px.
- Empty-state table cell height: 400px.

### 7.4 Mobile List and Card Views

| Item | Specification |
| --- | --- |
| Mobile-list container | 1px border, 16px radius, 1px row dividers |
| Mobile-row padding | 12px horizontal and 10px vertical |
| Mobile select-all bar | 12px horizontal and 8px vertical padding, 12px font |
| Desktop card grid | 1 / 2 / 3 columns at base / `md` / `lg`; 12px / 16px gap |
| Card padding | 12px horizontal and 10px vertical |
| Card radius | 16px |
| Selected card | Primary 7% background + Primary/40 border |
| Empty-state container | 24px padding, 16px radius |

### 7.5 Toolbar

- Search input is 100% wide by default, 200px at `sm`, and 240px at `lg`.
- Toolbar gap is 8px, 12px from `sm` upward.
- Right-side action-group gap is 6px, 8px from `sm` upward.
- View-switcher container is 32px high with 2px padding, a 16px radius, and a 1px border.
- View-switcher buttons are 28px wide with 14px icons.
- Faceted Filter triggers use Outline Small but are forced to 32px high.
- Filter Popover minimum is 200px and maximum is 360px.

### 7.6 Pagination

Desktop:

- Total-count text is 12px, 14px from `sm` upward.
- Rows-per-page text is 14px and is shown when the container is wide enough.
- Rows-per-page Select is 32px high and 64px wide, 70px from `sm` upward.
- First/previous/next/last buttons are 32 × 32px.
- Page-number buttons are 32px high with a 32px minimum width.

Compact/mobile:

- Overall font size: 14px.
- Previous/next buttons are 44 × 44px.
- The total count may wrap at any point.

### 7.7 Bulk-Action Bar

- Floating state: fixed 24px from the bottom, horizontally centered.
- Inner padding 8px, gap 8px.
- Radius 22.4px, 1px border, `shadow-xl`, and a 95%-opaque background or 60% plus frosted glass.
- Clear-selection button: 24 × 24px.
- Selection-count badge: 20px high, at least 32px wide, 16px radius.
- Text and separators are 20px high with 14px text.
- In floating mode, maximum width is the viewport width minus 32px.

---

## 8. Responsive Standards

### 8.1 Basic Principles

- Design mobile-first and add horizontal layouts only at the breakpoints where they are needed.
- Stack actions on small screens first, then right-align or place them on one row on desktop.
- Tables switch to lists below 640px; sidebar and global-mobile behavior uses 768px. These thresholds have different semantics.
- All oversized dialogs, floating windows, and toolbars must stay within the viewport.
- Horizontal-overflow priority: truncation → Tooltip → dedicated scrolling container. Never expand the page beyond bounds.

### 8.2 Breakpoint Behavior

| Width | Expected Behavior |
| --- | --- |
| `< 640px` | Single-column layout; tables become mobile lists; actions wrap; Dialog keeps a 16px margin; pagination is compact |
| `640–767px` | Data tables may return to the desktop table; the sidebar is still a mobile Sheet; inputs still force 16px |
| `>= 768px` | The sidebar enters desktop mode; desktop input font size is 14px; Field may lay out horizontally when the container supports it |
| `>= 1024px` | Header top navigation is shown; multi-column primary layouts may be enabled |
| `>= 1280px` | Centered content-width behavior applies; Pricing uses 3 columns; Profile uses 2 columns |
| `>= 1536px` | 2XL spacing and wider charts may be used, but body-text width must not grow without limit |

### 8.3 Mobile Input Font Size

- At 767px and below, `input`, `select`, and `textarea` are globally forced to 16px.
- This prevents iOS Safari from zooming when an input receives focus.
- Do not override this rule with a local `text-sm`.

### 8.4 Safe Areas

- Dialog top inset: `max(16px, env(safe-area-inset-top))`.
- Dialog bottom inset: `max(16px, env(safe-area-inset-bottom))`.
- Use `100dvh` for height so mobile-browser toolbars do not cover bottom buttons.
- Bottom Drawers and mobile dialogs must preserve safe areas.

### 8.5 RTL

- Prefer logical properties: `ms-*`, `me-*`, `ps-*`, `pe-*`, `start-*`, `end-*`, `text-start`, and `text-end`.
- Sidebar, Sheet, Popover, and Tooltip must follow DirectionProvider.
- Directional icons and actions such as Back, Expand, and Carousel navigation must be mirrored or adjusted in RTL.

---

## 9. States, Interaction, and Accessibility

### 9.1 Common States

| State | Visual Standard |
| --- | --- |
| Default | Semantic background, border, and text |
| Hover | Semantic colors such as Muted, Primary, and Secondary with reduced opacity |
| Focus-visible | 3px ring, `ring/50`; must not be removed |
| Active/Pressed | Buttons globally scale to 0.98; some buttons also move down 1px |
| Selected | Muted, Primary/10, or Sidebar Accent background |
| Open/Expanded | Muted or the corresponding Accent background |
| Disabled | 50% opacity with pointer and keyboard interaction disabled |
| Invalid | Destructive border + destructive ring |
| Loading | Preserve the original size; use a 16px Spinner and disable the button |

### 9.2 Keyboard and Focus

- Every interactive control must be reachable by Tab in visual order.
- Enter/Space activates buttons; arrow keys support Tabs, Menu, Slider, and Resizable.
- Dialog, Sheet, and Drawer must manage focus entry, the focus ring, and focus restoration after closing.
- A Tooltip must not be the only source of information.
- Table column widths support keyboard adjustment: arrow keys move 10px, Shift + arrow keys move 50px, and Enter/Space auto-fits.

### 9.3 Effective Accessible Names

- Icon-only buttons must have an `aria-label` or a visible Tooltip plus an `aria-label`.
- Forms must associate Labels with controls; errors use `aria-invalid` and `aria-describedby`.
- Tabs use the correct `aria-selected`; collapsible items use `aria-expanded`; switches and toggles use the appropriate checked or pressed state.
- Status dots that contain only an icon must have a text equivalent.

### 9.4 Contrast

- Body and form text must meet at least the WCAG 2.1 AA ratio of 4.5:1.
- Large text must meet at least 3:1.
- Do not use extremely low-opacity text for critical actions or error messages.
- Text on a primary background must use the corresponding Foreground token.

### 9.5 Touch Target Areas

- Controls with a visual height below 44px must expand their clickable area through pseudo-elements or external layout.
- Checkbox/Radio hit areas are currently about 40 × 32px.
- Switch hit areas are currently about 56 × 34.4px.
- Slider thumb hit areas are about 28 × 28px.
- Primary mobile actions should be at least 40px visually; authentication and home-page CTAs use 44px.

### 9.6 Destructive Actions

- High-impact operations such as deletion, unlinking, resetting, and clearing must be confirmed first.
- Use `ConfirmDialog`; the default button labels are Cancel / Continue, and destructive operations use the Destructive variant.
- Destructive menu items use the Destructive Item style.
- Repeated submission is disabled while loading.

### 9.7 Motion Accessibility

- Every animation supports reduced-motion preferences.
- Do not use flashing or high-frequency looping animation to convey required state.
- Page changes, list entrances, and sidebar transitions show the final state immediately under reduced-motion preferences.

---

## 10. Implementation Checklist

### 10.1 Before Development

- [ ] Read `web/AGENTS.md` and the project's `shadcn-ui` skill.
- [ ] Search `web/src/components/`, relevant `features/`, and `hooks/`.
- [ ] Confirm whether an existing product component covers the need and avoid duplication.
- [ ] Confirm the component size: Compact, Default, Large, or 44px CTA.
- [ ] Confirm the typography role: heading, body, supporting text, or micro-label.

### 10.2 During Implementation

- [ ] Use existing primitive components such as `Button`, `Input`, `Select`, and `Dialog`.
- [ ] Use token classes instead of hard-coding font sizes and spacing.
- [ ] Do not override radii arbitrarily; the theme owns the radius.
- [ ] Use 16px icons by default and set `aria-hidden` on decorative icons.
- [ ] Give icon buttons an accessible name.
- [ ] Associate forms with Labels and Description/Error text.
- [ ] Use the correct font and formatting for long text, numbers, IDs, and currency.
- [ ] Ensure mobile actions can wrap and that dialogs and overlays do not exceed the viewport.
- [ ] Cover Hover, Focus, Active, Disabled, Invalid, and Loading interaction states.

### 10.3 Before Submission

- [ ] Spot-check the four key widths: 640px, 768px, 1024px, and 1280px.
- [ ] Check light and dark themes.
- [ ] Check whether the layout remains usable at Compact and Super Large densities.
- [ ] Check keyboard operation and the focus ring.
- [ ] Check `prefers-reduced-motion`.
- [ ] Add regression tests for changes involving layout, size, scrolling, focus, disabled state, loading, empty state, or errors.
- [ ] Run affected tests, `bun check -b`, relevant lint, and formatting checks.

---

## 11. Known Exceptions and Source Index

### 11.1 Exceptions Requiring Special Attention

| Exception | Description |
| --- | --- |
| `rounded-lg` is not a universal 8px | The project maps `--radius-lg` to `--radius`; the default is 16px and presets may range from 4.8–16px |
| StatusBadge uses 14px | Standard Badge uses 12px; all `sm/md/lg` StatusBadge sizes remain 14px, with only height changing |
| TagInput minimum height is 36px | Taller than the standard 32px form control because it must accommodate Tag wrapping |
| Switch height is 18.4px | Arbitrary pixel value that does not scale with `--spacing` |
| Micro sizes 10/11/13px | Used for stat cards, charts, code headings, and dense metadata, not as ordinary supporting text |
| Dialog default is 384px | The shared form Dialog defaults to 672px; do not confuse their expected sizes |
| Table 640px vs. global mobile 768px | Data tables enter mobile-list mode earlier; the sidebar still uses the 768px threshold |
| Simple Large-font preset | Bundles large type and generous spacing; an explicit density selection can override it again |
| Model-group selector | Contains 9–13px micro text and several Popover/Drawer width tiers; a high-density exception for a complex component |
| Home page and authentication pages | Primary buttons use 44px and do not follow the standard 32px control height |

### 11.2 Source Index

| File | Contents |
| --- | --- |
| `web/src/styles/theme.css` | Default colors, fonts, derived radii, Header height, and table and Sidebar tokens |
| `web/src/styles/theme-presets.css` | Theme presets, font axes, radius options, density, and centered content |
| `web/src/styles/index.css` | Global font inheritance, mobile input font size, containers, scrollbars, card hover, skeletons, and motion |
| `web/src/lib/theme-customization.ts` | Theme-preset, font, radius, density, and content-layout types |
| `web/src/lib/theme-radius.ts` | Reads the current radius pixel value at runtime |
| `web/src/lib/motion.ts` | Global Motion durations, curves, and variants |
| `web/src/components/ui/button.tsx` | Button sizes and variants |
| `web/src/components/ui/input.tsx` | Input sizes and states |
| `web/src/components/ui/textarea.tsx` | Textarea sizing and auto-growth |
| `web/src/components/ui/card.tsx` | Card sizes and heading hierarchy |
| `web/src/components/ui/dialog.tsx` | Dialog sizes and structure |
| `web/src/components/ui/sheet.tsx` | Sheet sizes and structure |
| `web/src/components/ui/drawer.tsx` | Drawer sizes and structure |
| `web/src/components/ui/sidebar.tsx` | All application-sidebar dimensions |
| `web/src/components/layout/components/header.tsx` | Application Header |
| `web/src/components/layout/components/section-page-layout.tsx` | Standard page layout |
| `web/src/components/layout/components/public-header.tsx` | Public Header |
| `web/src/components/data-table/` | Data tables, card view, mobile list, pagination, and toolbar |
| `web/src/components/dialog.tsx` | Shared form Dialog |
| `web/src/components/confirm-dialog.tsx` | Confirmation Dialog |
| `web/src/components/drawer-layout.ts` | Unified Side Drawer layout |
| `web/src/components/floating-window.tsx` | Floating-window sizing, dragging, and resizing |
| `web/src/components/status-badge.tsx` | Status-badge sizes and palette |
| `web/src/components/permission-matrix.tsx` | Permission-matrix dimensions |
| `web/AGENTS.md` | Component reuse, styling, accessibility, and testing rules |

### 11.3 Complete Primitive Component Index

| File | Component / Description | Section |
| --- | --- | --- |
| `web/src/components/ui/accordion.tsx` | Accordion | 5.7 |
| `web/src/components/ui/alert.tsx` | Alert | 5.6 |
| `web/src/components/ui/alert-dialog.tsx` | AlertDialog | 5.5 |
| `web/src/components/ui/aspect-ratio.tsx` | AspectRatio | 5.7 |
| `web/src/components/ui/avatar.tsx` | Avatar, AvatarGroup | 5.3 |
| `web/src/components/ui/badge.tsx` | Badge | 5.3 |
| `web/src/components/ui/breadcrumb.tsx` | Breadcrumb | 5.4 |
| `web/src/components/ui/button.tsx` | Button | 5.1 |
| `web/src/components/ui/button-group.tsx` | ButtonGroup | 5.1 |
| `web/src/components/ui/calendar.tsx` | Calendar | 5.2 |
| `web/src/components/ui/card.tsx` | Card | 5.3 |
| `web/src/components/ui/carousel.tsx` | Carousel | 5.7 |
| `web/src/components/ui/chart.tsx` | ChartContainer, ChartTooltip, ChartLegend | 5.3 |
| `web/src/components/ui/checkbox.tsx` | Checkbox | 5.2 |
| `web/src/components/ui/collapsible.tsx` | Collapsible | 5.7 |
| `web/src/components/ui/combobox.tsx` | Combobox | 5.2 |
| `web/src/components/ui/combobox-input.tsx` | Legacy editable Combobox | 5.2 |
| `web/src/components/ui/command.tsx` | Command, CommandDialog | 5.5 |
| `web/src/components/ui/context-menu.tsx` | ContextMenu | 5.4 |
| `web/src/components/ui/dialog.tsx` | Dialog | 5.5 |
| `web/src/components/ui/direction.tsx` | DirectionProvider | 5.7, 8.5 |
| `web/src/components/ui/drawer.tsx` | Drawer | 5.5 |
| `web/src/components/ui/dropdown-menu.tsx` | DropdownMenu | 5.4 |
| `web/src/components/ui/empty.tsx` | Empty | 5.6 |
| `web/src/components/ui/field.tsx` | Field family | 5.2 |
| `web/src/components/ui/form.tsx` | React Hook Form integration | 5.2 |
| `web/src/components/ui/hover-card.tsx` | HoverCard | 5.5 |
| `web/src/components/ui/icon-badge.tsx` | IconBadge | 5.3 |
| `web/src/components/ui/input.tsx` | Input | 5.2 |
| `web/src/components/ui/input-group.tsx` | InputGroup | 5.2 |
| `web/src/components/ui/input-otp.tsx` | InputOTP | 5.2 |
| `web/src/components/ui/item.tsx` | Item | 5.3 |
| `web/src/components/ui/kbd.tsx` | Kbd, KbdGroup | 5.3 |
| `web/src/components/ui/label.tsx` | Label | 5.2 |
| `web/src/components/ui/markdown.tsx` | Markdown | 5.3 |
| `web/src/components/ui/menubar.tsx` | Menubar | 5.4 |
| `web/src/components/ui/native-select.tsx` | NativeSelect | 5.2 |
| `web/src/components/ui/navigation-menu.tsx` | NavigationMenu | 5.4 |
| `web/src/components/ui/pagination.tsx` | Pagination | 5.4 |
| `web/src/components/ui/popover.tsx` | Popover | 5.5 |
| `web/src/components/ui/progress.tsx` | Progress | 5.3 |
| `web/src/components/ui/radio-group.tsx` | RadioGroup | 5.2 |
| `web/src/components/ui/resizable.tsx` | Resizable | 5.7 |
| `web/src/components/ui/scroll-area.tsx` | ScrollArea | 5.7 |
| `web/src/components/ui/select.tsx` | Select | 5.2 |
| `web/src/components/ui/separator.tsx` | Separator | 5.7 |
| `web/src/components/ui/sheet.tsx` | Sheet | 5.5 |
| `web/src/components/ui/sidebar.tsx` | Sidebar | 3.3, 5.4 |
| `web/src/components/ui/skeleton.tsx` | Skeleton | 5.6 |
| `web/src/components/ui/slider.tsx` | Slider | 5.2 |
| `web/src/components/ui/sonner.tsx` | Toaster | 5.6 |
| `web/src/components/ui/spinner.tsx` | Spinner | 5.7 |
| `web/src/components/ui/switch.tsx` | Switch | 5.2 |
| `web/src/components/ui/table.tsx` | Table | 5.3, 7 |
| `web/src/components/ui/tabs.tsx` | Tabs | 5.4 |
| `web/src/components/ui/textarea.tsx` | Textarea | 5.2 |
| `web/src/components/ui/titled-card.tsx` | TitledCard | 5.3 |
| `web/src/components/ui/toggle.tsx` | Toggle | 5.1 |
| `web/src/components/ui/toggle-group.tsx` | ToggleGroup | 5.1 |
| `web/src/components/ui/tooltip.tsx` | Tooltip | 5.5 |

### 11.4 Maintenance Rules

- When changing `--text-*`, `--spacing`, `--radius`, theme presets, or primitive component sizes, update the corresponding tables in this document at the same time.
- When adding a global font size, fixed pixel dimension, or new dialog-width tier, document the reason and its scope.
- Reuse existing specifications for new product components first; when an exception is genuinely required, document the capability gap in the component source or the pull-request description.
