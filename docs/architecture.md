# Fretless — Software Architecture Specification

> **References:** [Product Design Specification](./product-design.md) · [Frontend Design Specification](./front-end-design.md)  
> **Target Stack:** Wails v3 (`v3.0.0+`) · Go · React + TypeScript (Strict) · Zustand · Tailwind CSS · SQLite (`modernc.org/sqlite`) · Native Audio (`malgo`)

---

## 1. Overview & Architectural Principles

**Fretless** is a desktop-first, local-only, dark-mode-only guitar scale and fretboard learning application. It combines interactive fretboard exploration, structured pattern and note-recognition training, and real-time monophonic single-note audio detection.

The architecture follows **Pragmatic Clean Architecture** across both the Go backend and the React/TypeScript frontend:

1. **Inward Dependency Rule:** Core domain rules (`internal/domain`) have zero dependencies on Wails, SQLite, `malgo`, or UI frameworks. Outer layers (`delivery`, `infrastructure`) depend inward on application ports and domain types.
2. **Single Source of Truth for Music Theory:** All note, interval, scale, tuning, configurable position-system, and fretboard-projection calculations live in `internal/domain/music`. React components are pure presentation layers and never duplicate theory math.
3. **Thin Adapters & Explicit Composition:** Wails v3 services (`internal/delivery/wails`) are thin translation adapters that map DTOs, delegate to application use cases, and translate domain errors. All dependencies are wired explicitly via constructors in `main.go` (no globals, no `init()` wiring).
4. **Strict Module Encapsulation:** Frontend features are isolated under `frontend/src/features/` with explicit `index.ts` public APIs, shared UI/fretboard primitives under `frontend/src/shared/`, and auto-generated IPC contracts isolated from presentational components.
5. **Dark-Only Design System:** Styling implements the dark-only palette and typography defined in [front-end-design.md](./front-end-design.md) with zero light-mode tokens or theme toggles.

### Architecture Decision Summary

| Area | Decision | Rationale | Key Tradeoff |
| :--- | :--- | :--- | :--- |
| **Desktop Framework** | **Wails v3** (`v3.0.0+`) | Explicit `application.New` object model, lifecycle-aware `application.Service`, static-analysis TS bindings + native Go enum generation, typed pub/sub `app.Event`. | Newer toolchain (`wails3` CLI, `Taskfile.yml`, `build/config.yml`) compared to legacy v2. |
| **Music Theory Engine** | **Go backend** (`internal/domain/music`) | Single source of truth shared by Scale Explorer, Trainers, and Audio pitch-to-fretboard mapping; fast pure-Go table-driven tests. | Scale/key/tuning changes query Go asynchronously over sub-ms local IPC rather than running synchronously in JS. |
| **Audio Capture & DSP** | **Go `malgo`** (miniaudio) + **Go YIN/MPM** | Native OS audio I/O (WASAPI, CoreAudio, ALSA/PipeWire/PulseAudio) avoids WebView `getUserMedia` quirks and keeps real-time DSP off the JS main thread. | Requires CGO during compilation and OS-specific microphone permissions (e.g., macOS `Info.plist`). |
| **Local Persistence** | **Single SQLite DB** (`modernc.org/sqlite`, WAL mode) | Pure-Go SQLite (no CGO), ACID transactions for practice sessions/accuracy/settings, single embedded migration pipeline. | Settings are stored in SQLite rather than a human-editable `config.json`. |
| **Frontend Stack** | **React + TS Strict + Zustand + Tailwind CSS** | Predictable selection state across view transitions, 1:1 CSS-variable mapping to dark brand tokens, shallow typed 6-module desktop navigation. | Requires ESLint boundary rules to keep feature modules decoupled as the app grows. |

---

## 2. System Architecture & Communication Model

Fretless runs as a single desktop process hosting a native WebView (React/TypeScript) connected to an in-process Go backend through the Wails v3 bridge.

