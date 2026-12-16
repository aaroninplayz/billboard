---
name: "The Billboard"
description: "High-contrast minimalism with subtle tactile depth for a mobile-first community opportunity board built for budget smartphones and slow networks."
---

## Overview

**The Billboard** ("Every skill. Every opportunity. One open board.") is an open community opportunity board connecting college students, local youth, and non-technical local NGOs or small business owners. Because most visitors browse on budget smartphones over slow mobile networks, the interface prioritizes speed, immediate clarity, and effortless first-time navigation.

The design movement is **High-Contrast Minimalism** with **subtle tactile depth**:

- **Crisp legibility first:** High-contrast dark ink on clean off-white and white surfaces eliminates visual fatigue and ensures readability in bright outdoor light on low-contrast screens.
- **Tactile without GPU weight:** Cards and interactive surfaces use clean clay-like borders (`outline-variant`), subtle tonal surface shifts, and minimal 1px–2px bottom-edge depth rather than heavy `backdrop-blur`, multi-layer drop shadows, or complex animations that lag low-end phone GPUs.
- **Mobile-first, 44px+ touch targets:** Every layout starts at a 360px–390px viewport with generous whitespace, clear visual hierarchy, and minimum 44×44px tap targets before scaling cleanly to tablet and desktop.

## Colors

The palette anchors on a deep, trustworthy **Forest Green** primary (`#1B4332` brand container, `#012D1D` high-contrast primary action) paired with high-contrast charcoal ink (`#1A1C1A`) on crisp off-white surfaces (`#F9FAF6` and `#FFFFFF`). Semantic roles adapt cleanly between light and dark modes while preserving WCAG AA contrast (4.5:1+ for body text).

- **Primary & Primary Container:** Deep forest green establishes trust, civic reliability, and clear primary calls to action.
- **Surfaces & Ink:** Crisp off-white (`#F9FAF6`) canvas with pure white (`#FFFFFF`) card surfaces and `#1A1C1A` ink for maximum legibility.
- **Category Badges:** Distinct, high-contrast badge pairs (`badge-civic`, `badge-tech`, `badge-creative`, `badge-local`) let users scan opportunity types at a glance without relying on color alone (always paired with a text label or icon).

```yaml
colors:
  forest-green: "#1B4332"
  badge-civic-bg: "#D5E7DB"
  badge-civic-ink: "#0E3727"
  badge-tech-bg: "#DBEAFE"
  badge-tech-ink: "#1E3A8A"
  badge-creative-bg: "#FFEDEB"
  badge-creative-ink: "#673A39"
  badge-local-bg: "#FEF3C7"
  badge-local-ink: "#78350F"
  light:
    primary: "#012D1D"
    on-primary: "#FFFFFF"
    primary-container: "#1B4332"
    on-primary-container: "#86AF99"
    secondary: "#526259"
    on-secondary: "#FFFFFF"
    secondary-container: "#D5E7DB"
    on-secondary-container: "#58685F"
    tertiary: "#401B1B"
    on-tertiary: "#FFFFFF"
    tertiary-container: "#5A302F"
    on-tertiary-container: "#D29895"
    error: "#BA1A1A"
    on-error: "#FFFFFF"
    error-container: "#FFDAD6"
    on-error-container: "#93000A"
    background: "#F9FAF6"
    on-background: "#1A1C1A"
    surface: "#F9FAF6"
    surface-dim: "#DADAD7"
    surface-bright: "#F9FAF6"
    surface-container-lowest: "#FFFFFF"
    surface-container-low: "#F3F4F1"
    surface-container: "#EEEEEB"
    surface-container-high: "#E8E8E5"
    surface-container-highest: "#E2E3E0"
    on-surface: "#1A1C1A"
    surface-variant: "#DDE4DE"
    on-surface-variant: "#414844"
    outline: "#717973"
    outline-variant: "#C1C8C2"
    inverse-surface: "#2F312F"
    inverse-on-surface: "#F0F1EE"
    inverse-primary: "#A5D0B9"
  dark:
    primary: "#A5D0B9"
    on-primary: "#0E3727"
    primary-container: "#1B4332"
    on-primary-container: "#86AF99"
    secondary: "#B9CBBF"
    on-secondary: "#25342C"
    secondary-container: "#3D4D44"
    on-secondary-container: "#ABBCB1"
    tertiary: "#F5B7B4"
    on-tertiary: "#4C2524"
    tertiary-container: "#5A302F"
    on-tertiary-container: "#D29895"
    error: "#FFB4AB"
    on-error: "#690005"
    error-container: "#93000A"
    on-error-container: "#FFDAD6"
    background: "#121412"
    on-background: "#E2E3E0"
    surface: "#121412"
    surface-dim: "#121412"
    surface-bright: "#383A38"
    surface-container-lowest: "#0C0F0D"
    surface-container-low: "#1A1C1A"
    surface-container: "#1E201E"
    surface-container-high: "#282A29"
    surface-container-highest: "#333533"
    on-surface: "#E2E3E0"
    surface-variant: "#414844"
    on-surface-variant: "#C1C8C2"
    outline: "#8B938D"
    outline-variant: "#414844"
    inverse-surface: "#E2E3E0"
    inverse-on-surface: "#2F312F"
    inverse-primary: "#3F6653"
```

