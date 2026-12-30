---
title: Phase 5 — Native Audio Detection & DSP
version: "1.0"
date_created: "2026-12-30"
last_updated: "2026-12-30"
owner: "Fretless Engineering"
tags: [audio, dsp, yin, malgo, pitch-detection, wails-v3, events, react, fretboard, phase-5]
---

# Introduction

This specification defines the complete, implementation-ready contract for **Phase 5 — Native Audio Detection & DSP** of **Fretless**, a desktop-first, local-only, dark-mode-only guitar scale and fretboard learning application. Building on the verified Phase 1 Wails v3 foundation, Phase 2 domain/SQLite/Settings architecture, Phase 3 Scale Explorer & centralized SVG fretboard engine, and Phase 4 Pattern & Fretboard Trainers + Dashboard, Phase 5 delivers five cohesive capabilities:

1. **Pure-Go acoustic/DSP domain (`internal/domain/audio`):** `PitchEstimator` interface, time-domain `YINEstimator` with parabolic interpolation, `DCBlocker`, 2nd-order Butterworth HPF/LPF `BiquadFilter`, `RMSMeter`, hysteresis `NoiseGate`, `StabilityFilter`, structured `AudioError`/`AudioErrorCode` wrapping `domain.ErrAudioUnavailable`, Go benchmarks (`testing.B`), and zero-allocation checks (`testing.AllocsPerRun == 0`).
2. **Native audio capture infrastructure (`internal/infrastructure/audio`):** Lock-free power-of-2 single-producer single-consumer (SPSC) `Float32RingBuffer` (pure Go using `sync/atomic`, testable without audio hardware under `-race`), `MalgoEngine` + `MalgoStream` isolating `github.com/gen2brain/malgo` (`FormatF32`, native `44100`/`48000` Hz preference, `Stop` callback + atomic frame heartbeat), CGO build transition (`Taskfile.yml` and `build/windows/Taskfile.yml` to `CGO_ENABLED=1`), and macOS `NSMicrophoneUsageDescription` declarations in `build/darwin/Info.plist` and `build/darwin/Info.dev.plist`.
3. **Application orchestration (`internal/application/audio`):** Consumer-owned ports, `ChannelExtractor` reusing `settings.ChannelMode` (`auto` with hysteresis, `left`, `right`, `mono_mix`), dedicated zero-allocation steady-state DSP worker goroutine (`N=2048`, `H=512`), `750 ms` frame heartbeat disconnect watchdog, lock-free `atomic.Pointer` context and settings hot-reload (hot-applying threshold, A4 reference, channel mode, tuning, fret count, and accidental preference; restarting the stream only when `inputDeviceId` changes), `domain/music` pitch and multi-fret projection (`FreqToMIDI`, `LocationsForPitch`, optional `StringRange` filter, optional `ScaleInstance` membership/degree/spelling), and `20–30 Hz` throttled/deduplicated event emission.
4. **Wails v3 delivery (`internal/delivery/wails` & `main.go`):** Cohesive `AudioService` (5 RPC methods: `ListInputDevices`, `StartDetection`, `StopDetection`, `UpdateDetectionContext`, `GetStatus`, plus `ServiceShutdown`), typed custom events (`audio:pitch`, `audio:level`, `audio:status`) registered in `events.go`, `AudioError`/`domain.ErrAudioUnavailable` translation in `errors.go`, settings-change notification hook wired in `main.go`, service registration **after** `SettingsService` so Wails v3 reverse shutdown stops audio before SQLite closes, and regenerated TypeScript bindings (`wails3 generate bindings -ts -i -clean`).
5. **Frontend modules & cleanup:** `features/audio-detection/` (Chromatic default with one-click scale-comparison toggle seeded from `useScaleSelectionStore`, reusing `ScaleSelector`/`KeySelector` from `@features/scale-explorer`, `StringRange` filter, all plausible `(string, fret)` locations, auto-stop on unmount), additive `FretboardDetectedLayer` upgrades (filled note circle + label + reduced-motion-safe pulse/ring on empty/out-of-scale frets while preserving `React.memo` isolation), `Settings → Audio` enabled device selector + Refresh + **"Test Input / Stop Test"** live dBFS meter with threshold marker (auto-stops on unmount), `MainLayout.tsx` routing, and removal of unused `PlaceholderModuleView.tsx` + updated `App.test.tsx`.

This document is structured for unambiguous consumption by both human developers and Generative AI coding agents.

---

## 1. Purpose & Scope

### 1.1 Purpose

Deliver reliable, low-latency, cross-platform **monophonic single-note guitar audio detection** natively in Go via `malgo` and pure-Go YIN DSP, mapping validated sounding pitches to **all plausible `(string, fret)` locations** on Fretless's centralized dark-only SVG fretboard — without WebView `getUserMedia` quirks, without React-side DSP or music theory math, and without guessing a unique physical fret.

### 1.2 Phase Numbering Reconciliation

> **Doc-vs-Phase Drift Notice:** [Software Architecture Specification](../architecture.md) §10 and [Audio Processing & Pitch Detection Architecture](../audio-processing.md) number the Wails v3 scaffold as **Phase 0**, Domain/SQLite/Settings as **Phase 1**, Scale Explorer & SVG Fretboard as **Phase 2**, Trainers + Dashboard as **Phase 3**, and Native Audio Detection & DSP as **Phase 4** (sub-phases 4.1–4.5). Because [Phase 1 — Initial Development Setup](./phase-1-initial-development.md) shifted `docs/phases/` numbering by `+1`, **this document (`docs/phases/phase-5-audio-detection.md`) corresponds strictly to `docs/architecture.md` §10 "Phase 4 — Native Audio Detection & DSP" and `docs/audio-processing.md` sub-phases 4.1–4.5.**

| `docs/phases/` File | `docs/architecture.md` §10 Phase | Scope Summary |
| :--- | :--- | :--- |
| `phase-1-initial-development.md` | Phase 0 | Wails v3 scaffold, tooling, dark-only shell, `SystemService` (Complete) |
| `phase-2-domain-sqlite-settings.md` | Phase 1 | `internal/domain/music`, `modernc.org/sqlite` + `001_initial.sql`, `SettingsService` + Settings UI (Complete) |
| `phase-3-scale-explorer-fretboard.md` | Phase 2 | `ScaleService`, `002_study_history.sql`, `useScaleSelectionStore`, `shared/fretboard/` SVG instrument, Scale Explorer UI (Complete) |
| `phase-4-trainers-and-dashboard.md` | Phase 3 | `internal/domain/practice`, `003_practice.sql`, `PracticeService`, `DashboardService`, Pattern Trainer, Fretboard Trainer, Dashboard (Complete) |
| **`phase-5-audio-detection.md`** | **Phase 4 (4.1–4.5)** | **`internal/domain/audio` (YIN DSP), `internal/infrastructure/audio` (`malgo` + SPSC ring buffer), `internal/application/audio`, `AudioService`, `audio:*` events, `AudioDetectionView`, Settings live input test (This Spec)** |

### 1.3 Confirmed Architectural Decisions

All product ambiguities were explicitly confirmed by the user, and codebase-driven decisions were validated directly against repository source files:

| # | Decision | Confirmed Choice | Rationale |
| :---: | :--- | :--- | :--- |
| **A1** | **Pitch estimator scope (`internal/domain/audio`)** | Implement **YIN only** behind a minimal `PitchEstimator` interface, accompanied by `testing.B` benchmarks and `testing.AllocsPerRun == 0` checks. Defer MPM and YinFFT unless benchmarks or real-guitar WAV fixtures warrant them. | Matches [audio-processing.md](../audio-processing.md) §6.1, keeps Phase 5 focused and pure-Go stdlib-only, and leaves a clean swap point behind `PitchEstimator`. |
| **A2** | **Capture lifecycle on navigation** | **Auto-stop capture** on unmount/navigation away from `AudioDetectionView` (and from `Settings → Audio` Test Input mode). Expose `AudioService.GetStatus()` so views sync cleanly on mount. | Prevents leaking open WASAPI/CoreAudio/PulseAudio handles when switching to trainers/explorer, avoids a global audio store, and keeps resource ownership deterministic. |
| **A3** | **`Settings → Audio` live input metering** | Enable the **Input device** dropdown + **Refresh** button **and** add a **"Test Input / Stop Test"** toggle driving the live dBFS meter, clipping badge, and visual marker for `detectionThreshold` directly inside `AudioSection.tsx` (auto-stops on unmount). | Lets users calibrate their noise gate and verify USB interface routing before leaving Settings. |
| **A4** | **Scale filter default & `FretboardDetectedLayer` visuals** | Default Audio Detection scale filter to **Off (Chromatic)** with a one-click toggle seeded from `useScaleSelectionStore` (`scaleId`/`rootKey`, reusing `ScaleSelector`/`KeySelector` from `@features/scale-explorer`). Extend `FretboardDetectedLayer` additively to render a **filled note marker + label + reduced-motion-safe pulse/ring** when no underlying scale note exists, preserving `React.memo` isolation. | Makes Chromatic detection work immediately without requiring a scale, makes empty/out-of-scale fret hits legible, and avoids mutating static neck/note layers. |
| **A5** | **Live settings hot-reload & placeholder cleanup** | When `settings:updated` fires while listening, **hot-apply non-hardware settings** (`detectionThreshold`, `referenceA4Hz`, `channelMode`, `tuningId`, `fretCount`, `preferredAccidental`) atomically to the running DSP worker; restart the capture stream **only** if `inputDeviceId` changes. Remove unused `PlaceholderModuleView.tsx` and update `App.test.tsx`. | Eliminates jarring stream restarts on threshold/A4/tuning tweaks while guaranteeing clean device switching and zero dead placeholder code. |
| **D1** | **Zero new SQLite migrations** | Reuse existing `app_settings` audio columns in `001_initial.sql`, `internal/domain/settings/settings.go`, and `settings_repo.go`. | All 5 fields (`InputDeviceID`, `InputDeviceName`, `ChannelMode`, `DetectionThreshold`, `ReferenceA4Hz`) are already migrated, validated, and persisted. |
| **D2** | **Zero `ChannelMode` duplication** | Do **not** redefine `ChannelMode` in `internal/domain/audio`. Reuse `internal/domain/settings.ChannelMode` inside `internal/application/audio` (`ChannelExtractor`). | Prevents duplicate enums across domain packages while keeping `internal/domain/audio` zero-dependency (Go stdlib only). |
| **D3** | **CGO build transition & hardware isolation** | Add `github.com/gen2brain/malgo` to `go.mod`, switch desktop builds in `Taskfile.yml` and `build/windows/Taskfile.yml` to `CGO_ENABLED=1`, and add `NSMicrophoneUsageDescription` to `build/darwin/Info.plist` & `Info.dev.plist`. Isolate `malgo` strictly inside `internal/infrastructure/audio/`. | Matches [AGENTS.md](../../AGENTS.md) and ensures `internal/domain/...`, `internal/application/...`, and `internal/infrastructure/sqlite/...` compile and pass tests without audio hardware. |
| **D4** | **Single source of truth & `unsafe`-free PCM decoding** | Keep `internal/domain/audio` purely acoustic (`FrequencyHz`, `Confidence`, `Stability`, `Voiced`). Perform Hz→MIDI/cents, spelling, octave, and multi-fretboard mapping inside `internal/application/audio` using `internal/domain/music`. Decode little-endian `float32` callback bytes via `math.Float32frombits(binary.LittleEndian.Uint32(...))` instead of `unsafe`. | Honors music-theory single-source-of-truth invariants and satisfies `.golangci.yml` `gosec` rules cleanly with zero `unsafe` casts. |

### 1.4 Explicitly In Scope

