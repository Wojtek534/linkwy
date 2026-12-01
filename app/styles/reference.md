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
| `--color-neutral-50` | `#fefefe` |
| `--color-neutral-75` | `#fdfdfe` |
| `--color-neutral-100` | `#fcfcfe` |
| `--color-neutral-150` | `#fafafd` |
| `--color-neutral-175` | `#f4f5fa` |
| `--color-neutral-200` | `#edeef7` |
| `--color-neutral-250` | `#e7e8f4` |
| `--color-neutral-300` | `#e0e1f1` |
| `--color-neutral-350` | `#cccde0` |
| `--color-neutral-700` | `#212847` |
| `--color-neutral-750` | `#1b2533` |
| `--color-neutral-800` | `#131b29` |
| `--color-neutral-850` | `#111927` |
| `--color-neutral-870` | `#0b111f` |
| `--color-neutral-900` | `#060c17` |
| `--color-neutral-925` | `#040813` |
| `--color-neutral-950` | `#030712` |
| `--color-slate-200` | `#e2e8f0` |
| `--color-slate-300` | `#cbd5e1` |
| `--color-slate-400` | `#94a3b8` |
| `--color-slate-500` | `#64748b` |
| `--color-slate-600` | `#475569` |
| `--color-slate-800` | `#1f2937` |
| `--color-slate-900` | `#111827` |
| `--color-brand-400` | `#1a8da8` |
| `--color-brand-500` | `#147187` |
| `--color-brand-600` | `#0e5a6a` |
| `--color-gray-100` | `#e5e5e5` |
| `--color-gray-300` | `#c5c5c5` |
| `--color-gray-600` | `#959595` |
| `--color-gray-900` | `#4b4b4b` |
| `--color-red-300` | `#ff6b6b` |
| `--color-red-500` | `#c41e3a` |
| `--color-red-700` | `#8b0000` |
| `--color-green-300` | `#90ee90` |
| `--color-green-500` | `#50c878` |
| `--color-green-700` | `#006400` |
| `--color-blue-300` | `#4d73b6` |
| `--color-blue-500` | `#1c50b7` |
| `--color-blue-700` | `#14387f` |
| `--color-yellow-300` | `#fabc0c` |
| `--color-yellow-500` | `#e49b0f` |
| `--color-yellow-700` | `#b8860b` |
| `--color-purple-300` | `#e6e6fa` |
| `--color-purple-500` | `#702963` |
| `--color-purple-700` | `#4b0082` |
| `--color-orange-300` | `#ffb347` |
| `--color-orange-500` | `#ffa500` |
| `--color-orange-700` | `#cc7722` |
| `--color-teal-300` | `#4da6a6` |
| `--color-teal-500` | `#006666` |
| `--color-teal-700` | `#003d3d` |
| `--color-brown-300` | `#c4a484` |
| `--color-brown-500` | `#964b00` |
| `--color-brown-700` | `#654321` |
| `--color-pink-300` | `#f9a8d4` |
| `--color-pink-500` | `#ec4899` |
| `--color-pink-700` | `#be185d` |

## Variables of `styles/tokens/semantic.css`

| Variable | Linkwy Light | Linkwy Dark |
|---|---|---|
| `--color-surface` | `var(--color-neutral-50)` — `#fefefe` | `var(--color-neutral-950)` — `#030712` |
| `--color-surface-subtle` | `var(--color-neutral-100)` — `#fcfcfe` | `var(--color-neutral-925)` — `#040813` |
| `--color-surface-raised` | `var(--color-neutral-150)` — `#fafafd` | `var(--color-neutral-900)` — `#060c17` |
| `--color-surface-inset` | `var(--color-neutral-75)` — `#fdfdfe` | `var(--color-neutral-850)` — `#111927` |
| `--color-surface-hover` | `var(--color-neutral-200)` — `#edeef7` | `var(--color-neutral-870)` — `#0b111f` |
| `--color-surface-active` | `var(--color-neutral-250)` — `#e7e8f4` | `var(--color-neutral-850)` — `#111927` |
| `--color-content` | `var(--color-slate-900)` — `#111827` | `var(--color-neutral-75)` — `#fdfdfe` |
| `--color-content-secondary` | `var(--color-slate-800)` — `#1f2937` | `var(--color-slate-200)` — `#e2e8f0` |
| `--color-content-muted` | `var(--color-slate-600)` — `#475569` | `var(--color-slate-300)` — `#cbd5e1` |
| `--color-content-disabled` | `var(--color-slate-500)` — `#64748b` | `var(--color-slate-400)` — `#94a3b8` |
| `--color-on-accent` | `var(--color-neutral-0)` — `#ffffff` | `var(--color-neutral-75)` — `#fdfdfe` |
| `--color-line` | `var(--color-neutral-250)` — `#e7e8f4` | `var(--color-neutral-800)` — `#131b29` |
| `--color-line-strong` | `var(--color-neutral-300)` — `#e0e1f1` | `var(--color-neutral-750)` — `#1b2533` |
| `--color-accent` | `var(--color-brand-500)` — `#147187` | `var(--color-brand-500)` — `#147187` |
| `--color-accent-hover` | `var(--color-brand-600)` — `#0e5a6a` | `var(--color-brand-400)` — `#1a8da8` |
| `--color-success` | `var(--color-green-700)` — `#006400` | `var(--color-green-500)` — `#50c878` |
| `--color-warning` | `var(--color-yellow-700)` — `#b8860b` | `var(--color-yellow-500)` — `#e49b0f` |
| `--color-danger` | `var(--color-red-500)` — `#c41e3a` | `var(--color-red-300)` — `#ff6b6b` |
| `--color-info` | `var(--color-blue-700)` — `#14387f` | `var(--color-blue-300)` — `#4d73b6` |
| `--color-focus` | `var(--color-gray-900)` — `#4b4b4b` | `var(--color-gray-300)` — `#c5c5c5` |
| `--color-scroll-track` | `var(--color-neutral-175)` — `#f4f5fa` | `var(--color-neutral-900)` — `#060c17` |
| `--color-scroll-thumb` | `var(--color-neutral-350)` — `#cccde0` | `var(--color-neutral-700)` — `#212847` |

