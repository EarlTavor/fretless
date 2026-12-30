---
title: Phase 2 — Domain Music Engine, SQLite Persistence & Settings
version: "1.0"
date_created: "2026-12-30"
last_updated: "2026-12-30"
owner: "Fretless Engineering"
tags: [domain, music-theory, sqlite, settings, architecture, wails-v3, phase-2]
---

# Introduction

This specification defines the complete, implementation-ready contract for **Phase 2 — Domain Music Engine, SQLite Persistence & Settings** of **Fretless**, a desktop-first, local-only, dark-mode-only guitar scale and fretboard learning application. Building on the verified Phase 1 Wails v3 foundation, Phase 2 delivers three core capabilities:

1. The pure-Go, zero-external-dependency music theory and fretboard geometry engine in `internal/domain/music` (12 chromatic keys, 6 initial scales, 4 six-string tunings, 3 pluggable `PositionStrategy` implementations, octave repeats, adjacent-position overlaps, and Position/Full fretboard projection).
2. Pure-Go local persistence via `modernc.org/sqlite` in Write-Ahead Logging (WAL) mode with forward-only embedded SQL migrations (`001_initial.sql` creating the singleton `app_settings` table).
3. End-to-end Settings management across `internal/domain/settings`, `internal/application/settings`, `SettingsService` (Wails v3 IPC + typed `settings:updated` event + clean shutdown), regenerated TypeScript bindings, `useSettingsStore`, and the dark-only Settings feature UI (`frontend/src/features/settings/`).

This document is structured for unambiguous consumption by both human developers and Generative AI coding agents.

---

## 1. Purpose & Scope

### 1.1 Purpose

Establish the single source of truth for music theory, local SQLite persistence, and application settings before Phase 3 introduces `ScaleService` and the centralized SVG fretboard renderer.

### 1.2 Phase Numbering Reconciliation

> **Doc-vs-Phase Drift Notice:** [Software Architecture Specification](../architecture.md) §10 numbers the Wails v3 scaffold as **Phase 0** and reserves **Phase 1** for Domain Music Engine, SQLite, and Settings. Because [Phase 1 — Initial Development Setup](./phase-1-initial-development.md) shifted `docs/phases/` numbering by `+1`, **this document (`docs/phases/phase-2-domain-sqlite-settings.md`) corresponds strictly to `docs/architecture.md` §10 "Phase 1 — Domain Music Engine, SQLite & Settings".**

| `docs/phases/` File | `docs/architecture.md` §10 Phase | Scope Summary |
| :--- | :--- | :--- |
| `phase-1-initial-development.md` | Phase 0 | Wails v3 scaffold, tooling, dark-only shell, `SystemService` (Complete) |
| **`phase-2-domain-sqlite-settings.md`** | **Phase 1** | **`internal/domain/music`, `modernc.org/sqlite` + migrations, `SettingsService` + Settings UI (This Spec)** |
| `phase-3-scale-explorer-fretboard.md` *(future)* | Phase 2 | `ScaleService`, `useScaleSelectionStore`, centralized SVG `shared/fretboard/` |
| `phase-4-trainers-and-dashboard.md` *(future)* | Phase 3 | `internal/domain/practice`, `PracticeService`, `DashboardService`, Trainers + Dashboard UI |
| `phase-5-audio-detection.md` *(future)* | Phase 4 | `internal/domain/audio`, `malgo` native audio capture, `AudioService`, Audio Detection UI |

### 1.3 Confirmed Architectural Decisions

All open design decisions were explicitly confirmed before finalizing this specification:

| # | Decision | Confirmed Choice | Rationale |
| :---: | :--- | :--- | :--- |
| **A1** | **SQLite `001_initial.sql` scope & format** | Create `app_settings` **only** using typed columns + `id INTEGER PRIMARY KEY CHECK (id = 1)` singleton constraint and column `CHECK`/default constraints. Defer `study_history`, `practice_sessions`, and `exercise_attempts` to Phase 3 (`002_*.sql`) and Phase 4 (`003_*.sql`). | Avoids unused tables in Phase 2 while proving the forward-only embedded migration pipeline end-to-end with strict SQL-level integrity. |
| **A2** | **`AudioSettings` fields & Audio UI before `malgo`** | Include `ChannelMode` (`auto` \| `left` \| `right` \| `mono_mix`, default `auto`), `InputDeviceName` (string, default `""`), `InputDeviceID` (string, default `""`), `DetectionThreshold` in dBFS (`[-80.0, -5.0]`, default `-45.0`), and `ReferenceA4Hz` (`[415.0, 466.0]`, default `440.0`) now. In Settings → Audio, render editable controls for Detection Threshold, Reference A4 Hz, and Channel Mode, plus explicitly disabled/informational controls for Input Device selection and Input Level meter stating live capture arrives in Phase 5. | Reconciles [domain-model.md](../domain-model.md) §12 and [audio-processing.md](../audio-processing.md) §2.3 upfront, avoids an extra breaking settings migration later, and keeps Phase 2 pure-Go with zero `malgo`/CGO dependency. |
| **A3** | **Domain music catalog scope** | Implement all **12 chromatic root keys**, all **6 initial scales** (`minor_pentatonic`, `major_pentatonic`, `major_scale`, `natural_minor`, `minor_blues`, `major_blues`), all **4 six-string tunings** (`standard_6`, `drop_d`, `eb_standard`, `dadgad`), and all **3 `PositionStrategy` implementations** (`pentatonic_5pos`, `caged`, `3nps`) plus fretboard projection and `ErrIncompatibleStrategy` handling. Defer `standard_7`, `bass_4`, and extra strategies. | Proves 5-position, 7-position, chord-anchored, and alternate-tuning compatibility/error rules thoroughly via pure-Go unit tests before Phase 3 UI work begins. |
| **A4** | **`AppearanceSettings.UIScale`** | Discrete validated presets (`0.9`, `1.0`, `1.1`, `1.25` displayed as `90%`, `100%`, `110%`, `125%`, default `1.0`) applied live to `document.documentElement.style.fontSize = `${uiScale * 100}%`` via `useSettingsStore` synchronized with the `settings:updated` Wails v3 event. | Predictable, accessible typography/spacing scaling with zero arbitrary-value layout breakage and no light-mode tokens. |
| **D1** | **`PreferredAccidental` naming** | Standardize on `PreferredAccidental` (correcting the `PreferredAccident` typo in [domain-model.md](../domain-model.md) §12). | Clean, unambiguous Go struct field and JSON key (`preferredAccidental`). |
| **D2** | **Module boundaries (`ScaleService` / SVG)** | Keep `ScaleService` and `shared/fretboard/` in Phase 3; Phase 2 consumes `internal/domain/music` via `SettingsService.ListTunings()` + validation and verifies the full theory/projection engine via pure-Go tests. | Matches [architecture.md](../architecture.md) §10 roadmap and keeps Phase 2 focused and testable. |

### 1.4 Explicitly In Scope

- Shared domain sentinel errors (`internal/domain/errors.go`).
- Pure-Go music theory, fretboard geometry, catalog, configurable `PositionStrategy` engine, and fretboard projection (`internal/domain/music`).
- Settings domain entities, defaults, and strict validation (`internal/domain/settings`).
- Settings application ports, use cases, and event emitter interface (`internal/application/settings`).
- OS-agnostic config/database path resolution (`internal/infrastructure/paths`).
- Pure-Go SQLite connection manager, WAL pragmas, embedded forward-only migration runner, `001_initial.sql` (`app_settings` only), and settings repository (`internal/infrastructure/sqlite`).
- Wails v3 `SettingsService` (`GetSettings`, `UpdateSettings`, `ListTunings`, `ServiceShutdown`), DTOs, typed `settings:updated` event registration/emitter, clean error translation (`internal/delivery/wails`), explicit composition root wiring in `main.go`, and regenerated TypeScript bindings (`wails3 generate bindings -ts -i -clean`).
- Frontend `@features/*` path alias (`tsconfig.json`, `vite.config.ts`) and ESLint feature boundary rules (`eslint.config.js`).
- Reusable dark-only form primitives in `frontend/src/shared/ui/` (e.g., `Select`, `SegmentedControl`, `Slider` / numeric input).
- `useSettingsStore` (`frontend/src/stores/useSettingsStore.ts`) with boot hydration, `settings:updated` synchronization, and live `UIScale` application.
- `frontend/src/features/settings/` module (API wrapper, components, public `index.ts`) integrated into `MainLayout.tsx` when `activeModule === "settings"`.

### 1.5 Explicitly Out of Scope (Non-Goals)

Do **not** implement any of the following in Phase 2:

- `ScaleService`, `useScaleSelectionStore`, Scale Explorer UI, or SVG fretboard rendering (`frontend/src/shared/fretboard/`).
- `study_history`, `practice_sessions`, or `exercise_attempts` SQLite tables or migrations.
- `internal/domain/practice`, `PracticeService`, `DashboardService`, Pattern Trainer, Fretboard Trainer, or Dashboard analytics UI.
- `internal/domain/audio`, `github.com/gen2brain/malgo`, CGO audio capture, WASAPI device enumeration, live input level metering, or `AudioService`.
- Extended-range or bass tunings (`standard_7`, `bass_4`), custom user-created scales/tunings, or extra teaching systems beyond `pentatonic_5pos`, `caged`, and `3nps`.
- Light mode, light-mode CSS tokens, or theme switchers.
- User accounts, cloud sync, telemetry, or any product non-goal listed in [product-design.md](../product-design.md) §12.
- Empty speculative directories or stub files for Phases 3–5.

### 1.6 Intended Audience & Assumptions

- **Audience:** Solo developer and AI coding agents implementing Phase 2 natively on Windows 11 (`windows/amd64`) using Windows PowerShell `5.1+`.
- **Verified Phase 1 Baseline Assumed Ready:**
  - Go `1.27` (`go.mod` `module fretless`, `github.com/wailsapp/wails/v3 v3.2.0`).
  - Wails CLI `v3.2.0`, `wails3 task`, MinGW-w64 GCC on `PATH` (for `go test -race ./...`).
  - `golangci-lint` v2 with [`.golangci.yml`](../../.golangci.yml) (enabling `sqlclosecheck`, `rowserrcheck`, `noctx`, `exhaustive`, `errorlint`, `paralleltest`, `gosec`, `godot`, `gofumpt`, `goimports`).
  - Frontend locked versions in [`frontend/package.json`](../../frontend/package.json): `react ^18.2.0`, `react-dom ^18.2.0`, `typescript ^5.2.2`, `vite ^8.2.4`, `tailwindcss ^4.3.5`, `@tailwindcss/vite ^4.3.5`, `zustand ^5.1.1`, `vitest ^5.1.2`, `@wailsio/runtime 3.2.0`, `eslint ^10.17.0`, `typescript-eslint ^8.79.0`.
  - Existing [`Taskfile.yml`](../../Taskfile.yml) builds pure-Go (`CGO_ENABLED: "0"`) and regenerates TS interfaces via `wails3 generate bindings -ts -i -clean`.