```mermaid
flowchart TB
    subgraph FE["Frontend (Wails WebView — React + TypeScript)"]
        AppShell["app/ (Layout, Sidebar, Module Router)"]
        Features["features/ (6 Domain Modules)"]
        Stores["stores/ (Zustand: Navigation, ScaleSelection, Settings)"]
        Shared["shared/ (SVG Fretboard, UI Kit, Wails Event Hook)"]
    end

    subgraph Bridge["Wails v3 Bridge"]
        Bindings["Generated TS Bindings (frontend/bindings/) — RPC"]
        Events["Typed Pub/Sub Events (@wailsio/runtime <-> app.Event)"]
    end

    subgraph BE["Go Backend (Composition Root: main.go)"]
        Delivery["internal/delivery/wails/ (5 Wails Services + DTOs)"]
        Application["internal/application/ (Use Cases + Port Interfaces)"]
        Domain["internal/domain/ (music, practice, audio, settings)"]
        Infra["internal/infrastructure/ (sqlite, malgo audio, paths)"]
    end

    AppShell --> Features
    Features --> Stores
    Features --> Shared
    Features --> Bindings
    Stores --> Bindings
    Shared --> Events

    Bindings --> Delivery
    Events <-- "audio:pitch / audio:level / audio:status" --> Delivery

    Delivery --> Application
    Application --> Domain
    Infra --> Application
    Infra --> Domain
```

### IPC Communication Rules

| Channel | Mechanism | Direction | Use Cases |
| :--- | :--- | :--- | :--- |
| **RPC Service Calls** | `wails3 generate bindings -ts` | Frontend → Go → Frontend (Promise) | Fetching scale projections, switching positions/tunings, generating/submitting exercises, reading/updating settings, listing audio devices, fetching dashboard summaries. |
| **Typed Pub/Sub Events** | `application.RegisterEvent[T]` + `app.Event.Emit` / `Events.On` | Go → Frontend (Stream) | Real-time `audio:pitch` detections, `audio:level` meter updates, `audio:status` device/capture state changes, and `settings:updated` broadcasts. |

---

## 3. Repository & Directory Structure

The repository follows the standard Wails v3 `Taskfile.yml` + `build/config.yml` layout combined with Go `internal/` Clean Architecture packages and a feature-based React frontend:

```text
fretless/
├── Taskfile.yml                        # Root Taskfile orchestrating dev, bindings, test, and build
├── go.mod
├── go.sum
├── main.go                             # Composition root: DB, repos, DSP, use cases, Wails app/window
├── build/
│   ├── config.yml                      # Wails v3 app metadata, bundle ID, packaging config
│   ├── Taskfile.yml                    # Shared build tasks
│   ├── appicon.png
│   ├── darwin/                         # Info.plist (NSMicrophoneUsageDescription), macOS assets
│   ├── linux/                          # .desktop entry, AppImage/deb packaging
│   └── windows/                        # Manifests, NSIS installer config
├── docs/
│   ├── architecture.md                 # This specification
│   ├── front-end-design.md
│   └── product-design.md
├── internal/
│   ├── domain/                         # Pure business rules & value types (zero external deps)
│   │   ├── errors.go                   # Sentinel domain errors (ErrNotFound, ErrInvalidInput, etc.)
│   │   ├── music/                      # Notes, intervals, tunings, scales, PositionStrategy, fretboard math
│   │   ├── practice/                   # Pattern & Fretboard Trainer exercise rules, scoring, difficulty
│   │   ├── audio/                      # Pitch, Octave, Frequency, Cents, YIN/MPM DSP math, NoteCandidate
│   │   └── settings/                   # Fretboard, Audio, Practice, Appearance domain value objects
│   ├── application/                    # Use cases & consumer-defined repository/port interfaces
│   │   ├── scale/                      # Scale catalog queries, fretboard projection, study recording
│   │   ├── practice/                   # Exercise session lifecycle, attempt evaluation, progress updates
│   │   ├── audio/                      # Capture lifecycle, threshold gating, multi-fret mapping
│   │   ├── dashboard/                  # Recent scales, recent sessions, duration & accuracy aggregation
│   │   └── settings/                   # Load, validate, and persist settings
│   ├── infrastructure/                 # Concrete adapters implementing application ports
│   │   ├── paths/                      # OS-agnostic config/data path resolution (os.UserConfigDir)
│   │   ├── sqlite/                     # modernc.org/sqlite connection, WAL config, repositories
│   │   │   └── migrations/             # Embedded forward-only .sql files (embed.FS)
│   │   └── audio/                      # malgo capture device enumeration, ring buffer, event emitter
│   └── delivery/
│       └── wails/                      # Wails v3 Services, DTOs, typed event registration, error mapping
│           ├── scale_service.go
│           ├── practice_service.go
│           ├── audio_service.go
│           ├── dashboard_service.go
│           ├── settings_service.go
│           ├── dto.go
│           ├── events.go
│           └── errors.go
└── frontend/
    ├── index.html
    ├── package.json
    ├── tsconfig.json                   # strict: true, path aliases
    ├── vite.config.ts
    ├── bindings/                       # Auto-generated by `wails3 generate bindings -ts` (DO NOT EDIT)
    └── src/
        ├── main.tsx                    # React root mount
        ├── app/                        # App shell, MainLayout, AppSidebar, AppHeader, module switcher
        ├── stores/                     # Cross-feature Zustand stores (navigation, scaleSelection, settings)
        ├── shared/
        │   ├── styles/                 # Tailwind entry + CSS custom properties (dark-only tokens)
        │   ├── ui/                     # Reusable primitives (Button, Select, Tabs, Tooltip, Dialog, Card)
        │   ├── fretboard/              # Centralized SVG Fretboard, FretboardString/Fret/Note, Controls, Viewport
        │   ├── wails/                  # Typed useWailsEvent hook & error-normalization helpers
        │   └── types/                  # Shared UI-only view types
        └── features/                   # 6 isolated product modules
            ├── dashboard/              # api/, components/, hooks/, model/, index.ts
            ├── scale-explorer/         # api/, components/, hooks/, model/, index.ts
            ├── pattern-trainer/        # api/, components/, hooks/, model/, index.ts
            ├── fretboard-trainer/      # api/, components/, hooks/, model/, index.ts
            ├── audio-detection/        # api/, components/, hooks/, model/, index.ts
            └── settings/               # api/, components/, hooks/, model/, index.ts
```

