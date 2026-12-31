---
title: Phase 1 — Initial Development Setup & Wails v3 Foundation
version: "1.0"
date_created: "2026-12-30"
last_updated: "2026-12-30"
owner: "Fretless Engineering"
tags: [infrastructure, architecture, setup, wails-v3, windows, phase-1]
---

# Introduction

This specification defines the complete, implementation-ready plan for **Phase 1 — Initial Development Setup** of **Fretless**, a desktop-first, local-only, dark-mode-only guitar scale and fretboard learning application. It documents the audited Windows 11 development environment, classifies and pins compatible dependency versions, prescribes safe idempotent installation procedures for missing prerequisites, specifies the initial Wails v3 + React + TypeScript + Vite + Tailwind CSS v4 project scaffold, establishes a minimal Go-to-React IPC verification contract via `SystemService`, defines the development workflow, and sets objective automated and manual verification gates. Following this specification prepares a working, runnable **Fretless** desktop shell ready for subsequent feature phases without prematurely implementing music theory, fretboard rendering, SQLite persistence, or audio detection.

---

## 1. Overview, Purpose & Objectives

### 1.1 Purpose

This document serves as the authoritative technical contract for executing Phase 1 of Fretless on native **Windows 11 (`windows/amd64`)**. It is structured for unambiguous consumption by both human developers and Generative AI coding agents.

### 1.2 Primary Objectives

1. **Verify and prepare the development environment** — Audit the actual host OS, shell, Go, Wails v3, Node.js, package managers, WebView2 runtime, C/C++ compiler toolchain, linters, Git, and audio-readiness baseline.
2. **Install or configure missing development prerequisites** — Follow a detect-first, least-invasive installation workflow using official methods without disturbing already-compatible tools.
3. **Create the initial Wails v3 application foundation** — Scaffold a runnable **Fretless** desktop application adhering to Clean Architecture boundaries, dark-mode-only design tokens, strict TypeScript configuration, ESLint layer-boundary rules, and a working frontend-to-backend IPC round-trip.

### 1.3 Phase Numbering Reconciliation

> **Doc-vs-Phase Drift Notice:** [Software Architecture Specification](../architecture.md) §10 numbers the Wails v3 scaffold as **Phase 0** and reserves **Phase 1** for Domain Music Engine, SQLite, and Settings. **This document (`docs/phases/phase-1-initial-development.md`) corresponds strictly to `docs/architecture.md` §10 "Phase 0 — Wails v3 Scaffold & Tooling".** Domain music theory, SQLite persistence, and Settings implementation are explicitly deferred to the next phase.

### 1.4 Confirmed Architectural Decisions

The following decisions were explicitly resolved prior to finalizing this specification:

| Decision | Choice | Rationale |
| :--- | :--- | :--- |
| **Go module path (`go.mod`)** | `fretless` | Matches existing documentation imports ([domain-model.md](../domain-model.md) `internal/domain/music`, `internal/domain/practice`, `internal/domain/settings`; [audio-processing.md](../audio-processing.md) `internal/application/audio`) and keeps generated `frontend/bindings/fretless/...` paths concise for a non-library desktop binary. |
| **Phase 1 IPC verification service** | Dedicated minimal `SystemService` exposing `GetAppInfo() AppInfoDTO` | Avoids creating a monolithic `App` God struct ([AGENTS.md](../../AGENTS.md)), avoids empty stub files for future domain services (`ScaleService`, `PracticeService`, `AudioService`, `DashboardService`, `SettingsService`), and remains permanently useful for version/runtime diagnostics. |
| **MinGW-w64 / GCC (CGO toolchain)** | Already installed (`gcc` / `g++` `16.2.0`, `x86_64-posix-seh-rev1` at `C:\ProgramData\mingw64\mingw64\bin`) — skip installation | Enables `go test -race ./...` immediately ([AGENTS.md](../../AGENTS.md)) and pre-satisfies CGO prerequisites for Phase 4 `malgo`/`miniaudio`, while keeping Phase 1 desktop builds pure-Go (`CGO_ENABLED=0`). |

### 1.5 Intended Audience & Assumptions

- **Audience:** Solo developer and AI coding agents implementing Phase 1 in PowerShell on native Windows.
- **Assumptions:**
  - Development, building, and testing execute natively on Windows 11 (`windows/amd64`) using Windows PowerShell (`5.1+`) — not WSL.
  - Internet access is available during dependency installation (npm/pnpm registries, Go module proxy, Chocolatey repository).
  - The developer can run an elevated (Administrator) PowerShell session when required for system-level package installation (e.g., `choco install golangci-lint`).

---

## 2. Existing Project Context & Definitions

### 2.1 Repository Baseline State

Verified on branch `task/initial-implementation` (`origin: https://github.com/EarlTavor/fretless.git`):

- **Status:** Pre-scaffold greenfield repository. No `go.mod`, `main.go`, `Taskfile.yml`, `build/`, or `frontend/` directory exists yet.
- **Existing files:** `AGENTS.md`, `README.md` (placeholder single line `# fretless`), `LICENSE`, `skills-lock.json`, `.agents/` (project skills), and `docs/` specifications.
- **Target file:** `docs/phases/phase-1-initial-development.md` (empty file prior to writing this specification).

### 2.2 Reference Documents

| Document | Scope & Authority | Status |
| :--- | :--- | :--- |
| [AGENTS.md](../../AGENTS.md) | Windows workflow, Clean Architecture guardrails, TDD mandate, Go skill routing, verification commands | Available |
| [docs/architecture.md](../architecture.md) | Layer boundaries, Wails v3 services/events, directory layout, phased roadmap | Available |
| [docs/front-end-design.md](../front-end-design.md) | Dark-only palette, typography, 6-module sidebar layout, responsive window sizes | Available |
| [docs/product-design.md](../product-design.md) | Core user flows, 6 modules, UX rules, out-of-scope boundaries | Available |
| [docs/domain-model.md](../domain-model.md) | Ubiquitous language, Go import convention (`fretless/internal/...`), domain boundaries | Available |
| [docs/audio-processing.md](../audio-processing.md) | Future Phase 4 native audio capture (`malgo`), CGO & WASAPI requirements | Available |

### 2.3 Definitions & Acronyms

| Term / Acronym | Exact Definition in This Specification |
| :--- | :--- |
| **Wails v3** | Desktop application framework (`github.com/wailsapp/wails/v3`, CLI binary `wails3`) pairing a Go backend with an OS-native WebView frontend via static-analysis TypeScript bindings and typed pub/sub events. |
| **WebView2** | Microsoft Edge WebView2 Runtime — the Chromium-based native rendering control embedded by Wails v3 on Windows. |
| **WASAPI** | Windows Audio Session API — Windows' native audio capture/render API used by `miniaudio`/`malgo` in shared mode during Phase 4. |
| **CGO** | Go foreign-function interface enabling Go packages to compile and link C code (required on Windows for `go test -race ./...` and for `malgo`/`miniaudio` in Phase 4). |
| **MinGW-w64** | Windows port of GCC providing native 64-bit C/C++ compilers (`gcc`, `g++`) and Windows import libraries without MSVC runtime dependencies. |
| **IPC** | Inter-Process / bridge Communication between the React WebView UI and the in-process Go backend via generated Wails v3 bindings and `@wailsio/runtime` events. |
| **DTO** | Data Transfer Object — flat JSON-serializable Go struct exposed across the Wails v3 boundary (distinct from domain entities). |
| **WAL** | Write-Ahead Logging — SQLite journaling mode specified for future persistence phases (not implemented in Phase 1). |
| **TDD** | Test-Driven Development — write a failing test first, verify it fails for the right reason, implement the minimum passing code, then refactor. |
| **SPSC** | Single-Producer Single-Consumer lock-free ring buffer (future Phase 4 audio constraint; referenced only for architectural context). |
| **Flat Config** | ESLint v9/v10 configuration format (`eslint.config.js` / `eslint.config.ts`) replacing legacy `.eslintrc.*` files. |
| **Taskfile** | YAML build automation file (`Taskfile.yml`) executed natively by the bundled `wails3 task` command. |

---

## 3. Scope, Non-Goals, Requirements & Constraints

### 3.1 Explicitly In Scope

- Auditing and verifying the Windows 11 development environment.
- Installing and configuring missing Phase 1 prerequisites (`pnpm`, `golangci-lint`, optional `gopls`).
- Initializing Wails v3 with the built-in React + TypeScript + Vite template (`-t react`) without overwriting existing repository documentation or Git metadata.
- Configuring Go module `fretless`, `build/config.yml`, `Taskfile.yml`, `vite.config.ts`, strict `tsconfig.json`, Tailwind CSS v4 (dark-only tokens), ESLint v10 flat config with layer-boundary rules, Vitest + React Testing Library, and local font bundling (`Inter`, optional `IBM Plex Mono`).
- Creating the minimal Clean Architecture backend foundation (`main.go`, `internal/delivery/wails/system_service.go`, `dto.go`) and regenerating TypeScript bindings into `frontend/bindings/`.
- Creating the minimal dark-mode-only React shell (`MainLayout`, `AppSidebar` with 6 placeholder nav items, `AppHeader`, `useNavigationStore`, `useSystemStore`, `shared/wails/useWailsEvent.ts`) demonstrating live backend IPC via `SystemService.GetAppInfo()`.
- Updating `README.md` with concise verified development commands.

### 3.2 Explicitly Out of Scope (Non-Goals)

Do **not** implement any of the following in Phase 1:

