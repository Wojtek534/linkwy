<!-- styles/reference.md — the reference of Linkwy's theme API: every variable a theme may set, every hook a snippet may select and every icon a pack may replace.
     Written by: cmd/styles (make theme-ref) — never by hand.
     Read by: a theme's author; make check, which fails when this file is not what styles/ gives. -->

# Linkwy's theme API

Everything here is versioned with the app: a name that is renamed or removed is a change of the theme API, named in the release notes.

## Variables of `styles/tokens/theme.css`

| Variable | Value |
|---|---|
| `--spacing` | `0.25rem` |
| `--breakpoint-sm` | `40rem` |
| `--breakpoint-md` | `48rem` |
| `--breakpoint-lg` | `64rem` |
| `--breakpoint-xl` | `80rem` |

## Variables of `styles/tokens/primitives.css`

| Variable | Value |
|---|---|
| `--color-neutral-0` | `#ffffff` |
| `--color-neutral-50` | `#f9fafb` |
| `--color-neutral-100` | `#f1f3f6` |
| `--color-neutral-150` | `#dadee5` |
| `--color-neutral-300` | `#c0c7d3` |
| `--color-neutral-450` | `#73829d` |
| `--color-neutral-500` | `#757d90` |
| `--color-neutral-650` | `#38465d` |
| `--color-neutral-800` | `#2c374a` |
| `--color-neutral-850` | `#273041` |
| `--color-neutral-900` | `#202836` |
| `--color-slate-200` | `#dce0e5` |
| `--color-slate-250` | `#c8ccd4` |
| `--color-slate-350` | `#a9afbc` |
| `--color-slate-400` | `#989ba7` |
| `--color-slate-450` | `#8d939f` |
| `--color-slate-475` | `#727378` |
| `--color-slate-500` | `#696a70` |
| `--color-slate-600` | `#58585a` |
| `--color-slate-900` | `#242529` |
| `--color-brand-100` | `#b1cdd2` |
| `--color-brand-400` | `#4da6a6` |
| `--color-brand-600` | `#147187` |
| `--color-brand-700` | `#0e5a6a` |
| `--color-brand-900` | `#23494b` |
| `--color-blue-400` | `#74ade8` |
| `--color-blue-600` | `#3e5fdd` |
| `--color-green-100` | `#dfeadb` |
| `--color-green-300` | `#a1c181` |
| `--color-green-400` | `#85ae5b` |
| `--color-green-700` | `#49713f` |
| `--color-green-900` | `#343b3b` |
| `--color-yellow-100` | `#faf2e6` |
| `--color-yellow-300` | `#dec184` |
| `--color-yellow-700` | `#7e6813` |
| `--color-yellow-900` | `#3a3b3b` |
| `--color-red-100` | `#fbdfd9` |
| `--color-red-200` | `#d89898` |
| `--color-red-300` | `#d7878b` |
| `--color-red-600` | `#d66b5c` |
| `--color-red-700` | `#b53e2e` |
| `--color-red-900` | `#39333a` |
| `--color-indigo-100` | `#e2e2fa` |
| `--color-indigo-300` | `#8c9db3` |
| `--color-indigo-400` | `#7287a2` |
| `--color-indigo-600` | `#6f71a5` |
| `--color-indigo-700` | `#5f6198` |
| `--color-indigo-900` | `#2d333c` |
| `--color-purple-300` | `#b67cd1` |
| `--color-purple-400` | `#a861c7` |
| `--color-purple-700` | `#a449ab` |
| `--color-purple-800` | `#813993` |
| `--color-orange-200` | `#c8a47f` |
| `--color-orange-300` | `#bf956a` |
| `--color-orange-600` | `#b07027` |
| `--color-orange-700` | `#a06622` |
| `--color-teal-300` | `#6eb4bf` |
| `--color-teal-700` | `#3277a9` |
| `--color-brown-300` | `#c56259` |
| `--color-brown-700` | `#7b221e` |
| `--color-magenta-300` | `#e2bbf2` |
| `--color-magenta-700` | `#c41cc4` |
| `--color-neutral-250` | `#cacaca` |
| `--color-neutral-600` | `#585c63` |
| `--color-neutral-750` | `#3b414d` |
| `--color-cyan-300` | `#5ab8c3` |
| `--color-cyan-700` | `#0993af` |

## Variables of `styles/tokens/semantic.css`

| Variable | Linkwy Light | Linkwy Dark |
|---|---|---|
| `--color-surface` | `var(--color-neutral-50)` — `#f9fafb` | `var(--color-neutral-900)` — `#202836` |
| `--color-surface-subtle` | `var(--color-neutral-100)` — `#f1f3f6` | `var(--color-neutral-850)` — `#273041` |
| `--color-surface-raised` | `var(--color-neutral-100)` — `#f1f3f6` | `var(--color-neutral-850)` — `#273041` |
| `--color-surface-inset` | `var(--color-neutral-50)` — `#f9fafb` | `var(--color-neutral-900)` — `#202836` |
| `--color-surface-strong` | `var(--color-neutral-100)` — `#f1f3f6` | `var(--color-neutral-850)` — `#273041` |
| `--color-surface-hover` | `var(--color-neutral-150)` — `#dadee5` | `var(--color-neutral-800)` — `#2c374a` |
| `--color-surface-active` | `var(--color-brand-100)` — `#b1cdd2` | `var(--color-brand-900)` — `#23494b` |
| `--color-content` | `var(--color-slate-900)` — `#242529` | `var(--color-slate-200)` — `#dce0e5` |
| `--color-content-secondary` | `var(--color-slate-900)` — `#242529` | `var(--color-slate-250)` — `#c8ccd4` |
| `--color-content-muted` | `var(--color-slate-600)` — `#58585a` | `var(--color-slate-350)` — `#a9afbc` |
| `--color-content-disabled` | `var(--color-slate-500)` — `#696a70` | `var(--color-slate-400)` — `#989ba7` |
| `--color-on-accent` | `var(--color-neutral-0)` — `#ffffff` | `var(--color-neutral-900)` — `#202836` |
| `--color-line-subtle` | `var(--color-neutral-150)` — `#dadee5` | `var(--color-neutral-800)` — `#2c374a` |
| `--color-line` | `var(--color-neutral-300)` — `#c0c7d3` | `var(--color-neutral-650)` — `#38465d` |
| `--color-line-strong` | `var(--color-neutral-450)` — `#73829d` | `var(--color-neutral-500)` — `#757d90` |
| `--color-accent` | `var(--color-brand-600)` — `#147187` | `var(--color-brand-400)` — `#4da6a6` |
| `--color-accent-hover` | `var(--color-brand-700)` — `#0e5a6a` | `var(--color-brand-400)` — `#4da6a6` |
| `--color-accent-subtle` | `var(--color-brand-100)` — `#b1cdd2` | `var(--color-brand-900)` — `#23494b` |
| `--color-success` | `var(--color-green-700)` — `#49713f` | `var(--color-green-300)` — `#a1c181` |
| `--color-warning` | `var(--color-yellow-700)` — `#7e6813` | `var(--color-yellow-300)` — `#dec184` |
| `--color-danger` | `var(--color-red-700)` — `#b53e2e` | `var(--color-red-300)` — `#d7878b` |
| `--color-info` | `var(--color-indigo-700)` — `#5f6198` | `var(--color-indigo-300)` — `#8c9db3` |
| `--color-success-subtle` | `var(--color-green-100)` — `#dfeadb` | `var(--color-green-900)` — `#343b3b` |
| `--color-warning-subtle` | `var(--color-yellow-100)` — `#faf2e6` | `var(--color-yellow-900)` — `#3a3b3b` |
| `--color-danger-subtle` | `var(--color-red-100)` — `#fbdfd9` | `var(--color-red-900)` — `#39333a` |
| `--color-info-subtle` | `var(--color-indigo-100)` — `#e2e2fa` | `var(--color-indigo-900)` — `#2d333c` |
| `--color-focus` | `var(--color-brand-600)` — `#147187` | `var(--color-brand-400)` — `#4da6a6` |
| `--color-scroll-track` | `transparent` | `transparent` |
| `--color-scroll-thumb` | `color-mix(in srgb, var(--color-line-strong) 60%, var(--color-surface))` | `color-mix(in srgb, var(--color-line-strong) 60%, var(--color-surface))` |
| `--color-code-keyword` | `var(--color-purple-700)` — `#a449ab` | `var(--color-purple-300)` — `#b67cd1` |
| `--color-code-string` | `var(--color-green-700)` — `#49713f` | `var(--color-green-300)` — `#a1c181` |
| `--color-code-function` | `var(--color-brand-600)` — `#147187` | `var(--color-brand-400)` — `#4da6a6` |
| `--color-code-number` | `var(--color-orange-700)` — `#a06622` | `var(--color-orange-300)` — `#bf956a` |
| `--color-code-type` | `var(--color-teal-700)` — `#3277a9` | `var(--color-teal-300)` — `#6eb4bf` |
| `--color-code-property` | `var(--color-red-700)` — `#b53e2e` | `var(--color-red-300)` — `#d7878b` |
| `--color-code-constant` | `var(--color-yellow-700)` — `#7e6813` | `var(--color-yellow-300)` — `#dec184` |
| `--color-code-comment` | `var(--color-slate-475)` — `#727378` | `var(--color-slate-450)` — `#8d939f` |
| `--color-scrim` | `rgb(0 0 0 / 0.4)` | `rgb(0 0 0 / 0.6)` |