- `go.mod` / `go.sum`: add `github.com/gen2brain/malgo`.
- `Taskfile.yml`, `build/windows/Taskfile.yml`: enable `CGO_ENABLED=1` for desktop builds (while keeping `build:server` / pure-Go unit tests unaffected).
- `build/darwin/Info.plist`, `build/darwin/Info.dev.plist`: add `NSMicrophoneUsageDescription`.
- `internal/domain/audio/`: pure-Go acoustic value types, `AudioError`/`AudioErrorCode` wrapping `domain.ErrAudioUnavailable`, `DCBlocker`, `BiquadFilter` (HPF + LPF), `RMSMeter`, hysteresis `NoiseGate`, `PitchEstimator` interface, `YINEstimator` with parabolic interpolation, `StabilityFilter`, unit tests, `testing.B` benchmarks, and `testing.AllocsPerRun == 0` checks.
- `internal/infrastructure/audio/`: lock-free SPSC `Float32RingBuffer` (pure Go + `-race` tests), `MalgoEngine`, `MalgoStream`, device ID hex encoding/decoding, `Stop` callback + atomic frame heartbeat, optional `//go:build audio_hardware` manual smoke test.
- `internal/application/audio/`: consumer-owned ports, `ChannelExtractor` (reusing `settings.ChannelMode`), DSP worker goroutine (`N=2048`, `H=512`), `750 ms` disconnect heartbeat watchdog, `FallbackDeviceName` matching, `atomic.Pointer` `DetectionContext` & `RuntimeDSPConfig`, `domain/music` multi-fret projection, `20–30 Hz` event throttler/deduplicator, `OnSettingsUpdated` hot-reload, unit/integration tests with fake ports.
- `internal/delivery/wails/`: `audio_dto.go`, `audio_service.go` (5 RPC methods + `ServiceShutdown`), `events.go` (register and emit `audio:pitch`, `audio:level`, `audio:status`, plus settings-updated observer hook), `errors.go` (translate `*domainaudio.AudioError` & `domain.ErrAudioUnavailable`), `audio_service_test.go`, `main.go` wiring (register `AudioService` **after** `SettingsService`), and regenerated bindings (`wails3 generate bindings -ts -i -clean`).
- `frontend/src/shared/fretboard/`: additive `DetectedFretMarker` fields (`noteName?`, `degree?`, `hasUnderlyingNote?`), upgraded `FretboardDetectedLayer.tsx` (filled marker + label on empty/out-of-scale frets, non-color ring styles, reduced-motion-safe animation), updated `Fretboard.test.tsx`.
- `frontend/src/shared/styles/global.css`: reduced-motion-safe CSS keyframe for detected note outline pulse.
- `frontend/src/features/audio-detection/`: `index.ts`, `api/audioApi.ts`, `hooks/useAudioDetection.ts`, components (`AudioDetectionView`, `DeviceControlBar`, `InputLevelMeter`, `DetectedPitchCard`, `ScaleContextBar`, `StringRangeFilter`, `AudioStatusBanner`), `AudioDetectionView.test.tsx`.
- `frontend/src/features/settings/`: `api/settingsAudioApi.ts`, `hooks/useSettingsAudio.ts`, updated `AudioSection.tsx`, `SettingsView.tsx`, and `SettingsView.test.tsx`.
- `frontend/src/app/`: route `"audio-detection"` to `<AudioDetectionView />` in `MainLayout.tsx`, delete `PlaceholderModuleView.tsx`, and update `App.test.tsx`.

### 1.5 Explicitly Out of Scope (Non-Goals)

Do **not** implement any of the following in Phase 5:

- Polyphonic chord recognition or simultaneous multi-string detection.
- Guessing or claiming a single unique physical `(string, fret)` from monophonic pitch alone.
- MPM, YinFFT, pYIN HMM/Viterbi, or neural/ML pitch estimators (deferred; `PitchEstimator` interface keeps the seam open per **A1**).
- Audio effects processing, amp simulation, recording, playback, or DAW features.
- New SQLite migrations (all `AudioSettings` columns already exist in `001_initial.sql` per **D1**).
- Adaptive `N=4096` windowing for bass (`E1`) or 7-string (`B1`) tunings (deferred future enhancement).
- Multi-channel studio routing beyond 2 input channels (`>2` inputs downmix/select channels 1–2).
- Automatic background USB hot-plug polling or silent auto-reconnect after unplug.
- Audio-assisted grading inside Pattern Trainer or Fretboard Trainer.
- Dedicated chromatic strobe/needle tuner screen.
- React-side DSP math, `getUserMedia` / Web Audio capture, or music theory calculations.
- Light mode, light-mode CSS tokens, or theme toggles.

### 1.6 Intended Audience & Verified Phase 4 Baseline

- **Audience:** Solo developer and AI coding agents implementing Phase 5 natively on Windows 11 (`windows/amd64`) using Windows PowerShell `5.1+`.
- **Verified Phase 4 Baseline (checked directly in repo/shell):**
  - Go `go1.27.5 windows/amd64` (`module fretless`, `go 1.27` in [`go.mod`](../../go.mod)).
  - Native C toolchain: MinGW-w64 `gcc.exe 16.2.0` on `PATH`; `go env CGO_ENABLED CC` → `1`, `gcc`.
  - Wails CLI: `wails3 v3.2.0` (`github.com/wailsapp/wails/v3 v3.2.0`).
  - Linter: `golangci-lint v2.16.0` ([`.golangci.yml`](../../.golangci.yml)).
  - Persistence: `modernc.org/sqlite v1.64.0` (pure-Go WAL mode; zero `malgo` yet).
  - Frontend ([`frontend/package.json`](../../frontend/package.json)): `react ^18.2.0`, `react-dom ^18.2.0`, `typescript ^5.2.2`, `vite ^8.2.4`, `tailwindcss ^4.3.5`, `zustand ^5.1.1`, `vitest ^5.1.2`, `@wailsio/runtime 3.2.0`, `eslint ^10.17.0`, `typescript-eslint ^8.79.0`.
  - Audio docs reference: [docs/audio-processing.md](../audio-processing.md) (detailed acoustics/DSP rationale and external references).

---

## 2. Definitions & Phase 4 Reusable Baseline

### 2.1 Existing Phase 1–4 Assets to Reuse or Minimally Extend

| Asset Path | Current Role | Phase 5 Reuse / Modification |
| :--- | :--- | :--- |
| [`main.go`](../../main.go) | Explicit DI composition root registering `SettingsService` first. | Construct `MalgoEngine`, `audio.UseCases`, settings-updated observer fan-out, and `AudioService`; register `AudioService` **after** `SettingsService` so reverse shutdown stops audio before SQLite closes. |
| [`go.mod`](../../go.mod) | Contains `wails/v3 v3.2.0` and `modernc.org/sqlite v1.64.0`. | Add `github.com/gen2brain/malgo` (CGO wrapper around vendored `miniaudio.h`). |
| [`Taskfile.yml`](../../Taskfile.yml) & [`build/windows/Taskfile.yml`](../../build/windows/Taskfile.yml) | Currently hardcode/default `CGO_ENABLED: "0"`. | Switch desktop `build` task to `CGO_ENABLED: "1"` (keeping pure-Go package unit tests hardware-free). |
| [`build/darwin/Info.plist`](../../build/darwin/Info.plist) & [`build/darwin/Info.dev.plist`](../../build/darwin/Info.dev.plist) | macOS bundle metadata (missing microphone usage string). | Add `NSMicrophoneUsageDescription` key and clear user-facing rationale string. |
| [`internal/domain/errors.go`](../../internal/domain/errors.go) | Already defines `ErrAudioUnavailable`. | **Reuse unchanged**; `audio.AudioError` wraps it via `Unwrap()`. |
| [`internal/domain/music/pitch.go`](../../internal/domain/music/pitch.go) | `DefaultReferenceA4Hz`, `FreqToMIDI`, `CentsOffset`, `FormatPitchClass`, `SpelledOctave`, `ParseSpelledNote`. | **Reuse unchanged** inside `application/audio` for Hz→MIDI/cents and note labeling. |
| [`internal/domain/music/fretboard.go`](../../internal/domain/music/fretboard.go) | `InstrumentConfig`, `StringRange.Validate`, `FretRange.Validate`, `LocationsForPitch`, `InlayFrets`. | **Reuse unchanged** to compute all plausible `(string, fret)` locations and validate user `StringRange`. |
| [`internal/domain/music/scale.go`](../../internal/domain/music/scale.go) | `ScaleInstance.ContainsPitchClass`, `DegreeOf`, `NoteOf`. | **Reuse unchanged** when optional scale comparison is active. |
| [`internal/domain/music/catalog.go`](../../internal/domain/music/catalog.go) | `GetTuning`, `InstantiateScale`, `ListScales`. | **Reuse unchanged** via `application/audio`'s `MusicCatalog` port. |
| [`internal/domain/settings/settings.go`](../../internal/domain/settings/settings.go) | `ChannelMode` (`auto\|left\|right\|mono_mix`), `AudioSettings` (all 5 fields + validation bounds). | **Reuse unchanged** (no duplicate `ChannelMode` in `domain/audio`). |
| [`internal/infrastructure/sqlite/migrations/001_initial.sql`](../../internal/infrastructure/sqlite/migrations/001_initial.sql) & [`settings_repo.go`](../../internal/infrastructure/sqlite/settings_repo.go) | Persists & validates all 5 `AudioSettings` columns. | **Reuse unchanged**; zero new SQLite migrations needed. |
| [`internal/delivery/wails/events.go`](../../internal/delivery/wails/events.go) | `RegisterEvents()` + mutex-guarded `EventEmitter` (`settings:updated`). | **Extend** to register and emit `audio:pitch`, `audio:level`, `audio:status`, and add an optional settings-updated observer hook. |
| [`internal/delivery/wails/errors.go`](../../internal/delivery/wails/errors.go) | `translateError(err)` (currently omits `ErrAudioUnavailable`). | **Extend** to translate `*domainaudio.AudioError` and `domain.ErrAudioUnavailable`. |
| [`internal/delivery/wails/scale_dto.go`](../../internal/delivery/wails/scale_dto.go) & [`practice_dto.go`](../../internal/delivery/wails/practice_dto.go) | Defines `FretLocationDTO`, `StringSpecDTO`, `FretRangeDTO`, `StringRangeDTO`. | **Reuse unchanged** in `audio_dto.go`. |
| [`frontend/src/shared/wails/useWailsEvent.ts`](../../frontend/src/shared/wails/useWailsEvent.ts) | Wraps `@wailsio/runtime` `Events.On` with automatic `unsubscribe()` cleanup. | **Reuse unchanged** for `audio:pitch`, `audio:level`, and `audio:status`. |
| [`frontend/src/shared/fretboard/FretboardDetectedLayer.tsx`](../../frontend/src/shared/fretboard/FretboardDetectedLayer.tsx) | `React.memo`-isolated hollow circle overlay (`fill="none"`). | **Extend additively** with filled marker + label + reduced-motion-safe animation when `hasUnderlyingNote === false` (or empty board). |
| [`frontend/src/shared/fretboard/FretboardNeckLayer.tsx`](../../frontend/src/shared/fretboard/FretboardNeckLayer.tsx) | Renders `active-range-frame` only when **both** `activeFretRange` and `activeStringRange` are provided (line 157). | **Reuse unchanged**; pass `activeFretRange={{ min: 0, max: fretCount }}` alongside `activeStringRange` when filtering strings in Audio Detection. |
| [`frontend/src/features/scale-explorer/index.ts`](../../frontend/src/features/scale-explorer/index.ts) | Re-exports `ScaleSelector`, `KeySelector`, and option types. | **Reuse** inside `features/audio-detection/` via `@features/scale-explorer`. |
| [`frontend/src/features/settings/components/AudioSection.tsx`](../../frontend/src/features/settings/components/AudioSection.tsx) | Has disabled `Input device` select and `-- dBFS` placeholder bar. | **Update** with live device selector, Refresh button, **"Test Input / Stop Test"** toggle, live dBFS meter, clipping badge, and threshold marker. |
| [`frontend/src/app/MainLayout.tsx`](../../frontend/src/app/MainLayout.tsx) & [`PlaceholderModuleView.tsx`](../../frontend/src/app/PlaceholderModuleView.tsx) | Routes `"audio-detection"` to `PlaceholderModuleView`. | **Update** `MainLayout.tsx` to route `<AudioDetectionView />`; **delete** `PlaceholderModuleView.tsx`; **update** `App.test.tsx`. |
| [`frontend/eslint.config.js`](../../frontend/eslint.config.js) | Strict layer boundaries (`shared/` isolated; zero `@bindings/*` in components). | **Reuse unchanged**; all new Phase 5 files must pass cleanly. |

### 2.2 Definitions & Acronyms

| Term / Acronym | Exact Definition in This Specification |
| :--- | :--- |
| **`f0`** | Fundamental frequency (Hz) — the lowest periodic repetition rate of a vibrating guitar string. |
| **`YIN`** | Time-domain pitch estimation algorithm (de Cheveigné & Kawahara, 2002) using a squared difference function, CMNDF, first-dip absolute thresholding, and parabolic interpolation. |
| **`CMNDF`** | Cumulative Mean Normalized Difference Function $d'(\tau) \in [0, 1+]$; `0` indicates perfect periodicity at lag $\tau$. |
| **`SPSC`** | Single-Producer Single-Consumer lock-free ring buffer (producer: `malgo` callback; consumer: DSP worker goroutine). |
| **`RMS`** | Root Mean Square signal amplitude $\sqrt{\frac{1}{M}\sum x_i^2}$ computed on pre-filter mono samples. |
| **`dBFS`** | Decibels relative to Full Scale (`20 * log10(rms)`); `0 dBFS` is full-scale float `1.0`, silence floors to `-100.0 dBFS`. |
| **`WASAPI`** | Windows Audio Session API (shared mode default in `miniaudio` on Windows). |
| **`CGO`** | Go's C foreign-function bridge required by `github.com/gen2brain/malgo` (`miniaudio`). |
| **`Sounding Pitch`** | Actual acoustic pitch (`E2 = MIDI 40 ≈ 82.41 Hz`), one octave lower than standard written guitar treble clef. |
| **`Pitch-Location Honesty`** | Product invariant requiring `CandidateLocations` to contain **every** valid `(string, fret)` matching `NearestMIDI` within `InstrumentConfig` (and optional `StringRange`). |
| **`ChannelMode`** | `settings.ChannelMode`: `"auto"` \| `"left"` \| `"right"` \| `"mono_mix"`. |
| **`AudioErrorCode`** | Stable machine-readable error code attached to `audio.AudioError` (`no_devices`, `device_not_found`, `device_disconnected`, `device_busy`, `permission_denied`, `unsupported_format`, `stream_failed`). |
| **`StabilityFilter`** | Temporal state machine smoothing continuous Hz, rejecting attack transients and dead notes, and computing `Stability ∈ [0, 1]`. |

