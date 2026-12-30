# Fretless — Frontend Design Specification

## 1. Design Direction

**Fretless** is a desktop-first guitar scale and fretboard learning application. The name combines **fretboard** and **effortless**, reflecting the goal of making scale learning and fretboard navigation easier to understand and practice. Use “Fretless” consistently as the product name in the application shell, window title, documentation, and branded UI.

Its
interface should feel like a focused musical instrument, not an admin
dashboard.

The fretboard is the primary visual element. Give it the most screen
space in learning and practice workflows.

Design priorities: - Easy to understand without instructions. - Simple,
predictable navigation. - Clear visual hierarchy. - Readable fretboard
labels. - Minimal cognitive overload. - Consistent controls and
interaction patterns.

## 2. Design Principles

### Simplicity

-   Use descriptive labels and familiar controls.
-   Group related controls together.
-   Avoid deeply nested navigation.
-   Prefer contextual controls over separate settings pages.
-   Keep advanced options out of the way until needed.

### Visual hierarchy

Prioritize the screen in this order: 1. Interactive fretboard. 2. Scale
and key selection. 3. Position and view controls. 4. Scale information.
5. Secondary settings.

The selected scale, root key, and viewing mode must always be clear.

### Consistency

Reuse the same selectors, buttons, note indicators, spacing, and
interaction patterns throughout the application.

## 3. Color System

Use this brand palette:

  -----------------------------------------------------------------------
  Color                   Hex                     Intended use
  ----------------------- ----------------------- -----------------------
  Dark Plum               `#5f0f40`               Brand accent and
                                                  restrained emphasis

  Crimson                 `#9a031e`               Errors and destructive
                                                  states

  Orange                  `#fb8b24`               Root-note indicator and
                                                  important highlights

  Burnt Orange            `#e36414`               Secondary highlights
                                                  and active interactions

  Deep Teal               `#0f4c5c`               Primary controls and
                                                  selected navigation
  -----------------------------------------------------------------------

### Dark theme neutrals

  Token            Hex         Intended use
  ---------------- ----------- -----------------------------
  Background       `#111418`   Main application background
  Surface          `#191e24`   Sidebar and main panels
  Elevated         `#222a32`   Cards, menus, and dialogs
  Border           `#303943`   Borders and separators
  Primary text     `#f3f4f6`   Main text
  Secondary text   `#a3adb8`   Supporting text
  Muted text       `#78838e`   Tertiary and disabled text

### Color usage rules

-   Orange: root notes.
-   Teal: primary actions and selected navigation.
-   Burnt orange: secondary highlights.
-   Plum: restrained brand emphasis.
-   Crimson: errors and destructive actions.
-   Do not use every brand color at full intensity at the same time.
-   Color must communicate meaning, not merely decorate.
-   Never rely on color alone: combine color with note names, scale
    degrees, shapes, or labels.
-   Verify contrast for text and interactive states.

The application supports **dark mode only**. Do not implement a light
theme, theme selector, or light-mode design tokens.

## 4. Typography

### Primary typeface: Inter

Use Inter throughout the interface, with the system fallback:

`Inter, "Segoe UI", sans-serif`

Inter is recommended because it is neutral, readable at compact desktop
UI sizes, and works well for navigation, labels, controls, and
instructional text.

Optional: use IBM Plex Mono for technical readouts such as frequency and
MIDI values. Do not use a monospaced font for general interface text.

### Type scale

  Element                       Size   Weight
  ----------------------- ---------- --------
  Page title                    24px      600
  Section heading               18px      600
  Card heading                  16px      600
  Body text                     14px      400
  Navigation                    14px      500
  Button text                   14px      500
  Supporting text               12px      400
  Fretboard note labels     13--15px      600
  Scale degree labels       12--13px      600

Use comfortable line heights. Avoid making all text bold.

## 5. Application Layout

### Main window

Use a desktop-first layout with a persistent sidebar and a flexible main
content area.

``` text
+-------------------------------------------------------+
| Logo / App Name                         Window Controls|
+-------------+-----------------------------------------+
|             |                                         |
| SIDEBAR     |             MAIN CONTENT                |
|             |                                         |
| Dashboard   |                                         |
| Scale       |                                         |
| Explorer    |                                         |
| Pattern     |                                         |
| Trainer     |                                         |
| Fretboard   |                                         |
| Trainer     |                                         |
| Audio       |                                         |
| Detection   |                                         |
| Settings    |                                         |
|             |                                         |
+-------------+-----------------------------------------+
```