- Guitar scale calculations, intervals, pitch classes, tunings, or any music theory code.
- Domain entities (`internal/domain/music`, `practice`, `settings`, `audio`) or application use cases (`internal/application/*`).
- SVG fretboard visualization, note markers, zoom/pan viewport, or `shared/fretboard/`.
- Scale Explorer, Pattern Trainer, Fretboard Trainer, Dashboard analytics, or Settings persistence UI logic (only shallow placeholder navigation views in the shell).
- Audio capture, `malgo` dependency, pitch detection (YIN/MPM), or audio device enumeration.
- SQLite (`modernc.org/sqlite`), embedded SQL migrations, or `%APPDATA%\fretless\fretless.db` creation.
- Practice tracking, exercise generation, scoring, or session history.
- User accounts, cloud synchronization, social features, backing tracks, song learning, tab editors, effects processing, or solo generation (aligned with [product-design.md](../product-design.md) §12).
- Empty speculative directories or stub files anticipating future phases.
- Light-mode themes, theme toggles, or light-mode color tokens.

### 3.3 Requirements

- **REQ-001 (Environment Audit):** Every mandatory tool, runtime, compiler, and package manager must be checked for presence and version compatibility before installing anything.
- **REQ-002 (Idempotent Setup):** Compatible pre-existing installations (Go `1.27.5`, Wails CLI `v3.2.0`, Node.js `v26.13.1`, npm `11.20.0`, Git `2.56.1`, WebView2 `159.0.4402.78`, MinGW-w64 GCC `16.2.0`) must **not** be uninstalled or reinstalled.
- **REQ-003 (Frontend Package Manager):** `pnpm` must be installed and used as the sole frontend package manager (`pnpm-lock.yaml` committed; template `package-lock.json` removed if generated).
- **REQ-004 (CGO & Race Detector Readiness):** The installed MinGW-w64 GCC (`gcc` `16.2.0` at `C:\ProgramData\mingw64\mingw64\bin\gcc.exe`) must remain reachable on `PATH` so `go test -race ./...` passes with `CGO_ENABLED=1` and Phase 4 `malgo` builds are unblocked.
- **REQ-005 (Pure-Go Phase 1 Builds):** Phase 1 desktop builds (`wails3 build` / `wails3 task windows:build`) must remain pure-Go (`CGO_ENABLED=0`) without linking `malgo` or any C libraries.
- **REQ-006 (Safe Repo Initialization):** Wails v3 scaffolding must be staged outside or merged selectively so `AGENTS.md`, `docs/`, `LICENSE`, `.agents/`, `skills-lock.json`, and `.git/` remain intact and unmodified (except the planned `README.md` update during implementation).
- **REQ-007 (Go Module Path):** `go.mod` must declare `module fretless` and `go 1.27` (or exact compatible patch directive matching `go1.27.5`).
- **REQ-008 (App Identity & Window Geometry):** Product name and window title must be `"Fretless"`, initial dimensions `1600×900`, minimum dimensions `1024×680`, and initial native background color `#111418` (`application.NewRGB(17, 20, 24)`).
- **REQ-009 (Minimal IPC Service):** Backend must register a cohesive `SystemService` via `application.NewService(...)` exposing `GetAppInfo() AppInfoDTO` and returning app name, version, Go runtime version, OS, architecture, and status (`"ok"`).
- **REQ-010 (Generated Bindings):** TypeScript bindings must be generated via `wails3 generate bindings -ts -clean` into `frontend/bindings/` and never hand-edited.
- **REQ-011 (Dark-Only Design System):** CSS custom properties in `frontend/src/shared/styles/tokens.css` and Tailwind v4 `@theme` must implement the exact palette from [front-end-design.md](../front-end-design.md) §3 with zero light-mode tokens or theme switchers.
- **REQ-012 (Offline-Safe Typography):** Primary font `Inter` (`Inter, "Segoe UI", sans-serif`) and optional technical font `IBM Plex Mono` must be bundled locally (no runtime CDN requests).
- **REQ-013 (Minimal Shell Navigation):** `AppSidebar` must display the **Fretless** brand name and the 6 shallow navigation placeholders (`Dashboard`, `Scale Explorer`, `Pattern Trainer`, `Fretboard Trainer`, `Audio Detection`, `Settings`) with clear active state (not conveyed by color alone) and collapsible behavior on constrained widths.
- **REQ-014 (UI State Feedback & IPC Proof):** The initial view must invoke `SystemService.GetAppInfo()` through `useSystemStore` (never directly from a React component) and render explicit `loading`, `ready` (showing Go backend response fields), and `error` states.
- **REQ-015 (Wails Event Hook Foundation):** `frontend/src/shared/wails/useWailsEvent.ts` must wrap `@wailsio/runtime` `Events.On` in `useEffect` and return its `unsubscribe` cleanup function.

### 3.4 Constraints

- **CON-001 (No Monolithic App Struct):** Do not create an `App` God struct ([AGENTS.md](../../AGENTS.md)).
- **CON-002 (Strict TypeScript):** `tsconfig.json` must enforce `"strict": true` and `"noUncheckedIndexedAccess": true`.
- **CON-003 (Frontend Import Boundaries):**
  - `shared/` must never import from `stores/` or `app/` (or future `features/`).
  - React components must never import `frontend/bindings/*` (`@bindings/*`) directly; route IPC through `stores/` (or future `features/*/api/`).
- **CON-004 (Template Flag Accuracy):** Built-in Wails v3 v3.2.0 CLI uses `-t react` for React + TypeScript + Vite (`-t react-ts` is **invalid**).
- **CON-005 (Tailwind v4 + Vite 8 Floor):** `@tailwindcss/vite` must be `>= 4.2.2` to avoid peer/bundler incompatibility with Vite 8.
- **CON-006 (No Premature Domain Code):** Zero `internal/domain`, `internal/application`, `internal/infrastructure`, `modernc.org/sqlite`, or `github.com/gen2brain/malgo` imports/dependencies in Phase 1.
- **CON-007 (Windows Path Hygiene):** No hardcoded OS path separators in Go code; any future storage paths must use `os.UserConfigDir()` + `filepath.Join(...)`.
- **CON-008 (Minimal Spec-Only Diff):** This task creates/updates only `docs/phases/phase-1-initial-development.md`. Implementation begins only after specification approval.
- **CON-009 (TDD Mandate):** All Phase 1 Go and React/TypeScript implementation tasks must follow the `/test-driven-development` skill ([AGENTS.md](../../AGENTS.md)).
- **CON-010 (Go Skill Routing):** Before writing any Go code during implementation, load `samber/cc-skills-golang@golang-how-to`.

### 3.5 Guidelines & Patterns

- **GUD-001 (Visibility Hygiene):** Keep Go helper methods unexported (`camelCase`) or annotate exported non-IPC helpers with `//wails:internal` or `//wails:ignore`.
- **GUD-002 (Accessibility):** Never convey active navigation, status, or error states by color alone; pair color with text labels, borders, icons, or ARIA attributes (`aria-current="page"`, `aria-label`, visible focus rings).
- **GUD-003 (No Card Nesting / Calm UI):** Keep the initial shell clean and spacious matching the "focused musical instrument" design direction ([front-end-design.md](../front-end-design.md) §1).
- **GUD-004 (Task Runner Reuse):** Use Wails v3's built-in `wails3 task` runner instead of requiring a separate global `task` binary install.
- **GUD-005 (Explicit Composition):** Construct services explicitly in `main.go` with no globals or `init()` wiring.
- **GUD-006 (Consistent Naming):** Use `"Fretless"` consistently in `build/config.yml`, window title, sidebar brand header, and `index.html` `<title>`.
- **PAT-001 (Explicit Service Wrapper):** Wrap every Wails v3 service with `application.NewService(...)` in `main.go`.
- **PAT-002 (CSS-First Tailwind v4):** Configure design tokens in `shared/styles/tokens.css` using CSS custom properties and Tailwind v4 `@theme` — do **not** create a legacy `tailwind.config.js`.
- **PAT-003 (ESLint v10 Flat Config):** Enforce layer boundaries in `frontend/eslint.config.js` using `no-restricted-imports` (or equivalent flat-config rule) without legacy `.eslintrc.*` files.
- **PAT-004 (Store-Mediated IPC):** Encapsulate `SystemService.GetAppInfo()` inside `useSystemStore` with explicit `'idle' | 'loading' | 'ready' | 'error'` state transitions.
- **PAT-005 (Line Endings Hygiene):** Account for Git `core.autocrlf=true` on Windows by ensuring formatting checks (`gofmt`, ESLint) do not fail due to CRLF/LF drift.

### 3.6 Security & Hygiene Requirements

- **SEC-001 (No External Runtime Calls):** Phase 1 frontend and backend must make zero outbound network requests at runtime (no Google Fonts CDN, no telemetry, no remote images).
- **SEC-002 (Least-Privilege Installation):** Request Administrator elevation only for operations that require machine-wide changes (e.g., `choco install`, system `PATH` edits). Never disable Windows Security or Defender globally.
- **SEC-003 (Safe Template Merge):** Never run destructive commands (`rm -rf`, overwriting `.git/` or `docs/`) in the repository root during initialization.
- **SEC-004 (No Secrets or Hardcoded Credentials):** Commit zero local user paths, machine-specific configs, or credentials into `build/config.yml`, `Taskfile.yml`, or source files.

---

## 4. Development Environment Requirements

Development targets **native Windows 11 (`windows/amd64`)** exclusively as the primary platform (see [AGENTS.md](../../AGENTS.md)). Dependencies are classified below into four categories so Phase 1 stays disciplined.

### 4.1 Dependency Classifications

| Category | Definition | Examples |
| :--- | :--- | :--- |
| **Development-Time** | Required on developer machines to scaffold, compile, test, lint, and run `wails3 dev`. | Go `1.27+`, Wails v3 CLI `v3.2.0`, Node.js `20+ LTS`, `pnpm`, Git, MinGW-w64 GCC (for `-race`), `golangci-lint`, `wails3 task` |
| **Runtime** | Required on the Windows machine running the compiled Fretless desktop binary. | Microsoft Edge WebView2 Runtime (Evergreen; pre-installed on Windows 11), Windows Win32 OS APIs |
| **Optional** | Helpful developer quality-of-life or distribution-packaging tools; not required for Phase 1 `wails3 dev`/`build`. | `gopls` (IDE LSP), `dlv` (Go debugger), NSIS (`makensis` for Windows installer packaging), Windows SDK (`SignTool.exe`, `MakeAppx.exe`), PowerShell 7 (`pwsh`) |
| **Future-Phase (Phase 4+ / Cross-Platform)** | Not needed in Phase 1; documented for readiness and future portability. | Windows WASAPI microphone permissions & USB audio interface (Phase 4 `malgo`), macOS Xcode CLT + `Info.plist` `NSMicrophoneUsageDescription`, Linux `libgtk-3-dev` + `libwebkit2gtk-4.1-dev` + `gcc` + PipeWire/PulseAudio/ALSA |

