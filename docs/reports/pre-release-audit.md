# Fretless — Final Pre-Release Audit Report

**Product:** Fretless — Fretboard + Effortless (`v0.1.0`)  
**Date:** 2026-12-31  
**Audit Scope:** Repository source, build/packaging metadata, frontend/backend code, dependencies/licenses, Git tracking, and Windows `amd64` production build/startup.

---

## 1. Audit Summary

Fretless compiles cleanly as a Windows `amd64` production desktop binary (`bin/fretless.exe`), passes all Go and frontend static checks and test suites, has consistent dark-only UI and Fretless branding across all 6 modules, and contains no hardcoded secrets or exposed credentials in tracked files or the compiled binary. Cross-platform packaging defects, stale macOS icon assets, workstation paths in documentation, lint failures, and missing third-party license notices were remediated.

---

## 2. Findings

| Severity | Count | Summary |
| :--- | :---: | :--- |
| **Critical** | 0 | None found within audit scope. |
| **Major** | 5 | (1) `fretless.exe` and `https://wails.io` in macOS/Linux packaging configs; (2) stale default Wails `build/darwin/Assets.car`; (3) local workstation username/paths in `docs/phases/phase-1-initial-development.md`; (4) `golangci-lint` failed with 51 issues (50 CRLF `gofumpt`, 1 `gocyclo`); (5) missing `THIRD_PARTY_LICENSES.md` for bundled fonts/libraries. |
| **Minor** | 5 | (1) `README.md` missing full tagline; (2) `README.md` Linux deps listed GTK3/WebKit2GTK instead of GTK4/WebKitGTK 6.0; (3) `build/linux/Taskfile.yml` used `Development;` desktop category; (4) `Taskfile.yml` `test:go` omitted `CGO_ENABLED=1`; (5) `AGENTS.md` still said `Pre-scaffold` and `build/ios/Info*.plist` referenced `fretless.exe`. |
| **Informational** | 7 | (1) Unused `build/android/`, `build/ios/`, and `build/docker/Dockerfile.server` scaffolds; (2) tracked dev tooling (`webreel`, `.agents/`, `.claude/`, `skills-lock.json`); (3) no code signing configured & `sign:installer` path mismatch in `build/windows/Taskfile.yml`; (4) `.github/workflows/release.yml` only builds Windows `amd64` and omits `golangci-lint`/`pnpm lint`; (5) `AppHeader` shows `"Connected"` / `"Backend Error"` pill and there is no About page; (6) online CVE scans (`govulncheck`, `pnpm audit`) could not run offline; (7) Git history retains standard author metadata and pre-redaction Phase 1 doc revisions. |

---

## 3. Issues Fixed

| File(s) | Change |
| :--- | :--- |
| `build/darwin/Info.plist`, `build/darwin/Info.dev.plist` | Changed `CFBundleExecutable` from `fretless.exe` to `fretless`; removed `CFBundleIconName` (`appicon`) so macOS uses custom `icons.icns`. |
| `build/darwin/Assets.car` | Deleted stale Wails template icon catalog (never updated when custom Fretless icons were added in `a0f2635`). |
| `build/linux/desktop` | Replaced `fretless.exe` with `fretless` in `Exec`, `Icon`, and `StartupWMClass`; updated `Categories` to `AudioVideo;Music;Education;`. |
| `build/linux/nfpm/nfpm.yaml` | Replaced `fretless.exe` with `fretless` in package name, binary, icon, and desktop paths; updated `homepage` from `https://wails.io` to `https://github.com/EarlTavor/fretless`. |
| `build/linux/Taskfile.yml` | Changed `generate:dotdesktop` `CATEGORIES` from `'Development;'` to `'AudioVideo;Music;Education;'`. |
| `build/ios/Info.plist`, `build/ios/Info.dev.plist` | Changed `CFBundleExecutable` from `fretless.exe` to `fretless`. |
| `docs/phases/phase-1-initial-development.md` | Redacted local user profile paths to `%USERPROFILE%` and local repo paths to `<repo-root>`. |
| `internal/application/audio/usecases_test.go` | Split `TestUseCases_SustainedNoteContextAndEnharmonicAccuracy` into four focused parallel tests (`TuningHotReload`, `EnharmonicESharp`, `EnharmonicCFlat`, `CustomReferenceA4`) and reused existing `testDeviceUSBGuitar` constant. |
| `.gitattributes` | Added LF line-ending enforcement for `*.go`, `go.mod`, `go.sum`, and `*.sh`; formatted Go files with `golangci-lint fmt ./...`. |
| `THIRD_PARTY_LICENSES.md` | Added third-party notices and full license texts (Go BSD-3-Clause, Wails v3 MIT, `modernc.org/sqlite` BSD-3-Clause, SQLite Public Domain, `malgo` Unlicense, React/React DOM/Zustand MIT, Inter & IBM Plex Mono SIL OFL-1.1). |
| `README.md` | Updated title to `Fretless — Fretboard + Effortless`, updated Linux deps to GTK4/WebKitGTK 6.0 (`libgtk-4-dev`, `libwebkitgtk-6.0-dev`), linked `THIRD_PARTY_LICENSES.md`. |
| `AGENTS.md` | Updated repository status from `Pre-scaffold` to `v0.1.0 pre-release (all core modules implemented)`. |
| `Taskfile.yml` | Added `env: CGO_ENABLED: "1"` to `test:go`. |

---

## 4. Security and Privacy