## Variables of `styles/tokens/scales.css`

| Variable | Linkwy Light | Linkwy Dark |
|---|---|---|
| `--font-interface` | `"IBM Plex Sans", -apple-system, system-ui, BlinkMacSystemFont, "Segoe UI", sans-serif` | `"IBM Plex Sans", -apple-system, system-ui, BlinkMacSystemFont, "Segoe UI", sans-serif` |
| `--font-text` | `var(--font-interface)` — `"IBM Plex Sans", -apple-system, system-ui, BlinkMacSystemFont, "Segoe UI", sans-serif` | `var(--font-interface)` — `"IBM Plex Sans", -apple-system, system-ui, BlinkMacSystemFont, "Segoe UI", sans-serif` |
| `--font-monospace` | `"Lilex", ui-monospace, SFMono-Regular, Menlo, monospace` | `"Lilex", ui-monospace, SFMono-Regular, Menlo, monospace` |
| `--font-size-xs` | `0.75rem` | `0.75rem` |
| `--font-size-sm` | `0.875rem` | `0.875rem` |
| `--font-size-base` | `1rem` | `1rem` |
| `--font-size-lg` | `1.125rem` | `1.125rem` |
| `--font-size-xl` | `1.25rem` | `1.25rem` |
| `--font-size-2xl` | `1.5rem` | `1.5rem` |
| `--font-size-3xl` | `1.875rem` | `1.875rem` |
| `--font-size-4xl` | `2.25rem` | `2.25rem` |
| `--font-size-5xl` | `3rem` | `3rem` |
| `--font-size-h1` | `var(--font-size-2xl)` — `1.5rem` | `var(--font-size-2xl)` — `1.5rem` |
| `--font-size-h2` | `var(--font-size-xl)` — `1.25rem` | `var(--font-size-xl)` — `1.25rem` |
| `--font-size-h3` | `var(--font-size-lg)` — `1.125rem` | `var(--font-size-lg)` — `1.125rem` |
| `--font-size-h4` | `var(--font-size-base)` — `1rem` | `var(--font-size-base)` — `1rem` |
| `--font-weight-regular` | `400` | `400` |
| `--font-weight-medium` | `500` | `500` |
| `--font-weight-semibold` | `600` | `600` |
| `--line-height-text` | `1.5` | `1.5` |
| `--line-height-heading` | `1.25` | `1.25` |
| `--line-height-control` | `1` | `1` |
| `--line-height-code` | `1.6` | `1.6` |
| `--space-1` | `0.25rem` | `0.25rem` |
| `--space-2` | `0.5rem` | `0.5rem` |
| `--space-3` | `0.75rem` | `0.75rem` |
| `--space-4` | `1rem` | `1rem` |
| `--space-6` | `1.5rem` | `1.5rem` |
| `--space-8` | `2rem` | `2rem` |
| `--space-12` | `3rem` | `3rem` |
| `--space-16` | `4rem` | `4rem` |
| `--radius-xs` | `3px` | `3px` |
| `--radius-sm` | `4px` | `4px` |
| `--radius-md` | `var(--radius-sm)` — `4px` | `var(--radius-sm)` — `4px` |
| `--radius-lg` | `6px` | `6px` |
| `--radius-xl` | `8px` | `8px` |
| `--radius-full` | `9999px` | `9999px` |
| `--shadow-sm` | `0 1px 2px rgb(0 0 0 / 0.08)` | `0 1px 2px rgb(0 0 0 / 0.3)` |
| `--shadow-md` | `0 4px 12px rgb(0 0 0 / 0.1), 0 1px 3px rgb(0 0 0 / 0.08)` | `0 4px 12px rgb(0 0 0 / 0.35), 0 1px 3px rgb(0 0 0 / 0.3)` |
| `--shadow-lg` | `0 12px 32px rgb(0 0 0 / 0.14), 0 2px 6px rgb(0 0 0 / 0.08)` | `0 12px 32px rgb(0 0 0 / 0.45), 0 2px 6px rgb(0 0 0 / 0.3)` |
| `--control-height` | `1.75rem` | `1.75rem` |
| `--control-height-sm` | `1.5rem` | `1.5rem` |
| `--control-height-lg` | `2.25rem` | `2.25rem` |
| `--row-height` | `1.625rem` | `1.625rem` |
| `--row-height-table` | `1.75rem` | `1.75rem` |
| `--icon-size-xs` | `0.75rem` | `0.75rem` |
| `--icon-size-sm` | `0.875rem` | `0.875rem` |
| `--icon-size` | `1rem` | `1rem` |
| `--icon-size-lg` | `var(--icon-size)` — `1rem` | `var(--icon-size)` — `1rem` |
| `--duration-state` | `100ms` | `100ms` |
| `--duration-enter` | `150ms` | `150ms` |
| `--ease-out` | `cubic-bezier(0, 0, 0.2, 1)` | `cubic-bezier(0, 0, 0.2, 1)` |
| `--ease-in` | `cubic-bezier(0.4, 0, 1, 1)` | `cubic-bezier(0.4, 0, 1, 1)` |

## Variables of `styles/tokens/objects.css`

| Variable | Linkwy Light | Linkwy Dark |
|---|---|---|
| `--color-object-gray` | `var(--color-slate-475)` — `#727378` | `var(--color-slate-450)` — `#8d939f` |
| `--color-object-lightgray` | `var(--color-neutral-450)` — `#73829d` | `var(--color-slate-250)` — `#c8ccd4` |
| `--color-object-darkgray` | `var(--color-slate-600)` — `#58585a` | `var(--color-slate-350)` — `#a9afbc` |
| `--color-object-black` | `var(--color-content)` — `#242529` | `var(--color-content)` — `#242529` |
| `--color-object-red` | `var(--color-red-700)` — `#b53e2e` | `var(--color-red-300)` — `#d7878b` |
| `--color-object-green` | `var(--color-green-700)` — `#49713f` | `var(--color-green-300)` — `#a1c181` |
| `--color-object-teal` | `var(--color-cyan-700)` — `#0993af` | `var(--color-cyan-300)` — `#5ab8c3` |
| `--color-object-blue` | `var(--color-blue-600)` — `#3e5fdd` | `var(--color-blue-400)` — `#74ade8` |
| `--color-object-yellow` | `var(--color-yellow-700)` — `#7e6813` | `var(--color-yellow-300)` — `#dec184` |
| `--color-object-orange` | `var(--color-orange-700)` — `#a06622` | `var(--color-orange-300)` — `#bf956a` |
| `--color-object-purple` | `var(--color-purple-800)` — `#813993` | `var(--color-purple-300)` — `#b67cd1` |
| `--color-object-pink` | `var(--color-magenta-700)` — `#c41cc4` | `var(--color-magenta-300)` — `#e2bbf2` |
| `--color-object-brown` | `var(--color-brown-700)` — `#7b221e` | `var(--color-brown-300)` — `#c56259` |
| `--object-color` | `var(--color-object-gray)` — `#727378` | `var(--color-object-gray)` — `#727378` |
| `--object-color` | `var(--color-object-lightgray)` — `#73829d` | `var(--color-object-lightgray)` — `#73829d` |
| `--object-color` | `var(--color-object-darkgray)` — `#58585a` | `var(--color-object-darkgray)` — `#58585a` |
| `--object-color` | `var(--color-object-black)` — `#242529` | `var(--color-object-black)` — `#242529` |
| `--object-color` | `var(--color-object-red)` — `#b53e2e` | `var(--color-object-red)` — `#b53e2e` |
| `--object-color` | `var(--color-object-green)` — `#49713f` | `var(--color-object-green)` — `#49713f` |
| `--object-color` | `var(--color-object-teal)` — `#0993af` | `var(--color-object-teal)` — `#0993af` |
| `--object-color` | `var(--color-object-blue)` — `#3e5fdd` | `var(--color-object-blue)` — `#3e5fdd` |
| `--object-color` | `var(--color-object-yellow)` — `#7e6813` | `var(--color-object-yellow)` — `#7e6813` |
| `--object-color` | `var(--color-object-orange)` — `#a06622` | `var(--color-object-orange)` — `#a06622` |
| `--object-color` | `var(--color-object-purple)` — `#813993` | `var(--color-object-purple)` — `#813993` |
| `--object-color` | `var(--color-object-pink)` — `#c41cc4` | `var(--color-object-pink)` — `#c41cc4` |
| `--object-color` | `var(--color-object-brown)` — `#7b221e` | `var(--color-object-brown)` — `#7b221e` |