### Mapping from `docs/front-end-design.md` Component Groupings

| Suggested Grouping (`front-end-design.md`) | Location in Clean Architecture | Rationale |
| :--- | :--- | :--- |
| `components/layout/` (`AppSidebar`, `AppHeader`, `MainLayout`) | `frontend/src/app/` | Owns top-level desktop shell and shallow 6-module navigation. |
| `components/fretboard/` (`Fretboard`, `FretboardString`, `FretboardFret`, `FretboardNote`, `FretboardControls`) | `frontend/src/shared/fretboard/` | Centralized reusable SVG instrument shared by Scale Explorer, Pattern Trainer, Fretboard Trainer, and Audio Detection. |
| `components/ui/` (`Button`, `Select`, `Tabs`, `Tooltip`, `Dialog`) | `frontend/src/shared/ui/` | Pure design-system primitives styled with dark-only tokens. |
| `components/scale/` (`ScaleSelector`, `KeySelector`, `ScaleInfo`, `ScaleFormula`, `PositionSelector`) | `frontend/src/features/scale-explorer/components/` (re-exported via `index.ts` if shared) | Keeps scale-domain UI co-located with Scale Explorer hooks/APIs while allowing controlled reuse in Pattern Trainer / Audio Detection. |
| `components/practice/` (`ExerciseCard`, `ExerciseFeedback`, `ProgressIndicator`) | `frontend/src/features/pattern-trainer/` & `fretboard-trainer/` (or `shared/ui/` for generic feedback) | Isolates trainer-specific presentation from global shared primitives. |

---

## 4. Go Backend Clean Architecture & Wails v3 Integration

### Layer Responsibilities & Dependency Rule

- **`internal/domain`**: Pure Go structs, value objects, enums, and domain functions.
  - *Allowed imports:* Go standard library (`errors`, `fmt`, `math`, `slices`, `time`).
  - *Forbidden:* `database/sql`, `modernc.org/sqlite`, `malgo`, `github.com/wailsapp/wails/v3`.
  - **Configurable Position Systems (`domain/music`):** Scale definitions (initial 6 scales across Pentatonic, Major & Minor, and Blues, plus all 12 chromatic keys) are immutable Go definitions. Position generation uses a `PositionStrategy` interface/registry (e.g., 5-position pentatonic, CAGED, 3-notes-per-string) keyed by scale and teaching system—never hardcoding 5 positions across all scales.