---

## 2. Definitions & Phase 1 Baseline

### 2.1 Existing Phase 1 Reusable Assets

Reuse these verified files rather than duplicating or replacing them:

| Asset Path | Current Role | Phase 2 Reuse / Modification |
| :--- | :--- | :--- |
| [`main.go`](../../main.go) | Explicit composition root registering `SystemService`, window `1600×900` (min `1024×680`), `#111418`. | Update to resolve DB path, open SQLite + run migrations, wire `SettingsService` + event emitter, register `settings:updated` event. |
| [`internal/delivery/wails/dto.go`](../../internal/delivery/wails/dto.go) | Holds `AppInfoDTO` and package doc comment. | Add `AppSettingsDTO`, `FretboardSettingsDTO`, `AudioSettingsDTO`, `PracticeSettingsDTO`, `AppearanceSettingsDTO`, `TuningSummaryDTO` (or dedicated `settings_dto.go`). |
| [`internal/delivery/wails/system_service.go`](../../internal/delivery/wails/system_service.go) | Exposes `GetAppInfo() AppInfoDTO`. | Leave unchanged; verify alongside `SettingsService`. |
| [`Taskfile.yml`](../../Taskfile.yml) | Defines `build` (`CGO_ENABLED: "0"`), `bindings` (`-ts -i -clean`), `test:go`, `test:fe`, `check`. | Reuse directly (no new build tool required). |
| [`.golangci.yml`](../../.golangci.yml) | Strict v2 lint configuration. | Comply with all active rules (especially `sqlclosecheck`, `rowserrcheck`, `noctx`, `exhaustive`, `paralleltest`, `godot`, `gofumpt`). |
| [`frontend/src/shared/ui/Card.tsx`](../../frontend/src/shared/ui/Card.tsx) | Reusable dark-only surface card primitive. | Reuse for Settings sections. |
| [`frontend/src/shared/wails/useWailsEvent.ts`](../../frontend/src/shared/wails/useWailsEvent.ts) | Wraps `@wailsio/runtime` `Events.On` and returns `unsubscribe` cleanup. | Reuse for subscribing to `settings:updated`. |
| [`frontend/src/shared/styles/tokens.css`](../../frontend/src/shared/styles/tokens.css) | Dark-only CSS custom properties + Tailwind v4 `@theme inline`. | Reuse all tokens verbatim (zero new light-mode tokens). |
| [`frontend/src/stores/useNavigationStore.ts`](../../frontend/src/stores/useNavigationStore.ts) | Tracks `activeModule` (all 6 IDs including `"settings"`) and `isSidebarCollapsed`. | Reuse unchanged. |
| [`frontend/src/stores/useSystemStore.ts`](../../frontend/src/stores/useSystemStore.ts) | Reference Zustand + Wails IPC store pattern (`idle` \| `loading` \| `ready` \| `error`). | Follow the same async state pattern in `useSettingsStore.ts`. |
| [`frontend/src/app/MainLayout.tsx`](../../frontend/src/app/MainLayout.tsx) | Renders `AppSidebar`, `AppHeader`, and `PlaceholderModuleView`. | Update to render `<SettingsView />` when `activeModule === "settings"`. |
| [`frontend/src/app/App.tsx`](../../frontend/src/app/App.tsx) | Triggers `fetchAppInfo()` on mount. | Also hydrate `useSettingsStore`, subscribe to `settings:updated`, and apply live `UIScale` to `document.documentElement.style.fontSize`. |

### 2.2 Definitions & Acronyms

| Term / Acronym | Exact Definition in This Specification |
| :--- | :--- |
| **`PitchClass`** | Integer `0..11` representing a chromatic tone modulo octave and enharmonic spelling (`C=0`, `C#/Db=1`, …, `B=11`). |
| **`SpelledNote`** | Diatonic `Letter` (`C..B`, `0..6`) plus `Accidental` (`-2=bb`, `-1=b`, `0=natural`, `+1=#`, `+2=##`). |
| **`MIDINote`** | Integer `0..127` representing absolute **sounding** pitch in 12-TET (`C4=60`, `A4=69`, guitar low open `E2=40`). |
| **`Interval`** | Pitch distance storing `Semitones`, `GenericStep` (`0..6`), `Quality` (`P`, `m`, `M`, `A`, `d`), and canonical `Symbol`. |
| **`ScaleDegree`** | Functional label of a tone relative to a scale's root (e.g., `1`, `b3`, `4`, `b5`, `5`, `b7`), backed by an `Interval`. |
| **`ScaleDefinition`** | Root-independent, instrument-independent scale formula in the static Go catalog. |
| **`ScaleInstance`** | A `ScaleDefinition` bound to a concrete root `SpelledNote`, yielding spelled `ScaleNote`s and pitch-class membership lookup. |
| **`TeachingSystem`** | Named pedagogical framework for organizing a scale across a neck (`pentatonic_5pos`, `caged`, `3nps`). |
| **`PositionStrategy`** | Pluggable interface/algorithm implementing a `TeachingSystem` to compute `[]ScalePosition` for a `ScaleInstance` and `InstrumentConfig`. |
| **`ScalePosition`** | One contiguous playable region generated by a `PositionStrategy` containing `Index`, `Label`, `FretRange`, `OctaveVariants`, and `Locations`. |
| **`OctaveVariants`** | Additional `[]FretRange` placements of the same canonical position shifted by `±12` frets that remain fully inside `[0, FretCount]`. |
| **`PositionConnection`** | Set breakdown (`SharedLocations`, `PrimaryOnly`, `AdjacentOnly`) describing overlap between two adjacent `ScalePosition`s. |
| **`FretboardProjection`** | View-ready computed output combining `ScaleInstance`, `InstrumentConfig`, `ViewMode`, `LabelMode`, `ActivePosition`, `ViewportFocusRange`, `Positions`, and `Notes`. |
| **WAL** | Write-Ahead Logging — SQLite journaling mode improving desktop concurrency and durability. |
| **dBFS** | Decibels relative to full scale (`0.0 dBFS` = maximum digital amplitude `1.0`; quiet gate thresholds are negative, e.g., `-45.0 dBFS`). |
| **DTO** | Data Transfer Object — flat JSON-serializable Go struct exposed over Wails v3 IPC. |
| **TDD** | Test-Driven Development — write failing test first, verify it fails for the expected reason, write minimal passing implementation, refactor. |

---

## 3. Requirements, Constraints & Guidelines

### 3.1 Functional & Architectural Requirements

#### Domain Errors & Music Engine (`internal/domain`)
- **REQ-001 (Sentinel Errors):** Define shared domain sentinel errors in `internal/domain/errors.go`: `ErrInvalidInput`, `ErrNotFound`, `ErrIncompatibleStrategy`, and `ErrAudioUnavailable`.
- **REQ-002 (12-TET & Sounding Pitch Math):** `internal/domain/music` must model `PitchClass` (`0..11`), `Letter` (`0..6`), `Accidental` (`-2..+2`), `SpelledNote`, `MIDINote` (`0..127`), and `FrequencyHz`. All guitar pitches use **sounding pitch** (Standard low open `E` = `E2` = MIDI `40` ≈ `82.41 Hz`, never written `E3`). All frequency conversion helpers (`MIDIToFreq`, `FreqToMIDI`, `CentsOffset`) must accept an explicit `referenceA4Hz` parameter (defaulting to `440.0` via constant `DefaultReferenceA4Hz`).
- **REQ-003 (Deterministic Enharmonic Spelling):** Implement diatonic scale spelling using `Letter` + `GenericStep` and `PitchClass` + `Semitones`, deriving signed shortest accidental offsets in `[-2, +2]` so 5-, 6-, and 7-note scales spell correctly (e.g., `F Major` yields `Bb`, never `A#`). Handle enharmonic octave boundaries (`B#3` = MIDI `60`, `Cb4` = MIDI `59`) when pairing `SpelledNote` with `MIDINote`.
- **REQ-004 (12 Chromatic Root Keys):** Provide canonical root key definitions covering all 12 chromatic keys (`C`, `Db`, `D`, `Eb`, `E`, `F`, `F#`, `G`, `Ab`, `A`, `Bb`, `B`, with `Gb` accepted when passed/parsed as a valid `SpelledNote` and `PreferredAccidental` controlling chromatic display formatting).
- **REQ-005 (Initial 6-Scale Catalog):** Provide immutable static Go definitions for all 6 initial scales: `minor_pentatonic`, `major_pentatonic`, `major_scale`, `natural_minor`, `minor_blues`, and `major_blues` with exact formulas, semitones, generic steps, step patterns, categories, and descriptions matching [domain-model.md](../domain-model.md) §4.5.
- **REQ-006 (4 Six-String Tunings & Fretboard Geometry):** Provide immutable static Go definitions for `standard_6`, `drop_d`, `eb_standard`, and `dadgad`. Use explicit 1-based `StringNumber` (`1` = thinnest/highest, `6` = thickest/lowest) and `Fret` (`0` = open string). Support configurable `InstrumentConfig.FretCount` in `[12, 24]` (default `22`), forward lookup (`PitchAt`), inverse absolute-pitch lookup (`LocationsForPitch`), inverse pitch-class lookup (`LocationsForPitchClass`), and fret inlay marker derivation (`[3, 5, 7, 9, 12, 15, 17, 19, 21, 24]` filtered to `<= FretCount`).
- **REQ-007 (3 Configurable `PositionStrategy` Implementations):** Define the `PositionStrategy` interface and register three concrete strategies in `Catalog`:
  - `pentatonic_5pos`: 5 positions for `minor_pentatonic`, `major_pentatonic`, `minor_blues`, `major_blues`.
  - `caged`: 5 chord-anchored positions (`C Shape`, `A Shape`, `G Shape`, `E Shape`, `D Shape`) for `major_scale`, `natural_minor`, `major_pentatonic`, `minor_pentatonic`.
  - `3nps`: 7 mode-indexed positions (strictly 3 notes per string) for 7-note diatonic scales (`major_scale`, `natural_minor`).
  - Template-anchored strategies (`pentatonic_5pos`, `caged`) must return `false` from `Supports(scale, tuning)` (yielding `domain.ErrIncompatibleStrategy` on generation) for tunings that alter standard interval spacing (specifically `dadgad`). `3nps` operates algorithmically across all 4 tunings for compatible 7-note scales, and rejects 5- and 6-note scales with `domain.ErrIncompatibleStrategy`.
  - Wait-free compatibility note: every `FretLocation` emitted inside a `ScalePosition` must satisfy `scaleInstance.ContainsPitchClass(PitchAt(tuning, loc).PitchClass())`.
