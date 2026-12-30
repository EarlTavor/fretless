# Fretless

**Fretless** is a desktop-first, local-only, dark-mode-only guitar scale and fretboard learning application built with Wails v3, Go, React, TypeScript (strict), Zustand, and Tailwind CSS v4.

## Prerequisites

See [Phase 1 — Initial Development Setup](docs/phases/phase-1-initial-development.md) for full Windows 11 environment details. Required tools:

- Go `1.27+`
- Wails v3 CLI (`v3.2.0`)
- Node.js `20+ LTS` and `pnpm`
- Microsoft Edge WebView2 Runtime (pre-installed on Windows 11)
- MinGW-w64 GCC on `PATH` (for `go test -race ./...`)
- `golangci-lint` v2

## Quick Start

All commands run from the repository root in Windows PowerShell:

| Task | Command |
| :--- | :--- |
| Install frontend dependencies | `pnpm --dir frontend install` |
| Generate Wails TS bindings | `wails3 generate bindings -ts -i -clean` |
| Run live desktop dev mode | `wails3 dev` |
| Build desktop binary (pure-Go) | `wails3 task build` *(or `$env:CGO_ENABLED="0"; wails3 build`)* |
| Run Go tests (race detector) | `go test -race ./...` |
| Run Go lint | `golangci-lint run ./...` |
| Frontend typecheck | `pnpm --dir frontend typecheck` |
| Frontend lint | `pnpm --dir frontend lint` |
| Frontend tests | `pnpm --dir frontend test` |
| Frontend production build | `pnpm --dir frontend build` |
| Full check task | `wails3 task check` |