### 4.2 Architectural & Platform Dependencies

- **PLT-001 (Operating System):** Native Windows 10/11 64-bit (`windows/amd64`). Primary development host verified as Windows 11 Home Single Language 26H2 (`Build 26300`).
- **PLT-002 (Go Toolchain):** Go `1.27+` (Wails v3 minimum is `1.26+`; project standard in [AGENTS.md](../../AGENTS.md) is `1.27+`).
- **PLT-003 (Desktop Shell Runtime):** Wails v3 (`v3.2.0`) backed by Microsoft Edge WebView2 Runtime (`Go WebView2Loader` eliminates external `WebView2Loader.dll` bundling requirements).
- **PLT-004 (JavaScript Runtime & Package Manager):** Node.js `20+ LTS` (frontend build tooling) and `pnpm` (deterministic workspace package management).
- **PLT-005 (Native C Compiler for CGO):** MinGW-w64 64-bit GCC toolchain (`gcc` / `g++` `16.2.0`, `x86_64-posix-seh-rev1`) providing `gcc` and `g++` for `go test -race ./...` in Phase 1 and `malgo`/`miniaudio` compilation in Phase 4.
- **INF-001 (Source Control):** Git for Windows (`2.x+`) with repository remote access to GitHub (`origin`).
- **INF-002 (Task Automation):** Built-in `wails3 task` runner consuming root `Taskfile.yml`.
- **EXT-001 (Package Registries — Install-Time Only):** Go module proxy (`proxy.golang.org`), npm registry (`registry.npmjs.org`), and Chocolatey community repository.
- **EXT-002 (USB Audio Input — Phase 4 Only):** Native WASAPI capture endpoints (built-in mic, class-compliant USB audio interfaces, USB guitar multi-FX units such as M-Vave Tank-G). Zero external drivers required for class-compliant UAC1/UAC2 devices.

### 4.3 Cross-Platform Future Notes (Not Installed on This Windows Host)

- **Linux (future support):** Requires `gcc`, `pkg-config`, `libgtk-3-dev`, `libwebkit2gtk-4.1-dev` (for Wails v3 WebView), and standard audio session headers/libc/pthread/dl for `malgo` (PipeWire/PulseAudio/ALSA; no `portaudio19-dev` needed).
- **macOS (future support):** Requires Xcode Command Line Tools (`clang`), Cocoa/WebKit (built into macOS), and `NSMicrophoneUsageDescription` in `build/darwin/Info.plist` for Phase 4 audio capture.

---

## 5. Environment Sanity Check (Audited Baseline)

The following audit was executed directly against the host environment on **2026-12-30** in Windows PowerShell. Every value below is verified command output.

### 5.1 Live Audit Findings

| Check | Status | Verified Output / Evidence |
| :--- | :---: | :--- |
| **OS & Architecture** | Confirmed | `Microsoft Windows NT 10.0.26300.0`; `wails3 doctor`: `Windows 11 Home Single Language`, `26H2 (Build: 26300)`, `windows/amd64` |
| **Shell** | Confirmed | Windows PowerShell `5.1.26100.10248` (`pwsh` not found; `wsl.exe` present at `C:\WINDOWS\system32\wsl.exe`) |
| **Go** | Confirmed | `go version go1.27.5 windows/amd64`; `GOROOT=C:\Program Files\Go`, `GOPATH=C:\Users\ikken\go`, `GOMODCACHE=C:\Users\ikken\go\pkg\mod`, `CGO_ENABLED=0`, `GOOS=windows`, `GOARCH=amd64`, `CC=gcc`, `CXX=g++` |
| **Wails v3 CLI** | Confirmed | `wails3 v3.2.0` at `C:\Users\ikken\go\bin\wails3.exe`; `wails` (v2) not found; `wails3 doctor`: **`SUCCESS No issues found — Your system is ready for Wails development!`** |
| **Wails v3 Templates** | Confirmed | `wails3 init -l -json` lists: `react` (`"React + TypeScript + Vite"`), `react-js`, `svelte`, `svelte-js`, `vanilla`, `vanilla-js`, `vue`, `vue-js`, `ios` (**note:** template name is `react`, **not** `react-ts`) |
| **WebView2 Runtime** | Confirmed | `Microsoft Edge WebView2 Runtime`, version `159.0.4402.78`, `Go WebView2Loader: true` |
| **Node.js & npm** | Confirmed | `node v26.13.1` (`C:\Program Files\nodejs\node.exe`); `npm 11.20.0` (`C:\Program Files\nodejs\npm.ps1`) |
| **`pnpm` / `corepack`** | **Gap (Missing)** | `pnpm: NOT FOUND`; `corepack: NOT FOUND`; `yarn: NOT FOUND`; `bun: NOT FOUND` |
| **C/C++ Compilers (CGO)** | Confirmed | `gcc.exe` & `g++.exe` `16.2.0` (`x86_64-posix-seh-rev1`, Built by MinGW-Builds project) at `C:\ProgramData\mingw64\mingw64\bin` |
| **Go Tooling** | **Gap (Missing)** | `golangci-lint: NOT FOUND`; `gopls: NOT FOUND`; `dlv: NOT FOUND`; standalone `task: NOT FOUND` (covered by built-in `wails3 task`) |
| **Windows Packaging** | Optional (Missing) | `NSIS (makensis)`, `MSIX Packaging Tool`, `MakeAppx.exe`, `SignTool.exe`: `Not Installed` |
| **Package Managers** | Confirmed (Partial) | `choco 2.7.5` installed (`C:\ProgramData\chocolatey\bin`); `scoop: NOT FOUND`; `winget` alias inaccessible inside sandboxed command session |
| **Git & Repo** | Confirmed | `git version 2.56.1.windows.2`; branch `task/initial-implementation`; remote `origin https://github.com/EarlTavor/fretless.git`; `user.name` and `user.email` configured; `core.autocrlf=true` |
| **Editor** | Confirmed | VS Code (`C:\Users\ikken\AppData\Local\Programs\Microsoft VS Code\bin\code.cmd`); `cursor: NOT FOUND` |
| **WASAPI Audio Devices** | **Unknown (Sandbox)** | `Get-CimInstance Win32_SoundDevice` and `Get-PnpDevice -Class AudioEndpoint` returned `Access to a CIM resource was not available to the client` inside the command sandbox — must be verified manually in a native PowerShell window before Phase 4 |
| **Relevant `PATH` Entries** | Confirmed | `C:\Program Files\nodejs\`, `C:\ProgramData\chocolatey\bin`, `C:\ProgramData\mingw64\mingw64\bin`, `C:\Program Files\Go\bin`, `C:\Users\ikken\go\bin` |

### 5.2 Reproducible Native PowerShell Sanity-Check Script

Run this read-only script in a standard Windows PowerShell session after completing Section 7 installations to verify all prerequisites (including WASAPI audio endpoints outside the sandbox):

```powershell
# Fretless Phase 1 — Read-Only Environment Sanity Check
go version
go env GOROOT GOPATH GOMODCACHE CGO_ENABLED GOOS GOARCH CC CXX
wails3 version
wails3 doctor
node --version
npm --version
pnpm --version
git --version
gcc --version | Select-Object -First 2
golangci-lint --version

# Check WebView2 Runtime (machine-wide)
Get-ItemProperty 'HKLM:\SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}' |
  Select-Object name, pv