## Variables of `styles/components/button.css`

| Variable | Value |
|---|---|
| `--btn-surface` | `var(--color-surface-subtle)` — `#f1f3f6` |
| `--btn-surface-hover` | `var(--color-surface-hover)` — `#dadee5` |
| `--btn-surface-active` | `var(--color-surface-active)` — `#b1cdd2` |
| `--btn-content` | `var(--color-content)` — `#242529` |
| `--btn-line` | `var(--color-line)` — `#c0c7d3` |
| `--btn-focus` | `var(--color-focus)` — `#147187` |
| `--btn-radius` | `var(--radius-md)` — `4px` |
| `--btn-height` | `var(--control-height)` — `1.75rem` |
| `--btn-padding` | `0.625rem` |
| `--btn-font-size` | `var(--font-size-base)` — `1rem` |
| `--btn-surface` | `var(--color-accent-subtle)` — `#b1cdd2` |
| `--btn-surface-hover` | `color-mix(in srgb, var(--color-accent) 34%, var(--color-surface))` |
| `--btn-surface-active` | `color-mix(in srgb, var(--color-accent) 44%, var(--color-surface))` |
| `--btn-line` | `var(--color-accent)` — `#147187` |
| `--btn-surface` | `var(--color-danger-subtle)` — `#fbdfd9` |
| `--btn-surface-hover` | `color-mix(in srgb, var(--color-danger) 30%, var(--color-surface))` |
| `--btn-surface-active` | `color-mix(in srgb, var(--color-danger) 40%, var(--color-surface))` |
| `--btn-line` | `var(--color-danger)` — `#b53e2e` |
| `--btn-surface` | `transparent` |
| `--btn-line` | `transparent` |
| `--btn-content` | `var(--color-content-muted)` — `#58585a` |
| `--btn-content` | `var(--color-content)` — `#242529` |
| `--btn-surface` | `var(--color-accent-subtle)` — `#b1cdd2` |
| `--btn-content` | `var(--color-content)` — `#242529` |
| `--btn-height` | `var(--control-height-sm)` — `1.5rem` |
| `--btn-padding` | `var(--space-2)` — `0.5rem` |
| `--btn-font-size` | `var(--font-size-sm)` — `0.875rem` |
| `--btn-height` | `var(--control-height-lg)` — `2.25rem` |
| `--btn-padding` | `0.875rem` |

## Variables of `styles/components/link.css`

| Variable | Value |
|---|---|
| `--link-content` | `var(--color-accent)` — `#147187` |
| `--link-content-hover` | `var(--color-accent-hover)` — `#0e5a6a` |
| `--link-content-current` | `var(--color-content)` — `#242529` |
| `--link-rule-current` | `var(--color-accent)` — `#147187` |
| `--link-focus` | `var(--color-focus)` — `#147187` |
| `--link-radius` | `2px` |

## Variables of `styles/components/field.css`

| Variable | Value |
|---|---|
| `--field-surface` | `var(--color-surface-inset)` — `#f9fafb` |
| `--field-content` | `var(--color-content)` — `#242529` |
| `--field-line` | `var(--color-line-strong)` — `#73829d` |
| `--field-line-hover` | `var(--color-content-disabled)` — `#696a70` |
| `--field-line-invalid` | `var(--color-danger)` — `#b53e2e` |
| `--field-placeholder` | `var(--color-content-disabled)` — `#696a70` |
| `--field-caret` | `var(--color-accent)` — `#147187` |
| `--field-focus` | `var(--color-focus)` — `#147187` |
| `--field-radius` | `var(--radius-sm)` — `4px` |
| `--field-height` | `var(--control-height)` — `1.75rem` |

## Variables of `styles/components/checkbox.css`

| Variable | Value |
|---|---|
| `--checkbox-surface` | `var(--color-surface-inset)` — `#f9fafb` |
| `--checkbox-surface-active` | `var(--color-surface-active)` — `#b1cdd2` |
| `--checkbox-line` | `var(--color-line-strong)` — `#73829d` |
| `--checkbox-line-hover` | `var(--color-content-disabled)` — `#696a70` |
| `--checkbox-mark` | `var(--color-accent)` — `#147187` |
| `--checkbox-focus` | `var(--color-focus)` — `#147187` |
| `--checkbox-size` | `1rem` |

## Variables of `styles/components/switch.css`

| Variable | Value |
|---|---|
| `--switch-track` | `var(--color-surface-active)` — `#b1cdd2` |
| `--switch-track-on` | `var(--color-accent)` — `#147187` |
| `--switch-line` | `var(--color-line-strong)` — `#73829d` |
| `--switch-line-hover` | `var(--color-content-disabled)` — `#696a70` |
| `--switch-thumb` | `var(--color-content-muted)` — `#58585a` |
| `--switch-thumb-on` | `var(--color-on-accent)` — `#ffffff` |
| `--switch-focus` | `var(--color-focus)` — `#147187` |
| `--switch-width` | `1.875rem` |
| `--switch-height` | `1rem` |

## Variables of `styles/components/combobox.css`

| Variable | Value |
|---|---|
| `--list-surface` | `var(--color-surface-raised)` — `#f1f3f6` |
| `--list-line` | `var(--color-line)` — `#c0c7d3` |
| `--list-content` | `var(--color-content)` — `#242529` |
| `--list-surface-active` | `var(--color-surface-hover)` — `#dadee5` |
| `--list-radius` | `var(--radius-xl)` — `8px` |
| `--list-shadow` | `var(--shadow-md)` — `0 4px 12px rgb(0 0 0 / 0.1), 0 1px 3px rgb(0 0 0 / 0.08)` |
| `--list-height` | `16rem` |

## Variables of `styles/components/form.css`

| Variable | Value |
|---|---|
| `--form-gap` | `var(--space-4)` — `1rem` |
| `--form-width` | `32rem` |

## Variables of `styles/components/dropdown.css`

| Variable | Value |
|---|---|
| `--dropdown-surface` | `var(--color-surface-raised)` — `#f1f3f6` |
| `--dropdown-line` | `var(--color-line)` — `#c0c7d3` |
| `--dropdown-radius` | `var(--radius-xl)` — `8px` |
| `--dropdown-shadow` | `var(--shadow-md)` — `0 4px 12px rgb(0 0 0 / 0.1), 0 1px 3px rgb(0 0 0 / 0.08)` |
| `--dropdown-width` | `14.5rem` |

## Variables of `styles/components/menu.css`

| Variable | Value |
|---|---|
| `--menu-content` | `var(--color-content)` — `#242529` |
| `--menu-icon` | `var(--color-content-muted)` — `#58585a` |
| `--menu-surface-hover` | `var(--color-surface-hover)` — `#dadee5` |
| `--menu-line` | `var(--color-line)` — `#c0c7d3` |
| `--menu-surface-current` | `var(--color-surface-active)` — `#b1cdd2` |
| `--menu-check` | `var(--color-accent)` — `#147187` |
| `--menu-radius` | `var(--radius-sm)` — `4px` |

## Variables of `styles/components/dialog.css`

| Variable | Value |
|---|---|
| `--dialog-surface` | `var(--color-surface)` — `#f9fafb` |
| `--dialog-footer` | `var(--color-surface-subtle)` — `#f1f3f6` |
| `--dialog-line` | `var(--color-line)` — `#c0c7d3` |
| `--dialog-rule` | `var(--color-line-subtle)` — `#dadee5` |
| `--dialog-content` | `var(--color-content-secondary)` — `#242529` |
| `--dialog-radius` | `var(--radius-xl)` — `8px` |
| `--dialog-shadow` | `var(--shadow-lg)` — `0 12px 32px rgb(0 0 0 / 0.14), 0 2px 6px rgb(0 0 0 / 0.08)` |
| `--dialog-width` | `28rem` |
| `--dialog-backdrop` | `var(--color-scrim)` — `rgb(0 0 0 / 0.4)` |

