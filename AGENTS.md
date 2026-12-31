# AGENTS.md — Fretless

**Fretless** is a desktop-first, local-only, dark-mode-only guitar scale and fretboard learning desktop application.

- **Target Stack:** Wails v3 (`v3.2.0` / `v3.0.0+`) · Go (`1.27+`) · React + TypeScript (Strict) · Zustand · Tailwind CSS · SQLite (`modernc.org/sqlite`) · Native Audio (`malgo`)
- **Repository Status:** Pre-scaffold (Phase 0 starts from [docs/architecture.md](./docs/architecture.md) §10).

## Reference Docs

| Document | Scope |
| :--- | :--- |
| [docs/product-design.md](./docs/product-design.md) | User flows, 6 core modules, UX rules, scope boundaries, acceptance criteria |
| [docs/front-end-design.md](./docs/front-end-design.md) | Dark-only color palette, typography, layout, SVG fretboard visual spec |
| [docs/architecture.md](./docs/architecture.md) | Clean Architecture layers, Wails v3 services/events, SQLite schema, phased roadmap |
| [docs/domain-model.md](./docs/domain-model.md) | Ubiquitous language, core domain types (music, practice, settings, audio), invariants, configurable position systems |
| [docs/audio-processing.md](./docs/audio-processing.md) | Phase 4 native audio capture (malgo), pure-Go YIN pitch detection DSP, temporal stabilization, Wails audio:* IPC contracts |

---

## Development Environment: Native Windows

Development, testing, building, and desktop execution all happen natively on **Windows** (PowerShell):

### 1. Native Windows Workflow
- Run Git, code editing, Go unit/integration tests, `wails3 generate bindings -ts -clean`, frontend tooling (`pnpm`), and the desktop app directly on Windows against native **Win32**, **Microsoft Edge WebView2**, and **WASAPI** audio.

### 2. Live Development
- Run `wails3 dev` directly from Windows PowerShell for hot-reloading with native WebView2 and WASAPI audio.

### 3. Building Binaries
- **Pure-Go / No-CGO builds (Phases 0–3, before `malgo`):** Windows builds do not require CGO by default:
  ```powershell
  wails3 build
  # or via Wails Taskfile:
  wails3 task windows:build
  ```
- **CGO-enabled builds (Phase 4+, once `malgo` / `miniaudio` is linked):** `malgo` wraps C (`miniaudio`) via CGO and requires `CGO_ENABLED=1` with a native Windows GCC/MinGW-w64 toolchain on `PATH` (also required by `go test -race ./...` on Windows).

### 4. Path & Audio Hygiene
- Always resolve persistent storage paths using `os.UserConfigDir()` + `filepath.Join(...)` (resolves to `%APPDATA%\fretless\fretless.db` on Windows). Never hardcode path separators.
- Isolate `malgo` strictly inside `internal/infrastructure/audio/` behind `internal/application/audio` port interfaces so `internal/domain/...`, `internal/application/...`, and `internal/infrastructure/sqlite/...` always compile and pass unit tests without audio hardware.

---

## Architecture & Boundary Rules

Follow the Clean Architecture layout in [docs/architecture.md](./docs/architecture.md) §3:
- Root: `main.go`, `Taskfile.yml`, `build/config.yml`
- Backend: `internal/{domain,application,infrastructure,delivery/wails}`
- Frontend: `frontend/bindings/` (generated) and `frontend/src/{app,stores,shared,features}`

### Go Backend Guardrails
- `internal/domain` must have **zero** imports of Wails, `database/sql`, `modernc.org/sqlite`, or `malgo` (Go standard library only).
- Split IPC into the 5 cohesive Wails v3 services (`ScaleService`, `PracticeService`, `AudioService`, `DashboardService`, `SettingsService`). Never create a monolithic `App` God struct.
- Wire all dependencies explicitly via constructors in `main.go` (no globals, no `init()` wiring). Register services so `ServiceShutdown` stops audio capture before SQLite closes.
- Keep helper methods unexported (`camelCase`) or annotate with `//wails:internal` / `//wails:ignore`. Never hand-edit `frontend/bindings/`.