## Variables of `styles/tokens/scales.css`

| Variable | Value |
|---|---|
| `--font-interface` | `"Inter", -apple-system, system-ui, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif` |
| `--font-text` | `var(--font-interface)` — `"Inter", -apple-system, system-ui, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif` |
| `--font-monospace` | `ui-monospace, "SF Mono", SFMono-Regular, Menlo, Consolas, "Liberation Mono", monospace` |
| `--font-size-xs` | `0.75rem` |
| `--font-size-sm` | `0.875rem` |
| `--font-size-base` | `1rem` |
| `--font-size-lg` | `1.125rem` |
| `--font-size-xl` | `1.25rem` |
| `--font-size-2xl` | `1.5rem` |
| `--font-size-3xl` | `1.875rem` |
| `--font-size-4xl` | `2.25rem` |
| `--font-size-5xl` | `3rem` |
| `--font-size-h1` | `var(--font-size-2xl)` — `1.5rem` |
| `--font-size-h2` | `var(--font-size-xl)` — `1.25rem` |
| `--font-size-h3` | `var(--font-size-lg)` — `1.125rem` |
| `--font-size-h4` | `var(--font-size-base)` — `1rem` |
| `--font-weight-regular` | `400` |
| `--font-weight-medium` | `500` |
| `--font-weight-semibold` | `600` |
| `--font-weight-bold` | `700` |
| `--line-height-text` | `1.5` |
| `--line-height-heading` | `1.25` |
| `--line-height-control` | `1` |
| `--space-1` | `0.25rem` |
| `--space-2` | `0.5rem` |
| `--space-3` | `0.75rem` |
| `--space-4` | `1rem` |
| `--space-6` | `1.5rem` |
| `--space-8` | `2rem` |
| `--space-12` | `3rem` |
| `--space-16` | `4rem` |
| `--radius-sm` | `0.25rem` |
| `--radius-md` | `0.4rem` |
| `--radius-lg` | `0.6rem` |
| `--radius-full` | `9999px` |
| `--shadow-sm` | `0 1px 2px 0 rgb(0 0 0 / 0.05)` |
| `--shadow-md` | `0 4px 6px -1px rgb(0 0 0 / 0.1), 0 2px 4px -2px rgb(0 0 0 / 0.1)` |
| `--shadow-lg` | `0 10px 15px -3px rgb(0 0 0 / 0.1), 0 4px 6px -4px rgb(0 0 0 / 0.1)` |
| `--control-height` | `2.25rem` |
| `--icon-size-sm` | `1rem` |
| `--icon-size` | `1.25rem` |
| `--icon-size-lg` | `1.5rem` |
| `--icon-stroke` | `2` |
| `--duration-state` | `150ms` |
| `--duration-enter` | `300ms` |

## Variables of `styles/tokens/objects.css`

| Variable | Linkwy Light | Linkwy Dark |
|---|---|---|
| `--color-object-gray` | `var(--color-gray-600)` — `#959595` | `var(--color-gray-600)` — `#959595` |
| `--color-object-lightgray` | `var(--color-gray-300)` — `#c5c5c5` | `var(--color-gray-100)` — `#e5e5e5` |
| `--color-object-darkgray` | `var(--color-gray-900)` — `#4b4b4b` | `var(--color-gray-300)` — `#c5c5c5` |
| `--color-object-black` | `var(--color-slate-900)` — `#111827` | `var(--color-neutral-75)` — `#fdfdfe` |
| `--color-object-red` | `var(--color-red-500)` — `#c41e3a` | `var(--color-red-300)` — `#ff6b6b` |
| `--color-object-green` | `var(--color-green-700)` — `#006400` | `var(--color-green-500)` — `#50c878` |
| `--color-object-teal` | `var(--color-teal-500)` — `#006666` | `var(--color-teal-300)` — `#4da6a6` |
| `--color-object-blue` | `var(--color-blue-500)` — `#1c50b7` | `var(--color-blue-300)` — `#4d73b6` |
| `--color-object-yellow` | `var(--color-yellow-700)` — `#b8860b` | `var(--color-yellow-500)` — `#e49b0f` |
| `--color-object-orange` | `var(--color-orange-700)` — `#cc7722` | `var(--color-orange-500)` — `#ffa500` |
| `--color-object-purple` | `var(--color-purple-500)` — `#702963` | `var(--color-purple-500)` — `#702963` |
| `--color-object-pink` | `var(--color-pink-500)` — `#ec4899` | `var(--color-pink-300)` — `#f9a8d4` |
| `--color-object-brown` | `var(--color-brown-500)` — `#964b00` | `var(--color-brown-300)` — `#c4a484` |
| `--object-color` | `var(--color-object-gray)` — `#959595` | `var(--color-object-gray)` — `#959595` |
| `--object-color` | `var(--color-object-lightgray)` — `#c5c5c5` | `var(--color-object-lightgray)` — `#c5c5c5` |
| `--object-color` | `var(--color-object-darkgray)` — `#4b4b4b` | `var(--color-object-darkgray)` — `#4b4b4b` |
| `--object-color` | `var(--color-object-black)` — `#111827` | `var(--color-object-black)` — `#111827` |
| `--object-color` | `var(--color-object-red)` — `#c41e3a` | `var(--color-object-red)` — `#c41e3a` |
| `--object-color` | `var(--color-object-green)` — `#006400` | `var(--color-object-green)` — `#006400` |
| `--object-color` | `var(--color-object-teal)` — `#006666` | `var(--color-object-teal)` — `#006666` |
| `--object-color` | `var(--color-object-blue)` — `#1c50b7` | `var(--color-object-blue)` — `#1c50b7` |
| `--object-color` | `var(--color-object-yellow)` — `#b8860b` | `var(--color-object-yellow)` — `#b8860b` |
| `--object-color` | `var(--color-object-orange)` — `#cc7722` | `var(--color-object-orange)` — `#cc7722` |
| `--object-color` | `var(--color-object-purple)` — `#702963` | `var(--color-object-purple)` — `#702963` |
| `--object-color` | `var(--color-object-pink)` — `#ec4899` | `var(--color-object-pink)` — `#ec4899` |
| `--object-color` | `var(--color-object-brown)` — `#964b00` | `var(--color-object-brown)` — `#964b00` |

