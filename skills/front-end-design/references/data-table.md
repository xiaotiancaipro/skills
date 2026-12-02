# Data Table and Mobile List

Use this reference when changing a table, its toolbar, pagination, selection, or mobile presentation.

## Contents

- [Choose the presentation](#choose-the-presentation)
- [Desktop table](#desktop-table)
- [Mobile list and cards](#mobile-list-and-cards)
- [Toolbar and filters](#toolbar-and-filters)
- [Selection and bulk actions](#selection-and-bulk-actions)
- [Sorting and pagination](#sorting-and-pagination)
- [Loading, empty, and error states](#loading-empty-and-error-states)
- [Accessibility](#accessibility)
- [Verification](#verification)

## Choose the presentation

- Use a table for comparable rows with multiple attributes.
- Use a list for chronological activity or content that is primarily read as individual items.
- Use cards on mobile when horizontal comparison is no longer viable.
- Keep the desktop table and mobile list backed by the same data and actions.
- Do not duplicate table markup and mobile markup with different business logic.

A common breakpoint for switching a dense data table to a mobile list is 640px. Use the project's threshold when it is deliberate; do not assume every table must use the same breakpoint as global navigation.

## Desktop table

A neutral desktop baseline:

| Area | Typical size |
| --- | ---: |
| Header row | 40px |
| Body row | 56–60px |
| Cell horizontal padding | 8–12px |
| Header text | 14px, medium |
| Body text | 14px, regular to medium |
| Secondary cell text | 12px, muted |

Rules:

- Keep columns aligned across header and body.
- Use sticky headers only when the table has its own scroll container and the header remains usable.
- Use truncation plus an accessible full-value affordance for long text.
- Avoid placing more than one primary action in each row.
- Row actions should not be discoverable only on hover; keyboard users must be able to reach them.
- Keep row height stable between loading and loaded states.
- Numeric columns use tabular numerals and right alignment when comparison benefits from it.

## Mobile list and cards

- Preserve the row's primary identifier, status, and main action.
- Move secondary attributes below the title or into an expandable detail region.
- Keep destructive actions out of accidental swipe paths unless the pattern includes undo.
- Use a consistent card-to-row relationship so users recognize the same object across widths.
- Do not hide required data solely to make the card shorter.
- Ensure the card itself is not marked interactive when only the action link is interactive.

## Toolbar and filters

- Keep the primary action visually distinct from filters.
- Put search in the expected location and preserve the query after filtering.
- Show active filters as removable chips or an equally clear summary.
- Provide a reset action when multiple filters can combine.
- Avoid shrinking input text to fit a busy toolbar.
- Collapse lower-priority filters on narrow screens rather than creating horizontal page overflow.

## Selection and bulk actions

- Use a checkbox for independent row selection.
- Provide a select-all control with an indeterminate state.
- Announce the selected count.
- Keep the bulk action bar close to the table and limit it to the viewport.
- Make destructive bulk actions require confirmation with a clear count.
- Clear or explain selection after a filter changes.

## Sorting and pagination

- Use `aria-sort` on sortable headers.
- Keep the active sort visible and reversible.
- Use stable page sizes and preserve the current page when the data source allows it.
- Show the page range and total when available.
- Do not use pagination controls as a substitute for a loading indicator.
- On mobile, use the same sorting and pagination semantics as desktop even if the layout differs.

## Loading, empty, and error states

### Loading

- Use skeleton rows when column structure is stable.
- Keep the header visible while rows load.
- Do not show an empty state before the request settles.
- Disable duplicate requests and keep pagination controls disabled while loading.

### Empty

- Distinguish "no data yet" from "no results for the current filters."
- Provide the next useful action: create, clear filters, or retry.
- Keep the empty state within the table region rather than replacing the whole page when possible.

### Error

- Keep the table shell and show a clear error with retry.
- Do not leave stale rows visible without indicating that they may be out of date.
- Include the failing operation in the message when the user can act on it.

## Accessibility

- Use a real `<table>` with `<caption>` or an accessible description.
- Use `<th>` with the correct `scope`.
- Use `aria-sort` for sortable columns.
- Do not make the entire table a giant click target.
- Keep row actions reachable by keyboard.
- Provide a textual equivalent for status icons.
- Announce selection changes and bulk-action results.
- On mobile cards, preserve the row's accessible name and action relationships.
- Do not use color alone to indicate selection, status, or errors.

## Verification

- Check the desktop table at 768px, 1024px, and 1440px.
- Check the mobile presentation at 375px and around the chosen 640px breakpoint.
- Check a long value, a narrow column, a sorted column, a filtered empty state, and a failed request.
- Check keyboard access to row actions, filters, sort controls, and bulk actions.
- Check that selection remains understandable after filtering or paging.