### Sidebar

-   Show application name or logo.
-   Provide Dashboard, Scale Explorer, Pattern Trainer, Fretboard
    Trainer, Audio Detection, and Settings.
-   Use clear icon-and-label navigation.
-   Make the active module obvious.
-   Keep the sidebar fixed-width on normal desktop sizes.
-   Allow it to collapse when window space is constrained.
-   Avoid excessive nested navigation.

### Main content

-   Use consistent padding and spacing.
-   Avoid excessive card nesting.
-   Keep the main working area spacious.
-   Let the fretboard occupy most of the available width in
    scale-learning screens.

## 6. Fretboard Visual Design

The fretboard is the most important reusable frontend component.

### Requirements

-   Render the fretboard using SVG.
-   Support six strings and a configurable fret count, initially 22.
-   Show fret markers and string labels.
-   Support note, root-note, selected-note, and detected-note
    indicators.
-   Support note-name, scale-degree, and hidden-label modes.
-   Support responsive sizing and horizontal scrolling.
-   Keep string and fret alignment accurate at every supported size.

### Note states

  State                Visual treatment
  -------------------- --------------------------------------
  Root note            Orange-filled marker
  Other scale note     Teal-filled marker
  Selected note        Strong outline or selected treatment
  Detected note        Temporary animated outline
  Outside-scale note   Muted or hidden, depending on view

Root notes must remain visually distinct from other scale notes.

### Interaction

-   Hovering a note shows its note name, octave, and scale degree when
    available.
-   Clicking a note selects it.
-   Selected notes have a visible state.
-   Interactions must not cause layout shifts.
-   Do not make the fretboard so small that note labels become
    unreadable.

## 7. Reusable Frontend Components

Suggested organization:

``` text
components/
├── layout/
│   ├── AppSidebar
│   ├── AppHeader
│   └── MainLayout
├── fretboard/
│   ├── Fretboard
│   ├── FretboardString
│   ├── FretboardFret
│   ├── FretboardNote
│   └── FretboardControls
├── scale/
│   ├── ScaleSelector
│   ├── KeySelector
│   ├── ScaleInfo
│   ├── ScaleFormula
│   └── PositionSelector
├── practice/
│   ├── ExerciseCard
│   ├── ExerciseFeedback
│   └── ProgressIndicator
└── ui/
    ├── Button
    ├── Select
    ├── Tabs
    ├── Tooltip
    └── Dialog
```

These are logical groupings, not mandatory component names.

## 8. Interaction and Animation

Use subtle, purposeful transitions: - Smooth movement when changing
fretboard positions. - Smooth horizontal scrolling. - Clear
selected-state transitions. - Brief feedback when a note is detected.

Avoid decorative motion, animated backgrounds, and transitions that
interfere with audio feedback. Animation must not introduce noticeable
input-to-display latency.

## 9. Responsive Desktop Behavior

Support these initial window sizes: - 1920×1080 - 1600×900 - 1366×768 -
Smaller resizable desktop windows where practical

When the full fretboard cannot fit: - Enable horizontal scrolling. -
Keep string labels visible where practical. - Preserve readable note
markers. - Avoid compressing fret spacing until labels become illegible.

## 10. Frontend Quality Requirements

-   Use TypeScript strict mode.
-   Build reusable components.
-   Keep music calculations out of visual components.
-   Keep fretboard rendering logic centralized.
-   Use predictable state management.
-   Provide empty, loading, error, and disabled states.
-   Support keyboard navigation where appropriate.
-   Provide accessible labels and tooltips.
-   Avoid unnecessary dependencies and duplicated logic.

## 11. Design Acceptance Criteria

The frontend is accepted when: 1. A new user can identify the main
navigation without instructions. 2. The selected scale and key are
immediately visible. 3. The fretboard is the dominant element in
scale-learning screens. 4. Root notes are easy to distinguish. 5.
Position View and Full Fretboard View are easy to switch between. 6.
Controls are understandable without extensive tooltips. 7. Text and
fretboard labels remain readable at supported window sizes. 8. The
interface does not feel overcrowded. 9. The application uses dark mode
exclusively. 10. Interaction patterns remain consistent across modules.