## Variables of `styles/components/button.css`

| Variable | Value |
|---|---|
| `--btn-surface` | `var(--color-surface)` — `#fefefe` |
| `--btn-surface-hover` | `var(--color-surface-hover)` — `#edeef7` |
| `--btn-content` | `var(--color-content-secondary)` — `#1f2937` |
| `--btn-line` | `var(--color-line-strong)` — `#e0e1f1` |
| `--btn-focus` | `var(--color-focus)` — `#4b4b4b` |
| `--btn-radius` | `var(--radius-md)` — `0.4rem` |
| `--btn-height` | `var(--control-height)` — `2.25rem` |
| `--btn-surface` | `var(--color-accent)` — `#147187` |
| `--btn-surface-hover` | `var(--color-accent-hover)` — `#0e5a6a` |
| `--btn-content` | `var(--color-on-accent)` — `#ffffff` |
| `--btn-line` | `var(--color-accent)` — `#147187` |
| `--btn-focus` | `var(--color-accent-hover)` — `#0e5a6a` |
| `--btn-content` | `var(--color-danger)` — `#c41e3a` |
| `--btn-line` | `var(--color-danger)` — `#c41e3a` |
| `--btn-focus` | `var(--color-danger)` — `#c41e3a` |

## Variables of `styles/components/link.css`

| Variable | Value |
|---|---|
| `--link-content` | `var(--color-content-secondary)` — `#1f2937` |
| `--link-content-hover` | `var(--color-accent)` — `#147187` |
| `--link-content-current` | `var(--color-content)` — `#111827` |
| `--link-focus` | `var(--color-focus)` — `#4b4b4b` |
| `--link-radius` | `var(--radius-md)` — `0.4rem` |

## Variables of `styles/components/field.css`

| Variable | Value |
|---|---|
| `--field-surface` | `var(--color-surface)` — `#fefefe` |
| `--field-content` | `var(--color-content)` — `#111827` |
| `--field-line` | `var(--color-line)` — `#e7e8f4` |
| `--field-line-invalid` | `var(--color-danger)` — `#c41e3a` |
| `--field-placeholder` | `var(--color-content-disabled)` — `#64748b` |
| `--field-focus` | `var(--color-focus)` — `#4b4b4b` |
| `--field-radius` | `var(--radius-sm)` — `0.25rem` |
| `--field-height` | `var(--control-height)` — `2.25rem` |

## Variables of `styles/components/checkbox.css`

| Variable | Value |
|---|---|
| `--checkbox-surface` | `var(--color-surface)` — `#fefefe` |
| `--checkbox-line` | `var(--color-line-strong)` — `#e0e1f1` |
| `--checkbox-on` | `var(--color-accent)` — `#147187` |
| `--checkbox-mark` | `var(--color-on-accent)` — `#ffffff` |
| `--checkbox-focus` | `var(--color-focus)` — `#4b4b4b` |
| `--checkbox-size` | `1.125rem` |

## Variables of `styles/components/switch.css`

| Variable | Value |
|---|---|
| `--switch-track` | `var(--color-content-disabled)` — `#64748b` |
| `--switch-track-on` | `var(--color-accent)` — `#147187` |
| `--switch-thumb` | `var(--color-neutral-0)` — `#ffffff` |
| `--switch-focus` | `var(--color-focus)` — `#4b4b4b` |
| `--switch-width` | `2.5rem` |
| `--switch-height` | `1.375rem` |

## Variables of `styles/components/combobox.css`

| Variable | Value |
|---|---|
| `--list-surface` | `var(--color-surface-raised)` — `#fafafd` |
| `--list-line` | `var(--color-line)` — `#e7e8f4` |
| `--list-content` | `var(--color-content)` — `#111827` |
| `--list-surface-active` | `var(--color-surface-hover)` — `#edeef7` |
| `--list-radius` | `var(--radius-sm)` — `0.25rem` |
| `--list-shadow` | `var(--shadow-lg)` — `0 10px 15px -3px rgb(0 0 0 / 0.1), 0 4px 6px -4px rgb(0 0 0 / 0.1)` |
| `--list-height` | `16rem` |

## Variables of `styles/components/form.css`

| Variable | Value |
|---|---|
| `--form-gap` | `var(--space-4)` — `1rem` |
| `--form-width` | `32rem` |

## Variables of `styles/components/dropdown.css`

| Variable | Value |
|---|---|
| `--dropdown-surface` | `var(--color-surface-raised)` — `#fafafd` |
| `--dropdown-line` | `var(--color-line)` — `#e7e8f4` |
| `--dropdown-radius` | `var(--radius-sm)` — `0.25rem` |
| `--dropdown-shadow` | `var(--shadow-lg)` — `0 10px 15px -3px rgb(0 0 0 / 0.1), 0 4px 6px -4px rgb(0 0 0 / 0.1)` |
| `--dropdown-width` | `16rem` |

## Variables of `styles/components/menu.css`

| Variable | Value |
|---|---|
| `--menu-content` | `var(--color-content)` — `#111827` |
| `--menu-icon` | `var(--color-content-muted)` — `#475569` |
| `--menu-surface-hover` | `var(--color-surface-hover)` — `#edeef7` |
| `--menu-line` | `var(--color-line)` — `#e7e8f4` |
| `--menu-radius` | `var(--radius-sm)` — `0.25rem` |

## Variables of `styles/components/dialog.css`