- **`internal/application`**: Orchestrates use cases (e.g., `ProjectFretboard`, `StartExerciseSession`, `SubmitAnswer`, `StartAudioDetection`, `GetDashboardSummary`).
  - Defines small, consumer-owned port interfaces (`ScaleHistoryRepository`, `PracticeRepository`, `SettingsRepository`, `AudioCapturePort`, `EventEmitter`).
  - Propagates `context.Context` for cancellation and DB calls.
- **`internal/infrastructure`**: Implements application ports (`sqlite` repositories, `malgo` audio engine, Wails `EventEmitter` adapter, OS path resolver).
- **`internal/delivery/wails`**: Exposes Go methods to the frontend as Wails v3 services, converts between domain models and JSON-friendly DTOs, and maps domain sentinel errors (`domain.ErrNotFound`, `domain.ErrInvalidInput`, `domain.ErrAudioUnavailable`) to clean user-facing error messages (never leaking raw SQL or driver errors).

### Wails v3 Composition Root & Service Lifecycle

In Wails v3, services are explicit structs wrapped with `application.NewService(...)`. Wails invokes `ServiceStartup(ctx, options)` in registration order and `ServiceShutdown()` in reverse registration order:

```go
// main.go (illustrative composition root)
func main() {
	// 1. Resolve OS data dir and open SQLite (WAL mode) + run embedded migrations
	dbPath := paths.DatabaseFile("fretless")
	db, err := sqlite.Open(dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}

	// 2. Construct infrastructure adapters & domain catalog
	catalog := music.NewDefaultCatalog()
	settingsRepo := sqlite.NewSettingsRepo(db)
	practiceRepo := sqlite.NewPracticeRepo(db)
	historyRepo := sqlite.NewHistoryRepo(db)
	audioEngine := audioinfra.NewMalgoEngine()

	// 3. Construct application use cases
	scaleUC := scaleapp.NewUseCases(catalog, historyRepo, settingsRepo)
	practiceUC := practiceapp.NewUseCases(catalog, practiceRepo, settingsRepo)
	dashboardUC := dashboardapp.NewUseCases(historyRepo, practiceRepo)
	settingsUC := settingsapp.NewUseCases(settingsRepo)

	// 4. Register Wails v3 services (startup order: Settings -> Scale/Practice/Dashboard -> Audio)
	//    Shutdown runs in reverse order: Audio stops capture first, DB closes cleanly last.
	emitter := wailsdelivery.NewEventEmitter()
	audioUC := audioapp.NewUseCases(catalog, audioEngine, emitter, settingsRepo)

	app := application.New(application.Options{
		Name:        "Fretless",
		Description: "Guitar scale and fretboard learning desktop application",
		Services: []application.Service{
			application.NewService(wailsdelivery.NewSettingsService(settingsUC, db)),
			application.NewService(wailsdelivery.NewScaleService(scaleUC)),
			application.NewService(wailsdelivery.NewPracticeService(practiceUC)),
			application.NewService(wailsdelivery.NewDashboardService(dashboardUC)),
			application.NewService(wailsdelivery.NewAudioService(audioUC)),
		},
	})

	wailsdelivery.RegisterEvents()

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Fretless",
		Width:            1600,
		Height:           900,
		MinWidth:         1024,
		MinHeight:        680,
		BackgroundColour: application.NewRGB(17, 20, 24), // #111418 dark background
	})

	if err := app.Run(); err != nil {
		log.Fatalf("run app: %v", err)
	}
}
```

#### Visibility & Binding Directives
- Keep helper methods unexported (`camelCase`) so `wails3 generate bindings -ts` only binds intentional `PascalCase` service methods.
- Use `//wails:internal` or `//wails:ignore` on exported Go methods/types that must be callable within Go but excluded from the generated TypeScript SDK.

### Wails v3 Services & Events Contract Catalog

