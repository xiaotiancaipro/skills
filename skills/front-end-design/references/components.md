# Component Baseline

Use the project's shared components first. The rules below describe behavior and sizing when a component must be built or corrected, not a reason to replace an established library.

## Contents

- [Reuse and composition](#reuse-and-composition)
- [Buttons and actions](#buttons-and-actions)
- [Forms and fields](#forms-and-fields)
- [Selection controls](#selection-controls)
- [Cards and surfaces](#cards-and-surfaces)
- [Navigation](#navigation)
- [Dialogs and overlays](#dialogs-and-overlays)
- [Feedback states](#feedback-states)
- [Data display](#data-display)
- [Component checklist](#component-checklist)

## Reuse and composition

Reuse order:

1. Existing business component with the same role.
2. Existing base component.
3. Composition of existing components.
4. New implementation only when there is a real capability gap.

Different copy, icon, width, or placement is not a reason to create a duplicate component. Prefer a variant or a small prop over a near-copy.

## Buttons and actions

Use the smallest component size that preserves usability, not the smallest size that fits.

| Size | Typical height | Typical use |
| --- | ---: | --- |
| Compact | 24px | Dense toolbars with expanded hit area |
| Small | 28px | Toolbars and table actions |
| Default | 32px | Standard product actions |
| Large | 36px | Prominent form or page actions |
| CTA | 44px | Authentication, onboarding, and prominent public actions |

Rules:

- Use one primary action per local region.
- Use text labels for actions whenever space permits.
- Use an icon plus text when the icon is familiar but the action is not obvious.
- Icon-only buttons require an accessible name.
- Destructive actions use a destructive treatment and, for high-impact operations, confirmation.
- Loading buttons preserve their width and block duplicate activation.
- Do not use disabled styling for an action that should remain discoverable to assistive technology; see `accessibility-and-states.md`.

## Forms and fields

- Use a visible label for every control. Placeholder text is not a label.
- Associate help text and error text with `aria-describedby`.
- Validate on blur or submit according to the project's convention; do not show an error while the user is still typing unless the product pattern requires it.
- Preserve entered values after a validation failure.
- Use the correct input type and autocomplete token.
- Use 16px input text on mobile when the browser would otherwise zoom the viewport.
- A form with multiple sections should use field groups, headings, and progressive disclosure rather than shrinking text.

Field sizing:

| Control | Default | Compact | Large |
| --- | ---: | ---: | ---: |
| Input / Select / Combobox | 32px | 28px | 36px |
| Textarea | 64px minimum | 48px minimum | 96px minimum |
| Form action row | 32px | 28px | 36px |

Rules:

- Keep labels and control edges aligned.
- Do not place a field and its helper text in a single line when the helper can wrap.
- Keep required/optional status consistent across the form.
- A field group should have a heading, description when needed, and a stable action area.
- A form dialog should not hide its submit action below an unmanaged scroll area.

## Selection controls

- Checkbox and radio visual size: typically 16px.
- Switch visual size: follow the component library; preserve the label relationship.
- Slider: ensure the thumb and track have a visible focus state.
- Use radio buttons for a small mutually exclusive set; use a select or combobox when the list is long.
- Use checkboxes for independent choices and for multi-select lists.
- Do not use a switch for an action that takes effect immediately if the product cannot undo it easily.

All selection controls must meet the target-size requirements in `accessibility-and-states.md`.

## Cards and surfaces

- A card groups related content; it is not automatically interactive.
- Add a hover treatment only when the whole card is actionable.
- Keep one clear title per card.
- Use compact cards for dense summaries and larger cards for settings or narrative content.
- Avoid nesting cards inside cards unless the inner surface represents a genuinely separate object.
- Use the same radius and elevation roles across cards in the same layer.

## Navigation

- Use the existing shell and navigation pattern.
- Keep the active location visible without relying on color alone.
- Collapsed icon navigation needs tooltips and accessible names.
- Use one primary navigation surface; do not add a second sidebar inside a page.
- On mobile, use the product's established drawer, sheet, or bottom navigation pattern rather than inventing a new one.
- Keep nav labels at the project's body or small-text size; group labels may use a documented micro treatment.

## Dialogs and overlays

Use a dialog for a focused task that benefits from blocking context. Use a drawer or page when the task is long, has many sections, or needs persistent context.

Width tiers for a neutral system:

| Tier | Typical maximum |
| --- | ---: |
| Small | 384px |
| Medium | 512px |
| Large | 672px |
| Extra large | 896px |

Rules:

- Use a confirmation dialog for destructive or irreversible operations.
- Keep the title, description, primary action, and cancel action close together.
- On mobile, cap the surface to the viewport minus safe-area padding.
- Manage focus on open, trap focus while modal, support Escape when appropriate, and return focus on close.
- Do not put an unbounded table in a small dialog; use a wider workflow or a page.
- Popovers and tooltips should not be the only place where required information exists.

## Feedback states

### Loading

- Preserve layout and do not replace the whole screen with a spinner when a local progress state is sufficient.
- Disable duplicate submission while a request is in flight.
- Use `aria-busy` for the affected region when appropriate.
- Show skeletons only when the final layout is predictable.

### Empty

- Explain what is missing and what the user can do next.
- Keep the empty state at the component's natural size; do not use a giant illustration to fill space.
- Do not show an empty state while data is still loading.

### Error

- State what failed and what the user can do.
- Include a retry action when retry is safe.
- Never expose raw stack traces or internal identifiers.
- Make blocking errors available to assistive technology.

### Toast

- Use for transient confirmation or non-blocking status.
- Do not use a toast for a required field error or a destructive decision.
- Ensure the message can be read before it disappears when timing is user-controlled.

## Data display

- Use semantic tables for tabular data and lists for sequences.
- Use tabular numerals for metrics and numeric columns.
- Truncate long values only when the full value is available through an accessible detail view.
- Provide an empty, loading, and error presentation for data regions.
- See `data-table.md` for tables, mobile lists, pagination, and bulk actions.

## Component checklist

- [ ] Reused the existing shared component or documented the capability gap.
- [ ] Matches the project's token roles and size ladder.
- [ ] Has the applicable interaction states.
- [ ] Has a visible label or accessible name.
- [ ] Preserves layout during loading.
- [ ] Handles empty and error states.
- [ ] Works with keyboard and reduced motion.
- [ ] Does not duplicate an existing pattern.