# Future Phase 4 Readiness: Check WASAPI audio capture endpoints (run outside sandbox)
Get-PnpDevice -Class AudioEndpoint -Status OK | Select-Object FriendlyName, InstanceId
```

---

## 6. Dependency & Version Matrix

All versions below are derived from repository specifications, the verified local environment audit, and official documentation/npm registries consulted on `2026-12-30`.

| Dependency | Classification | Required Version | Local Status | Verification Command | Status Criteria | Installation Action |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **Go** | Dev-time | `1.27+` (Wails v3 min `1.26+`; [AGENTS.md](../../AGENTS.md) `1.27+`) | Installed (`1.27.5`) | `go version` | `go1.27.x` or newer on `windows/amd64` | **No action** (compatible) |
| **Wails v3 CLI** | Dev-time | `v3.2.0` (`v3.0.0+`) | Installed (`v3.2.0`) | `wails3 version` | Outputs `v3.2.0` and `wails3 doctor` succeeds | **No action** (compatible) |
| **Task Runner** | Dev-time | Bundled in `wails3` | Available via `wails3 task` | `wails3 task -version` | Prints task version / help without error | **No action** (use `wails3 task`) |
| **Microsoft Edge WebView2 Runtime** | Runtime | Evergreen current (Win11 built-in) | Installed (`159.0.4402.78`) | `wails3 doctor` | `Go WebView2Loader: true`, version reported | **No action** (compatible) |
| **Node.js** | Dev-time | `20+ LTS` | Installed (`v26.13.1`) | `node --version` | Major version `>= 20` | **No action** (compatible) |
| **npm** | Dev-time | Bundled with Node.js | Installed (`11.20.0`) | `npm --version` | Available (used to bootstrap `pnpm`) | **No action** (compatible) |
| **pnpm** | Dev-time | Latest stable | **Missing** | `pnpm --version` | Prints version cleanly in PowerShell | **Install** (`npm install -g pnpm`) |
| **Git** | Dev-time | `2.x+` | Installed (`2.56.1.windows.2`) | `git --version` | Available with configured user & remote | **No action** (compatible) |
| **MinGW-w64 GCC** | Dev-time (Phase 1 `-race`) & Future (Phase 4 `malgo`) | 64-bit MinGW-w64 GCC (`x86_64`) | Installed (`16.2.0`) | `gcc --version` | Prints GCC banner; `CGO_ENABLED=1 go test -race` works | **No action** (compatible) |
| **`golangci-lint`** | Dev-time | Latest release supporting Go `1.27` | **Missing** | `golangci-lint --version` | Runs without Go version mismatch error | **Install** (see §7.2) |
| **`gopls`** | Optional | Latest compatible with Go `1.27` | Missing | `gopls version` | Prints version (IDE semantic intelligence) | Optional (`go install`) |
| **NSIS (`makensis`)** | Optional (Packaging) | `3.x` | Missing | `makensis /VERSION` | Needed only for installer packaging | Defer until release phase |
| **React / React DOM** | Frontend (npm) | `19.3.x` (e.g., `^19.3.1`) | Installed in Phase 1 | `pnpm list react react-dom` | Matches `^19.3.1` with `@types/react` | Install during scaffold |
| **Vite** | Frontend (npm) | `8.4.x` (e.g., `^8.4.6`) | Installed in Phase 1 | `pnpm list vite` | `^8.4.x` with `@vitejs/plugin-react` | Install during scaffold |
| **`@wailsio/runtime`** | Frontend (npm) | Matching Wails `v3.2.0` | Installed in Phase 1 | `pnpm list @wailsio/runtime` | Provides runtime + `/plugins/vite` | Provided by template |
| **TypeScript** | Frontend (npm) | `7.1.x` (or template-pinned strict TS) | Installed in Phase 1 | `pnpm exec tsc --version` | Strict mode compiles cleanly | Install/verify during scaffold |
| **Tailwind CSS + `@tailwindcss/vite`** | Frontend (npm) | **`>= 4.2.2`** (required for Vite 8) | Installed in Phase 1 | `pnpm list tailwindcss @tailwindcss/vite` | Both `>= 4.2.2`, no `tailwind.config.js` | Install during scaffold |
| **Zustand** | Frontend (npm) | `5.1.x` (e.g., `^5.1.1`) | Installed in Phase 1 | `pnpm list zustand` | `^5.1.x` (React 19 compatible) | Install during scaffold |
| **ESLint** | Frontend (npm) | `10.x` (Flat Config) | Installed in Phase 1 | `pnpm list eslint` | `eslint.config.js` with boundary rules | Install during scaffold |
| **Vitest + React Testing Library** | Frontend (npm) | `vitest 5.1.x` (Vite 8 compatible), `@testing-library/react`, `@testing-library/jest-dom`, `jsdom` | Installed in Phase 1 | `pnpm list vitest` | Runs headless unit/component tests | Install during scaffold |
| **`@fontsource-variable/inter` (and optional `@fontsource/ibm-plex-mono`)** | Frontend (npm) | Latest stable | Installed in Phase 1 | `pnpm list @fontsource-variable/inter` | Fonts bundled locally in `frontend/dist` | Install during scaffold |
| **`modernc.org/sqlite`** | Future (Phase 2) | — | Excluded in Phase 1 | N/A | Must **not** appear in Phase 1 `go.mod` | Defer to SQLite phase |
| **`github.com/gen2brain/malgo`** | Future (Phase 4) | — | Excluded in Phase 1 | N/A | Must **not** appear in Phase 1 `go.mod` | Defer to Audio phase |
| **Linux GTK/WebKit2GTK** | Future Cross-Platform | `libgtk-3-dev`, `libwebkit2gtk-4.1-dev` | N/A (Windows host) | N/A | Only required when building on Linux | Defer to Linux CI/builds |
| **macOS Xcode CLT + Mic Info.plist** | Future Cross-Platform | Current CLT | N/A (Windows host) | N/A | Only required when building on macOS | Defer to macOS CI/builds |

> **Compatibility Check Note (TypeScript 7 + ESLint Ecosystem):** If `typescript-eslint` or a plugin peer dependency does not yet support TypeScript `7.1.x` at implementation time, pin to the exact template-compatible TypeScript version (or verify `pnpm install` reports zero incompatible peer errors) and record the exact locked version in `frontend/pnpm-lock.yaml` without weakening `"strict": true` or `"noUncheckedIndexedAccess": true`.

---

## 7. Installation & Configuration Procedures

Follow this strict **detect-first** decision rule for every tool:
1. Run the verification command from Section 6.
2. If installed and compatible → **skip installation** (do not overwrite or reinstall).
3. If missing or incompatible → apply the matching official procedure below.
4. Re-run the verification command immediately afterward and record any `PATH`/env changes.

### 7.1 Automated Steps (Non-Elevated User Shell)

#### Install `pnpm` (Required)

Official `pnpm` documentation recommends installing via `npm` on Windows to avoid standalone installer issues with Windows Defender:

```powershell
# Skip if `pnpm --version` already succeeds
npm install -g pnpm
pnpm --version
```

*If PowerShell blocks `pnpm.ps1` due to execution policy:* inspect `Get-ExecutionPolicy -List` and, if needed, inform the user before running `Set-ExecutionPolicy -Scope CurrentUser RemoteSigned` (never set `Bypass` machine-wide).

#### Optional: Install `gopls` (IDE Language Server)

```powershell
# Optional developer tool
go install golang.org/x/tools/gopls@latest
gopls version
```

### 7.2 Administrator-Elevated Steps (Required Only for Missing System Packages)

> **Why elevation is required:** Chocolatey (`C:\ProgramData\chocolatey\`) writes outside the user profile directory. Execute only these specific commands in an elevated PowerShell prompt ("Run as Administrator").

#### Install `golangci-lint` (Required for Go Linting)

Ensure a Go `1.27`-compatible release is installed:

```powershell
# Elevated PowerShell (official Windows package manager route)
choco install golangci-lint -y
```

*Non-elevated alternative (if `choco` lags behind Go `1.27` support):* in Git Bash, run the official installer script targeting `$(go env GOPATH)/bin`:

```bash
curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b "$(go env GOPATH)/bin"
```

Verify in a **new** PowerShell window:

```powershell
golangci-lint --version
```

### 7.3 Environment Variables & CGO Discipline

Do **not** permanently set global `CGO_ENABLED=1` during Phase 1–3. Keep Go's global setting at its verified baseline (`CGO_ENABLED=0`) and toggle CGO per command when running the race detector:

| Context | Command / Setting | Reason |
| :--- | :--- | :--- |
| **Phase 1 desktop builds** | Default `CGO_ENABLED=0` (`wails3 build`) | Fast pure-Go builds with zero C DLL dependencies ([AGENTS.md](../../AGENTS.md)). |
| **Go race detector tests** | `$env:CGO_ENABLED="1"; go test -race ./...; Remove-Item Env:CGO_ENABLED` | `-race` requires CGO + MinGW-w64 GCC on Windows. |
| **Phase 4+ builds (future)** | `CGO_ENABLED=1` | Required once `malgo` / `miniaudio` is linked. |

### 7.4 Manual User Actions (Cannot Be Fully Automated)

1. **Refresh Terminal Sessions:** After modifying `PATH` or installing Chocolatey packages, close and reopen PowerShell and VS Code so new processes inherit the updated environment.
2. **Optional Windows Defender Store Exclusion (Performance Only):** Per official `pnpm` guidance, if `pnpm install` is noticeably slow, the user may manually add an exclusion for the pnpm store path printed by `pnpm store path` (elevated PowerShell):
   ```powershell
   Add-MpPreference -ExclusionPath (pnpm store path)
   ```
3. **Future Phase 4 Microphone Privacy Check:** In Windows Settings → *Privacy & security → Microphone*, confirm *"Let desktop apps access your microphone"* is enabled (no action required in Phase 1).
4. **Future Phase 4 Audio Device Verification:** Run `Get-PnpDevice -Class AudioEndpoint -Status OK` in a regular PowerShell session to verify physical mic/USB audio device visibility.

### 7.5 Already-Installed Tools (Explicitly Skip)

Do **not** reinstall or alter:
- Go `1.27.5` (`C:\Program Files\Go`)
- Wails CLI `v3.2.0` (`C:\Users\ikken\go\bin\wails3.exe`)
- Node.js `v26.13.1` & npm `11.20.0` (`C:\Program Files\nodejs\`)
- Microsoft Edge WebView2 Runtime `159.0.4402.78`
- Git `2.56.1.windows.2`
- Chocolatey `2.7.5`
- MinGW-w64 GCC / G++ `16.2.0` (`C:\ProgramData\mingw64\mingw64\bin\`)

---

## 8. Wails Project Initialization

### 8.1 Template Selection & Comparison

| Approach | Command | Trade-Offs | Recommendation |
| :--- | :--- | :--- | :--- |
| **Built-in Wails v3 `react` template (staged)** | `wails3 init -n fretless -t react -mod fretless ...` | Official template from `wails3 v3.2.0`, guaranteed alignment with `build/config.yml`, `Taskfile.yml`, and `@wailsio/runtime/plugins/vite`. Zero third-party supply-chain risk. | **Recommended** |
| Community remote template (`-t https://...`) | `wails3 init -t <github-url>` | May bundle shadcn/light-mode tokens or outdated Wails v3 alpha layouts conflicting with [front-end-design.md](../front-end-design.md) and [architecture.md](../architecture.md). | Rejected |
| Manual hand-written scaffold | Create every file manually | Higher risk of omitting subtle Wails v3.2.0 `Taskfile.yml` or `build/config.yml` fields. | Rejected |

### 8.2 Safe Staging Procedure (Non-Empty Repository)

Because `c:\code-projects\fretless` already contains `.git/`, `AGENTS.md`, `docs/`, `LICENSE`, `README.md`, `.agents/`, and `skills-lock.json`, initialize into a **temporary sibling staging directory** and copy only the scaffold files into the repository:

```powershell
# Run in a temporary directory outside the repo
$stage = Join-Path $env:TEMP "fretless-wails-stage"
wails3 init `
  -d $stage `
  -n fretless `
  -t react `
  -mod fretless `
  -productname "Fretless" `
  -productidentifier "com.fretless.app" `
  -productdescription "Guitar scale and fretboard learning desktop application" `
  -productversion "0.1.0" `
  -useinterfaces `
  -skipgomodtidy
```

Copy into `c:\code-projects\fretless`:
- `go.mod`, `main.go`, `Taskfile.yml`, `build/` (including `build/config.yml`, `build/Taskfile.yml`, `build/appicon.png`, and platform dirs produced by the template), and `frontend/` (config + entry files).
- **Never copy or overwrite:** `.git/`, `AGENTS.md`, `docs/`, `LICENSE`, `.agents/`, `skills-lock.json`.
- Remove template sample services/components (e.g., `greetservice.go` / demo logo assets) immediately and replace with the Phase 1 foundation specified in Sections 9–11.
- Delete `$stage` once files are copied cleanly.

### 8.3 Key Configuration Files

#### `go.mod`

- `module fretless`
- `go 1.27` (matching `go1.27.5`)
- Require only `github.com/wailsapp/wails/v3` (version aligned with `v3.2.0` CLI) and its indirect dependencies via `go mod tidy`.
- Zero `modernc.org/sqlite` or `github.com/gen2brain/malgo` entries in Phase 1.

#### `build/config.yml`

- Product metadata:
  - `name: Fretless`
  - `productName: Fretless`
  - `identifier: com.fretless.app`
  - `version: 0.1.0`
  - `description: Guitar scale and fretboard learning desktop application`
- Keep `dev` and `build` commands aligned with `pnpm` (replacing any template `npm install` / `npm run build` references with `pnpm install` / `pnpm build`).

#### `Taskfile.yml`

Configure tasks executed via `wails3 task <name>`:
- Preserve Wails v3's standard build/dev/package includes (`build/Taskfile.yml`, `windows:build`, etc.), swapping `npm` invocations to `pnpm`.
- Ensure convenient cross-cutting tasks exist:
  - `bindings` — `wails3 generate bindings -ts -clean`
  - `test:go` — runs Go unit tests (and document race-detector invocation with `CGO_ENABLED=1`)
  - `test:fe` — runs `pnpm --dir frontend test`
  - `check` — runs `go vet ./...`, `pnpm --dir frontend typecheck`, `pnpm --dir frontend lint`, `pnpm --dir frontend test`

#### `frontend/` Migration to `pnpm`

1. Delete template-generated `frontend/package-lock.json` (if present).
2. Add/update dependencies via `pnpm` (installing `tailwindcss`, `@tailwindcss/vite`, `zustand`, `@fontsource-variable/inter`, optional `@fontsource/ibm-plex-mono`, `eslint`, `typescript-eslint`, `eslint-plugin-react-hooks`, `vitest`, `@testing-library/react`, `@testing-library/jest-dom`, `jsdom`).
3. Ensure `frontend/package.json` contains scripts:
   - `"dev": "vite"`
   - `"build": "tsc --noEmit && vite build"`
   - `"typecheck": "tsc --noEmit"`
   - `"lint": "eslint ."`
   - `"test": "vitest run"`
   - `"test:watch": "vitest"`
4. Commit `frontend/pnpm-lock.yaml` (never commit `node_modules/` or `frontend/dist/`).

#### `frontend/tsconfig.json`

Required compiler options:
- `"strict": true`
- `"noUncheckedIndexedAccess": true`
- `"noEmit": true`
- `"jsx": "react-jsx"`
- Path aliases matching `vite.config.ts` and [architecture.md](../architecture.md) §7:
  - `"@app/*": ["./src/app/*"]`
  - `"@stores/*": ["./src/stores/*"]`
  - `"@shared/*": ["./src/shared/*"]`
  - `"@bindings/*": ["./bindings/*"]`
  - *(Note: `@features/*` may be omitted until Phase 2 creates `src/features/` or mapped cleanly without creating empty directories.)*

#### `frontend/vite.config.ts`

```ts
import path from 'node:path';
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import tailwindcss from '@tailwindcss/vite';
import wails from '@wailsio/runtime/plugins/vite';

export default defineConfig({
  plugins: [react(), tailwindcss(), wails('./bindings')],
  resolve: {
    alias: {
      '@app': path.resolve(__dirname, 'src/app'),
      '@stores': path.resolve(__dirname, 'src/stores'),
      '@shared': path.resolve(__dirname, 'src/shared'),
      '@bindings': path.resolve(__dirname, 'bindings'),
    },
  },
  test: {
    environment: 'jsdom',
    globals: false,
    setupFiles: ['./src/test/setup.ts'],
  },
});
```

