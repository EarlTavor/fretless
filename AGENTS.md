# AGENTS.md — Fretless

**Fretless** is a desktop-first, local-only, dark-mode-only guitar scale and fretboard learning desktop application.

- **Target Stack:** Wails v3 (`v3.2.0` / `v3.0.0+`) · Go (`1.27+`) · React + TypeScript (Strict) · Zustand · Tailwind CSS · SQLite (`modernc.org/sqlite`) · Native Audio (`malgo`)
- **Repository Status:** Pre-scaffold (Phase 0 starts from [docs/architecture.md](./docs/architecture.md) §10).

## Reference Docs

| Document | Scope |
| :--- | :--- |
| [docs/product-design.md](./docs/product-design.md) | User flows, 6 core modules, UX rules, scope boundaries, acceptance criteria |
| [docs/front-end-design.md](./docs/front-end-design.md) | Dark-only color palette, typography, layout, SVG fretboard visual spec |
| [docs/architecture.md](./docs/architecture.md) | Clean Architecture layers, Wails v3 services/events, SQLite schema, audio DSP pipeline, phased roadmap |

---

## Development Environment: WSL2 → Windows Runtime

Development happens in **WSL2 (Linux)** while the desktop application runs on **Windows**. Follow these rules from the official Wails v3, Microsoft WSL2, and `malgo` documentation:

### 1. Host vs. Target Split & Filesystem Rule
- **WSL2 (Linux ext4 `/home/...`):** Run Git, code editing, Go unit/integration tests, `wails3 generate bindings -ts -clean`, frontend tooling (`pnpm`), and Windows cross-compilation here.
- **Windows Host:** Executes the compiled `.exe` against native **Win32**, **Microsoft Edge WebView2**, and **WASAPI** audio.
- **Filesystem Rule (Microsoft WSL2 Docs):** Keep the repository on the WSL2 Linux filesystem (`/home/...`). **Never** move it to `/mnt/c/...` and avoid running heavy I/O commands (`pnpm install`, `git`, `go test`) from Windows across `\\wsl.localhost\...` due to 9P translation overhead.

### 2. Do Not Run `wails3 dev` Directly Inside WSL2
- `wails3 dev` targets the host OS native webview (`WebView2` on Windows, `GTK4`/`WebKitGTK` on Linux).
- Running `wails3 dev` inside WSL2 targets Linux `GTK`/`WebKitGTK` (which are intentionally not installed) and will **not** test Windows WebView2 or Windows WASAPI audio.
- Do **not** install Linux GTK/WebKitGTK packages in WSL2 unless Linux desktop support is explicitly requested.

### 3. Cross-Compiling Windows Binaries from WSL2
- **Pure-Go / No-CGO builds (Phases 0–3, before `malgo`):** Per official Wails v3 docs, Windows builds do **not** require CGO by default. Cross-compile directly from WSL2:
  ```bash
  wails3 build GOOS=windows
  # or via Wails Taskfile:
  wails3 task windows:build
  ```
- **CGO-enabled Windows builds (Phase 4+, once `malgo` / `miniaudio` is linked):** `malgo` wraps C (`miniaudio`) via CGO and requires `CGO_ENABLED=1`. Use one of these supported paths:
  1. **Wails v3 Docker cross-compilation** (if Docker Desktop with WSL2 integration is available):
     ```bash
     wails3 task setup:docker
     wails3 task windows:build CGO_ENABLED=1
     ```
  2. **MinGW-w64 cross-compiler in WSL2** (`sudo apt install gcc-mingw-w64-x86-64 g++-mingw-w64-x86-64`):
     ```bash
     GOOS=windows GOARCH=amd64 CGO_ENABLED=1 \
     CC=x86_64-w64-mingw32-gcc CXX=x86_64-w64-mingw32-g++ \
     go build -o bin/fretless.exe .
     ```
     *(Ensure frontend assets are built first, or wire these variables into a Taskfile target.)*
  3. **Native Windows build/dev:** Run `wails3 dev` or `wails3 build` from Windows PowerShell with native Windows Go, Node/pnpm, WebView2 Runtime, and MinGW/GCC (for `malgo`).

