---
name: front-end-design
description: Apply or review a token-driven UI system for product interfaces in React, Tailwind, or shadcn-style projects. Use for typography, spacing, component sizing, responsive layout, interaction states, and accessibility. Do not use for brand identity, illustration, campaign art direction, or full application scaffolding.
---

# Front-end Design

Use this skill to make product UI coherent, readable, and production-ready while preserving the target project's design system.

## Scope

In scope:

- dashboards, admin tools, settings, forms, tables, authentication, and public product pages;
- typography, spacing, radius, control sizing, layout, responsive behavior, states, and accessibility;
- visual and code review of existing product UI.

Out of scope:

- brand identity, logo systems, illustration, campaign art direction, or other open-ended visual exploration;
- choosing a product's information architecture or building an entire application scaffold;
- replacing an established component library for visual preference alone.

When the work is primarily brand direction or a new visual identity, use an appropriate brand or visual-design skill instead of forcing this system onto the brief.

## Before changing UI

1. Locate the project's design tokens, global CSS, theme provider, Tailwind configuration or CSS-first theme, component library, and page shell.
2. Read the shared components involved in the change and at least one real call site for each pattern.
3. Identify the existing type scale, spacing base, radius scale, breakpoints, control heights, motion rules, and color tokens.
4. Preserve an established design system. Do not introduce a second scale or a local visual language.
5. If the project has no usable token system, read `references/tokens-and-layout.md` and adapt `assets/starter/tokens.css` to the project's styling stack.

## Workflow

1. **Inventory.** Search for existing buttons, inputs, dialogs, tables, empty states, loading states, copy actions, confirmations, and navigation patterns. Prefer a shared business component over a raw primitive.
2. **Define roles.** Map content to a small hierarchy: hero or display, page title, section title, card or dialog title, body, helper text, and micro-label. Do not invent a new size for each screen.
3. **Map to tokens.** Use the project's semantic color, type, spacing, radius, and sizing tokens. Avoid arbitrary values when a compatible token exists.
4. **Compose layout.** Use the existing app shell, mobile-first responsive rules, stable content widths, and progressive disclosure for complex forms.
5. **Implement states.** Cover the applicable hover, focus-visible, active, disabled, invalid, loading, empty, and error states. Empty and error states are part of the component, not an afterthought.
6. **Check accessibility.** Ensure semantic structure, visible focus, labels, keyboard operation, accessible names, contrast, target sizes, status announcements, and reduced-motion behavior.
7. **Verify.** Check the rendered screen at representative narrow and wide widths, light and dark themes, and any supported density, font, or direction mode. Run the project's typecheck, lint, tests, and build checks.

## Non-negotiables

- Do not introduce a second type scale, spacing scale, radius system, or color palette.
- Do not duplicate an existing shared component with a raw primitive.
- Do not use arbitrary values to work around a token that already exists.
- Do not shrink body, form, or navigation text to make a layout fit; change the layout or use progressive disclosure.
- Do not deviate from the baseline type scale unless the deviation is listed in the Exception Registry in `references/tokens-and-layout.md`.
- Do not claim visual completion without checking the rendered result when the environment allows it. If rendering is unavailable, state that visual verification was not performed.

## Reference routing

Read only the reference needed for the current task.

| Need | Read |
| --- | --- |
| Tokens, typography, spacing, radius, layout, responsive rules, exceptions | `references/tokens-and-layout.md` |
| Buttons, fields, dialogs, cards, navigation, feedback components | `references/components.md` |
| Tables, mobile lists, pagination, bulk actions | `references/data-table.md` |
| Interaction states, keyboard behavior, accessibility | `references/accessibility-and-states.md` |
| Review order, evidence, severity, and finding format | `references/review-rubric.md` |
| Production-console examples and source provenance | `references/console-case-study.md` |

The console case study is non-normative. Read it only when the user asks for examples or the target project explicitly uses that system.

## Verification

- Check at least 375px, 768px, 1024px, and 1440px when the affected flow supports them.
- Check 640px when tables, filters, or bulk actions may switch to a mobile layout.
- Check light and dark themes and any supported density, font, or RTL mode.
- Check keyboard order, visible focus, dialog focus management, and reduced motion.
- Run the project's typecheck, lint, tests, and build checks when available.
- Review screenshots or the running UI when the environment provides a browser or screenshot tool.

## Review mode

Report findings in this order:

1. Blocking usability or severe visual breakage.
2. Responsive breakage, overflow, or inaccessible controls.
3. Missing interaction, loading, empty, or error states.
4. Accessibility failures.
5. Design-system inconsistency or duplicated components.
6. Motion and visual polish.

Each finding should include:

- severity;
- file and line, component, or route;
- user-visible impact;
- evidence from the rendered UI or code;
- the existing shared component or token that should replace the current implementation;
- how to verify the fix.

## Guardrails

- Do not redesign unrelated screens.
- Do not replace an established component library with a new one for visual preference alone.
- Do not use color alone to communicate state.
- Do not remove focus indication for visual cleanliness.
- Do not use tooltips as the only accessible name for an icon-only control.
- Do not treat the non-normative console case study as a requirement for another project.