| Variable | Value |
|---|---|
| `--dialog-surface` | `var(--color-surface-raised)` — `#fafafd` |
| `--dialog-line` | `var(--color-line)` — `#e7e8f4` |
| `--dialog-content` | `var(--color-content-secondary)` — `#1f2937` |
| `--dialog-radius` | `var(--radius-lg)` — `0.6rem` |
| `--dialog-shadow` | `var(--shadow-lg)` — `0 10px 15px -3px rgb(0 0 0 / 0.1), 0 4px 6px -4px rgb(0 0 0 / 0.1)` |
| `--dialog-width` | `28rem` |
| `--dialog-backdrop` | `rgb(3 7 18 / 0.5)` |

## Variables of `styles/components/message.css`

| Variable | Value |
|---|---|
| `--message-accent` | `var(--color-info)` — `#14387f` |
| `--message-surface` | `var(--color-surface-raised)` — `#fafafd` |
| `--message-line` | `var(--color-line)` — `#e7e8f4` |
| `--message-radius` | `var(--radius-md)` — `0.4rem` |
| `--message-accent` | `var(--color-success)` — `#006400` |
| `--message-accent` | `var(--color-warning)` — `#b8860b` |
| `--message-accent` | `var(--color-danger)` — `#c41e3a` |

## Variables of `styles/components/toast.css`

| Variable | Value |
|---|---|
| `--toast-accent` | `var(--color-info)` — `#14387f` |
| `--toast-surface` | `var(--color-surface-raised)` — `#fafafd` |
| `--toast-line` | `var(--color-line-strong)` — `#e0e1f1` |
| `--toast-radius` | `var(--radius-md)` — `0.4rem` |
| `--toast-shadow` | `var(--shadow-lg)` — `0 10px 15px -3px rgb(0 0 0 / 0.1), 0 4px 6px -4px rgb(0 0 0 / 0.1)` |
| `--toast-width` | `26rem` |
| `--toast-accent` | `var(--color-success)` — `#006400` |

## Variables of `styles/components/tabs.css`

| Variable | Value |
|---|---|
| `--tabs-line` | `var(--color-line-strong)` — `#e0e1f1` |
| `--tabs-content` | `var(--color-content-secondary)` — `#1f2937` |
| `--tabs-content-current` | `var(--color-content)` — `#111827` |
| `--tabs-count` | `var(--color-content-muted)` — `#475569` |
| `--tabs-marker` | `var(--color-accent)` — `#147187` |
| `--tabs-surface-hover` | `var(--color-surface-hover)` — `#edeef7` |

## Variables of `styles/components/trail.css`

| Variable | Value |
|---|---|
| `--trail-content` | `var(--color-content-muted)` — `#475569` |
| `--trail-content-current` | `var(--color-content-secondary)` — `#1f2937` |
| `--link-content` | `var(--trail-content)` — `#475569` |

## Variables of `styles/components/heading.css`

| Variable | Value |
|---|---|
| `--heading-content` | `var(--color-content)` — `#111827` |
| `--heading-count` | `var(--color-content-muted)` — `#475569` |
| `--heading-icon` | `var(--color-content-muted)` — `#475569` |

## Variables of `styles/components/section.css`

| Variable | Value |
|---|---|
| `--section-gap` | `var(--space-4)` — `1rem` |
| `--section-content` | `var(--color-content)` — `#111827` |
| `--section-text` | `var(--color-content-muted)` — `#475569` |

## Variables of `styles/components/panel.css`

| Variable | Value |
|---|---|
| `--panel-surface` | `var(--color-surface)` — `#fefefe` |
| `--panel-line` | `var(--color-line)` — `#e7e8f4` |
| `--panel-radius` | `var(--radius-lg)` — `0.6rem` |
| `--panel-content` | `var(--color-content)` — `#111827` |
| `--panel-muted` | `var(--color-content-muted)` — `#475569` |

## Variables of `styles/components/card.css`

| Variable | Value |
|---|---|
| `--card-surface` | `var(--color-surface)` — `#fefefe` |
| `--card-line` | `var(--color-line)` — `#e7e8f4` |
| `--card-radius` | `var(--radius-lg)` — `0.6rem` |
| `--card-content` | `var(--color-content)` — `#111827` |
| `--card-muted` | `var(--color-content-muted)` — `#475569` |

## Variables of `styles/components/fold.css`

| Variable | Value |
|---|---|
| `--fold-content` | `var(--color-content)` — `#111827` |
| `--fold-muted` | `var(--color-content-muted)` — `#475569` |
| `--fold-surface-hover` | `var(--color-surface-hover)` — `#edeef7` |
| `--fold-radius` | `var(--radius-md)` — `0.4rem` |

## Variables of `styles/components/badge.css`

| Variable | Value |
|---|---|
| `--badge-content` | `var(--color-content-secondary)` — `#1f2937` |
| `--badge-line` | `var(--color-line-strong)` — `#e0e1f1` |
| `--badge-mark` | `var(--color-content-muted)` — `#475569` |
| `--badge-height` | `1.5rem` |
| `--badge-mark` | `var(--color-info)` — `#14387f` |
| `--badge-line` | `var(--color-info)` — `#14387f` |
| `--badge-mark` | `var(--color-success)` — `#006400` |
| `--badge-line` | `var(--color-success)` — `#006400` |
| `--badge-mark` | `var(--color-warning)` — `#b8860b` |
| `--badge-line` | `var(--color-warning)` — `#b8860b` |
| `--badge-mark` | `var(--color-danger)` — `#c41e3a` |
| `--badge-line` | `var(--color-danger)` — `#c41e3a` |

## Variables of `styles/components/keyvalue.css`

| Variable | Value |
|---|---|
| `--keyvalue-line` | `var(--color-line)` — `#e7e8f4` |
| `--keyvalue-key` | `var(--color-content)` — `#111827` |
| `--keyvalue-note` | `var(--color-content-muted)` — `#475569` |
| `--keyvalue-value` | `var(--color-content-secondary)` — `#1f2937` |

## Variables of `styles/components/table.css`