### 4. Running & Live-Dev on Windows from WSL2
- **WSL Interop (`.exe` execution):** Built Windows binaries can be launched directly from WSL2 (e.g., `./bin/fretless.exe`).
  - **Pitfall (`WSLENV`):** Linux environment variables are **not** passed to Windows `.exe` processes unless listed in `WSLENV`:
    ```bash
    FRONTEND_DEVSERVER_URL=http://localhost:9245 WSLENV=FRONTEND_DEVSERVER_URL ./bin/fretless.exe
    ```
- **Hybrid Dev Loop:** Run the Vite dev server in WSL2 (WSL2 automatically forwards `localhost` ports from Linux to Windows in both NAT and Mirrored modes) and point a dev-mode Windows `.exe` to `FRONTEND_DEVSERVER_URL=http://localhost:9245`, **or** run `wails3 dev` natively in Windows PowerShell when debugging WebView2 windowing or WASAPI audio.
- **Headless Browser Dev (Wails v3 Server Mode):** For fast UI/RPC iteration in a Windows browser without rebuilding `.exe`, Wails v3 supports Server Mode (`wails3 build -tags server` / `wails3 task run:server`), accessible from Windows at `http://localhost:<port>`. Always verify final desktop behavior, window chrome, and audio in the native Windows `.exe`.

### 5. Cross-Platform Path & Audio Hygiene
- Always resolve persistent storage paths using `os.UserConfigDir()` + `filepath.Join(...)` (resolves to `%APPDATA%\fretless\fretless.db` on Windows). Never hardcode Unix paths or `/` separators.
- Isolate `malgo` strictly inside `internal/infrastructure/audio/` behind `internal/application/audio` port interfaces so `internal/domain/...`, `internal/application/...`, and `internal/infrastructure/sqlite/...` always compile and pass `go test -race ./...` in WSL2 without Windows or audio hardware.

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

- **Music Theory:** Single source of truth in `internal/domain/music`. Use configurable `PositionStrategy` keyed by scale and teaching system (never hardcode 5 positions across all scales).
- **Audio Detection:** Monophonic single-note detection only. The `malgo` callback must be lock-free, allocation-free, and non-blocking (copy PCM into a pre-allocated ring buffer; run YIN/MPM DSP in a dedicated goroutine). Always return and display **all plausible `(string, fret)` locations** — never claim a unique physical fret.
- **Persistence:** Pure-Go `modernc.org/sqlite` in WAL mode (`journal_mode(WAL)`, `busy_timeout(5000)`, `foreign_keys(1)`, `SetMaxOpenConns(1)`) with embedded forward-only SQL migrations (`//go:embed`). Static scale and tuning catalogs stay in Go, not SQLite.
- **Dark-Only Design System:** Strictly follow [docs/front-end-design.md](./docs/front-end-design.md) tokens (`#111418` background, `#191e24` surface, `#222a32` elevated, `#303943` border, `#fb8b24` root orange, `#0f4c5c` deep teal, `#e36414` burnt orange, `#5f0f40` dark plum, `#9a031e` crimson). Zero light-mode tokens or theme toggles. Never convey state by color alone.
- **UX & Scope:** Switching Position View ↔ Full Fretboard View must never reset the selected scale or root key. Keep navigation shallow (6 modules). Respect out-of-scope boundaries in [docs/product-design.md](./docs/product-design.md) §12.

---

## Verification Commands

### In WSL2 (run after changes, once scaffolded)
- `go test -race ./...`
- `GOOS=windows GOARCH=amd64 go build ./...` (or `wails3 build GOOS=windows` / `wails3 task windows:build`; add `CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc CXX=x86_64-w64-mingw32-g++` once `malgo` is introduced)
- `wails3 generate bindings -ts -clean` (whenever exported Wails service methods, DTOs, or enums change)
- `golangci-lint run` (or `go vet ./...`)
- In `frontend/`: `pnpm typecheck` (`tsc --noEmit`), `pnpm lint`, `pnpm test`, `pnpm build`

### On Windows Host (manual / interop verification)
- Native WebView2 rendering, `#111418` initial background, responsive window sizes (`1920x1080`, `1600x900`, `1366x768`, min `1024x680`).
- Native WASAPI microphone/guitar device enumeration and live pitch detection.
- SQLite persistence at `%APPDATA%\fretless\fretless.db`.

---

## Go development

Before any Go coding, review, debugging, troubleshooting, or setup task, load the `samber/cc-skills-golang@golang-how-to` skill first — it routes to whichever other Go skills the task needs.

For feature implementation or bugfixes, follow the `test-driven-development` skill (`.agents/skills/test-driven-development/SKILL.md`).