- **REQ-008 (Octave Repeats & Adjacent Overlaps):** Each generated `ScalePosition` must compute canonical `FretRange` + `Locations` plus `OctaveVariants` (`±12` fret shifts fully within `[0, FretCount]`). Provide `ConnectPositions(primary, adjacent)` returning `PositionConnection` (`SharedLocations`, `PrimaryOnly`, `AdjacentOnly`).
- **REQ-009 (Fretboard Projection):** Provide `ProjectFretboard(req)` returning `FretboardProjection` for both `ViewMode` values (`position` and `full`) and `LabelMode` values (`note`, `degree`, `hidden`), computing note states (`root`, `scale`, `muted`), `ViewportFocusRange` (active position range padded with 1–2 context frets, clamped to `[0, FretCount]`), and never mutating `ScaleID`, `RootKey`, or `TeachingSystemID` when toggling `ViewMode`.

#### Settings Domain & Application (`internal/domain/settings`, `internal/application/settings`)
- **REQ-010 (Settings Domain Model & Defaults):** Define `AppSettings` composed of:
  - `FretboardSettings`: `FretCount` (`12..24`, default `22`), `TuningID` (must exist in `music.Catalog`, default `"standard_6"`), `DefaultLabelMode` (`note` \| `degree` \| `hidden`, default `note`), `DefaultViewMode` (`position` \| `full`, default `full`), `PreferredAccidental` (`auto` \| `sharp` \| `flat`, default `auto`).
  - `AudioSettings`: `InputDeviceID` (string, default `""`), `InputDeviceName` (string, default `""`), `ChannelMode` (`auto` \| `left` \| `right` \| `mono_mix`, default `auto`), `DetectionThreshold` (dBFS float64, `[-80.0, -5.0]`, default `-45.0`), `ReferenceA4Hz` (float64, `[415.0, 466.0]`, default `440.0`).
  - `PracticeSettings`: `DefaultDifficulty` (`beginner` \| `intermediate` \| `advanced`, default `beginner`), `StrictSpelling` (bool, default `false`), `DefaultQuestionCount` (`5..50`, default `10`).
  - `AppearanceSettings`: `UIScale` (discrete set `{0.9, 1.0, 1.1, 1.25}`, default `1.0`). Zero light-mode or theme fields.
  - Provide `Default()` and `Validate(tuningExists func(string) bool) error` returning wrapped `domain.ErrInvalidInput` with clear field-level messages.
- **REQ-011 (Application Ports & Use Cases):** `internal/application/settings` must define small consumer-owned interfaces (`Repository`, `TuningCatalog`, `EventEmitter`), propagate `context.Context` into repository operations, expose `GetSettings(ctx)`, `UpdateSettings(ctx, next)`, and `ListTunings()`, validate before persisting, and emit `settings:updated` **only after** persistence succeeds.

#### Infrastructure (`internal/infrastructure/paths`, `internal/infrastructure/sqlite`)
- **REQ-012 (OS-Agnostic Storage Path):** `internal/infrastructure/paths` must resolve the database path via `os.UserConfigDir()` + `filepath.Join(configDir, appDirName, "fretless.db")` (resolving to `%APPDATA%\fretless\fretless.db` on Windows), creating parent directories with `os.MkdirAll(dir, 0o750)`.
- **REQ-013 (Pure-Go SQLite & WAL Configuration):** Open SQLite with `modernc.org/sqlite` (zero CGO), apply `journal_mode(WAL)`, `busy_timeout(5000)`, `foreign_keys(1)`, and `db.SetMaxOpenConns(1)`. Expose `Close() error` on the wrapper or handle.
- **REQ-014 (Embedded Forward-Only Migrations):** Embed SQL files via `//go:embed migrations/*.sql`. Maintain a `schema_migrations (version TEXT PRIMARY KEY, applied_at TEXT NOT NULL)` table. Run unapplied migrations in sorted filename order, each inside a single transaction. For Phase 2, include **only** `001_initial.sql` creating `app_settings` with typed columns, `CHECK (id = 1)`, column `CHECK` constraints, and seeding the singleton default row idempotently (`INSERT OR IGNORE`).

#### Wails v3 Delivery & Bindings (`internal/delivery/wails`, `main.go`)
- **REQ-015 (`SettingsService` & Lifecycle):** Expose a cohesive `SettingsService` registered via `application.NewService(...)` with RPC methods `GetSettings() (AppSettingsDTO, error)`, `UpdateSettings(req AppSettingsDTO) (AppSettingsDTO, error)`, and `ListTunings() []TuningSummaryDTO`. Implement `ServiceShutdown() error` to close the SQLite database cleanly. Register `SettingsService` before future `AudioService` so reverse shutdown always stops audio before closing SQLite.
- **REQ-016 (Typed Event & Error Translation):** Register `EventSettingsUpdated = "settings:updated"` with `application.RegisterEvent[AppSettingsDTO](EventSettingsUpdated)`. Emit via a thin `EventEmitter` adapter implementing `internal/application/settings.EventEmitter`. Map sentinel domain errors in `internal/delivery/wails/errors.go` to clean user-facing messages — never leak raw SQL or driver error strings.
- **REQ-017 (Bindings Generation):** Regenerate TypeScript interface bindings via `wails3 generate bindings -ts -i -clean` into `frontend/bindings/`.

#### Frontend (`frontend/`)
- **REQ-018 (Feature Path Alias & ESLint Boundaries):** Add `"@features/*": ["./src/features/*"]` to `frontend/tsconfig.json` and `frontend/vite.config.ts`. Extend `frontend/eslint.config.js` to enforce:
  - `src/shared/**` cannot import `@app/*`, `@stores/*`, `@features/*`, or `@bindings/*`.
  - `src/app/**` and `src/features/*/components/**` cannot import `@bindings/*` directly.
  - Cross-feature imports must go only through `@features/<name>` (`index.ts`) — never deep paths like `@features/settings/components/*`.
- **REQ-019 (`useSettingsStore` & Boot Hydration):** Create `frontend/src/stores/useSettingsStore.ts` calling generated `SettingsService.GetSettings()`, `SettingsService.UpdateSettings()`, and `SettingsService.ListTunings()` with explicit `'idle' | 'loading' | 'ready' | 'error'` load state and `'idle' | 'saving' | 'saved' | 'error'` save state. Hydrate in `App.tsx` on mount, subscribe to `"settings:updated"` via `useWailsEvent`, and apply `UIScale` live to `document.documentElement.style.fontSize`.
- **REQ-020 (Settings Feature UI):** Build `frontend/src/features/settings/` exporting `SettingsView` from `index.ts` and render it from `MainLayout.tsx` when `activeModule === "settings"`. Organize into 4 clean dark-only `Card` sections matching [product-design.md](../product-design.md) §10:
  1. **Fretboard:** Fret count (`12–24`), Tuning (populated from `ListTunings()`), Default Label Mode, Default View Mode, Preferred Accidental.
  2. **Audio:** Editable Detection Threshold (`dBFS`), Reference A4 Hz (rendered with `font-mono`), Channel Mode; explicitly disabled Input Device selector and Input Level meter placeholder labeled as arriving in Phase 5 (Audio Detection).
  3. **Practice:** Default Difficulty, Strict Spelling toggle, Default Question Count (`5–50`).
  4. **Appearance:** Dark Mode Only indicator (read-only, no toggle) and UI Scale discrete preset selector (`90%`, `100%`, `110%`, `125%`).
  - Provide explicit Save / Reset-to-Defaults (or dirty-state Save + Cancel) feedback, inline validation errors, and retry state on load failure.

### 3.2 Security & Hygiene Requirements

- **SEC-001 (Parameterized SQL Only):** Every SQL read/write query must use `?` bind parameters — zero string interpolation or concatenation of values.
- **SEC-002 (Error Hygiene):** IPC error responses returned by `SettingsService` must never leak raw SQL statements, file system internals, or driver stack traces.
- **SEC-003 (Local File Permissions):** Create the app config directory with restricted mode `0o750` (not `0o777`).
- **SEC-004 (Zero Outbound Network Calls):** Phase 2 introduces no runtime HTTP requests, telemetry, or external font/asset fetches.

### 3.3 Constraints

- **CON-001 (`internal/domain` Purity):** `internal/domain/...` may import the Go standard library only (zero Wails, `database/sql`, `modernc.org/sqlite`, or `malgo` imports).
- **CON-002 (Pure-Go Build Preserved):** `CGO_ENABLED=0` desktop builds (`wails3 task build`) must continue to succeed; `modernc.org/sqlite` requires no CGO.
- **CON-003 (No `malgo` in Phase 2):** `github.com/gen2brain/malgo` must **not** appear in `go.mod`.
- **CON-004 (No Hand-Edited Bindings):** Never manually edit files under `frontend/bindings/`.
- **CON-005 (Strict TypeScript):** Maintain `"strict": true` and `"noUncheckedIndexedAccess": true` in `frontend/tsconfig.json`.
- **CON-006 (No Music Math in React):** React components and Zustand stores must never compute intervals, frequencies, scale spellings, or fretboard positions.
- **CON-007 (Dark-Only Palette):** Use only existing tokens from `frontend/src/shared/styles/tokens.css`; zero light-mode tokens or theme toggles.
- **CON-008 (`.golangci.yml` v2 Compliance):** All Go code must pass `golangci-lint run ./...` cleanly, including `sqlclosecheck`, `rowserrcheck`, `noctx`, `exhaustive`, `errorlint`, `paralleltest`, `godot`, `gofumpt`, and `goimports`.
- **CON-009 (TDD Mandate):** Follow the `/test-driven-development` skill for all Go and React/TypeScript implementation code.
- **CON-010 (Go Skill Routing):** Load `samber/cc-skills-golang@golang-how-to` before writing any Go code during implementation.

