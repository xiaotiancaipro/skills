# Accessibility and Interaction States

Use this reference for any interactive component or any change that affects focus, validation, loading, errors, or status announcements.

## Contents

- [State model](#state-model)
- [Disabled and loading semantics](#disabled-and-loading-semantics)
- [Accessible names and labels](#accessible-names-and-labels)
- [Errors and validation](#errors-and-validation)
- [Keyboard and focus](#keyboard-and-focus)
- [Dialogs and overlays](#dialogs-and-overlays)
- [Contrast and target size](#contrast-and-target-size)
- [Status announcements](#status-announcements)
- [Motion](#motion)
- [Accessibility checklist](#accessibility-checklist)

## State model

Every interactive component should define the applicable states:

| State | Requirement |
| --- | --- |
| Default | Semantic surface, border, and text |
| Hover | Visible but not the only way to discover the action |
| Focus-visible | Strong, persistent, and visible |
| Active / pressed | Immediate feedback without layout shift |
| Selected / expanded | Clear and not conveyed by color alone |
| Disabled | Unavailable; never silently fails |
| Invalid | Visible message plus programmatic association |
| Loading | Busy state, preserved layout, duplicate action blocked |
| Empty | Explains what is missing and what to do next |
| Error | Explains what failed and offers recovery when possible |

Do not add a decorative hover effect to a non-interactive element.

## Disabled and loading semantics

### Disabled

- Use native `disabled` for a control that cannot be used and should be removed from the interaction order.
- Use `aria-disabled="true"` when the control should remain discoverable and focusable but must not perform its action.
- When using `aria-disabled`, block activation in the event handler and preserve a visible explanation when needed.
- Do not rely on reduced opacity alone; add a tooltip or help text when the reason is not obvious.
- Do not use disabled controls as a substitute for explaining missing prerequisites.

### Loading

- Preserve the component's size while loading.
- Set `aria-busy="true"` on the affected region when it is updating.
- Prevent duplicate submissions at the action and request level.
- Keep the action label available to assistive technology; do not replace it with an unlabeled spinner.
- For long operations, explain what is happening and whether the user can leave the page.

## Accessible names and labels

- Every icon-only control needs a programmatic accessible name.
- A tooltip can supplement an accessible name but cannot be the only name.
- Every form control needs a visible label or an equivalent accessible label.
- Associate hints and errors with `aria-describedby`.
- Use `aria-invalid="true"` for the invalid control, not only the message.
- Use `fieldset` and `legend` for related radio or checkbox groups.
- Decorative icons use `aria-hidden="true"`.
- Status dots and other icon-only status indicators need text equivalents.

## Errors and validation

- State the problem and what the user can do next.
- Keep the message adjacent to the field when it belongs to a field.
- Keep the message programmatically associated with the field.
- Do not clear user input after a server error.
- For a form-level error, place the message at the top of the form or near the submitting action and move focus appropriately.
- Do not rely on red borders alone.
- Distinguish blocking errors from warnings and informational messages.

## Keyboard and focus

- All interactive controls must be reachable by keyboard.
- Tab order should follow the visual reading order.
- Support Enter and Space for buttons.
- Support the expected arrow-key model for menus, tabs, sliders, and composite widgets.
- Dialogs trap focus while open and return focus to the trigger on close.
- Do not remove the focus outline unless a stronger focus-visible style replaces it.
- Do not make keyboard users tab through every cell in a static table.
- Skip links should be available for long application shells.

## Dialogs and overlays

- Use a modal dialog only when the user must resolve or dismiss the layer before continuing.
- Set an accessible name and description.
- Move focus into the dialog when it opens.
- Keep the close action discoverable.
- Support Escape when the pattern allows it.
- Return focus when the dialog closes.
- Prevent background interaction while modal.
- Do not put focusable content inside an inert background.
- For popovers and tooltips, follow the component library's focus and dismissal behavior; do not add a second focus model.

## Contrast and target size

- Normal text: at least 4.5:1.
- Large text: at least 3:1.
- Non-text UI boundaries, icons, focus indicators, and state indicators: at least 3:1.
- Target size: at least 24×24 CSS pixels under WCAG 2.2.
- Preferred mobile primary target: 44×44 CSS pixels.
- Expand the hit area when a visual control is smaller than the target-size minimum.
- Check focus rings over every theme surface, including destructive and muted states.

## Status announcements

- Use `role="status"` or `aria-live="polite"` for non-blocking success and progress updates.
- Use `role="alert"` or `aria-live="assertive"` for urgent errors that need immediate attention.
- Avoid announcing every keystroke or every background update.
- Announce bulk-action counts and completion.
- Keep the announcement text meaningful without relying on visual context.
- Do not repeatedly announce the same message when a component re-renders.

## Motion

- Respect `prefers-reduced-motion: reduce`.
- Remove non-essential transforms, scaling, blur, parallax, looping animation, and stagger.
- Keep essential state changes visible with instant transitions or opacity changes.
- Do not use flashing or rapid color changes for required information.

## Accessibility checklist

- [ ] Semantic element or explicit role is appropriate.
- [ ] Visible label or accessible name exists.
- [ ] Keyboard operation and focus order work.
- [ ] Focus-visible style is visible and persistent.
- [ ] Disabled and loading semantics are correct.
- [ ] Error text is visible and programmatically associated.
- [ ] Status updates are announced when necessary.
- [ ] Text and non-text contrast are sufficient.
- [ ] Target size meets WCAG 2.2 or has an expanded hit area.
- [ ] Color is not the only state indicator.
- [ ] Reduced-motion behavior is implemented.
- [ ] Dialog or overlay focus management is complete.