## Variables of `styles/components/message.css`

| Variable | Value |
|---|---|
| `--message-accent` | `var(--color-info)` — `#5f6198` |
| `--message-surface` | `var(--color-info-subtle)` — `#e2e2fa` |
| `--message-radius` | `var(--radius-lg)` — `6px` |
| `--message-accent` | `var(--color-success)` — `#49713f` |
| `--message-surface` | `var(--color-success-subtle)` — `#dfeadb` |
| `--message-accent` | `var(--color-warning)` — `#7e6813` |
| `--message-surface` | `var(--color-warning-subtle)` — `#faf2e6` |
| `--message-accent` | `var(--color-danger)` — `#b53e2e` |
| `--message-surface` | `var(--color-danger-subtle)` — `#fbdfd9` |

## Variables of `styles/components/toast.css`

| Variable | Value |
|---|---|
| `--toast-accent` | `var(--color-info)` — `#5f6198` |
| `--toast-surface` | `var(--color-surface-raised)` — `#f1f3f6` |
| `--toast-line` | `var(--color-line)` — `#c0c7d3` |
| `--toast-radius` | `var(--radius-lg)` — `6px` |
| `--toast-shadow` | `var(--shadow-md)` — `0 4px 12px rgb(0 0 0 / 0.1), 0 1px 3px rgb(0 0 0 / 0.08)` |
| `--toast-width` | `22.5rem` |
| `--toast-accent` | `var(--color-success)` — `#49713f` |
| `--btn-height` | `var(--control-height-sm)` — `1.5rem` |
| `--btn-padding` | `var(--space-2)` — `0.5rem` |
| `--btn-font-size` | `var(--font-size-sm)` — `0.875rem` |

## Variables of `styles/components/tabs.css`

| Variable | Value |
|---|---|
| `--tabs-line` | `var(--color-line)` — `#c0c7d3` |
| `--tabs-bar` | `var(--color-surface-subtle)` — `#f1f3f6` |
| `--tabs-content` | `var(--color-content-muted)` — `#58585a` |
| `--tabs-content-current` | `var(--color-content)` — `#242529` |
| `--tabs-count` | `var(--color-content-muted)` — `#58585a` |
| `--tabs-surface-current` | `var(--color-surface)` — `#f9fafb` |
| `--tabs-surface-hover` | `var(--color-surface-hover)` — `#dadee5` |
| `--tabs-height` | `2rem` |
| `--tabs-segment-height` | `var(--control-height-sm)` — `1.5rem` |
| `--tabs-segment-surface-current` | `var(--color-selection, var(--color-accent-subtle))` |

## Variables of `styles/components/tabbar.css`

| Variable | Value |
|---|---|
| `--tabbar-line` | `var(--color-line)` — `#c0c7d3` |
| `--tabbar-bar` | `var(--color-surface-subtle)` — `#f1f3f6` |
| `--tabbar-content` | `var(--color-content-muted)` — `#58585a` |
| `--tabbar-content-current` | `var(--color-content)` — `#242529` |
| `--tabbar-surface-current` | `var(--color-surface)` — `#f9fafb` |
| `--tabbar-surface-hover` | `var(--color-surface-hover)` — `#dadee5` |
| `--tabbar-surface-pressed` | `var(--color-surface-active)` — `#b1cdd2` |
| `--tabbar-height` | `2rem` |
| `--tabbar-tab-width` | `15rem` |

## Variables of `styles/components/trail.css`

| Variable | Value |
|---|---|
| `--trail-content` | `var(--color-content-muted)` — `#58585a` |
| `--trail-content-current` | `var(--color-content)` — `#242529` |
| `--link-content` | `var(--trail-content)` — `#58585a` |

## Variables of `styles/components/heading.css`

| Variable | Value |
|---|---|
| `--heading-content` | `var(--color-content)` — `#242529` |
| `--heading-count` | `var(--color-content-muted)` — `#58585a` |
| `--heading-icon` | `var(--color-content-muted)` — `#58585a` |

## Variables of `styles/components/section.css`

| Variable | Value |
|---|---|
| `--section-gap` | `var(--space-4)` — `1rem` |
| `--section-content` | `var(--color-content)` — `#242529` |
| `--section-text` | `var(--color-content-muted)` — `#58585a` |

## Variables of `styles/components/columns.css`

| Variable | Value |
|---|---|
| `--columns-gap` | `var(--space-8)` — `2rem` |
| `--columns-part-gap` | `var(--space-6)` — `1.5rem` |
| `--columns-start` | `1fr` |
| `--columns-end` | `1fr` |
| `--columns-start` | `2fr` |
| `--columns-end` | `3fr` |

## Variables of `styles/components/panel.css`

| Variable | Value |
|---|---|
| `--panel-surface` | `var(--color-surface-subtle)` — `#f1f3f6` |
| `--panel-line` | `var(--color-line-subtle)` — `#dadee5` |
| `--panel-radius` | `var(--radius-lg)` — `6px` |
| `--panel-content` | `var(--color-content)` — `#242529` |
| `--panel-muted` | `var(--color-content-muted)` — `#58585a` |

## Variables of `styles/components/card.css`

| Variable | Value |
|---|---|
| `--card-surface` | `var(--color-surface-subtle)` — `#f1f3f6` |
| `--card-line` | `var(--color-line-subtle)` — `#dadee5` |
| `--card-radius` | `var(--radius-lg)` — `6px` |
| `--card-content` | `var(--color-content)` — `#242529` |
| `--card-muted` | `var(--color-content-muted)` — `#58585a` |

## Variables of `styles/components/fold.css`

| Variable | Value |
|---|---|
| `--fold-content` | `var(--color-content)` — `#242529` |
| `--fold-muted` | `var(--color-content-muted)` — `#58585a` |
| `--fold-surface-hover` | `var(--color-surface-hover)` — `#dadee5` |
| `--fold-radius` | `var(--radius-sm)` — `4px` |

## Variables of `styles/components/badge.css`

| Variable | Value |
|---|---|
| `--badge-content` | `var(--color-content-muted)` — `#58585a` |
| `--badge-surface` | `transparent` |
| `--badge-line` | `var(--color-line)` — `#c0c7d3` |
| `--badge-height` | `1.25rem` |
| `--badge-content` | `var(--color-info)` — `#5f6198` |
| `--badge-surface` | `var(--color-info-subtle)` — `#e2e2fa` |
| `--badge-line` | `color-mix(in srgb, var(--color-info) 40%, var(--color-info-subtle))` |
| `--badge-content` | `var(--color-success)` — `#49713f` |
| `--badge-surface` | `var(--color-success-subtle)` — `#dfeadb` |
| `--badge-line` | `color-mix(in srgb, var(--color-success) 40%, var(--color-success-subtle))` |
| `--badge-content` | `var(--color-warning)` — `#7e6813` |
| `--badge-surface` | `var(--color-warning-subtle)` — `#faf2e6` |
| `--badge-line` | `color-mix(in srgb, var(--color-warning) 40%, var(--color-warning-subtle))` |
| `--badge-content` | `var(--color-danger)` — `#b53e2e` |
| `--badge-surface` | `var(--color-danger-subtle)` — `#fbdfd9` |
| `--badge-line` | `color-mix(in srgb, var(--color-danger) 40%, var(--color-danger-subtle))` |

## Variables of `styles/components/keyvalue.css`

| Variable | Value |
|---|---|
| `--keyvalue-line` | `var(--color-line-subtle)` — `#dadee5` |
| `--keyvalue-key` | `var(--color-content)` — `#242529` |
| `--keyvalue-note` | `var(--color-content-muted)` — `#58585a` |
| `--keyvalue-value` | `var(--color-content-secondary)` — `#242529` |
| `--keyvalue-measure` | `44rem` |

## Variables of `styles/components/table.css`

| Variable | Value |
|---|---|
| `--table-line` | `var(--color-line-subtle)` — `#dadee5` |
| `--table-line-head` | `var(--color-line)` — `#c0c7d3` |
| `--table-surface` | `var(--color-surface)` — `#f9fafb` |
| `--table-surface-hover` | `var(--color-surface-hover)` — `#dadee5` |
| `--table-surface-selected` | `var(--color-accent-subtle)` — `#b1cdd2` |
| `--table-head` | `var(--color-content-muted)` — `#58585a` |
| `--table-content` | `var(--color-content)` — `#242529` |
| `--table-muted` | `var(--color-content-muted)` — `#58585a` |
| `--table-row-height` | `var(--row-height-table)` — `1.75rem` |