| Variable | Value |
|---|---|
| `--table-line` | `var(--color-line)` — `#e7e8f4` |
| `--table-line-head` | `var(--color-line-strong)` — `#e0e1f1` |
| `--table-surface` | `var(--color-surface)` — `#fefefe` |
| `--table-surface-hover` | `var(--color-surface-hover)` — `#edeef7` |
| `--table-head` | `var(--color-content-secondary)` — `#1f2937` |
| `--table-content` | `var(--color-content)` — `#111827` |
| `--table-muted` | `var(--color-content-muted)` — `#475569` |
| `--table-row-height` | `3rem` |

## Variables of `styles/components/pagination.css`

| Variable | Value |
|---|---|
| `--pagination-content` | `var(--color-content-secondary)` — `#1f2937` |

## Variables of `styles/components/emptystate.css`

| Variable | Value |
|---|---|
| `--emptystate-content` | `var(--color-content)` — `#111827` |
| `--emptystate-text` | `var(--color-content-muted)` — `#475569` |
| `--emptystate-icon` | `var(--color-content-muted)` — `#475569` |
| `--emptystate-icon` | `var(--color-danger)` — `#c41e3a` |

## Variables of `styles/components/loading.css`

| Variable | Value |
|---|---|
| `--loading-surface` | `var(--color-surface-active)` — `#e7e8f4` |
| `--loading-row-height` | `var(--control-height)` — `2.25rem` |

## Variables of `styles/components/row.css`

| Variable | Value |
|---|---|
| `--row-line` | `var(--color-line)` — `#e7e8f4` |
| `--row-name` | `var(--color-content-secondary)` — `#1f2937` |
| `--row-name-hover` | `var(--color-accent)` — `#147187` |
| `--row-content` | `var(--color-content-secondary)` — `#1f2937` |
| `--row-muted` | `var(--color-content-muted)` — `#475569` |
| `--row-surface-hover` | `var(--color-surface-hover)` — `#edeef7` |
| `--row-surface-current` | `var(--color-surface-active)` — `#e7e8f4` |
| `--row-marker` | `var(--color-accent)` — `#147187` |
| `--row-radius` | `var(--radius-md)` — `0.4rem` |
| `--row-height` | `3rem` |

## Variables of `styles/components/library.css`

| Variable | Value |
|---|---|
| `--library-line-head` | `var(--color-line-strong)` — `#e0e1f1` |
| `--library-head` | `var(--color-content-secondary)` — `#1f2937` |
| `--library-columns` | `1.75rem 1.5rem minmax(0, 1fr) 9.5rem 4.5rem` |
| `--library-gap` | `var(--space-3)` — `0.75rem` |
| `--library-card-width` | `15rem` |

## Variables of `styles/components/librarybar.css`

| Variable | Value |
|---|---|
| `--librarybar-line` | `var(--color-line-strong)` — `#e0e1f1` |
| `--librarybar-content` | `var(--color-content-secondary)` — `#1f2937` |
| `--librarybar-content-checked` | `var(--color-content)` — `#111827` |
| `--librarybar-surface-checked` | `var(--color-surface-active)` — `#e7e8f4` |
| `--librarybar-radius` | `var(--radius-md)` — `0.4rem` |

## Variables of `styles/components/pane.css`

| Variable | Value |
|---|---|
| `--pane-width` | `21rem` |
| `--pane-line` | `var(--color-line)` — `#e7e8f4` |
| `--pane-content` | `var(--color-content)` — `#111827` |
| `--pane-text` | `var(--color-content-secondary)` — `#1f2937` |
| `--pane-muted` | `var(--color-content-muted)` — `#475569` |
| `--pane-chip-line` | `var(--color-line-strong)` — `#e0e1f1` |

## Variables of `styles/components/picker.css`

| Variable | Value |
|---|---|
| `--picker-width` | `18rem` |
| `--picker-list-height` | `15rem` |
| `--picker-content` | `var(--color-content)` — `#111827` |
| `--picker-muted` | `var(--color-content-muted)` — `#475569` |
| `--picker-line` | `var(--color-line)` — `#e7e8f4` |
| `--picker-surface` | `var(--color-surface)` — `#fefefe` |

## Variables of `styles/components/sortable.css`

| Variable | Value |
|---|---|
| `--sortable-line` | `var(--color-line)` — `#e7e8f4` |
| `--sortable-content` | `var(--color-content)` — `#111827` |
| `--sortable-muted` | `var(--color-content-muted)` — `#475569` |
| `--sortable-surface-drag` | `var(--color-surface-active)` — `#e7e8f4` |
| `--sortable-height` | `3rem` |

## Variables of `styles/components/tagrow.css`

| Variable | Value |
|---|---|
| `--tagrow-name` | `var(--color-content-secondary)` — `#1f2937` |
| `--tagrow-name-hover` | `var(--color-accent)` — `#147187` |
| `--tagrow-muted` | `var(--color-content-muted)` — `#475569` |

## Variables of `styles/components/ruleslist.css`

| Variable | Value |
|---|---|
| `--ruleslist-gap` | `var(--space-4)` — `1rem` |
| `--ruleslist-lead` | `var(--color-content-muted)` — `#475569` |

## Variables of `styles/components/sidebar.css`

| Variable | Value |
|---|---|
| `--sidebar-width` | `16rem` |
| `--sidebar-width-folded` | `3.75rem` |
| `--sidebar-surface` | `var(--color-surface-subtle)` — `#fcfcfe` |
| `--sidebar-line` | `var(--color-line)` — `#e7e8f4` |
| `--sidebar-content` | `var(--color-content-secondary)` — `#1f2937` |
| `--sidebar-content-current` | `var(--color-content)` — `#111827` |
| `--sidebar-muted` | `var(--color-content-muted)` — `#475569` |
| `--sidebar-surface-hover` | `var(--color-surface-hover)` — `#edeef7` |
| `--sidebar-surface-current` | `var(--color-surface-active)` — `#e7e8f4` |
| `--sidebar-item-height` | `1.875rem` |
| `--sidebar-radius` | `var(--radius-md)` — `0.4rem` |

## Variables of `styles/components/shell.css`