---

## 3. Requirements, Constraints & Guidelines

### 3.1 Functional & Architectural Requirements

#### Pure-Go Acoustic & DSP Domain (`internal/domain/audio`)
- **REQ-001 (Core Types & Structured Error):** Define `AudioStatus` (`idle` \| `listening` \| `error`), `AudioErrorCode`, `AudioError` (implements `Error() string` and `Unwrap() error` returning `domain.ErrAudioUnavailable`), `AudioFrame`, `PitchEstimate` (`FrequencyHz`, `Confidence`, `Voiced`), `DetectedPitch` (`FrequencyHz`, `NearestMIDI`, `Cents`, `Confidence`, `Stability`, `Timestamp`), and `AudioLevel` (`RMS`, `DB`, `Clipped`). Import Go stdlib and `fretless/internal/domain` **only** (zero music, settings, Wails, SQL, or `malgo` imports).
- **REQ-002 (DC Blocker):** Implement stateful single-pole `DCBlocker` ($y[n] = x[n] - x[n-1] + R \cdot y[n-1]$, default $R = 0.995$) with `ProcessInPlace(samples []float32)` and `Reset()`.
- **REQ-003 (Band-Limiting Butterworth Biquads):** Implement 2nd-order Butterworth IIR `BiquadFilter` with `NewHighPassFilter(sampleRate float64, cutoffHz float64)` (~`55 Hz` default) and `NewLowPassFilter(sampleRate float64, cutoffHz float64)` (~`1600 Hz` default), `ProcessInPlace(samples []float32)`, and `Reset()`. Must apply sequentially to **incoming hop samples** (preserving filter state across hops), never re-filtering the entire overlapping analysis window.
- **REQ-004 (RMS Meter & Clipping Detector):** Implement `ComputeAudioLevel(samples []float32) AudioLevel` on **pre-filter** mono hop samples:
  - `RMS`: $\sqrt{\text{mean}(x^2)}$ (`0` on empty slice).
  - `DB`: `20 * math.Log10(rms)`, floored at `-100.0` when `rms <= 1e-5`.
  - `Clipped`: `true` if any `|x[i]| >= 0.99`.
- **REQ-005 (Hysteresis Noise Gate):** Implement `NoiseGate` with `OpenDB` (default `-45.0 dBFS`, dynamically updatable) and `CloseMarginDB` (default `5.0 dB`, so close threshold = `OpenDB - 5.0`). Exposes `Update(db float64) bool` and `Reset()` with zero chatter at the boundary.
- **REQ-006 (`PitchEstimator` Interface & `YINEstimator`):**
  - Define minimal single-method interface: `type PitchEstimator interface { Estimate(samples []float32, sampleRate int) PitchEstimate }`.
  - Implement `YINEstimator` configured with `WindowSize` (`2048`), `IntegrationWindow` (`1024`), `MinFreqHz` (`60.0`), `MaxFreqHz` (`1400.0`), `Threshold` (`0.12`), and dynamic `sampleRate` support (never hardcode `44100`).
  - Pre-allocate `diffBuf` and `cmndfBuf` once at construction (sizing for `maxLag` derived from `minFreqHz` and max supported sample rate, or resizing only if a higher sample rate is supplied once at stream start) so steady-state `Estimate` allocates **`0` bytes/op** (`testing.AllocsPerRun == 0`).
  - Select the **first local minimum** below `Threshold` (advancing while `d'[tau+1] < d'[tau]`), refine `tau` with parabolic interpolation guarded against near-zero denominator (`|denom| < 1e-12`) and clamped to `|delta| <= 0.5`, compute `FrequencyHz = float64(sampleRate) / refinedTau`, and `Confidence = clamp(1.0 - cmndf[tauBest], 0.0, 1.0)`.
  - If no dip falls below `Threshold`, return `Voiced: false` (optionally with best low confidence, never a forced lock).
- **REQ-007 (Temporal `StabilityFilter`):** Implement state machine `Silent` → `AttackOrUnstable` → `Locked` → `DecayHold` → `Silent` operating in continuous **Hz** space:
  - Configurable parameters (sensible defaults): `MinConfidence = 0.80`, `ConfirmHops = 2` (range `2–3`), `MedianWindow = 3`, `OnsetJumpDB = 6.0`, `DecayHoldHops = 3`, `MaxSpreadCents = 35.0`, `BoundaryHysteresisCents = 8.0`.
  - On RMS rise `>= OnsetJumpDB` within a hop (or large pitch jump `> 75 cents`), reset median/confirmation history and enter `AttackOrUnstable` so rapid note changes do not smear prior pitches.
  - When `ConfirmHops` consecutive voiced frames agree within tolerance, transition to `Locked`, smooth frequency using a 3-frame rolling median (zero heap allocation via fixed-size ring array), and compute `Stability = clamp(1.0 - stdDevCents/MaxSpreadCents, 0.0, 1.0)`.
  - Expose `SemitoneHysteresis(exactMIDI float64, prevMIDI uint8, hasPrev bool) uint8` (or equivalent method) keeping discrete MIDI locked until fractional MIDI crosses `±(50 + BoundaryHysteresisCents)` cents past `prevMIDI`.
  - Drop cleanly to `Silent` when gate closes or `DecayHoldHops` expires.
  - Allocate `0` bytes/op in steady-state `Process(...)`.

#### Native Audio Infrastructure & Build (`internal/infrastructure/audio`, Build Config)
- **REQ-008 (Lock-Free SPSC `Float32RingBuffer`):** Implement `internal/infrastructure/audio/ring_buffer.go` (pure Go, no `malgo` imports, no CGO required to test):
  - Capacity rounded up to a power of two (default stream buffer: `32768` interleaved `float32` slots = `16384` stereo frames ≈ `371 ms` at `44.1 kHz`, ~`128 KB`).
  - Uses `atomic.Uint64` `writeIdx` and `readIdx` with zero mutexes.
  - On overrun (insufficient free space for incoming chunk), **never block**: drop the incoming chunk (or keep buffer consistent), increment an atomic `overruns` counter, and return the dropped flag so the DSP worker can reset filter/median state on overrun detection.
  - Provide `Write(samples []float32) bool`, `Read(dst []float32) int`, `Available() int`, `TakeOverruns() uint64`, and `Reset()`.
- **REQ-009 (`MalgoEngine` & `MalgoStream`):** Isolate `github.com/gen2brain/malgo` strictly inside `internal/infrastructure/audio/malgo_engine.go`:
  - Maintain one long-lived `malgo.Context` (lazily initialized on first audio operation or constructed explicitly), freed exactly once on `Close()` **after** any active `malgo.Device` is uninitialized.
  - `ListInputDevices()` calls `ctx.Devices(malgo.Capture)` and `ctx.DeviceInfo(malgo.Capture, info.ID, malgo.Shared)` to populate ID (hex-encoded `malgo.DeviceID`), Name, `IsDefault`, `MaxChannels`, and `SupportedRates`.
  - `OpenStream(req)` requests `malgo.FormatF32`, prefers native rate in `{44100, 48000}` else `44100`, captures native channel count clamped to `1` or `2` (for `>2`-channel studio devices request downmix/selection of 2 channels), and retries **once** with `SampleRate: 0` (backend default) if init fails with format error.
  - **`Data` callback real-time rules:** Zero heap allocations, zero mutexes, zero logging, zero Wails calls, zero `device.Stop()`/`Uninit()`. Decode little-endian PCM `float32` bytes into a **pre-allocated** scratch slice owned by `MalgoStream` using `math.Float32frombits(binary.LittleEndian.Uint32(...))` (no `unsafe`), push into `Float32RingBuffer`, and update `lastFrameUnixNano.Store(time.Now().UnixNano())`.
  - **`Stop` callback deadlock rule:** Set an atomic `stoppedUnexpectedly` flag and perform a non-blocking send to `stopCh` (buffered capacity `1`). Never call `device.Stop()` or `device.Uninit()` inside callbacks.
  - Map `malgo`/init errors conservatively to structured `*domainaudio.AudioError` codes (`no_devices`, `device_not_found`, `device_busy`, `permission_denied`, `unsupported_format`, `stream_failed`).
- **REQ-010 (CGO Build Transition):** Update `Taskfile.yml` and `build/windows/Taskfile.yml` so desktop builds compile with `CGO_ENABLED=1` (matching [AGENTS.md](../../AGENTS.md)). Keep `internal/domain/...`, `internal/application/...`, and `internal/infrastructure/sqlite/...` free of CGO/hardware imports so they run in headless environments.
- **REQ-011 (macOS Microphone Permission):** Add `NSMicrophoneUsageDescription` to both `build/darwin/Info.plist` and `build/darwin/Info.dev.plist` explaining that Fretless captures monophonic guitar audio locally to detect played notes and display matching fretboard locations.

#### Application Orchestration (`internal/application/audio`)
- **REQ-012 (Consumer-Owned Ports & `ChannelExtractor`):**
  - Define small interfaces in `internal/application/audio/ports.go`: `AudioCapturePort` (`ListInputDevices`, `OpenStream`, `Close`), `AudioStream` (`SampleRate`, `Channels`, `Read`, `TakeOverruns`, `LastFrameUnixNano`, `StoppedCh`, `Close`), `EventEmitter` (`EmitPitch`, `EmitLevel`, `EmitStatus`), `SettingsReader` (`GetSettings`), and `MusicCatalog` (`GetTuning`, `InstantiateScale`).
  - Implement `ChannelExtractor` consuming `domainsettings.ChannelMode`:
    - Mono (`channels == 1`): copy directly.
    - Stereo (`channels >= 2`): `left` = ch 0, `right` = ch 1, `mono_mix` = `(L + R) * 0.5`, `auto` = compare short-term RMS of Left vs. Right with hysteresis (e.g., switch only when the alternate channel exceeds active channel by `> +6 dB` for `>= 4` consecutive hops and stays above noise floor) to avoid sudden flips near silence.
- **REQ-013 (DSP Worker Lifecycle & Disconnect Watchdog):**
  - `UseCases` exposes `ListInputDevices`, `StartDetection`, `StopDetection`, `UpdateDetectionContext`, `GetStatus`, `OnSettingsUpdated`, and `Shutdown`.
  - Protect lifecycle transitions (`StartDetection`, `StopDetection`, `Shutdown`, stream-restarting `OnSettingsUpdated`) with a `sync.Mutex`, `context.CancelFunc`, and `sync.WaitGroup` so concurrent or repeated calls never leak goroutines or race.
  - Run DSP loop with `N = 2048` sliding analysis buffer and `H = 512` hop advance using pre-allocated scratch slices (`hopInterleaved`, `hopMono`, `analysisBuf`, `filteredBuf`).
  - On ring-buffer overrun (`TakeOverruns() > 0`), reset `DCBlocker`, HPF, LPF, and `StabilityFilter` cleanly.
  - **Device matching & reconnect hint:** When `DeviceID == ""`, select OS default capture device. When saved `DeviceID` is missing, attempt exact match against `FallbackDeviceName`; if matched, proceed and emit a non-fatal warning in `DetectionStatus.WarningMsg`. If neither matches, return `*domainaudio.AudioError{Code: ErrCodeDeviceNotFound}`.
  - **Heartbeat watchdog:** Check `LastFrameUnixNano()` periodically while `status == listening`. If either `StoppedCh()` fires unexpectedly or no frames arrive within **`750 ms`**, stop the stream safely outside callbacks, clear active detected note, transition status to `error` (`code: "device_disconnected"`), and emit `audio:status` + cleared `audio:pitch`.