## Variables of `styles/components/pagination.css`

| Variable | Value |
|---|---|
| `--pagination-content` | `var(--color-content-muted)` — `#58585a` |
| `--btn-height` | `var(--control-height-sm)` — `1.5rem` |
| `--btn-padding` | `var(--space-2)` — `0.5rem` |
| `--btn-font-size` | `var(--font-size-sm)` — `0.875rem` |

## Variables of `styles/components/emptystate.css`

| Variable | Value |
|---|---|
| `--emptystate-content` | `var(--color-content)` — `#242529` |
| `--emptystate-text` | `var(--color-content-muted)` — `#58585a` |
| `--emptystate-icon` | `var(--color-content-muted)` — `#58585a` |
| `--emptystate-line` | `var(--color-line)` — `#c0c7d3` |
| `--emptystate-icon` | `var(--color-danger)` — `#b53e2e` |
| `--btn-height` | `var(--control-height-sm)` — `1.5rem` |
| `--btn-padding` | `var(--space-2)` — `0.5rem` |
| `--btn-font-size` | `var(--font-size-sm)` — `0.875rem` |

## Variables of `styles/components/loading.css`

| Variable | Value |
|---|---|
| `--loading-surface` | `var(--color-surface-hover)` — `#dadee5` |
| `--loading-row-height` | `var(--row-height)` — `1.625rem` |

## Variables of `styles/components/row.css`

| Variable | Value |
|---|---|
| `--row-line` | `var(--color-line-subtle)` — `#dadee5` |
| `--row-card-surface` | `var(--color-surface-subtle)` — `#f1f3f6` |
| `--row-card-line` | `var(--color-line-subtle)` — `#dadee5` |
| `--row-name` | `var(--color-content)` — `#242529` |
| `--row-content` | `var(--color-content-secondary)` — `#242529` |
| `--row-muted` | `var(--color-content-muted)` — `#58585a` |
| `--row-tag-line` | `var(--color-line)` — `#c0c7d3` |
| `--row-surface-hover` | `var(--color-surface-hover)` — `#dadee5` |
| `--row-surface-current` | `var(--color-accent-subtle)` — `#b1cdd2` |
| `--row-line-current` | `var(--color-accent)` — `#147187` |
| `--row-radius` | `var(--radius-sm)` — `4px` |
| `--row-min-height` | `var(--row-height)` — `1.625rem` |

## Variables of `styles/components/library.css`

| Variable | Value |
|---|---|
| `--library-line-head` | `var(--color-line)` — `#c0c7d3` |
| `--library-head` | `var(--color-content-muted)` — `#58585a` |
| `--library-columns` | `1.75rem 1.5rem minmax(0, 1fr) 9.5rem 4.5rem` |
| `--library-gap` | `var(--space-3)` — `0.75rem` |
| `--library-card-width` | `15rem` |

## Variables of `styles/components/librarybar.css`

| Variable | Value |
|---|---|
| `--librarybar-line` | `var(--color-line)` — `#c0c7d3` |
| `--librarybar-surface` | `var(--color-surface-subtle)` — `#f1f3f6` |
| `--librarybar-content` | `var(--color-content-muted)` — `#58585a` |
| `--librarybar-content-checked` | `var(--color-selection-content, var(--color-content))` |
| `--librarybar-surface-checked` | `var(--color-selection, var(--color-accent-subtle))` |
| `--librarybar-radius` | `5px` |

## Variables of `styles/components/divider.css`

| Variable | Value |
|---|---|
| `--divider-line` | `var(--color-line)` — `#c0c7d3` |
| `--divider-line` | `var(--color-accent)` — `#147187` |

## Variables of `styles/components/pane.css`

| Variable | Value |
|---|---|
| `--pane-width` | `100%` |
| `--pane-line` | `var(--color-line)` — `#c0c7d3` |
| `--pane-content` | `var(--color-content)` — `#242529` |
| `--pane-text` | `var(--color-content-secondary)` — `#242529` |
| `--pane-muted` | `var(--color-content-muted)` — `#58585a` |
| `--pane-chip-line` | `var(--color-line)` — `#c0c7d3` |

## Variables of `styles/components/picker.css`

| Variable | Value |
|---|---|
| `--picker-width` | `18rem` |
| `--picker-list-height` | `15rem` |
| `--picker-content` | `var(--color-content)` — `#242529` |
| `--picker-muted` | `var(--color-content-muted)` — `#58585a` |
| `--picker-line` | `var(--color-line)` — `#c0c7d3` |
| `--picker-field-line` | `var(--color-line-strong)` — `#73829d` |
| `--picker-surface` | `var(--color-surface-inset)` — `#f9fafb` |

## Variables of `styles/components/sortable.css`

| Variable | Value |
|---|---|
| `--sortable-line` | `var(--color-line-subtle)` — `#dadee5` |
| `--sortable-content` | `var(--color-content)` — `#242529` |
| `--sortable-muted` | `var(--color-content-muted)` — `#58585a` |
| `--sortable-surface-drag` | `var(--color-surface-active)` — `#b1cdd2` |
| `--sortable-height` | `var(--row-height-table)` — `1.75rem` |

## Variables of `styles/components/tagrow.css`

| Variable | Value |
|---|---|
| `--tagrow-name` | `var(--color-content)` — `#242529` |
| `--tagrow-muted` | `var(--color-content-muted)` — `#58585a` |

## Variables of `styles/components/ruleslist.css`

| Variable | Value |
|---|---|
| `--ruleslist-gap` | `var(--space-3)` — `0.75rem` |
| `--ruleslist-lead` | `var(--color-content-muted)` — `#58585a` |

## Variables of `styles/components/titlebar.css`

| Variable | Value |
|---|---|
| `--titlebar-height` | `2.25rem` |
| `--titlebar-surface` | `var(--color-surface-strong)` — `#f1f3f6` |
| `--titlebar-line` | `var(--color-line)` — `#c0c7d3` |
| `--titlebar-content` | `var(--color-content)` — `#242529` |
| `--titlebar-muted` | `var(--color-content-muted)` — `#58585a` |

## Variables of `styles/components/sidebar.css`

| Variable | Value |
|---|---|
| `--sidebar-width` | `15.5rem` |
| `--sidebar-width-folded` | `2.75rem` |
| `--sidebar-surface` | `var(--color-surface-subtle)` — `#f1f3f6` |
| `--sidebar-line` | `var(--color-line)` — `#c0c7d3` |
| `--sidebar-guide` | `var(--color-line)` — `#c0c7d3` |
| `--sidebar-content` | `var(--color-content)` — `#242529` |
| `--sidebar-content-current` | `var(--color-selection-content, var(--color-content))` |
| `--sidebar-muted` | `var(--color-content-muted)` — `#58585a` |
| `--sidebar-surface-hover` | `var(--color-surface-hover)` — `#dadee5` |
| `--sidebar-surface-current` | `var(--color-selection, var(--color-accent-subtle))` |
| `--sidebar-item-height` | `var(--row-height)` — `1.625rem` |
| `--sidebar-radius` | `var(--radius-sm)` — `4px` |

## Variables of `styles/components/shell.css`

| Variable | Value |
|---|---|
| `--shell-surface` | `var(--color-surface)` — `#f9fafb` |
| `--shell-line` | `var(--color-line)` — `#c0c7d3` |
| `--shell-gutter` | `1.5rem` |
| `--shell-gutter-top` | `1.25rem` |
| `--shell-gutter-phone` | `0.75rem` |
| `--shell-gutter-phone-top` | `0.875rem` |
| `--shell-gap` | `var(--space-6)` — `1.5rem` |
| `--shell-side-width` | `248px` |
| `--shell-pane-width` | `336px` |
| `--shell-side-drawn` | `min(var(--shell-side-width), max(200px, calc(100vw - 360px)))` |
| `--shell-pane-drawn` | `max(0px, min(var(--shell-pane-width), 50vw, calc(100vw - var(--shell-side-drawn) - 360px)))` |
| `--shell-status-height` | `1.75rem` |
| `--shell-status-surface` | `var(--color-surface-strong)` — `#f1f3f6` |
| `--shell-drawer-width` | `18.75rem` |
| `--shell-backdrop` | `var(--color-scrim)` — `rgb(0 0 0 / 0.4)` |
| `--shell-footer-content` | `var(--color-content-muted)` — `#58585a` |
| `--shell-footer-content-hover` | `var(--color-content)` — `#242529` |
| `--shell-side-drawn` | `min(var(--shell-side-width), max(200px, calc(100vw - 640px)))` |
| `--shell-side-drawn` | `44px` |
| `--sidebar-width` | `var(--shell-side-drawn)` — `44px` |