*(Note: verify the exact signature of `wails(...)` exported by the template's installed `@wailsio/runtime/plugins/vite` version during scaffolding — pass no argument or `'./bindings'` as required by that version. If using Vitest config typing, import `defineConfig` from `'vitest/config'`.)*

#### `frontend/eslint.config.js` (ESLint v10 Flat Config)

Enforce Clean Architecture boundaries from day one:
- Block `src/shared/**` from importing `@app/*`, `@stores/*`, `../app/*`, `../stores/*`, or future `@features/*`.
- Block `src/app/**` and `src/shared/**` (excluding `src/shared/wails/` if needed) from importing `@bindings/*` or `**/bindings/**` directly — IPC calls go through `src/stores/**` (and future `src/features/*/api/**`).
- Enable `eslint-plugin-react-hooks` recommended rules and TypeScript strict lint rules.

---

## 9. Initial Application Architecture

### 9.1 Phase 1 Directory Structure (No Empty Speculative Directories)

```text
fretless/
├── .agents/                          # Existing skills (untouched)
├── .git/                             # Existing Git metadata (untouched)
├── .gitignore                        # Ensure node_modules, frontend/dist, bin/, *.exe excluded
├── AGENTS.md                         # Existing rules (untouched)
├── LICENSE                           # Existing license (untouched)
├── README.md                         # Updated with verified dev/build/test commands
├── Taskfile.yml                      # Wails v3 tasks (pnpm-based)
├── go.mod                            # module fretless · go 1.27
├── go.sum
├── main.go                           # Explicit composition root & WebviewWindowOptions
├── skills-lock.json                  # Existing lockfile (untouched)
├── build/
│   ├── config.yml                    # Wails v3 product metadata ("Fretless")
│   ├── Taskfile.yml                  # Shared build tasks (from Wails v3 template)
│   ├── appicon.png                   # App icon (template placeholder replaced when brand icon ready)
│   └── windows/                      # Windows manifest/icon/resources (from Wails v3 template)
├── docs/                             # Existing documentation + this spec
│   └── phases/
│       └── phase-1-initial-development.md
├── internal/
│   └── delivery/
│       └── wails/
│           ├── dto.go                # AppInfoDTO
│           ├── system_service.go     # SystemService (GetAppInfo)
│           └── system_service_test.go
└── frontend/
    ├── index.html                    # <title>Fretless</title>, #111418 initial body background
    ├── package.json
    ├── pnpm-lock.yaml
    ├── tsconfig.json                 # strict + noUncheckedIndexedAccess + path aliases
    ├── vite.config.ts                # react + tailwindcss + @wailsio/runtime + aliases + vitest
    ├── eslint.config.js              # Flat config + layer boundary rules
    ├── bindings/                     # AUTO-GENERATED by `wails3 generate bindings -ts -clean`
    │   └── ...
    └── src/
        ├── main.tsx                  # React root mount + local fonts + styles import
        ├── test/
        │   └── setup.ts              # @testing-library/jest-dom setup
        ├── app/
        │   ├── App.tsx               # Root shell mounting MainLayout + active placeholder view
        │   ├── MainLayout.tsx        # Sidebar + Header + main content region
        │   ├── AppSidebar.tsx        # Brand header + 6 collapsible placeholder nav items
        │   ├── AppHeader.tsx         # Active module heading + compact status slot
        │   ├── PlaceholderModuleView.tsx  # Minimal shell screen + SystemService IPC readout
        │   └── App.test.tsx
        ├── stores/
        │   ├── useNavigationStore.ts # Active module ID + sidebar collapsed state
        │   ├── useNavigationStore.test.ts
        │   ├── useSystemStore.ts     # Calls generated SystemService.GetAppInfo()
        │   └── useSystemStore.test.ts
        └── shared/
            ├── styles/
            │   ├── tokens.css        # Exact dark-only tokens + Tailwind v4 @import/@theme
            │   └── global.css        # Base html/body dark styling, fonts, focus rings
            ├── ui/
            │   └── Card.tsx          # Minimal dark-only surface card primitive (optional, reused in view)
            └── wails/
                ├── useWailsEvent.ts  # Typed Events.On wrapper returning unsubscribe cleanup
                └── useWailsEvent.test.ts
```

### 9.2 Deferred Directories (Explicitly Not Created in Phase 1)

| Directory (`docs/architecture.md` §3) | Deferred To | Reason |
| :--- | :--- | :--- |
| `internal/domain/{music,practice,audio,settings}` | Phase 2+ | Avoid empty abstractions before music/domain implementation. |
| `internal/application/{scale,practice,audio,dashboard,settings}` | Phase 2+ | No use cases exist yet. |
| `internal/infrastructure/{paths,sqlite,audio}` | Phase 2 / Phase 4 | SQLite and `malgo` are excluded from Phase 1. |
| `internal/delivery/wails/{scale,practice,audio,dashboard,settings}_service.go` | Phase 2–4 | Avoid empty stubs for unimplemented services. |
| `frontend/src/shared/fretboard/` | Phase 3 | SVG fretboard is out of scope for Phase 1. |
| `frontend/src/features/*` | Phase 2–4 | Placeholder navigation lives cleanly inside `app/` until modules have real features. |

---

## 10. Frontend Foundation

### 10.1 Dark-Only Color Tokens (`frontend/src/shared/styles/tokens.css`)

Exact mapping from [front-end-design.md](../front-end-design.md) §3 — **zero light-mode tokens or theme toggles**:

```css
@import "tailwindcss";

:root {
  color-scheme: dark;

  /* Neutrals */
  --color-bg: #111418;
  --color-surface: #191e24;
  --color-elevated: #222a32;
  --color-border: #303943;
  --color-text-primary: #f3f4f6;
  --color-text-secondary: #a3adb8;
  --color-text-muted: #78838e;

  /* Brand Palette */
  --color-brand-plum: #5f0f40;
  --color-brand-crimson: #9a031e;
  --color-brand-orange: #fb8b24;
  --color-brand-burnt: #e36414;
  --color-brand-teal: #0f4c5c;
}

@theme inline {
  --color-bg: var(--color-bg);
  --color-surface: var(--color-surface);
  --color-elevated: var(--color-elevated);
  --color-border: var(--color-border);
  --color-text-primary: var(--color-text-primary);
  --color-text-secondary: var(--color-text-secondary);
  --color-text-muted: var(--color-text-muted);

  --color-brand-plum: var(--color-brand-plum);
  --color-brand-crimson: var(--color-brand-crimson);
  --color-brand-orange: var(--color-brand-orange);
  --color-brand-burnt: var(--color-brand-burnt);
  --color-brand-teal: var(--color-brand-teal);

  --font-sans: "Inter Variable", "Inter", "Segoe UI", sans-serif;
  --font-mono: "IBM Plex Mono", ui-monospace, SFMono-Regular, monospace;
}
```

### 10.2 Typography & Type Scale

- Bundle `Inter` locally via `@fontsource-variable/inter` (imported in `frontend/src/main.tsx`).
- Optionally bundle `IBM Plex Mono` via `@fontsource/ibm-plex-mono` strictly for technical readouts (such as Go runtime version / platform metadata in the shell diagnostics card). Do **not** use monospace for general UI text.
- Match [front-end-design.md](../front-end-design.md) §4 sizes: Page title `24px / 600`, Section heading `18px / 600`, Card heading `16px / 600`, Body / Nav / Button `14px`, Supporting text `12px`.

### 10.3 Initial Application Shell & Placeholder Views

- **`MainLayout.tsx`:** CSS Grid/Flexbox full-viewport shell (`h-screen w-screen overflow-hidden bg-bg text-text-primary`).
- **`AppSidebar.tsx`:**
  - Fixed width (`240px` expanded) on standard desktop sizes, collapsible to compact icon rail (`64px`) via an accessible toggle button (`aria-expanded`, `aria-label`) for narrower windows (e.g., `1024×680`).
  - Displays **Fretless** brand title/mark at the top.
  - Renders the 6 shallow navigation entries from [front-end-design.md](../front-end-design.md) §5:
    1. `Dashboard` (`dashboard`)
    2. `Scale Explorer` (`scale-explorer`)
    3. `Pattern Trainer` (`pattern-trainer`)
    4. `Fretboard Trainer` (`fretboard-trainer`)
    5. `Audio Detection` (`audio-detection`)
    6. `Settings` (`settings`)
  - Active item uses Deep Teal (`#0f4c5c`) background + left accent border + `aria-current="page"` (never color alone).
- **`AppHeader.tsx`:** Shows the active module title (`24px / 600`) and a subtle status indicator badge showing IPC connection state (`Connected`, `Connecting...`, or `Backend Error`).
- **`PlaceholderModuleView.tsx`:** Clean, uncrowded surface displaying:
  - Module title and one-sentence *"Coming in a later phase"* placeholder notice (zero interactive scale/trainer/fretboard/audio UI).
  - Compact **Backend Connection Diagnostics** card rendered from `useSystemStore` proving live Wails v3 IPC (`Name`, `Version`, `GoVersion`, `OS/Arch`, `Status`), plus an accessible Retry button if `status === 'error'`.
- **`index.html`:** Sets `<title>Fretless</title>` and inline dark background style (`background-color: #111418`) on `html`/`body` to prevent any white flash before React mounts.

### 10.4 Zustand Stores & `useWailsEvent`

- **`useNavigationStore.ts`:**
  - `activeModule`: `'dashboard' | 'scale-explorer' | 'pattern-trainer' | 'fretboard-trainer' | 'audio-detection' | 'settings'` (default `'dashboard'`).
  - `isSidebarCollapsed`: `boolean` (default `false`).
  - Actions: `setActiveModule(module)`, `toggleSidebar()`.
- **`useSystemStore.ts`:**
  - `appInfo`: `AppInfoDTO | null`
  - `status`: `'idle' | 'loading' | 'ready' | 'error'`
  - `errorMessage`: `string | null`
  - Action `fetchAppInfo()`: calls generated `SystemService.GetAppInfo()` from `@bindings/fretless/internal/delivery/wails` (handling rejection safely into `'error'` state with a user-readable message).
- **`shared/wails/useWailsEvent.ts`:**
  - Generic React hook wrapping `Events.On(eventName, callback)` from `@wailsio/runtime`.
  - Uses a ref for the latest handler to avoid unnecessary resubscriptions and **always** returns the `unsubscribe()` cleanup from `useEffect`.

---

## 11. Backend Foundation & Interfaces / Data Contracts

### 11.1 `internal/delivery/wails` Data Contracts

#### `dto.go`

```go
package wails

// AppInfoDTO carries static runtime metadata returned by SystemService.GetAppInfo
// to verify end-to-end Wails v3 frontend-to-backend IPC in Phase 1.
type AppInfoDTO struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	GoVersion string `json:"goVersion"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	Status    string `json:"status"`
}
```

#### `system_service.go`

```go
package wails

import "runtime"

// SystemService exposes lightweight application metadata over Wails v3 IPC.
type SystemService struct {
	name    string
	version string
}

// NewSystemService constructs a SystemService with explicit app metadata.
func NewSystemService(name, version string) *SystemService {
	return &SystemService{
		name:    name,
		version: version,
	}
}

// GetAppInfo returns runtime metadata confirming active Go backend connectivity.
func (s *SystemService) GetAppInfo() AppInfoDTO {
	return AppInfoDTO{
		Name:      s.name,
		Version:   s.version,
		GoVersion: runtime.Version(),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		Status:    "ok",
	}
}
```

#### Expected Auto-Generated TypeScript Binding Contract (`frontend/bindings/...`)

Generated automatically by `wails3 generate bindings -ts -clean` (**never hand-edited**):

- Interface `AppInfoDTO` with fields: `name: string`, `version: string`, `goVersion: string`, `os: string`, `arch: string`, `status: string`.
- Service module `SystemService` exposing `GetAppInfo(): Promise<AppInfoDTO>`.

### 11.2 `main.go` Composition Root

```go
package main