| Variable | Value |
|---|---|
| `--shell-surface` | `var(--color-surface)` — `#fefefe` |
| `--shell-line` | `var(--color-line)` — `#e7e8f4` |
| `--shell-gutter` | `var(--space-6)` — `1.5rem` |
| `--shell-gutter-phone` | `var(--space-4)` — `1rem` |
| `--shell-gap` | `var(--space-6)` — `1.5rem` |
| `--shell-pane-width` | `21rem` |
| `--shell-bar-height` | `3.5rem` |
| `--shell-drawer-width` | `18.75rem` |
| `--shell-backdrop` | `rgb(3 7 18 / 0.5)` |
| `--shell-footer-content` | `var(--color-content-muted)` — `#475569` |
| `--shell-footer-content-hover` | `var(--color-content)` — `#111827` |

## Variables of `styles/components/bottombar.css`

| Variable | Value |
|---|---|
| `--bottombar-height` | `5rem` |
| `--bottombar-surface` | `var(--color-surface)` — `#fefefe` |
| `--bottombar-line` | `var(--color-line)` — `#e7e8f4` |
| `--bottombar-content` | `var(--color-content-muted)` — `#475569` |
| `--bottombar-content-current` | `var(--color-content)` — `#111827` |

## Variables of `styles/components/palette.css`

| Variable | Value |
|---|---|
| `--palette-width` | `40rem` |
| `--palette-surface` | `var(--color-surface-raised)` — `#fafafd` |
| `--palette-line` | `var(--color-line)` — `#e7e8f4` |
| `--palette-content` | `var(--color-content)` — `#111827` |
| `--palette-muted` | `var(--color-content-muted)` — `#475569` |
| `--palette-surface-selected` | `var(--color-surface-active)` — `#e7e8f4` |
| `--palette-backdrop` | `rgb(3 7 18 / 0.5)` |

## Variables of `styles/components/mode.css`

| Variable | Value |
|---|---|
| `--mode-line` | `var(--color-line-strong)` — `#e0e1f1` |
| `--mode-content` | `var(--color-content-secondary)` — `#1f2937` |
| `--mode-content-checked` | `var(--color-content)` — `#111827` |
| `--mode-surface-checked` | `var(--color-surface-active)` — `#e7e8f4` |
| `--mode-radius` | `var(--radius-md)` — `0.4rem` |

## Variables of `styles/components/clipboard.css`

| Variable | Value |
|---|---|
| `--clipboard-value` | `var(--color-content)` — `#111827` |
| `--clipboard-surface` | `var(--color-surface-inset)` — `#fdfdfe` |
| `--clipboard-done` | `var(--color-success)` — `#006400` |

## Variables of `styles/components/colorpicker.css`

| Variable | Value |
|---|---|
| `--colorpicker-size` | `1.75rem` |
| `--colorpicker-ring` | `var(--color-content)` — `#111827` |

## Variables of `styles/components/workpodcard.css`

| Variable | Value |
|---|---|
| `--workpodcard-surface` | `var(--color-surface)` — `#fefefe` |
| `--workpodcard-line` | `var(--color-line)` — `#e7e8f4` |
| `--workpodcard-content` | `var(--color-content)` — `#111827` |
| `--workpodcard-name` | `var(--color-content-secondary)` — `#1f2937` |
| `--workpodcard-name-hover` | `var(--color-accent)` — `#147187` |
| `--workpodcard-muted` | `var(--color-content-muted)` — `#475569` |
| `--workpodcard-surface-hover` | `var(--color-surface-hover)` — `#edeef7` |
| `--workpodcard-rule` | `4px` |

## Variables of `styles/components/workspaceboard.css`

| Variable | Value |
|---|---|
| `--workspaceboard-gap` | `var(--space-6)` — `1.5rem` |
| `--workspaceboard-line` | `var(--color-line-strong)` — `#e0e1f1` |

## Variables of `styles/components/mark.css`

| Variable | Linkwy Light | Linkwy Dark |
|---|---|---|
| `--mark-light` | `inline-flex` | `none` |
| `--mark-dark` | `none` | `inline-flex` |

## Variables of `styles/components/iconpicker.css`

| Variable | Value |
|---|---|
| `--iconpicker-cell` | `2.5rem` |
| `--iconpicker-height` | `11.5rem` |
| `--iconpicker-line` | `var(--color-line)` — `#e7e8f4` |
| `--iconpicker-content` | `var(--color-content)` — `#111827` |
| `--iconpicker-muted` | `var(--color-content-muted)` — `#475569` |
| `--iconpicker-ring` | `var(--color-content)` — `#111827` |

## Variables of `styles/components/markdown.css`

| Variable | Value |
|---|---|
| `--markdown-content` | `var(--color-content-secondary)` — `#1f2937` |
| `--markdown-strong` | `var(--color-content)` — `#111827` |
| `--markdown-muted` | `var(--color-content-muted)` — `#475569` |
| `--markdown-line` | `var(--color-line)` — `#e7e8f4` |
| `--markdown-inset` | `var(--color-surface-inset)` — `#fdfdfe` |

## Variables of `styles/components/editor.css`

| Variable | Value |
|---|---|
| `--editor-surface` | `var(--color-surface-subtle)` — `#fcfcfe` |
| `--editor-line` | `var(--color-line)` — `#e7e8f4` |
| `--editor-content` | `var(--color-content)` — `#111827` |

## Variables of `styles/components/note.css`

| Variable | Value |
|---|---|
| `--note-measure` | `44rem` |
| `--note-toc-width` | `13rem` |
| `--note-content` | `var(--color-content)` — `#111827` |
| `--note-muted` | `var(--color-content-muted)` — `#475569` |
| `--note-line` | `var(--color-line)` — `#e7e8f4` |

## Variables of `styles/components/creator.css`

| Variable | Value |
|---|---|
| `--creator-width` | `52rem` |
| `--creator-content` | `var(--color-content)` — `#111827` |
| `--creator-muted` | `var(--color-content-muted)` — `#475569` |
| `--creator-line` | `var(--color-line)` — `#e7e8f4` |
| `--creator-surface` | `var(--color-surface)` — `#fefefe` |
| `--creator-step` | `var(--color-line-strong)` — `#e0e1f1` |
| `--creator-step-done` | `var(--color-accent)` — `#147187` |