## Variables of `styles/components/bottombar.css`

| Variable | Value |
|---|---|
| `--bottombar-height` | `3.5rem` |
| `--bottombar-surface` | `var(--color-surface-strong)` — `#f1f3f6` |
| `--bottombar-line` | `var(--color-line)` — `#c0c7d3` |
| `--bottombar-content` | `var(--color-content-muted)` — `#58585a` |
| `--bottombar-content-current` | `var(--color-accent)` — `#147187` |

## Variables of `styles/components/palette.css`

| Variable | Value |
|---|---|
| `--palette-width` | `40rem` |
| `--palette-surface` | `var(--color-surface-raised)` — `#f1f3f6` |
| `--palette-line` | `var(--color-line)` — `#c0c7d3` |
| `--palette-content` | `var(--color-content)` — `#242529` |
| `--palette-muted` | `var(--color-content-muted)` — `#58585a` |
| `--palette-surface-selected` | `var(--color-surface-hover)` — `#dadee5` |
| `--palette-backdrop` | `var(--color-scrim)` — `rgb(0 0 0 / 0.4)` |

## Variables of `styles/components/mode.css`

| Variable | Value |
|---|---|
| `--mode-line` | `var(--color-line)` — `#c0c7d3` |
| `--mode-surface` | `var(--color-surface-subtle)` — `#f1f3f6` |
| `--mode-content` | `var(--color-content-muted)` — `#58585a` |
| `--mode-content-checked` | `var(--color-content)` — `#242529` |
| `--mode-surface-checked` | `var(--color-accent-subtle)` — `#b1cdd2` |
| `--mode-icon-checked` | `var(--color-accent)` — `#147187` |
| `--mode-radius` | `5px` |
| `--mode-thumb-width` | `10rem` |
| `--mode-thumb-height` | `4.5rem` |

## Variables of `styles/components/swatch.css`

| Variable | Value |
|---|---|
| `--swatch-surface` | `var(--color-surface)` — `#f9fafb` |
| `--swatch-content` | `var(--color-content)` — `#242529` |
| `--swatch-accent` | `var(--color-accent)` — `#147187` |
| `--swatch-line` | `var(--color-line)` — `#c0c7d3` |

## Variables of `styles/components/themeselect.css`

| Variable | Value |
|---|---|
| `--themeselect-label` | `var(--color-content)` — `#242529` |
| `--themeselect-help` | `var(--color-content-muted)` — `#58585a` |
| `--themeselect-width` | `16rem` |
| `--themeselect-height` | `20rem` |

## Variables of `styles/components/clipboard.css`

| Variable | Value |
|---|---|
| `--clipboard-value` | `var(--color-content)` — `#242529` |
| `--clipboard-surface` | `var(--color-surface-subtle)` — `#f1f3f6` |
| `--clipboard-done` | `var(--color-success)` — `#49713f` |

## Variables of `styles/components/colorpicker.css`

| Variable | Value |
|---|---|
| `--colorpicker-size` | `1.75rem` |
| `--colorpicker-ring` | `var(--color-accent)` — `#147187` |

## Variables of `styles/components/workpodcard.css`

| Variable | Value |
|---|---|
| `--workpodcard-surface` | `var(--color-surface-subtle)` — `#f1f3f6` |
| `--workpodcard-line` | `var(--color-line-subtle)` — `#dadee5` |
| `--workpodcard-content` | `var(--color-content)` — `#242529` |
| `--workpodcard-name` | `var(--color-content)` — `#242529` |
| `--workpodcard-muted` | `var(--color-content-muted)` — `#58585a` |
| `--workpodcard-surface-hover` | `var(--color-surface-hover)` — `#dadee5` |
| `--workpodcard-rule` | `4px` |

## Variables of `styles/components/workspaceboard.css`

| Variable | Value |
|---|---|
| `--workspaceboard-gap` | `var(--space-4)` — `1rem` |
| `--workspaceboard-line` | `var(--color-line)` — `#c0c7d3` |

## Variables of `styles/components/mark.css`

| Variable | Linkwy Light | Linkwy Dark |
|---|---|---|
| `--mark-light` | `inline-flex` | `none` |
| `--mark-dark` | `none` | `inline-flex` |

## Variables of `styles/components/iconpicker.css`

| Variable | Value |
|---|---|
| `--iconpicker-cell` | `2rem` |
| `--iconpicker-height` | `11.5rem` |
| `--iconpicker-line` | `var(--color-line)` — `#c0c7d3` |
| `--iconpicker-content` | `var(--color-content)` — `#242529` |
| `--iconpicker-muted` | `var(--color-content-muted)` — `#58585a` |
| `--iconpicker-ring` | `var(--color-accent)` — `#147187` |
| `--iconpicker-field-line` | `var(--color-line-strong)` — `#73829d` |

## Variables of `styles/components/markdown.css`

| Variable | Value |
|---|---|
| `--markdown-content` | `var(--color-content-secondary)` — `#242529` |
| `--markdown-strong` | `var(--color-content)` — `#242529` |
| `--markdown-muted` | `var(--color-content-muted)` — `#58585a` |
| `--markdown-line` | `var(--color-line)` — `#c0c7d3` |
| `--markdown-rule` | `var(--color-line-subtle)` — `#dadee5` |
| `--markdown-inset` | `var(--color-surface-inset)` — `#f9fafb` |
| `--markdown-chip` | `var(--color-surface-subtle)` — `#f1f3f6` |

## Variables of `styles/components/editor.css`

| Variable | Value |
|---|---|
| `--editor-surface` | `var(--color-surface-inset)` — `#f9fafb` |
| `--editor-line` | `var(--color-line)` — `#c0c7d3` |
| `--editor-content` | `var(--color-content-secondary)` — `#242529` |

## Variables of `styles/components/note.css`

| Variable | Value |
|---|---|
| `--note-toc-width` | `13rem` |
| `--note-content` | `var(--color-content)` — `#242529` |
| `--note-muted` | `var(--color-content-muted)` — `#58585a` |
| `--note-line` | `var(--color-line)` — `#c0c7d3` |
| `--note-measure` | `44rem` |
| `--note-leading` | `var(--line-height-text)` — `1.5` |
| `--note-source-leading` | `var(--line-height-code)` — `1.6` |
| `--note-h1` | `var(--font-size-h1)` — `1.5rem` |
| `--note-h2` | `var(--font-size-h2)` — `1.25rem` |
| `--note-h3` | `var(--font-size-h3)` — `1.125rem` |
| `--note-h4` | `var(--font-size-h4)` — `1rem` |
| `--note-code-edge` | `var(--color-line)` — `#c0c7d3` |
| `--note-code-surface` | `var(--color-surface-inset)` — `#f9fafb` |
| `--note-measure` | `44rem` |
| `--note-measure` | `36rem` |
| `--note-measure` | `56rem` |
| `--note-measure` | `100%` |
| `--note-leading` | `var(--line-height-text)` — `1.5` |
| `--note-source-leading` | `var(--line-height-code)` — `1.6` |
| `--note-leading` | `calc(var(--line-height-text) * 0.875)` |
| `--note-source-leading` | `calc(var(--line-height-code) * 0.875)` |
| `--note-leading` | `calc(var(--line-height-text) * 1.25)` |
| `--note-source-leading` | `calc(var(--line-height-code) * 1.25)` |
| `--note-h1` | `var(--font-size-h1)` — `1.5rem` |
| `--note-h2` | `var(--font-size-h2)` — `1.25rem` |
| `--note-h3` | `var(--font-size-h3)` — `1.125rem` |
| `--note-h4` | `var(--font-size-h4)` — `1rem` |
| `--note-h1` | `calc(var(--font-size-h1) * 0.875)` |
| `--note-h2` | `calc(var(--font-size-h2) * 0.875)` |
| `--note-h3` | `calc(var(--font-size-h3) * 0.875)` |
| `--note-h4` | `calc(var(--font-size-h4) * 0.875)` |
| `--note-h1` | `calc(var(--font-size-h1) * 1.25)` |
| `--note-h2` | `calc(var(--font-size-h2) * 1.25)` |
| `--note-h3` | `calc(var(--font-size-h3) * 1.25)` |
| `--note-h4` | `calc(var(--font-size-h4) * 1.25)` |
| `--note-code-edge` | `var(--color-line)` — `#c0c7d3` |
| `--note-code-surface` | `var(--color-surface-inset)` — `#f9fafb` |
| `--note-code-edge` | `transparent` |
| `--note-code-surface` | `var(--color-surface)` — `#f9fafb` |