### 3.4 Guidelines & Patterns

- **GUD-001 (Accessible Non-Color State Cues):** Combine color with explicit text labels, borders, icons, `aria-invalid`, `aria-describedby`, `role="status"`, and visible focus rings — never communicate errors, disabled controls, or active presets by color alone.
- **GUD-002 (Explicit Constructor DI):** Construct repositories, catalogs, use cases, event emitters, and Wails services explicitly in `main.go` (no globals, no `init()` wiring).
- **GUD-003 (Exported Surface Hygiene):** Keep helper methods unexported (`camelCase`) or annotate with `//wails:internal` / `//wails:ignore` so generated bindings expose only intentional RPC methods.
- **GUD-004 (Technical Readouts Typography):** Apply `font-mono` (`IBM Plex Mono`) to numeric Hz (`440.0 Hz`) and dBFS (`-45.0 dBFS`) readouts while keeping general labels and headings in `Inter`.
- **GUD-005 (Minimal Card Nesting):** Render each Settings section as a single flat `Card` (no nested bordered cards inside cards).
- **PAT-001 (Consumer-Owned Interfaces):** Define `Repository`, `TuningCatalog`, and `EventEmitter` inside `internal/application/settings`, not in `internal/infrastructure/sqlite`.
- **PAT-002 (Immutable Catalogs):** Expose defensive copies from catalog query methods (`ListScales`, `ListTunings`, `ListTeachingSystems`) so callers cannot mutate package state.
- **PAT-003 (Context-Aware SQL):** Use `QueryRowContext`, `QueryContext`, and `ExecContext` throughout `internal/infrastructure/sqlite` (`noctx` compliant).
- **PAT-004 (Store-Mediated IPC):** Following Phase 1's `useSystemStore` pattern, `useSettingsStore` invokes generated bindings from `@bindings/*`; React components under `features/settings/components/` interact only with `useSettingsStore` or `features/settings/api/`.
- **PAT-005 (Zero Speculative Migrations):** Add new SQL tables strictly in the phase that first uses them.

---

## 4. Interfaces & Data Contracts

### 4.1 Target Phase 2 Directory Structure

```text
fretless/
├── go.mod                                    # [UPDATED] Add modernc.org/sqlite (no malgo)
├── go.sum                                    # [UPDATED]
├── main.go                                   # [UPDATED] Wire paths, sqlite, catalog, settingsUC, event emitter, SettingsService
├── internal/
│   ├── domain/                               # [NEW] Go stdlib only
│   │   ├── errors.go                         # [NEW] Sentinel errors
│   │   ├── music/                            # [NEW] Instrument-agnostic theory + fretboard + strategies
│   │   │   ├── pitch.go                      # PitchClass, Letter, Accidental, SpelledNote, MIDINote, FrequencyHz, math
│   │   │   ├── pitch_test.go
│   │   │   ├── interval.go                   # IntervalQuality, Interval, ScaleDegree, spelling helper
│   │   │   ├── scale.go                      # ScaleCategory, ScaleDefinition, ScaleNote, ScaleInstance
│   │   │   ├── scale_test.go
│   │   │   ├── fretboard.go                  # StringSpec, Tuning, InstrumentConfig, FretLocation, ranges, inlays
│   │   │   ├── fretboard_test.go
│   │   │   ├── strategy.go                   # TeachingSystem, PositionStrategy, ScalePosition, PositionConnection, OctaveVariants
│   │   │   ├── strategy_pentatonic.go        # pentatonic_5pos strategy
│   │   │   ├── strategy_caged.go             # caged strategy
│   │   │   ├── strategy_3nps.go              # 3nps strategy
│   │   │   ├── strategy_test.go
│   │   │   ├── projection.go                 # ViewMode, LabelMode, NoteState, ProjectedNote, FretboardProjection
│   │   │   ├── projection_test.go
│   │   │   └── catalog.go                    # Catalog (12 keys, 6 scales, 4 tunings, 3 strategies)
│   │   └── settings/                         # [NEW]
│   │       ├── settings.go                   # AppSettings, sub-structs, enums, Default(), Validate()
│   │       └── settings_test.go
│   ├── application/                          # [NEW]
│   │   └── settings/
│   │       ├── ports.go                      # Repository, TuningCatalog, EventEmitter interfaces
│   │       ├── usecases.go                   # UseCases (GetSettings, UpdateSettings, ListTunings)
│   │       └── usecases_test.go
│   ├── infrastructure/                       # [NEW]
│   │   ├── paths/
│   │   │   ├── paths.go                      # DatabaseFile(appDirName string) (string, error)
│   │   │   └── paths_test.go
│   │   └── sqlite/
│   │       ├── db.go                         # Open(dbPath string), WAL/pragmas, Migrate(), Close()
│   │       ├── migrate.go                    # Embedded forward-only migration runner (//go:embed migrations/*.sql)
│   │       ├── settings_repo.go              # Implements application/settings.Repository
│   │       ├── settings_repo_test.go
│   │       └── migrations/
│   │           └── 001_initial.sql           # app_settings singleton table ONLY
│   └── delivery/
│       └── wails/
│           ├── dto.go                        # [EXISTING] AppInfoDTO (+ unchanged SystemService)
│           ├── system_service.go             # [EXISTING]
│           ├── system_service_test.go        # [EXISTING]
│           ├── errors.go                     # [NEW] Domain -> user-safe IPC error translation
│           ├── events.go                     # [NEW] EventSettingsUpdated registration & EventEmitter adapter
│           ├── settings_dto.go               # [NEW] AppSettingsDTO, sub-DTOs, TuningSummaryDTO, mappers
│           ├── settings_service.go           # [NEW] SettingsService (GetSettings, UpdateSettings, ListTunings, ServiceShutdown)
│           └── settings_service_test.go      # [NEW]
└── frontend/
    ├── tsconfig.json                         # [UPDATED] Add "@features/*": ["./src/features/*"]
    ├── vite.config.ts                        # [UPDATED] Add "@features" alias
    ├── eslint.config.js                      # [UPDATED] Add feature import boundary rules
    ├── bindings/                             # [REGENERATED] via `wails3 generate bindings -ts -i -clean`
    └── src/
        ├── app/
        │   ├── App.tsx                       # [UPDATED] Hydrate settings, subscribe settings:updated, apply UIScale
        │   ├── MainLayout.tsx                # [UPDATED] Route activeModule === "settings" to SettingsView
        │   └── App.test.tsx                  # [UPDATED] Verify Settings routing & UIScale integration
        ├── stores/
        │   ├── useNavigationStore.ts         # [EXISTING]
        │   ├── useSystemStore.ts             # [EXISTING]
        │   ├── useSettingsStore.ts           # [NEW] Settings state, load/save/update, UIScale helper
        │   └── useSettingsStore.test.ts      # [NEW]
        ├── shared/
        │   └── ui/
        │       ├── Card.tsx                  # [EXISTING]
        │       ├── SelectField.tsx           # [NEW] Reusable dark-only labeled select control
        │       ├── SegmentedControl.tsx      # [NEW] Reusable dark-only radio/segmented selector
        │       └── ToggleField.tsx           # [NEW] Reusable dark-only accessible checkbox/toggle
        └── features/                         # [NEW]
            └── settings/
                ├── index.ts                  # Public barrel exporting SettingsView
                ├── components/
                │   ├── SettingsView.tsx
                │   ├── FretboardSection.tsx
                │   ├── AudioSection.tsx
                │   ├── PracticeSection.tsx
                │   └── AppearanceSection.tsx
                └── SettingsView.test.tsx
```

### 4.2 Go Domain Contracts

#### `internal/domain/errors.go`

```go
package domain

import "errors"

var (
	ErrInvalidInput         = errors.New("invalid input")
	ErrNotFound             = errors.New("not found")
	ErrIncompatibleStrategy = errors.New("incompatible position strategy")
	ErrAudioUnavailable     = errors.New("audio unavailable")
)
```

#### `internal/domain/music` Key Types, Constants & Functions

