# Fretless — Fretboard + Effortless

Desktop-first, local-only, dark-mode-only guitar scale and fretboard learning application.

![Fretless](docs/assets/hero.png)

## Why

Guitar scale tools are often cluttered with ads, accounts, subscriptions, and disconnected box diagrams. Fretless is a fast, offline, dark-only desktop companion built solely to help guitarists learn scales, intervals, connected fretboard positions, and real-time single-note feedback with zero distractions.

## What It Is

- Native cross-platform desktop app (Wails v3 + Go + React) with no external server or cloud dependencies.
- Pure-Go music theory engine covering pentatonic, major/minor, and blues scales across all 12 chromatic keys, custom tunings, and configurable position systems (**5-Position Pentatonic**, **CAGED**, **3NPS**).
- Local SQLite persistence (`WAL` mode) for practice history, progress, and settings.
- Native monophonic audio pitch detection (`malgo` + pure-Go YIN DSP) highlighting all plausible `(string, fret)` locations.

## Features

### Scale Explorer

Switch between **Position View** (auto-focused fret range) and **Full Fretboard View** without resetting the selected scale or root key. Toggle labels between **Note Names**, **Scale Degrees**, or **Hidden** across 5-Position Pentatonic, CAGED, and 3NPS systems.

![Scale Explorer](docs/assets/scale-explorer.gif)

### Pattern Trainer

Drill individual shapes with **Learning Mode**, progressive **Memorization Mode** (gradually hiding names and degrees), and **Position Connection Mode** highlighting shared notes between adjacent positions.

![Pattern Trainer](docs/assets/pattern-trainer.gif)

### Fretboard Trainer

Randomized drills for **Note Identification**, **Find the Note**, **Scale Identification**, and **Scale Degree Identification**, with configurable string/fret ranges, instant feedback, and accuracy tracking.

![Fretboard Trainer](docs/assets/fretboard-trainer.png)

### Audio Detection

Live monophonic single-note pitch detection showing note name, octave, frequency (Hz), scale-membership feedback, and **all plausible fretboard locations** for the detected pitch.

![Audio Detection](docs/assets/audio-detection.gif)

### Dashboard & Settings

Minimal local summary of recently studied scales, practice sessions, duration, and exercise accuracy. Configure fret count, tuning, audio input/threshold, default difficulty, and UI scaling.

![Dashboard](docs/assets/dashboard.png)

## Tech Stack

| Layer | Technology |
| :--- | :--- |
| Desktop Shell | Wails v3 (`v3.2.0`) |
| Backend | Go (`1.27+`), Clean Architecture |
| Frontend | React 18, TypeScript (strict), Zustand 5, Tailwind CSS v4, Vite 8 |
| Database | SQLite (`modernc.org/sqlite`, WAL mode, embedded SQL migrations) |
| Audio & DSP | `malgo` (`miniaudio` via CGO) + pure-Go YIN pitch detector |
| Tooling & Tests | `go test -race`, `golangci-lint` v2, Vitest, Testing Library, ESLint |

## Building for Other Operating Systems

### Prerequisites (All Platforms)

- Go `1.27+`
- Wails v3 CLI (`v3.2.0`)
- Node.js `20+ LTS` and `pnpm`
- A C compiler (`CGO_ENABLED=1` is required for native `malgo` audio capture)

Install frontend dependencies first:

```sh
pnpm --dir frontend install
```

### Windows (Native)

Requires Microsoft Edge WebView2 Runtime (pre-installed on Windows 11) and MinGW-w64 GCC on `PATH`.

```powershell
wails3 dev
wails3 task windows:build
wails3 task windows:package             # NSIS installer (default)
wails3 task windows:package FORMAT=msix # MSIX package
```

SQLite database: `%APPDATA%\fretless\fretless.db`

### macOS

Requires macOS 12.0+, Xcode Command Line Tools (`xcode-select --install`), and CoreAudio (built-in).

```sh
wails3 task darwin:build
wails3 task darwin:build:universal      # arm64 + amd64
wails3 task darwin:package
```

SQLite database: `~/Library/Application Support/fretless/fretless.db`

### Linux

Requires `gcc` or `clang`, `pkg-config`, GTK4 + WebKitGTK 6.0 (`libgtk-4-dev`, `libwebkitgtk-6.0-dev`), and ALSA development headers (`libasound2-dev` for `malgo`).

```sh
wails3 task linux:build
wails3 task linux:package               # AppImage, .deb, .rpm
```

SQLite database: `$XDG_CONFIG_HOME/fretless/fretless.db`

### Cross-Compiling (via Docker)

Because `malgo` uses CGO, cross-OS builds use the Wails cross-compilation Docker image:

```sh
wails3 task setup:docker
wails3 task windows:build               # or darwin:build / linux:build
```

### Quick Dev & Check Commands

| Task | Command |
| :--- | :--- |
| Live dev mode | `wails3 dev` |
| Regenerate Wails TS bindings | `wails3 task bindings` |
| Run Go tests (race detector) | `wails3 task test:go` |
| Full check (vet, lint, typecheck, tests) | `wails3 task check` |

## License

[MIT](./LICENSE) © 2026 Earl John Tavor

See [Third-Party Licenses](./THIRD_PARTY_LICENSES.md) for bundled open-source dependency notices.