## Variables of `styles/components/creator.css`

| Variable | Value |
|---|---|
| `--creator-width` | `52rem` |
| `--creator-content` | `var(--color-content)` — `#242529` |
| `--creator-muted` | `var(--color-content-muted)` — `#58585a` |
| `--creator-line` | `var(--color-line-subtle)` — `#dadee5` |
| `--creator-surface` | `var(--color-surface-subtle)` — `#f1f3f6` |
| `--creator-step` | `var(--color-surface-active)` — `#b1cdd2` |
| `--creator-step-done` | `var(--color-accent)` — `#147187` |

## Hooks

A hook is a class a component always carries; its variants, sizes and parts are attributes.

| Class | Attributes | File |
|---|---|---|
| `.lw-icon` | `data-color`: —; `data-emoji`: —; `data-size`: `sm`, `lg` | `styles/components/icon.css` |
| `.lw-button` | `data-part`: `icon`, `spinner`; `data-size`: `small`, `large`, `square`; `data-variant`: `accent`, `danger`, `ghost` | `styles/components/button.css` |
| `.lw-link` | `data-part`: `icon`; `data-variant`: `inline` | `styles/components/link.css` |
| `.lw-checkbox` | `data-part`: `error` | `styles/components/field.css` |
| `.lw-field` | `data-part`: `control`, `choice`, `label`, `optional`, `help`, `error`; `data-size`: `short`, `medium` | `styles/components/field.css` |
| `.lw-textarea` | `data-part`: `control` | `styles/components/textarea.css` |
| `.lw-select` | `data-part`: `choice`, `control`, `icon` | `styles/components/select.css` |
| `.lw-checkbox` | `data-part`: `control`, `text`, `label`, `help` | `styles/components/checkbox.css` |
| `.lw-switch` | `data-part`: `text`, `label`, `help` | `styles/components/checkbox.css` |
| `.lw-switch` | `data-part`: `control` | `styles/components/switch.css` |
| `.lw-fileupload` | `data-part`: `control` | `styles/components/fileupload.css` |
| `.lw-autocomplete` | `data-part`: `choice`, `list`, `empty` | `styles/components/combobox.css` |
| `.lw-combobox` | `data-part`: `choice`, `control`, `search`, `icon`, `list`, `empty` | `styles/components/combobox.css` |
| `.lw-autocomplete` | `data-part`: `control` | `styles/components/autocomplete.css` |
| `.lw-form` | `data-part`: `summary`, `summary-title`, `actions` | `styles/components/form.css` |
| `.lw-dropdown` | `data-align`: `end`; `data-part`: `panel`; `data-placed`: — | `styles/components/dropdown.css` |
| `.lw-picker` | `data-part`: `panel` | `styles/components/dropdown.css` |
| `.lw-icon` | `data-part`: `item`; `data-variant`: `danger` | `styles/components/menu.css` |
| `.lw-menu` | `data-part`: `item`, `check`, `separator`, `icon`; `data-variant`: `danger` | `styles/components/menu.css` |
| `.lw-dialog` | `data-part`: `title`, `text`, `actions`; `data-shortcut-sheet`: — | `styles/components/dialog.css` |
| `.lw-form` | `data-part`: `text`, `actions` | `styles/components/dialog.css` |
| `.lw-confirm` | `data-part`: `actions` | `styles/components/confirm.css` |
| `.lw-message` | `data-part`: `icon`, `text`, `title`; `data-variant`: `success`, `warning`, `danger` | `styles/components/message.css` |
| `.lw-button` | — | `styles/components/toast.css` |
| `.lw-toast` | `data-for`: `info`, `success`; `data-part`: `icon`, `text`, `action`; `data-variant`: `success`, `info` | `styles/components/toast.css` |
| `.lw-toasts` | — | `styles/components/toast.css` |
| `.lw-tabs` | `data-part`: `tab`, `count`; `data-variant`: `segmented` | `styles/components/tabs.css` |
| `.lw-tabbar` | `data-part`: `tabs`, `tab`, `link`, `close`, `new`, `label`, `icon`; `data-variant`: `list` | `styles/components/tabbar.css` |
| `.lw-link` | — | `styles/components/trail.css` |
| `.lw-trail` | `data-part`: `separator`, `current` | `styles/components/trail.css` |
| `.lw-heading` | `data-part`: `row`, `title`, `icon`, `count`, `actions`; `data-variant`: `segmented` | `styles/components/heading.css` |
| `.lw-tabs` | `data-part`: `actions`; `data-variant`: `segmented` | `styles/components/heading.css` |
| `.lw-section` | `data-part`: `title`, `text`, `body` | `styles/components/section.css` |
| `.lw-columns` | `data-part`: `start`, `end`; `data-variant`: `wide-end` | `styles/components/columns.css` |
| `.lw-panel` | `data-part`: `head`, `title`, `icon`, `count`, `more`, `body` | `styles/components/panel.css` |
| `.lw-card` | `data-part`: `head`, `title`, `text`, `body` | `styles/components/card.css` |
| `.lw-keyvalue` | `data-part`: `body` | `styles/components/card.css` |
| `.lw-table` | `data-part`: `body` | `styles/components/card.css` |
| `.lw-fold` | `data-part`: `marker`, `count`, `body` | `styles/components/fold.css` |
| `.lw-badge` | `data-variant`: `info`, `success`, `warning`, `danger` | `styles/components/badge.css` |
| `.lw-icon` | — | `styles/components/badge.css` |
| `.lw-keyvalue` | `data-part`: `row`, `key`, `note`, `value`; `data-variant`: `mono`; `data-width`: `measure` | `styles/components/keyvalue.css` |
| `.lw-emptystate` | `data-part`: `empty` | `styles/components/table.css` |
| `.lw-icon` | `data-part`: `sort` | `styles/components/table.css` |
| `.lw-table` | `data-align`: `end`; `data-highlight`: —; `data-part`: `hidden`, `empty`, `actions`, `sort`, `handle`; `data-variant`: `mono`, `muted` | `styles/components/table.css` |
| `.lw-button` | — | `styles/components/pagination.css` |
| `.lw-pagination` | `data-part`: `summary`, `steps` | `styles/components/pagination.css` |
| `.lw-button` | `data-part`: `action` | `styles/components/emptystate.css` |
| `.lw-card` | — | `styles/components/emptystate.css` |
| `.lw-emptystate` | `data-part`: `icon`, `title`, `text`, `action`; `data-variant`: `failed` | `styles/components/emptystate.css` |
| `.lw-loading` | `data-part`: `row`, `mark`, `line` | `styles/components/loading.css` |
| `.lw-row` | `data-mode`: `list`, `cards`; `data-part`: `select`, `icon`, `text`, `name`, `description`, `meta`, `tags`, `tag`, `mark`, `more`, `site`, `actions`, `pinned`, `hidden`, `header`; `data-type`: `header` | `styles/components/row.css` |
| `.lw-library` | `data-mode`: `cards`, `list`; `data-part`: `head`, `select`, `site`, `rows`, `icon`; `data-type`: `header` | `styles/components/library.css` |
| `.lw-pagination` | — | `styles/components/library.css` |
| `.lw-row` | `data-mode`: `cards`; `data-part`: `head`, `site`, `select`, `icon`; `data-type`: `header` | `styles/components/library.css` |
| `.lw-selection` | `data-part`: `select`, `icon` | `styles/components/library.css` |
| `.lw-librarybar` | `data-part`: `modes`, `legend`, `mode`, `details` | `styles/components/librarybar.css` |
| `.lw-divider` | `data-divider`: `down`; `data-dragging`: —; `data-part`: `grip`, `value`; `data-reverse`: — | `styles/components/divider.css` |
| `.lw-shell` | `data-folded`: —; `data-key`: `lw-sidebar-width`, `lw-pane-width`; `data-pane`: —; `data-sidebar`: — | `styles/components/divider.css` |
| `.lw-markdown` | — | `styles/components/pane.css` |
| `.lw-pane` | `data-focus-origin`: `keyboard`; `data-pane-tabs`: —; `data-part`: `head`, `item`, `icon`, `title`, `site`, `description`, `facts`, `fact`, `none`, `chip`, `mark`, `actions`, `delete`, `reading`; `data-standalone`: — | `styles/components/pane.css` |
| `.lw-picker` | `data-depth`: `1`, `2`, `3`, `4`; `data-part`: `title`, `filter`, `search`, `options`, `option`, `mark`, `nomatch`, `actions` | `styles/components/picker.css` |
| `.lw-sortable` | `data-dragging`: —; `data-part`: `item`, `handle`, `icon`, `label`, `note`; `data-sortable-item`: — | `styles/components/sortable.css` |
| `.lw-table` | `data-dragging`: —; `data-part`: `handle`; `data-sortable-item`: — | `styles/components/sortable.css` |
| `.lw-tagrow` | `data-part`: `mark`, `text`, `name`, `description` | `styles/components/tagrow.css` |
| `.lw-ruleslist` | `data-part`: `lead` | `styles/components/ruleslist.css` |
| `.lw-icon` | `data-part`: `brand` | `styles/components/titlebar.css` |
| `.lw-titlebar` | `data-part`: `brand`, `search`, `shortcut`, `space`, `menu`, `tabs`, `label` | `styles/components/titlebar.css` |
| `.lw-icon` | `data-folded`: —; `data-part`: `link`, `icon`, `twist`, `foot-row`; `data-sidebar-fold`: — | `styles/components/sidebar.css` |
| `.lw-link` | `data-folded`: —; `data-part`: `foot-row`, `link`, `foot` | `styles/components/sidebar.css` |
| `.lw-mode` | `data-folded`: —; `data-part`: `foot-row` | `styles/components/sidebar.css` |
| `.lw-sidebar` | `data-folded`: —; `data-part`: `head`, `link`, `twist`, `new`, `more`, `places`, `items`, `children`, `item`, `icon`, `label`, `count`, `title`, `section`, `opened`, `closed`, `foot`, `foot-row`, `space`; `data-sidebar-fold`: — | `styles/components/sidebar.css` |
| `.lw-bottombar` | `data-part`: `backdrop` | `styles/components/shell.css` |
| `.lw-shell` | `data-drawer`: `open`; `data-folded`: —; `data-note-preview`: —; `data-pane`: —; `data-pane-region`: —; `data-part`: `column`, `skip`, `backdrop`, `main`, `footer`, `links`, `pane`, `pane-none`, `close`, `menu`; `data-sidebar`: — | `styles/components/shell.css` |
| `.lw-sidebar` | `data-drawer`: `open`; `data-part`: `close`, `menu` | `styles/components/shell.css` |
| `.lw-titlebar` | `data-desktop`: `darwin`, `windows`; `data-part`: `close`, `menu` | `styles/components/shell.css` |
| `.lw-bottombar` | `data-part`: `item`, `add` | `styles/components/bottombar.css` |
| `.lw-dropdown` | `data-part`: `add` | `styles/components/bottombar.css` |
| `.lw-palette` | `data-part`: `label`, `field`, `shortcut`, `results`, `hint`, `group`, `group-title`, `result`, `icon`, `name`, `meta` | `styles/components/palette.css` |
| `.lw-icon` | `data-part`: `option` | `styles/components/mode.css` |
| `.lw-mode` | `data-mode`: `light`, `dark`, `system`; `data-part`: `legend`, `label`, `option`, `name`, `check`, `note`, `thumb`; `data-size`: `compact`, `thumbnails` | `styles/components/mode.css` |
| `.lw-swatch` | — | `styles/components/swatch.css` |
| `.lw-dropdown` | `data-part`: `panel` | `styles/components/themeselect.css` |
| `.lw-themeselect` | `data-part`: `label`, `help`, `row`, `current`, `panel`, `new` | `styles/components/themeselect.css` |
| `.lw-clipboard` | `data-part`: `value`, `done` | `styles/components/clipboard.css` |
| `.lw-colorpicker` | `data-part`: `legend`, `swatches`, `label`, `swatch`, `mark` | `styles/components/colorpicker.css` |
| `.lw-icon` | `data-part`: `mark` | `styles/components/colorpicker.css` |
| `.lw-workpodcard` | `data-part`: `head`, `title`, `icon`, `count`, `actions`, `pinned`, `hidden`, `handle`, `body`, `group`, `line`, `site`, `more`, `header`, `name`, `empty`, `select`, `meta`, `date`; `data-size`: `full`, `1_4`, `1_3`; `data-variant`: `row` | `styles/components/workpodcard.css` |
| `.lw-workspaceboard` | `data-dragging`: —; `data-part`: `cards`, `slot`; `data-size`: `1_4`, `1_3`, `2_3`, `3_4`, `full`; `data-variant`: `board`, `list` | `styles/components/workspaceboard.css` |
| `.lw-mark` | `data-for`: `light`, `dark` | `styles/components/mark.css` |
| `.lw-iconpicker` | `data-part`: `legend`, `filter`, `option`, `nomatch`, `body`, `fold`, `now`, `change`, `now-icon`, `now-words`, `now-from`, `recent`, `recent-title`, `recent-items`, `recent-item`, `emoji`, `help`, `search`, `grid`, `label`, `none`, `count`, `preview`, `preview-icon` | `styles/components/iconpicker.css` |
| `.lw-markdown` | `data-outside`: — | `styles/components/markdown.css` |
| `.lw-editor` | `data-part`: `label`, `source`; `data-stylesheet`: — | `styles/components/editor.css` |
| `.lw-note` | `data-stylesheet`: — | `styles/components/editor.css` |
| `.lw-icon` | `data-part`: `chip`, `saved`; `data-state`: `saving`, `failed` | `styles/components/note.css` |
| `.lw-markdown` | — | `styles/components/note.css` |
| `.lw-note` | `data-autosave`: —; `data-note-preview`: —; `data-note-width`: `wide`, `full`; `data-part`: `head`, `row`, `title`, `actions`, `meta`, `chips`, `chip`, `mark`, `layout`, `toc`, `title-field`, `saved`, `save`, `error`, `form`, `hidden`, `title-label`; `data-state`: `saving`, `failed` | `styles/components/note.css` |
| `.lw-pane` | — | `styles/components/note.css` |
| `.lw-button` | `data-part`: `bar`; `data-variant`: `accent` | `styles/components/creator.css` |
| `.lw-checkbox` | `data-part`: `template`, `control`, `text` | `styles/components/creator.css` |
| `.lw-creator` | `data-done`: —; `data-folded`: —; `data-part`: `brand`, `steps`, `title`, `lead`, `groups`, `group`, `group-head`, `group-box`, `group-name`, `group-desc`, `group-count`, `templates`, `template`, `control`, `icon`, `text`, `rules`, `bar`, `total`, `space`, `marker`, `group-text`, `body`; `data-variant`: `accent` | `styles/components/creator.css` |
| `.lw-fold` | `data-folded`: —; `data-part`: `group`, `marker`, `body` | `styles/components/creator.css` |