### Frontend Guardrails
- TypeScript strict mode (`"strict": true`, `"noUncheckedIndexedAccess": true`).
- `shared/` **never** imports from `features/`, `stores/`, or `app/`.
- Cross-feature imports go **only** through `features/<name>/index.ts`.
- React components **never** import `frontend/bindings/*` directly (route all IPC through `features/*/api/` or `stores/`) and **never** compute music theory math.
- Centralize SVG fretboard rendering in `shared/fretboard/` and isolate the high-frequency detected-note overlay from static fretboard layers.
- Always return the `unsubscribe` cleanup from `@wailsio/runtime` `Events.On` in `shared/wails/useWailsEvent.ts`.

---

## Domain, Product & Design Invariants

- **Music Theory:** Single source of truth in `internal/domain/music` (see [docs/domain-model.md](./docs/domain-model.md)). Use configurable `PositionStrategy` keyed by scale and teaching system (never hardcode 5 positions across all scales).
- **Audio Detection:** Monophonic single-note detection only (see [docs/audio-processing.md](./docs/audio-processing.md)). The `malgo` callback must be lock-free, allocation-free, and non-blocking (copy PCM into a pre-allocated ring buffer; run YIN DSP in a dedicated goroutine). Always return and display **all plausible `(string, fret)` locations** — never claim a unique physical fret.
- **Persistence:** Pure-Go `modernc.org/sqlite` in WAL mode (`journal_mode(WAL)`, `busy_timeout(5000)`, `foreign_keys(1)`, `SetMaxOpenConns(1)`) with embedded forward-only SQL migrations (`//go:embed`). Static scale and tuning catalogs stay in Go, not SQLite.
- **Dark-Only Design System:** Strictly follow [docs/front-end-design.md](./docs/front-end-design.md) tokens (`#111418` background, `#191e24` surface, `#222a32` elevated, `#303943` border, `#fb8b24` root orange, `#0f4c5c` deep teal, `#e36414` burnt orange, `#5f0f40` dark plum, `#9a031e` crimson). Zero light-mode tokens or theme toggles. Never convey state by color alone.
- **UX & Scope:** Switching Position View ↔ Full Fretboard View must never reset the selected scale or root key. Keep navigation shallow (6 modules). Respect out-of-scope boundaries in [docs/product-design.md](./docs/product-design.md) §12.

---

## Verification Commands

### Automated Checks (run after changes, once scaffolded)
- `go test -race ./...` (requires `CGO_ENABLED=1` and MinGW-w64/GCC on Windows)
- `wails3 build` (or `wails3 task windows:build` / `go build ./...`)
- `wails3 generate bindings -ts -clean` (whenever exported Wails service methods, DTOs, or enums change)
- `golangci-lint run` (or `go vet ./...`)
- In `frontend/`: `pnpm typecheck` (`tsc --noEmit`), `pnpm lint`, `pnpm test`, `pnpm build`

### Desktop Verification (manual)
- Native WebView2 rendering, `#111418` initial background, responsive window sizes (`1920x1080`, `1600x900`, `1366x768`, min `1024x680`).
- Native WASAPI microphone/guitar device enumeration and live pitch detection.
- SQLite persistence at `%APPDATA%\fretless\fretless.db`.

---

## Test-Driven Development

Follow **Test-Driven Development (TDD)** for all feature implementations and bugfixes—especially across both **backend (Go)** and **frontend (React/TypeScript)** code. Always load and follow the `/test-driven-development` skill (`.agents/skills/test-driven-development/SKILL.md`) before writing implementation code.

## Go Development

Before any Go coding, review, debugging, troubleshooting, or setup task, load the `samber/cc-skills-golang@golang-how-to` skill first — it routes to whichever other Go skills the task needs.