**Verified controls:**
- Zero hardcoded API keys, tokens, passwords, private keys, or secrets in tracked source files or git history filename scan.
- Zero `console.*`, `dangerouslySetInnerHTML`, `innerHTML`, `eval()`, `os/exec`, `net/http`, or `unsafe` usage in `main.go`, `internal/`, or `frontend/src/`.
- Parameterized SQLite queries across `internal/infrastructure/sqlite/`; WAL mode with `foreign_keys = ON` and `SetMaxOpenConns(1)`.
- Persistent database path resolved via `os.UserConfigDir()` (`%APPDATA%\fretless\fretless.db` on Windows), never inside the install directory or repo.
- `translateError` in `internal/delivery/wails/errors.go` prevents raw SQL/driver/path errors from leaking to the UI.
- `frontend/dist` contains zero `.map` source maps; production `bin/fretless.exe` binary scan came back clean for local user/repo paths, personal email local-parts, placeholder domains, and dev server addresses (`localhost:9245`, `127.0.0.1:9245`).
- Lock-free, allocation-free `malgo` audio callback; audio is processed locally and never recorded or transmitted.

**Privacy finding remediated:**
- Removed developer workstation username and absolute local directory paths from `docs/phases/phase-1-initial-development.md` (no credentials were involved, so rotation is not required). Note: those strings remain in prior Git commits if the repository is made public with full history.

**Audit limitations:**
- Static review and local scans do not constitute a formal penetration test or guarantee absence of zero-day bugs in upstream dependencies.
- Online vulnerability databases (`govulncheck`, `pnpm audit`) could not be queried inside the offline sandbox.

---

## 5. Build and Test Results

### Passed
- `go vet ./...` (`CGO_ENABLED=1`) — exit `0`, no output.
- `golangci-lint run ./...` (`CGO_ENABLED=1`, cache in scratch dir) — exit `0`, `0 issues.`
- `go test -race -count=1 ./...` (`CGO_ENABLED=1`) — exit `0`, all 13 test packages passed (plus rerun of `./internal/application/audio` after `goconst` fix: `ok 3.684s`).
- `pnpm --dir frontend typecheck` — exit `0`.
- `pnpm --dir frontend lint` — exit `0`.
- `pnpm --dir frontend test` — exit `0`, 16 test files / 83 tests passed.
- `pnpm --dir frontend build` — exit `0`, `0` `.map` files in `frontend/dist`.
- `wails3 task windows:build` (`CGO_ENABLED=1`) — exit `0`, produced `bin/fretless.exe` (`16,449,024` bytes); `VersionInfo`: `ProductName=Fretless`, `CompanyName=Fretless`, `FileVersion=0.1.0`, `LegalCopyright=© 2026, Fretless`, `IsDebug=False`.
- Standalone startup test (copied `bin/fretless.exe` outside repo with isolated `APPDATA`) — stayed running cleanly, created `%APPDATA%\fretless\fretless.db`, logged `[WebView2] Environment created successfully`, terminated cleanly.
- Post-fix `git grep` scans — no `wails.io`, local workstation paths, personal email addresses, or unexpected placeholder matches; `fretless.exe` remains only in Windows packaging configs and Windows CI workflow.

### Failed
- None after fixes.

### Could Not Be Performed
- `govulncheck ./...` (`govulncheck` not installed) and `pnpm --dir frontend audit` (offline sandbox).
- Windows NSIS installer packaging (`makensis` not installed locally; exercised by GitHub Actions release workflow).
- Native macOS and Linux builds, runtime tests, and packaging (Windows host).
- Live hardware WASAPI guitar input capture verification (sandboxed environment).

---

## 6. Unresolved Issues (Owner Decisions & Follow-Ups)

1. **Online CVE scans:** Run `govulncheck ./...` and `pnpm --dir frontend audit` online or add them to CI before public release.
2. **Code signing & installer script mismatch:** Configure Windows Authenticode signing and macOS Developer ID/notarization if desired. Fix `build/windows/Taskfile.yml` `sign:installer` input path (`build/windows/nsis/fretless-installer.exe` vs `bin/fretless-amd64-installer.exe` produced by `project.nsi`).
3. **macOS visual assets:** Regenerate or replace `build/appicon.icon/Assets/wails_icon_vector.svg`, `build/darwin/dmg-background.png`, and `build/darwin/dmg-file-icon.{png,icns}` (still contain default Wails artwork) on macOS before shipping a macOS `.dmg` or Icon Composer asset catalog.
4. **Cross-platform CI & release verification:** Add macOS and Linux build/test/package jobs (and `golangci-lint`/`pnpm lint`) to `.github/workflows/release.yml` when ready to release outside Windows.
5. **Unused template scaffolds:** Decide whether to remove or retain `build/android/` (still contains `com.wails.app` / `Wails App`), `build/ios/` (`icon.png` is a text placeholder), and `build/docker/Dockerfile.server`.
6. **Repository dev tooling & Git history:** Confirm retention of tracked dev tooling (`webreel.config.json`, `webreel` devDependency, `.agents/`, `.claude/`, `skills-lock.json`); decide whether to rewrite Git history if pre-redaction Phase 1 doc paths should not appear in public commit history.
7. **Product metadata & UX polish:** No separate company/domain/contact info was invented (currently `Fretless` / `com.fretless.app`). Decide whether to add an About dialog/section (e.g., showing version and license link) and whether to keep the `AppHeader` `"Connected"` badge as-is.

---

## 7. Release Blockers

- **Windows `amd64` (`v0.1.0`, unsigned):** No code, branding, build, or security blockers remain within the audit scope. Running online CVE scans (`govulncheck`, `pnpm audit`) and verifying the CI-built NSIS installer + live WASAPI audio on a clean Windows machine are recommended before tagging `v0.1.0`.
- **macOS / Linux:** Not yet verified end-to-end; macOS `.dmg`/Icon Composer artwork still carries Wails branding and neither platform has been built or runtime-tested.

---

## 8. Final Verdict

**Ready with known limitations** *(scoped to Windows `amd64` `v0.1.0`)*