- **REQ-014 (Music-Theory Integration & Pitch-Location Honesty):**
  - Keep immutable `DetectionContext` (`ScaleID`, `RootKey`, `ScaleInstance *music.ScaleInstance`, `StringRange *music.StringRange`) and `RuntimeDSPConfig` (`ThresholdDB`, `ReferenceA4Hz`, `ChannelMode`, `Instrument music.InstrumentConfig`, `PreferredAccidental string`) in `atomic.Pointer` snapshots so updates never block or race with the DSP worker.
  - On each locked frame from `StabilityFilter`:
    - Call `music.FreqToMIDI(music.FrequencyHz(freq), cfg.ReferenceA4Hz)`.
    - Apply `StabilityFilter.SemitoneHysteresis` against previous discrete MIDI note; if hysteresis holds `prevMIDI`, recompute `Cents` relative to `prevMIDI` via `music.CentsOffset` clamped to `[-50, +50]` (or keep `[-58, +58]` capped cleanly to `[-50, +50]` per domain invariant).
    - Compute **all** plausible fretboard locations via `music.LocationsForPitch(cfg.Instrument, nearestMIDI)`; filter strictly to `ctx.StringRange` **only** when the user explicitly sets a `StringRange`.
    - When `ctx.ScaleInstance != nil`: set `ScaleActive = true`, check `ContainsPitchClass(pc)`, attach `MatchedDegree` if in scale, and spell note using `ScaleInstance.NoteOf(pc)` (falling back to `music.FormatPitchClass(pc, cfg.PreferredAccidental)` when outside scale).
    - When `ctx.ScaleInstance == nil` (Chromatic default): set `ScaleActive = false`, `InSelectedScale = false`, `MatchedDegree = nil`, spell note using `music.FormatPitchClass(pc, cfg.PreferredAccidental)`, and compute `Octave = spelled.SpelledOctave(nearestMIDI)`.
- **REQ-015 (Throttled & Deduplicated Event Emission):**
  - `audio:level`: emit at most every **`40 ms` (~25 Hz, strictly `<= 30 Hz`)** while listening, plus one zeroed level event (`RMS: 0, DB: -100, Clipped: false`) on stop.
  - `audio:pitch`: emit immediately when locking onto a new MIDI note or clearing to `Active: false`; otherwise throttle sustained updates to at most every **`40 ms` (~25 Hz, strictly `<= 30 Hz`)** and skip emission when MIDI unchanged, `|deltaCents| < 1.5`, and `|deltaConfidence| < 0.05` and `|deltaStability| < 0.05`.
  - `audio:status`: emit immediately on every status transition (`idle` ↔ `listening` ↔ `error`).
- **REQ-016 (Live Settings Hot-Reload — A5):**
  - When `OnSettingsUpdated(ctx, next domainsettings.AppSettings)` is called:
    - Always rebuild and atomically swap `RuntimeDSPConfig` (`ThresholdDB`, `ReferenceA4Hz`, `ChannelMode`, `Instrument` from `TuningID` + `FretCount`, `PreferredAccidental`) with zero capture glitch.
    - If `status == listening` **and** `next.Audio.InputDeviceID != activeDeviceID` (comparing against the requested device ID, treating empty as default): cleanly restart the capture stream against the newly selected device preserving the active `DetectionContext`. If the restart fails, transition cleanly to `error` and emit `audio:status`.

#### Wails v3 Delivery & Composition Root (`internal/delivery/wails`, `main.go`)
- **REQ-017 (`AudioService` RPC Surface):** Expose 5 bound methods plus `ServiceShutdown()`:
  1. `ListInputDevices() ([]AudioInputDeviceDTO, error)`
  2. `StartDetection(req StartDetectionRequestDTO) (DetectionStatusDTO, error)`
  3. `StopDetection() error` (idempotent when already `idle`)
  4. `UpdateDetectionContext(req DetectionContextDTO) error` (atomic swap without restarting hardware)
  5. `GetStatus() DetectionStatusDTO`
  6. `ServiceShutdown() error` (cancels DSP worker, closes `malgo.Device`, waits WG, frees `malgo.Context`)
- **REQ-018 (Typed Custom Events & Settings Hook):** Register in `internal/delivery/wails/events.go`:
  - `EventAudioPitch = "audio:pitch"` → `PitchDetectedEventDTO`
  - `EventAudioLevel = "audio:level"` → `AudioLevelEventDTO`
  - `EventAudioStatus = "audio:status"` → `AudioStatusEventDTO`
  - Add an optional `SetSettingsObserver(fn func(domainsettings.AppSettings))` on `EventEmitter` (or fan-out wrapper in `main.go`) so `settingsUC.UpdateSettings` / `ResetSettings` notifies `audioUC.OnSettingsUpdated` without coupling `application/settings` to `application/audio`.
- **REQ-019 (Error Translation & Registration Order):**
  - Update `translateError(err)` in `internal/delivery/wails/errors.go` to handle `*domainaudio.AudioError` (returning its clean user-facing `Message` prefixed/mapped safely) and `domain.ErrAudioUnavailable` (returning `"audio input is currently unavailable"`).
  - Register services in `main.go` with `SettingsService` **first** and `AudioService` **after** it (`[settingsService, scaleService, practiceService, dashboardService, audioService, systemService]`) so Wails v3 reverse shutdown always runs `AudioService.ServiceShutdown()` before `SettingsService.ServiceShutdown()` closes SQLite.
- **REQ-020 (Bindings Regeneration):** Run `wails3 generate bindings -ts -i -clean` whenever exported service methods, DTOs, or events change.

#### Frontend Shared Fretboard, Feature Modules & Cleanup
- **REQ-021 (`shared/fretboard/` Additive Upgrades):**
  - Extend `DetectedFretMarker` in `frontend/src/shared/fretboard/types.ts` with optional `noteName?: string`, `degree?: string`, and `hasUnderlyingNote?: boolean`.
  - Update `FretboardDetectedLayer.tsx` (keeping `memo` isolation intact so `FretboardNeckLayer`, `FretboardPositionLayer`, `FretboardNotesLayer`, and `FretboardInteractiveGridLayer` never re-render when `detectedLocations` updates):
    - When `hasUnderlyingNote !== false` (scale note sits underneath): keep the outer animated highlight ring (`strokeWidth={2.5}`, plus subtle CSS pulse disabled under `prefers-reduced-motion: reduce`).
    - When `hasUnderlyingNote === false` (Chromatic mode / empty board or out-of-scale note): render a **filled circle** (`r={layout.noteRadius}`) with `noteName` (or `degree` when provided) label inside **plus** the distinct outer ring (root `#fb8b24` solid double-ring, in-scale `#0f4c5c` fill + `#e36414` solid ring, chromatic `#e36414` ring, outside-scale `#9a031e` dashed ring) so every detected location is unmistakably readable without relying on color alone.
  - Add reduced-motion-safe keyframe `.fretless-detected-ring` in `frontend/src/shared/styles/global.css`.
- **REQ-022 (`features/audio-detection/` Module):**
  - Structure: `index.ts`, `api/audioApi.ts` (only file importing `@bindings/*`), `hooks/useAudioDetection.ts`, `components/{AudioDetectionView,DeviceControlBar,InputLevelMeter,DetectedPitchCard,ScaleContextBar,StringRangeFilter,AudioStatusBanner}.tsx`, `AudioDetectionView.test.tsx`.
  - **Lifecycle (A2):** On mount call `AudioService.ListInputDevices()`, `AudioService.GetStatus()`, and load scale catalog / tuning metadata via `ScaleService` (`ListScales`, `ListRootKeys`) + `useSettingsStore`. Subscribe to `audio:pitch`, `audio:level`, and `audio:status` via `useWailsEvent`. On unmount call `AudioService.StopDetection()` automatically if listening (cleanup must not throw on already-idle state).
  - **Device & Control Bar:** Input device dropdown (persisting/defaulting to `settings.audio.inputDeviceId`), **Refresh** button, **Start Detection / Stop Detection** primary button, active device/sample-rate/channel status pill, and compact playing tip (*"Clean or neck-pickup single notes track best; heavy distortion and reverb reduce confidence."*).
  - **Scale Comparison Default (A4):** Defaults **Off (Chromatic)**. Toggle **"Compare with Scale"** initializes `scaleId`/`rootKey` from `useScaleSelectionStore` and renders `ScaleSelector`/`KeySelector` imported strictly from `@features/scale-explorer`. Toggling or changing scale/key calls `UpdateDetectionContext` without restarting capture.
  - **String Range Filter:** Optional string-range narrowing (`min..max` 1-based strings, default full neck `1..len(strings)`). When narrowed, call `UpdateDetectionContext` and pass **both** `activeFretRange={{ min: 0, max: fretCount }}` **and** `activeStringRange` to `<Fretboard />` so `FretboardNeckLayer.tsx:157` renders the active range frame accurately.
  - **Detected Pitch Readout:** Shows large note name + sounding octave (`E2`, `A3`, etc.), `font-mono` frequency (`Hz`) and signed cents deviation (`+3.2 ¢`), scale-membership badge (`Root` / `In Scale` / `Outside Scale` / `Chromatic` — always text + color), labeled `Confidence` and `Stability` bars/tags (`Stable` / `Settling` / `Weak`), and explicit list of **all plausible `(string, fret)` locations** (e.g., `S1 F0 · S2 F5 · S3 F9 · S4 F14 · S5 F19`).
  - **Input Level & Errors:** Live dBFS meter with clipping badge (`Clipped` in `#9a031e` + text) and visual marker at `settings.audio.detectionThreshold`. Clear actionable error banners for `no_devices`, `permission_denied`, `device_busy`, `device_not_found`, and `device_disconnected` (with Retry/Refresh actions).
- **REQ-023 (`features/settings/` Live Audio Calibration — A3):**
  - Add `frontend/src/features/settings/api/settingsAudioApi.ts` (wraps `AudioService` bindings) and `frontend/src/features/settings/hooks/useSettingsAudio.ts` (manages device list, refresh, `Test Input / Stop Test` state, `useWailsEvent` for `audio:level` & `audio:status`, and auto-stop on unmount). Components **never** import `@bindings/*` directly.
  - Update `AudioSection.tsx`: remove Phase 5 placeholder banner/text, enable `Input device` select with real device list + **Refresh** button (updating both `inputDeviceId` and `inputDeviceName` in draft), enable live **Input level** meter with `dBFS` readout, clipping badge, and visual threshold marker positioned at `value.detectionThreshold`, and add **"Test Input" / "Stop Test"** button.
  - Keep `SettingsView.tsx` save/cancel/reset behavior intact; show an inline note if `Test Input` runs unsaved device changes so the user clearly sees which device is being tested.
- **REQ-024 (`MainLayout.tsx` Routing & `PlaceholderModuleView.tsx` Removal — A5):**
  - Route `"audio-detection"` to `<AudioDetectionView />` in `MainLayout.tsx`.
  - Delete `frontend/src/app/PlaceholderModuleView.tsx`.
  - Update `frontend/src/app/App.test.tsx` to verify `"Audio Detection"` renders `AudioDetectionView` and preserve backend connection header badge tests (`Connecting...` / `Connected` / `Backend Error`) directly via `AppHeader`.
- **REQ-025 (Input Range Honesty):** Audio Detection MUST display all candidate `(string, fret)` locations returned by the backend — never hide or arbitrarily select one location.
- **REQ-026 (Dark-Only Palette & Non-Color State):** Strictly use existing CSS variables from `frontend/src/shared/styles/tokens.css`. Every state (root, in-scale, outside-scale, chromatic, clipped, stable/settling/weak, error) MUST pair color with text, labels, icons, or distinct stroke patterns.
- **REQ-027 (Pure-Go Hardware-Free Package Tests):** `go test ./internal/domain/... ./internal/application/... ./internal/infrastructure/sqlite/... ./internal/delivery/wails/...` and ring-buffer tests in `internal/infrastructure/audio` MUST pass with zero audio hardware attached.

### 3.2 Security & Hygiene Requirements

- **SEC-001 (No `unsafe` PCM Casting):** Decode `malgo` byte slices to `float32` via `math.Float32frombits(binary.LittleEndian.Uint32(...))` inside `MalgoStream`, satisfying `.golangci.yml` `gosec` cleanly.
- **SEC-002 (Error Hygiene):** `AudioService` routes all errors through `translateError(err)` — never leaking raw driver pointers, OS paths, or stack traces.
- **SEC-003 (Input Validation):** Validate `deviceId` length (`<= 512`), `fallbackDeviceName` length (`<= 256`), `scaleId`/`rootKey` pairs, and `StringRange` bounds on the Go backend.
- **SEC-004 (Local-Only Audio Privacy):** Audio samples remain strictly in process memory (`Float32RingBuffer` + scratch buffers). Zero disk recording, zero network transmission, zero telemetry.
- **SEC-005 (Bounded Memory & Buffers):** Cap ring buffer (`32768` floats ≈ `128 KB`) and scratch buffers to fixed sizes allocated at stream open.

### 3.3 Constraints