- **Constants:** `DefaultReferenceA4Hz = 440.0`, `MinFretCount = 12`, `MaxFretCount = 24`, `DefaultFretCount = 22`.
- **Enums & Value Types:**
  - `PitchClass uint8` (`0..11`), `Letter uint8` (`0..6`), `Accidental int8` (`-2..+2`), `MIDINote uint8` (`0..127`), `FrequencyHz float64`.
  - `SpelledNote{Letter, Accidental}` with `PitchClass() PitchClass`, `String() string`, `MIDI(octave int) (MIDINote, error)`, `SpelledOctave(midi MIDINote) int`.
  - Pure pitch math:
    - `MIDIToFreq(midi MIDINote, referenceA4Hz float64) (FrequencyHz, error)`
    - `FreqToMIDI(freq FrequencyHz, referenceA4Hz float64) (exactMIDI float64, nearest MIDINote, cents float64, err error)`
    - `CentsOffset(freq FrequencyHz, target MIDINote, referenceA4Hz float64) (float64, error)`
    - `CanonicalRootKeys() []SpelledNote` (12 keys: `C, Db, D, Eb, E, F, F#, G, Ab, A, Bb, B`).
    - `FormatPitchClass(pc PitchClass, preferredAccidental string) string` (`"auto" | "sharp" | "flat"`).
  - `IntervalQuality` (`"P" | "m" | "M" | "A" | "d"`), `Interval{Semitones, GenericStep, Quality, Symbol}`, `ScaleDegree{Interval, Label}`.
  - `ScaleCategory` (`"pentatonic" | "major_minor" | "blues"`), `ScaleDefinition{ID, Name, Category, Degrees, StepPattern, Description}`, `ScaleNote{Spelled, PitchClass, Degree}`, `ScaleInstance{Definition, Root, Notes}` with `ContainsPitchClass(pc PitchClass) bool`, `DegreeOf(pc PitchClass) (*ScaleDegree, bool)`.
  - `StringSpec{Number, OpenPitch, Label}`, `Tuning{ID, Name, Strings}`, `InstrumentConfig{Tuning, FretCount}`, `FretLocation{StringNumber, Fret}`, `FretRange{Min, Max}`, `StringRange{Min, Max}`.
  - Geometry helpers: `PitchAt(tuning Tuning, loc FretLocation) (MIDINote, error)`, `LocationsForPitch(instrument InstrumentConfig, midi MIDINote) []FretLocation`, `LocationsForPitchClass(instrument InstrumentConfig, pc PitchClass) []FretLocation`, `InlayFrets(fretCount int) []int`.
  - Strategy & projection types:
    - `ViewMode` (`"position" | "full"`), `LabelMode` (`"note" | "degree" | "hidden"`), `NoteState` (`"root" | "scale" | "selected" | "detected" | "muted"`).
    - `TeachingSystem{ID, Name, Description, CompatibleScaleIDs}`.
    - `ScalePosition{Index, Label, FretRange, OctaveVariants, Locations}`.
    - `PositionConnection{PrimaryIndex, AdjacentIndex, SharedLocations, PrimaryOnly, AdjacentOnly}`.
    - `PositionStrategy` interface:
      ```go
      type PositionStrategy interface {
          System() TeachingSystem
          Supports(scale ScaleDefinition, tuning Tuning) bool
          Generate(instance ScaleInstance, instrument InstrumentConfig) ([]ScalePosition, error)
      }
      ```
    - `ConnectPositions(primary, adjacent ScalePosition) PositionConnection`.
    - `ProjectionRequest{Instance, Instrument, Strategy, ViewMode, LabelMode, ActivePosition}`.
    - `ProjectFretboard(req ProjectionRequest) (FretboardProjection, error)`.
  - `Catalog` (`NewDefaultCatalog() *Catalog`):
    - `ListScales() []ScaleDefinition`, `GetScale(id string) (ScaleDefinition, error)`
    - `ListTunings() []Tuning`, `GetTuning(id string) (Tuning, error)`, `HasTuning(id string) bool`
    - `ListTeachingSystems(scaleID string) []TeachingSystem`, `GetStrategy(id string) (PositionStrategy, error)`
    - `InstantiateScale(scaleID string, root SpelledNote) (ScaleInstance, error)`

#### Initial Catalog Table (Immutable Go Definitions)

| Scale ID | Name | Category | Formula | Semitones | Generic Steps | Step Pattern |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `minor_pentatonic` | Minor Pentatonic | `pentatonic` | `1 - b3 - 4 - 5 - b7` | `[0, 3, 5, 7, 10]` | `[0, 2, 3, 4, 6]` | `m3 - W - W - m3 - W` |
| `major_pentatonic` | Major Pentatonic | `pentatonic` | `1 - 2 - 3 - 5 - 6` | `[0, 2, 4, 7, 9]` | `[0, 1, 2, 4, 5]` | `W - W - m3 - W - m3` |
| `major_scale` | Major Scale | `major_minor` | `1 - 2 - 3 - 4 - 5 - 6 - 7` | `[0, 2, 4, 5, 7, 9, 11]` | `[0, 1, 2, 3, 4, 5, 6]` | `W - W - H - W - W - W - H` |
| `natural_minor` | Natural Minor | `major_minor` | `1 - 2 - b3 - 4 - 5 - b6 - b7` | `[0, 2, 3, 5, 7, 8, 10]` | `[0, 1, 2, 3, 4, 5, 6]` | `W - H - W - W - H - W - W` |
| `minor_blues` | Minor Blues | `blues` | `1 - b3 - 4 - b5 - 5 - b7` | `[0, 3, 5, 6, 7, 10]` | `[0, 2, 3, 4, 4, 6]` | `m3 - W - H - H - m3 - W` |
| `major_blues` | Major Blues | `blues` | `1 - 2 - b3 - 3 - 5 - 6` | `[0, 2, 3, 4, 7, 9]` | `[0, 1, 2, 2, 4, 5]` | `W - H - H - m3 - W - m3` |

| Tuning ID | Name | Open Pitches (Str 6 → Str 1) | MIDI Open Pitches | Interval Pattern Preserved? |
| :--- | :--- | :--- | :--- | :---: |
| `standard_6` | Standard (E) | `E2 A2 D3 G3 B3 E4` | `[40, 45, 50, 55, 59, 64]` | Yes (`P4-P4-P4-M3-P4`) |
| `drop_d` | Drop D | `D2 A2 D3 G3 B3 E4` | `[38, 45, 50, 55, 59, 64]` | String 6 shifted `-2` st (handled by `pentatonic_5pos`/`caged`? **Note:** see §9.4 below — only interval-preserving tunings share standard templates; `drop_d` returns `ErrIncompatibleStrategy` for `caged`/`pentatonic_5pos` unless adjusted, while `3nps` works algorithmically!) |
| `eb_standard` | Eb Standard | `Eb2 Ab2 Db3 Gb3 Bb3 Eb4` | `[39, 44, 49, 54, 58, 63]` | Yes (`P4-P4-P4-M3-P4`, transposed `-1` st) |
| `dadgad` | DADGAD | `D2 A2 D3 G3 A3 D4` | `[38, 45, 50, 55, 57, 62]` | No (`P5-P4-P4-M2-P4`) — incompatible with `pentatonic_5pos` & `caged` |

> **Compatibility Precision:** Check exact interval delta between adjacent strings (`strings[i+1].OpenPitch - strings[i].OpenPitch`). A template-anchored strategy (`pentatonic_5pos`, `caged`) returns `Supports(scale, tuning) == true` iff `scale.ID` is compatible **and** `len(tuning.Strings) == 6` with adjacent intervals `[+5, +5, +5, +4, +5]` (`standard_6`, `eb_standard`). Algorithmic `3nps` returns `Supports(scale, tuning) == true` iff `len(scale.Degrees) == 7` (all 4 tunings, including `drop_d` and `dadgad`).

#### `internal/domain/settings` Validation Bounds Table

| Field | Type | Default | Allowed Values / Range |
| :--- | :--- | :--- | :--- |
| `Fretboard.FretCount` | `int` | `22` | `12 <= x <= 24` |
| `Fretboard.TuningID` | `string` | `"standard_6"` | Must exist in `music.Catalog` |
| `Fretboard.DefaultLabelMode` | `music.LabelMode` | `"note"` | `"note" \| "degree" \| "hidden"` |
| `Fretboard.DefaultViewMode` | `music.ViewMode` | `"full"` | `"position" \| "full"` |
| `Fretboard.PreferredAccidental` | `AccidentalPreference` | `"auto"` | `"auto" \| "sharp" \| "flat"` |
| `Audio.InputDeviceID` | `string` | `""` | Any string (<= 512 chars) |
| `Audio.InputDeviceName` | `string` | `""` | Any string (<= 256 chars) |
| `Audio.ChannelMode` | `ChannelMode` | `"auto"` | `"auto" \| "left" \| "right" \| "mono_mix"` |
| `Audio.DetectionThreshold` | `float64` | `-45.0` | Finite, `-80.0 <= x <= -5.0` (dBFS) |
| `Audio.ReferenceA4Hz` | `float64` | `440.0` | Finite, `415.0 <= x <= 466.0` (Hz) |
| `Practice.DefaultDifficulty` | `DifficultyLevel` | `"beginner"` | `"beginner" \| "intermediate" \| "advanced"` |
| `Practice.StrictSpelling` | `bool` | `false` | `true \| false` |
| `Practice.DefaultQuestionCount` | `int` | `10` | `5 <= x <= 50` |
| `Appearance.UIScale` | `float64` | `1.0` | Exact match in `{0.9, 1.0, 1.1, 1.25}` |

### 4.3 Application Layer Contract (`internal/application/settings`)

```go
package settings

import (
	"context"

	"fretless/internal/domain/music"
	domainsettings "fretless/internal/domain/settings"
)

type Repository interface {
	Get(ctx context.Context) (domainsettings.AppSettings, error)
	Save(ctx context.Context, next domainsettings.AppSettings) error
}

type TuningCatalog interface {
	ListTunings() []music.Tuning
	HasTuning(id string) bool
}

type EventEmitter interface {
	EmitSettingsUpdated(next domainsettings.AppSettings)
}
```

- `UseCases.GetSettings(ctx)` returns stored settings; if the repository returns `domain.ErrNotFound`, returns `domainsettings.Default()` without error.
- `UseCases.UpdateSettings(ctx, next)` validates `next` via `next.Validate(uc.tunings.HasTuning)`. On validation failure, returns the wrapped `domain.ErrInvalidInput` **without** calling `repo.Save` or `emitter.EmitSettingsUpdated`. On success, persists via `repo.Save`, emits via `emitter.EmitSettingsUpdated`, and returns `next`.
- `UseCases.ListTunings()` delegates to `uc.tunings.ListTunings()`.

### 4.4 SQLite Persistence Contract (`internal/infrastructure/sqlite`)

- **Database Path (`internal/infrastructure/paths`):**
  - Windows: `%APPDATA%\fretless\fretless.db` via `os.UserConfigDir()` + `filepath.Join(dir, "fretless", "fretless.db")`.
  - Directory created via `os.MkdirAll(filepath.Dir(dbPath), 0o750)`.
- **Driver & Pragmas:**
  - Driver import: `_ "modernc.org/sqlite"` (pure Go, driver name `"sqlite"`).
  - Open DSN pragmas (or immediate `ExecContext` on open): `PRAGMA journal_mode = WAL;`, `PRAGMA busy_timeout = 5000;`, `PRAGMA foreign_keys = ON;`.
  - Connection pool: `db.SetMaxOpenConns(1)`.
- **Migration Tracker DDL (`migrate.go`):**
  ```sql
  CREATE TABLE IF NOT EXISTS schema_migrations (
      version    TEXT PRIMARY KEY,
      applied_at TEXT NOT NULL
  );
  ```