## Object colours

An object's colour is `data-color` on its markup; what stands under it reads `--object-color`.

`gray`, `lightgray`, `darkgray`, `black`, `red`, `green`, `teal`, `blue`, `yellow`, `orange`, `purple`, `pink`, `brown`

## Icons

The 91 icons of the Linkwy pack. A file of this name in the pack in use replaces the drawing.

`activate`, `arrow-down-a-z`, `arrowdown`, `arrowleft`, `arrowup`, `arrowupdown`, `audio`, `book`, `book-open`, `breadcrumbs-arrow`, `calendar`, `calendar-arrow-down`, `calendar-arrow-up`, `catalog`, `certificate`, `check`, `checkcheck`, `clipboard`, `close`, `console`, `cron`, `danger`, `darktheme`, `dashboard`, `database`, `development`, `document`, `download`, `dropdown-arrow`, `edit`, `ellipsis-horizontal`, `external`, `file`, `filter-plus`, `folder-open`, `font`, `globe`, `image`, `images`, `import`, `info`, `json`, `king`, `license`, `lighttheme`, `link`, `list-minus`, `lock`, `log`, `logo`, `logo-reverse`, `logout`, `makefile`, `menu`, `next`, `nodata`, `note`, `pdf`, `pin`, `pin-slash`, `plus`, `previous`, `profile`, `readme`, `refresh`, `rotate`, `save`, `search`, `setting`, `sortable`, `stacks`, `stream`, `success`, `svg`, `table`, `tag`, `text`, `toggleleft`, `toml`, `trash`, `tune`, `users`, `verified-user`, `video`, `view-list`, `warning`, `workpod`, `workspace`, `xml`, `yaml`, `zip`
