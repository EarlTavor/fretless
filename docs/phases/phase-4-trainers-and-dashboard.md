---
title: Phase 4 — Pattern & Fretboard Trainers + Dashboard
version: "1.0"
date_created: "2026-12-30"
last_updated: "2026-12-30"
owner: "Fretless Engineering"
tags: [practice, pattern-trainer, fretboard-trainer, dashboard, wails-v3, sqlite, zustand, architecture, phase-4]
---

# Introduction

This specification defines the complete, implementation-ready contract for **Phase 4 — Pattern & Fretboard Trainers + Dashboard** of **Fretless**, a desktop-first, local-only, dark-mode-only guitar scale and fretboard learning application. Building on the verified Phase 1 Wails v3 foundation, Phase 2 domain/SQLite/Settings architecture, and Phase 3 Scale Explorer & centralized SVG fretboard engine, Phase 4 delivers five cohesive capabilities:

1. Pure-Go practice domain rules (`internal/domain/practice`) plus minimal `internal/domain/music` range validators and `domain.ErrSessionClosed`, covering Pattern Trainer memorization stages (1–5), position-connection views, Fretboard Trainer question generation (`note_id`, `find_note`, `scale_id`, `degree_id`), strict/non-strict answer evaluation, and dashboard aggregation.
2. Embedded SQLite persistence (`migrations/003_practice.sql` and `PracticeRepo`) for `practice_sessions` and `exercise_attempts`, plus an additive `HistoryRepo.ListRecentStudies` reader decoupled via consumer-owned ports.
3. Application use cases (`internal/application/practice`, `internal/application/dashboard`) keeping expected answers strictly server-side until submission, alongside Wails v3 `PracticeService` (7 RPC methods) and `DashboardService` (1 RPC method) registered in `main.go` with regenerated TypeScript bindings.
4. Additive, backward-compatible `frontend/src/shared/fretboard/` extensions for empty-fret interactive grids, active range framing, anti-answer-leak suppression, trainer evaluation states, and position-connection roles—preserving `FretboardDetectedLayer` memo isolation for Phase 5.
5. Isolated frontend modules for **Pattern Trainer**, **Fretboard Trainer**, and **Dashboard**, reusing Scale Explorer's pure selectors via `@features/scale-explorer` and wired into `MainLayout.tsx` with unified Quick Resume navigation.

This document is structured for unambiguous consumption by both human developers and Generative AI coding agents.

---

## 1. Purpose & Scope

### 1.1 Purpose

Deliver structured scale-pattern memorization, interactive fretboard note/degree recognition training, durable practice history persistence, and a minimal progress Dashboard—while keeping Fretless pure-Go (`CGO_ENABLED=0`), dark-only, and free of external dependencies.

### 1.2 Phase Numbering Reconciliation

> **Doc-vs-Phase Drift Notice:** [Software Architecture Specification](../architecture.md) §10 numbers the Wails v3 scaffold as **Phase 0**, Domain/SQLite/Settings as **Phase 1**, Scale Explorer & SVG Fretboard as **Phase 2**, and Trainers + Dashboard as **Phase 3**. Because [Phase 1 — Initial Development Setup](./phase-1-initial-development.md) shifted `docs/phases/` numbering by `+1`, **this document (`docs/phases/phase-4-trainers-and-dashboard.md`) corresponds strictly to `docs/architecture.md` §10 "Phase 3 — Pattern & Fretboard Trainers + Dashboard".**

| `docs/phases/` File | `docs/architecture.md` §10 Phase | Scope Summary |
| :--- | :--- | :--- |
| `phase-1-initial-development.md` | Phase 0 | Wails v3 scaffold, tooling, dark-only shell, `SystemService` (Complete) |
| `phase-2-domain-sqlite-settings.md` | Phase 1 | `internal/domain/music`, `modernc.org/sqlite` + `001_initial.sql`, `SettingsService` + Settings UI (Complete) |
| `phase-3-scale-explorer-fretboard.md` | Phase 2 | `ScaleService`, `002_study_history.sql`, `useScaleSelectionStore`, `shared/fretboard/` SVG instrument, Scale Explorer UI (Complete) |
| **`phase-4-trainers-and-dashboard.md`** | **Phase 3** | **`internal/domain/practice`, `003_practice.sql`, `PracticeService`, `DashboardService`, Pattern Trainer, Fretboard Trainer, Dashboard (This Spec)** |
| `phase-5-audio-detection.md` *(future)* | Phase 4 | `internal/domain/audio`, `malgo` native audio capture, `AudioService`, Audio Detection UI |

### 1.3 Confirmed Architectural Decisions

All product ambiguities and architectural design choices were explicitly confirmed prior to finalizing this specification:

| # | Decision | Confirmed Choice | Rationale |
| :---: | :--- | :--- | :--- |
| **A1** | **Pattern Trainer Memorization Stages 1–5** | Directly selectable stages (never forced linear order): **1** (`all_note_names`): full pattern with note names (`labelMode: "note"`, roots emphasized); **2** (`scale_degrees_only`): full pattern with scale degrees (`labelMode: "degree"`, roots emphasized); **3** (`degrees_hidden`): full pattern with labels hidden (`labelMode: "hidden"`, roots emphasized, `suppressAnswerHints: true`); **4** (`pattern_only`): root anchors only shown as landmarks (non-root notes hidden, `labelMode: "hidden"`, `suppressAnswerHints: true`); **5** (`manual_note_recall`): graded `PracticeSession` (`module: "pattern_trainer"`, `category: "note_id"` scoped to the selected position's `FretLocation`s), highlighting one target fret (`?`, `suppressAnswerHints: true`) per question and grading via the shared note-name picker. | Gives clear visual progression between Stages 3 and 4 while reusing the `note_id` grading pipeline and note-name picker for Stage 5. |
| **A2** | **`degree_id` answer modality** | Fretboard multi-location selection: user clicks all matching occurrences of the target degree within the active `(StringRange, FretRange)`, sharing the same multi-select interaction and matched/missed/incorrect feedback as `find_note` and `scale_id`. | Resolves the open choice in [domain-model.md](../domain-model.md) §7.3 and builds direct visual fretboard recall consistent with `find_note` and `scale_id`. |
| **A3** | **Unified `QuickResumeTarget` & default landing route** | `DashboardSummary.QuickResumeTarget` supports `kind: "scale" \| "session"`, picking whichever is newer between the latest `study_history` row and the latest **completed** `practice_sessions` row. Dashboard also includes per-row **Resume** (scales) and **Practice Again** (sessions) buttons. Keep `useNavigationStore` default `activeModule` as `"scale-explorer"`. | Reconciles prose vs. illustrative struct in [domain-model.md](../domain-model.md) §7.4 / §12 while preserving [product-design.md](../product-design.md) §3 (Scale Explorer as primary launch experience). |
| **A4** | **Session lifecycle & Dashboard metrics** | Persist `practice_sessions` row on start (`status: "in_progress"`), append `exercise_attempts` on each `SubmitExerciseAnswer`, and expose both `CompleteSession` and `AbandonSession`. Dashboard metrics (`TotalPracticeDurationSec`, `OverallAccuracy`, `CategoryAccuracies`, `RecentSessions`) aggregate **`completed` sessions only**. | Keeps incomplete/cancelled sessions auditable in SQLite without skewing accuracy or duration metrics. |
| **A5** | **Pattern Trainer alternate-tuning fallback** | When the active tuning (`drop_d`, `dadgad`) has `0` compatible teaching systems for the chosen scale (e.g., `minor_pentatonic`), display an inline notice explaining incompatibility, disable position drills cleanly, and offer a one-click **"Open in Scale Explorer"** button. **Fretboard Trainer** works across **all 4 tunings** (`standard_6`, `drop_d`, `eb_standard`, `dadgad`). | Consistent with Phase 3 honesty about `PositionStrategy` compatibility without inventing fake boxes or restricting note-recognition practice on alternate tunings. |
| **D1** | **Cross-application `StudyRecord` decoupling** | Define a consumer-owned `StudyHistoryReader` port inside `internal/application/dashboard` returning `practice.StudyRecord`, implemented via an additive `HistoryRepo.ListRecentStudies(ctx, limit)` method in `internal/infrastructure/sqlite/history_repo.go`. | Zero breaking changes to `internal/application/scale`, zero cross-application imports between `application/dashboard` and `application/scale`. |
| **D2** | **Stdlib session IDs & zero new dependencies** | Generate session IDs with Go stdlib `crypto/rand` (hex UUID-v4 or 16-byte random hex), with injectable ID generator, clock, and `math/rand/v2` RNG in `application/practice` for deterministic tests. | Zero new `go.mod` or `frontend/package.json` dependencies; preserves `CGO_ENABLED=0` pure-Go builds. |
| **D3** | **Cross-feature selector reuse** | Re-export pure presentational selectors (`ScaleSelector`, `KeySelector`, `TeachingSystemSelector`, `PositionSelector` and option types) from `frontend/src/features/scale-explorer/index.ts`. | Allows `pattern-trainer` and `fretboard-trainer` to reuse identical selectors via `@features/scale-explorer` without violating [frontend/eslint.config.js](../../frontend/eslint.config.js). |
| **D4** | **Additive `shared/fretboard/` extensions & answer secrecy** | Keep expected answers strictly server-side in `application/practice` (`sync.Mutex`-protected active session map) so frontend DTOs never leak expected answers before `SubmitExerciseAnswer`. Extend `FretboardProps` additively with `interactiveGrid`, `activeFretRange`, `activeStringRange`, `suppressAnswerHints`, trainer note states (`target`, `correct`, `missed`, `incorrect`), and `connectionRole` (`primary`, `adjacent`, `shared`) using dark-only tokens. | Prevents client-side answer peeking, supports empty-fret clicks and non-color evaluation cues, keeps Scale Explorer 100% unchanged, and preserves `FretboardDetectedLayer` memo isolation. |

### 1.4 Explicitly In Scope

- `internal/domain/errors.go`: `ErrSessionClosed` sentinel error.
- `internal/domain/music`: `FretRange.Validate(fretCount)` and `StringRange.Validate(stringCount)`.
- `internal/domain/practice`: types, invariants, `DifficultyPreset` defaults, deterministic question generation, `EvaluateAnswer` (with `strictSpelling` and matched/missed/extra classification), `BuildPositionConnectionView`, `ComputeDashboardSummary`, and `StudyRecord`.
- `internal/infrastructure/sqlite`: `migrations/003_practice.sql`, `PracticeRepo`, and additive `HistoryRepo.ListRecentStudies`.
- `internal/application/practice`: consumer-owned ports, server-side active question state, `GetPatternView`, `GetPositionConnection`, `StartPatternSession`, `StartFretboardExercise`, `SubmitExerciseAnswer`, `CompleteSession`, `AbandonSession`.
- `internal/application/dashboard`: consumer-owned ports (`StudyHistoryReader`, `PracticeStatsReader`, `CatalogNamer`), `GetSummary`.
- `internal/delivery/wails`: `practice_dto.go`, `practice_service.go` (7 RPC methods), `dashboard_dto.go`, `dashboard_service.go` (1 RPC method), `errors.go` (`ErrSessionClosed`), `main.go` wiring, and regenerated bindings (`wails3 generate bindings -ts -i -clean`).
- `frontend/src/shared/fretboard/`: additive optional props, interactive grid overlay, active range framing, `suppressAnswerHints`, trainer feedback & connection visual states, preserved `FretboardDetectedLayer` memo isolation.
- `frontend/src/features/scale-explorer/index.ts`: re-export pure selectors and option types.
- `frontend/src/stores/`: `useNavigationStore` quick-resume payload/action (keeping default `"scale-explorer"`), `useScaleSelectionStore.applySelection`.
- `frontend/src/features/pattern-trainer/`, `frontend/src/features/fretboard-trainer/`, `frontend/src/features/dashboard/` (each exposing only via `index.ts`), plus `frontend/src/app/MainLayout.tsx` routing.

### 1.5 Explicitly Out of Scope (Non-Goals)

Do **not** implement any of the following in Phase 4:

- `internal/domain/audio`, `github.com/gen2brain/malgo`, CGO audio capture, WASAPI device enumeration, live pitch detection, or `AudioService` (deferred to Phase 5).
- Complex analytics pages, charting libraries, streak gamification, XP systems, or calendar heatmaps (violates [product-design.md](../product-design.md) §9 minimal Dashboard).
- Modifying `001_initial.sql` or `002_study_history.sql` (migrations are strictly forward-only).
- Modifying `internal/domain/music` strategy algorithms to invent fake boxes for `drop_d` or `dadgad`.
- New Go or npm package dependencies (zero external libraries required).
- Light mode, light-mode CSS tokens, or theme toggles.
- Resuming mid-session after an app restart (in-memory active question state is scoped to the running process; unfinished sessions remain `in_progress` in SQLite and are excluded from Dashboard metrics).
- Audio synthesis/metronome, tab editors, backing tracks, chord progressions, or any non-goal in [product-design.md](../product-design.md) §12.

### 1.6 Intended Audience & Verified Phase 3 Baseline

- **Audience:** Solo developer and AI coding agents implementing Phase 4 natively on Windows 11 (`windows/amd64`) using Windows PowerShell `5.1+`.
- **Verified Phase 3 Baseline:**
  - Go `1.27` (`module fretless`, `github.com/wailsapp/wails/v3 v3.2.0`, `modernc.org/sqlite v1.64.0`, zero `malgo`).
  - `wails3 v3.2.0`, `golangci-lint` v2 (`.golangci.yml`), MinGW-w64 GCC on `PATH` (for `go test -race ./...`).
  - Frontend ([`frontend/package.json`](../../frontend/package.json)): `react ^18.2.0`, `react-dom ^18.2.0`, `typescript ^5.2.2`, `vite ^8.2.4`, `tailwindcss ^4.3.5`, `zustand ^5.1.1`, `vitest ^5.1.2`, `@wailsio/runtime 3.2.0`, `eslint ^10.17.0`, `typescript-eslint ^8.79.0`.
  - Pure-Go `CGO_ENABLED=0` desktop build via `wails3 task build`.
  - All Phase 3 automated checks green (`go vet`, `golangci-lint`, `go test -race ./...`, `typecheck`, `lint`, `test`, `build`, `wails3 task build`).

---

## 2. Definitions & Phase 3 Reusable Baseline

### 2.1 Existing Phase 1–3 Assets to Reuse or Minimally Extend

| Asset Path | Current Role | Phase 4 Reuse / Modification |
| :--- | :--- | :--- |
| [`main.go`](../../main.go) | Explicit DI composition root (`SettingsService`, `ScaleService`, `SystemService`). | Construct `PracticeRepo`, `practice.UseCases`, `dashboard.UseCases`, `PracticeService`, `DashboardService`; register **after** `SettingsService` so reverse shutdown always closes SQLite last. |
| [`internal/domain/errors.go`](../../internal/domain/errors.go) | Sentinel errors (`ErrInvalidInput`, `ErrNotFound`, `ErrIncompatibleStrategy`, `ErrAudioUnavailable`). | **Extend** with `ErrSessionClosed`. |
| [`internal/domain/music/fretboard.go`](../../internal/domain/music/fretboard.go) | `Tuning`, `InstrumentConfig`, `FretLocation`, `FretRange`, `StringRange`, `PitchAt`, `LocationsForPitch`, `LocationsForPitchClass`, `InlayFrets`. | **Extend** with `FretRange.Validate(fretCount)` and `StringRange.Validate(stringCount)`. |
| [`internal/domain/music/strategy.go`](../../internal/domain/music/strategy.go) | `PositionStrategy`, `ScalePosition`, `PositionConnection`, `ConnectPositions(primary, adjacent)`. | **Reuse unchanged** for Pattern Trainer Position Connection Mode. |
| [`internal/domain/music/pitch.go`](../../internal/domain/music/pitch.go) & [`catalog.go`](../../internal/domain/music/catalog.go) | `ParseSpelledNote`, `CanonicalRootKeys`, `FormatPitchClass`, `Catalog`, `ListTeachingSystemsForTuning`. | **Reuse unchanged** across trainers and Dashboard `CatalogNamer`. |
| [`internal/domain/settings/settings.go`](../../internal/domain/settings/settings.go) | `PracticeSettings` (`DefaultDifficulty`, `StrictSpelling`, `DefaultQuestionCount` default `10`, bounds `5..50`). | **Reuse unchanged** as default trainer config source. |
| [`internal/infrastructure/sqlite/db.go`](../../internal/infrastructure/sqlite/db.go) & [`migrate.go`](../../internal/infrastructure/sqlite/migrate.go) | WAL SQLite handle (`foreign_keys = ON`, `SetMaxOpenConns(1)`) + embedded forward-only migration runner. | **Reuse unchanged**; `migrations/003_practice.sql` is auto-applied in sorted order. |
| [`internal/infrastructure/sqlite/history_repo.go`](../../internal/infrastructure/sqlite/history_repo.go) | Implements `scale.StudyHistoryRepository` (`RecordStudy`, `ListRecent`). | **Extend** additively with `ListRecentStudies(ctx, limit) ([]practice.StudyRecord, error)`. |
| [`internal/delivery/wails/errors.go`](../../internal/delivery/wails/errors.go) | Translates domain errors to sanitized Wails RPC errors. | **Extend** to handle `domain.ErrSessionClosed`. |
| [`frontend/src/shared/fretboard/`](../../frontend/src/shared/fretboard/Fretboard.tsx) | Memoized SVG fretboard (`Fretboard`, `FretboardControls`, `FretboardDetectedLayer`, `geometry.ts`, `types.ts`). | **Extend additively** (optional interactive grid, active range frame, `suppressAnswerHints`, trainer & connection states). |
| [`frontend/src/shared/ui/`](../../frontend/src/shared/ui/Card.tsx) | `Card`, `SegmentedControl`, `SelectField`, `ToggleField`. | **Reuse** across all 3 new modules. |
| [`frontend/src/shared/styles/tokens.css`](../../frontend/src/shared/styles/tokens.css) | Dark-only palette CSS custom properties and Tailwind v4 `@theme inline`. | **Reuse verbatim**; zero light-mode tokens. |
| [`frontend/src/stores/useNavigationStore.ts`](../../frontend/src/stores/useNavigationStore.ts) | Tracks `activeModule` (default `"scale-explorer"`) and `isSidebarCollapsed`. | **Extend** with optional `resumePayload` + `navigateWithResume` / `consumeResumePayload`. Keep default `"scale-explorer"`. |
| [`frontend/src/stores/useScaleSelectionStore.ts`](../../frontend/src/stores/useScaleSelectionStore.ts) | Manages Scale Explorer selection, projection, settings sync, and `RecordScaleStudy`. | **Extend** with `applySelection({ scaleId, rootKey, teachingSystemId?, viewMode?, positionIndex? })` for Dashboard/Trainer quick-resume. |
| [`frontend/src/stores/useSettingsStore.ts`](../../frontend/src/stores/useSettingsStore.ts) | Holds persisted `AppSettingsDTO` including `practice` defaults. | **Reuse unchanged** to seed Fretboard Trainer defaults and react to tuning/fretCount changes. |
| [`frontend/src/features/scale-explorer/index.ts`](../../frontend/src/features/scale-explorer/index.ts) | Exports `ScaleExplorerView`. | **Extend** to re-export `ScaleSelector`, `KeySelector`, `TeachingSystemSelector`, `PositionSelector`, and their option types. |
| [`frontend/src/app/MainLayout.tsx`](../../frontend/src/app/MainLayout.tsx) | Renders `ScaleExplorerView`, `SettingsView`, or `PlaceholderModuleView`. | **Update** to route `"dashboard"`, `"pattern-trainer"`, and `"fretboard-trainer"`. |
| [`frontend/eslint.config.js`](../../frontend/eslint.config.js) | Strict import boundary enforcement. | **Reuse unchanged**; all new Phase 4 files must pass cleanly. |

### 2.2 Definitions & Acronyms

| Term / Acronym | Exact Definition in This Specification |
| :--- | :--- |
| **`PracticeModule`** | Identifies the graded trainer module: `"pattern_trainer"` or `"fretboard_trainer"`. |
| **`ExerciseCategory`** | Exercise type: `"note_id"` \| `"find_note"` \| `"scale_id"` \| `"degree_id"`. |
| **`PatternTrainerMode`** | `"learning"` \| `"memorization"` \| `"position_connection"`. |
| **`MemorizationStage`** | Directly selectable integer `1..5`: `1=all_note_names`, `2=scale_degrees_only`, `3=degrees_hidden`, `4=pattern_only`, `5=manual_note_recall`. |
| **`DifficultyLevel`** | `"beginner"` \| `"intermediate"` \| `"advanced"`, supplying default fret range, string range, and accidental complexity. |
| **`SessionStatus`** | `"in_progress"` \| `"completed"` \| `"abandoned"`. |
| **`Answer Secrecy`** | Invariant ensuring expected answers for active session questions are stored exclusively in backend memory until the user submits an answer via `SubmitExerciseAnswer`. |
| **`interactiveGrid`** | Optional `<Fretboard />` mode rendering clickable/keyboard-focusable `(string, fret)` hit targets across the active `(StringRange, FretRange)` even where no note marker is displayed. |
| **`suppressAnswerHints`** | Optional `<Fretboard />` flag hiding note names, degrees, and octaves from hover tooltips and `aria-label`s (emitting coordinate-only labels like `"String 4, Fret 7"`) during drills and Memorization Stages 3–5. |
| **`QuickResumeTarget`** | Unified Dashboard target (`kind: "scale" \| "session"`) representing whichever recent study or completed practice session has the newest timestamp. |
| **DTO** | Data Transfer Object — flat camelCase JSON-serializable Go struct exposed over Wails v3 IPC. |
| **TDD** | Test-Driven Development — write failing test first, watch RED, implement minimal GREEN, refactor. |

---

## 3. Requirements, Constraints & Guidelines

### 3.1 Functional & Architectural Requirements

#### Domain Errors & Music Range Helpers (`internal/domain`, `internal/domain/music`)
- **REQ-001 (`ErrSessionClosed`):** Add sentinel error `ErrSessionClosed = errors.New("practice session is already closed")` in `internal/domain/errors.go`.
- **REQ-002 (Range Validators):** Add `FretRange.Validate(fretCount int) error` (`0 <= Min <= Max <= fretCount`) and `StringRange.Validate(stringCount int) error` (`1 <= Min <= Max <= stringCount`) in `internal/domain/music/fretboard.go`, returning wrapped `domain.ErrInvalidInput` on failure.

#### Practice Domain (`internal/domain/practice`)
- **REQ-003 (Core Practice Types & Enums):** Define `PracticeModule`, `ExerciseCategory`, `DifficultyLevel`, `PatternTrainerMode`, `MemorizationStage` (`1..5`), `SessionStatus`, `ExerciseConfig`, `ExerciseQuestion`, `ExerciseAnswer`, `EvaluationResult`, `PracticeSession`, `ExerciseAttempt`, `StudyRecord`, `CategoryAccuracy`, `QuickResumeTarget`, `DashboardSummary`, `PositionConnectionView`, and `DifficultyPreset` importing only Go stdlib and `fretless/internal/domain` + `fretless/internal/domain/music`.
- **REQ-004 (Difficulty Presets):** Implement `PresetForDifficulty(level DifficultyLevel, instrument music.InstrumentConfig) DifficultyPreset` supplying sensible defaults (always clamped to `instrument.FretCount` and `len(instrument.Tuning.Strings)`):
  - `beginner`: frets `0..5`, strings `1..4` (or full `1..6` when explicitly overridden), natural keys only for `find_note` / scale drills when auto-picking.
  - `intermediate`: frets `0..12`, all strings `1..len(Strings)`, common flats/sharps allowed.
  - `advanced`: frets `0..instrument.FretCount`, all strings `1..len(Strings)`, all 12 chromatic keys.
- **REQ-005 (Question Generation):** Implement deterministic-friendly `GenerateQuestions(cfg ExerciseConfig, instrument music.InstrumentConfig, instance *music.ScaleInstance, scopedLocations []music.FretLocation, rng *rand.Rand) ([]ExerciseQuestion, error)`:
  - Validates `cfg.Category`, `cfg.QuestionCount` (`5..50`), `cfg.StringRange`, `cfg.FretRange`, and `cfg.Difficulty`.
  - For **`note_id`** (Fretboard Trainer): samples random `(string, fret)` locations within `(StringRange, FretRange)`, avoiding immediate consecutive duplicates when candidate pool size `> 1`.
  - For **`note_id`** (Pattern Trainer Stage 5 `manual_note_recall`): samples strictly from `scopedLocations` (the selected position's `FretLocation`s), avoiding consecutive duplicates when `len(scopedLocations) > 1`.
  - For **`find_note`**: selects a target pitch class (respecting difficulty key complexity) guaranteed to have at least `1` occurrence in `(StringRange, FretRange)`; expected answer is the complete sorted set of matching `FretLocation`s from `music.LocationsForPitchClass` filtered to `(StringRange, FretRange)`.
  - For **`scale_id`**: requires non-nil `instance`; computes all `FretLocation`s in `(StringRange, FretRange)` whose pitch class satisfies `instance.ContainsPitchClass(pc)`.
  - For **`degree_id`**: requires non-nil `instance`; selects a `ScaleDegree` from `instance.Definition.Degrees` (avoiding immediate consecutive repeats when `len(Degrees) > 1`); expected answer is the complete sorted set of `FretLocation`s in `(StringRange, FretRange)` matching that degree's `PitchClass`.
  - **Every question stores its exact expected answer inside `internal/domain/practice` (`ExpectedAnswer`)** so application/delivery never recomputes mismatched answers and never exposes `ExpectedAnswer` in start-session DTOs.
- **REQ-006 (Answer Evaluation):** Implement `EvaluateAnswer(question ExerciseQuestion, submitted ExerciseAnswer, tuning music.Tuning, strictSpelling bool) (EvaluationResult, error)`:
  - **`note_id`:** requires non-nil `submitted.SpelledNote` (validated via `SpelledNote.Validate()`).
    - When `strictSpelling == false`: match by `PitchClass` equivalence (`submitted.PitchClass() == expected.PitchClass()`).
    - When `strictSpelling == true`: match by exact `SpelledNote` equality (`Letter` and `Accidental`), using the scale's spelling if inside a scale instance or canonical spelling otherwise.
  - **`find_note`, `scale_id`, `degree_id`:** exact set equality between deduplicated `submitted.Locations` and `question.Expected.Locations`. Always populate `MatchedLocations`, `MissedLocations`, and `IncorrectLocations` (extra wrong clicks), sorted low-to-high for consistent rendering.
  - Always populate a concise human-readable `Explanation` (e.g., `"Correct — 7 of 7 occurrences of G."` or `"Missed open string (String 3, Fret 0)."`).
- **REQ-007 (Position Connection Builder):** Implement `BuildPositionConnectionView(positions []music.ScalePosition, primaryIndex, adjacentIndex int) (PositionConnectionView, error)` validating both indices (`1..len(positions)`), rejecting non-adjacent pairs (`abs(primaryIndex - adjacentIndex) != 1` unless wraparound `1 <-> len(positions)` when `len(positions) > 2`), and delegating overlap math strictly to `music.ConnectPositions(primary, adjacent)`.
- **REQ-008 (Dashboard Summary Computation):** Implement `ComputeDashboardSummary(recentScales []StudyRecord, completedSessions []PracticeSession, categoryTotals map[ExerciseCategory]AttemptTally, maxItems int) DashboardSummary`:
  - `TotalPracticeDurationSec`: sum of `DurationSec` across **completed** sessions (provided by repository aggregate so older sessions beyond `maxItems` are included).
  - `OverallAccuracy`: `correct / total` across all completed session attempts (`0.0` when `total == 0`, never `NaN`).
  - `CategoryAccuracies`: entries for all 4 categories (`note_id`, `find_note`, `scale_id`, `degree_id`) with `totalCount`, `correctCount`, and `accuracy` (`0.0` when `totalCount == 0`).
  - `RecentScales` and `RecentSessions`: capped at `maxItems` (`5` default).
  - `QuickResumeTarget`: picks whichever timestamp is strictly newer between `recentScales[0].LastStudiedAt` and `recentSessions[0].EndedAt` (tie-breaks to `"session"` if equal; `nil` when both lists are empty).
- **REQ-009 (Domain Invariants):** Enforce invariants from [domain-model.md](../domain-model.md) §10 (`0 <= CorrectCount <= TotalQuestions`, `EndedAt >= StartedAt`, `DurationSec >= 0`, `MemorizationStage ∈ [1, 5]`, `StrictSpelling` honored, range bounds validated).

#### SQLite Persistence (`internal/infrastructure/sqlite`)
- **REQ-010 (`003_practice.sql` Migration):** Add `internal/infrastructure/sqlite/migrations/003_practice.sql` creating `practice_sessions` and `exercise_attempts` with `CHECK` constraints, `FOREIGN KEY (session_id) REFERENCES practice_sessions(id) ON DELETE CASCADE`, and descending indexes (`idx_practice_sessions_started_at`, `idx_exercise_attempts_session_order`, `idx_practice_sessions_status_ended`). Do **not** modify `001_initial.sql` or `002_study_history.sql`.
- **REQ-011 (`PracticeRepo`):** Implement `PracticeRepo` in `internal/infrastructure/sqlite/practice_repo.go` satisfying both `practiceapp.SessionRepository` and `dashboardapp.PracticeStatsReader`:
  - `CreateSession(ctx, session) error`
  - `GetSession(ctx, id string) (practice.PracticeSession, error)` (maps `sql.ErrNoRows` to `domain.ErrNotFound`)
  - `RecordAttempt(ctx, attempt) error`: inserts `exercise_attempts` row and increments `practice_sessions.total_questions` (+ `correct_count` when `IsCorrect`) **inside a single SQLite transaction** so aggregates stay consistent.
  - `FinalizeSession(ctx, id string, status practice.SessionStatus, endedAt time.Time, durationSec int) (practice.PracticeSession, error)`: updates only rows currently `status = 'in_progress'`; returns `domain.ErrSessionClosed` if already completed/abandoned, or `domain.ErrNotFound` if missing.
  - `ListRecentCompletedSessions(ctx, limit int) ([]practice.PracticeSession, error)`
  - `GetCompletedStats(ctx) (totalDurationSec int, totalQuestions int, totalCorrect int, byCategory map[practice.ExerciseCategory]practice.AttemptTally, err error)`: aggregates **`status = 'completed'` only**.
- **REQ-012 (`HistoryRepo.ListRecentStudies`):** Add `ListRecentStudies(ctx context.Context, limit int) ([]practice.StudyRecord, error)` on `HistoryRepo` reusing existing SQL ordering without breaking `scale.StudyHistoryRepository`.

#### Application Layers (`internal/application/practice`, `internal/application/dashboard`)
- **REQ-013 (`application/practice` Ports & Server-Side Session State):** Define consumer-owned ports (`MusicCatalog`, `SettingsReader`, `SessionRepository`) in `internal/application/practice/ports.go`. Store active in-memory session questions in a `sync.Mutex`-protected map keyed by `sessionID` (supporting deterministic injected clock, ID generator, and `*rand.Rand` via optional builder methods).
  - Cleanly reject duplicate submission of an already-answered `questionIndex` (`domain.ErrInvalidInput`).
  - Cleanly reject `SubmitExerciseAnswer`, `CompleteSession`, or `AbandonSession` on a closed session (`domain.ErrSessionClosed`).
  - Evict `sessionID` from the active question map on `CompleteSession` and `AbandonSession`.
- **REQ-014 (`application/practice` Use Cases):**
  - `GetPatternView(ctx, query)`: resolves scale/root/tuning/strategy; returns `positionsAvailable: false` + notice when 0 strategies support `(scale, tuning)` (**A5**); otherwise computes `Projection` for the requested `PositionIndex` and `MemorizationStage` (`1..4`, mapping Stage 1→`note`, 2→`degree`, 3→`hidden`, 4→`hidden` with non-root notes filtered out; Stages 3–4 set `SuppressAnswerHints: true`).
  - `GetPositionConnection(ctx, query)`: validates strategy compatibility (returns `positionsAvailable: false` + notice when 0 strategies exist), computes `BuildPositionConnectionView`, returns `Projection` + `SharedLocations`, `PrimaryOnly`, `AdjacentOnly`.
  - `StartPatternSession(ctx, req)`: validates scale, root, strategy compatibility (`ErrIncompatibleStrategy` if incompatible), `positionIndex`, generates Stage 5 `note_id` questions scoped to that position's `FretLocation`s, persists `practice_sessions` (`in_progress`), stores expected answers server-side, returns sanitized prompts + position projection (with `SuppressAnswerHints: true`).
  - `StartFretboardExercise(ctx, req)`: works in **all 4 tunings** (`standard_6`, `drop_d`, `eb_standard`, `dadgad`), applies settings defaults (`defaultDifficulty`, `strictSpelling`, `defaultQuestionCount`) when omitted, validates `(StringRange, FretRange)`, generates randomized questions, persists `practice_sessions` (`in_progress`), returns sanitized prompts + empty/range fretboard metadata.
  - `SubmitExerciseAnswer(ctx, req)`: looks up server-side question (returning `ErrSessionClosed` if finalized, `ErrNotFound` if unknown), calls `EvaluateAnswer`, persists `exercise_attempts` + increments session counters atomically, returns `EvaluationResult` (including expected answer **now** that the user answered) and running score.
  - `CompleteSession(ctx, sessionID)` / `AbandonSession(ctx, sessionID)`: computes `DurationSec = max(0, int(now.Sub(startedAt).Seconds()))`, finalizes row in SQLite, removes from active map, returns finalized `PracticeSession`.
- **REQ-015 (`application/dashboard` Use Cases):** Define consumer-owned ports (`StudyHistoryReader`, `PracticeStatsReader`, `CatalogNamer`) in `internal/application/dashboard/ports.go`. `GetSummary(ctx)` fetches up to `5` recent studies, up to `5` recent completed sessions, and aggregate completed stats, enriching display names (`scaleName`, `teachingSystemName`) from `CatalogNamer` with graceful fallback to the raw ID if a historical ID is unknown.

#### Wails v3 Delivery & Bindings (`internal/delivery/wails`, `main.go`)
- **REQ-016 (`PracticeService` & `DashboardService` RPC Surface):**
  - `PracticeService` (7 bound methods):
    1. `GetPatternView(req PatternViewRequestDTO) (PatternViewDTO, error)`
    2. `GetPositionConnection(req PositionConnectionRequestDTO) (PositionConnectionDTO, error)`
    3. `StartPatternSession(req StartPatternSessionRequestDTO) (ActiveSessionDTO, error)`
    4. `StartFretboardExercise(req StartFretboardExerciseRequestDTO) (ActiveSessionDTO, error)`
    5. `SubmitExerciseAnswer(req SubmitAnswerRequestDTO) (AnswerFeedbackDTO, error)`
    6. `CompleteSession(sessionID string) (SessionSummaryDTO, error)`
    7. `AbandonSession(sessionID string) (SessionSummaryDTO, error)`
  - `DashboardService` (1 bound method):
    1. `GetSummary() (DashboardSummaryDTO, error)`
- **REQ-017 (Error Translation & Registration Order):** Update `translateError(err)` in `internal/delivery/wails/errors.go` to map `domain.ErrSessionClosed` to `"this practice session has already ended"`. Register services in `main.go` with `SettingsService` **first** so reverse shutdown always closes SQLite last: `[settingsService, scaleService, practiceService, dashboardService, systemService]`.
- **REQ-018 (Bindings Regeneration):** Run `wails3 generate bindings -ts -i -clean` whenever service methods or DTOs change.

#### Centralized SVG Fretboard Additive Extensions (`frontend/src/shared/fretboard/`)
- **REQ-019 (Additive Backward-Compatible Props):** Extend `FretboardProps` strictly with optional props so existing Scale Explorer call sites require zero breaking edits:
  - `interactiveGrid?: boolean` — renders clickable, keyboard-focusable (`role="button"`, `tabIndex={0}`, `Enter`/`Space`, coordinate-only `aria-label="String N, Fret M"`) hit targets for every `(string, fret)` inside `activeStringRange` × `activeFretRange` (or full neck if ranges omitted).
  - `activeFretRange?: FretRangeView` — highlights the active drill fret range and dims outside-range frets without hiding the neck.
  - `activeStringRange?: StringRangeView` — highlights active drill strings and dims outside-range strings.
  - `suppressAnswerHints?: boolean` — when `true`, suppresses hover/focus tooltip note names/octaves/degrees and restricts note `aria-label`s to coordinates (plus `"target"` state when applicable) so drills and Stages 3–5 never leak answers.
  - Additive `FretboardNoteState` values: `"target"` (amber/orange pulsing-or-thick dashed ring with `?` glyph when no label), `"correct"` (teal fill + double solid border + `✓` badge/aria cue), `"missed"` (burnt-orange dashed outline + `!` cue), `"incorrect"` (crimson fill/ring + `×` cue). All non-color cues comply with dark-only tokens in `tokens.css`.
  - Optional `connectionRole?: "primary" | "adjacent" | "shared"` on `FretboardNoteView` — renders distinct shapes/borders in Position Connection Mode: `primary` (teal circle), `adjacent` (elevated fill + burnt-orange ring), `shared` (orange/teal diamond or double-ring badge with `"shared"` ARIA tag).
  - Preserve `React.memo` isolation of `FretboardDetectedLayer` (zero extra re-renders of static/notes/interactive-grid layers when only `detectedLocations` changes).

#### Cross-Feature Reuse, Navigation Resume & Feature Modules
- **REQ-020 (Selector Re-Exports & Resume Navigation):**
  - Re-export `ScaleSelector`, `KeySelector`, `TeachingSystemSelector`, `PositionSelector` (and option types) from `frontend/src/features/scale-explorer/index.ts`.
  - Extend `useNavigationStore` with `resumePayload: ResumePayload | null`, `navigateWithResume(moduleId, payload)`, and `consumeResumePayload()` while keeping initial `activeModule === "scale-explorer"`.
  - Extend `useScaleSelectionStore` with `applySelection(target)` so resuming a scale from Dashboard or clicking **"Open in Full Fretboard"** from Pattern Trainer updates scale/root/system/view/position cleanly.
- **REQ-021 (`features/pattern-trainer/`):**
  - Mode switcher: **Learning** | **Memorization** | **Position Connection**.
  - Keeps Scale, Root Key, Teaching System, and Position selectors visible (reused via `@features/scale-explorer`).
  - **Learning:** displays full pattern, root emphasis, note names and degrees toggle.
  - **Memorization:** directly selectable Stage `1..5` segmented buttons (`1 Notes`, `2 Degrees`, `3 Hidden`, `4 Roots Only`, `5 Recall Drill`); Stage 5 launches a graded `note_id` session scoped to the active position using the shared note-name picker and immediate feedback.
  - **Position Connection:** displays two neighboring positions (`PrimaryPosition`, `AdjacentPosition`), Prev/Next pair navigation, clear legend for `Primary` / `Adjacent` / `Shared` notes (with non-color shapes + counts), and **"Open in Full Fretboard"** button preserving scale/key/system.
  - **Alternate-Tuning Fallback (A5):** when `positionsAvailable === false` (e.g., Minor Pentatonic in Drop D / DADGAD), renders an inline notice explaining incompatibility, disables position drills, and shows **"Open in Scale Explorer"**.
- **REQ-022 (`features/fretboard-trainer/`):**
  - Category selector: **Note ID** | **Find the Note** | **Scale ID** | **Scale Degree ID**.
  - Configuration panel hydrated from `useSettingsStore.settings.practice` (`defaultDifficulty`, `strictSpelling`, `defaultQuestionCount`), allowing overrides of `Difficulty`, `StringRange` (`min..max`), `FretRange` (`min..max`), `Strict Spelling`, `Question Count` (`5..50`), and `Scale`/`Root Key` (for `scale_id` and `degree_id`).
  - **Works across all 4 tunings** (`standard_6`, `drop_d`, `eb_standard`, `dadgad`).
  - During active drills:
    - Shows progress indicator (`Question X of N`, running accuracy), prompt card, **Abandon** button, and interactive SVG `<Fretboard />` with `suppressAnswerHints={true}`.
    - **`note_id`:** highlights single target location (`?`), renders shared 12-key/enharmonic note-name picker (including `#`/`b` options when `strictSpelling` is on, or 12 canonical buttons when off).
    - **`find_note` / `scale_id` / `degree_id`:** enables `interactiveGrid={true}` so user clicks/toggles any `(string, fret)` inside `(StringRange, FretRange)`, shows selected count chip, **Clear**, and **Submit Answer**.
    - After submission: locks input, reveals immediate feedback banner (`Correct` / `Incorrect` + `Explanation`), colors board with `correct` / `missed` / `incorrect` states (with `✓` / `!` / `×` non-color cues), and enables **Next Question** / **Finish Session**.
  - Completion summary view: final score, accuracy %, duration, **Repeat Session**, **New Exercise**, and **View Dashboard**.
- **REQ-023 (`features/dashboard/`):**
  - Minimal, scannable layout matching [product-design.md](../product-design.md) §9 (zero heavy charts):
    1. **Quick Resume** card (when `quickResumeTarget` is non-null) displaying target label, timestamp, and one-click **Resume** button.
    2. **3 Compact Stat Cards:** Total Practice Time (formatted e.g. `12m 30s` / `1h 05m`), Overall Accuracy (`%`, `font-mono`, showing `"—"` when 0 attempts), Completed Sessions (`font-mono`).
    3. **Exercise Accuracy by Category:** 4 compact progress bars/rows (`Note ID`, `Find the Note`, `Scale ID`, `Scale Degree ID`) displaying label, fraction (`correct/total`), and `%` (never color-only).
    4. **Recently Studied Scales (max 5):** scale name, root key, teaching system (or `"Full Fretboard"` when `""`), relative/formatted time, and **Resume** button jumping into Scale Explorer.
    5. **Recent Practice Sessions (max 5):** module, category, scale/key (if scoped), score (`correct/total`), duration, and **Practice Again** button jumping into the matching trainer preconfigured.
    6. Explicit `loading`, `error` (crimson banner + **Retry**), and welcoming **empty** states (with quick links to Scale Explorer and Fretboard Trainer).
- **REQ-024 (`MainLayout.tsx` Routing):** Render `<DashboardView />`, `<PatternTrainerView />`, and `<FretboardTrainerView />` for their respective `activeModule` IDs, leaving only `audio-detection` as `PlaceholderModuleView` until Phase 5.

### 3.2 Security & Hygiene Requirements

- **SEC-001 (Parameterized SQL Only):** Every SQL query in `practice_repo.go` and `history_repo.go` uses `?` bind parameters—zero string concatenation or interpolation.
- **SEC-002 (Server-Side Answer Secrecy):** Active exercise DTOs (`ActiveSessionDTO`, `ExerciseQuestionDTO`) MUST **never** contain `expectedAnswer`, target note spelling for `note_id`, or target location sets before `SubmitExerciseAnswer` runs.
- **SEC-003 (Error Hygiene):** `PracticeService` and `DashboardService` pass all errors through `translateError(err)`—never exposing raw SQL, filesystem paths, or driver text.
- **SEC-004 (Input Validation):** Validate session IDs, category enums, stage bounds (`1..5`), question counts (`5..50`), string/fret ranges, and submitted answers on the Go backend regardless of frontend state.
- **SEC-005 (Zero Network Requests):** Phase 4 introduces zero HTTP calls, CDNs, or telemetry.

### 3.3 Constraints

- **CON-001 (`internal/domain` Purity):** `internal/domain/...` imports Go standard library and sibling `internal/domain/...` packages only (zero Wails, SQL, or `malgo`).
- **CON-002 (Pure-Go Build Preserved):** `CGO_ENABLED=0` desktop build (`wails3 task build`) continues to succeed.
- **CON-003 (No `malgo` or New Dependencies):** Zero additions to `go.mod` or `frontend/package.json`; `malgo` stays absent until Phase 5.
- **CON-004 (No Hand-Edited Bindings):** Never manually edit files under `frontend/bindings/`.
- **CON-005 (Strict TypeScript):** Maintain `"strict": true` and `"noUncheckedIndexedAccess": true`.
- **CON-006 (Zero Music Math in React/TS):** React components, hooks, and stores never compute scale membership, expected fret locations, enharmonic spellings, position overlaps, or accuracy math beyond simple display formatting.
- **CON-007 (ESLint Layer Boundaries):** `shared/` never imports `app/`, `stores/`, `features/`, or `bindings/`; feature components never import `@bindings/*`; cross-feature imports go strictly through `@features/<name>`.
- **CON-008 (Dark-Only Design System):** Reuse only existing tokens from `frontend/src/shared/styles/tokens.css`; zero light-mode tokens or theme toggles.
- **CON-009 (`.golangci.yml` v2 Compliance):** All Go code passes `golangci-lint run ./...` cleanly (`0 issues.`).
- **CON-010 (TDD & Go Skills):** Load `samber/cc-skills-golang@golang-how-to` before Go work and follow `.agents/skills/test-driven-development/SKILL.md` for all backend and frontend implementation code.

### 3.4 Guidelines & Patterns

- **GUD-001 (Fretboard Visual Dominance):** Keep trainer prompts, controls, and feedback bars compact so the SVG fretboard dominates the viewport at `1920×1080`, `1600×900`, `1366×768`, and `1024×680`.
- **GUD-002 (Non-Color State Cues):** Combine color with text symbols (`?`, `✓`, `!`, `×`), shapes/rings (diamond for shared overlap, dashed border for missed), and ARIA labels.
- **GUD-003 (Typography Hierarchy):** Use `Inter` for UI controls/prompts and `font-mono` (`IBM Plex Mono`) for numeric stats, fractions, durations, and percentages.
- **GUD-004 (Zero Layout Shifts):** Reserve stable height for feedback banners and prompt cards so answering or clearing notes does not jump the fretboard.
- **GUD-005 (Minimal Dashboard Density):** Keep the Dashboard clean and calm—no nested card stacks or multi-axis charts.
- **GUD-006 (Accessible Keyboard Drills):** Ensure `interactiveGrid` targets, note picker buttons, and mode/stage switches are fully operable with keyboard (`Tab`, `Enter`, `Space`, `Escape`).
- **PAT-001 (Consumer-Owned Ports):** Define small interfaces inside `internal/application/practice` and `internal/application/dashboard`.
- **PAT-002 (Feature API Adapters):** Route `@bindings/*` calls exclusively through `features/*/api/` modules (never inside React components).
- **PAT-003 (Transactional Attempt Writes):** Insert `exercise_attempts` and update `practice_sessions` counters inside one SQLite transaction.
- **PAT-004 (Deterministic Test Injection):** Accept clock, ID generator, and `*rand.Rand` via optional constructors/builders so Go tests have zero flakiness.
- **PAT-005 (Defensive Empty Slices):** Go DTO mappers allocate non-nil slices (`make(..., len)`) and TypeScript mappers null-coalesce (`?? []`) for Wails v3 slice nullability.
- **PAT-006 (Additive Shared Component Evolution):** Extend `shared/fretboard/` with optional props while maintaining identical default behavior for Scale Explorer.

---

## 4. Interfaces & Data Contracts

### 4.1 Target Phase 4 Directory Structure

```text
fretless/
├── main.go                                           # [UPDATED] Wire PracticeRepo, practice.UseCases, dashboard.UseCases, PracticeService, DashboardService
├── internal/
│   ├── domain/
│   │   ├── errors.go                                 # [UPDATED] Add ErrSessionClosed
│   │   ├── music/
│   │   │   ├── fretboard.go                          # [UPDATED] Add FretRange.Validate & StringRange.Validate
│   │   │   └── fretboard_test.go                     # [UPDATED] Range validation tests
│   │   └── practice/                                 # [NEW]
│   │       ├── types.go                              # Enums, configs, session/attempt/summary structs
│   │       ├── generator.go                          # Difficulty presets & question generation
│   │       ├── evaluator.go                          # Answer grading & location diff classification
│   │       ├── connection.go                         # BuildPositionConnectionView
│   │       ├── summary.go                            # ComputeDashboardSummary
│   │       └── practice_test.go                      # Table-driven pure domain tests
│   ├── application/
│   │   ├── practice/                                 # [NEW]
│   │   │   ├── ports.go                              # MusicCatalog, SettingsReader, SessionRepository
│   │   │   ├── usecases.go                           # Pattern view/connection, session lifecycle, answer secrecy
│   │   │   └── usecases_test.go                      # In-memory fake tests (including concurrency/secrecy)
│   │   └── dashboard/                                # [NEW]
│   │       ├── ports.go                              # StudyHistoryReader, PracticeStatsReader, CatalogNamer
│   │       ├── usecases.go                           # GetSummary enrichment & quick-resume
│   │       └── usecases_test.go                      # Empty, completed-only, tie-break, unknown-ID tests
│   ├── infrastructure/
│   │   └── sqlite/
│   │       ├── migrations/
│   │       │   ├── 001_initial.sql                   # [EXISTING] unchanged
│   │       │   ├── 002_study_history.sql             # [EXISTING] unchanged
│   │       │   └── 003_practice.sql                  # [NEW] practice_sessions + exercise_attempts + indexes
│   │       ├── history_repo.go                       # [UPDATED] Add ListRecentStudies
│   │       ├── history_repo_test.go                  # [UPDATED] Test ListRecentStudies
│   │       ├── practice_repo.go                      # [NEW] Implements SessionRepository & PracticeStatsReader
│   │       └── practice_repo_test.go                 # [NEW] Tx consistency, FK cascade, completed-only stats
│   └── delivery/
│       └── wails/
│           ├── errors.go                             # [UPDATED] Map ErrSessionClosed
│           ├── practice_dto.go                       # [NEW] Flat camelCase DTOs + mappers
│           ├── practice_service.go                   # [NEW] 7 RPC methods
│           ├── practice_service_test.go              # [NEW] DTO mapping, answer secrecy, error hygiene
│           ├── dashboard_dto.go                      # [NEW] Dashboard DTOs + mappers
│           ├── dashboard_service.go                  # [NEW] GetSummary RPC
│           └── dashboard_service_test.go             # [NEW] Summary DTO & error hygiene
└── frontend/
    ├── bindings/                                     # [REGENERATED] via `wails3 generate bindings -ts -i -clean`
    └── src/
        ├── app/
        │   ├── MainLayout.tsx                        # [UPDATED] Route dashboard, pattern-trainer, fretboard-trainer
        │   └── App.test.tsx                          # [UPDATED] Verify new routes & quick-resume
        ├── stores/
        │   ├── useNavigationStore.ts                 # [UPDATED] Add resumePayload (keep default "scale-explorer")
        │   ├── useNavigationStore.test.ts            # [UPDATED] Resume payload tests
        │   ├── useScaleSelectionStore.ts             # [UPDATED] Add applySelection
        │   └── useScaleSelectionStore.test.ts        # [UPDATED] applySelection tests
        ├── shared/
        │   └── fretboard/
        │       ├── types.ts                          # [UPDATED] Additive optional props & trainer/connection states
        │       ├── FretboardInteractiveGridLayer.tsx # [NEW] Empty-fret clickable/keyboard grid overlay
        │       ├── FretboardNotesLayer.tsx           # [UPDATED] target/correct/missed/incorrect, connectionRole, suppressAnswerHints
        │       ├── FretboardNeckLayer.tsx            # [UPDATED] Optional activeFretRange/activeStringRange framing
        │       ├── Fretboard.tsx                     # [UPDATED] Compose grid layer & suppress tooltip hints
        │       └── Fretboard.test.tsx                # [UPDATED] Grid clicks, anti-leak, feedback states, memo isolation
        └── features/
            ├── scale-explorer/
            │   └── index.ts                          # [UPDATED] Re-export pure selectors & option types
            ├── pattern-trainer/                      # [NEW]
            │   ├── index.ts
            │   ├── api/patternTrainerApi.ts
            │   ├── hooks/usePatternTrainer.ts
            │   ├── components/{PatternTrainerView,MemorizationStageBar,PositionConnectionLegend,NoteRecallPicker}.tsx
            │   └── PatternTrainerView.test.tsx
            ├── fretboard-trainer/                    # [NEW]
            │   ├── index.ts
            │   ├── api/fretboardTrainerApi.ts
            │   ├── hooks/useFretboardTrainer.ts
            │   ├── components/{FretboardTrainerView,ExerciseConfigPanel,ExercisePromptCard,ExerciseFeedbackBanner,SessionSummaryCard,NoteAnswerPicker}.tsx
            │   └── FretboardTrainerView.test.tsx
            └── dashboard/                            # [NEW]
                ├── index.ts
                ├── api/dashboardApi.ts
                ├── hooks/useDashboard.ts
                ├── components/{DashboardView,QuickResumeCard,StatsOverviewRow,CategoryAccuracyList,RecentScalesCard,RecentSessionsCard}.tsx
                └── DashboardView.test.tsx
```

*(Note: `NoteAnswerPicker` may live in `shared/ui/` or be re-exported cleanly from `@features/fretboard-trainer` if reused by Pattern Trainer Stage 5 — prefer placing a pure presentational `NoteAnswerPicker` under `frontend/src/shared/ui/` or exporting via `@features/fretboard-trainer/index.ts` so ESLint cross-feature rules pass cleanly.)*

### 4.2 Go Domain Contracts

#### `internal/domain/errors.go`
```go
// ErrSessionClosed indicates a practice session has already been completed or abandoned.
ErrSessionClosed = errors.New("practice session is already closed")
```

#### `internal/domain/music/fretboard.go`
```go
func (r FretRange) Validate(fretCount int) error
func (r StringRange) Validate(stringCount int) error
```

#### `internal/domain/practice` (`types.go`)
```go
type PracticeModule string     // "pattern_trainer" | "fretboard_trainer"
type ExerciseCategory string   // "note_id" | "find_note" | "scale_id" | "degree_id"
type DifficultyLevel string    // "beginner" | "intermediate" | "advanced"
type PatternTrainerMode string // "learning" | "memorization" | "position_connection"
type MemorizationStage uint8   // 1..5
type SessionStatus string      // "in_progress" | "completed" | "abandoned"

const (
	ModulePatternTrainer   PracticeModule = "pattern_trainer"
	ModuleFretboardTrainer PracticeModule = "fretboard_trainer"

	CategoryNoteID   ExerciseCategory = "note_id"
	CategoryFindNote ExerciseCategory = "find_note"
	CategoryScaleID  ExerciseCategory = "scale_id"
	CategoryDegreeID ExerciseCategory = "degree_id"

	StageAllNoteNames    MemorizationStage = 1
	StageDegreesOnly     MemorizationStage = 2
	StageDegreesHidden   MemorizationStage = 3
	StagePatternOnly     MemorizationStage = 4
	StageManualRecall    MemorizationStage = 5

	StatusInProgress SessionStatus = "in_progress"
	StatusCompleted  SessionStatus = "completed"
	StatusAbandoned  SessionStatus = "abandoned"
)

type AttemptTally struct {
	TotalCount   int
	CorrectCount int
}

type CategoryAccuracy struct {
	Category     ExerciseCategory
	TotalCount   int
	CorrectCount int
	Accuracy     float64 // 0.0 when TotalCount == 0
}

type QuickResumeKind string // "scale" | "session"

type QuickResumeTarget struct {
	Kind             QuickResumeKind
	Timestamp        time.Time
	ScaleID          string
	RootKey          string
	TeachingSystemID string
	Module           PracticeModule
	Category         ExerciseCategory
	Difficulty       DifficultyLevel
	PositionIndex    int
}
```

### 4.3 SQLite Schema & Repository (`internal/infrastructure/sqlite`)

#### `migrations/003_practice.sql`

```sql
CREATE TABLE IF NOT EXISTS practice_sessions (
    id                 TEXT    PRIMARY KEY,
    module             TEXT    NOT NULL
                       CHECK (module IN ('pattern_trainer', 'fretboard_trainer')),
    category           TEXT    NOT NULL
                       CHECK (category IN ('note_id', 'find_note', 'scale_id', 'degree_id')),
    scale_id           TEXT    NOT NULL DEFAULT '',
    root_key           TEXT    NOT NULL DEFAULT '',
    teaching_system_id TEXT    NOT NULL DEFAULT '',
    position_index     INTEGER NOT NULL DEFAULT 0,
    difficulty         TEXT    NOT NULL
                       CHECK (difficulty IN ('beginner', 'intermediate', 'advanced')),
    status             TEXT    NOT NULL
                       CHECK (status IN ('in_progress', 'completed', 'abandoned')),
    started_at         TEXT    NOT NULL,
    ended_at           TEXT,
    duration_seconds   INTEGER NOT NULL DEFAULT 0
                       CHECK (duration_seconds >= 0),
    total_questions    INTEGER NOT NULL DEFAULT 0
                       CHECK (total_questions >= 0),
    correct_count      INTEGER NOT NULL DEFAULT 0
                       CHECK (correct_count >= 0 AND correct_count <= total_questions)
);

CREATE INDEX IF NOT EXISTS idx_practice_sessions_status_ended
    ON practice_sessions (status, ended_at DESC);

CREATE INDEX IF NOT EXISTS idx_practice_sessions_started_at
    ON practice_sessions (started_at DESC);

CREATE TABLE IF NOT EXISTS exercise_attempts (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id       TEXT    NOT NULL
                     REFERENCES practice_sessions(id) ON DELETE CASCADE,
    question_index   INTEGER NOT NULL,
    category         TEXT    NOT NULL
                     CHECK (category IN ('note_id', 'find_note', 'scale_id', 'degree_id')),
    prompt_json      TEXT    NOT NULL,
    expected_json    TEXT    NOT NULL,
    submitted_json   TEXT    NOT NULL,
    is_correct       INTEGER NOT NULL
                     CHECK (is_correct IN (0, 1)),
    response_time_ms INTEGER NOT NULL DEFAULT 0
                     CHECK (response_time_ms >= 0),
    answered_at      TEXT    NOT NULL,
    UNIQUE (session_id, question_index)
);

CREATE INDEX IF NOT EXISTS idx_exercise_attempts_session_order
    ON exercise_attempts (session_id, question_index ASC);
```

- All timestamps formatted in UTC RFC3339 fixed-width milliseconds (`"2006-01-02T15:04:05.000Z"`), matching `history_repo.go`.
- `GetCompletedStats` uses `WHERE ps.status = 'completed'` for duration, totals, and per-category `GROUP BY ea.category` counts.
- `RecordAttempt` runs inside a single SQL transaction (`BeginTx`) inserting into `exercise_attempts` and updating `practice_sessions.total_questions` and `correct_count`.

### 4.4 Application Layer Contracts

#### `internal/application/practice/ports.go`
```go
type MusicCatalog interface {
	GetScale(id string) (music.ScaleDefinition, error)
	GetTuning(id string) (music.Tuning, error)
	ListTeachingSystemsForTuning(scaleID string, tuning music.Tuning) ([]music.TeachingSystemAvailability, error)
	GetStrategy(id string) (music.PositionStrategy, error)
	InstantiateScale(scaleID string, root music.SpelledNote) (music.ScaleInstance, error)
}

type SettingsReader interface {
	GetSettings(ctx context.Context) (domainsettings.AppSettings, error)
}

type SessionRepository interface {
	CreateSession(ctx context.Context, session practice.PracticeSession) error
	GetSession(ctx context.Context, id string) (practice.PracticeSession, error)
	RecordAttempt(ctx context.Context, attempt practice.ExerciseAttempt) error
	FinalizeSession(ctx context.Context, id string, status practice.SessionStatus, endedAt time.Time, durationSec int) (practice.PracticeSession, error)
}
```

#### `internal/application/dashboard/ports.go`
```go
type StudyHistoryReader interface {
	ListRecentStudies(ctx context.Context, limit int) ([]practice.StudyRecord, error)
}

type PracticeStatsReader interface {
	ListRecentCompletedSessions(ctx context.Context, limit int) ([]practice.PracticeSession, error)
	GetCompletedStats(ctx context.Context) (totalDurationSec int, totalQuestions int, totalCorrect int, byCategory map[practice.ExerciseCategory]practice.AttemptTally, err error)
}

type CatalogNamer interface {
	GetScale(id string) (music.ScaleDefinition, error)
	GetStrategy(id string) (music.PositionStrategy, error)
}
```

### 4.5 Wails v3 Service & DTO Contracts (`internal/delivery/wails`)

#### `PracticeService` (7 RPC Methods)
1. `GetPatternView(req PatternViewRequestDTO) (PatternViewDTO, error)`
2. `GetPositionConnection(req PositionConnectionRequestDTO) (PositionConnectionDTO, error)`
3. `StartPatternSession(req StartPatternSessionRequestDTO) (ActiveSessionDTO, error)`
4. `StartFretboardExercise(req StartFretboardExerciseRequestDTO) (ActiveSessionDTO, error)`
5. `SubmitExerciseAnswer(req SubmitAnswerRequestDTO) (AnswerFeedbackDTO, error)`
6. `CompleteSession(sessionID string) (SessionSummaryDTO, error)`
7. `AbandonSession(sessionID string) (SessionSummaryDTO, error)`

#### `DashboardService` (1 RPC Method)
1. `GetSummary() (DashboardSummaryDTO, error)`

#### Key DTO Schemas (camelCase JSON tags)

| DTO | Key Fields |
| :--- | :--- |
| **`StringRangeDTO`** | `min` (`int`), `max` (`int`) |
| **`PatternViewRequestDTO`** | `scaleId`, `rootKey`, `teachingSystemId`, `positionIndex`, `stage` (`1..5`) |
| **`PatternViewDTO`** | `positionsAvailable`, `positionsUnavailableReason`, `stage`, `suppressAnswerHints`, `projection` (`FretboardProjectionDTO`) |
| **`PositionConnectionRequestDTO`** | `scaleId`, `rootKey`, `teachingSystemId`, `primaryIndex`, `adjacentIndex` |
| **`PositionConnectionDTO`** | `positionsAvailable`, `positionsUnavailableReason`, `primaryIndex`, `adjacentIndex`, `primaryLabel`, `adjacentLabel`, `sharedLocations`, `primaryOnlyLocations`, `adjacentOnlyLocations`, `projection` (`FretboardProjectionDTO`) |
| **`StartPatternSessionRequestDTO`** | `scaleId`, `rootKey`, `teachingSystemId`, `positionIndex`, `questionCount` (`0` = settings default) |
| **`StartFretboardExerciseRequestDTO`** | `category`, `difficulty` (`""` = settings default), `scaleId`, `rootKey`, `stringRange`, `fretRange`, `strictSpelling` (`*bool` = settings default when nil), `questionCount` (`0` = settings default) |
| **`ExerciseQuestionDTO`** | `index`, `category`, `promptText`, `targetLocation` (`*FretLocationDTO`), `targetPitchLabel` (`string`, for `find_note` only), `targetDegreeLabel` (`string`, for `degree_id` only), `stringRange`, `fretRange` (**zero expected answers**) |
| **`ActiveSessionDTO`** | `sessionId`, `module`, `category`, `difficulty`, `strictSpelling`, `scaleId`, `scaleName`, `rootKey`, `teachingSystemId`, `positionIndex`, `totalQuestions`, `tuningId`, `tuningName`, `strings` (`[]StringSpecDTO`, high→low), `fretCount`, `inlayFrets`, `stringRange`, `fretRange`, `positionLocations` (`[]FretLocationDTO`), `questions` (`[]ExerciseQuestionDTO`) |
| **`SubmitAnswerRequestDTO`** | `sessionId`, `questionIndex`, `spelledNote` (`string`), `locations` (`[]FretLocationDTO`), `responseTimeMs` (`int`) |
| **`AnswerFeedbackDTO`** | `questionIndex`, `isCorrect`, `explanation`, `expectedNote`, `expectedLocations`, `matchedLocations`, `missedLocations`, `incorrectLocations`, `totalAnswered`, `correctCount` |
| **`SessionSummaryDTO`** | `id`, `module`, `category`, `scaleId`, `scaleName`, `rootKey`, `teachingSystemId`, `positionIndex`, `difficulty`, `status`, `startedAt`, `endedAt`, `durationSec`, `totalQuestions`, `correctCount`, `accuracy` |
| **`DashboardRecentScaleDTO`** | `scaleId`, `scaleName`, `rootKey`, `teachingSystemId`, `teachingSystemName`, `lastStudiedAt` |
| **`CategoryAccuracyDTO`** | `category`, `label`, `totalCount`, `correctCount`, `accuracy` |
| **`QuickResumeTargetDTO`** | `kind` (`"scale" \| "session"`), `label`, `subtitle`, `timestamp`, `scaleId`, `rootKey`, `teachingSystemId`, `module`, `category`, `difficulty`, `positionIndex` |
| **`DashboardSummaryDTO`** | `totalPracticeDurationSec`, `totalCompletedSessions`, `totalQuestionsAnswered`, `totalCorrectAnswers`, `overallAccuracy`, `categoryAccuracies` (`[]CategoryAccuracyDTO`), `recentScales` (`[]DashboardRecentScaleDTO`), `recentSessions` (`[]SessionSummaryDTO`), `quickResumeTarget` (`*QuickResumeTargetDTO`) |

#### `main.go` Registration Order

```go
Services: []application.Service{
	application.NewService(settingsService),  // Shutdown last -> closes SQLite
	application.NewService(scaleService),     // Uses SQLite HistoryRepo
	application.NewService(practiceService),  // Uses SQLite PracticeRepo
	application.NewService(dashboardService), // Uses SQLite HistoryRepo + PracticeRepo
	application.NewService(systemService),
},
```

### 4.6 Frontend Contracts

#### Additive `shared/fretboard/types.ts` Updates
```ts
export type FretboardNoteState =
  | "root"
  | "scale"
  | "selected"
  | "detected"
  | "muted"
  | "target"
  | "correct"
  | "missed"
  | "incorrect";

export type FretboardConnectionRole = "primary" | "adjacent" | "shared";

export interface StringRangeView {
  min: number;
  max: number;
}

// Additive optional field on FretboardNoteView:
//   connectionRole?: FretboardConnectionRole;

// Additive optional fields on FretboardProps:
//   interactiveGrid?: boolean;
//   activeFretRange?: FretRangeView;
//   activeStringRange?: StringRangeView;
//   suppressAnswerHints?: boolean;
```

#### `useNavigationStore.ts` Resume Payload
```ts
export type ResumePayload =
  | {
      kind: "scale";
      scaleId: string;
      rootKey: string;
      teachingSystemId?: string;
      viewMode?: "position" | "full";
      positionIndex?: number;
    }
  | {
      kind: "pattern-trainer";
      scaleId: string;
      rootKey: string;
      teachingSystemId?: string;
      positionIndex?: number;
    }
  | {
      kind: "fretboard-trainer";
      category?: "note_id" | "find_note" | "scale_id" | "degree_id";
      difficulty?: "beginner" | "intermediate" | "advanced";
      scaleId?: string;
      rootKey?: string;
    };
```

- `activeModule` initial default stays `"scale-explorer"`.
- `features/scale-explorer/index.ts` exports `ScaleExplorerView`, `ScaleSelector`, `KeySelector`, `TeachingSystemSelector`, `PositionSelector`, and their option types.

---

## 5. Acceptance Criteria

### Domain (`internal/domain`, `internal/domain/music`, `internal/domain/practice`)
- **AC-001**: Given `FretRange{Min: 0, Max: 25}` on a 22-fret neck or `StringRange{Min: 5, Max: 3}` on a 6-string guitar, When calling `Validate`, Then `errors.Is(err, domain.ErrInvalidInput)` is returned.
- **AC-002**: Given `GenerateQuestions` for each of the 4 categories (`note_id`, `find_note`, `scale_id`, `degree_id`) and Stage 5 position-scoped `note_id` with a fixed `*rand.Rand`, When generating `10` questions, Then output is deterministic, every question is inside `(StringRange, FretRange)`, and `find_note` targets have `>= 1` match in range.
- **AC-003**: Given `note_id` with target `Bb3`, When evaluating `A#` with `strictSpelling = false`, Then `IsCorrect == true`; when `strictSpelling = true`, Then `IsCorrect == false` and `Expected` reports `Bb`.
- **AC-004**: Given `find_note` for `G` across frets `0–12` in `standard_6`, When submitting 6 of 7 locations (omitting open `(3,0)`), Then `IsCorrect == false`, `len(MatchedLocations) == 6`, and `MissedLocations` equals `[(3,0)]`.
- **AC-005**: Given `BuildPositionConnectionView` for A Minor Pentatonic Positions `1` and `2`, Then `SharedLocations` contains exactly the 6 overlap coordinates (`(6,8)`, `(5,7)`, `(4,7)`, `(3,7)`, `(2,8)`, `(1,8)`).
- **AC-006**: Given `ComputeDashboardSummary` with zero attempts, Then `OverallAccuracy == 0` and all 4 `CategoryAccuracies` have `Accuracy == 0` (no `NaN`/`Inf`). Given both `recentScales` and `recentSessions`, `QuickResumeTarget` selects the newer timestamp.

### SQLite (`internal/infrastructure/sqlite`)
- **AC-007**: Given a fresh DB in `t.TempDir()`, When `Migrate` runs, Then `schema_migrations` contains `001_initial.sql`, `002_study_history.sql`, and `003_practice.sql`.
- **AC-008**: Given an active session, When `RecordAttempt` records 1 correct and 1 incorrect attempt, Then `practice_sessions` reports `total_questions = 2` and `correct_count = 1` inside the same transaction; deleting the session cascades to `exercise_attempts`.
- **AC-009**: Given 1 `completed` session (100% accuracy, 60s) and 1 `abandoned` session (0% accuracy, 120s), When calling `GetCompletedStats`, Then totals report `duration = 60`, `totalQuestions = completed only`, and `abandoned` is excluded from `ListRecentCompletedSessions`.
- **AC-010**: Given `FinalizeSession` called on an already-`completed` or `abandoned` session, Then `errors.Is(err, domain.ErrSessionClosed)` is returned.

### Application & Wails Delivery (`internal/application/*`, `internal/delivery/wails`)
- **AC-011**: Given `StartFretboardExercise` or `StartPatternSession`, When inspecting the serialized `ActiveSessionDTO`, Then zero expected answers or hidden note spellings are present in any `ExerciseQuestionDTO`.
- **AC-012**: Given `SubmitExerciseAnswer` called twice for the same `questionIndex`, Then the second call returns a sanitized invalid-input error.
- **AC-013**: Given `Drop D` tuning, When calling `PracticeService.GetPatternView` for `minor_pentatonic`, Then it returns `positionsAvailable: false` with an explanatory reason; when calling `PracticeService.StartFretboardExercise` for `note_id` in `Drop D`, Then `(String 6, Fret 7)` evaluates as **`A2`**.
- **AC-014**: Given `wails3 generate bindings -ts -i -clean`, Then TypeScript bindings generate cleanly for `PracticeService` (7 methods), `DashboardService` (1 method), and all DTOs under `frontend/bindings/`.

### Shared SVG Fretboard (`frontend/src/shared/fretboard/`)
- **AC-015**: Given `interactiveGrid={true}` and `activeFretRange={{ min: 0, max: 5 }}`, When clicking an empty fret intersection `(3, 0)` via pointer or `Enter`/`Space`, Then `onNoteClick({ stringNumber: 3, fret: 0 })` fires.
- **AC-016**: Given `suppressAnswerHints={true}` on `<Fretboard />`, When hovering or focusing a note marker, Then no tooltip note name/octave/degree is shown and `aria-label` contains coordinate info only.
- **AC-017**: Given trainer states (`target`, `correct`, `missed`, `incorrect`) and `connectionRole` (`primary`, `adjacent`, `shared`), When rendering, Then each state includes a distinct non-color cue (`?`, `✓`, `!`, `×`, shape/ring) using only dark-only CSS tokens.
- **AC-018**: Given `<Fretboard />` with changing `detectedLocations` only, Then `FretboardDetectedLayer` updates while `FretboardNeckLayer`, `FretboardPositionLayer`, `FretboardNotesLayer`, and `FretboardInteractiveGridLayer` do **not** re-render.

### Trainers, Dashboard & Navigation
- **AC-019**: Given Pattern Trainer in **Memorization Mode**, When selecting Stage `1`→`2`→`3`→`4`→`5` directly (in any order), Then Stage `3` hides labels keeping full box dots, Stage `4` shows root anchors only, and Stage `5` starts a graded position-scoped `note_id` drill with `suppressAnswerHints={true}`.
- **AC-020**: Given Pattern Trainer in **Position Connection Mode** (`Pos 1` ↔ `Pos 2`), Then shared overlap notes render distinctly with count indicators and clicking **"Open in Full Fretboard"** navigates to Scale Explorer preserving scale, root key, and teaching system.
- **AC-021**: Given Pattern Trainer with `positionsAvailable === false` (`Drop D` + `Minor Pentatonic`), Then inline incompatibility notice is shown, drills are disabled, and **"Open in Scale Explorer"** navigates cleanly.
- **AC-022**: Given Fretboard Trainer executing each category (`note_id`, `find_note`, `scale_id`, `degree_id`), Then defaults hydrate from `useSettingsStore.settings.practice`, immediate feedback reveals missed/extra locations (`✓`/`!`/`×`), completion summary shows score/accuracy/duration, **Repeat Session** restarts with identical config, and **Abandon** calls `AbandonSession`.
- **AC-023**: Given Dashboard with empty SQLite tables, Then clean empty states render with `"—"` accuracy and navigation CTAs; given studied scales and completed sessions, Then `QuickResumeCard`, 3 stat cards, 4 category rows, max 5 recent scales, and max 5 recent sessions render with working **Resume** / **Practice Again** navigation.
- **AC-024**: Given app startup, Then `useNavigationStore.activeModule` still defaults to `"scale-explorer"`.
- **AC-025**: Given `MainLayout.tsx`, Then `"dashboard"`, `"pattern-trainer"`, and `"fretboard-trainer"` render their real modules; only `"audio-detection"` remains a placeholder.

### Final Verification Gate
- **AC-026**: Given `internal/domain/...`, Then imports contain Go stdlib and sibling `internal/domain/...` packages only.
- **AC-027**: Given `go.mod` and `frontend/package.json`, Then zero new dependencies and zero `malgo` exist.
- **AC-028**: Given the full automated suite, Then `pnpm --dir frontend typecheck`, `pnpm --dir frontend lint`, `pnpm --dir frontend test`, `pnpm --dir frontend build`, `wails3 generate bindings -ts -i -clean`, `go vet ./...`, `golangci-lint run ./...`, `go test -race ./...`, and `CGO_ENABLED=0 wails3 task build` all exit `0`.

---

## 6. Test Automation Strategy

Following [AGENTS.md](../../AGENTS.md), **strict TDD** applies to every backend package and frontend module in Phase 4.

| Layer | Test Files | Key Cases Covered |
| :--- | :--- | :--- |
| **Domain Music & Practice** | `fretboard_test.go`, `internal/domain/practice/practice_test.go` | Range validation; deterministic `GenerateQuestions` across all 4 categories + Stage 5; `strictSpelling` on/off; `find_note`/`scale_id`/`degree_id` matched/missed/extra sets; `BuildPositionConnectionView` (6 shared notes for Pos 1↔2); `ComputeDashboardSummary` (`0/0` safety, tie-break). |
| **SQLite Integration** | `history_repo_test.go`, `practice_repo_test.go` | Fresh `001`+`002`+`003` migration; transactional attempt + counter updates; `ON DELETE CASCADE`; `completed`-only stats ignoring `abandoned` and `in_progress`; `ErrSessionClosed` guard; `ListRecentStudies` ordering. |
| **Application Use Cases** | `application/practice/usecases_test.go`, `application/dashboard/usecases_test.go` | Server-side answer secrecy; duplicate question rejection; `Drop D` fallback in Pattern Trainer vs full grading in Fretboard Trainer; clock/ID/RNG determinism; `AbandonSession` vs `CompleteSession` map eviction; Dashboard `CatalogNamer` fallback. |
| **Wails Delivery** | `practice_service_test.go`, `dashboard_service_test.go` | All 8 RPC methods, camelCase DTO mapping, non-nil empty slices, zero leaked expected answers, sanitized `ErrSessionClosed` and unexpected errors. |
| **Shared Fretboard** | `shared/fretboard/Fretboard.test.tsx` | `interactiveGrid` empty-fret clicks & keyboard; `suppressAnswerHints` anti-leak tooltip & ARIA; trainer states (`target`, `correct`, `missed`, `incorrect`) & non-color cues; `connectionRole` rendering; `FretboardDetectedLayer` memo isolation. |
| **Stores & Feature UIs** | `use{Navigation,ScaleSelection}Store.test.ts`, `PatternTrainerView.test.tsx`, `FretboardTrainerView.test.tsx`, `DashboardView.test.tsx`, `App.test.tsx` | Default `"scale-explorer"` route; quick-resume payload handoff; Memorization Stages 1–5; Position Connection legend + "Open in Full Fretboard"; Drop D disabled notice; Fretboard Trainer 4-category drill loop + abandon + repeat; Dashboard empty/error/ready views. |

- **Test Data Management:** Zero committed `.db` fixtures; every SQLite test uses `t.TempDir()`.
- **Deterministic Randomness:** Use fixed `rand.New(rand.NewPCG(seed1, seed2))` in all generator and application tests.
- **Boundary Checks:** `pnpm --dir frontend lint` enforces zero `@bindings/*` imports in components, zero deep cross-feature imports, and `shared/` isolation.

---

## 7. Rationale & Context

| Decision | Rationale |
| :--- | :--- |
| **Memorization Stages 3 vs 4 & Stage 5 reuse (A1)** | Gives learners a meaningful progression from hidden-label box recall → root-anchor landmarks → graded recall while avoiding a duplicate grading engine. |
| **`degree_id` as fretboard multi-selection (A2)** | Directly trains locating scale functions across the neck and shares the exact interactive grid and diff feedback UX as `find_note` and `scale_id`. |
| **Unified `QuickResumeTarget` + keep `"scale-explorer"` default (A3)** | Matches the product promise of Scale Explorer as the home screen while letting Dashboard immediately resume whichever activity the learner did last. |
| **Completed-only Dashboard aggregates (A4)** | Prevents mid-drill exits or experimental clicks from polluting long-term accuracy or practice-time statistics. |
| **Drop D Pattern Trainer notice vs Fretboard Trainer support (A5)** | Respects honest `PositionStrategy` compatibility without blocking general fretboard note recognition on alternate tunings. |
| **Server-side answer secrecy (D4)** | Keeps the single source of truth in Go and ensures `SubmitExerciseAnswer` genuinely grades user knowledge with zero client-side answer leaks. |
| **Additive `shared/fretboard/` evolution (D4)** | Preserves the verified Phase 3 Scale Explorer and `FretboardDetectedLayer` memo isolation while avoiding duplicated SVG fretboard code. |
| **Separate `StudyHistoryReader` port (D1)** | Keeps `application/dashboard` decoupled from `application/scale` following Clean Architecture dependency rules. |

---

## 8. Dependencies & External Integrations

- **PLT-001 (Go Runtime):** Go `1.27+` (`windows/amd64`), stdlib `crypto/rand`, `math/rand/v2`, `sync`.
- **PLT-002 (Wails v3 Framework):** `v3.2.0` (`application.Service`, static-analysis TS binding generation).
- **PLT-003 (Frontend Stack):** React `18.x`, TypeScript `5.x` strict mode, Vite `8.x`, Tailwind CSS `4.x`, Zustand `5.x`, Vitest `5.x` + React Testing Library.
- **INF-001 (Local Embedded Database):** Pure-Go SQLite (`modernc.org/sqlite`) with WAL mode and `foreign_keys = ON`.
- **DAT-001 (Embedded Migrations):** Go `embed.FS` auto-loading `003_practice.sql` after `001` and `002`.
- **DAT-002 (Static Music Catalogs):** Immutable Go catalogs in `internal/domain/music`.
- **COM-001 (Local-Only Privacy):** Zero network calls, telemetry, or new Go/npm dependencies.

---

## 9. Examples & Edge Cases

### 9.1 Pattern Trainer — Memorization Stages 1–5 (A Minor Pentatonic, Pos 1)
1. Stage 1: all 12 notes of Pos 1 (`5–8`) display note names (`A, C, D, E, G`).
2. Stage 2: labels switch to degrees (`1, b3, 4, 5, b7`).
3. Stage 3: all 12 dots remain visible with blank labels; `suppressAnswerHints` hides tooltip note names.
4. Stage 4: only the 3 root anchor dots (`(6,5)`, `(4,7)`, `(1,5)`) appear with blank labels; non-root dots are hidden.
5. Stage 5: user starts a graded session (`note_id` scoped to Pos 1's 12 locations). One coordinate lights up as `?` with `suppressAnswerHints: true`; user answers via the note-name picker and receives immediate feedback.

### 9.2 Position Connection Mode (Pos 1 ↔ Pos 2, A Minor Pentatonic)
1. `BuildPositionConnectionView` returns `PrimaryOnly` (6 notes), `AdjacentOnly` (6 notes), and `SharedLocations` (`6` overlap notes: `(6,8) C3`, `(5,7) E3`, `(4,7) A3 [Root]`, `(3,7) D4`, `(2,8) G4`, `(1,8) C5`).
2. Clicking **"Open in Full Fretboard"** navigates to Scale Explorer with `scaleId: "minor_pentatonic"`, `rootKey: "A"`, `teachingSystemId: "pentatonic_5pos"`, `viewMode: "full"`, `positionIndex: 1`.

### 9.3 `find_note` — Missing Open String Edge Case
- Target: `G` on `standard_6`, frets `0–12`.
- Expected (7 locations): `(6,3), (5,10), (4,5), (3,0), (3,12), (2,8), (1,3)`.
- User submits 6 (misses open `(3,0)`): `IsCorrect = false`, `MissedLocations = [(3,0)]`, open `(3,0)` renders with dashed burnt-orange `!` marker.

### 9.4 `note_id` — Strict vs. Non-Strict Enharmonic Spelling
- Target location: `F Major` 4th degree `Bb3` (`String 3, Fret 3`).
- `strictSpelling = false`: submitting `"A#"` → `IsCorrect = true`.
- `strictSpelling = true`: submitting `"A#"` → `IsCorrect = false`, explanation states exact spelling `"Bb"` is required.
- Before submission, hovering/focusing `(3, 3)` shows **no** note name or degree.

### 9.5 `degree_id` — Fretboard Multi-Location Selection
- Prompt: *"Find the b3 of A Minor Pentatonic"* (`StringRange 1–6`, `FretRange 5–8`).
- `b3` = `C` (`PitchClass 0`). Expected set: `[(6,8), (3,5), (1,8)]`.
- Clicking extra wrong note `(4,7)` marks it `incorrect` (`×`), while matching hits mark `correct` (`✓`).

### 9.6 Alternate Tuning (`Drop D`) Split Behavior
- **Pattern Trainer** (`minor_pentatonic` in `drop_d`): `positionsAvailable = false`, displays notice + disabled controls + **"Open in Scale Explorer"**.
- **Fretboard Trainer** (`note_id` in `drop_d`): fully enabled; low string `(6, 7)` evaluates as `A2` (`MIDI 45`, +2 frets vs Standard E).

### 9.7 Abandoned vs. Completed Session & Quick Resume
- User completes a 10-question `find_note` session (`8/10`, `90s`, `completed`) and later starts a `scale_id` session, answers 1 question (`0/1`), and clicks **Abandon** (`abandoned`).
- Dashboard shows `Completed Sessions: 1`, `Total Practice Time: 1m 30s`, `Overall Accuracy: 80%`, and `Recent Sessions` lists only the `completed` `find_note` session.

### 9.8 First-Run Empty Dashboard & Unknown Historical Scale ID
- Fresh database: `DashboardService.GetSummary()` returns `totalPracticeDurationSec: 0`, `overallAccuracy: 0`, 4 `categoryAccuracies` with `totalCount: 0`, empty `recentScales`/`recentSessions`, and `quickResumeTarget: null`.
- If a persisted row references a removed/renamed ID, `CatalogNamer` falls back cleanly to the raw ID without failing `GetSummary()`.

---

## 10. Validation Criteria & Implementation Plan

### 10.1 Ordered Phase 4 Implementation Tasks

```mermaid
flowchart LR
    T1["T1: Domain Errors & Range Helpers"] --> T2["T2: domain/practice Engine"]
    T2 --> T3["T3: 003_practice.sql & Repos"]
    T3 --> T4["T4: application/practice & dashboard"]
    T4 --> T5["T5: Wails Services, DTOs & main.go"]
    T5 --> T6["T6: Regenerate TS Bindings"]
    T6 --> T7["T7: shared/fretboard Additive Extensions"]
    T6 --> T8["T8: Stores & Selector Re-exports"]
    T7 --> T9["T9: Pattern Trainer Feature"]
    T8 --> T9
    T7 --> T10["T10: Fretboard Trainer Feature"]
    T8 --> T10
    T8 --> T11["T11: Dashboard & MainLayout Routing"]
    T9 --> T12["T12: Full Verification Gate"]
    T10 --> T12
    T11 --> T12
```

| Task | Description | Depends On | Key Files | Primary Verification |
| :---: | :--- | :---: | :--- | :--- |
| **T1** | **TDD — Domain error & range validators:** load `golang-how-to` + `test-driven-development`; add `ErrSessionClosed`, `FretRange.Validate`, `StringRange.Validate`. | — | `internal/domain/errors.go`, `internal/domain/music/fretboard*.go` | `go test -race ./internal/domain/...` |
| **T2** | **TDD — `internal/domain/practice`:** types, presets, generator, evaluator, position connection builder, dashboard summary computation. | T1 | `internal/domain/practice/*.go` | `go test -race ./internal/domain/practice/...` |
| **T3** | **TDD — SQLite `003_practice.sql`, `PracticeRepo`, `HistoryRepo.ListRecentStudies`.** | T2 | `internal/infrastructure/sqlite/migrations/003_practice.sql`, `practice_repo*.go`, `history_repo*.go` | `go test -race ./internal/infrastructure/sqlite/...` |
| **T4** | **TDD — `application/practice` & `application/dashboard`:** ports, server-side answer secrecy, session lifecycle, summary enrichment. | T3 | `internal/application/{practice,dashboard}/*.go` | `go test -race ./internal/application/...` |
| **T5** | **TDD — Wails `PracticeService`, `DashboardService`, DTOs, `errors.go`, `main.go` wiring.** | T4 | `internal/delivery/wails/{practice,dashboard}_*.go`, `errors.go`, `main.go` | `go test -race ./internal/delivery/wails/...` |
| **T6** | **Regenerate TypeScript bindings:** run `wails3 generate bindings -ts -i -clean`. | T5 | `frontend/bindings/` | Exit `0`, 7 `PracticeService` + 1 `DashboardService` methods |
| **T7** | **TDD — `shared/fretboard/` additive extensions:** `FretboardInteractiveGridLayer`, range framing, `suppressAnswerHints`, trainer/connection states, memo isolation. | T6 | `frontend/src/shared/fretboard/*` | `pnpm --dir frontend test Fretboard` |
| **T8** | **TDD — Selector re-exports, `useNavigationStore` resume payload, `useScaleSelectionStore.applySelection`.** | T6 | `frontend/src/features/scale-explorer/index.ts`, `frontend/src/stores/*` | `pnpm --dir frontend test stores` |
| **T9** | **TDD — `features/pattern-trainer/`:** Learning, Memorization 1–5 (Stage 5 drill), Position Connection, Drop D notice. | T7, T8 | `frontend/src/features/pattern-trainer/**` | `pnpm --dir frontend test PatternTrainer` |
| **T10** | **TDD — `features/fretboard-trainer/`:** 4 categories, settings defaults, range controls, feedback, summary, repeat/abandon. | T7, T8 | `frontend/src/features/fretboard-trainer/**` | `pnpm --dir frontend test FretboardTrainer` |
| **T11** | **TDD — `features/dashboard/` & `MainLayout.tsx` routing:** minimal Dashboard, empty/error/ready states, Quick Resume. | T8 | `frontend/src/features/dashboard/**`, `frontend/src/app/{MainLayout,App.test}.tsx` | `pnpm --dir frontend test` |
| **T12** | **Full automated & manual desktop verification:** run full check suite, pure-Go build, boundary/dep audit. | T9, T10, T11 | Full repository | All `AC-001..AC-028` verified |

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

1. Launch `wails3 dev` natively on Windows and confirm startup opens **Scale Explorer** on `#111418`.
2. Open **Pattern Trainer**: switch through **Learning**, **Memorization Stages 1–5** (verify Stage 3 blank box, Stage 4 roots only, Stage 5 recall drill with zero tooltip leaks), and **Position Connection** (Pos 1 ↔ Pos 2 showing 6 shared notes, then click **Open in Full Fretboard**).
3. Switch Settings → Tuning to **Drop D**; verify **Pattern Trainer** shows the incompatibility notice + disabled drills + **Open in Scale Explorer**, while **Fretboard Trainer** runs accurately (low string Fret 7 = `A2`).
4. Run all 4 **Fretboard Trainer** categories (`note_id`, `find_note`, `scale_id`, `degree_id`), test `strictSpelling`, verify `✓` / `!` / `×` non-color cues, finish a session, test **Repeat Session**, and abandon a second session.
5. Open **Dashboard**: verify `Quick Resume`, completed-only totals (excluding abandoned), category accuracies, recent scales/sessions, and one-click **Resume** / **Practice Again** navigation.
6. Verify responsive layout across `1920×1080`, `1600×900`, `1366×768`, and `1024×680`, and inspect `%APPDATA%\fretless\fretless.db` to confirm `practice_sessions` and `exercise_attempts` persist accurately across app restarts.

---

## 11. Related Specifications / Further Reading

- [AGENTS.md](../../AGENTS.md)
- [Phase 1 — Initial Development Setup](./phase-1-initial-development.md)
- [Phase 2 — Domain Music Engine, SQLite Persistence & Settings](./phase-2-domain-sqlite-settings.md)
- [Phase 3 — Scale Explorer & Centralized SVG Fretboard](./phase-3-scale-explorer-fretboard.md)
- [Software Architecture Specification](../architecture.md)
- [Domain Model Specification](../domain-model.md)
- [Product Design Specification](../product-design.md)
- [Frontend Design Specification](../front-end-design.md)
- [Audio Processing & Pitch Detection Architecture](../audio-processing.md)
- [Wails v3 Documentation](https://v3.wails.io/)
- [WAI-ARIA Authoring Practices Guide](https://www.w3.org/WAI/ARIA/apg/)