| Service (`internal/delivery/wails`) | Core Bound RPC Methods | Key Auto-Generated Go Enums / Types |
| :--- | :--- | :--- |
| **`ScaleService`** | `ListScales()`, `ListTeachingSystems(scaleID)`, `GetFretboardProjection(req)`, `RecordScaleStudy(scaleID, rootKey)` | `ScaleCategory`, `ViewMode` (`position` \| `full`), `LabelMode` (`note` \| `degree` \| `hidden`), `NoteState` |
| **`PracticeService`** | `StartPatternSession(req)`, `StartFretboardExercise(req)`, `SubmitExerciseAnswer(sessionID, answer)`, `CompleteSession(sessionID)` | `ExerciseCategory` (`note_id`, `find_note`, `scale_id`, `degree_id`), `DifficultyLevel` |
| **`AudioService`** | `ListInputDevices()`, `StartDetection(req)`, `StopDetection()`, `UpdateDetectionContext(scaleID, rootKey, stringRange)` | `AudioStatus` (`idle`, `listening`, `error`), `PitchDetection` |
| **`DashboardService`** | `GetSummary()` | `DashboardSummary`, `RecentScaleItem`, `RecentSessionItem` |
| **`SettingsService`** | `GetSettings()`, `UpdateSettings(req)`, `ListTunings()` | `AppSettings`, `FretboardSettings`, `AudioSettings`, `PracticeSettings` |

| Event Name | Registered Type (`application.RegisterEvent[T]`) | Trigger & Throttling |
| :--- | :--- | :--- |
| `audio:pitch` | `PitchDetectedEvent` (note, octave, frequencyHz, cents, `[]FretLocation`, inSelectedScale) | Emitted by DSP worker when a stable monophonic pitch crosses the configured threshold; throttled/deduplicated (~20–30 Hz max). |
| `audio:level` | `AudioLevelEvent` (rms, db, clipped) | Emitted at ~20–30 Hz while listening for the input level meter. |
| `audio:status` | `AudioStatusEvent` (status, deviceName, errorMessage) | Emitted on start, stop, or hardware disconnect. |
| `settings:updated` | `AppSettings` | Emitted after `SettingsService.UpdateSettings` succeeds so stores stay synchronized. |

---

## 5. Real-Time Audio Capture & Pitch Detection Pipeline

Audio detection runs natively in Go to guarantee consistent low-latency behavior across Linux, macOS, and Windows without WebView audio discrepancies.

```mermaid
flowchart LR
    Guitar["Guitar / Mic Input"] --> Callback["malgo OS Audio Callback (Non-blocking copy to ring buffer, zero allocs)"]
    Callback --> Worker["Dedicated DSP Worker Goroutine"]
    Worker --> Gate["RMS Level & Threshold Gate"]
    Gate --> YIN["YIN / MPM Pitch Estimator + Parabolic Interpolation"]
    YIN --> Mapper["domain/music: Multi-Position Fretboard Mapper + Scale Check"]
    Mapper --> Emit["Throttled app.Event.Emit (audio:pitch / audio:level)"]
    Emit --> Hook["Frontend useWailsEvent Hook"]
    Hook --> Layer["Isolated SVG Detected-Note Layer"]
```

### Key Audio Design Invariants
1. **Non-Blocking Audio Callback:** The `malgo` callback only copies PCM `float32` samples into a pre-allocated ring/channel buffer and never allocates, locks a DB, or calls Wails APIs.
2. **Pitch-Location Honesty ([product-design.md](./product-design.md) Section 8):** Monophonic single-note detection identifies pitch (frequency → MIDI note + octave + cents), not physical string/fret. `domain/music` computes **all plausible `(string, fret)` locations** within the configured fret count and optional user string-range filter. The UI never claims a unique physical fret.
3. **Lifecycle & Recovery:** `AudioService.ServiceShutdown()` cancels the DSP worker context and closes the `malgo` device cleanly before SQLite closes. Device unplugs emit `audio:status` with an error state and transition safely back to `idle`.
4. **CGO & OS Permissions:** `malgo` wraps `miniaudio` via CGO. Build tooling must enable CGO (`CGO_ENABLED=1`), and `build/darwin/Info.plist` must include `NSMicrophoneUsageDescription` for macOS microphone access.

---

## 6. Local Persistence Architecture (`modernc.org/sqlite`)

All user state is persisted locally in a single SQLite database using the pure-Go `modernc.org/sqlite` driver (no CGO required for persistence).

- **Storage Location:** Resolved via `os.UserConfigDir()` into an OS-appropriate Fretless directory (e.g., `~/.config/fretless/fretless.db` on Linux, `~/Library/Application Support/fretless/fretless.db` on macOS, `%APPDATA%\fretless\fretless.db` on Windows).
- **Connection Configuration:**
  - DSN pragmas: `journal_mode(WAL)`, `busy_timeout(5000)`, `foreign_keys(1)`.
  - `db.SetMaxOpenConns(1)` to serialize SQLite writes cleanly in a desktop process.