## Typography

A high-legibility sans-serif pairing engineered for instant scanning on small, low-DPI mobile screens:

- **Archivo** (`/Sans/Grotesque`) drives display and headline levels with bold, sturdy letterforms and tight tracking that command attention without feeling crowded.
- **Lato** (`/Sans/Humanist`) handles titles, body copy, and UI labels with open counters and generous x-height so first-time users never squint.
- **Spline Sans Mono** (`/Monospace/Monospace`) is reserved for tabular counts, dates, stipends, and metadata tags.

Every display and headline level above `32px` has a dedicated `-mobile` token (`<= 32px`) tuned for `360px–390px` viewports. Minimum body size is `14px` (`body-sm`) and `12px` (`label-sm`) for short metadata tags, surviving 200% browser zoom cleanly.

```yaml
typography:
  display-lg:
    fontFamily: "Archivo"
    fontSize: 44px
    fontWeight: 800
    lineHeight: 50px
    letterSpacing: -0.75px
  display-lg-mobile:
    fontFamily: "Archivo"
    fontSize: 32px
    fontWeight: 800
    lineHeight: 38px
    letterSpacing: -0.5px
  headline-lg:
    fontFamily: "Archivo"
    fontSize: 36px
    fontWeight: 700
    lineHeight: 42px
    letterSpacing: -0.5px
  headline-lg-mobile:
    fontFamily: "Archivo"
    fontSize: 26px
    fontWeight: 700
    lineHeight: 32px
    letterSpacing: -0.25px
  headline-md:
    fontFamily: "Archivo"
    fontSize: 24px
    fontWeight: 700
    lineHeight: 30px
    letterSpacing: -0.2px
  title-lg:
    fontFamily: "Lato"
    fontSize: 20px
    fontWeight: 700
    lineHeight: 28px
    letterSpacing: 0px
  title-md:
    fontFamily: "Lato"
    fontSize: 18px
    fontWeight: 700
    lineHeight: 24px
    letterSpacing: 0px
  body-lg:
    fontFamily: "Lato"
    fontSize: 16px
    fontWeight: 400
    lineHeight: 24px
    letterSpacing: 0px
  body-md:
    fontFamily: "Lato"
    fontSize: 15px
    fontWeight: 400
    lineHeight: 22px
    letterSpacing: 0.1px
  body-sm:
    fontFamily: "Lato"
    fontSize: 14px
    fontWeight: 400
    lineHeight: 20px
    letterSpacing: 0.1px
  label-lg:
    fontFamily: "Lato"
    fontSize: 15px
    fontWeight: 700
    lineHeight: 20px
    letterSpacing: 0.2px
  label-md:
    fontFamily: "Lato"
    fontSize: 13px
    fontWeight: 700
    lineHeight: 18px
    letterSpacing: 0.25px
  label-sm:
    fontFamily: "Lato"
    fontSize: 12px
    fontWeight: 700
    lineHeight: 16px
    letterSpacing: 0.3px
  mono-sm:
    fontFamily: "Spline Sans Mono"
    fontSize: 12px
    fontWeight: 500
    lineHeight: 16px
    letterSpacing: 0px
```

## Layout & Spacing

The layout is **mobile-first**, designed for a `360px–390px` single-column fluid grid with `16px` horizontal page margins and `12px–16px` vertical card gaps, then expanding cleanly to a 2-column grid at `768px` and a 3-column fixed-max-width (`1120px`) board at `1024px+`.