## Hooks

A hook is a class a component always carries; its variants, sizes and parts are attributes.

| Class | Attributes | File |
|---|---|---|
| `.lw-icon` | `data-size`: `sm`, `lg` | `styles/components/icon.css` |
| `.lw-button` | `data-part`: `icon`, `spinner`; `data-size`: `square`; `data-variant`: `accent`, `danger` | `styles/components/button.css` |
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
| `.lw-icon` | `data-part`: `item`; `data-variant`: `danger` | `styles/components/menu.css` |
| `.lw-menu` | `data-part`: `item`, `check`, `separator`; `data-variant`: `danger` | `styles/components/menu.css` |
| `.lw-dialog` | `data-part`: `title`, `actions` | `styles/components/dialog.css` |
| `.lw-form` | — | `styles/components/dialog.css` |
| `.lw-confirm` | `data-part`: `actions` | `styles/components/confirm.css` |
| `.lw-message` | `data-part`: `icon`, `text`, `title`; `data-variant`: `success`, `warning`, `danger` | `styles/components/message.css` |
| `.lw-toast` | `data-for`: `info`, `success`; `data-part`: `icon`, `text`, `action`; `data-variant`: `success`, `info` | `styles/components/toast.css` |
| `.lw-toasts` | — | `styles/components/toast.css` |
| `.lw-tabs` | `data-part`: `tab`, `count` | `styles/components/tabs.css` |
| `.lw-link` | — | `styles/components/trail.css` |
| `.lw-trail` | `data-part`: `separator`, `current` | `styles/components/trail.css` |
| `.lw-heading` | `data-part`: `row`, `title`, `icon`, `count`, `actions` | `styles/components/heading.css` |
| `.lw-section` | `data-part`: `title`, `text`, `body` | `styles/components/section.css` |
| `.lw-panel` | `data-part`: `head`, `title`, `icon`, `count`, `more`, `body` | `styles/components/panel.css` |
| `.lw-card` | `data-part`: `head`, `title`, `text`, `body` | `styles/components/card.css` |
| `.lw-keyvalue` | `data-part`: `body` | `styles/components/card.css` |
| `.lw-table` | `data-part`: `body` | `styles/components/card.css` |
| `.lw-fold` | `data-part`: `marker`, `count`, `body` | `styles/components/fold.css` |
| `.lw-badge` | `data-variant`: `info`, `success`, `warning`, `danger` | `styles/components/badge.css` |
| `.lw-icon` | — | `styles/components/badge.css` |
| `.lw-keyvalue` | `data-part`: `row`, `key`, `note`, `value`; `data-variant`: `mono` | `styles/components/keyvalue.css` |
| `.lw-emptystate` | `data-part`: `empty` | `styles/components/table.css` |
| `.lw-icon` | `data-part`: `sort` | `styles/components/table.css` |
| `.lw-table` | `data-align`: `end`; `data-part`: `hidden`, `empty`, `actions`, `sort`, `handle`; `data-variant`: `mono`, `muted` | `styles/components/table.css` |
| `.lw-pagination` | `data-part`: `summary`, `steps` | `styles/components/pagination.css` |
| `.lw-emptystate` | `data-part`: `icon`, `title`, `text`, `action`; `data-variant`: `failed` | `styles/components/emptystate.css` |
| `.lw-loading` | `data-part`: `row`, `mark`, `line` | `styles/components/loading.css` |
| `.lw-row` | `data-mode`: `list`, `cards`; `data-part`: `select`, `icon`, `text`, `name`, `description`, `meta`, `site`, `actions`, `pinned`, `hidden` | `styles/components/row.css` |
| `.lw-library` | `data-mode`: `cards`, `list`; `data-part`: `head`, `select`, `site`, `rows` | `styles/components/library.css` |
| `.lw-pagination` | — | `styles/components/library.css` |
| `.lw-librarybar` | `data-part`: `modes`, `legend`, `mode`, `details` | `styles/components/librarybar.css` |
| `.lw-pane` | `data-part`: `head`, `item`, `icon`, `title`, `site`, `description`, `facts`, `fact`, `none`, `chip`, `mark`, `actions`, `delete` | `styles/components/pane.css` |
| `.lw-picker` | `data-depth`: `1`, `2`, `3`, `4`; `data-part`: `title`, `filter`, `search`, `options`, `option`, `mark`, `nomatch`, `actions` | `styles/components/picker.css` |
| `.lw-sortable` | `data-dragging`: —; `data-part`: `item`, `handle`, `icon`, `label`, `note`; `data-sortable-item`: — | `styles/components/sortable.css` |
| `.lw-table` | `data-dragging`: —; `data-part`: `handle`; `data-sortable-item`: — | `styles/components/sortable.css` |
| `.lw-tagrow` | `data-part`: `mark`, `text`, `name`, `description` | `styles/components/tagrow.css` |
| `.lw-ruleslist` | `data-part`: `lead` | `styles/components/ruleslist.css` |
| `.lw-icon` | `data-folded`: —; `data-part`: `twist`; `data-sidebar-fold`: — | `styles/components/sidebar.css` |
| `.lw-link` | `data-folded`: —; `data-part`: `foot-row`, `foot` | `styles/components/sidebar.css` |
| `.lw-mode` | `data-folded`: —; `data-part`: `head`, `foot-row` | `styles/components/sidebar.css` |
| `.lw-sidebar` | `data-folded`: —; `data-part`: `head`, `brand`, `link`, `twist`, `new`, `search`, `more`, `shortcut`, `places`, `items`, `children`, `item`, `icon`, `label`, `count`, `title`, `section`, `opened`, `closed`, `foot`, `foot-row`, `space`, `close`, `admin`, `add`; `data-sidebar-fold`: — | `styles/components/sidebar.css` |
| `.lw-bottombar` | `data-part`: `bar`, `backdrop`, `column` | `styles/components/shell.css` |
| `.lw-shell` | `data-drawer`: `open`; `data-pane-region`: —; `data-part`: `skip`, `bar`, `backdrop`, `column`, `main`, `footer`, `links`, `pane`, `pane-none`, `close`, `brand` | `styles/components/shell.css` |
| `.lw-sidebar` | `data-drawer`: `open`; `data-part`: `close` | `styles/components/shell.css` |
| `.lw-bottombar` | `data-part`: `item`, `add` | `styles/components/bottombar.css` |
| `.lw-dropdown` | `data-part`: `add` | `styles/components/bottombar.css` |
| `.lw-palette` | `data-part`: `label`, `field`, `shortcut`, `results`, `hint`, `group`, `group-title`, `result`, `icon`, `name`, `meta` | `styles/components/palette.css` |
| `.lw-mode` | `data-part`: `legend`, `label`, `option`; `data-size`: `compact` | `styles/components/mode.css` |
| `.lw-clipboard` | `data-part`: `value`, `done` | `styles/components/clipboard.css` |
| `.lw-colorpicker` | `data-part`: `legend`, `swatches`, `label`, `swatch`, `mark` | `styles/components/colorpicker.css` |
| `.lw-icon` | `data-part`: `mark` | `styles/components/colorpicker.css` |
| `.lw-workpodcard` | `data-part`: `head`, `title`, `icon`, `count`, `actions`, `pinned`, `hidden`, `handle`, `body`, `group`, `header`, `line`, `name`, `site`, `empty`, `select`, `meta`, `date`; `data-size`: `full`; `data-variant`: `row` | `styles/components/workpodcard.css` |
| `.lw-workspaceboard` | `data-dragging`: —; `data-part`: `cards`, `slot`; `data-size`: `full`; `data-variant`: `board`, `list` | `styles/components/workspaceboard.css` |
| `.lw-mark` | `data-for`: `light`, `dark` | `styles/components/mark.css` |
| `.lw-iconpicker` | `data-part`: `legend`, `filter`, `option`, `nomatch`, `search`, `grid`, `label`, `none`, `count`, `preview`, `preview-icon` | `styles/components/iconpicker.css` |
| `.lw-markdown` | `data-outside`: — | `styles/components/markdown.css` |
| `.lw-editor` | `data-part`: `label`, `source` | `styles/components/editor.css` |
| `.lw-icon` | `data-part`: `chip`, `saved` | `styles/components/note.css` |
| `.lw-note` | `data-part`: `head`, `row`, `title`, `actions`, `meta`, `chips`, `chip`, `mark`, `layout`, `toc`, `title-field`, `saved`, `form`, `hidden` | `styles/components/note.css` |
| `.lw-button` | `data-part`: `bar`; `data-variant`: `accent` | `styles/components/creator.css` |
| `.lw-checkbox` | `data-part`: `template`, `control`, `text` | `styles/components/creator.css` |
| `.lw-creator` | `data-done`: —; `data-part`: `brand`, `steps`, `title`, `lead`, `groups`, `group`, `group-head`, `group-box`, `group-name`, `group-desc`, `group-count`, `templates`, `template`, `control`, `icon`, `text`, `rules`, `bar`, `total`, `space`; `data-variant`: `accent` | `styles/components/creator.css` |