- **CON-001 (`internal/domain/audio` Purity):** Imports Go stdlib and `fretless/internal/domain` **only** (zero `music`, `settings`, `wails`, `sql`, or `malgo`).
- **CON-002 (`malgo` Isolation):** `github.com/gen2brain/malgo` is imported **only** inside `internal/infrastructure/audio/`.
- **CON-003 (Real-Time Callback Discipline):** Zero allocations, zero mutexes, zero logging, zero Wails calls, and zero `device.Stop()`/`Uninit()` calls inside `malgo`'s `Data` or `Stop` callbacks.
- **CON-004 (Steady-State Zero Allocations):** `YINEstimator.Estimate`, `DCBlocker`, `BiquadFilter`, and `StabilityFilter` MUST allocate `0` bytes/op after construction (`testing.AllocsPerRun == 0`).
- **CON-005 (Event Rate Cap):** `audio:pitch` and `audio:level` MUST never emit faster than `30 Hz` (target `25 Hz` / `40 ms` minimum interval).
- **CON-006 (No Hand-Edited Bindings):** Always regenerate `frontend/bindings/` with `wails3 generate bindings -ts -i -clean`.
- **CON-007 (Strict TypeScript & ESLint Boundaries):** `"strict": true`, `"noUncheckedIndexedAccess": true`; `shared/` never imports `app/`, `stores/`, `features/`, or `bindings/`; components never import `@bindings/*`; cross-feature imports go strictly through `@features/<name>`.
- **CON-008 (Zero Music Theory / DSP Math in React):** React computes zero FFTs, Hz→MIDI conversions, cents offsets, or fretboard projections.
- **CON-009 (Dark-Only Design System):** Zero light-mode tokens or theme toggles.
- **CON-010 (`.golangci.yml` v2 Compliance):** All Go code passes `golangci-lint run ./...` (`0 issues.`).
- **CON-011 (TDD & Go Skills):** Load `samber/cc-skills-golang@golang-how-to` before Go work and follow `.agents/skills/test-driven-development/SKILL.md` for all Go and TypeScript implementation code.

### 3.4 Guidelines & Patterns

- **GUD-001 (Fretboard Visual Dominance):** Keep controls and pitch readout compact so the SVG fretboard remains the dominant visual element across `1920×1080`, `1600×900`, `1366×768`, and `1024×680`.
- **GUD-002 (Non-Color State Cues):** Combine color with labels (`Root`, `In Scale`, `Outside Scale`, `Chromatic`, `Clipped`, `Stable`, `Settling`, `Weak`) and distinct SVG ring styles (`solid`, `dashed`, double-ring).
- **GUD-003 (Typography Hierarchy):** `Inter` for UI labels; `font-mono` (`IBM Plex Mono`) for Hz, cents, dBFS, MIDI, sample rate, and coordinate badges.
- **GUD-004 (Zero Layout Shifts):** Reserve stable width/height for detected note readout, cents display, and candidate location list so rapid note changes do not jump the fretboard.
- **GUD-005 (Reduced Motion Respect):** Disable SVG ring pulse animation under `@media (prefers-reduced-motion: reduce)`.
- **GUD-006 (Graceful No-Hardware UX):** When zero capture devices are found, render a helpful empty state with a **Refresh** action instead of an error crash.
- **GUD-007 (Actionable Error Guidance):** Tailor error banners per `AudioErrorCode` (e.g., OS mic permission instructions for `permission_denied`, close DAW note for `device_busy`, reconnect USB note for `device_disconnected`).
- **PAT-001 (Consumer-Owned Ports):** Define audio capture, stream, emitter, catalog, and settings interfaces in `internal/application/audio`.
- **PAT-002 (Feature API Adapters):** Route `@bindings/*` exclusively through `features/audio-detection/api/audioApi.ts` and `features/settings/api/settingsAudioApi.ts`.
- **PAT-003 (Atomic Hot-Reload Snapshots):** Swap immutable `DetectionContext` and `RuntimeDSPConfig` structs via `atomic.Pointer`.
- **PAT-004 (Reverse-Order Shutdown):** Register `AudioService` after `SettingsService` in `main.go` so audio stops completely before SQLite closes.
- **PAT-005 (Defensive Empty Slices):** Allocate non-nil slices in Go DTO mappers and null-coalesce (`?? []`) in TypeScript mappers.
- **PAT-006 (Deterministic Test Injection):** Inject fake clock, fake `AudioCapturePort`/`AudioStream`, and deterministic PCM generators in tests — zero flaky wall-clock waits where avoidable.
- **PAT-007 (Additive Shared Component Evolution):** Extend `DetectedFretMarker` and `FretboardDetectedLayer` strictly with optional props so Scale Explorer, Pattern Trainer, and Fretboard Trainer remain unchanged.

---

## 4. Interfaces & Data Contracts

### 4.1 Target Phase 5 Directory Structure

```text
fretless/
├── go.mod                                            # [UPDATED] Add github.com/gen2brain/malgo
├── go.sum                                            # [UPDATED]
├── Taskfile.yml                                      # [UPDATED] Desktop build CGO_ENABLED="1"
├── main.go                                           # [UPDATED] Wire MalgoEngine, audio.UseCases, settings observer, AudioService (after SettingsService)
├── build/
│   ├── windows/Taskfile.yml                          # [UPDATED] Default CGO_ENABLED="1" for desktop build
│   └── darwin/
│       ├── Info.plist                                # [UPDATED] Add NSMicrophoneUsageDescription
│       └── Info.dev.plist                            # [UPDATED] Add NSMicrophoneUsageDescription
├── internal/
│   ├── domain/
│   │   ├── errors.go                                 # [EXISTING] ErrAudioUnavailable reused
│   │   ├── music/                                    # [EXISTING] unchanged (reused by application/audio)
│   │   ├── settings/                                 # [EXISTING] unchanged (ChannelMode & AudioSettings reused)
│   │   └── audio/                                    # [NEW] Go stdlib + internal/domain only
│   │       ├── types.go                              # AudioStatus, AudioErrorCode, AudioError, AudioFrame, PitchEstimate, DetectedPitch, AudioLevel
│   │       ├── dsp.go                                # DCBlocker, BiquadFilter (HPF/LPF), ComputeAudioLevel, NoiseGate
│   │       ├── yin.go                                # PitchEstimator interface, YINEstimator + parabolic interpolation
│   │       ├── stability.go                          # StabilityFilter state machine, median smoothing, semitone hysteresis
│   │       ├── audio_test.go                         # Unit tests + AllocsPerRun == 0 checks
│   │       └── yin_bench_test.go                     # testing.B benchmarks for YIN & pipeline
│   ├── application/
│   │   └── audio/                                    # [NEW]
│   │       ├── ports.go                              # AudioCapturePort, AudioStream, EventEmitter, SettingsReader, MusicCatalog, DTOs
│   │       ├── channel.go                            # ChannelExtractor reusing settings.ChannelMode
│   │       ├── throttle.go                           # 25 Hz (<= 30 Hz) rate limiter & deduplicator
│   │       ├── usecases.go                           # UseCases, DSP worker, watchdog, atomic hot-reload, music mapping
│   │       └── usecases_test.go                      # Fake-port tests (throttling, multi-fret, hot-reload, watchdog, -race)
│   ├── infrastructure/
│   │   ├── sqlite/                                   # [EXISTING] unchanged (001_initial.sql already has audio columns)
│   │   └── audio/                                    # [NEW]
│   │       ├── ring_buffer.go                        # Pure-Go lock-free power-of-2 SPSC Float32RingBuffer
│   │       ├── ring_buffer_test.go                   # Wraparound, overrun, and -race stress tests (no hardware)
│   │       ├── malgo_engine.go                       # MalgoEngine, MalgoStream, device enum, FormatF32, Stop callback
│   │       └── malgo_hardware_test.go                # Optional //go:build audio_hardware smoke test
│   └── delivery/
│       └── wails/
│           ├── errors.go                             # [UPDATED] Translate *domainaudio.AudioError & ErrAudioUnavailable
│           ├── events.go                             # [UPDATED] Register/emit audio:pitch, audio:level, audio:status + settings observer
│           ├── audio_dto.go                          # [NEW] Flat camelCase DTOs & mappers
│           ├── audio_service.go                      # [NEW] 5 RPC methods + ServiceShutdown
│           └── audio_service_test.go                 # [NEW] RPC, DTO mapping, error hygiene, shutdown order
└── frontend/
    ├── bindings/                                     # [REGENERATED] via `wails3 generate bindings -ts -i -clean`
    └── src/
        ├── app/
        │   ├── MainLayout.tsx                        # [UPDATED] Route "audio-detection" -> <AudioDetectionView />
        │   ├── PlaceholderModuleView.tsx             # [DELETED]
        │   └── App.test.tsx                          # [UPDATED] Route test + AppHeader diagnostics test
        ├── shared/
        │   ├── styles/global.css                     # [UPDATED] Reduced-motion-safe detected ring pulse
        │   └── fretboard/
        │       ├── types.ts                          # [UPDATED] Additive DetectedFretMarker fields
        │       ├── FretboardDetectedLayer.tsx        # [UPDATED] Filled marker + label + non-color rings + pulse
        │       └── Fretboard.test.tsx                # [UPDATED] Empty-fret detected marker + memo isolation
        └── features/
            ├── settings/
            │   ├── api/settingsAudioApi.ts           # [NEW] AudioService IPC wrapper for Settings
            │   ├── hooks/useSettingsAudio.ts         # [NEW] Device list, refresh, Test Input toggle, unmount cleanup
            │   ├── components/AudioSection.tsx       # [UPDATED] Enable device select, Refresh, Test Input, threshold marker
            │   ├── components/SettingsView.tsx       # [UPDATED] Wire audio test/device state if needed
            │   └── SettingsView.test.tsx             # [UPDATED] Device selection, Test Input, live meter, threshold marker
            └── audio-detection/                      # [NEW]
                ├── index.ts                          # Public barrel (AudioDetectionView)
                ├── api/audioApi.ts                   # Only file importing @bindings/*
                ├── hooks/useAudioDetection.ts        # Event subscriptions, GetStatus sync, auto-stop on unmount
                ├── components/
                │   ├── AudioDetectionView.tsx
                │   ├── DeviceControlBar.tsx
                │   ├── InputLevelMeter.tsx
                │   ├── DetectedPitchCard.tsx
                │   ├── ScaleContextBar.tsx
                │   ├── StringRangeFilter.tsx
                │   └── AudioStatusBanner.tsx
                └── AudioDetectionView.test.tsx
```

### 4.2 Go Domain Contracts (`internal/domain/audio`)

```go
package audio

import (
	"fretless/internal/domain"
	"time"
)

type AudioStatus string

const (
	StatusIdle      AudioStatus = "idle"
	StatusListening AudioStatus = "listening"
	StatusError     AudioStatus = "error"
)

type AudioErrorCode string

const (
	ErrCodeNoDevices          AudioErrorCode = "no_devices"
	ErrCodeDeviceNotFound     AudioErrorCode = "device_not_found"
	ErrCodeDeviceDisconnected AudioErrorCode = "device_disconnected"
	ErrCodeDeviceBusy         AudioErrorCode = "device_busy"
	ErrCodePermissionDenied   AudioErrorCode = "permission_denied"
	ErrCodeUnsupportedFormat  AudioErrorCode = "unsupported_format"
	ErrCodeStreamFailed       AudioErrorCode = "stream_failed"
)

type AudioError struct {
	Code    AudioErrorCode
	Message string
	Cause   error
}

func (e *AudioError) Error() string { return e.Message }
func (e *AudioError) Unwrap() error { return domain.ErrAudioUnavailable }

type AudioFrame struct {
	Samples    []float32
	SampleRate int
	CapturedAt time.Time
}

type PitchEstimate struct {
	FrequencyHz float64
	Confidence  float64 // 1.0 - CMNDF dip, in [0, 1]
	Voiced      bool
}

type DetectedPitch struct {
	FrequencyHz float64
	NearestMIDI uint8   // Populated by application/audio via domain/music
	Cents       float64 // In [-50, +50]
	Confidence  float64 // Periodicity clarity in [0, 1]
	Stability   float64 // Temporal consistency in [0, 1]
	Timestamp   time.Time
}

type AudioLevel struct {
	RMS     float64
	DB      float64 // Floored at -100.0 dBFS on silence
	Clipped bool    // true when any sample |x| >= 0.99
}

type PitchEstimator interface {
	Estimate(samples []float32, sampleRate int) PitchEstimate
}

// Default DSP constants:
//   DefaultWindowSize        = 2048
//   DefaultIntegrationWindow = 1024
//   DefaultHopSize           = 512
//   DefaultMinFreqHz         = 60.0
//   DefaultMaxFreqHz         = 1400.0
//   DefaultYINThreshold      = 0.12
//   DefaultDCBlockR          = 0.995
//   DefaultHPFCutoffHz       = 55.0
//   DefaultLPFCutoffHz       = 1600.0
//   DefaultGateCloseMarginDB = 5.0
//   DefaultMinConfidence     = 0.80
//   DefaultConfirmHops       = 2
//   DefaultOnsetJumpDB       = 6.0
//   DefaultDecayHoldHops     = 3
//   DefaultHysteresisCents   = 8.0
//   DefaultMaxSpreadCents    = 35.0
```