- **Migrations:** Forward-only SQL files embedded via `//go:embed migrations/*.sql` and tracked in a `schema_migrations` table on startup inside `SettingsService.ServiceStartup` (or dedicated DB initializer).

### Core Schema Overview

| Table | Purpose | Consumed By |
| :--- | :--- | :--- |
| `app_settings` | Singleton row storing JSON/typed columns for fretboard (fret count = 22 default, tuning, default label/view mode), audio (device ID, threshold), practice difficulty, and UI scaling. | Settings, Scale Explorer, Audio Detection, Trainers |
| `study_history` | Tracks recently studied `(scale_id, root_key, teaching_system_id, last_studied_at)` with unique constraint for upsert. | Dashboard ("Recently studied scales" + quick resume) |
| `practice_sessions` | Records module (`pattern_trainer` \| `fretboard_trainer`), scale/key/category, started/ended timestamps, duration seconds, total questions, and correct count. | Dashboard (total duration, accuracy, recent sessions) |
| `exercise_attempts` | Individual question/answer records linked to `practice_sessions` (`session_id` FK) for progressive difficulty and accuracy breakdowns. | Trainers, Dashboard |

> **Static Catalogs:** Scale formulas, intervals, and teaching-system position rules are **not** stored in SQLite; they live as deterministic immutable Go definitions in `internal/domain/music` referenced by stable string IDs (e.g., `minor_pentatonic`, `major_scale`).

---

## 7. Frontend Clean Architecture (React + TypeScript + Zustand + Tailwind)

### Module & Dependency Boundaries

Configure TypeScript `tsconfig.json` (`"strict": true`, `"noUncheckedIndexedAccess": true`) and path aliases (`@app/*`, `@shared/*`, `@stores/*`, `@features/*`, `@bindings/*`), enforced by ESLint import-boundary rules:

1. `shared/` **never** imports from `features/`, `stores/`, or `app/`.
2. `features/<name>/` **only** exposes its public API through `features/<name>/index.ts`; cross-feature deep imports are forbidden.
3. React components **never** import `frontend/bindings/*` directly; all IPC calls go through feature `api/` modules or `stores/` actions.
4. React components **never** compute scale notes, intervals, frequencies, or fretboard coordinates; they render backend-projected DTOs.

### State Management Architecture

- **Global Zustand Stores (`frontend/src/stores/`):**
  - `useNavigationStore`: Active module (`dashboard` | `scale-explorer` | `pattern-trainer` | `fretboard-trainer` | `audio-detection` | `settings`) and optional resume payload for Dashboard quick-resume.
  - `useScaleSelectionStore`: Selected `scaleId`, `rootKey`, `teachingSystemId`, `viewMode` (`position` | `full`), `selectedPosition`, `labelMode` (`note` | `degree` | `hidden`), and `showPositionBoundaries` / `emphasizeRoots`. Switching `viewMode` **never** resets `scaleId` or `rootKey`.
  - `useSettingsStore`: Hydrated from `SettingsService.GetSettings()` on app boot and updated via `SettingsService.UpdateSettings()` / `settings:updated` event.
- **Feature-Local Hooks (`features/*/hooks/`):** Manage transient workflows (active exercise state, audio detection stream) with explicit `idle | loading | ready | error` states and empty/disabled fallbacks.
- **Wails Event Subscription (`shared/wails/useWailsEvent.ts`):** Wraps `Events.On` from `@wailsio/runtime` in `useEffect` and always returns the `unsubscribe` cleanup function to prevent listener leaks.

### Centralized SVG Fretboard (`shared/fretboard/`)

The SVG fretboard is the single shared visual instrument across Scale Explorer, Pattern Trainer, Fretboard Trainer, and Audio Detection:

- **Pure Projection Rendering:** Accepts a `FretboardProjection` DTO (strings, frets, note markers with `root | scale | selected | detected | muted` states, and optional position boundary ranges).
- **Viewport & Focus Controller:**
  - In **Position View**, automatically animates the horizontal viewport/scroll container to center the selected position's fret range with neighboring context, without cropping strings or note markers.
  - Supports manual zoom in/out, zoom reset, and horizontal scrolling with sticky string labels across `1920x1080`, `1600x900`, `1366x768`, and smaller resizable windows.
