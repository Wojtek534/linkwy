# Linkwy PD theme handoff for Peak Warden — Monastic Aesthetic

Prepared on 5 December 2026.

## Delegated task

Update **Peak Warden — Monastic Aesthetic** to document the approved Linkwy PD palette and the component rules below. Bring the relevant color tables, examples and component guidance into alignment with the final implementation.

## Visual direction

Linkwy PD combines cool blue-gray surfaces with Peak Warden teal in both light and dark modes. Light-mode gray surfaces contain a subtle blue tint, visible especially in the sidebar, cards, hover backgrounds and borders.

Dark neutral surfaces started from original Linkwy with HSL lightness reduced by 5%, then received a stronger blue tint. This describes the derivation. Use the final hexadecimal values below when implementing the palette.

Cards and the sidebar share a surface color in each mode. The light surfaces were lightened during review to give the interface a softer appearance.

## Final palette

Each row names a CSS semantic token. All token names have the `--color-` prefix.

| Token suffix | Light | Dark |
|---|---|---|
| `selection` | `#b1cdd2` | `#23494b` |
| `selection-content` | `#242529` | `#dce0e5` |
| `surface` | `#f9fafb` | `#202836` |
| `surface-subtle` | `#f1f3f6` | `#273041` |
| `surface-raised` | `#f1f3f6` | `#273041` |
| `surface-inset` | `#f9fafb` | `#202836` |
| `surface-strong` | `#f1f3f6` | `#273041` |
| `surface-hover` | `#dadee5` | `#2c374a` |
| `surface-active` | `#b1cdd2` | `#23494b` |
| `content` | `#242529` | `#dce0e5` |
| `content-secondary` | `#242529` | `#c8ccd4` |
| `content-muted` | `#58585a` | `#a9afbc` |
| `content-disabled` | `#696a70` | `#989ba7` |
| `on-accent` | `#ffffff` | `#202836` |
| `line-subtle` | `#dadee5` | `#2c374a` |
| `line` | `#c0c7d3` | `#38465d` |
| `line-strong` | `#73829d` | `#757d90` |
| `accent` | `#147187` | `#4da6a6` |
| `accent-hover` | `#0e5a6a` | `#4da6a6` |
| `accent-subtle` | `#b1cdd2` | `#23494b` |
| `success` | `#49713f` | `#a1c181` |
| `warning` | `#7e6813` | `#dec184` |
| `danger` | `#b53e2e` | `#d7878b` |
| `info` | `#5f6198` | `#8c9db3` |
| `success-subtle` | `#dfeadb` | `#343b3b` |
| `warning-subtle` | `#faf2e6` | `#3a3b3b` |
| `danger-subtle` | `#fbdfd9` | `#39333a` |
| `info-subtle` | `#e2e2fa` | `#2d333c` |
| `focus` | `#147187` | `#4da6a6` |
| `code-keyword` | `#a449ab` | `#b67cd1` |
| `code-string` | `#49713f` | `#a1c181` |
| `code-function` | `#147187` | `#4da6a6` |
| `code-number` | `#a06622` | `#bf956a` |
| `code-type` | `#3277a9` | `#6eb4bf` |
| `code-property` | `#b53e2e` | `#d7878b` |
| `code-constant` | `#7e6813` | `#dec184` |
| `code-comment` | `#727378` | `#8d939f` |

## Selection behavior

Use one selection treatment across all of these controls in each mode.

- Sidebar locations, such as Articles.
- Segmented navigation tabs, such as Items.
- Library display controls, such as Headlines, List and Cards.
- The theme-mode selector, such as the selected sun or moon.

The shared selection background is `#b1cdd2` in light mode and `#23494b` in dark mode. Selected text uses the primary content color, `#242529` in light mode and `#dce0e5` in dark mode.

`--color-selection` maps to the same palette value as `--color-accent-subtle`. `--color-selection-content` maps to the same value as `--color-content`. Sidebar selections, segmented tabs and library display controls consume the selection tokens. Their CSS retains fallbacks to the existing semantic roles for themes that omit these optional tokens.

The selected theme-mode control uses `--color-accent-subtle` for its background. Its selected icon uses the link accent. Selected sidebar icons use the selection foreground where the component's icon color can be overridden.

Link text uses `#147187` in light mode and `#4da6a6` in dark mode. These accent values also supply the focus ring and code-function highlighting.

## Scrollbars and empty states

These refinements were implemented in shared Linkwy styles and apply across its themes.

- Use thin scrollbars in the page and nested scrollable panels. Components with their own scrollbar-width rule retain that rule.
- Use a transparent scrollbar track.
- Blend the scrollbar thumb from 60% strong-border color and 40% page background, using `color-mix(in srgb, var(--color-line-strong) 60%, var(--color-surface))`.
- Empty states inside cards rely on the card's outer border. Remove their inner dashed border while retaining their icon, heading, message and spacing.
- Standalone empty states retain their existing border.

## Implementation references

Paths below are relative to the repository root.

- [Complete theme stylesheet](../app/data/themes/Linkwy%20PD/theme.css) contains both modes.
- [Palette provenance and role mappings](../app/data/themes/sources.json) records the first-party palette and its mapping.
- [Palette and contrast tests](../app/data/themes/themes_test.go) validate the shipped theme, including the optional selection foreground and background.
- [Sidebar styling](../app/styles/components/sidebar.css), [segmented tabs](../app/styles/components/tabs.css) and [library display controls](../app/styles/components/librarybar.css) implement the shared selections.
- [Semantic color tokens](../app/styles/tokens/semantic.css) define scrollbar colors, and [base elements](../app/styles/base/elements.css) set thin scrollbars.
- [Empty-state styling](../app/styles/components/emptystate.css) removes the nested card border.

Linkwy PD is a first-party theme under AGPL-3.0.

## Validation recorded during implementation

The palette passed Linkwy's contrast tests, including selected-text contrast. The full `make check` passed after the styling changes. The desktop app was rebuilt and restarted, and its served stylesheet was checked for the final palette, shared selection rules, thin scrollbars and borderless empty states inside cards.