> **Note:** `ChannelMode` is intentionally **not** defined in `internal/domain/audio` (**D2**); `internal/application/audio` consumes `internal/domain/settings.ChannelMode` directly.

### 4.3 Infrastructure & Build Contracts

#### `internal/infrastructure/audio/ring_buffer.go`
```go
type Float32RingBuffer struct {
	buf      []float32 // len is power of 2
	mask     uint64
	writeIdx atomic.Uint64
	readIdx  atomic.Uint64
	overruns atomic.Uint64
}

func NewFloat32RingBuffer(minCapacity int) *Float32RingBuffer
func (r *Float32RingBuffer) Write(samples []float32) bool
func (r *Float32RingBuffer) Read(dst []float32) int
func (r *Float32RingBuffer) Available() int
func (r *Float32RingBuffer) TakeOverruns() uint64
func (r *Float32RingBuffer) Reset()
```

#### `build/darwin/Info.plist` & `build/darwin/Info.dev.plist`
```xml
<key>NSMicrophoneUsageDescription</key>
<string>Fretless uses your selected audio input device locally to detect single guitar notes and highlight matching fretboard positions. Audio is never recorded or sent over the network.</string>
```

#### `Taskfile.yml` & `build/windows/Taskfile.yml`
- Change desktop `build` task `CGO_ENABLED` from `"0"` to `"1"` so `github.com/gen2brain/malgo` (`miniaudio.h`) links cleanly on native Windows (MinGW-w64 GCC), macOS (`clang`), and Linux (`gcc`).
- Leave `build:server` untouched (`CGO_ENABLED=0` default).

### 4.4 Application Layer Contracts (`internal/application/audio`)

```go
package audio

import (
	"context"
	domainaudio "fretless/internal/domain/audio"
	"fretless/internal/domain/music"
	domainsettings "fretless/internal/domain/settings"
)

type AudioInputDevice struct {
	ID             string
	Name           string
	IsDefault      bool
	MaxChannels    int
	SupportedRates []int
}

type StreamOpenRequest struct {
	DeviceID         string
	FallbackName     string
	PreferredRateHz  int
	PeriodSizeFrames int
}

type AudioStream interface {
	SampleRate() int
	Channels() int
	Read(dst []float32) int
	TakeOverruns() uint64
	LastFrameUnixNano() int64
	StoppedCh() <-chan struct{}
	Close() error
}

type AudioCapturePort interface {
	ListInputDevices() ([]AudioInputDevice, error)
	OpenStream(req StreamOpenRequest) (stream AudioStream, device AudioInputDevice, warning string, err error)
	Close() error
}

type EventEmitter interface {
	EmitPitch(note DetectedNote)
	EmitLevel(level domainaudio.AudioLevel)
	EmitStatus(status DetectionStatus)
}

type SettingsReader interface {
	GetSettings(ctx context.Context) (domainsettings.AppSettings, error)
}

type MusicCatalog interface {
	GetTuning(id string) (music.Tuning, error)
	InstantiateScale(scaleID string, root music.SpelledNote) (music.ScaleInstance, error)
}

type DetectionContextRequest struct {
	ScaleActive bool
	ScaleID     string
	RootKey     string
	StringRange *music.StringRange // nil = full neck
}

type DetectedNote struct {
	Active             bool
	Pitch              domainaudio.DetectedPitch
	PitchClass         music.PitchClass
	SpelledNote        music.SpelledNote
	Octave             int
	NoteLabel          string
	ScaleActive        bool
	InSelectedScale    bool
	MatchedDegree      *music.ScaleDegree
	CandidateLocations []music.FretLocation // ALL plausible locations (never guessed single fret)
}

type DetectionStatus struct {
	Status     domainaudio.AudioStatus
	DeviceID   string
	DeviceName string
	SampleRate int
	Channels   int
	ErrorCode  domainaudio.AudioErrorCode
	ErrorMsg   string
	WarningMsg string
}
```

### 4.5 Wails v3 Service, Events & DTO Contracts (`internal/delivery/wails`)

#### `AudioService` (5 Bound RPC Methods + `ServiceShutdown`)
1. `ListInputDevices() ([]AudioInputDeviceDTO, error)`
2. `StartDetection(req StartDetectionRequestDTO) (DetectionStatusDTO, error)`
3. `StopDetection() error`
4. `UpdateDetectionContext(req DetectionContextDTO) error`
5. `GetStatus() DetectionStatusDTO`
6. `ServiceShutdown() error`

#### Typed Custom Events (`internal/delivery/wails/events.go`)

| Event Constant | Event Name | Payload Type | Emit Rate / Trigger |
| :--- | :--- | :--- | :--- |
| `EventAudioPitch` | `"audio:pitch"` | `PitchDetectedEventDTO` | Immediate on lock/MIDI change/clear; throttled `<= 25–30 Hz` on sustained updates. |
| `EventAudioLevel` | `"audio:level"` | `AudioLevelEventDTO` | `~25 Hz` (`40 ms` min interval, strictly `<= 30 Hz`) while listening; zeroed once on stop. |
| `EventAudioStatus` | `"audio:status"` | `AudioStatusEventDTO` | Immediate on `idle` ↔ `listening` ↔ `error` transitions or warning/disconnect. |
| `EventSettingsUpdated` | `"settings:updated"` | `AppSettingsDTO` | Existing event; also triggers `audioUC.OnSettingsUpdated` observer in `main.go`. |

#### DTO Schemas (flat camelCase JSON tags in `audio_dto.go`)

| DTO | Key Fields |
| :--- | :--- |
| **`AudioInputDeviceDTO`** | `id` (`string`), `name` (`string`), `isDefault` (`bool`), `maxChannels` (`int`), `supportedRates` (`[]int`) |
| **`DetectionContextDTO`** | `scaleActive` (`bool`), `scaleId` (`string`), `rootKey` (`string`), `stringRange` (`*StringRangeDTO`) |
| **`StartDetectionRequestDTO`** | `deviceId` (`string`, `""` = saved/default), `fallbackDeviceName` (`string`), `context` (`DetectionContextDTO`) |
| **`DetectionStatusDTO` / `AudioStatusEventDTO`** | `status` (`"idle" \| "listening" \| "error"`), `deviceId`, `deviceName`, `sampleRate`, `channels`, `errorCode`, `errorMessage`, `warningMessage` |
| **`AudioLevelEventDTO`** | `rms` (`float64`), `db` (`float64`), `clipped` (`bool`) |
| **`PitchDetectedEventDTO`** | `active` (`bool`), `noteName` (`string`), `octave` (`int`), `pitchClass` (`int`), `midi` (`int`), `frequencyHz` (`float64`), `cents` (`float64`), `confidence` (`float64`), `stability` (`float64`), `timestamp` (`string`, RFC3339Ms), `scaleActive` (`bool`), `inSelectedScale` (`bool`), `degree` (`string`), `isRoot` (`bool`), `candidateLocations` (`[]FretLocationDTO`) |

#### `main.go` Service Registration Order (Reverse Shutdown Guarantee)

```go
// Register SettingsService first so reverse shutdown stops AudioService before SQLite closes.
Services: []application.Service{
	application.NewService(settingsService),  // Shutdown 6th (last) -> closes SQLite
	application.NewService(scaleService),     // Shutdown 5th
	application.NewService(practiceService),  // Shutdown 4th
	application.NewService(dashboardService), // Shutdown 3rd
	application.NewService(audioService),     // Shutdown 2nd -> stops DSP worker & malgo
	application.NewService(systemService),    // Shutdown 1st
},
```

### 4.6 Frontend Contracts

#### Additive `DetectedFretMarker` (`frontend/src/shared/fretboard/types.ts`)
```ts
export interface DetectedFretMarker {
  stringNumber: number;
  fret: number;
  inScale?: boolean;
  isRoot?: boolean;
  noteName?: string;
  degree?: string;
  hasUnderlyingNote?: boolean; // false on empty/out-of-scale frets -> renders filled marker + label
}
```

#### `features/audio-detection/api/audioApi.ts` & `features/settings/api/settingsAudioApi.ts`
- Only files in their respective feature modules permitted to import `@bindings/fretless/internal/delivery/wails`.
- `audioApi.ts` wraps `AudioService.{ListInputDevices, StartDetection, StopDetection, UpdateDetectionContext, GetStatus}` and `ScaleService.{ListScales, ListRootKeys}`, mapping DTO slices with `?? []`.
- `settingsAudioApi.ts` wraps `AudioService.{ListInputDevices, StartDetection, StopDetection, GetStatus}` for `useSettingsAudio.ts` (starting detection with `scaleActive: false` for pure input calibration).

#### `global.css` Reduced-Motion-Safe Pulse
```css
@keyframes fretless-pulse {
  0%, 100% {
    opacity: 0.95;
  }
  50% {
    opacity: 0.55;
  }
}

.fretless-detected-ring {
  animation: fretless-pulse 1.1s ease-in-out infinite;
}

@media (prefers-reduced-motion: reduce) {
  .fretless-detected-ring {
    animation: none;
  }
}
```

---

## 5. Acceptance Criteria

### Pure-Go DSP Domain (`internal/domain/audio`)
- **AC-001**: Given pure synthetic sine waves across `E2` (`82.41 Hz`), `Drop D2` (`73.42 Hz`), `Eb2` (`77.78 Hz`), `A2` (`110 Hz`), `A3` (`220 Hz`), `E4` (`329.63 Hz`), `D6` (`1174.66 Hz`), and `E6` (`1318.51 Hz`) at both `44100 Hz` and `48000 Hz`, When passed to `YINEstimator.Estimate`, Then `Voiced == true` and frequency error is within `±5 cents`.
- **AC-002**: Given harmonic-rich waveforms with `0%` (missing fundamental), `20%`, and `100%` fundamental energy and stretched inharmonic partials simulating wound low strings, When passed to `YINEstimator.Estimate`, Then the detected pitch locks to `f0` without octave-up errors.
- **AC-003**: Given all-zero silence, white noise, DC-biased sine waves, and `50/60 Hz` mains hum, When processed through `DCBlocker` + `BiquadFilter` (HPF/LPF) + `NoiseGate` + `YINEstimator`, Then silence/noise/hum are rejected cleanly (`Voiced == false` or gate closed) and DC bias is removed.
- **AC-004**: Given steady-state calls to `YINEstimator.Estimate`, `DCBlocker.ProcessInPlace`, `BiquadFilter.ProcessInPlace`, and `StabilityFilter.Process`, When measured via `testing.AllocsPerRun`, Then each allocates **`0` bytes/op**.
- **AC-005**: Given a rapid pitch switch (`+6 dB` onset rise), a single-frame octave glitch, a dead muted thump, and `±25 cents` vibrato around `A3`, When processed through `StabilityFilter`, Then the dead note is suppressed, the single-frame glitch is rejected by the 3-frame median, the onset resets prior history cleanly, and vibrato stays locked on `A3` (`MIDI 57`).
- **AC-006**: Given `AudioError`, When checked with `errors.Is(err, domain.ErrAudioUnavailable)`, Then it returns `true`, and `errors.As(err, &ae)` exposes `ae.Code`.

### Ring Buffer & `malgo` Infrastructure (`internal/infrastructure/audio`)
- **AC-007**: Given `Float32RingBuffer` under concurrent single-producer single-consumer stress, wraparound, empty reads, and intentional overrun, When running `go test -race ./internal/infrastructure/audio/...`, Then zero races occur, `TakeOverruns()` accurately reports dropped writes, and `Write` never blocks.
- **AC-008**: Given `internal/infrastructure/audio/malgo_engine.go`, Then `malgo`'s `Data` callback uses `math.Float32frombits(binary.LittleEndian.Uint32(...))` (zero `unsafe`), performs zero allocations/locks/logs/IPC, and never invokes `device.Stop()` or `device.Uninit()` inside either `Data` or `Stop` callbacks.
- **AC-009**: Given `Taskfile.yml`, `build/windows/Taskfile.yml`, `build/darwin/Info.plist`, and `build/darwin/Info.dev.plist`, Then desktop builds use `CGO_ENABLED=1` and both Darwin plists declare `NSMicrophoneUsageDescription`.