- **High-Frequency Render Isolation:** The static neck, frets, inlays, and scale-note layer are memoized separately from the `detected` note overlay so 20–30 Hz audio pitch updates only re-render the detected-note highlight layer without layout shifts or input-to-display lag.

### Styling, Tokens & Accessibility

- **Dark-Only Tokens (`shared/styles/tokens.css`):** Maps the exact palette (`#111418` background, `#191e24` surface, `#222a32` elevated, `#303943` border, `#f3f4f6` / `#a3adb8` / `#78838e` text, `#fb8b24` orange root, `#0f4c5c` deep teal primary, `#e36414` burnt orange, `#5f0f40` dark plum, `#9a031e` crimson) to CSS custom properties consumed by Tailwind.
- **Typography:** `Inter, "Segoe UI", sans-serif` for UI and `IBM Plex Mono` optionally for Hz/MIDI technical readouts.
- **Accessibility:** Never convey state by color alone—combine color with note names, scale degrees, outlines, or labels; provide `aria-label`s and keyboard navigation on fretboard notes and controls.

---

## 8. End-to-End Flow Walkthroughs

### Flow A: Scale Explorer — Switching Position View & Full Fretboard View

```mermaid
sequenceDiagram
    actor User
    participant SE as ScaleExplorer (Feature)
    participant Store as useScaleSelectionStore
    participant Wails as ScaleService (Wails v3)
    participant UC as scale.UseCases
    participant Domain as domain/music

    User->>SE: Select "Minor Pentatonic" + Key "A"
    SE->>Store: setScale("minor_pentatonic", "A")
    Store->>Wails: GetFretboardProjection(scale, key, viewMode, pos)
    Wails->>UC: ProjectFretboard(ctx, req)
    UC->>Domain: Compute notes, degrees, positions
    Domain-->>UC: FretboardProjection
    UC-->>Wails: Projection + record study_history
    Wails-->>Store: FretboardProjectionDTO
    Store-->>SE: Render SVG Fretboard (Full View)

    User->>SE: Select Position 1 (or switch to Position View)
    SE->>Store: setViewMode("position", 1)
    Note over Store: Preserves scaleId="minor_pentatonic" & rootKey="A"
    Store->>Wails: GetFretboardProjection(..., viewMode="position", pos=1)
    Wails-->>Store: Focused Projection + fretRange
    Store-->>SE: Smooth viewport focus to Position 1
```

### Flow B: Practice Trainer → Dashboard Aggregation

1. User starts a **Fretboard Trainer** or **Pattern Trainer** session; `PracticeService.StartFretboardExercise` creates a `practice_sessions` row in SQLite and returns randomized questions from `domain/practice` + `domain/music`.
2. Each submitted answer calls `PracticeService.SubmitExerciseAnswer`, which evaluates correctness in Go, records `exercise_attempts`, and returns immediate feedback + the correct answer on a miss.
3. On completion, `PracticeService.CompleteSession` finalizes duration and accuracy in SQLite; navigating to **Dashboard** calls `DashboardService.GetSummary()` to display updated recent sessions, total duration, accuracy, and quick-resume targets.

### Flow C: Real-Time Audio Detection

1. User opens **Audio Detection**, selects an input device, and optionally activates a scale/key filter.
2. `AudioService.StartDetection` starts the `malgo` stream and DSP worker goroutine.
3. Played single notes pass threshold gating and YIN/MPM pitch estimation; `domain/music` maps the detected MIDI pitch to **all plausible `(string, fret)` locations** and checks scale membership.
4. `app.Event.Emit("audio:pitch", ...)` delivers the payload to `useWailsEvent` in React, updating the readout (note, octave, Hz, scale membership) and the isolated SVG detected-note overlay.

---

## 9. Testing Strategy, Tooling & Architectural Guardrails

