# UI Review Rubric

Use this reference when reviewing an existing interface, a component, or a visual change. The goal is to report actionable user impact, not to produce a generic list of preferences.

## Contents

- [Evidence](#evidence)
- [Severity](#severity)
- [Review order](#review-order)
- [Visual QA matrix](#visual-qa-matrix)
- [Design-system audit](#design-system-audit)
- [Responsive review](#responsive-review)
- [Interaction and accessibility review](#interaction-and-accessibility-review)
- [Finding format](#finding-format)
- [Output template](#output-template)

## Evidence

Prefer evidence from the rendered interface:

- screenshot or live browser inspection;
- viewport sizes;
- light and dark themes;
- supported density, font, and direction modes;
- keyboard and focus checks;
- browser console or build output when relevant.

If the environment cannot render the interface, state that visual verification was not performed. Do not imply that code inspection proves visual correctness.

## Severity

| Severity | Meaning |
| --- | --- |
| P0 | The flow is unusable, data-destructive, or inaccessible in a blocking way |
| P1 | A primary flow breaks at a supported viewport or for a common input |
| P2 | A material consistency, state, or accessibility problem with a workaround |
| P3 | Polish, spacing, naming, or low-impact visual inconsistency |

Use the project's own severity vocabulary when one exists; preserve the meaning.

## Review order

1. Blocking usability or severe visual breakage.
2. Responsive breakage, overflow, clipping, or inaccessible controls.
3. Missing interaction, loading, empty, or error states.
4. Accessibility failures.
5. Design-system inconsistency or duplicated components.
6. Motion and visual polish.

Do not lead with a low-impact spacing issue when a primary flow is broken.

## Visual QA matrix

Check the affected surface at the widths that matter to the product:

| Width | What to check |
| --- | --- |
| 375px | Mobile overflow, safe areas, touch targets, stacked actions, drawers |
| 640px | Table/list switch, filters, pagination, bulk actions |
| 768px | Tablet navigation, forms, dialogs, and two-column layouts |
| 1024px | Desktop shell, sticky regions, and dense toolbars |
| 1440px | Content width, reading measure, whitespace, and wide-table behavior |

Check light and dark themes. Check supported density, font, and RTL modes when the product exposes them.

## Design-system audit

- Does the component use the project's existing tokens?
- Did the change introduce a second type, spacing, radius, or color scale?
- Is a shared component bypassed by a raw primitive?
- Are arbitrary values used when a token already exists?
- Does the component have the correct role in the type hierarchy?
- Are borders, radius, and elevation consistent with the layer?
- Are duplicated components or near-copies introduced?

When a project token is missing, name the missing token role and propose where it should be added. Do not silently replace the system with a new local value.

## Responsive review

- Does the primary action remain reachable at narrow widths?
- Does content overflow the viewport or hide behind a fixed footer?
- Does the page remain usable with long labels, long IDs, and translated text?
- Does a table switch to a readable mobile representation?
- Do dialogs and drawers account for safe areas and dynamic viewport height?
- Are hover-only actions reachable by touch and keyboard?

## Interaction and accessibility review

- Are hover, focus-visible, active, disabled, invalid, loading, empty, and error states covered where applicable?
- Is the focus indicator visible on every surface?
- Is the control reachable by keyboard and does it follow the expected keyboard model?
- Is the accessible name correct, especially for icon-only controls?
- Are labels, hints, and errors associated programmatically?
- Is focus managed for dialogs and overlays?
- Are status updates announced?
- Does the state rely on color alone?
- Are text and non-text contrast sufficient?
- Are target sizes at least 24px or expanded to a usable hit area?

## Finding format

Each finding should contain:

```text
[P1] Short actionable title
Location: file:line, component, or route
Impact: what the user cannot see, understand, reach, or complete
Evidence: screenshot, viewport, console output, or code reference
Fix: existing shared component or token to use
Verification: how to confirm the fix
```

If the issue is purely visual, use the route or component name instead of inventing a line number.

## Output template

```markdown
## Findings

### [P1] ...
Location: ...
Impact: ...
Evidence: ...
Fix: ...
Verification: ...

### [P2] ...
```

After the findings, include:

- what was checked;
- what could not be checked;
- the commands or checks run;
- any remaining risk.

Do not end with a vague "looks good" when visual or accessibility verification was not completed.