import (
	"embed"
	"log"

	wailsdelivery "fretless/internal/delivery/wails"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

const (
	appName    = "Fretless"
	appVersion = "0.1.0"
)

func main() {
	systemService := wailsdelivery.NewSystemService(appName, appVersion)

	app := application.New(application.Options{
		Name:        appName,
		Description: "Guitar scale and fretboard learning desktop application",
		Services: []application.Service{
			application.NewService(systemService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            appName,
		Width:            1600,
		Height:           900,
		MinWidth:         1024,
		MinHeight:        680,
		BackgroundColour: application.NewRGB(17, 20, 24), // #111418 dark-only background
	})

	if err := app.Run(); err != nil {
		log.Fatalf("run app: %v", err)
	}
}
```

*(Note: verify exact `application.Options` and `application.WebviewWindowOptions` field names against the Wails `v3.2.0` package emitted by `wails3 init` during scaffolding.)*

### 11.3 Edge Cases & Error Handling Examples

- **Missing `frontend/dist` before `go build`:** `//go:embed all:frontend/dist` fails compilation if the frontend has never been built. Running `pnpm --dir frontend build` (or using `wails3 build` / `wails3 task`) resolves this cleanly.
- **IPC Failure in UI (e.g., opened directly in browser via `vite` outside Wails WebView):** `SystemService.GetAppInfo()` rejects when the Wails runtime bridge is absent. `useSystemStore` must catch the error, transition to `status = 'error'`, display a clear dark-crimson (`#9a031e`) message + Retry button, and avoid crashing the React tree.
- **Binding Hygiene:** Any helper method added later to `SystemService` must be `camelCase` or marked with `//wails:internal` / `//wails:ignore` so unintended methods are never exposed in `frontend/bindings/`.
- **Empty `name`/`version` in constructor test:** Unit tests verify `NewSystemService` returns the exact injected strings along with non-empty `GoVersion`, `OS`, `Arch`, and `"ok"` status.

---

## 12. Development Workflow

All commands execute from the repository root (`c:\code-projects\fretless`) in Windows PowerShell unless noted otherwise.

| Workflow Action | Command | Notes |
| :--- | :--- | :--- |
| **Install frontend dependencies** | `pnpm --dir frontend install` | Uses `frontend/pnpm-lock.yaml` |
| **Generate Wails TS bindings** | `wails3 generate bindings -ts -clean` | Run after any exported Go service/DTO change |
| **Run Wails live dev mode** | `wails3 dev` | Starts Vite HMR + native WebView2 window |
| **Build frontend only** | `pnpm --dir frontend build` | Runs `tsc --noEmit && vite build` |
| **Run Vite dev server only** | `pnpm --dir frontend dev` | UI-only preview (no Go IPC bridge) |
| **Build desktop binary** | `wails3 build` *(or `wails3 task windows:build`)* | Pure-Go (`CGO_ENABLED=0`) in Phase 1 |
| **Format Go code** | `gofmt -w .` | Check unformatted files with `gofmt -l .` |
| **Lint Go code** | `golangci-lint run` *(fallback: `go vet ./...`)* | Requires `golangci-lint` installed (§7.2) |
| **Run Go tests (no race)** | `go test ./...` | Works with `CGO_ENABLED=0` |
| **Run Go tests with race detector** | `$env:CGO_ENABLED="1"; go test -race ./...; Remove-Item Env:CGO_ENABLED` | Uses installed MinGW-w64 GCC on `PATH` (§7.3) |
| **Frontend typecheck** | `pnpm --dir frontend typecheck` | Strict `tsc --noEmit` |
| **Frontend lint** | `pnpm --dir frontend lint` | ESLint v10 flat config + layer boundaries |
| **Frontend tests** | `pnpm --dir frontend test` | Vitest + React Testing Library (`vitest run`) |

### `README.md` Update

During Phase 1 implementation, update `README.md` (currently just `# fretless`) with:
- One-paragraph product description (dark-only desktop guitar scale & fretboard learner).
- Prerequisites summary (linking to this specification).
- Quick-start command table (`pnpm`, `wails3 dev`, `wails3 build`, `wails3 generate bindings -ts -clean`, Go/frontend checks).

---

## 13. Build, Test Automation Strategy & Runtime Verification

### 13.1 Test Automation Strategy

Following [AGENTS.md](../../AGENTS.md), Phase 1 implementation uses **Test-Driven Development (TDD)** for both Go and React/TypeScript:

- **Test Levels:**
  - **Backend Unit Tests (Go stdlib `testing`):** `internal/delivery/wails/system_service_test.go` — verifies `NewSystemService("Fretless", "0.1.0").GetAppInfo()` returns exact `Name`, `Version`, `"ok"` status, and non-empty `GoVersion`, `OS`, and `Arch`. Verify both `go test ./...` and `CGO_ENABLED=1 go test -race ./...`.
  - **Frontend Unit & Component Tests (Vitest + React Testing Library + `jsdom`):**
    - `useNavigationStore.test.ts` — default active module (`dashboard`), switching between all 6 modules, sidebar collapse toggle.
    - `useSystemStore.test.ts` — mocked `SystemService.GetAppInfo()` covering `idle → loading → ready` success and `idle → loading → error` rejection.
    - `useWailsEvent.test.ts` — mocks `@wailsio/runtime` `Events.On`, verifies subscription on mount, event callback invocation, and `unsubscribe()` called on unmount.
    - `App.test.tsx` — renders `MainLayout` with **Fretless** title, all 6 nav items, `aria-current="page"` tracking on click, collapse button accessibility, and backend IPC metadata readout + error retry button.
- **Test Data Management:** Zero external fixtures, databases, or audio hardware needed in Phase 1; mock Wails bindings and `@wailsio/runtime` cleanly via `vi.mock`.
- **Coverage Expectations:** High coverage on all Phase 1 authored logic (`system_service.go`, Zustand stores, `useWailsEvent`, and shell navigation). Exact repo-wide CI thresholds will be added alongside GitHub Actions in a future milestone.
- **CI/CD Integration:** Out of scope for Phase 1 local setup, though all commands in Section 12 are headless-ready except launching the desktop GUI.
- **Performance Testing:** Not applicable in Phase 1 (deferred to Phase 4 audio DSP benchmarks).

### 13.2 Automated vs. Manual Verification Matrix

| Category | Check | Mode | Verification Method |
| :--- | :--- | :---: | :--- |
| **Environment** | Go, Wails v3, Node.js, npm, pnpm, Git, GCC, `golangci-lint` versions | Automated | Run Section 5.2 sanity script (excluding CIM query if sandboxed) |
| **Environment** | `wails3 doctor` passes with no issues | Automated | `wails3 doctor` exits `0` with `SUCCESS` |
| **Environment** | Live WASAPI audio endpoints visible | Manual | Run `Get-PnpDevice -Class AudioEndpoint -Status OK` outside sandbox |
| **Backend** | Go formatting & lint | Automated | `gofmt -l .` (empty output); `go vet ./...`; `golangci-lint run` |
| **Backend** | Go unit tests & race detector | Automated | `go test ./...` and `CGO_ENABLED=1 go test -race ./...` |
| **Backend** | Bindings generation | Automated | `wails3 generate bindings -ts -clean` produces `frontend/bindings/` cleanly |
| **Frontend** | Dependency install | Automated | `pnpm --dir frontend install --frozen-lockfile` |
| **Frontend** | TypeScript strict compilation | Automated | `pnpm --dir frontend typecheck` |
| **Frontend** | ESLint flat config + boundary rules | Automated | `pnpm --dir frontend lint` |
| **Frontend** | Unit & component tests | Automated | `pnpm --dir frontend test` |
| **Frontend** | Vite production build | Automated | `pnpm --dir frontend build` (outputs `frontend/dist`) |
| **Frontend** | Vite dev server startup | Automated / Manual | `pnpm --dir frontend dev` starts cleanly without errors |
| **Desktop** | Production binary build | Automated | `wails3 build` exits `0` and produces native `.exe` |
| **Desktop** | Live `wails3 dev` launches WebView2 window | Manual | Run `wails3 dev` from Windows PowerShell; confirm window opens cleanly |
| **Desktop** | Window title & initial background | Manual | Title bar reads `"Fretless"`; initial flash/background is `#111418` (no white flash) |
| **Desktop** | Dark-only UI & typography | Manual | Palette matches `#111418` / `#191e24` / `#222a32` / `#303943` / `#0f4c5c`; `Inter` loads offline |
| **Desktop** | Responsive window resizing | Manual | Inspect at `1920×1080`, `1600×900`, `1366×768`, and minimum `1024×680` (no clipping or broken layout) |
| **Desktop** | Live frontend-to-backend IPC | Manual | UI displays live `SystemService.GetAppInfo()` response (`Fretless`, `0.1.0`, `go1.27.5`, `windows/amd64`, `ok`) |
| **Desktop** | Navigation & sidebar collapse | Manual | Clicking all 6 sidebar modules updates active header & `aria-current="page"`; collapse toggle works smoothly |

---

## 14. Acceptance Criteria

### Environment

- **AC-001**: Given a fresh Windows PowerShell session, When running `go version`, `wails3 version`, `node --version`, `npm --version`, `pnpm --version`, `git --version`, `gcc --version`, and `golangci-lint --version`, Then all commands succeed with versions matching Section 6.
- **AC-002**: Given the existing compatible installations (`go1.27.5`, `wails3 v3.2.0`, `node v26.13.1`, `git 2.56.1`, WebView2 `159.0.4402.78`, MinGW-w64 `gcc 16.2.0`), When Phase 1 setup runs, Then none of those tools are uninstalled or replaced.
- **AC-003**: Given the host environment, When running `wails3 doctor`, Then it exits `0` reporting `Go WebView2Loader: true` and `No issues found`.

### Frontend

- **AC-004**: Given the repository root, When running `pnpm --dir frontend install --frozen-lockfile`, Then dependencies install with zero errors and no `package-lock.json` exists in `frontend/`.
- **AC-005**: Given strict `tsconfig.json` (`"strict": true`, `"noUncheckedIndexedAccess": true`), When running `pnpm --dir frontend typecheck`, Then compilation passes with zero errors.
- **AC-006**: Given ESLint v10 flat config, When running `pnpm --dir frontend lint`, Then linting passes with zero errors, and introducing a test violation (e.g., `shared/` importing `@stores/*` or a component importing `@bindings/*`) triggers a lint error.
- **AC-007**: Given Vitest + React Testing Library, When running `pnpm --dir frontend test`, Then all unit and component tests pass, including `useWailsEvent` unsubscribe cleanup verification.
- **AC-008**: Given Tailwind CSS v4 + `@tailwindcss/vite` (`>= 4.2.2`), When running `pnpm --dir frontend build`, Then `frontend/dist/` builds cleanly with bundled local fonts and zero light-mode tokens or `tailwind.config.js`.
- **AC-009**: Given `pnpm --dir frontend dev`, When the Vite server boots, Then it serves the app without compilation or plugin errors.

### Backend

- **AC-010**: Given `go.mod`, When inspecting module dependencies, Then `module fretless` is declared and neither `modernc.org/sqlite` nor `github.com/gen2brain/malgo` is imported or required.
- **AC-011**: Given the Go backend, When running `gofmt -l .`, `go vet ./...`, and `golangci-lint run`, Then all pass with zero warnings/errors.
- **AC-012**: Given MinGW-w64 GCC on `PATH`, When running `go test ./...` and `$env:CGO_ENABLED="1"; go test -race ./...`, Then all backend tests pass with zero data races.
- **AC-013**: Given `SystemService`, When running `wails3 generate bindings -ts -clean`, Then TypeScript bindings for `SystemService.GetAppInfo()` and `AppInfoDTO` are generated cleanly under `frontend/bindings/`.

### Desktop Application & Scope

- **AC-014**: Given `CGO_ENABLED=0`, When running `wails3 build`, Then a native Windows desktop executable builds cleanly with zero errors.
- **AC-015**: Given `wails3 dev` on Windows PowerShell, When the desktop window opens, Then the title bar reads `"Fretless"`, the initial window background is `#111418`, default dimensions are `1600×900`, and minimum resize dimensions are enforced at `1024×680`.
- **AC-016**: Given the running desktop application, When the initial screen renders, Then it displays the dark-only Fretless shell, 6 shallow sidebar placeholder items with active indicator, and live `SystemService.GetAppInfo()` backend data (`Name: Fretless`, `Version: 0.1.0`, `GoVersion`, `OS/Arch`, `Status: ok`).
- **AC-017**: Given the running desktop application resized to `1920×1080`, `1600×900`, `1366×768`, and `1024×680`, When inspecting the layout, Then text and sidebar navigation remain readable without horizontal overflow or cropped controls.
- **AC-018**: The repository contains **zero** music theory calculations, domain entities, SVG fretboard components, scale patterns, audio capture/DSP code, SQLite files/migrations, practice tracking logic, or light-mode theme code.

---

## 15. Implementation Tasks & Dependencies

Tasks execute sequentially (parallel only where noted) once this specification is approved:

| Task | Description | Depends On | Key Files / Targets | Primary Verification |
| :---: | :--- | :---: | :--- | :--- |
| **T1** | **Install missing prerequisites:** install `pnpm` (`npm install -g pnpm`) and `golangci-lint`. Refresh terminal `PATH`. | — | System / User environment | Section 5.2 sanity script passes |
| **T2** | **Stage & merge Wails v3 `react` scaffold:** run `wails3 init -t react -mod fretless ...` into `$env:TEMP\fretless-wails-stage`; copy core scaffold files into repo without overwriting docs/Git; remove demo greet service & `package-lock.json`; update `.gitignore`. | T1 | `go.mod`, `Taskfile.yml`, `build/`, `frontend/`, `.gitignore` | `git status` shows only intended scaffold files |
| **T3** | **Configure frontend toolchain:** install `pnpm` dependencies (`tailwindcss`, `@tailwindcss/vite >= 4.2.2`, `zustand`, `@fontsource-variable/inter`, optional `@fontsource/ibm-plex-mono`, ESLint v10, Vitest, RTL, `jsdom`); configure `tsconfig.json`, `vite.config.ts`, `eslint.config.js`, `src/test/setup.ts`. | T2 | `frontend/package.json`, `pnpm-lock.yaml`, `tsconfig.json`, `vite.config.ts`, `eslint.config.js` | `pnpm --dir frontend typecheck` & `lint` pass |
| **T4** | **TDD — Backend `SystemService` & `main.go`:** load `golang-how-to` and `test-driven-development`; write `system_service_test.go` first (fail), implement `dto.go` + `system_service.go` (pass), wire `main.go` (`1600×900`, min `1024×680`, `#111418`, `"Fretless"`). | T2 | `internal/delivery/wails/{dto.go,system_service.go,system_service_test.go}`, `main.go` | `go test ./...`, `CGO_ENABLED=1 go test -race ./...`, `golangci-lint run` |
| **T5** | **Generate Wails v3 TypeScript bindings:** run `wails3 generate bindings -ts -clean` and verify generated `SystemService` + `AppInfoDTO` exports (do not hand-edit). | T4 | `frontend/bindings/` | `wails3 generate bindings -ts -clean` exits `0` |
| **T6** | **Dark-only design tokens & typography:** create `tokens.css`, `global.css`, update `index.html` (`<title>Fretless</title>`, `#111418`), and import bundled fonts in `main.tsx`. | T3 | `frontend/index.html`, `frontend/src/main.tsx`, `frontend/src/shared/styles/{tokens.css,global.css}` | `pnpm --dir frontend build` succeeds cleanly |
| **T7** | **TDD — Stores & `useWailsEvent`:** write failing Vitest specs then implement `useNavigationStore`, `useSystemStore` (calling generated `SystemService.GetAppInfo()`), and `shared/wails/useWailsEvent.ts`. | T3, T5 | `frontend/src/stores/*`, `frontend/src/shared/wails/*` | `pnpm --dir frontend test` passes |
| **T8** | **TDD — Minimal application shell UI:** write failing RTL tests then implement `Card`, `MainLayout`, `AppSidebar` (6 placeholder items, collapsible), `AppHeader`, `PlaceholderModuleView` (with live IPC readout + loading/error/retry states), and `App.tsx`. | T6, T7 | `frontend/src/shared/ui/Card.tsx`, `frontend/src/app/*` | `pnpm --dir frontend typecheck && pnpm --dir frontend lint && pnpm --dir frontend test` |
| **T9** | **Update `Taskfile.yml` & `README.md`:** finalize `pnpm`-based tasks and document verified setup/dev/build/test commands in `README.md`. | T8 | `Taskfile.yml`, `README.md` | `wails3 task --list-all` succeeds |
| **T10** | **Full automated & manual desktop verification:** run `wails3 build`, launch `wails3 dev`, verify window title, `#111418` background, responsive sizes, offline fonts, and live IPC response; record pass/fail against AC-001..AC-018. | T9 | Full repository | All AC-001..AC-018 verified |

```mermaid
flowchart LR
    T1["T1: Install Prereqs"] --> T2["T2: Stage Wails v3 Scaffold"]
    T2 --> T3["T3: Frontend Toolchain"]
    T2 --> T4["T4: TDD SystemService & main.go"]
    T4 --> T5["T5: Generate TS Bindings"]
    T3 --> T6["T6: Dark Tokens & Fonts"]
    T3 --> T7["T7: TDD Stores & useWailsEvent"]
    T5 --> T7
    T6 --> T8["T8: TDD App Shell UI"]
    T7 --> T8
    T8 --> T9["T9: Taskfile & README"]
    T9 --> T10["T10: Build & Desktop Verification"]
```

---

## 16. Risks, Rationale & Technical Considerations

| Risk / Consideration | Likelihood | Impact | Mitigation |
| :--- | :---: | :---: | :--- |
| **`wails3 init` overwrites existing repo files** | High (if run directly in repo root) | High | Always stage into `$env:TEMP\fretless-wails-stage` (§8.2) and copy selectively; never overwrite `.git/`, `docs/`, `AGENTS.md`, `LICENSE`, `.agents/`, or `skills-lock.json`. |
| **Invalid template flag `-t react-ts`** | Medium | Low | Local `wails3 init -l -json` confirmed the built-in React+TS+Vite template is named **`react`**. Always pass `-t react`. |
| **Vite 8 + `@tailwindcss/vite` version mismatch** | Medium | Medium | Enforce `@tailwindcss/vite >= 4.2.2` and `tailwindcss >= 4.2.2` (first release with official Vite 8 support). |
| **TypeScript `7.1.x` peer compatibility with ESLint plugins** | Medium | Medium | Check `pnpm install` peer warnings during T3; if `typescript-eslint` requires an earlier major (e.g., TS `6.x` or `5.x`), pin cleanly while retaining `"strict": true` and `"noUncheckedIndexedAccess": true`. |
| **Wails v3.2.0 template API / plugin signature drift** | Low–Medium | Low | Inspect the exact `vite.config.ts` and `main.go` generated by `wails3 init -t react` before modifying, keeping generated `@wailsio/runtime` plugin arguments and `application.Options` fields aligned with `v3.2.0`. |
| **Dual GCC toolchains on `PATH`** | Low | Medium | MinGW-w64 GCC `16.2.0` is already installed at `C:\ProgramData\mingw64\mingw64\bin\`; do **not** install a second GCC toolchain (e.g., MSYS2 or TDM-GCC) onto `PATH`. |
| **Global `CGO_ENABLED=1` slowing/breaking pure-Go builds** | Low | Low | Leave global `CGO_ENABLED=0` and toggle `$env:CGO_ENABLED="1"` solely when running `go test -race ./...` (until Phase 4 introduces `malgo`). |
| **`pnpm` performance or PowerShell script block** | Low | Low | Install via `npm install -g pnpm` (official Windows guidance); optional Defender store exclusion documented in §7.4. |
| **CRLF/LF line-ending churn (`core.autocrlf=true`)** | Medium | Low | Configure ESLint/formatting cleanly and avoid spurious line-ending diffs when staging files. |
| **Unknown WASAPI audio endpoint status inside sandbox** | Known | Low (Phase 1) / High (Phase 4) | Audio is out of scope for Phase 1; user should run `Get-PnpDevice -Class AudioEndpoint -Status OK` outside the sandbox prior to Phase 4. |
| **Offline font loading failure** | Low | Medium | Bundle `Inter` (and optional `IBM Plex Mono`) locally via `@fontsource*` packages instead of referencing Google Fonts CDN. |

---

## 17. External References & Related Specifications

### Related Repository Specifications

- [AGENTS.md](../../AGENTS.md)
- [Software Architecture Specification](../architecture.md)
- [Frontend Design Specification](../front-end-design.md)
- [Product Design Specification](../product-design.md)
- [Domain Model Specification](../domain-model.md)
- [Audio Processing Architecture](../audio-processing.md)

### Official External Documentation Consulted

- **Wails v3 Documentation & Installation (Windows):** [https://v3.wails.io/](https://v3.wails.io/) · [https://github.com/wailsapp/wails](https://github.com/wailsapp/wails)
- **Go Downloads & Toolchain:** [https://go.dev/dl/](https://go.dev/dl/)
- **Node.js Official Site:** [https://nodejs.org/](https://nodejs.org/)
- **pnpm Windows Installation:** [https://pnpm.io/installation](https://pnpm.io/installation)
- **Vite Documentation:** [https://vite.dev/](https://vite.dev/)
- **React Documentation:** [https://react.dev/](https://react.dev/)
- **TypeScript Documentation:** [https://www.typescriptlang.org/](https://www.typescriptlang.org/)
- **Tailwind CSS v4 Vite Guide:** [https://tailwindcss.com/docs/installation/using-vite](https://tailwindcss.com/docs/installation/using-vite)
- **Zustand Documentation:** [https://zustand.docs.pmnd.rs/](https://zustand.docs.pmnd.rs/)
- **Vitest Documentation:** [https://vitest.dev/](https://vitest.dev/)
- **ESLint Flat Config Documentation:** [https://eslint.org/docs/latest/use/configure/configuration-files](https://eslint.org/docs/latest/use/configure/configuration-files)
- **`golangci-lint` Installation:** [https://golangci-lint.run/welcome/install/](https://golangci-lint.run/welcome/install/)
- **Taskfile Documentation (`wails3 task`):** [https://taskfile.dev/](https://taskfile.dev/)
- **Microsoft Edge WebView2 Runtime:** [https://developer.microsoft.com/en-us/microsoft-edge/webview2/](https://developer.microsoft.com/en-us/microsoft-edge/webview2/)