- **Migration File (`internal/infrastructure/sqlite/migrations/001_initial.sql`):**
  ```sql
  CREATE TABLE IF NOT EXISTS app_settings (
      id                      INTEGER PRIMARY KEY CHECK (id = 1),
      fret_count              INTEGER NOT NULL DEFAULT 22
                              CHECK (fret_count BETWEEN 12 AND 24),
      tuning_id               TEXT    NOT NULL DEFAULT 'standard_6',
      default_label_mode      TEXT    NOT NULL DEFAULT 'note'
                              CHECK (default_label_mode IN ('note', 'degree', 'hidden')),
      default_view_mode       TEXT    NOT NULL DEFAULT 'full'
                              CHECK (default_view_mode IN ('position', 'full')),
      preferred_accidental    TEXT    NOT NULL DEFAULT 'auto'
                              CHECK (preferred_accidental IN ('auto', 'sharp', 'flat')),
      audio_input_device_id   TEXT    NOT NULL DEFAULT '',
      audio_input_device_name TEXT    NOT NULL DEFAULT '',
      audio_channel_mode      TEXT    NOT NULL DEFAULT 'auto'
                              CHECK (audio_channel_mode IN ('auto', 'left', 'right', 'mono_mix')),
      audio_threshold_dbfs    REAL    NOT NULL DEFAULT -45.0
                              CHECK (audio_threshold_dbfs BETWEEN -80.0 AND -5.0),
      audio_reference_a4_hz   REAL    NOT NULL DEFAULT 440.0
                              CHECK (audio_reference_a4_hz BETWEEN 415.0 AND 466.0),
      practice_difficulty     TEXT    NOT NULL DEFAULT 'beginner'
                              CHECK (practice_difficulty IN ('beginner', 'intermediate', 'advanced')),
      practice_strict_spell   INTEGER NOT NULL DEFAULT 0
                              CHECK (practice_strict_spell IN (0, 1)),
      practice_question_count INTEGER NOT NULL DEFAULT 10
                              CHECK (practice_question_count BETWEEN 5 AND 50),
      ui_scale                REAL    NOT NULL DEFAULT 1.0
                              CHECK (ui_scale IN (0.9, 1.0, 1.1, 1.25)),
      updated_at              TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
  );

  INSERT OR IGNORE INTO app_settings (id) VALUES (1);
  ```

### 4.5 Wails v3 Service, DTO & Event Contracts (`internal/delivery/wails`)

- **Event Constant:** `const EventSettingsUpdated = "settings:updated"` registered via `application.RegisterEvent[AppSettingsDTO](EventSettingsUpdated)`.
- **DTOs (`settings_dto.go`, camelCase JSON tags):**
  - `FretboardSettingsDTO`: `fretCount`, `tuningId`, `defaultLabelMode`, `defaultViewMode`, `preferredAccidental`.
  - `AudioSettingsDTO`: `inputDeviceId`, `inputDeviceName`, `channelMode`, `detectionThreshold`, `referenceA4Hz`.
  - `PracticeSettingsDTO`: `defaultDifficulty`, `strictSpelling`, `defaultQuestionCount`.
  - `AppearanceSettingsDTO`: `uiScale`.
  - `AppSettingsDTO`: `fretboard`, `audio`, `practice`, `appearance`.
  - `TuningSummaryDTO`: `id`, `name`, `stringCount`, `labels` (`[]string`, low-to-high e.g. `["E", "A", "D", "G", "B", "e"]`).
- **Service Methods (`SettingsService`):**
  - `GetSettings() (AppSettingsDTO, error)`
  - `UpdateSettings(req AppSettingsDTO) (AppSettingsDTO, error)`
  - `ListTunings() []TuningSummaryDTO`
  - `ServiceShutdown() error` — closes the injected `io.Closer` (`sqlite.DB`) cleanly.
- **Error Mapping (`errors.go`):**
  - `errors.Is(err, domain.ErrInvalidInput)` → returns `err.Error()` (validation text only, no SQL).
  - `errors.Is(err, domain.ErrNotFound)` → `"requested resource was not found"`.
  - `errors.Is(err, domain.ErrIncompatibleStrategy)` → `"selected teaching system is incompatible with this scale or tuning"`.
  - Any other error → generic `"an unexpected internal error occurred"` (logging details server-side without leaking SQL/paths to the UI).
- **Composition Root (`main.go`):**
  - Resolve DB path → `sqlite.Open(dbPath)` → `db.Migrate(ctx)` → `music.NewDefaultCatalog()` → `sqlite.NewSettingsRepo(db)` → `wailsdelivery.RegisterEvents()` → `emitter := wailsdelivery.NewEventEmitter(app)` (or setter wired once `app` exists) → `settingsUC := settingsapp.NewUseCases(settingsRepo, catalog, emitter)` → `settingsService := wailsdelivery.NewSettingsService(settingsUC, db)`.
  - Register `SettingsService` first in `application.Options.Services` so future `AudioService` shuts down before SQLite closes.

### 4.6 Frontend Contracts

- **`useSettingsStore` (`frontend/src/stores/useSettingsStore.ts`):**
  - State: `settings: AppSettingsDTO | null`, `tunings: TuningSummaryDTO[]`, `loadStatus: 'idle' | 'loading' | 'ready' | 'error'`, `saveStatus: 'idle' | 'saving' | 'saved' | 'error'`, `errorMessage: string | null`.
  - Actions:
    - `loadSettings(): Promise<void>` — fetches `SettingsService.GetSettings()` and `SettingsService.ListTunings()` in parallel, transitions `loadStatus`, applies `uiScale` to `document.documentElement.style.fontSize`.
    - `saveSettings(next: AppSettingsDTO): Promise<boolean>` — calls `SettingsService.UpdateSettings(next)`, updates `settings`, applies `uiScale`, sets `saveStatus: 'saved'` (or `'error'` with clean message).
    - `applyExternalUpdate(next: AppSettingsDTO): void` — called by `useWailsEvent("settings:updated")` to keep store and `document.documentElement.style.fontSize` synchronized.
- **`features/settings/index.ts`:**
  - Exports `SettingsView` only (no internal subcomponents or API helpers leaked).
- **ESLint Boundary Additions (`frontend/eslint.config.js`):**
  - Block `src/features/*/components/**/*.{ts,tsx}` from importing `@bindings/*`.
  - Block `src/features/*/**/*.{ts,tsx}` from deep-importing `@features/<other>/*/*` (cross-feature imports must be `@features/<name>` only).

---

## 5. Acceptance Criteria

### Domain Music Engine (`internal/domain/music`)
- **AC-001**: Given all 6 scales in `Catalog` instantiated across all 12 canonical chromatic keys, When `ScaleInstance` is built, Then every instance has the expected note count, root at degree `1` (`Semitones == 0`), unique pitch classes (except enharmonic/scale-specific checks), and diatonically accurate spellings (including `F Major` containing `Bb` and `Db Major` containing `Db, Eb, F, Gb, Ab, Bb, C`).
- **AC-002**: Given `MIDIToFreq`, `FreqToMIDI`, and `CentsOffset`, When converting `A4` (MIDI `69`) with `440.0 Hz`, `E2` (MIDI `40`), and alternate `432.0 Hz`, Then frequencies match 12-TET to within `0.01 Hz` and cents deviations remain in `[-50, +50]`.
- **AC-003**: Given `SpelledNote` enharmonic boundary notes `B#3` (MIDI `60`) and `Cb4` (MIDI `59`), When calling `SpelledOctave`, Then `B#` reports octave `3` and `Cb` reports octave `4`.
- **AC-004**: Given `standard_6` with 22 frets, When calling `LocationsForPitch(instrument, 64)` (`E4`), Then all 5 valid locations are returned: `(1,0), (2,5), (3,9), (4,14), (5,19)`.
- **AC-005**: Given **A Minor Pentatonic** (`pentatonic_5pos`, `standard_6`, 22 frets), When generating positions, Then 5 positions are returned, Position 1 occupies frets `5–8` with octave variant `17–20`, Position 4 occupies `12–15` with open octave variant `0–3`, and `ConnectPositions(pos1, pos2)` yields the 6 exact shared locations (`(6,8), (5,7), (4,7), (3,7), (2,8), (1,8)`).
- **AC-006**: Given **C Major** (`standard_6`, 22 frets), When generating with `caged` vs `3nps`, Then `caged` produces 5 chord-anchored positions (E-Shape `7–10`, 17 notes) and `3nps` produces 7 positions (Pattern 1 `8–13`, 18 notes, strictly 3 notes per string).
- **AC-007**: Given every `ScalePosition` generated by any compatible strategy, When inspecting all `Locations`, Then every location satisfies `scaleInstance.ContainsPitchClass(PitchAt(tuning, loc).PitchClass())`.
- **AC-008**: Given incompatible combinations (`dadgad` with `pentatonic_5pos` or `caged`; `drop_d` with `pentatonic_5pos` or `caged`; `minor_pentatonic` or `minor_blues` with `3nps`), When generating positions, Then `errors.Is(err, domain.ErrIncompatibleStrategy)` is `true`.
- **AC-009**: Given a `FretboardProjection` built in `position` mode and switched to `full` mode, When comparing metadata, Then `Scale.Definition.ID`, `Scale.Root`, and `TeachingSystemID` remain identical while `ViewportFocusRange` adjusts cleanly to `[0, FretCount]`.

### SQLite Persistence & Migrations (`internal/infrastructure/sqlite`)
- **AC-010**: Given a fresh path inside `t.TempDir()`, When `sqlite.Open` and `Migrate` run, Then `journal_mode` equals `wal`, `foreign_keys` equals `1`, `schema_migrations` records `001_initial.sql`, and `app_settings` contains exactly row `id = 1` with default values.
- **AC-011**: Given an already-migrated DB, When `Open` and `Migrate` execute a second time, Then migrations are idempotent and user-saved values are preserved intact.
- **AC-012**: Given an attempted raw `INSERT INTO app_settings (id) VALUES (2)`, When executed against SQLite, Then the `CHECK (id = 1)` constraint rejects the insert.
- **AC-013**: Given updated `AppSettings` saved via `SettingsRepo.Save`, When closing and reopening the DB, Then `SettingsRepo.Get` returns identical values across all 4 settings sections.
- **AC-014**: Given `paths.DatabaseFile("fretless")` on Windows, Then it resolves under `os.UserConfigDir()` ending in `fretless\fretless.db` without hardcoded separators.

### Wails v3 `SettingsService` & Bindings
- **AC-015**: Given invalid settings input (e.g., `fretCount = 30`, unknown `tuningId`, `referenceA4Hz = 500`, `uiScale = 1.15`, `detectionThreshold = 0`), When calling `UpdateSettings`, Then a clean `ErrInvalidInput` message is returned, SQLite is unchanged, and `settings:updated` is **not** emitted.
- **AC-016**: Given valid `UpdateSettings`, When the call succeeds, Then SQLite persists the change, `settings:updated` emits the updated `AppSettingsDTO`, and `ServiceShutdown()` closes the DB cleanly.
- **AC-017**: Given `wails3 generate bindings -ts -i -clean`, Then TypeScript interface bindings for `SettingsService` (`GetSettings`, `UpdateSettings`, `ListTunings`) and all DTOs generate cleanly under `frontend/bindings/`.