## Object colours

An object's colour is `data-color` on its markup; what stands under it reads `--object-color`.

`gray`, `lightgray`, `darkgray`, `black`, `red`, `green`, `teal`, `blue`, `yellow`, `orange`, `purple`, `pink`, `brown`

## Icons

The 139 icons of the Linkwy pack. A file of this name in the pack in use replaces the drawing.

`activate`, `analytic`, `arrow-down-01`, `arrow-down-10`, `arrow-down-a-z`, `arrow-down-narrow-wide`, `arrow-down-wide-narrow`, `arrow-down-z-a`, `arrow-up-01`, `arrow-up-10`, `arrow-up-a-z`, `arrow-up-narrow-wide`, `arrow-up-wide-narrow`, `arrow-up-z-a`, `arrowdown`, `arrowdownleft`, `arrowleft`, `arrowup`, `arrowupdown`, `attachment`, `book`, `book-open`, `booked`, `bookmark`, `breadcrumbs-arrow`, `briefcase`, `calendar-arrow-down`, `calendar-arrow-up`, `catalog`, `check`, `checkcheck`, `checklist`, `clipboard`, `clock-arrow-down`, `clock-arrow-up`, `close`, `code`, `combobox-open`, `cookie`, `corner-down-left`, `corner-down-right`, `cron`, `crown`, `custom`, `danger`, `darktheme`, `dashboard`, `database`, `deactivate`, `development`, `document`, `dollar`, `download`, `dropdown-arrow`, `edit`, `ellipsis-horizontal`, `ellipsis-vertical`, `emptytable`, `emptytable-reverse`, `exploration`, `external`, `favourite`, `favourited`, `file-csv`, `file-html`, `file-json`, `file-minus`, `file-plus`, `filter`, `filter-plus`, `globe`, `grid`, `home`, `images`, `import`, `info`, `king`, `lighttheme`, `link`, `list`, `list-minus`, `list-plus`, `log`, `logo`, `logo-reverse`, `logout`, `mail`, `mail-warning`, `market-chart`, `menu`, `message`, `minus`, `mouse`, `next`, `nodata`, `note`, `notebook`, `operate`, `payment`, `pickaxe`, `pin`, `pin-slash`, `plus`, `previous`, `pricing`, `profile`, `project`, `project-update`, `promotion`, `refresh`, `request`, `research`, `roadmap`, `rotate`, `royalty`, `save`, `search`, `setting`, `share`, `sortable`, `sortable-disabled`, `star`, `statistic`, `stream`, `success`, `sync`, `tag`, `text`, `toggleleft`, `toggleright`, `trash`, `undo`, `upload`, `users`, `warning`, `workpod`, `workspace`, `zoom-in`, `zoom-out`
