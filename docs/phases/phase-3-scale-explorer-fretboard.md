---
title: Phase 3 — Scale Explorer & Centralized SVG Fretboard
version: "1.0"
date_created: "2026-12-30"
last_updated: "2026-12-30"
owner: "Fretless Engineering"
tags: [scale-explorer, fretboard, svg, wails-v3, sqlite, zustand, architecture, phase-3]
---

# Introduction

This specification defines the complete, implementation-ready contract for **Phase 3 — Scale Explorer & Centralized SVG Fretboard** of **Fretless**, a desktop-first, local-only, dark-mode-only guitar scale and fretboard learning application. Building on the verified Phase 1 Wails v3 foundation and Phase 2 domain/SQLite/Settings architecture, Phase 3 delivers four cohesive capabilities:

1. Targeted `internal/domain/music` additions (`ParseSpelledNote`, configurable `ReferenceA4Hz` on `ProjectionRequest`, and tuning-aware `Catalog.ListTeachingSystemsForTuning`), the `internal/application/scale` use-case package, and embedded SQLite persistence for scale study history (`002_study_history.sql` + `HistoryRepo`).
2. The cohesive Wails v3 `ScaleService` (`internal/delivery/wails/scale_service.go` + `scale_dto.go`) wired explicitly in `main.go`, with regenerated TypeScript bindings under `frontend/bindings/`.
3. The centralized, pure-presentation, memoized SVG instrument component under `frontend/src/shared/fretboard/` supporting 6 strings, configurable 12–24 frets, Position View auto-focus, Full Fretboard View position-bracket lanes and octave variants, zoom/horizontal scroll with sticky string labels, controlled multi-note selection, keyboard navigation, and an isolated high-frequency detected-note overlay layer prepared for Phase 5 audio detection.
4. `useScaleSelectionStore`, default landing route update to `"scale-explorer"`, and the `frontend/src/features/scale-explorer/` workspace wired into `MainLayout.tsx`.

This document is structured for unambiguous consumption by both human developers and Generative AI coding agents.

---

## 1. Purpose & Scope

### 1.1 Purpose

Deliver Fretless's primary learning workspace — **Scale Explorer** — and the single reusable SVG fretboard engine shared by future Pattern Trainer, Fretboard Trainer, and Audio Detection modules.

### 1.2 Phase Numbering Reconciliation

> **Doc-vs-Phase Drift Notice:** [Software Architecture Specification](../architecture.md) §10 numbers the Wails v3 scaffold as **Phase 0**, Domain/SQLite/Settings as **Phase 1**, and Scale Explorer & SVG Fretboard as **Phase 2**. Because [Phase 1 — Initial Development Setup](./phase-1-initial-development.md) shifted `docs/phases/` numbering by `+1`, **this document (`docs/phases/phase-3-scale-explorer-fretboard.md`) corresponds strictly to `docs/architecture.md` §10 "Phase 2 — Scale Explorer & Centralized SVG Fretboard".**

| `docs/phases/` File | `docs/architecture.md` §10 Phase | Scope Summary |
| :--- | :--- | :--- |
| `phase-1-initial-development.md` | Phase 0 | Wails v3 scaffold, tooling, dark-only shell, `SystemService` (Complete) |
| `phase-2-domain-sqlite-settings.md` | Phase 1 | `internal/domain/music`, `modernc.org/sqlite` + `001_initial.sql`, `SettingsService` + Settings UI (Complete) |
| **`phase-3-scale-explorer-fretboard.md`** | **Phase 2** | **`ScaleService`, `002_study_history.sql`, `useScaleSelectionStore`, `shared/fretboard/` SVG instrument, Scale Explorer UI (This Spec)** |
| `phase-4-trainers-and-dashboard.md` *(future)* | Phase 3 | `internal/domain/practice`, `PracticeService`, `DashboardService`, Trainers + Dashboard UI |
| `phase-5-audio-detection.md` *(future)* | Phase 4 | `internal/domain/audio`, `malgo` native audio capture, `AudioService`, Audio Detection UI |

### 1.3 Confirmed Architectural Decisions

All open product and architecture decisions were explicitly confirmed prior to finalizing this specification:

| # | Decision | Confirmed Choice | Rationale |
| :---: | :--- | :--- | :--- |
| **A1** | **`study_history` persistence & trigger** | Add `002_study_history.sql`, `HistoryRepo` (`RecordStudy` + `ListRecent`), and explicit `ScaleService.RecordScaleStudy(req RecordScaleStudyRequestDTO) error`. Trigger **only** when `(scaleId, rootKey, teachingSystemId)` changes — never inside `GetFretboardProjection` and never on view-mode, label-mode, position-index, zoom, or overlay toggles. Store `teaching_system_id TEXT NOT NULL DEFAULT ''` with `UNIQUE (scale_id, root_key, teaching_system_id)`. | Reconciles [architecture.md](../architecture.md) §4 vs. §8 flow, avoids spamming SQLite writes on UI toggles, and prevents SQLite `NULL != NULL` duplicate rows when studying a scale in Full View without a compatible strategy (`""`). |
| **A2** | **Alternate tuning strategy compatibility & fallback** | Expose tuning-aware teaching-system availability (`compatibleWithActiveTuning`, `incompatibilityReason`). When **0** strategies support `(scale, tuning)` (e.g., `minor_pentatonic`, `major_pentatonic`, `minor_blues`, `major_blues` in `drop_d` or `dadgad`), `GetFretboardProjection` succeeds with `viewMode = "full"`, `teachingSystemId = ""`, `positions = []`, `positionsAvailable = false`, and an explanatory `positionsUnavailableReason`. Scale Explorer falls back cleanly to Full Fretboard View, disables Position View / Position Selector with an explicit accessible notice, and renders all accurate scale notes across the neck. | Keeps `internal/domain/music` strategy rules honest without blocking learners from exploring any scale in any tuning. |
| **A3** | **Default landing module & initial state** | Switch `useNavigationStore` initial `activeModule` from `"dashboard"` to `"scale-explorer"`. Seed `useScaleSelectionStore` with `scaleId: "minor_pentatonic"`, `rootKey: "A"`, default compatible teaching system (`"pentatonic_5pos"` on `standard_6`/`eb_standard`, or `""` fallback on incompatible tunings), `selectedPosition: 1`, `showPositionBoundaries: true`, `emphasizeRoots: true`, `zoomLevel: 1.0`, and initial `viewMode`/`labelMode` hydrated from `useSettingsStore` (`defaultViewMode`, `defaultLabelMode`) once loaded. | Matches [product-design.md](../product-design.md) §3 ("primary module and main product experience") instead of landing on a placeholder Dashboard until Phase 4. |
| **A4** | **Full View position boundaries & `OctaveVariants`** | When `showPositionBoundaries` is enabled in Full Fretboard View, render numbered position-bracket lanes above the fretboard in clean non-overlapping lanes (never assigning 5 saturated colors to note markers). Highlight the selected position's canonical `fretRange` with a subtle vertical tint band and render its `octaveVariants` with a dashed secondary bracket when selected. Clicking any bracket selects that position and surfaces a one-click **"Focus Position"** action to enter Position View without resetting scale or key. | Satisfies [product-design.md](../product-design.md) §4.2 readability rules while resolving the open UI choice in [domain-model.md](../domain-model.md) §15 #6. |
| **A5** | **Note selection & detail readout** | Design `shared/fretboard/` with a controlled multi-selection prop API (`selectedLocations: readonly FretLocation[]`, `onNoteClick?: (loc: FretLocation) => void`). In Phase 3 Scale Explorer, manage single-note toggle selection (`Esc` or clicking again clears; changing scale/key clears) and render a fixed-height, non-layout-shifting `SelectedNoteBar` (note name, octave, scale degree, `String N · Fret M`, and sounding frequency in `IBM Plex Mono`) plus accessible hover/focus tooltip. | Future-proofs `shared/fretboard/` for Phase 4 multi-note trainer exercises (`find_note`, `scale_id`) with zero refactor, while satisfying [front-end-design.md](../front-end-design.md) §6 zero-layout-shift interaction rules. |
| **D1** | **Inbound root-key parser (`ParseSpelledNote`)** | Add `ParseSpelledNote(raw string) (SpelledNote, error)` in `internal/domain/music/pitch.go` accepting ASCII note names with optional `#`, `##`, `b`, `bb` (e.g., `"A"`, `"Db"`, `"F#"`, `"Gb"`). | Reuses the single source of truth in `domain/music` instead of duplicating spelling parsing in Wails delivery or application layers. |
| **D2** | **Configurable `ReferenceA4Hz` in projection** | Add optional `ReferenceA4Hz float64` on `ProjectionRequest` (defaulting to `DefaultReferenceA4Hz = 440.0` when `0`) so `application/scale` passes the user's persisted `AudioSettings.ReferenceA4Hz`. | Fixes the hardcoded `440.0 Hz` in [`projection.go`](../../internal/domain/music/projection.go#L196) so tooltip/readout frequencies match Settings → Audio. |
| **D3** | **Pure presentation types in `shared/fretboard/`** | Define UI-only view-model types in `frontend/src/shared/fretboard/types.ts` (zero imports from `@bindings/*`, `@stores/*`, `@features/*`, or `@app/*`). Map generated DTOs in `useScaleSelectionStore` or `features/scale-explorer/`. | Complies strictly with [frontend/eslint.config.js](../../frontend/eslint.config.js#L24-L52) boundary rules and enables clean Vitest rendering tests. |

### 1.4 Explicitly In Scope

- `internal/domain/music`: `ParseSpelledNote`, `ProjectionRequest.ReferenceA4Hz`, and `Catalog.ListTeachingSystemsForTuning(scaleID, tuning)`.
- `internal/infrastructure/sqlite`: `migrations/002_study_history.sql` and `HistoryRepo` (`RecordStudy`, `ListRecent`).
- `internal/application/scale`: Consumer-owned ports (`MusicCatalog`, `SettingsReader`, `StudyHistoryRepository`), `TeachingSystemAvailability`, `ProjectionQuery`, `ProjectionOutput`, `StudyRecord`, and `UseCases`.
- `internal/delivery/wails`: `scale_dto.go`, `scale_service.go` (`ListScales`, `ListRootKeys`, `ListTeachingSystems`, `GetFretboardProjection`, `RecordScaleStudy`), explicit registration in `main.go`, and regenerated TypeScript bindings (`wails3 generate bindings -ts -i -clean`).
- `frontend/src/shared/fretboard/`: `types.ts`, `geometry.ts`, `Fretboard.tsx`, `FretboardViewport.tsx`, `FretboardStringLabels.tsx`, `FretboardNeckLayer.tsx`, `FretboardPositionLayer.tsx`, `FretboardNotesLayer.tsx`, `FretboardDetectedLayer.tsx`, and `FretboardControls.tsx`.
- `frontend/src/stores/useScaleSelectionStore.ts` and updating `useNavigationStore.ts` default `activeModule` to `"scale-explorer"`.
- `frontend/src/features/scale-explorer/`: public `index.ts`, `ScaleExplorerView.tsx`, `ScaleSelector.tsx`, `KeySelector.tsx`, `TeachingSystemSelector.tsx`, `PositionSelector.tsx`, `SelectedNoteBar.tsx`, and collapsible `ScaleInfoPanel.tsx`.
- `frontend/src/app/MainLayout.tsx` routing `activeModule === "scale-explorer"` to `<ScaleExplorerView />`.

### 1.5 Explicitly Out of Scope (Non-Goals)

Do **not** implement any of the following in Phase 3:

- `internal/domain/practice`, `PracticeService`, `DashboardService`, Pattern Trainer UI, Fretboard Trainer UI, or Dashboard analytics UI.
- `practice_sessions` or `exercise_attempts` SQLite tables or migrations (deferred to Phase 4).
- `internal/domain/audio`, `github.com/gen2brain/malgo`, CGO audio capture, WASAPI enumeration, live pitch detection, or `AudioService` (deferred to Phase 5).
- Extending `pentatonic_5pos` or `caged` to invent custom positions for `drop_d` or `dadgad`.
- Custom user-created scales, custom tunings, 7-string/bass instruments, or additional teaching systems beyond `pentatonic_5pos`, `caged`, and `3nps`.
- Light mode, light-mode CSS tokens, or theme switchers.
- Audio playback/metronome synthesis, chord diagrams, tab editors, backing tracks, or any product non-goal listed in [product-design.md](../product-design.md) §12.
- New Go or npm package dependencies (zero external libraries are required for Phase 3).

### 1.6 Intended Audience & Verified Phase 2 Baseline

- **Audience:** Solo developer and AI coding agents implementing Phase 3 natively on Windows 11 (`windows/amd64`) using Windows PowerShell `5.1+`.
- **Verified Phase 2 Baseline:**
  - Go `1.27` (`module fretless`, `github.com/wailsapp/wails/v3 v3.2.0`, `modernc.org/sqlite v1.64.0`, zero `malgo`).
  - `wails3 v3.2.0`, `golangci-lint` v2 (`.golangci.yml`), MinGW-w64 GCC on `PATH` (for `go test -race ./...`).
  - Frontend in [`frontend/package.json`](../../frontend/package.json): `react ^18.2.0`, `react-dom ^18.2.0`, `typescript ^5.2.2`, `vite ^8.2.4`, `tailwindcss ^4.3.5`, `zustand ^5.1.1`, `vitest ^5.1.2`, `@wailsio/runtime 3.2.0`, `eslint ^10.17.0`, `typescript-eslint ^8.79.0`.
  - Pure-Go `CGO_ENABLED=0` desktop build via `wails3 task build`.
  - All Phase 2 automated checks passing (`go vet`, `golangci-lint`, `go test -race ./...`, `typecheck`, `lint`, `test`, `build`, `wails3 task build`).

---

## 2. Definitions & Phase 2 Reusable Baseline

### 2.1 Existing Phase 1–2 Assets to Reuse or Minimally Extend

| Asset Path | Current Role | Phase 3 Reuse / Modification |
| :--- | :--- | :--- |
| [`main.go`](../../main.go) | Explicit DI composition root (`SettingsService`, `SystemService`). | Construct `HistoryRepo`, `scale.UseCases`, and `ScaleService`; register `ScaleService` after `SettingsService` so reverse shutdown always closes SQLite last. |
| [`internal/domain/music/pitch.go`](../../internal/domain/music/pitch.go) | `SpelledNote`, `CanonicalRootKeys()`, `FormatPitchClass`, 12-TET math. | **Extend** with `ParseSpelledNote(raw string) (SpelledNote, error)`. |
| [`internal/domain/music/projection.go`](../../internal/domain/music/projection.go) | `ProjectFretboard`, `ViewMode`, `LabelMode`, `NoteState`, `ProjectedNote`, `FretboardProjection`. | **Extend** `ProjectionRequest` with `ReferenceA4Hz float64` (defaulting to `DefaultReferenceA4Hz` when `0`). |
| [`internal/domain/music/catalog.go`](../../internal/domain/music/catalog.go) | `Catalog` holding 6 scales, 4 tunings, 3 strategies. | **Extend** with `ListTeachingSystemsForTuning(scaleID string, tuning Tuning)` returning compatibility flags and reasons. |
| [`internal/domain/music/fretboard.go`](../../internal/domain/music/fretboard.go) | `Tuning`, `InstrumentConfig`, `FretLocation`, `FretRange`, `InlayFrets`. | **Reuse unchanged.** |
| [`internal/infrastructure/sqlite/db.go`](../../internal/infrastructure/sqlite/db.go) & [`migrate.go`](../../internal/infrastructure/sqlite/migrate.go) | WAL SQLite wrapper + embedded forward-only transactional migration runner. | **Reuse unchanged**; adding `migrations/002_study_history.sql` is picked up automatically in sorted order. |
| [`internal/delivery/wails/errors.go`](../../internal/delivery/wails/errors.go) | Translates `ErrInvalidInput`, `ErrNotFound`, `ErrIncompatibleStrategy` to clean user messages. | **Reuse unchanged** inside `ScaleService`. |
| [`frontend/src/shared/ui/`](../../frontend/src/shared/ui/Card.tsx) | `Card`, `SelectField`, `SegmentedControl`, `ToggleField`. | **Reuse** across Scale Explorer toolbar, selectors, and collapsible info panel. |
| [`frontend/src/shared/styles/tokens.css`](../../frontend/src/shared/styles/tokens.css) | Dark-only palette CSS custom properties and Tailwind v4 `@theme inline`. | **Reuse verbatim**; zero new light-mode tokens. |
| [`frontend/src/stores/useNavigationStore.ts`](../../frontend/src/stores/useNavigationStore.ts) | Tracks `activeModule` (all 6 IDs) and `isSidebarCollapsed`. | **Update** initial `activeModule` from `"dashboard"` to `"scale-explorer"`. |
| [`frontend/src/stores/useSettingsStore.ts`](../../frontend/src/stores/useSettingsStore.ts) | Holds persisted `AppSettingsDTO` (`fretboard`, `audio`, `practice`, `appearance`). | **Reuse** as source of `fretCount`, `tuningId`, `defaultViewMode`, `defaultLabelMode`, `preferredAccidental`, and `referenceA4Hz`. |
| [`frontend/src/app/MainLayout.tsx`](../../frontend/src/app/MainLayout.tsx) | Renders `AppSidebar`, `AppHeader`, `SettingsView`, or `PlaceholderModuleView`. | **Update** to render `<ScaleExplorerView />` when `activeModule === "scale-explorer"`. |
| [`frontend/eslint.config.js`](../../frontend/eslint.config.js) | Strict import boundary enforcement (`shared/`, `app/`, `features/*/components/`). | **Reuse unchanged**; all new Phase 3 files must pass with zero warnings/errors. |

### 2.2 Definitions & Acronyms

| Term / Acronym | Exact Definition in This Specification |
| :--- | :--- |
| **`FretboardProjection`** | View-ready computed projection of a `ScaleInstance` onto an `InstrumentConfig` (all scale notes, active/muted states, positions, `ViewportFocusRange`, and inlay frets). |
| **`ViewportFocusRange`** | Inclusive fret span `[min, max]` returned by the backend for auto-focusing Position View (canonical position `FretRange` padded with 1 context fret on each side, clamped to `[0, FretCount]`; full `[0, FretCount]` in Full View). |
| **`OctaveVariants`** | Additional `[]FretRange` placements of the same canonical `ScalePosition` shifted by `±12` frets that remain fully inside `[0, FretCount]`. |
| **`PositionBracket`** | Numbered SVG bracket bar rendered in the header track above the fretboard in Full Fretboard View denoting a `ScalePosition`'s fret range (solid for canonical, dashed for selected `OctaveVariants`). |
| **`StudyRecord`** | Persisted `study_history` row keyed by `(scale_id, root_key, teaching_system_id)` storing `last_studied_at` (ISO-8601 UTC string) for Phase 4 Dashboard quick-resume. |
| **`InlayFrets`** | Standard dot-marker fret numbers (`[3, 5, 7, 9, 12, 15, 17, 19, 21, 24]`, double dot at `12` and `24`) filtered to `<= FretCount`. |
| **`DetectedFretMarker`** | Optional presentation-only marker (`stringNumber`, `fret`, `inScale?`, `isRoot?`) consumed by the isolated `FretboardDetectedLayer` for Phase 5 high-frequency audio pitch highlights (unused/empty in Phase 3). |
| **`Request ID Guard`** | Monotonic counter in `useScaleSelectionStore` ensuring stale async IPC projection responses never overwrite newer user selections. |
| **DTO** | Data Transfer Object — flat JSON-serializable Go struct exposed across the Wails v3 bridge. |
| **TDD** | Test-Driven Development — write failing test first, confirm failure for expected reason, implement minimal passing code, refactor. |

---

## 3. Requirements, Constraints & Guidelines

### 3.1 Functional & Architectural Requirements

#### Domain Music Additions (`internal/domain/music`)
- **REQ-001 (`ParseSpelledNote`):** Add `ParseSpelledNote(raw string) (SpelledNote, error)` in `internal/domain/music/pitch.go`. Trim surrounding whitespace; require uppercase letter `A`–`G` followed by one of `""`, `"#"`, `"##"`, `"b"`, `"bb"`; reject empty strings, lowercase letters, invalid accidentals (e.g., `"Cb#"`, `"A###"`, `"H"`), or multi-character suffixes with wrapped `domain.ErrInvalidInput`. Ensure `ParseSpelledNote(n.String()) == n` round-trips for every canonical root key and valid `SpelledNote`.
- **REQ-002 (Configurable `ReferenceA4Hz` in `ProjectionRequest`):** Add `ReferenceA4Hz float64` to `ProjectionRequest` in `internal/domain/music/projection.go`. When `ReferenceA4Hz == 0`, default to `DefaultReferenceA4Hz` (`440.0`). When non-zero, pass it to `MIDIToFreq(midi, refA4)` so invalid values (negative, `NaN`, `Inf`) fail via `domain.ErrInvalidInput`.
- **REQ-003 (Tuning-Aware Teaching-System Compatibility):** Add `TeachingSystemAvailability` (`System TeachingSystem`, `Compatible bool`, `Reason string`) and `ListTeachingSystemsForTuning(scaleID string, tuning Tuning) ([]TeachingSystemAvailability, error)` on `Catalog`. For every registered strategy whose `CompatibleScaleIDs` contains `scaleID` (or all strategies when `scaleID == ""`), evaluate `strategy.Supports(scale, tuning)`. When incompatible, set `Compatible: false` and populate a concise user-facing `Reason` (e.g., `"Requires standard 6-string tuning intervals (P4-P4-P4-M3-P4)."`).

#### SQLite Study History (`internal/infrastructure/sqlite`)
- **REQ-004 (`002_study_history.sql` Migration):** Add `internal/infrastructure/sqlite/migrations/002_study_history.sql` creating `study_history` with columns `scale_id TEXT NOT NULL`, `root_key TEXT NOT NULL`, `teaching_system_id TEXT NOT NULL DEFAULT ''`, `last_studied_at TEXT NOT NULL`, primary/unique constraint `UNIQUE (scale_id, root_key, teaching_system_id)`, and descending index `idx_study_history_last_studied_at ON study_history (last_studied_at DESC)`. Must not modify `001_initial.sql`.
- **REQ-005 (`HistoryRepo` Implementation):** Implement `HistoryRepo` in `internal/infrastructure/sqlite/history_repo.go` satisfying `internal/application/scale.StudyHistoryRepository`:
  - `RecordStudy(ctx context.Context, rec scaleapp.StudyRecord) error`: parameterized `INSERT ... ON CONFLICT (scale_id, root_key, teaching_system_id) DO UPDATE SET last_studied_at = excluded.last_studied_at`.
  - `ListRecent(ctx context.Context, limit int) ([]scaleapp.StudyRecord, error)`: parameterized `SELECT ... ORDER BY last_studied_at DESC, scale_id ASC LIMIT ?` (clamping `limit <= 0` to a sensible default e.g. `10` and checking `rows.Err()`).

#### Scale Application Layer (`internal/application/scale`)
- **REQ-006 (Consumer-Owned Ports):** Define small interfaces in `internal/application/scale/ports.go`: `MusicCatalog`, `SettingsReader` (returning `domainsettings.AppSettings`), and `StudyHistoryRepository`. Do not import `infrastructure/sqlite` or `delivery/wails`.
- **REQ-007 (Scale Use Cases & Graceful Tuning Fallback):** Implement `UseCases` in `internal/application/scale/usecases.go`:
  - `ListScales() []music.ScaleDefinition` — returns defensive copies from catalog.
  - `ListRootKeys() []music.SpelledNote` — returns the 12 canonical chromatic root keys.
  - `ListTeachingSystems(ctx, scaleID string) ([]TeachingSystemAvailability, error)` — loads active tuning from `SettingsReader` and delegates to `Catalog.ListTeachingSystemsForTuning`.
  - `ProjectFretboard(ctx, query ProjectionQuery) (ProjectionOutput, error)` — resolves `ScaleInstance` via `ParseSpelledNote` + `InstantiateScale`; loads active `Fretboard.FretCount`, `Fretboard.TuningID`, `Fretboard.PreferredAccidental`, and `Audio.ReferenceA4Hz` from `SettingsReader`; resolves compatible strategy:
    - If `query.TeachingSystemID != ""` is requested and compatible, use it.
    - If `query.TeachingSystemID != ""` is requested and **incompatible**, return wrapped `domain.ErrIncompatibleStrategy`.
    - If `query.TeachingSystemID == ""` is requested, select the first compatible strategy for `(scale, tuning)` if one exists.
    - If **0** strategies are compatible with `(scale, tuning)`, force `effectiveViewMode = music.ViewModeFull`, `strategy = nil`, `positionsAvailable = false`, and populate `positionsUnavailableReason`; **never** error out of Full View.
    - Compute `music.ProjectFretboard`, derive `music.InlayFrets(instrument.FretCount)`, and return `ProjectionOutput` with **no** `study_history` write.
  - `RecordScaleStudy(ctx, scaleID, rootKey, teachingSystemID string) error` — validates `scaleID` exists, `rootKey` parses via `ParseSpelledNote`, and `teachingSystemID` is either `""` or an existing strategy compatible with `(scale, activeTuning)` (if `teachingSystemID == ""`, allow only when recording a study without a strategy). Persists canonical spelled root (`root.String()`) with UTC timestamp via `HistoryRepo.RecordStudy`.

#### Wails v3 Delivery & Bindings (`internal/delivery/wails`, `main.go`)
- **REQ-008 (`ScaleService` RPC Surface):** Expose a cohesive `ScaleService` registered via `application.NewService(...)` in `main.go` **after** `SettingsService` (preserving reverse-order shutdown: future `AudioService` → `ScaleService` → `SettingsService` closes SQLite last). Bound methods:
  1. `ListScales() []ScaleSummaryDTO`
  2. `ListRootKeys() []RootKeyDTO`
  3. `ListTeachingSystems(scaleID string) ([]TeachingSystemDTO, error)`
  4. `GetFretboardProjection(req FretboardProjectionRequestDTO) (FretboardProjectionDTO, error)`
  5. `RecordScaleStudy(req RecordScaleStudyRequestDTO) error`
- **REQ-009 (Clean DTO Mapping & Error Sanitization):** Create `internal/delivery/wails/scale_dto.go` with flat camelCase JSON-tagged DTOs. Reuse `translateError(err)` so raw SQL, filesystem, or internal error strings never reach the frontend. Format each projected note's `noteLabel` server-side (`n.Spelled.String()`) and open string labels ordered **high-to-low (String 1 at top to String 6 at bottom)** so SVG rendering performs zero music theory math.
- **REQ-010 (Bindings Regeneration):** Regenerate TypeScript bindings using `wails3 generate bindings -ts -i -clean` into `frontend/bindings/`.

#### Navigation & Scale Selection State (`frontend/src/stores/`)
- **REQ-011 (Default Landing Module):** Update `useNavigationStore` initial `activeModule` from `"dashboard"` to `"scale-explorer"`. Preserve all 6 navigation items and sidebar collapse behavior unchanged.
- **REQ-012 (`useScaleSelectionStore` State & View-Switch Invariance):** Create `frontend/src/stores/useScaleSelectionStore.ts` managing:
  - Selection state: `scaleId` (default `"minor_pentatonic"`), `rootKey` (default `"A"`), `teachingSystemId` (default `""` resolved to first compatible system, e.g., `"pentatonic_5pos"`), `viewMode` (`"position" | "full"`), `selectedPosition` (default `1`), `labelMode` (`"note" | "degree" | "hidden"`), `showPositionBoundaries` (default `true`), `emphasizeRoots` (default `true`), `zoomLevel` (default `1.0`, clamped `[0.75, 2.0]`), `selectedLocation: FretLocationView | null` (default `null`).
  - Catalog/projection state: `scales`, `rootKeys`, `teachingSystems`, `projection`, `status` (`"idle" | "loading" | "ready" | "error"`), `errorMessage`.
  - **View-Switch Invariant:** Switching `viewMode` between `"position"` and `"full"` **never** resets `scaleId`, `rootKey`, or `teachingSystemId`.
  - **Selection Reset Rules:** Changing `scaleId`, `rootKey`, or `teachingSystemId` clears `selectedLocation` and clamps/resets `selectedPosition` to `1` if the previous index exceeds the new position count.
- **REQ-013 (Settings Hydration & Reactivity):** On initial hydration once `useSettingsStore.settings` is ready, initialize `viewMode` from `settings.fretboard.defaultViewMode` and `labelMode` from `settings.fretboard.defaultLabelMode` (without overwriting subsequent user overrides in the current session). Whenever `settings.fretboard.tuningId`, `settings.fretboard.fretCount`, `settings.fretboard.preferredAccidental`, or `settings.audio.referenceA4Hz` changes (via Save, Reset, or `settings:updated`), re-fetch `teachingSystems` and `projection` automatically while preserving `scaleId` and `rootKey`.
- **REQ-014 (Monotonic Request ID & `RecordScaleStudy` Discipline):** Guard async `GetFretboardProjection` and `ListTeachingSystems` calls with a monotonic request counter so out-of-order responses never clobber newer selections. Call `ScaleService.RecordScaleStudy` **only** when `(scaleId, rootKey, effectiveTeachingSystemId)` changes after a successful projection load (and deduplicate consecutive identical tuples) — never on `viewMode`, `labelMode`, `selectedPosition`, `showPositionBoundaries`, `emphasizeRoots`, `zoomLevel`, or `selectedLocation` changes. Failures from `RecordScaleStudy` are logged/ignored cleanly without breaking the active fretboard view.

#### Centralized SVG Fretboard (`frontend/src/shared/fretboard/`)
- **REQ-015 (Pure Presentation & Decoupled API):** All SVG fretboard rendering lives in `frontend/src/shared/fretboard/`. Define pure presentation types in `types.ts` with zero imports from `@bindings/*`, `@stores/*`, `@features/*`, or `@app/*`.
- **REQ-016 (Neck Geometry, Alignment & Responsive Sizing):** Compute all coordinates deterministically in `geometry.ts` for configurable `fretCount` (`12..24`) and string list (String `1` top → String `N` bottom). Render realistic tapered fret spacing (or readable minimum fret widths — never shrinking below readable marker/label legibility), nut line (`fret 0`), fret wires, standard single inlays (`3, 5, 7, 9, 15, 17, 19, 21`) and double inlays (`12, 24`), and subtle fret numbers along the bottom rail. Support `zoomLevel` (`0.75`–`2.0`, step `0.25`) and reset (`1.0`).
- **REQ-017 (Sticky String Labels & Horizontal Scroll):** Render string labels (`e, B, G, D, A, E` or active tuning labels) in a sticky left column outside the horizontally scrolling neck `<svg>` (or sticky-positioned synced column) so string identities remain visible while horizontally scrolling 22–24 frets at `1366×768`, `1024×680`, zoomed-in states, or `125%` UI scale.
- **REQ-018 (Note States, Label Modes & Non-Color Cues):** Support `root`, `scale`, `selected`, `detected`, and `muted` note states using dark-only tokens (`#fb8b24` root orange, `#0f4c5c` deep teal scale, `#e36414` burnt orange / bright ring selected, `#f3f4f6` primary text, `#78838e` muted outside-position markers). Never convey state by color alone: combine color with distinct shapes/rings/sizes (e.g., thicker border + slight radius bump for roots, double outer ring for selected, dashed/muted low-opacity treatment for outside-position notes) and text labels (`note` \| `degree` \| `hidden`). When `emphasizeRoots === false`, render root markers with the same size/fill weight as scale markers while keeping accessible `aria-label` root identification.
- **REQ-019 (Position View Auto-Focus):** When `viewMode === "position"` and `viewportFocusRange` is set, smoothly scroll the horizontal viewport container so `viewportFocusRange` is centered and comfortably visible without cropping strings or note markers. Respect `window.matchMedia("(prefers-reduced-motion: reduce)")` (instant scroll when reduced motion is preferred; smooth brief transition otherwise).
- **REQ-020 (Full Fretboard View Position Boundaries & `OctaveVariants`):** When `viewMode === "full"` and `showPositionBoundaries === true` and `positions.length > 0`, render a numbered position-bracket track above the fretboard packed into minimal non-overlapping horizontal lanes so overlapping adjacent boxes (e.g., Pos 1 `5–8` and Pos 2 `7–10`) never collide. Keep note marker colors uniform across positions (never 5 saturated colors). Highlight the selected position's canonical `fretRange` with a subtle vertical tint band, and render its `octaveVariants` with a dashed secondary bracket when selected. Clicking a bracket calls `onPositionSelect(index)`; when a position is selected in Full View, show an inline **"Focus Position"** button (`onFocusPosition(index)`) that switches to Position View while preserving scale and key.
- **REQ-021 (Controlled Multi-Select API, Hover Tooltip & Keyboard Navigation):** Accept `selectedLocations: readonly FretLocationView[]` and `onNoteClick?: (loc: FretLocationView) => void`. Provide hover and focus tooltip showing note name, octave, scale degree (when available), and `String N · Fret M` without shifting layout. Make active note markers keyboard-focusable (`tabIndex={0}`, `role="button"`, descriptive `aria-label` e.g. `"A3, root, scale degree 1, String 4, Fret 7"`, `aria-pressed`), supporting `Enter`/`Space` to toggle selection and `Escape` to clear selection.
- **REQ-022 (Isolated High-Frequency Detected Layer):** Render `detectedLocations?: readonly DetectedFretMarker[]` inside a dedicated `React.memo`-isolated SVG overlay component (`FretboardDetectedLayer.tsx`) positioned above the static neck, position, and scale-note layers. Updating `detectedLocations` at 20–30 Hz (Phase 5) must **not** re-render `FretboardNeckLayer`, `FretboardPositionLayer`, or `FretboardNotesLayer`.

#### Scale Explorer Feature UI (`frontend/src/features/scale-explorer/`)
- **REQ-023 (Workspace Layout & Controls):** Export `ScaleExplorerView` from `frontend/src/features/scale-explorer/index.ts` and render it in `MainLayout.tsx` when `activeModule === "scale-explorer"`. Prioritize screen hierarchy per [front-end-design.md](../front-end-design.md) §2:
  1. Compact top selection bar keeping **Scale** (grouped by category: Pentatonic, Major & Minor, Blues), **Root Key** (12 chromatic keys), and **Teaching System** (showing active tuning context and marking incompatible systems disabled with reason) immediately visible.
  2. Compact fretboard toolbar (`FretboardControls`): **View Mode** (`Position View` \| `Full Fretboard`, disabling Position View with explanatory notice when `positionsAvailable === false`), **Label Mode** (`Note Names` \| `Scale Degrees` \| `Hidden`), **Roots** toggle, **Boundaries** toggle (when positions exist), **Zoom Out / Zoom % (`font-mono`) / Zoom In / Reset**, and **Focus Position** action when a position is selected in Full View.
  3. Dynamic **Position Selector** bar when `positionsAvailable === true` (renders exact `positions.length` buttons — e.g., 5 for `pentatonic_5pos`/`caged`, 7 for `3nps` — plus Prev/Next buttons; never hardcodes 5).
  4. **Central SVG Fretboard** dominating viewport width and height.
  5. Fixed-height **Selected Note Readout Bar** (`SelectedNoteBar`) showing either placeholder hint text or the selected note's spelled name, octave, scale degree, `String N · Fret M`, and frequency in `font-mono` (`IBM Plex Mono`, e.g., `220.00 Hz`), guaranteeing zero layout shift when selecting/deselecting notes.
  6. Collapsible **Scale Information Panel** (`ScaleInfoPanel`, collapsed by default so secondary theory does not compete with the fretboard) displaying scale name + root key, formula, notes, scale degrees, step pattern, and description.
  7. Explicit `loading`, `error` (dark-crimson banner with **Retry** button), and incompatible-tuning informational notice states.

### 3.2 Security & Hygiene Requirements

- **SEC-001 (Parameterized SQL Only):** Every SQL statement in `history_repo.go` uses `?` bind parameters — zero string interpolation or concatenation.
- **SEC-002 (Error Hygiene):** IPC errors returned by `ScaleService` must never leak raw SQL, file paths, or driver details.
- **SEC-003 (Input Validation):** Validate `scaleID`, `rootKey`, `teachingSystemID`, `viewMode`, `labelMode`, and `activePosition` against domain rules and catalogs before computing projections or writing `study_history`.
- **SEC-004 (Zero Network Requests):** Phase 3 introduces zero HTTP calls, CDNs, or telemetry.

### 3.3 Constraints

- **CON-001 (`internal/domain` Purity):** `internal/domain/...` imports Go standard library only.
- **CON-002 (Pure-Go Build Preserved):** `CGO_ENABLED=0` desktop build (`wails3 task build`) continues to succeed.
- **CON-003 (No `malgo` in Phase 3):** `github.com/gen2brain/malgo` must not appear in `go.mod`.
- **CON-004 (No Hand-Edited Bindings):** Never manually edit files under `frontend/bindings/`.
- **CON-005 (Strict TypeScript):** Maintain `"strict": true` and `"noUncheckedIndexedAccess": true`.
- **CON-006 (Zero Music Math in React/TS):** React components, stores, and `shared/fretboard/` geometry helpers must never compute scale notes, intervals, frequencies, enharmonic spellings, or position boxes.
- **CON-007 (ESLint Layer Boundaries):** `shared/fretboard/` never imports from `app/`, `stores/`, `features/`, or `bindings/`. Feature components never import `@bindings/*` directly.
- **CON-008 (Dark-Only Design System):** Reuse only existing tokens from `frontend/src/shared/styles/tokens.css`; zero light-mode tokens or theme toggles.
- **CON-009 (`.golangci.yml` v2 Compliance):** All Go code passes `golangci-lint run ./...` cleanly (`sqlclosecheck`, `rowserrcheck`, `noctx`, `exhaustive`, `errorlint`, `paralleltest`, `godot`, `gofumpt`, `goimports`, `gocyclo`, `funlen`, `goconst`, `misspell`, `usetesting`).
- **CON-010 (TDD & Go Skills):** Load `samber/cc-skills-golang@golang-how-to` before Go work and follow `.agents/skills/test-driven-development/SKILL.md` for all backend and frontend implementation code.

### 3.4 Guidelines & Patterns

- **GUD-001 (Fretboard Visual Dominance):** Keep controls compact so the SVG fretboard occupies the majority of the viewport at `1920×1080`, `1600×900`, `1366×768`, and `1024×680`.
- **GUD-002 (Non-Color State Cues):** Combine color with labels, border styles/weights, shapes, ARIA attributes, and text notices — never color alone.
- **GUD-003 (Typography Hierarchy):** Use `Inter` for UI labels and note/degree markers; use `font-mono` (`IBM Plex Mono`) for frequency (`220.00 Hz`) and zoom percentage (`100%`) readouts.
- **GUD-004 (Zero Layout Shifts):** Reserve fixed vertical height for `SelectedNoteBar` and render tooltips as floating/positioned overlays so hovering or clicking notes never shifts the fretboard.
- **GUD-005 (Minimal Card Nesting):** Keep the workspace open and spacious without deeply nested bordered cards.
- **GUD-006 (Reduced Motion Respect):** Disable smooth scroll animation when `prefers-reduced-motion: reduce` is active.
- **PAT-001 (Consumer-Owned Ports):** Define `MusicCatalog`, `SettingsReader`, and `StudyHistoryRepository` inside `internal/application/scale`.
- **PAT-002 (Store-Mediated IPC):** `useScaleSelectionStore` calls generated `@bindings/*`; React components consume store selectors/actions only.
- **PAT-003 (Memoized SVG Layer Separation):** Wrap `FretboardNeckLayer`, `FretboardPositionLayer`, `FretboardNotesLayer`, and `FretboardDetectedLayer` in `React.memo` with primitive/stable props.
- **PAT-004 (Monotonic Async Request Guard):** Increment a `requestId` ref/field before async projection IPC and discard stale responses whose ID is less than the latest ID.
- **PAT-005 (Explicit `RecordScaleStudy` Boundary):** Never couple passive reads (`GetFretboardProjection`) to SQLite writes.

---

## 4. Interfaces & Data Contracts

### 4.1 Target Phase 3 Directory Structure

```text
fretless/
├── main.go                                       # [UPDATED] Wire HistoryRepo, scale.UseCases, ScaleService
├── internal/
│   ├── domain/
│   │   └── music/
│   │       ├── pitch.go                          # [UPDATED] Add ParseSpelledNote
│   │       ├── pitch_test.go                     # [UPDATED] Test ParseSpelledNote cases
│   │       ├── projection.go                     # [UPDATED] Add ProjectionRequest.ReferenceA4Hz
│   │       ├── projection_test.go                # [UPDATED] Test ReferenceA4Hz propagation & errors
│   │       ├── catalog.go                        # [UPDATED] Add TeachingSystemAvailability & ListTeachingSystemsForTuning
│   │       └── catalog_test.go                   # [NEW] Test tuning-aware teaching-system availability
│   ├── application/
│   │   └── scale/                                # [NEW]
│   │       ├── ports.go                          # MusicCatalog, SettingsReader, StudyHistoryRepository
│   │       ├── usecases.go                       # UseCases (ListScales, ListRootKeys, ListTeachingSystems, ProjectFretboard, RecordScaleStudy)
│   │       └── usecases_test.go                  # Table-driven tests with in-memory fakes
│   ├── infrastructure/
│   │   └── sqlite/
│   │       ├── migrations/
│   │       │   ├── 001_initial.sql               # [EXISTING] app_settings only (unchanged)
│   │       │   └── 002_study_history.sql         # [NEW] study_history table + index
│   │       ├── history_repo.go                   # [NEW] Implements scale.StudyHistoryRepository
│   │       └── history_repo_test.go              # [NEW] Integration tests (upsert, empty system ID, ordering, limit)
│   └── delivery/
│       └── wails/
│           ├── errors.go                         # [EXISTING] Reused translateError
│           ├── scale_dto.go                      # [NEW] Flat camelCase DTOs + mappers
│           ├── scale_service.go                  # [NEW] ScaleService (5 RPC methods)
│           └── scale_service_test.go             # [NEW] DTO mapping, fallback, & error hygiene tests
└── frontend/
    ├── bindings/                                 # [REGENERATED] via `wails3 generate bindings -ts -i -clean`
    └── src/
        ├── app/
        │   ├── MainLayout.tsx                    # [UPDATED] Route activeModule === "scale-explorer"
        │   └── App.test.tsx                      # [UPDATED] Verify default Scale Explorer route
        ├── stores/
        │   ├── useNavigationStore.ts             # [UPDATED] Default activeModule = "scale-explorer"
        │   ├── useNavigationStore.test.ts        # [UPDATED] Update default module assertion
        │   ├── useSettingsStore.ts               # [EXISTING]
        │   ├── useScaleSelectionStore.ts         # [NEW] Selection, projection, settings sync, RecordScaleStudy
        │   └── useScaleSelectionStore.test.ts    # [NEW] Invariance, staleness, fallback, RecordScaleStudy discipline
        ├── shared/
        │   ├── ui/                               # [EXISTING] Card, SelectField, SegmentedControl, ToggleField
        │   └── fretboard/                        # [NEW] Centralized pure-presentation SVG instrument
        │       ├── index.ts                      # Public exports
        │       ├── types.ts                      # UI-only view-model types (zero @bindings imports)
        │       ├── geometry.ts                   # Pure coordinate math, fret spacing, bracket lane packing
        │       ├── geometry.test.ts              # Coordinate alignment, inlays, lane packing tests
        │       ├── Fretboard.tsx                 # Top-level composed instrument (memoized layers + tooltip)
        │       ├── Fretboard.test.tsx            # Rendering, states, labels, brackets, selection, keyboard, isolation
        │       ├── FretboardViewport.tsx         # Horizontal scroll container, Position View auto-focus
        │       ├── FretboardStringLabels.tsx     # Sticky left string-label column
        │       ├── FretboardNeckLayer.tsx        # Memoized neck, nut, frets, inlays, fret numbers
        │       ├── FretboardPositionLayer.tsx    # Memoized bracket lanes, canonical tint, dashed OctaveVariants
        │       ├── FretboardNotesLayer.tsx       # Memoized active/root/muted/selected note markers
        │       ├── FretboardDetectedLayer.tsx    # Memoized isolated Phase 5 detected-note overlay
        │       └── FretboardControls.tsx         # Compact toolbar (view, label, roots, boundaries, zoom)
        └── features/
            ├── settings/                         # [EXISTING]
            └── scale-explorer/                   # [NEW]
                ├── index.ts                      # Public barrel exporting ScaleExplorerView
                ├── components/
                │   ├── ScaleExplorerView.tsx     # Main layout, error/fallback banners, store wiring
                │   ├── ScaleSelector.tsx         # Grouped by category (Pentatonic, Major & Minor, Blues)
                │   ├── KeySelector.tsx           # 12 chromatic root keys selector
                │   ├── TeachingSystemSelector.tsx# Tuning-aware strategy selector with disabled reasons
                │   ├── PositionSelector.tsx      # Dynamic N-button selector + Prev/Next
                │   ├── SelectedNoteBar.tsx       # Fixed-height readout (IBM Plex Mono Hz)
                │   └── ScaleInfoPanel.tsx        # Collapsible secondary theory panel
                └── ScaleExplorerView.test.tsx    # Full UI flow, tuning fallback, collapsible info, keyboard
```

### 4.2 Go Domain Additions (`internal/domain/music`)

#### `ParseSpelledNote` (`pitch.go`)

```go
// ParseSpelledNote parses an ASCII note name (e.g., "A", "Db", "F#", "Gbb", "C##") into a SpelledNote.
func ParseSpelledNote(raw string) (SpelledNote, error)
```

- Valid letters: `'A'..'G'` (uppercase only).
- Valid accidental suffixes: `""` (`0`), `"#"` (`+1`), `"##"` (`+2`), `"b"` (`-1`), `"bb"` (`-2`).
- Rejects any other input with `fmt.Errorf("%w: invalid note name %q", domain.ErrInvalidInput, raw)`.

#### `ProjectionRequest.ReferenceA4Hz` (`projection.go`)

```go
type ProjectionRequest struct {
	Instance       ScaleInstance
	Instrument     InstrumentConfig
	Strategy       PositionStrategy
	ViewMode       ViewMode
	LabelMode      LabelMode
	ActivePosition int
	ReferenceA4Hz  float64 // Defaults to DefaultReferenceA4Hz (440.0) when 0.
}
```

#### `TeachingSystemAvailability` (`catalog.go`)

```go
// TeachingSystemAvailability pairs a TeachingSystem with its compatibility against a tuning.
type TeachingSystemAvailability struct {
	System     TeachingSystem
	Compatible bool
	Reason     string
}

func (c *Catalog) ListTeachingSystemsForTuning(scaleID string, tuning Tuning) ([]TeachingSystemAvailability, error)
```

- If `scaleID != ""`, validates `scaleID` exists via `GetScale(scaleID)` (returns `domain.ErrNotFound` otherwise).
- Returns every strategy matching `scaleID` in `CompatibleScaleIDs` (or all strategies when `scaleID == ""`), marking `Compatible: strategy.Supports(scale, tuning)`.
- When `Compatible == false`, sets `Reason` to `"Requires standard 6-string tuning intervals (P4-P4-P4-M3-P4)."` for template-anchored strategies (`pentatonic_5pos`, `caged`).

### 4.3 SQLite Schema & Repository (`internal/infrastructure/sqlite`)

#### `migrations/002_study_history.sql`

```sql
CREATE TABLE IF NOT EXISTS study_history (
    scale_id           TEXT NOT NULL,
    root_key           TEXT NOT NULL,
    teaching_system_id TEXT NOT NULL DEFAULT '',
    last_studied_at    TEXT NOT NULL,
    PRIMARY KEY (scale_id, root_key, teaching_system_id)
);

CREATE INDEX IF NOT EXISTS idx_study_history_last_studied_at
    ON study_history (last_studied_at DESC);
```

- `PRIMARY KEY (scale_id, root_key, teaching_system_id)` enforces uniqueness and guarantees idempotent upsert for both named strategies (`"pentatonic_5pos"`) and empty-string fallback (`""`).
- `RecordStudy` query:
  ```sql
  INSERT INTO study_history (scale_id, root_key, teaching_system_id, last_studied_at)
  VALUES (?, ?, ?, ?)
  ON CONFLICT (scale_id, root_key, teaching_system_id)
  DO UPDATE SET last_studied_at = excluded.last_studied_at
  ```
- `ListRecent` query:
  ```sql
  SELECT scale_id, root_key, teaching_system_id, last_studied_at
  FROM study_history
  ORDER BY last_studied_at DESC, scale_id ASC, root_key ASC
  LIMIT ?
  ```

### 4.4 Application Layer Contract (`internal/application/scale`)

```go
package scale

import (
	"context"
	"time"

	"fretless/internal/domain/music"
	domainsettings "fretless/internal/domain/settings"
)

type MusicCatalog interface {
	ListScales() []music.ScaleDefinition
	GetScale(id string) (music.ScaleDefinition, error)
	GetTuning(id string) (music.Tuning, error)
	ListTeachingSystemsForTuning(scaleID string, tuning music.Tuning) ([]music.TeachingSystemAvailability, error)
	GetStrategy(id string) (music.PositionStrategy, error)
	InstantiateScale(scaleID string, root music.SpelledNote) (music.ScaleInstance, error)
}

type SettingsReader interface {
	GetSettings(ctx context.Context) (domainsettings.AppSettings, error)
}

type StudyRecord struct {
	ScaleID          string
	RootKey          string
	TeachingSystemID string
	LastStudiedAt    time.Time
}

type StudyHistoryRepository interface {
	RecordStudy(ctx context.Context, record StudyRecord) error
	ListRecent(ctx context.Context, limit int) ([]StudyRecord, error)
}

type ProjectionQuery struct {
	ScaleID          string
	RootKey          string
	TeachingSystemID string
	ViewMode         music.ViewMode
	LabelMode        music.LabelMode
	ActivePosition   int
}

type ProjectionOutput struct {
	Projection                 music.FretboardProjection
	InlayFrets                 []int
	PreferredAccidental        string
	ReferenceA4Hz              float64
	PositionsAvailable         bool
	PositionsUnavailableReason string
}
```

- Constructor: `NewUseCases(catalog MusicCatalog, settings SettingsReader, history StudyHistoryRepository) *UseCases` (with optional injected clock or `time.Now().UTC()` helper for deterministic unit tests).
- Fallback rule in `ProjectFretboard`:
  - Empty `TeachingSystemID`: pick the first strategy where `Compatible == true`. If none exist, set `effectiveViewMode = music.ViewModeFull`, `strategy = nil`, `PositionsAvailable = false`, `PositionsUnavailableReason = fmt.Sprintf("No position system supports %s in %s tuning. Showing full fretboard.", def.Name, tuning.Name)`.
  - Explicit non-empty `TeachingSystemID`: fetch strategy, check `strategy.Supports(def, tuning)`. Return wrapped `domain.ErrIncompatibleStrategy` if unsupported.
- `RecordScaleStudy`: validates `scaleID` via `GetScale`, parses `rootKey` via `ParseSpelledNote`, verifies `teachingSystemID` is either `""` (allowed only when 0 strategies support `(scale, activeTuning)`) or a compatible strategy ID, and upserts `StudyRecord{ScaleID, RootKey: root.String(), TeachingSystemID, LastStudiedAt: nowUTC}`.

### 4.5 Wails v3 Service & DTO Contracts (`internal/delivery/wails`)

#### Service Methods (`ScaleService`)
- `ListScales() []ScaleSummaryDTO`
- `ListRootKeys() []RootKeyDTO`
- `ListTeachingSystems(scaleID string) ([]TeachingSystemDTO, error)`
- `GetFretboardProjection(req FretboardProjectionRequestDTO) (FretboardProjectionDTO, error)`
- `RecordScaleStudy(req RecordScaleStudyRequestDTO) error`

#### DTO Schemas (`scale_dto.go`, camelCase JSON tags)

| DTO | Fields |
| :--- | :--- |
| **`ScaleSummaryDTO`** | `id`, `name`, `category`, `formula`, `stepPattern`, `description`, `noteCount` |
| **`RootKeyDTO`** | `value` (`"C"`, `"Db"`, ..., `"B"`), `label`, `pitchClass` (`0..11`) |
| **`TeachingSystemDTO`** | `id`, `name`, `description`, `compatibleWithActiveTuning` (`bool`), `incompatibilityReason` (`string`) |
| **`FretLocationDTO`** | `stringNumber` (`int`), `fret` (`int`) |
| **`FretRangeDTO`** | `min` (`int`), `max` (`int`) |
| **`StringSpecDTO`** | `number` (`int`, 1-based), `openPitchMidi` (`int`), `label` (`string`) |
| **`ScaleNoteDTO`** | `name` (`string`), `pitchClass` (`int`), `degree` (`string`), `intervalSymbol` (`string`), `isRoot` (`bool`) |
| **`ScalePositionDTO`** | `index` (`int`), `label` (`string`), `fretRange` (`FretRangeDTO`), `octaveVariants` (`[]FretRangeDTO`), `locations` (`[]FretLocationDTO`) |
| **`ProjectedNoteDTO`** | `stringNumber` (`int`), `fret` (`int`), `midi` (`int`), `noteName` (`string`), `octave` (`int`), `frequencyHz` (`float64`), `degree` (`string`), `isRoot` (`bool`), `state` (`"root" \| "scale" \| "selected" \| "detected" \| "muted"`), `positionId` (`int`) |
| **`FretboardProjectionRequestDTO`** | `scaleId`, `rootKey`, `teachingSystemId`, `viewMode`, `labelMode`, `activePosition` |
| **`FretboardProjectionDTO`** | `scaleId`, `scaleName`, `scaleCategory`, `scaleFormula`, `scaleStepPattern`, `scaleDescription`, `rootKey`, `scaleNotes` (`[]ScaleNoteDTO`), `tuningId`, `tuningName`, `strings` (`[]StringSpecDTO`, ordered high→low: String 1 top), `fretCount`, `inlayFrets` (`[]int`), `preferredAccidental`, `referenceA4Hz`, `teachingSystemId`, `viewMode`, `labelMode`, `activePosition`, `positionsAvailable` (`bool`), `positionsUnavailableReason` (`string`), `viewportFocusRange` (`FretRangeDTO`), `positions` (`[]ScalePositionDTO`), `notes` (`[]ProjectedNoteDTO`) |
| **`RecordScaleStudyRequestDTO`** | `scaleId`, `rootKey`, `teachingSystemId` |

#### `main.go` Service Registration Order

```go
Services: []application.Service{
    application.NewService(settingsService), // Shutdown last -> closes SQLite
    application.NewService(scaleService),    // Uses SQLite HistoryRepo
    application.NewService(systemService),
},
```

*(In Phase 5, `audioService` registers after `scaleService` so reverse shutdown always stops audio capture before closing SQLite.)*

### 4.6 Frontend Contracts

#### `shared/fretboard/types.ts` (Pure Presentation — Zero `@bindings/*` Imports)

```ts
export type FretboardViewMode = "position" | "full";
export type FretboardLabelMode = "note" | "degree" | "hidden";
export type FretboardNoteState = "root" | "scale" | "selected" | "detected" | "muted";

export interface FretLocationView {
  stringNumber: number;
  fret: number;
}

export interface FretRangeView {
  min: number;
  max: number;
}

export interface FretboardStringView {
  number: number; // 1-based; array ordered top (1) to bottom (N)
  label: string;
}

export interface FretboardPositionView {
  index: number;
  label: string;
  fretRange: FretRangeView;
  octaveVariants: readonly FretRangeView[];
  locations: readonly FretLocationView[];
}

export interface FretboardNoteView {
  stringNumber: number;
  fret: number;
  midi: number;
  noteName: string;
  octave: number;
  frequencyHz: number;
  degree: string;
  isRoot: boolean;
  state: FretboardNoteState;
  positionId: number;
}

export interface DetectedFretMarker {
  stringNumber: number;
  fret: number;
  inScale?: boolean;
  isRoot?: boolean;
}

export interface FretboardProps {
  strings: readonly FretboardStringView[];
  fretCount: number;
  inlayFrets: readonly number[];
  notes: readonly FretboardNoteView[];
  positions: readonly FretboardPositionView[];
  viewMode: FretboardViewMode;
  labelMode: FretboardLabelMode;
  activePosition: number;
  viewportFocusRange: FretRangeView;
  showPositionBoundaries: boolean;
  emphasizeRoots: boolean;
  zoomLevel: number;
  selectedLocations: readonly FretLocationView[];
  detectedLocations?: readonly DetectedFretMarker[];
  onNoteClick?: (loc: FretLocationView) => void;
  onClearSelection?: () => void;
  onPositionSelect?: (index: number) => void;
}
```

#### `shared/fretboard/geometry.ts`
- `MIN_ZOOM = 0.75`, `MAX_ZOOM = 2.0`, `ZOOM_STEP = 0.25`, `DEFAULT_ZOOM = 1.0`.
- Pure layout calculator returning exact SVG dimensions, `fretX(fret)` / `fretCenterX(fret)` (fret 0 rendered in a clean open-string column immediately left of the thick nut bar), `stringY(rowIndex)`, marker radius, and non-overlapping `packPositionLanes(positions)` assigning each `ScalePosition` a `laneIndex` (`0, 1, ...`) so adjacent overlapping brackets never collide.
- Helper `clampZoom(zoom: number): number` and `computeFocusScrollLeft(focusRange, containerWidth, layout)` centering `viewportFocusRange` within `[0, maxScroll]`.

#### `stores/useScaleSelectionStore.ts`
- **State:** `scaleId`, `rootKey`, `teachingSystemId`, `viewMode`, `selectedPosition`, `labelMode`, `showPositionBoundaries`, `emphasizeRoots`, `zoomLevel`, `selectedLocation`, `scales`, `rootKeys`, `teachingSystems`, `projection`, `status`, `errorMessage`, `hydratedDefaults`, `lastRecordedStudyKey`, `latestRequestId`.
- **Actions:**
  - `initialize(settingsDefaults?)`: loads `ListScales()` + `ListRootKeys()` once, applies `defaultViewMode`/`defaultLabelMode` on first ready settings snapshot, loads `teachingSystems` + `projection`.
  - `setScale(scaleId)`: clears `selectedLocation`, resets `selectedPosition` to `1`, resolves compatible teaching system, reloads teaching systems + projection, triggers `RecordScaleStudy` on success if tuple changed.
  - `setRootKey(rootKey)`: clears `selectedLocation`, reloads projection, triggers `RecordScaleStudy` on success if tuple changed.
  - `setTeachingSystem(teachingSystemId)`: clears `selectedLocation`, resets `selectedPosition` to `1`, reloads projection, triggers `RecordScaleStudy` on success if tuple changed.
  - `setViewMode(viewMode)`: preserves `scaleId`/`rootKey`/`teachingSystemId`; no-op if switching to `"position"` when `positionsAvailable === false`; reloads projection (**never** calls `RecordScaleStudy`).
  - `setSelectedPosition(positionIndex)`: clamps to `[1, positions.length]`, reloads projection (**never** calls `RecordScaleStudy`).
  - `focusPosition(positionIndex)`: atomically sets `selectedPosition` and `viewMode = "position"` while preserving scale/key (**never** calls `RecordScaleStudy`).
  - `setLabelMode(labelMode)`, `togglePositionBoundaries()`, `toggleEmphasizeRoots()`, `zoomIn()`, `zoomOut()`, `resetZoom()`, `toggleSelectedLocation(loc)`, `clearSelectedLocation()`, `syncWithSettings()`.

#### `features/scale-explorer/index.ts`
- Exports `ScaleExplorerView` only (no internal subcomponents leaked).

---

## 5. Acceptance Criteria

### Domain Additions (`internal/domain/music`)
- **AC-001**: Given valid ASCII note names (`"C"`, `"Db"`, `"F#"`, `"Gb"`, `"C##"`, `"Bbb"`), When calling `ParseSpelledNote`, Then exact `SpelledNote` values are returned and round-trip with `.String()`; invalid inputs (`""`, `"a"`, `"H"`, `"C###"`, `"Cb#"`) return `errors.Is(err, domain.ErrInvalidInput)`.
- **AC-002**: Given `ProjectionRequest.ReferenceA4Hz = 432.0`, When calling `ProjectFretboard`, Then `A4` (MIDI `69`) reports `Frequency == 432.0` Hz; when `ReferenceA4Hz == 0`, it defaults to `440.0` Hz; negative or `NaN` values return `ErrInvalidInput`.
- **AC-003**: Given `Catalog.ListTeachingSystemsForTuning`, When querying `minor_pentatonic` with `drop_d` or `dadgad`, Then `pentatonic_5pos` and `caged` are returned with `Compatible: false` and a non-empty `Reason`; querying `major_scale` with `dadgad` returns `3nps` with `Compatible: true` and `caged` with `Compatible: false`.

### SQLite Study History (`internal/infrastructure/sqlite`)
- **AC-004**: Given a fresh DB in `t.TempDir()`, When `Migrate` executes, Then `schema_migrations` records both `001_initial.sql` and `002_study_history.sql`, and `study_history` exists with composite primary key `(scale_id, root_key, teaching_system_id)`.
- **AC-005**: Given two `RecordStudy` calls for the same `(scale_id, root_key, teaching_system_id)` — including `teaching_system_id = ""` — When querying `study_history`, Then exactly **1** row exists with the newer `last_studied_at` timestamp.
- **AC-006**: Given multiple distinct studied scales, When calling `ListRecent(ctx, 2)`, Then the 2 most recently studied rows are returned in descending `last_studied_at` order.

### Application & Wails Delivery (`internal/application/scale`, `internal/delivery/wails`)
- **AC-007**: Given `Settings` configured to `drop_d` tuning, When calling `ScaleService.GetFretboardProjection` for `minor_pentatonic` + `A` with empty `teachingSystemId`, Then it succeeds with `viewMode: "full"`, `teachingSystemId: ""`, `positionsAvailable: false`, non-empty `positionsUnavailableReason`, `positions: []`, and all accurate scale notes across the `drop_d` neck.
- **AC-008**: Given `Settings` configured to `drop_d` tuning, When explicitly passing `teachingSystemId: "pentatonic_5pos"` for `minor_pentatonic`, Then `ScaleService.GetFretboardProjection` returns the sanitized incompatible-strategy error (zero SQL/internal details).
- **AC-009**: Given `ScaleService.GetFretboardProjection` is called directly in unit tests, When checking the mock `StudyHistoryRepository`, Then `RecordStudy` call count is **0**.
- **AC-010**: Given `wails3 generate bindings -ts -i -clean`, Then TypeScript bindings for `ScaleService` (5 methods) and all DTOs generate cleanly under `frontend/bindings/`.

### Frontend Store & Selection Semantics (`useScaleSelectionStore`, `useNavigationStore`)
- **AC-011**: Given app startup with no prior navigation state, When rendering `App`, Then `useNavigationStore.activeModule` equals `"scale-explorer"` and `ScaleExplorerView` mounts.
- **AC-012**: Given `minor_pentatonic` + `A` selected in `full` view, When switching to `position` view (Position 1) and back to `full` view, Then `scaleId`, `rootKey`, and `teachingSystemId` remain unchanged and `RecordScaleStudy` is **not** called.
- **AC-013**: Given `scaleId` changes from `minor_pentatonic` to `major_scale`, When projection resolves, Then `selectedLocation` clears, `selectedPosition` resets to `1`, and `RecordScaleStudy` is called **once** with the new `(scaleId, rootKey, teachingSystemId)`.
- **AC-014**: Given two overlapping async projection calls (request #1 resolves *after* request #2), When both settle, Then state reflects **only** request #2's projection.
- **AC-015**: Given `useSettingsStore` updates `tuningId` or `fretCount` (or receives `settings:updated`), Then `useScaleSelectionStore` re-fetches `teachingSystems` and `projection` automatically while preserving `scaleId` and `rootKey`.

### Centralized SVG Fretboard (`shared/fretboard/`)
- **AC-016**: Given 6 strings, 22 frets, and A Minor Pentatonic notes, When rendering `<Fretboard />`, Then all 6 string labels render in the sticky left column (`e, B, G, D, A, E`), frets `0..22` and standard inlays (`3, 5, 7, 9, 12` double, `15, 17, 19, 21`) render accurately, and `root` markers are visually distinct from `scale` markers.
- **AC-017**: Given `labelMode` toggles `"note"` → `"degree"` → `"hidden"`, When re-rendering, Then note markers display spelled note names, scale degrees, or empty labels respectively while keeping accessible `aria-label` descriptions present.
- **AC-018**: Given `viewMode === "position"` and `viewportFocusRange = { min: 4, max: 9 }`, When rendering or changing `activePosition`, Then `FretboardViewport` scrolls horizontally to center frets `4..9` (respecting `prefers-reduced-motion: reduce`).
- **AC-019**: Given `viewMode === "full"` and `showPositionBoundaries === true` with overlapping positions, When rendering, Then numbered position brackets pack into non-overlapping lanes above the fretboard, the selected position highlights its canonical range with a subtle tint band and shows its `octaveVariants` with dashed brackets, and clicking **"Focus Position"** triggers `onFocusPosition`.
- **AC-020**: Given a note marker clicked via pointer or keyboard (`Enter`/`Space`), When `onNoteClick` fires, Then `selectedLocations` reflects selection with distinct outline + `aria-pressed="true"`, and pressing `Escape` calls `onClearSelection`.
- **AC-021**: Given `Fretboard` mounted with `React.memo` spy/counters, When **only** `detectedLocations` changes, Then `FretboardDetectedLayer` updates while `FretboardNeckLayer`, `FretboardPositionLayer`, and `FretboardNotesLayer` do **not** re-render.

### Scale Explorer UI & Verification Gate
- **AC-022**: Given `ScaleExplorerView` rendered with `positionsAvailable === false` (e.g., `drop_d` + Minor Pentatonic), Then Position View is disabled, an accessible explanatory notice is shown, and Full Fretboard View renders all scale notes cleanly.
- **AC-023**: Given `ScaleExplorerView` rendered initially, Then `ScaleInfoPanel` is collapsed by default; expanding it shows formula, scale notes, degrees, step pattern, and description; selecting a note displays its note, octave, degree, string/fret, and `IBM Plex Mono` Hz inside the fixed-height `SelectedNoteBar`.
- **AC-024**: Given the complete Phase 3 implementation, Then `internal/domain/...` imports Go stdlib only; `go.mod` contains zero `malgo` and zero new dependencies; `go test -race ./...`, `golangci-lint run ./...`, `pnpm --dir frontend typecheck`, `pnpm --dir frontend lint`, `pnpm --dir frontend test`, `pnpm --dir frontend build`, and `CGO_ENABLED=0 wails3 task build` all exit `0`.

---

## 6. Test Automation Strategy

Following [AGENTS.md](../../AGENTS.md), **strict TDD** applies to every Go package and frontend module in Phase 3 (RED → confirm failure → GREEN → REFACTOR).

| Layer | Test Files | Key Cases Covered |
| :--- | :--- | :--- |
| **Domain Music** | `pitch_test.go`, `projection_test.go`, `catalog_test.go` | `ParseSpelledNote` valid/invalid & round-trip; `ReferenceA4Hz` (`0` default, `432 Hz`, invalid `NaN`/`-1`); `ListTeachingSystemsForTuning` compatibility across `standard_6`, `eb_standard`, `drop_d`, `dadgad`. |
| **SQLite Integration** | `internal/infrastructure/sqlite/history_repo_test.go` | Fresh DB migration (`001` + `002`), upsert idempotency (including `teaching_system_id = ""`), descending `ListRecent` order and limit, persistence across DB close/reopen (`t.TempDir()`). |
| **Application Scale** | `internal/application/scale/usecases_test.go` | In-memory fakes: default strategy auto-selection, `drop_d`/`dadgad` graceful fallback (`PositionsAvailable: false`), explicit incompatible strategy returns `ErrIncompatibleStrategy`, `ReferenceA4Hz` forwarding, `ProjectFretboard` never calls `RecordStudy`, `RecordScaleStudy` validates inputs and persists canonical root. |
| **Wails Delivery** | `internal/delivery/wails/scale_service_test.go` | All 5 `ScaleService` methods, DTO mapping (strings ordered high→low, `noteName`, `frequencyHz`), sanitized error messages hiding raw SQL/driver text. |
| **Fretboard Geometry & SVG** | `shared/fretboard/{geometry.test.ts,Fretboard.test.tsx}` | `fretX` monotonicity, inlay positions (12/22/24 frets), `packPositionLanes` zero-overlap guarantee, `clampZoom`, `computeFocusScrollLeft`, sticky labels, note states, label modes, non-color cues, Position View focus scroll (`prefers-reduced-motion`), Full View brackets + dashed `OctaveVariants`, controlled multi-select, keyboard `Enter`/`Space`/`Escape`, `FretboardDetectedLayer` memo isolation. |
| **Frontend Stores** | `useNavigationStore.test.ts`, `useScaleSelectionStore.test.ts` | Default `"scale-explorer"` route, view-switch invariance, monotonic `requestId` out-of-order response guard, settings reactivity, `RecordScaleStudy` fires only on `(scaleId, rootKey, teachingSystemId)` change and deduplicates repeats. |
| **Feature & Shell UI** | `ScaleExplorerView.test.tsx`, `App.test.tsx` | Grouped scale selector, 12 keys, dynamic 5 vs. 7 position buttons + Prev/Next, `Focus Position` action, incompatible-tuning disabled notice, fixed-height `SelectedNoteBar` (`Hz`), collapsible `ScaleInfoPanel`, error/retry banner, `MainLayout` routing. |

- **Test Data Management:** Zero committed `.db` fixtures; every SQLite test uses `t.TempDir()`.
- **Static & Boundary Checks:** `golangci-lint run ./...`, `pnpm --dir frontend typecheck`, `pnpm --dir frontend lint` (enforcing zero `@bindings/*` imports in `shared/fretboard/` and `features/scale-explorer/components/`).
- **Hardware / Performance:** No microphone or audio hardware needed. Verify `FretboardDetectedLayer` isolation via render-count assertion test.

---

## 7. Rationale & Context

| Decision | Rationale |
| :--- | :--- |
| **Explicit `RecordScaleStudy` + `teaching_system_id = ''` (A1)** | Avoids hidden write side-effects in read projections and eliminates SQLite `NULL != NULL` duplicate rows when studying scales in Full View on incompatible tunings. |
| **Graceful tuning fallback instead of error wall (A2)** | Learners in Drop D or DADGAD still need to explore Minor Pentatonic notes across the neck accurately; honesty about strategy compatibility beats hiding the fretboard. |
| **Default landing module `"scale-explorer"` (A3)** | Ensures launching Fretless opens immediately to the core instrument instead of a Phase 4 placeholder page. |
| **Non-overlapping bracket lanes + dashed `OctaveVariants` (A4)** | Adjacent boxes always overlap (e.g., Pos 1 `5–8` ↔ Pos 2 `7–10`); lane packing keeps labels legible without coloring notes with 5 distracting hues. |
| **Controlled `selectedLocations[]` API in `shared/fretboard/` (A5)** | Phase 4 Fretboard Trainer (`find_note`, `scale_id`) requires multi-note selection; designing the reusable contract now avoids breaking changes later. |
| **`ReferenceA4Hz` on `ProjectionRequest` (D2)** | Ensures displayed hover/readout Hz honors the user's Settings → Audio concert pitch calibration instead of hardcoding `440.0 Hz`. |
| **Pure view-model types in `shared/fretboard/` (D3)** | Keeps `shared/` strictly reusable and compliant with ESLint import boundaries while enabling fast isolated unit tests. |
| **Memoized `FretboardDetectedLayer` Isolation** | Preparing for Phase 5's 20–30 Hz audio pitch stream now prevents costly full-neck SVG re-renders and guarantees low input-to-display latency later. |

---

## 8. Dependencies & External Integrations

- **PLT-001 (Go Runtime):** Go `1.27+` (`windows/amd64` primary development host).
- **PLT-002 (Wails v3 Framework):** `v3.2.0` (`application.Service`, static-analysis TS interface binding generation).
- **PLT-003 (Frontend Stack):** React `18.x`, TypeScript `5.x` strict mode, Vite `8.x`, Tailwind CSS `4.x`, Zustand `5.x`, Vitest `5.x` + React Testing Library.
- **INF-001 (Local Embedded Database):** Pure-Go SQLite (`modernc.org/sqlite`) already installed in Phase 2.
- **INF-002 (Browser/WebView APIs):** Native SVG DOM, CSS `position: sticky`, `Element.scrollTo`, and `window.matchMedia("(prefers-reduced-motion: reduce)")`.
- **DAT-001 (Embedded Migrations):** Go `embed.FS` auto-loading `002_study_history.sql` after `001_initial.sql`.
- **DAT-002 (Static Music Catalogs):** Immutable in-memory Go definitions in `internal/domain/music`.
- **COM-001 (Local-Only Privacy):** Zero external network integrations, CDNs, or telemetry; zero new Go or npm dependencies added in Phase 3.

---

## 9. Examples & Edge Cases

### 9.1 A Minor Pentatonic — Position View ↔ Full View ↔ Open Octave Variant
1. App opens on **Scale Explorer** with `minor_pentatonic`, root `A`, `pentatonic_5pos`, `standard_6`, 22 frets.
2. User switches to **Position View**, Position `1` (`FretRange: 5–8`, `ViewportFocusRange: 4–9`). The viewport smoothly centers frets `4–9`; Position 1's 12 notes show as `root`/`scale`, outside notes show `muted`.
3. User switches back to **Full Fretboard View**. `scaleId`, `rootKey`, and `teachingSystemId` stay unchanged; `RecordScaleStudy` is **not** called.
4. User clicks the **Position 4** bracket (`12–15`). Position 4's canonical range shows a subtle vertical tint band, its open-position `OctaveVariant` (`0–3`) displays a dashed secondary bracket, and clicking **Focus Position** jumps straight into Position View focused on frets `11–16`.

### 9.2 C Major — Coexisting `caged` (5 Shapes) and `3nps` (7 Patterns)
1. Selecting `major_scale` + `C` shows both `caged` and `3nps` compatible in `standard_6`.
2. Under `caged`, `PositionSelector` displays **5** buttons (`C Shape`, `A Shape`, `G Shape`, `E Shape`, `D Shape`).
3. Switching to `3nps` updates `PositionSelector` dynamically to **7** buttons (`Pattern 1 (Ionian)` .. `Pattern 7 (Locrian)`), resets `selectedPosition` to `1`, clears `selectedLocation`, and calls `RecordScaleStudy` once for `("major_scale", "C", "3nps")`.

### 9.3 Alternate Tuning Fallback (`drop_d` & `dadgad`)
1. User sets Tuning to `Drop D` in **Settings** and returns to **Scale Explorer** (`minor_pentatonic` + `A`).
2. `useScaleSelectionStore` re-fetches automatically via settings reactivity. `pentatonic_5pos` and `caged` report `compatibleWithActiveTuning: false`.
3. `GetFretboardProjection` returns `viewMode: "full"`, `teachingSystemId: ""`, `positionsAvailable: false`, `positionsUnavailableReason: "No position system supports Minor Pentatonic in Drop D tuning. Showing full fretboard."`.
4. Position View is disabled with that explanatory notice, while String 6 low `D2` frets display accurately shifted `+2` frets compared to Standard E.
5. Switching scale to `major_scale` in `Drop D` or `DADGAD` automatically enables `3nps` (7 compatible positions).

### 9.4 Rapid Key Switching & Out-of-Order Async IPC
1. User clicks `C` (request #1), then immediately clicks `Eb` (request #2).
2. Request #2 resolves first → UI renders `Eb` and records `Eb` study history.
3. Request #1 resolves later → `requestId < latestRequestId`, so response #1 is discarded without overwriting UI or recording stale study history.

### 9.5 Compact Window (`1024×680`), 24 Frets & `125%` UI Scale
1. With `fretCount = 24`, `uiScale = 1.25`, and window resized to `1024×680`, the fretboard scrolls horizontally cleanly without shrinking markers to illegible sizes.
2. Sticky string labels (`e, B, G, D, A, E`) stay pinned at the left edge throughout scrolling.

### 9.6 Enharmonic Spelling & Non-440 Concert Pitch
1. Selecting `major_scale` + `F` displays `Bb` (never `A#`); selecting `minor_blues` + `A` displays `Eb` (`b5`).
2. Changing `ReferenceA4Hz` in Settings to `432.0 Hz` updates `SelectedNoteBar` and tooltip readout for `A4` (`String 1, Fret 5`) from `440.00 Hz` to `432.00 Hz`.

### 9.7 High-Frequency Detected Overlay Isolation (Phase 5 Readiness)
1. Passing changing `detectedLocations` props (simulating 20–30 Hz audio stream) updates only `FretboardDetectedLayer`.
2. `FretboardNeckLayer`, `FretboardPositionLayer`, and `FretboardNotesLayer` remain memoized with zero unnecessary re-renders.

---

## 10. Validation Criteria & Implementation Plan

### 10.1 Ordered Phase 3 Implementation Tasks

```mermaid
flowchart LR
    T1["T1: Domain Music Additions"] --> T3["T3: application/scale Use Cases"]
    T2["T2: 002_study_history.sql & HistoryRepo"] --> T3
    T3 --> T4["T4: ScaleService, DTOs & main.go"]
    T4 --> T5["T5: Regenerate TS Bindings"]
    T5 --> T6["T6: shared/fretboard Geometry & Layers"]
    T6 --> T7["T7: Fretboard Viewport & Controls"]
    T5 --> T8["T8: Stores & Default Route"]
    T7 --> T9["T9: ScaleExplorerView & MainLayout"]
    T8 --> T9
    T9 --> T10["T10: Full Verification Gate"]
```

| Task | Description | Depends On | Key Files | Primary Verification |
| :---: | :--- | :---: | :--- | :--- |
| **T1** | **TDD — Domain music additions:** load `golang-how-to` + `test-driven-development`; add `ParseSpelledNote`, `ProjectionRequest.ReferenceA4Hz`, and `Catalog.ListTeachingSystemsForTuning`. | — | `internal/domain/music/{pitch,projection,catalog}*.go` | `go test -race ./internal/domain/music/...` |
| **T2** | **TDD — Study history SQLite migration & repo:** add `002_study_history.sql` and `HistoryRepo` (`RecordStudy` upsert + `ListRecent`). | — | `internal/infrastructure/sqlite/migrations/002_study_history.sql`, `history_repo*.go` | `go test -race ./internal/infrastructure/sqlite/...` |
| **T3** | **TDD — Application scale ports & use cases:** implement `ports.go`, `usecases.go` (graceful tuning fallback, `ReferenceA4Hz` forwarding, decoupled `RecordScaleStudy`). | T1, T2 | `internal/application/scale/*.go` | `go test -race ./internal/application/scale/...` |
| **T4** | **TDD — Wails `ScaleService`, DTOs & `main.go` wiring:** implement `scale_dto.go`, `scale_service.go`, register after `SettingsService` in `main.go`. | T3 | `internal/delivery/wails/scale_*.go`, `main.go` | `go test -race ./internal/delivery/wails/...` |
| **T5** | **Regenerate TypeScript interface bindings:** run `wails3 generate bindings -ts -i -clean`. | T4 | `frontend/bindings/` | Exit `0`, 5 `ScaleService` methods generated |
| **T6** | **TDD — `shared/fretboard/` geometry & memoized SVG layers:** `types.ts`, `geometry.ts`, `FretboardNeckLayer`, `FretboardPositionLayer`, `FretboardNotesLayer`, `FretboardDetectedLayer`. | T5 | `frontend/src/shared/fretboard/*` | `pnpm --dir frontend test geometry Fretboard` |
| **T7** | **TDD — `shared/fretboard/` viewport, sticky labels, controls & `Fretboard.tsx`:** auto-focus scroll (`prefers-reduced-motion`), keyboard nav, tooltip, zoom toolbar. | T6 | `frontend/src/shared/fretboard/*` | `pnpm --dir frontend test Fretboard` |
| **T8** | **TDD — `useScaleSelectionStore` & default navigation route:** update `useNavigationStore` default to `"scale-explorer"`; build `useScaleSelectionStore` with staleness guard, settings sync, and `RecordScaleStudy` discipline. | T5 | `frontend/src/stores/use{Navigation,ScaleSelection}Store*.ts` | `pnpm --dir frontend test stores` |
| **T9** | **TDD — `features/scale-explorer/` & `MainLayout` integration:** build `ScaleExplorerView`, selectors, `SelectedNoteBar`, collapsible `ScaleInfoPanel`, wire `MainLayout.tsx`. | T7, T8 | `frontend/src/features/scale-explorer/**`, `frontend/src/app/{MainLayout,App.test}.tsx` | `pnpm --dir frontend test` |
| **T10** | **Full automated & manual desktop verification:** run full check suite, pure-Go build, boundary audit, and native Windows desktop smoke tests. | T9 | Full repository | All `AC-001..AC-024` verified |

### 10.2 Verification Commands (Native Windows PowerShell 5.1)

Run sequentially (build frontend first so `//go:embed all:frontend/dist` compiles cleanly):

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

> **Note:** Never run `golangci-lint` concurrently with `wails3 task build` (which creates/deletes `wails_windows_amd64.syso` during packaging).

### 10.3 Manual Desktop Smoke Checks

1. Launch `wails3 dev` natively on Windows and verify the app opens directly on **Scale Explorer** displaying `A Minor Pentatonic` on the dark `#111418` theme.
2. Verify responsive layout and sticky string labels at `1920×1080`, `1600×900`, `1366×768`, and minimum `1024×680` (including zoomed-in and `125%` UI scale).
3. Test **Position View** auto-focus across Positions `1..5` (and `1..7` for `C Major` + `3nps`), confirming smooth horizontal scrolling and preserved scale/key on switching back to **Full Fretboard View**.
4. In **Full Fretboard View**, verify numbered position-bracket lanes, subtle vertical tint on selected canonical range, dashed secondary brackets on `OctaveVariants` (e.g., Pos 4 `12–15` / `0–3`), and one-click **Focus Position**.
5. Switch labels (`Note Names` / `Scale Degrees` / `Hidden`), toggle roots/boundaries, click a note (verify `SelectedNoteBar` Hz readout and zero layout shift), press `Escape` to clear, and expand/collapse `ScaleInfoPanel`.
6. Change Settings → Tuning to `Drop D` and `Reference A4` to `432 Hz`; verify Scale Explorer gracefully falls back to Full Fretboard View with Position View disabled/explained for `Minor Pentatonic`, while `Major Scale` enables `3nps`, and `A4` reads `432.00 Hz`.
7. Inspect `%APPDATA%\fretless\fretless.db` to confirm `study_history` contains only changed `(scale_id, root_key, teaching_system_id)` entries (including `""` for fallback studies) with no duplicate rows.

---

## 11. Related Specifications / Further Reading

- [AGENTS.md](../../AGENTS.md)
- [Phase 1 — Initial Development Setup](./phase-1-initial-development.md)
- [Phase 2 — Domain Music Engine, SQLite Persistence & Settings](./phase-2-domain-sqlite-settings.md)
- [Software Architecture Specification](../architecture.md)
- [Domain Model Specification](../domain-model.md)
- [Product Design Specification](../product-design.md)
- [Frontend Design Specification](../front-end-design.md)
- [Audio Processing & Pitch Detection Architecture](../audio-processing.md)
- [Wails v3 Documentation](https://v3.wails.io/)
- [WAI-ARIA Authoring Practices Guide](https://www.w3.org/WAI/ARIA/apg/)