### Application Pipeline (`internal/application/audio`)
- **AC-010**: Given a stereo USB stream with guitar signal on Left (Ch 0) and silence on Right (Ch 1), When `ChannelMode` is `auto` or `left`, Then output RMS avoids the `-6 dB` attenuation of naive `(L+R)/2` averaging.
- **AC-011**: Given a fake `AudioStream` feeding `E4` (`329.63 Hz`) on a 22-fret `standard_6` guitar, When `ScaleActive == false`, Then `CandidateLocations` contains **all 5** plausible locations: `(1,0)`, `(2,5)`, `(3,9)`, `(4,14)`, `(5,19)`. Given `StringRange{3, 4}`, Then `CandidateLocations` contains exactly `(3,9)` and `(4,14)`.
- **AC-012**: Given a fake `AudioStream` running continuously at `~86` hops/sec, Then emitted `audio:pitch` and `audio:level` counts never exceed `30 Hz` (`40 ms` minimum spacing) and unchanged silence is deduplicated.
- **AC-013**: Given `UpdateDetectionContext` called mid-stream (switching from Chromatic to `A Minor Pentatonic`), Then the next emitted `audio:pitch` reflects `scaleActive: true`, `inSelectedScale`, and `matchedDegree` **without** reopening `AudioStream`.
- **AC-014**: Given `OnSettingsUpdated` changing `detectionThreshold`, `referenceA4Hz`, `channelMode`, `tuningId`, or `fretCount` while listening, Then changes apply live via atomic snapshot swap **without** reopening `AudioStream`. Given `inputDeviceId` changed while listening, Then `AudioStream` restarts cleanly on the new device preserving `DetectionContext`.
- **AC-015**: Given `StoppedCh()` firing unexpectedly or `LastFrameUnixNano()` older than `750 ms` while listening, Then the worker transitions safely to `error` (`code: "device_disconnected"`), closes the stream, clears the active note, and emits `audio:status` + cleared `audio:pitch`.
- **AC-016**: Given repeated `StartDetection` / `StopDetection` / `Shutdown` cycles under `go test -race ./...`, Then zero data races or goroutine leaks occur.

### Wails Delivery & Bindings (`internal/delivery/wails`, `main.go`)
- **AC-017**: Given `AudioService`, Then it exposes exactly `ListInputDevices`, `StartDetection`, `StopDetection`, `UpdateDetectionContext`, `GetStatus`, and `ServiceShutdown`, and `translateError` cleanly maps `*domainaudio.AudioError` and `domain.ErrAudioUnavailable`.
- **AC-018**: Given `events.go`, Then `audio:pitch`, `audio:level`, and `audio:status` are registered via `application.RegisterEvent[T]` and `main.go` registers `AudioService` **after** `SettingsService`.
- **AC-019**: Given `wails3 generate bindings -ts -i -clean`, Then TypeScript bindings generate cleanly for `AudioService` and all `audio:*` event types under `frontend/bindings/`.

### Shared Fretboard & Frontend Modules
- **AC-020**: Given `<Fretboard />` with `detectedLocations` containing `{ stringNumber: 4, fret: 7, noteName: "A", hasUnderlyingNote: false }`, Then `FretboardDetectedLayer` renders both a filled marker containing `"A"` and an outer ring (`.fretless-detected-ring`), while `FretboardNeckLayer`, `FretboardPositionLayer`, `FretboardNotesLayer`, and `FretboardInteractiveGridLayer` do **not** re-render.
- **AC-021**: Given `AudioDetectionView` mounting, Then scale comparison defaults to **Off (Chromatic)**, `GetStatus()` syncs initial status, devices populate via `ListInputDevices()`, and unmounting calls `StopDetection()` automatically.
- **AC-022**: Given active detection in `AudioDetectionView`, When `audio:pitch` arrives with `E4` and 5 candidate locations, Then the readout displays `E4`, `Hz`, `cents`, `Confidence`, `Stability`, scale badge (`Chromatic` / `Root` / `In Scale` / `Outside Scale`), and all 5 `(string, fret)` badges + SVG highlights.
- **AC-023**: Given `AudioDetectionView` with `StringRange` narrowed to `3–4`, Then `<Fretboard />` receives both `activeFretRange={{ min: 0, max: fretCount }}` and `activeStringRange={{ min: 3, max: 4 }}` so `active-range-frame` renders accurately.
- **AC-024**: Given `AudioDetectionView` receiving `audio:status` error (`permission_denied`, `device_busy`, `device_disconnected`, `no_devices`), Then an actionable non-color-only banner appears with **Refresh** / **Retry** controls.
- **AC-025**: Given `SettingsView` → **Audio**, Then the Phase 5 placeholder banner is gone, `Input device` dropdown + **Refresh** button are enabled and persist both `inputDeviceId` and `inputDeviceName`, **"Test Input / Stop Test"** drives the live dBFS meter + clipping badge + threshold marker at `value.detectionThreshold`, and unmounting auto-stops any active test stream.
- **AC-026**: Given `MainLayout.tsx` and the repository tree, Then `"audio-detection"` routes to `<AudioDetectionView />`, `PlaceholderModuleView.tsx` is deleted, and `App.test.tsx` passes verifying both `AudioDetectionView` routing and `AppHeader` connection diagnostics.

### Boundary, Dependency & Build Verification Gate
- **AC-027**: Given `internal/domain/audio/...`, Then imports contain Go stdlib and `fretless/internal/domain` only.
- **AC-028**: Given `internal/infrastructure/audio/malgo_engine.go`, Then `github.com/gen2brain/malgo` is **not** imported anywhere outside `internal/infrastructure/audio/`.
- **AC-029**: Given `frontend/`, Then `pnpm --dir frontend typecheck`, `pnpm --dir frontend lint`, `pnpm --dir frontend test`, and `pnpm --dir frontend build` all exit `0`.
- **AC-030**: Given backend and desktop build, Then `wails3 generate bindings -ts -i -clean`, `go vet ./...`, `golangci-lint run ./...`, `go test -race ./...`, `go test -bench=. -benchmem ./internal/domain/audio/...`, and `wails3 task build` (`CGO_ENABLED=1`) all exit `0`.

---

## 6. Test Automation Strategy

Following [AGENTS.md](../../AGENTS.md), **strict TDD** applies to every backend package and frontend module in Phase 5.

| Layer | Test Files | Key Cases Covered |
| :--- | :--- | :--- |
| **DSP Domain (`domain/audio`)** | `internal/domain/audio/audio_test.go`, `yin_bench_test.go` | Pure sine `E2`–`E6` / `Drop D2` / `Eb2` at `44.1` & `48 kHz` (`±5¢`); missing fundamental & inharmonic partials; silence/white noise/DC/50–60 Hz hum; HPF/LPF & sequential hop state; noise gate hysteresis; `StabilityFilter` (attack, median glitch rejection, onset reset, decay hold, vibrato); `AllocsPerRun == 0`; `testing.B` benchmarks. |
| **Ring Buffer (`infrastructure/audio`)** | `internal/infrastructure/audio/ring_buffer_test.go` | Power-of-2 rounding, wraparound, partial read, full-buffer non-blocking overrun counter, `Reset()`, concurrent SPSC stress test under `-race` (zero hardware). |
| **Hardware Smoke (opt-in)** | `internal/infrastructure/audio/malgo_hardware_test.go` (`//go:build audio_hardware`) | Enumerate real OS capture devices, open default stream briefly, verify frames arrive, close cleanly. Excluded from headless runs. |
| **Application (`application/audio`)** | `internal/application/audio/usecases_test.go` | `ChannelExtractor` (`auto` hysteresis, `left`, `right`, `mono_mix`); multi-fret honesty (`E4`→5, `A3`→4, `StringRange` filtering); Chromatic vs. Scale toggle (`UpdateDetectionContext`); `<= 30 Hz` throttling & deduplication; `OnSettingsUpdated` atomic hot-reload vs. device-change restart; `750 ms` watchdog & unexpected `Stop` disconnect; `FallbackDeviceName` warning; Start/Stop/Shutdown `-race`. |
| **Wails Delivery (`delivery/wails`)** | `internal/delivery/wails/audio_service_test.go` | All 5 RPC methods + `ServiceShutdown`; camelCase DTO mapping; non-nil slices; `AudioError` & `ErrAudioUnavailable` translation; event registration. |
| **Shared Fretboard** | `frontend/src/shared/fretboard/Fretboard.test.tsx` | Empty-fret filled detected marker + label + `.fretless-detected-ring`; `React.memo` mutation isolation for neck/position/notes/interactive-grid layers. |
| **Frontend Modules** | `AudioDetectionView.test.tsx`, `SettingsView.test.tsx`, `App.test.tsx` | Chromatic default + scale toggle seeded from `useScaleSelectionStore`; `StringRange` pairing with `activeFretRange`; all plausible locations rendered; `GetStatus` sync + auto-stop on unmount; error banners per `AudioErrorCode`; Settings live device dropdown + Refresh + Test Input + threshold marker; `AudioDetectionView` route + `AppHeader` status badge tests. |

- **Benchmark Baseline Recording:** Capture `go test -bench=. -benchmem ./internal/domain/audio/...` output during implementation to confirm naive YIN CPU budget and `0 B/op`, `0 allocs/op`. Only revisit YinFFT/MPM if measured latency/CPU exceeds [audio-processing.md](../audio-processing.md) §12 goals.
- **Boundary Enforcement:** `pnpm --dir frontend lint` verifies zero `@bindings/*` imports in React components, zero deep cross-feature imports, and `shared/` isolation.

---

## 7. Rationale & Context