### Frontend Settings UI, Live Scaling & Boundaries
- **AC-018**: Given the running shell, When clicking **Settings** in the sidebar, Then `SettingsView` renders all 4 dark-only sections (`Fretboard`, `Audio`, `Practice`, `Appearance`) with explicit **Audio Phase 5 disabled placeholders** for Input Device and Input Level meter, and a read-only Dark Mode Only indicator (zero theme toggles).
- **AC-019**: Given the user selects UI Scale `125%` (`1.25`) and saves (or receives `settings:updated`), Then `document.documentElement.style.fontSize` updates immediately to `"125%"` and persists across reload.
- **AC-020**: Given a rejected `SettingsService.GetSettings()` call, When Settings renders, Then an accessible dark-crimson error state with a Retry button is displayed without crashing React.
- **AC-021**: Given ESLint flat config, When running `pnpm --dir frontend lint`, Then linting passes with `0` errors, and a temporary violation (`features/settings/components/` importing `@bindings/*`, or `shared/` importing `@features/*`) triggers `no-restricted-imports`.

### Build, Lint & Scope Hygiene
- **AC-022**: Given the complete Phase 2 implementation, Then `go mod` contains `modernc.org/sqlite` and **zero** `malgo`; `internal/domain/...` imports Go stdlib only; `go test -race ./...`, `golangci-lint run ./...`, `pnpm --dir frontend typecheck`, `pnpm --dir frontend lint`, `pnpm --dir frontend test`, `pnpm --dir frontend build`, and `CGO_ENABLED=0 wails3 task build` all succeed cleanly.

---

## 6. Test Automation Strategy

Following [AGENTS.md](../../AGENTS.md), **strict TDD** applies to every Go package and frontend module in Phase 2 (RED → confirm failure → GREEN → REFACTOR).

| Layer | Test Files | Key Cases Covered |
| :--- | :--- | :--- |
| **Domain Music (Pure Go)** | `internal/domain/music/*_test.go` | Table-driven parallel tests: 6 scales × 12 keys, diatonic spelling (`F Major`, `Db Major`, `A Minor Blues`), `B#3`/`Cb4` octave boundary, `MIDIToFreq`/`FreqToMIDI`/`CentsOffset` (`440 Hz`, `432 Hz`, `E2–E6`), `LocationsForPitch` across 4 tunings, `pentatonic_5pos` A Minor Pentatonic + `OctaveVariants` + `ConnectPositions`, `caged` vs `3nps` on C Major, scale-membership invariant across all generated positions, `ErrIncompatibleStrategy` cases, `ProjectFretboard` `position` ↔ `full` invariance. |
| **Domain Settings (Pure Go)** | `internal/domain/settings/settings_test.go` | Default validity, exact boundary tests (`fretCount` `11/12/24/25`, `detectionThreshold` `-80.1/-80/-5/-4.9`, `referenceA4Hz` `414.9/415/466/466.1`, `questionCount` `4/5/50/51`, `uiScale` valid presets vs `1.15`, `NaN`/`Inf` rejection), invalid enum/tuning rejections. |
| **Application Settings (Pure Go)** | `internal/application/settings/usecases_test.go` | In-memory fakes for `Repository`, `TuningCatalog`, `EventEmitter`: default fallback on `ErrNotFound`, valid save emits `settings:updated` once, validation error neither saves nor emits. |
| **Paths & SQLite (Integration)** | `internal/infrastructure/paths/paths_test.go`, `internal/infrastructure/sqlite/settings_repo_test.go` | `t.TempDir()` fresh DB creation, `PRAGMA journal_mode` = `wal`, `PRAGMA foreign_keys` = `1`, migration idempotency, `CHECK (id = 1)` enforcement, round-trip persistence across `Close()` + reopen, invalid column `CHECK` rejections. |
| **Wails Delivery (Unit)** | `internal/delivery/wails/settings_service_test.go` | DTO round-trip mapping, `ListTunings()` ordering & labels, error translation hides raw SQL/driver errors, `ServiceShutdown()` invokes closer cleanly. |
| **Frontend Stores & UI (Vitest + RTL)** | `useSettingsStore.test.ts`, `SettingsView.test.tsx`, `App.test.tsx` | Mocked generated bindings: load `idle -> loading -> ready/error`, save `idle -> saving -> saved/error`, `settings:updated` external sync, live `document.documentElement.style.fontSize` updates (`90%`–`125%`), 4 sections rendered, disabled Phase 5 audio fields + explanatory copy, inline error & retry, `activeModule === "settings"` routing. |
| **Static & Boundary Checks** | CLI checks | `golangci-lint run ./...` (v2), `pnpm --dir frontend typecheck`, `pnpm --dir frontend lint` (+ negative import-boundary probe deleted after verifying). |

- **Test Data Management:** Zero committed `.db` fixture files. Every SQLite test creates an isolated database inside `t.TempDir()`.
- **CI/CD & Coverage:** Automated CI pipelines are out of scope for Phase 2; aim for near-100% branch coverage on `internal/domain/music`, `internal/domain/settings`, `internal/application/settings`, and `useSettingsStore`.
- **Hardware / Performance:** No microphone or audio hardware required; no heavy benchmarks required yet (reserved for Phase 5 DSP).

---

## 7. Rationale & Context

| Decision / Drift Resolution | Rationale |
| :--- | :--- |
| **`app_settings` only in `001_initial.sql` (A1)** | Keeps schema strictly minimal to Phase 2 while exercising the exact embedded migration runner (`schema_migrations` + transactional apply) that Phases 3 and 4 will extend cleanly. |
| **Typed columns instead of JSON blobs (A1)** | Enforces domain bounds directly in SQLite (`CHECK` constraints), simplifies debugging, and avoids unvalidated silent schema drift inside opaque JSON strings. |
| **`AudioSettings` reconciled upfront (A2)** | Adding `ChannelMode` and `InputDeviceName` with dBFS `DetectionThreshold` now aligns [domain-model.md](../domain-model.md) and [audio-processing.md](../audio-processing.md) without forcing a migration rewrite when Phase 5 lands. |
| **All 4 six-string tunings & 3 strategies (A3)** | Exercises both template-anchored (`pentatonic_5pos`, `caged`) and algorithmic (`3nps`) strategies plus incompatibility handling (`dadgad`, `drop_d`) early while `internal/domain/music` has zero UI coupling. |
| **Discrete `UIScale` presets (A4)** | Changing root `font-size` across 4 tested presets (`90%`, `100%`, `110%`, `125%`) scales Tailwind `rem` spacing/typography predictably without breaking desktop layout bounds at `1024×680`. |
| **`PreferredAccidental` spelling (D1)** | Corrects the `PreferredAccident` typo in [domain-model.md](../domain-model.md) §12 before Wails generates permanent TypeScript bindings. |
| **Pure-Go `modernc.org/sqlite`** | Preserves fast `CGO_ENABLED=0` desktop builds through Phases 1–4 before Phase 5 introduces `malgo`. |
| **Static Go catalogs vs. SQLite user state** | Scales, tunings, and teaching systems are immutable version-controlled domain definitions referenced by stable string IDs — zero seed-data migration drift. |
| **`SettingsService` registered before future `AudioService`** | Wails v3 invokes `ServiceShutdown()` in reverse registration order, guaranteeing Phase 5 audio capture stops before SQLite closes. |

---

## 8. Dependencies & External Integrations

- **PLT-001 (Go Runtime):** Go `1.27+` (`windows/amd64` primary development host).
- **PLT-002 (Wails v3 Framework):** `v3.2.0` providing `application.Service` lifecycle hooks (`ServiceShutdown`), `application.RegisterEvent[T]`, and static-analysis TypeScript interface binding generation.
- **PLT-003 (Frontend Stack):** React `18.x`, TypeScript `5.x` strict mode, Vite `8.x`, Tailwind CSS `4.x`, Zustand `5.x`, Vitest `5.x` + React Testing Library.
- **INF-001 (Local Embedded Database):** Pure-Go SQLite engine (`modernc.org/sqlite`) supporting WAL mode, foreign keys, busy timeout, and `database/sql` integration without CGO.
- **INF-002 (OS Config Storage):** Standard OS user-configuration directory API (`os.UserConfigDir()` → `%APPDATA%` on Windows, `~/Library/Application Support` on macOS, `~/.config` on Linux).
- **DAT-001 (Embedded Migrations):** Compile-time embedded `.sql` files via Go `embed.FS`.
- **DAT-002 (Static Music Catalogs):** In-memory immutable Go definitions (scales, tunings, teaching systems).
- **EXT-001 (Package Registries — Install Time Only):** Go module proxy (`proxy.golang.org`) to fetch `modernc.org/sqlite` during Phase 2 setup; zero runtime external integrations.
- **COM-001 (Local-Only Privacy):** All user settings remain strictly on the local filesystem; zero network transmission.

---

## 9. Examples & Edge Cases

### 9.1 A Minor Pentatonic (`pentatonic_5pos`, `standard_6`, 22 Frets)

Scale notes: `A (1)`, `C (b3)`, `D (4)`, `E (5)`, `G (b7)`.

- **Position 1** (`FretRange{5, 8}`, `OctaveVariants: [{17, 20}]`):
  - Str 6 (`E2`): `5(A,1), 8(C,b3)`
  - Str 5 (`A2`): `5(D,4), 7(E,5)`
  - Str 4 (`D3`): `5(G,b7), 7(A,1)`
  - Str 3 (`G3`): `5(C,b3), 7(D,4)`
  - Str 2 (`B3`): `5(E,5), 8(G,b7)`
  - Str 1 (`E4`): `5(A,1), 8(C,b3)`
- **Position 2** (`FretRange{7, 10}`, `OctaveVariants: [{19, 22}]`).
- **`ConnectPositions(pos1, pos2).SharedLocations`:** exactly 6 locations: `(6,8)`, `(5,7)`, `(4,7)`, `(3,7)`, `(2,8)`, `(1,8)`.
- **Position 4** (`FretRange{12, 15}`): `OctaveVariants` includes open position `{0, 3}`.
- **Position 5** (`FretRange{14, 17}`): `OctaveVariants` includes `{2, 5}`.