- **Minimum Touch Target:** All buttons, filter chips, links, and interactive card actions must be at least `44×44px` (`min-h-[44px] min-w-[44px]`).
- **Spacing Rhythm:** Built on an `8px` base unit (`4px` half-step for tight badge padding). Keep internal component padding (`gutter-sm`, `gutter-md`) distinct from page section spacing (`section-sm`, `section-lg`).

```yaml
spacing:
  gutter-xs: 4px
  gutter-sm: 8px
  gutter-md: 16px
  gutter-lg: 24px
  gutter-xl: 32px
  page-margin: 16px
  section-sm: 24px
  section-lg: 48px
  touch-min: 44px
```

## Elevation & Depth

Hierarchy is conveyed through **subtle tactile depth** and **tonal layering** rather than GPU-expensive effects:

- **Clay-like Card Surfaces:** Opportunity cards sit on `surface-container-lowest` (`#FFFFFF`) against a `surface` (`#F9FAF6`) canvas, framed by a crisp `1px` border (`outline-variant`) and an optional `2px` solid bottom edge (`border-b-2`) to give a light physical card feel without blur.
- **No Heavy GPU Effects (Mandatory Constraint):** Strictly avoid `backdrop-blur` (except minimal `backdrop-blur-sm` only if strictly necessary on a sticky header, and prefer solid/95% opaque surfaces instead), multi-layer `box-shadow` stacks, or large diffused shadows. Keep depth crisp, flat, and instant to composite on budget smartphones.

## Shapes

Friendly, approachable geometry with clear visual containment. Cards use `12px` (`md`) corners so they feel like physical index cards on a board, while buttons and inputs use `8px` (`DEFAULT`) and category badges use `full` pill radii for instant scannability.

```yaml
rounded:
  sm: 4px
  DEFAULT: 8px
  md: 12px
  lg: 16px
  full: 9999px
```

## Motion & Micro-interaction

Motion is **instant, lightweight, and restrained** to respect budget phone GPUs and slow connections:

- **What moves:** Button press feedback, filter chip selection, and simple opacity/translate transitions on drawers or modals.
- **What stays still:** Cards do not float, bounce, or parallax on scroll. Nothing loops.
- **GPU-safe properties only:** Animate only `transform` and `opacity`; never animate `box-shadow`, `filter`, `width`, or `height`. Honour `prefers-reduced-motion`.

```yaml
motion:
  state-change:
    duration: 100ms
    delay: 0ms
    timingFunction: ease-out
  surface-enter:
    duration: 180ms
    delay: 0ms
    timingFunction: cubic-bezier(0.2, 0, 0, 1)
  surface-exit:
    duration: 120ms
    delay: 0ms
    timingFunction: cubic-bezier(0.3, 0, 1, 1)
```

## Voice & Content Strategy

Copy is written for first-time, non-technical users—students, local youth, and neighborhood business or NGO organizers—who want to find or post an opportunity in under a minute.

- **Tone of voice:** Direct, welcoming, and practical. Plain everyday language over corporate or startup jargon (say *"Post an opportunity"*, not *"Submit a listing requisition"*).
- **Capitalisation:** Sentence case for headings, buttons, and filter chips (*"Find local gigs"*, *"Save for later"*).
- **Button & action labels:** Clear verb + noun phrases naming the exact outcome (*"Apply in 2 steps"*, *"Post to board"*, *"Filter by skill"*).
- **Empty & error states:** Always pair an empty or offline state with a clear next step (*"No opportunities match 'Graphic Design' yet. Clear filters to see all 18 local posts."*).
- **Numbers & dates:** Short relative dates (*"Posted 2h ago"*, *"Closes Fri, Dec 18"*) and tabular numerals for stipends and hours.

## Components

Component implementations live as individual HTML sticker sheet files in
`components/`. Each file contains the canonical, styled HTML components with
`<!-- COMPONENT: name -->` comment markers. Read each file before use.

- **Badge** → `@components/badge.html` — `badge-numeric`, `badge-dot`
- **Button** → `@components/button.html` — `button-primary`, `button-icon`, `button-with-icon`
- **Card** → `@components/card.html` — `card-elevated`, `card-action`, `card-interactive`, `card-interactive-2`
- **Typography** → `@components/typography.html` — `typography-display`, `typography-body`, `typography-label`