| Decision | Rationale |
| :--- | :--- |
| **YIN behind `PitchEstimator` (A1)** | Sub-Hz precision down to `D2`/`E2` without FFT bin quantization (`21.5 Hz` @ `N=2048`), resilient to weak/missing fundamentals, zero external deps, natural confidence score `1 - d'`, clean seam for future MPM/YinFFT. |
| **Auto-stop on unmount + `GetStatus()` (A2)** | Prevents background microphone capture when the user isn't looking at Audio Detection or Settings calibration; avoids global audio state complexity. |
| **Settings Test Input toggle (A3)** | Users configuring a noise gate slider (`-80..-5 dBFS`) need immediate visual feedback against their actual guitar/interface noise floor right in Settings. |
| **Chromatic default + filled empty-fret overlay (A4)** | Instant plug-and-play feedback without forcing scale setup; filled badge on empty frets makes Chromatic and out-of-scale notes immediately legible while preserving `React.memo` isolation. |
| **Atomic hot-reload vs. device-change restart (A5)** | Adjusting threshold, A4 reference, channel mode, tuning, or fret count feels instant with zero audio dropout; only hardware device swaps reopen the OS stream. |
| **Zero new migrations & reuse `settings.ChannelMode` (D1, D2)** | Eliminates dead migrations and duplicate enums while keeping `domain/audio` zero-dependency. |
| **`binary.LittleEndian` + `math.Float32frombits` (D4)** | Completely avoids `unsafe.Slice`/`unsafe.Pointer` in the real-time `malgo` callback, satisfying `.golangci.yml` `gosec` cleanly with zero allocation overhead. |
| **`activeFretRange` paired with `activeStringRange`** | Directly honors [`FretboardNeckLayer.tsx`](../../frontend/src/shared/fretboard/FretboardNeckLayer.tsx#L157), which requires both props to render the active range highlight frame. |

---

## 8. Dependencies & External Integrations

- **PLT-001 (Go Runtime):** Go `1.27+` (`windows/amd64`), stdlib `encoding/binary`, `math`, `sync`, `sync/atomic`, `time`, `context`.
- **PLT-002 (CGO & Native C Compiler):** `CGO_ENABLED=1` with MinGW-w64 GCC on Windows (`gcc 16.2.0` verified), Xcode Command Line Tools (`clang`) on macOS, `gcc` + libc/pthread/dl on Linux.
- **PLT-003 (Wails v3 Framework):** `v3.2.0` (`application.Service`, reverse-order `ServiceShutdown`, `application.RegisterEvent[T]`, `@wailsio/runtime`).
- **PLT-004 (Frontend Stack):** React `18.x`, TypeScript `5.x` strict mode, Vite `8.x`, Tailwind CSS `4.x`, Zustand `5.x`, Vitest `5.x` + React Testing Library.
- **EXT-001 (Cross-Platform Native Audio Library):** `github.com/gen2brain/malgo` (wraps vendored single-header `miniaudio` — WASAPI on Windows, CoreAudio on macOS, PulseAudio/ALSA/JACK on Linux; zero external DLLs on Windows/macOS).
- **INF-001 (OS Audio Permissions):** Windows desktop microphone privacy setting; macOS `NSMicrophoneUsageDescription` in `build/darwin/Info*.plist`; Linux PipeWire/PulseAudio/ALSA session membership.
- **DAT-001 (Existing Persisted Settings):** Existing `app_settings` row in SQLite (`001_initial.sql`).
- **COM-001 (Local-Only Privacy):** Zero audio recording to disk, zero network transmission, zero telemetry.

---

## 9. Examples & Edge Cases

### 9.1 `E4` (`329.63 Hz`) — Pitch-Location Honesty (Chromatic Default)
- Guitar: 22-fret `standard_6`, `scaleActive: false`.
- Output: `noteName: "E"`, `octave: 4`, `midi: 64`, `frequencyHz: 329.63`, `candidateLocations`: **`[(1,0), (2,5), (3,9), (4,14), (5,19)]`** (all 5 rendered as filled markers with `"E"` label + outer ring).

### 9.2 `A3` (`220.00 Hz`) + `StringRange {3, 4}` + Scale Comparison On
- Active scale: `A Minor Pentatonic`; `StringRange: {min: 3, max: 4}`.
- Unfiltered `LocationsForPitch` finds 4 locations `(3,2), (4,7), (5,12), (6,17)`.
- After `StringRange` filter: `candidateLocations` = `[(3,2), (4,7)]`, `inSelectedScale: true`, `isRoot: true`, `degree: "1"`.
- `<Fretboard />` receives `activeFretRange={{ min: 0, max: 22 }}` and `activeStringRange={{ min: 3, max: 4 }}` so the active range highlight frames strings 3–4 cleanly.

### 9.3 Weak/Missing Fundamental (`E2 = 82.41 Hz` / `Drop D2 = 73.42 Hz`)
- Bridge pickup tone where 2nd/3rd harmonics exceed `f0`: YIN's CMNDF first-dip scan still measures the true period `T0` (`12.13 ms` for `E2`, `13.62 ms` for `Drop D2`) inside `N = 2048` (`W = 1024`), locking without octave-up jumps.

### 9.4 2-Channel USB Interface (e.g., Guitar on Input 1 Only)
- Stereo stream where Left carries guitar (`-14 dBFS`) and Right is silent (`-72 dBFS`).
- `ChannelMode = "auto"` locks to Left with hysteresis (avoiding `-6 dB` drop and noise injection from `(L+R)/2`). `ChannelMode = "left"` forces Ch 0 explicitly.

### 9.5 USB Cable Unplugged Mid-Session
- Either `malgo` invokes `Stop` callback (signaling `stopCh`) or `LastFrameUnixNano()` stops advancing for `> 750 ms`.
- Worker exits safely outside callbacks, closes `MalgoStream`, emits `audio:pitch` (`active: false`) and `audio:status` (`status: "error"`, `errorCode: "device_disconnected"`). UI displays actionable reconnect banner with **Refresh** / **Start Detection**.

### 9.6 Settings Live Test + Hot-Reload
- User opens **Settings → Audio**, clicks **Test Input**, sees live `-52 dBFS` room floor, drags **Detection threshold** to `-40 dBFS`, sees the threshold marker move immediately in real time, and clicks **Save Changes**.
- `settings:updated` fires `audioUC.OnSettingsUpdated` → `ThresholdDB` updates atomically on the running worker with zero audio interruption. If user switches **Input device** and saves while listening, stream restarts smoothly onto the new device.

### 9.7 Denied Microphone Permission / Device Busy
- `InitDevice` / `Start` fails → mapped to `*domainaudio.AudioError{Code: ErrCodePermissionDenied}` or `ErrCodeDeviceBusy`.
- UI shows OS-specific guidance (grant mic privacy access or close exclusive-mode DAW app) with no busy-retry loop.

### 9.8 Vibrato, Rapid Scale Runs & Dead Notes
- Dead muted pluck fails `MinConfidence` / `ConfirmHops` → never shown as a false note.
- Rapid pluck triggers `+6 dB` onset reset → clears prior median history so old pitch never smears into the new note.
- `±25¢` vibrato updates `frequencyHz` and `cents` smoothly while `SemitoneHysteresis` keeps discrete MIDI locked.

### 9.9 Closing App While Listening
- Wails v3 shuts down services in reverse registration order:
  1. `AudioService.ServiceShutdown()` cancels worker ctx, closes `MalgoDevice`, waits for worker `sync.WaitGroup`, frees `MalgoContext`.
  2. `SettingsService.ServiceShutdown()` closes SQLite last.
- Zero zombie threads, zero deadlocks, zero locked hardware handles.

---

## 10. Validation Criteria & Implementation Plan

### 10.1 Ordered Phase 5 Implementation Tasks

```mermaid
flowchart LR
    T1["T1: domain/audio Types & DSP"] --> T2["T2: YIN & StabilityFilter + Bench"]
    T2 --> T3["T3: RingBuffer (Pure Go + -race)"]
    T3 --> T4["T4: malgo, CGO Taskfiles & Info.plist"]
    T2 --> T5["T5: application/audio Pipeline"]
    T3 --> T5
    T5 --> T6["T6: Wails AudioService, Events & main.go"]
    T4 --> T6
    T6 --> T7["T7: Regenerate TS Bindings"]
    T7 --> T8["T8: FretboardDetectedLayer & CSS Pulse"]
    T7 --> T9["T9: features/audio-detection"]
    T8 --> T9
    T7 --> T10["T10: Settings Audio Live Test"]
    T9 --> T11["T11: MainLayout, Remove Placeholder & App.test"]
    T10 --> T11
    T11 --> T12["T12: Full Verification Gate & Benchmarks"]
```

| Task | Description | Depends On | Key Files | Primary Verification |
| :---: | :--- | :---: | :--- | :--- |
| **T1** | **TDD — `domain/audio` core types & conditioning:** load `golang-how-to` + `test-driven-development`; implement `types.go` (`AudioError` wrapping `ErrAudioUnavailable`), `DCBlocker`, `BiquadFilter` (HPF/LPF), `ComputeAudioLevel`, hysteresis `NoiseGate`. | — | `internal/domain/audio/{types,dsp,audio_test}.go` | `go test -race ./internal/domain/audio/...` |
| **T2** | **TDD — `YINEstimator`, `StabilityFilter` & benchmarks:** implement `PitchEstimator` interface, `YINEstimator`, `StabilityFilter`, `AllocsPerRun == 0` tests, and `testing.B` benchmarks. | T1 | `internal/domain/audio/{yin,stability,audio_test,yin_bench_test}.go` | `go test -race -bench=. -benchmem ./internal/domain/audio/...` |
| **T3** | **TDD — Lock-free SPSC `Float32RingBuffer`:** power-of-2 ring buffer, overrun counter, wraparound & `-race` stress tests (no hardware). | T1 | `internal/infrastructure/audio/ring_buffer*.go` | `go test -race ./internal/infrastructure/audio/...` |
| **T4** | **Add `malgo`, CGO Taskfiles & macOS plist:** `go get github.com/gen2brain/malgo`, implement `MalgoEngine`/`MalgoStream` (`binary.LittleEndian` + `math.Float32frombits`, zero callback allocs/locks, `Stop` callback), optional `//go:build audio_hardware` test, update `Taskfile.yml`, `build/windows/Taskfile.yml`, `build/darwin/Info*.plist`. | T3 | `go.mod`, `Taskfile.yml`, `build/windows/Taskfile.yml`, `build/darwin/Info*.plist`, `internal/infrastructure/audio/malgo_*.go` | `go build ./internal/infrastructure/audio/...` |
| **T5** | **TDD — `application/audio` orchestration:** ports, `ChannelExtractor` (`settings.ChannelMode`), DSP worker, `750 ms` watchdog, `domain/music` mapping, `25 Hz` throttler, `OnSettingsUpdated` atomic hot-reload & device-change restart. | T2, T3 | `internal/application/audio/*.go` | `go test -race ./internal/application/audio/...` |
| **T6** | **TDD — Wails `AudioService`, events, errors & `main.go`:** 5 RPC methods + `ServiceShutdown`, `audio:*` events + settings observer hook, `errors.go`, `main.go` registration order. | T4, T5 | `internal/delivery/wails/{audio_*,events,errors}.go`, `main.go` | `go test -race ./internal/delivery/wails/...` |
| **T7** | **Regenerate TypeScript bindings:** run `wails3 generate bindings -ts -i -clean`. | T6 | `frontend/bindings/` | Exit `0`, `AudioService` + `audio:*` events generated |
| **T8** | **TDD — `FretboardDetectedLayer` & reduced-motion pulse:** additive `DetectedFretMarker` fields, filled badge + label on empty/out-of-scale frets, `.fretless-detected-ring`, preserved `memo` isolation. | T7 | `frontend/src/shared/fretboard/{types,FretboardDetectedLayer,Fretboard.test}.*`, `frontend/src/shared/styles/global.css` | `pnpm --dir frontend test Fretboard` |
| **T9** | **TDD — `features/audio-detection/`:** `audioApi.ts`, `useAudioDetection.ts` (`GetStatus`, auto-stop on unmount), Chromatic default + scale toggle, `StringRange` paired with `activeFretRange`, readout, level meter, error banners. | T7, T8 | `frontend/src/features/audio-detection/**` | `pnpm --dir frontend test AudioDetection` |
| **T10** | **TDD — `Settings → Audio` live device selector & Test Input:** `settingsAudioApi.ts`, `useSettingsAudio.ts`, updated `AudioSection.tsx` + `SettingsView.tsx` (device select, Refresh, Test Input, live dBFS meter + threshold marker, auto-stop on unmount). | T7 | `frontend/src/features/settings/**` | `pnpm --dir frontend test SettingsView` |
| **T11** | **TDD — Route `AudioDetectionView` & remove `PlaceholderModuleView.tsx`:** update `MainLayout.tsx`, delete `PlaceholderModuleView.tsx`, update `App.test.tsx`. | T9, T10 | `frontend/src/app/{MainLayout,App.test}.tsx` | `pnpm --dir frontend test` |
| **T12** | **Full automated & hardware verification gate:** run complete frontend + Go + lint + race + benchmark + `CGO_ENABLED=1` build checks and manual desktop smoke checks. | T11 | Full repository | All `AC-001..AC-030` verified |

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
go test -bench=. -benchmem ./internal/domain/audio/...
wails3 task build
```

> **Note:** Never run `golangci-lint` concurrently with `wails3 task build` (which creates/deletes `wails_windows_amd64.syso` during packaging).

### 10.3 Manual Real-Hardware Desktop Smoke Checks

1. Launch `wails3 dev` natively on Windows (WASAPI) and open **Settings → Audio**: verify real capture devices populate, click **Refresh**, click **Test Input**, play open strings / adjust gain, confirm live dBFS meter + clipping badge + threshold marker respond smoothly, save a device selection, and confirm it persists across app restart.
2. Open **Audio Detection**: verify Chromatic default, click **Start Detection**, play single clean notes from low `E2` (`82.41 Hz`) through high frets (`D6`/`E6`) — confirm accurate note name, sounding octave, Hz, cents, confidence/stability tags, and **all** plausible `(string, fret)` locations (e.g., 5 locations for `E4`).
3. Toggle **Compare with Scale** (seeded from Scale Explorer) and switch scales/keys while listening — verify zero audio interruption and immediate `Root` / `In Scale` / `Outside Scale` updates.
4. Narrow **String Range** (e.g., strings `3–4`) — verify the dashed range highlight frames strings 3–4 and candidate locations narrow accordingly.
5. Navigate away from **Audio Detection** while listening — confirm capture stops cleanly; return and confirm status is `idle`.
6. Unplug a USB audio interface mid-session — confirm clean transition to `error` (`device_disconnected`) within `~1 s` without crash or freeze, then reconnect and restart detection.
7. Close the desktop window while actively listening — confirm clean immediate exit with zero hangs or zombie processes.
8. Verify responsive layout at `1920×1080`, `1600×900`, `1366×768`, and `1024×680`.

---

## 11. Related Specifications / Further Reading

- [AGENTS.md](../../AGENTS.md)
- [Phase 1 — Initial Development Setup](./phase-1-initial-development.md)
- [Phase 2 — Domain Music Engine, SQLite Persistence & Settings](./phase-2-domain-sqlite-settings.md)
- [Phase 3 — Scale Explorer & Centralized SVG Fretboard](./phase-3-scale-explorer-fretboard.md)
- [Phase 4 — Pattern & Fretboard Trainers + Dashboard](./phase-4-trainers-and-dashboard.md)
- [Audio Processing & Pitch Detection Architecture](../audio-processing.md)
- [Software Architecture Specification](../architecture.md)
- [Domain Model Specification](../domain-model.md)
- [Product Design Specification](../product-design.md)
- [Frontend Design Specification](../front-end-design.md)
- [de Cheveigné & Kawahara (2002) — YIN](https://doi.org/10.1121/1.1458024)
- [`gen2brain/malgo`](https://github.com/gen2brain/malgo) · [`miniaudio` Manual](https://miniaud.io/docs/manual/index.html)
- [Wails v3 Documentation](https://v3.wails.io/)
- [WAI-ARIA Authoring Practices Guide](https://www.w3.org/WAI/ARIA/apg/)