### 9.2 C Major — `caged` vs `3nps` (Same `ScaleInstance`)

- `ScaleInstance` = `{C(1), D(2), E(3), F(4), G(5), A(6), B(7)}`.
- `caged` produces **5 positions**; `E Shape` spans frets `7–10` with **17 notes** (mixed 2/3 per string).
- `3nps` produces **7 positions**; `Pattern 1` (`Ionian`) spans frets `8–13` with **18 notes** (strictly 3 per string).
- Switching strategy leaves `ScaleInstance` unchanged.

### 9.3 Enharmonic Spelling & Octave Boundary Edge Cases

- **F Major:** `F, G, A, Bb, C, D, E` (uses `Bb`, never `A#`).
- **Db Major:** `Db, Eb, F, Gb, Ab, Bb, C`.
- **A Minor Blues:** `A, C, D, Eb, E, G` (`b5` blue note convention).
- **Enharmonic octave boundary:** `B#3` has `MIDINote = 60` (same sounding pitch as `C4`), yet `SpelledNote{B, #}.SpelledOctave(60) == 3`; `Cb4` has `MIDINote = 59`, yet `SpelledNote{C, b}.SpelledOctave(59) == 4`.

### 9.4 Alternate Tunings & Strategy Compatibility Edge Cases

- **`drop_d` (`D2-A2-D3-G3-B3-E4`):** `PitchAt(dropD, {6, 7}) == 45 (A2)` (shifted `+2` frets vs. `standard_6`). `LocationsForPitch(dropD, 64)` returns the 5 locations on Strings 1–5; String 6 would need fret `26` (excluded on 22- and 24-fret necks). Because String 6 interval changes from `P4` to `P5`, template-anchored `pentatonic_5pos` and `caged` return `ErrIncompatibleStrategy`, while algorithmic `3nps` succeeds for 7-note scales.
- **`dadgad` (`D2-A2-D3-G3-A3-D4`):** Returns `ErrIncompatibleStrategy` for `pentatonic_5pos` and `caged`; algorithmic `3nps` succeeds for 7-note scales, and `LocationsForPitch` / full-neck scale mapping work normally.
- **`eb_standard` (`Eb2-Ab2-Db3-Gb3-Bb3-Eb4`):** Preserves exact `[+5, +5, +5, +4, +5]` interval pattern, so all 3 strategies return `Supports == true` for their compatible scales.

### 9.5 SQLite & IPC Edge Cases

- **Fresh launch:** `%APPDATA%\fretless\` does not exist yet → `paths.DatabaseFile` + `os.MkdirAll` creates it with `0o750`, `sqlite.Open` creates `fretless.db` in WAL mode, `Migrate` applies `001_initial.sql`, and row `id = 1` defaults are ready.
- **Invalid update payload:** Submitting `uiScale = 1.15` or `tuningId = "banjo_5"` returns `ErrInvalidInput` before touching SQLite or emitting `settings:updated`.
- **Frontend outside Wails WebView (e.g., plain browser Vite preview):** `SettingsService.GetSettings()` rejects → `useSettingsStore` enters `loadStatus: 'error'`, displays accessible crimson error banner + Retry button without throwing an unhandled rejection.
- **Live UI scaling at minimum window width:** Selecting `125%` at `1024×680` keeps all 4 Settings sections scrollable with zero horizontal clipping or overlapped labels.

---

## 10. Validation Criteria & Implementation Plan

### 10.1 Ordered Phase 2 Implementation Tasks

```mermaid
flowchart LR
    T1["T1: Domain Errors & Music Pitch/Scale"] --> T2["T2: Fretboard, Strategies & Projection"]
    T1 --> T3["T3: Domain Settings"]
    T2 --> T3
    T3 --> T4["T4: Application Settings Use Cases"]
    T3 --> T5["T5: Paths & SQLite + 001_initial.sql"]
    T4 --> T6["T6: SettingsService, Events & main.go"]
    T5 --> T6
    T6 --> T7["T7: Regenerate TS Bindings"]
    T7 --> T8["T8: FE Aliases, ESLint & Shared UI"]
    T8 --> T9["T9: TDD useSettingsStore & SettingsView"]
    T9 --> T10["T10: Full Verification Gate"]
```

| Task | Description | Depends On | Key Files | Primary Verification |
| :---: | :--- | :---: | :--- | :--- |
| **T1** | **TDD — Domain errors, pitch math, intervals, 6-scale catalog:** load `golang-how-to` + `test-driven-development`; write failing tests then implement `errors.go`, `pitch.go`, `interval.go`, `scale.go`. | — | `internal/domain/errors.go`, `internal/domain/music/{pitch,interval,scale}*.go` | `go test -race ./internal/domain/music/...` |
| **T2** | **TDD — Fretboard geometry, 4 tunings, 3 `PositionStrategy` implementations, overlaps & projection:** implement `fretboard.go`, `strategy.go`, `strategy_{pentatonic,caged,3nps}.go`, `projection.go`, `catalog.go`. | T1 | `internal/domain/music/{fretboard,strategy*,projection,catalog}*.go` | `go test -race ./internal/domain/music/...` |
| **T3** | **TDD — Domain settings & validation:** implement `AppSettings`, sub-structs, `Default()`, `Validate()` (`PreferredAccidental`, `ChannelMode`, `UIScale` presets). | T1, T2 | `internal/domain/settings/{settings.go,settings_test.go}` | `go test -race ./internal/domain/settings/...` |
| **T4** | **TDD — Application settings ports & use cases:** implement `Repository`, `TuningCatalog`, `EventEmitter`, `UseCases`. | T3 | `internal/application/settings/{ports,usecases,usecases_test}.go` | `go test -race ./internal/application/settings/...` |
| **T5** | **TDD — Paths, `modernc.org/sqlite`, migrations & repo:** add `modernc.org/sqlite` (no `malgo`); implement `paths.go`, `db.go`, `migrate.go`, `001_initial.sql` (`app_settings` only), `settings_repo.go`. | T3 | `go.mod`, `internal/infrastructure/{paths,sqlite}/**` | `go test -race ./internal/infrastructure/...` |
| **T6** | **TDD — Wails `SettingsService`, DTOs, events, error mapping & `main.go` wiring:** implement `errors.go`, `events.go`, `settings_dto.go`, `settings_service.go`, update `main.go` (`ServiceShutdown` closes DB). | T4, T5 | `internal/delivery/wails/{errors,events,settings_dto,settings_service*}.go`, `main.go` | `go test -race ./internal/delivery/wails/...` |
| **T7** | **Regenerate TypeScript interface bindings:** run `wails3 generate bindings -ts -i -clean` and confirm `SettingsService` + DTO interfaces generated cleanly. | T6 | `frontend/bindings/` | `wails3 generate bindings -ts -i -clean` exits `0` |
| **T8** | **Frontend aliases, ESLint feature boundaries & reusable form primitives:** add `@features/*` to `tsconfig.json` & `vite.config.ts`, extend `eslint.config.js`, add `SelectField`, `SegmentedControl`, `ToggleField` in `shared/ui/`. | T7 | `frontend/{tsconfig.json,vite.config.ts,eslint.config.js}`, `frontend/src/shared/ui/*` | `pnpm --dir frontend typecheck` & `lint` (+ negative probe) |
| **T9** | **TDD — `useSettingsStore`, `features/settings/` UI & shell integration:** implement store, 4 Settings sections (Audio Phase 5 disabled placeholders, Dark Mode Only, live `UIScale`), `MainLayout.tsx` routing, `App.tsx` hydration + `useWailsEvent("settings:updated")`. | T8 | `frontend/src/stores/useSettingsStore*.ts`, `frontend/src/features/settings/**`, `frontend/src/app/{App,MainLayout,App.test}.tsx` | `pnpm --dir frontend test` |
| **T10** | **Full automated & manual desktop verification:** run full check suite, pure-Go build, and native desktop smoke test (verify persistence across restart at `%APPDATA%\fretless\fretless.db` and live `UIScale`). | T9 | Full repository | All `AC-001..AC-022` verified |

### 10.2 Verification Commands (Native Windows PowerShell 5.1)

Run sequentially (build frontend first so `//go:embed all:frontend/dist` compiles in root-package Go commands):

```powershell
pnpm --dir frontend typecheck
pnpm --dir frontend lint
pnpm --dir frontend test
pnpm --dir frontend build

wails3 generate bindings -ts -i -clean
go vet ./...
$env:GOLANGCI_LINT_CACHE = Join-Path $env:TEMP "golangci-lint-cache"
golangci-lint run ./...
go test -race ./...
wails3 task build
```

> **Note:** Do not run `golangci-lint` concurrently with `wails3 task build` (which creates/deletes `wails_windows_amd64.syso` during packaging).

### 10.3 Manual Desktop Smoke Checks

1. Run `wails3 dev` from native Windows PowerShell and navigate to **Settings**.
2. Confirm all 4 dark-only sections render cleanly at `1920×1080`, `1600×900`, `1366×768`, and `1024×680`.
3. Change Tuning (`Drop D`), Fret Count (`24`), Detection Threshold (`-40.0 dBFS`), Reference A4 (`442.0 Hz`), Strict Spelling (`On`), and UI Scale (`110%`); save and verify immediate root scaling.
4. Close and restart the app; confirm `%APPDATA%\fretless\fretless.db` exists alongside `-wal`/`-shm` files and all saved values reload accurately.
5. Confirm Settings → Audio clearly displays live Input Device and Input Level meter as disabled/coming in Phase 5, and Settings → Appearance shows Dark Mode Only with zero theme toggles.

---

## 11. Related Specifications / Further Reading

- [AGENTS.md](../../AGENTS.md)
- [Phase 1 — Initial Development Setup](./phase-1-initial-development.md)
- [Software Architecture Specification](../architecture.md)
- [Domain Model Specification](../domain-model.md)
- [Product Design Specification](../product-design.md)
- [Frontend Design Specification](../front-end-design.md)
- [Audio Processing & Pitch Detection Architecture](../audio-processing.md)
- [Wails v3 Documentation](https://v3.wails.io/)
- [`modernc.org/sqlite` Package Documentation](https://pkg.go.dev/modernc.org/sqlite)