### Backend (Go)
- **Domain Unit Tests (`internal/domain/...`):** Pure table-driven tests covering all 6 initial scales × 12 chromatic keys, configurable `PositionStrategy` implementations, exercise generation/scoring, and YIN/MPM pitch detection using synthetic sine/harmonic waveforms across E2–E6 (no physical microphone needed).
- **Application Tests (`internal/application/...`):** Unit tests using lightweight in-memory fakes for repository and audio ports.
- **SQLite Integration Tests (`internal/infrastructure/sqlite`):** Run embedded migrations and repository queries against `:memory:` or `t.TempDir()` databases.
- **Verification Commands:** `go test -race ./...` and `golangci-lint run`.

### Frontend (React + TypeScript)
- **Type Safety & Boundaries:** `tsc --noEmit` with strict mode; ESLint rules blocking forbidden cross-layer imports (`shared -> features`, direct `@bindings/*` imports in components).
- **Unit & Component Tests (Vitest + React Testing Library):**
  - Store tests verifying Scale Explorer preserves scale/key across `position` ↔ `full` view switches.
  - Hook tests verifying `useWailsEvent` subscribes and cleans up on unmount.
  - SVG `Fretboard` tests verifying note states (`root`, `scale`, `selected`, `detected`), label modes (`note`, `degree`, `hidden`), and ARIA attributes with mocked `shared/wails/` adapters.

### Build & Taskfile Pipeline
- `wails3 generate bindings -ts -clean` — regenerates TypeScript services, models, and Go enums into `frontend/bindings/`.
- `task test` — runs Go tests (`go test -race ./...`) and frontend tests (`pnpm test`).
- `wails3 dev` / `wails3 build` — runs Vite dev server / production bundle and compiles the native desktop binary (with `CGO_ENABLED=1` for `malgo`).

---

## 10. Clean Code Guardrails & Phased Implementation Roadmap

### Do / Avoid Guardrails

| Do | Avoid |
| :--- | :--- |
| Split backend endpoints into cohesive Wails v3 services (`ScaleService`, `PracticeService`, `AudioService`, `DashboardService`, `SettingsService`). | Creating a single monolithic `App` God struct with unrelated methods. |
| Keep `internal/domain` free of Wails, SQLite, and `malgo` imports. | Importing `database/sql`, `application`, or `malgo` types inside domain models. |
| Regenerate `frontend/bindings/` with `wails3 generate bindings -ts`. | Hand-editing generated binding files or duplicating Go DTO types manually in TS. |
| Keep `malgo` audio callbacks lock-free and allocation-free. | Running DSP math, DB writes, or Wails events directly inside the OS audio callback. |
| Return **all plausible fretboard locations** for a detected pitch. | Claiming or guessing a single physical `(string, fret)` from monophonic pitch alone. |
| Keep music theory math in `internal/domain/music` and render DTOs in `shared/fretboard/`. | Computing intervals, frequencies, or scale degrees inside React components. |
| Use dark-only CSS-variable tokens from [front-end-design.md](./front-end-design.md). | Adding light-mode tokens, theme toggles, or ad-hoc hex colors. |

### Phased Implementation Roadmap

1. **Phase 0 — Wails v3 Scaffold & Tooling:** Initialize Wails v3 React-TS project (`Taskfile.yml`, `build/config.yml`), configure strict `tsconfig.json`, Tailwind dark-only tokens, ESLint boundary rules, and verify `wails3 generate bindings -ts`.
2. **Phase 1 — Domain Music Engine, SQLite & Settings:** Implement `internal/domain/music` (12 keys, 6 initial scales, configurable `PositionStrategy`, fretboard projection), `modernc.org/sqlite` + embedded migrations, and `SettingsService` + `Settings` UI.
3. **Phase 2 — Scale Explorer & Centralized SVG Fretboard:** Implement `ScaleService`, `useScaleSelectionStore`, `shared/fretboard/` SVG component with Position View auto-focus, Full View overlays, zoom/scroll, and label modes.
4. **Phase 3 — Pattern & Fretboard Trainers + Dashboard:** Implement `internal/domain/practice`, `PracticeService`, `DashboardService`, and the Pattern Trainer, Fretboard Trainer, and minimal Dashboard modules.
5. **Phase 4 — Native Audio Detection & DSP:** Implement `internal/domain/audio` (YIN/MPM), `internal/infrastructure/audio` (`malgo` capture + worker goroutine), `AudioService`, typed `audio:*` events, macOS `Info.plist` permission, and the Audio Detection UI.
