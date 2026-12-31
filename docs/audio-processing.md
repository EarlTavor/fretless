# Fretless — Audio Processing & Pitch Detection Architecture

> **References:** [Product Design Specification](./product-design.md) · [Frontend Design Specification](./front-end-design.md) · [Software Architecture Specification](./architecture.md) · [Domain Model Specification](./domain-model.md) · [Repository Guide](../AGENTS.md)  
> **Target Stack:** Wails v3 (`v3.0.0+`) · Go (`1.27+`) · `github.com/gen2brain/malgo` (`miniaudio`) · Pure-Go YIN DSP · React + TypeScript (Strict)  
> **Status:** Design specification for **Phase 4** ([architecture.md](./architecture.md) §10). No application code is implemented in this document.

> **Epistemic Convention**  
> Consistent with [domain-model.md](./domain-model.md), claims in this specification are explicitly labeled:
> - **[Acoustics / DSP Fact]** — Established signal-processing mathematics, acoustics physics, MIDI/pitch standards, or operating-system audio behavior.
> - **[Design Decision]** — Fretless-specific architectural, algorithmic, or scoping choice aligned with Clean Architecture and solo-developer maintainability.
> - **[Design Goal — Unvalidated]** — Proposed performance, latency, accuracy, or resource target that has **not** been benchmarked and must be validated through profiling and real-hardware testing.

---

## 1. Purpose and Scope

This document specifies the audio-processing architecture for **Fretless**: how live monophonic guitar audio is captured from native OS audio devices, conditioned, analyzed for fundamental frequency ($f_0$), stabilized, converted to musical pitch, integrated with the music-theory domain, and delivered to the React frontend through Wails v3.

### 1.1 In Scope

1. Cross-platform audio device enumeration, configuration, capture, and disconnect recovery (Windows primary via WASAPI; macOS CoreAudio; Linux PipeWire/PulseAudio/ALSA).
2. Class-compliant USB audio interfaces, USB guitar multi-effects processors (e.g., **M-Vave Tank-G** as one concrete example—never the only supported device), and built-in/USB microphones.
3. Evaluation and selection of a monophonic fundamental-frequency estimation algorithm suitable for electric and acoustic guitar signals.
4. Signal preprocessing, noise gating, confidence scoring, harmonic/octave-error mitigation, and temporal stability handling.
5. Go backend architecture, real-time callback/CGO/GC constraints, and Wails v3 IPC contracts (`AudioService` RPC methods and typed `audio:*` events).
6. Data contracts, error handling, resource teardown, testing strategy (synthetic, prerecorded WAV, and live hardware), and phased implementation steps.

### 1.2 Explicit Non-Goals and Scope Boundaries

Aligned with [product-design.md](./product-design.md) §§8, 12 and [domain-model.md](./domain-model.md) §1:

- **No polyphonic chord recognition:** Initial scope is strictly **monophonic single-note detection**. Simultaneous chords or ringing open strings outside the target note are not required to resolve accurately.
- **No unique physical `(string, fret)` guessing:** Monophonic pitch identifies a musical pitch, not which string/fret produced it. The system must always return **all plausible fretboard locations** (optionally narrowed by a user-selected string range).
- **No guitar effects processing or audio recording/playback:** Fretless is a scale and fretboard learning tool, not a DAW, amp simulator, or effects host.
- **No React-side DSP or music theory math:** All audio capture, DSP, pitch conversion, and fretboard projection live in Go.
- **No application code, SQL migrations, or edits to existing docs** are part of this specification task.

---

## 2. Existing Architecture and Requirements

This design treats [AGENTS.md](../AGENTS.md), [architecture.md](./architecture.md), [domain-model.md](./domain-model.md), [front-end-design.md](./front-end-design.md), and [product-design.md](./product-design.md) as the primary source of truth.

### 2.1 Established Architectural Invariants

| Concern | Existing Contract | Source |
| :--- | :--- | :--- |
| **Layer boundaries** | `internal/domain/audio` imports Go stdlib only. `malgo` is isolated inside `internal/infrastructure/audio`. `internal/application/audio` coordinates `domain/audio` and `domain/music`. | [architecture.md](./architecture.md) §§3–4, [domain-model.md](./domain-model.md) §8 |
| **Wails v3 service** | Cohesive `AudioService` exposing `ListInputDevices()`, `StartDetection(req)`, `StopDetection()`, `UpdateDetectionContext(scaleID, rootKey, stringRange)`. No monolithic `App` struct. | [architecture.md](./architecture.md) §4 |
| **Typed events** | `audio:pitch`, `audio:level`, `audio:status` registered via `application.RegisterEvent[T]` and emitted via `app.Event.Emit`, throttled to ~20–30 Hz max. | [architecture.md](./architecture.md) §4 |
| **Domain types** | `audio.AudioStatus` (`idle` \| `listening` \| `error`), `audio.DetectedPitch` (`FrequencyHz`, `NearestMIDI`, `Cents`, `Confidence`, `Timestamp`), `audio.AudioLevel` (`RMS`, `DB`, `Clipped`), `settings.AudioSettings` (`InputDeviceID`, `DetectionThreshold`, `ReferenceA4Hz`). | [domain-model.md](./domain-model.md) §12 |
| **Pitch representation** | Always **sounding pitch** (`E2 = MIDI 40 ≈ 82.41 Hz`, `A4 = MIDI 69 = 440.0 Hz` default via explicit `referenceA4Hz` parameter). | [domain-model.md](./domain-model.md) §4.3 |
| **Pitch-location honesty** | `PitchMappingResult.CandidateLocations` must contain **all** valid `(StringNumber, Fret)` locations matching `NearestMIDI` within `InstrumentConfig` and optional `StringRange`. | [domain-model.md](./domain-model.md) §10 Rule 22 |
| **Lifecycle order** | `AudioService.ServiceShutdown()` stops DSP worker and closes `malgo` device before SQLite closes. | [architecture.md](./architecture.md) §§4–5 |
| **Frontend rendering** | Dark-only tokens (`#111418`, `#191e24`, `#222a32`, `#303943`, `#fb8b24` root, `#0f4c5c` primary, `#e36414` secondary, `#9a031e` error). `IBM Plex Mono` optional for Hz/MIDI readouts. Never convey state by color alone. High-frequency `detected` overlay isolated from static SVG fretboard layers. | [front-end-design.md](./front-end-design.md) §§3–6, [architecture.md](./architecture.md) §7 |
| **Event cleanup** | `shared/wails/useWailsEvent.ts` must return the `unsubscribe` function returned by `@wailsio/runtime` `Events.On`. | [AGENTS.md](../AGENTS.md) |
| **Build / CGO** | Phases 0–3 remain pure-Go / no-CGO. Phase 4 introduces `malgo` (`miniaudio`), requiring `CGO_ENABLED=1` and a native C compiler (MinGW-w64/GCC on Windows). | [AGENTS.md](../AGENTS.md) |

### 2.2 Product Flow Requirements

The Audio Detection module supports this user flow ([product-design.md](./product-design.md) §8):

1. User connects a guitar through an audio input device (for example, a USB multi-effects unit such as the M-Vave Tank-G, a dedicated USB audio interface, or a microphone).
2. User opens **Audio Detection** (or **Settings → Audio**) and selects the desired input device.
3. Application captures live audio from the selected device.
4. Backend detects the fundamental frequency ($f_0$) of a played single note.
5. Backend converts the validated frequency into an absolute musical pitch (`MIDINote`, cents deviation) and display note name + sounding octave.
6. Frontend displays the detected note, octave, frequency (Hz), and cents offset.
7. If a scale and root key are active, the backend checks scale membership and attaches the matching `ScaleDegree` (`root` vs. `scale` vs. outside scale).
8. Frontend highlights **all plausible matching `(string, fret)` locations** on the shared SVG fretboard (narrowed only if the user explicitly filters `StringRange`).
9. Frontend communicates detection confidence, signal stability, input level, and clipping/error status using both text/icons and color.

### 2.3 Explicit Alignment and Additive Refinements

No existing architectural decision is contradicted by this document. The following **additive, backward-compatible refinements** are proposed for Phase 4 implementation and highlighted explicitly so future changes stay deliberate:

| Item | Existing Docs | Proposed Additive Refinement | Justification |
| :--- | :--- | :--- | :--- |
| **`DetectedPitch.Stability`** | `domain-model.md` §12 includes `Confidence` only. | Add `Stability float64` (`[0, 1]`) alongside `Confidence`. | Separates *single-frame harmonicity/clarity* (`Confidence`) from *cross-frame temporal consistency* (`Stability`), directly supporting product requirement #9. |
| **`ChannelMode` setting** | `settings.AudioSettings` has `InputDeviceID`, `DetectionThreshold`, `ReferenceA4Hz`. | Add optional `ChannelMode` (`auto` \| `left` \| `right` \| `mono_mix`, default `auto` or `left`) and `InputDeviceName` fallback hint. | Real-world 2-channel USB interfaces commonly put the guitar on Channel 1 (Left) only, leaving Channel 2 silent or connected to a mic; `InputDeviceName` helps re-match devices when OS IDs change across USB reconnects. |
| **`AudioErrorCode` taxonomy** | `domain.ErrAudioUnavailable` sentinel error only. | Add structured `AudioError` carrying an `AudioErrorCode` wrapping `domain.ErrAudioUnavailable`. | Allows the UI to display actionable guidance (e.g., macOS microphone permission vs. unplugged USB cable vs. device busy) without string-matching error messages. |
| **Phase numbering** | `architecture.md` §10 calls audio **Phase 4**. | Break repo-level Phase 4 into sub-phases **4.1–4.5** (§15 below). | Preserves repository roadmap numbering while giving audio implementation incremental milestones. |
| **Pipeline ordering** | `architecture.md` §5 shows `YIN/MPM -> Mapper`. | Explicitly insert **Pitch Validation & Temporal Stability** *before* discrete **Note Conversion**. | Operating in continuous Hz / fractional MIDI space before rounding to a discrete `MIDINote` enables median filtering and semitone-boundary hysteresis without flicker. |

---

## 3. Audio Processing Overview

### 3.1 End-to-End Pipeline

```mermaid
flowchart LR
    Input["Audio Input (Guitar / USB Interface / Mic)"]
    Cap["Capture: malgo Data Callback (Copy to SPSC Ring Buffer)"]
    Pre["Preprocessing (Channel Extract, DC Block, Filter, RMS Gate)"]
    Est["Pitch Detection (YIN + Parabolic Interpolation)"]
    Val["Pitch Validation & Stability (Confidence, Octave Check, Hysteresis)"]
    Conv["Note Conversion (Hz -> MIDI, Cents, Reference A4)"]
    Dom["Domain Integration (application/audio + domain/music)"]
    IPC["Throttled Wails Events (20-30 Hz Max)"]
    UI["useWailsEvent -> Isolated SVG Detected-Note Layer"]

    Input --> Cap --> Pre --> Est --> Val --> Conv --> Dom --> IPC --> UI
```

### 3.2 Separation of Execution Contexts

**[Design Decision]** The pipeline spans **three isolated execution contexts** so no slow or non-deterministic work ever blocks audio capture or UI rendering:

1. **OS Real-Time Audio Thread (`malgo` callback):** Fixed-deadline C thread invoking Go's `Data` callback. Performs **only** interleaved PCM copy into a pre-allocated lock-free Single-Producer Single-Consumer (SPSC) ring buffer (plus optional atomic frame counter update). Zero heap allocations, zero mutexes, zero DSP, zero IPC.
2. **Dedicated DSP Worker Goroutine (`application/audio`):** Reads overlapping frames (`N = 2048`, hop `H = 512`) from the ring buffer, executes preprocessing, YIN estimation, stability filtering, note conversion, and `domain/music` fretboard projection using pre-allocated scratch buffers, and rate-limits event emissions.
3. **Wails IPC & WebView UI Thread (`delivery/wails` + React):** Receives throttled `audio:pitch`, `audio:level`, and `audio:status` events via `useWailsEvent` and updates only the readout card and isolated SVG detected-note overlay.

### 3.3 Why Validation Precedes Note Conversion

**[Acoustics / DSP Fact]** Converting a noisy frame's frequency directly to a discrete MIDI note name *before* temporal validation amplifies jitter around semitone boundaries (e.g., a note vibrating between `439.5 Hz` and `416.0 Hz`, or crossing the ±50-cent midpoint between `A2` and `Bb2`, alternates wildly between two note names).

**[Design Decision]** The pipeline computes `DetectedPitch` validation, 3-frame median smoothing, and boundary hysteresis in **continuous frequency / fractional MIDI space** first, then quantizes to discrete `NearestMIDI`, `SpelledNote`, and `[]FretLocation` only for validated frames.

---

## 4. Audio Capture and Device Management

### 4.1 Go Audio-Capture Library Comparison

| Option | Underlying Engine | Platform Support | Native Deps & CGO | Maintenance / Ecosystem Fit | Decision |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **`github.com/gen2brain/malgo`** | Single-header C library `miniaudio` | Windows (WASAPI, DSound, WinMM), macOS (CoreAudio), Linux (PulseAudio, ALSA, JACK) | Requires **CGO** (`CGO_ENABLED=1`); C source vendored via `miniaudio.h` — **no external DLLs or system dev headers needed on Windows/macOS**. | Actively maintained; already specified in [architecture.md](./architecture.md) §1 and [AGENTS.md](../AGENTS.md). | **Selected** |
| **`github.com/gordonklaus/portaudio`** | PortAudio C library | Windows, macOS, Linux | Requires **CGO** + externally installed `portaudio` library / headers (`portaudio19-dev`, Homebrew, custom Windows DLL). | Legacy / minimal maintenance (stable C API wrapper); painful Windows packaging and cross-compilation. | Rejected |
| **RtAudio Go bindings** | RtAudio C++ library | Windows, macOS, Linux | Requires **CGO** + C++ compiler + `extern "C"` bridge + external library. | Fragmented third-party forks; no single canonical Go module tracks modern RtAudio 6.x. | Rejected |
| **Pure-Go libraries** (`ebitengine/oto`, `gopxl/beep`, `jfreymuth/pulse`) | Native OS/IPC protocols | Playback-focused (`oto`/`beep`) or Linux-only (`pulse`) | Zero CGO | None provides a unified, actively maintained cross-platform live capture API for Windows/macOS/Linux. | Rejected |
| **WebView `getUserMedia` / Web Audio** | Chromium / WebKit / WebView2 media stack | Platform WebView dependent | Zero CGO | Inconsistent WebView permissions across OSes; browser AGC/noise suppression/echo cancellation can distort sustained guitar notes; moves DSP toward JS main thread. | Rejected per [architecture.md](./architecture.md) §1 |

### 4.2 USB Audio Interfaces and Guitar Processors

Fretless must work with any standard OS-visible audio input device:

- **Dedicated USB Audio Interfaces** (class-compliant UAC1/UAC2): e.g., 1-in/2-in/multi-in interfaces with Hi-Z instrument inputs. Often expose 2-channel capture streams where Input 1 (Left) carries the guitar and Input 2 (Right) is silent or a microphone.
- **USB-Connected Guitar Multi-FX Processors:** Class-compliant units that present themselves as USB sound cards. As **one concrete example**, the **M-Vave Tank-G** operates as a class-compliant USB-C audio interface at **44.1 kHz / 24-bit** with a **1/4" mono (TS) instrument input** and optional stereo modulation/delay/reverb effects blocks.
  - *Practical guidance for multi-FX processors:* Clean or dry/low-reverb patches yield the cleanest fundamental frequency tracking. Heavy high-gain distortion, octave/harmonizer pedals, dense delay trails, or lush reverb tails introduce competing pitches and dense harmonics that degrade monophonic accuracy.
  - *No hardware lock-in:* Fretless must **never** hardcode USB VID/PIDs, device name strings, sample rates, or channel counts specific to the M-Vave Tank-G.
- **Acoustic / Mic Inputs:** Built-in laptop microphones or USB condenser/dynamic mics capturing an acoustic guitar or guitar amp. These introduce room noise, mains hum, and lower signal-to-noise ratio (SNR), making the noise gate and band-limiting filters essential.

#### Windows Audio Backend Modes (WASAPI vs. ASIO)

- **[Acoustics / DSP Fact]** `miniaudio` uses **WASAPI Shared Mode** by default on Windows. Shared mode coexists cleanly with other desktop audio (browsers, metronomes, backing tracks outside Fretless), requires zero proprietary SDKs, and avoids exclusive device lockouts.
- **WASAPI Exclusive Mode** lowers hardware buffer latency further, but locks the device so no other app can use it and can fail with certain drivers. It is **not** needed for initial implementation.
- **ASIO** is a proprietary Steinberg protocol requiring separate licensing/SDK integration and vendor-installed ASIO drivers; `miniaudio` does not ship an ASIO backend. Fretless targets standard WASAPI instead.

### 4.3 Device Enumeration and Selection

Using `malgo`:

1. Initialize a single long-lived `malgo.Context` inside `internal/infrastructure/audio` via `malgo.InitContext(...)`.
2. Enumerate capture endpoints with `ctx.Devices(malgo.Capture)` (each returns `ID`, `Name()`, `IsDefault`).
3. For each device, call `ctx.DeviceInfo(malgo.Capture, info.ID, malgo.Shared)` to inspect its native `Formats` slice (`Format`, `Channels`, `SampleRate`).
4. Map hardware entries to Fretless's transport-safe `AudioInputDevice` DTO (encoding `malgo.DeviceID` as a stable hex string for JSON/SQLite serialization).
5. **Default selection & reconnect matching:** If `AudioSettings.InputDeviceID` is empty, use the OS default capture device (`IsDefault != 0`). If a saved `InputDeviceID` is missing after a USB reconnect (some OS drivers re-index endpoint IDs), attempt an explicit match against the saved `InputDeviceName` and surface a warning if falling back. Never silently switch to a different microphone without informing the user via `audio:status`.

> **[Design Decision]** Keep the `malgo.Context` alive for the service lifetime (or lazily initialize on first audio action) rather than creating/destroying it on every device-list poll, and handle `ctx.Uninit()` + `ctx.Free()` strictly during shutdown.

### 4.4 Sample Rates and Audio Formats

- **Sample Format:** Request **`malgo.FormatF32`** (32-bit IEEE float, nominal range `[-1.0, +1.0]`). **[Acoustics / DSP Fact]** `miniaudio`'s internal `ma_data_converter` converts native hardware formats (e.g., 16-bit or 24-bit integer PCM from USB interfaces like the Tank-G) directly to `FormatF32` before calling Go, keeping all Go DSP code uniform and immune to integer overflow during filtering.
- **Sample Rate Negotiation:** Prefer the device's native capture sample rate when it is `44100 Hz` or `48000 Hz` to avoid unnecessary sample-rate conversion latency and artifacts. If a device reports neither (or `0`/unknown), default to **`44100 Hz`** (or `48000 Hz` on Windows WASAPI setups running 48 kHz shared mode) and let `miniaudio` resample automatically via `ma_data_converter`.
- **Dynamic DSP Parameterization:** Never hardcode `44100` in DSP formulas. All lag bounds, filter coefficients, hop timing, and duration calculations accept the active `sampleRate` returned by the initialized `malgo.Device`.

### 4.5 Buffer Sizes vs. Analysis Window vs. Hop Size

Three distinct time scales must not be conflated:

| Parameter | Typical Value | Owner | Role |
| :--- | :--- | :--- | :--- |
| **OS Callback Period** (`PeriodSizeInFrames`) | `256`–`512` frames (~5.8–11.6 ms at 44.1 kHz; leave `0` initially or hint `256`–`512`) | `malgo` / OS Audio Engine | Chunk size delivered to the `Data` callback. Note: Windows WASAPI shared mode typically uses ~10 ms engine periods (~441 frames at 44.1 kHz / 480 frames at 48 kHz). |
| **DSP Analysis Window** (`N`) | **`2048` samples** (~46.4 ms at 44.1 kHz / ~42.7 ms at 48 kHz) | `domain/audio` | Sliding buffer analyzed per pitch estimate; governs lowest reliably detectable frequency (§8.2). |
| **DSP Hop Size** (`H`) | **`512` samples** (~11.6 ms at 44.1 kHz / ~10.7 ms at 48 kHz) | `application/audio` worker | Advance between consecutive pitch estimates (75% overlap). Produces ~86 estimates/s at 44.1 kHz (~93.75/s at 48 kHz) before UI throttling. |

### 4.6 Channel Selection and Mono/Stereo Handling

**[Acoustics / DSP Fact]** Electric guitars are **mono** instruments. When plugged into Input 1 (Left) of a typical 2-channel USB interface:
- Naive stereo averaging `(L + R) / 2` attenuates the guitar signal by **-6 dB** when Right is silent and injects preamp hiss/room noise if Right carries an open microphone.
- When stereo modulation/delay/reverb is active on a multi-FX processor, `(L + R) / 2` can also cause partial **phase cancellation** (comb filtering).

**[Design Decision]**
- Capture the device's **native channel count** when it is `1` (mono) or `2` (stereo). (For multi-channel interfaces with >2 inputs, request `miniaudio` downmix/selection of channels 1–2 in initial scope, and document full channel-pair routing as a future enhancement.)
- Extract a **mono `float32` frame** inside the DSP worker (outside the callback) according to `ChannelMode`:
  - `auto` *(default)*: On mono devices use Ch 0; on stereo devices compare short-term RMS energy between Left (Ch 0) and Right (Ch 1) with hysteresis and select the active channel (avoiding sudden flips near silence).
  - `left` (Ch 1): Always read Left channel (matches standard guitar Input 1).
  - `right` (Ch 2): Always read Right channel (supports users plugged into Input 2).
  - `mono_mix`: `(L + R) * 0.5` (useful for stereo acoustic recordings or balanced dual outputs).

### 4.7 Device Disconnection and Reconnection

- **Important `malgo` API Constraint:** Upstream `miniaudio` provides a unified `notificationCallback` (`ma_device_notification_type_disconnection`, `stopped`, `rerouted`, `started`). However, **`github.com/gen2brain/malgo`'s `DeviceCallbacks` struct exposes only `Data DataProc` and `Stop StopProc`** (`func()`).
- **[Design Decision]** Detect unplugs/disconnects using **two complementary mechanisms**:
  1. **`Stop` Callback Signal:** Sets an atomic flag and performs a non-blocking send to a buffered `chan struct{}` (capacity `1`) when the backend stops unexpectedly (not requested by Fretless).
  2. **Heartbeat Watchdog in the DSP Worker:** Tracks the timestamp of the last `Data` callback frame increment via `atomic.Int64`. If no new audio frames arrive within a timeout (e.g., `750 ms` while `status == listening`), treat the stream as stalled/disconnected.
- **Deadlock Prevention Rule (`miniaudio` manual):** **Never** call `device.Stop()` or `device.Uninit()` from inside the `Data` or `Stop` callback — doing so can deadlock the backend's internal worker thread. Always signal the control/worker goroutine to perform teardown outside the callback.
- **Recovery Policy (Initial Scope):** Transition cleanly to `error` (emitting `audio:status` with `code: "device_disconnected"` and a clear user message), release device handles, and let the user reconnect/click **Start Detection** (or re-select a device). Automatic background hot-plug polling/auto-reconnect is **deferred** to avoid fighting OS audio routers.

### 4.8 Cross-Platform Support Matrix

| Platform | Primary Backend (`miniaudio`) | Permissions / Packaging Requirements | CGO Build Prerequisites | Notable Platform Quirks |
| :--- | :--- | :--- | :--- | :--- |
| **Windows** *(Primary Dev)* | **WASAPI** (shared mode default; falls back to DSound/WinMM) | Windows Microphone privacy setting must allow desktop apps. | `CGO_ENABLED=1` + MinGW-w64 / GCC on `PATH`. | Shared mode engine period is commonly ~10 ms; Bluetooth headsets may switch to low-bandwidth hands-free profile (avoid recommending BT mics for guitar). |
| **macOS** | **CoreAudio** | `build/darwin/Info.plist` **must** declare `NSMicrophoneUsageDescription` ([architecture.md](./architecture.md) §5). OS TCC prompts on first capture; denial yields silent zeros or init error. | Xcode Command Line Tools (`clang`). | Sample rates often default to `48000 Hz` on built-in mics/interfaces; aggregate/multi-channel devices expose dynamic channel layouts. |
| **Linux** | **PulseAudio** (via PipeWire-Pulse on modern distros) / **ALSA** / **JACK** | User must belong to audio session (`pipewire`/`pulse`/`audio` group on raw ALSA). | `gcc` + standard libc/pthread/dl headers (no `portaudio-dev` needed). | Raw ALSA returns `-ENODEV` on USB unplug; PipeWire may expose multiple virtual monitor/sink nodes that should not be confused with hardware capture inputs. |

---

## 5. Pitch Detection Algorithm Research

Monophonic fundamental-frequency ($f_0$) estimation algorithms fall into **time-domain** (autocorrelation/difference), **frequency-domain** (FFT/spectral), **quefrency-domain** (cepstrum), and **probabilistic/ML** families. Each is evaluated below specifically for **guitar signals** spanning E2 (`82.41 Hz`) through D6/E6 (`1174.66–1318.51 Hz`).

### 5.1 Algorithms Evaluated

#### 1. YIN (de Cheveigné & Kawahara, 2002)
- **Mechanism:** Replaces raw autocorrelation with a squared **Difference Function** $d(\tau)$, normalizes it using the **Cumulative Mean Normalized Difference Function (CMNDF)** $d'(\tau)$ to remove zero-lag bias and suppress sub-harmonic/amplitude artifacts, selects the **first local minimum** below an absolute threshold (typically `0.10–0.15`), and refines $\tau$ via **parabolic interpolation**.
- **Strengths:** Strong resistance to both octave-up (harmonic) and octave-down (sub-harmonic) errors; inherently amplitude-invariant; works smoothly down to low guitar/bass notes (no artificial 80 Hz floor in the math); exposes a natural aperiodicity score $d'(\tau) \in [0, 1]$ for confidence (`1 - d'`).
- **Weaknesses:** Naive time-domain difference loop is $O(W \cdot \tau_{\max})$; sensitive to threshold selection on noisy pick attacks or heavily distorted signals; assumes quasi-periodic single source.

#### 2. McLeod Pitch Method / MPM (McLeod & Wyvill, 2005)
- **Mechanism:** Computes the **Normalized Square Difference Function (NSDF)** $n'(\tau) \in [-1, 1]$ (mathematically close to YIN's CMNDF: $n'(\tau) \approx 1 - d'(\tau)/2$), detects all positive **key maxima** between zero crossings, picks the first key maximum exceeding $k \cdot n'_{\max}$ (commonly $k = 0.80\text{–}0.93$), and applies parabolic interpolation.
- **Strengths:** Strong perceptual locking on musical instruments with clean onset tracking; intuitive clarity score ($n'(\tau_{\text{best}}) \in [0, 1]$); avoids choosing a single fixed absolute threshold because the cutoff scales relative to the frame's strongest peak.
- **Weaknesses:** On bridge-pickup or old-string guitar notes where the 2nd harmonic dramatically exceeds a weak fundamental, the peak at $\tau_0 / 2$ can slightly outscore $\tau_0$ and cause octave-up jumps if $k$ is set too aggressively; some naive open-source implementations impose high-frequency/low-frequency cutoffs near `80 Hz` that clip E2/D2 unless configured properly.

#### 3. Raw Autocorrelation Function (ACF)
- **Mechanism:** Multiplies a windowed signal frame by a delayed copy of itself and looks for the highest peak at non-zero lag $\tau$.
- **Strengths:** Conceptually simple; works decently on pure sine waves.
- **Weaknesses:** **[Acoustics / DSP Fact]** Suffers severe **octave errors** because peaks at $2\tau_0, 3\tau_0$ (sub-harmonics) and strong harmonics compete equally; window tapering biases peaks toward small lags (high frequencies); sensitive to the exponential decay envelope of plucked guitar strings. Unsuitable as a standalone modern guitar estimator.

#### 4. FFT Peak Picking
- **Mechanism:** Applies a tapering window (e.g., Hann), computes an FFT, and selects the bin with maximum magnitude.
- **Fatal Guitar Flaw — Frequency Resolution:** **[Acoustics / DSP Fact]** Bin spacing is $\Delta f = f_s / N$.
  - At $f_s = 44{,}100\text{ Hz}$ and $N = 2048$: $\Delta f = 44100 / 2048 = \mathbf{21.53\text{ Hz}}$.
  - Yet **E2 (`82.41 Hz`) and F2 (`87.31 Hz`) are only `4.90 Hz` apart**—more than **4× narrower** than a single FFT bin! Even with `N = 8192` (~186 ms window!), $\Delta f = 5.38\text{ Hz}$, still coarser than one low-E semitone and completely unusable for real-time latency.
- **Fatal Guitar Flaw — Missing Fundamental:** Peak picking assumes the fundamental is the loudest partial, which is routinely false on electric guitar bridge pickups and acoustic guitars.

#### 5. Harmonic Product Spectrum (HPS)
- **Mechanism:** Downsamples the magnitude FFT spectrum by integer factors $2, 3, 4, \dots$ and multiplies them together so harmonically aligned partials reinforce at $f_0$.
- **Strengths:** Handles missing/weak fundamentals far better than raw FFT peak picking.
- **Weaknesses:** Still inherits FFT bin quantization at low frequencies (requiring heavy zero-padding + log/parabolic interpolation); degraded by **wound-string inharmonicity** (upper harmonics shift sharp and drift out of exact integer-multiple alignment); susceptible to octave-up errors when high harmonics dominate.

#### 6. Power Cepstrum
- **Mechanism:** Inverse FFT of the log-magnitude spectrum, transforming harmonic spacing into a peak in the *quefrency* domain corresponding to $1/f_0$.
- **Strengths:** Separates harmonic periodicity from broad body/cabinet spectral envelopes (formants).
- **Weaknesses:** Poor low-frequency separation and smearing near E2 without long windows; sensitive to broadband pluck noise and inharmonicity; weak reliability compared to YIN/MPM on sustained decaying guitar notes.

#### 7. Other Notable Algorithms (Reviewed & Deferred)
- **YinFFT** (used as default in `aubio`): Computes YIN's difference/autocorrelation via FFT fast convolution (Wiener–Khinchin theorem), reducing complexity from $O(N^2)$ to $O(N \log N)$ while keeping YIN's accuracy. Strong **Phase 4.5 optimization target** if profiling justifies it.
- **pYIN** (Mauch & Dixon, 2014): Extends YIN with a Beta-distributed threshold producing multiple candidates per frame, decoded via a **Hidden Markov Model (HMM) + Viterbi**. Dramatically reduces frame-level octave errors in offline MIR/transcription, but full Viterbi decoding requires **lookahead buffering (added latency)** and higher complexity than needed for Fretless's real-time monophonic trainer.
- **SWIPE / SWIPE':** Spectral template matching against sawtooth harmonics. Accurate on music/voice, but more complex to implement and tune cleanly in pure Go than YIN.
- **CREPE / Neural Pitch Estimators:** Deep CNN pitch tracking yields strong noise robustness, but adds megabytes of model weights, ML inference runtime dependencies, and heavy CPU/GPU cost—overkill and out of alignment with Fretless's lightweight, local-only pure-Go domain.
- **Zero-Crossing Rate (ZCR):** Fast, trivial, and completely unusable for real guitar tones because harmonic overtones cause multiple extra zero crossings per fundamental cycle.

### 5.2 Objective Algorithm Comparison Matrix

| Algorithm | Domain | Pitch Accuracy (Clean Guitar) | Low-E2 (`82.4 Hz`) Performance | Harmonic / Octave-Error Resistance | Noise & Attack Tolerance | Window / Latency Profile | Computational Cost (Naive) | Implementation Complexity (Pure Go) | Suitability for Fretless |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **YIN** | Time | **High** (sub-cent w/ parabolic interp.) | **Excellent** (no hard low-Hz floor) | **High** (CMNDF + first-dip threshold) | Good (with RMS gate + stability filter) | Moderate (`N=2048`, ~46 ms) | $O(W \cdot \tau_{\max})$ | **Low** (~100 LOC, zero deps) | **Best Initial Fit** |
| **MPM** | Time | **High** (sub-cent w/ parabolic interp.) | Good (requires careful low-Hz bounds) | **High** (relative key-max threshold) | **Very Good** (smooth onset tracking) | Moderate (`N=2048`, ~46 ms) | $O(W \cdot \tau_{\max})$ | **Low** (~120 LOC, zero deps) | **Strong Runner-Up / Benchmark Peer** |
| **YinFFT** | Time/Freq | **High** (equivalent to YIN) | **Excellent** | **High** | Good | Moderate (`N=2048`, ~46 ms) | **$O(N \log N)$** | Medium (needs FFT helper) | **Recommended Phase 4.5 Upgrade if Needed** |
| **pYIN** | Time + HMM | **Very High** | **Excellent** | **Very High** | **Excellent** | Higher (Viterbi lookahead latency) | High | High | Deferred (offline / heavy) |
| **ACF (Raw)** | Time | Fair | Fair–Good | **Poor** (frequent octave errors) | Poor | Moderate | $O(W \cdot \tau_{\max})$ | Low | Not Recommended |
| **FFT Peak** | Frequency | **Poor** at low notes ($\Delta f = 21.5\text{ Hz}$) | **Very Poor** | **Very Poor** (missing fundamental) | Poor | Poor (needs `N ≥ 8192`) | $O(N \log N)$ | Low | Not Recommended |
| **HPS** | Frequency | Fair (bin-limited) | Poor–Fair | Fair–Good | Fair | Poor–Moderate | $O(N \log N)$ | Medium | Not Recommended |
| **Cepstrum** | Quefrency | Fair | Poor–Fair | Fair | Poor–Fair | Poor–Moderate | $O(N \log N)$ | Medium | Not Recommended |
| **CREPE (CNN)** | ML / Time | **Very High** | **Excellent** | **Very High** | **Excellent** | High (inference overhead) | Very High (ML model) | High (runtime + weights) | Out of Scope / Overkill |

---

## 6. Recommended Pitch Detection Approach

### 6.1 Recommendation

**[Design Decision]** Use **time-domain YIN with parabolic interpolation** as Fretless's initial monophonic pitch estimator inside `internal/domain/audio`, placed behind a minimal, single-method **`PitchEstimator` interface** so:
- **MPM** can be benchmarked head-to-head on prerecorded guitar WAV fixtures during Phase 4.5 without changing callers.
- **YinFFT** ($O(N \log N)$ FFT-accelerated difference calculation) can drop in later if profiling ever shows naive time-domain YIN consuming unacceptable CPU on lower-end machines.

### 6.2 Why YIN (Grounded in Engineering Trade-Offs, Not Popularity)

1. **Mathematically eliminates low-E2 bin quantization:** Operating in the time domain measures lag $\tau$ in fractional samples (via parabolic interpolation), giving sub-Hz precision at `82.41 Hz` with `N = 2048` instead of FFT's `21.53 Hz` bin spacing.
2. **Handles weak/missing fundamentals naturally:** Because YIN compares waveform self-similarity across lag $\tau$, a signal dominated by the 2nd and 3rd harmonics of `82.41 Hz` still repeats with true period $T_0 = 12.13\text{ ms}$, producing a deep CMNDF minimum at $\tau_0$.
3. **Zero external dependencies in `internal/domain/audio`:** Pure Go stdlib only (`math`), trivially unit-testable with `go test` without CGO or audio hardware.
4. **Deterministic, bounded lag search:** Guitar range limits $\tau$ cleanly:
   - Default `minFreq = 60.0 Hz` (covers Standard E2 `82.41 Hz`, Drop D2 `73.42 Hz`, Eb Standard `77.78 Hz`, and 7-string B1 `61.74 Hz` with margin).
   - Default `maxFreq = 1400.0 Hz` (covers 22-fret D6 `1174.66 Hz` and 24-fret E6 `1318.51 Hz` with margin).
   - At `44,100 Hz`: $\tau_{\min} = \lfloor 44100 / 1400 \rfloor = 31$, $\tau_{\max} = \lceil 44100 / 60 \rceil = 735$.
   - Integration window $W = N - \tau_{\max} \ge 1024$ (using fixed **`W = 1024`** when `N = 2048`, ensuring every lag $\tau \le 1024$ stays strictly in bounds).
5. **Natural confidence signal:** The CMNDF dip value $d'(\tau_{\text{best}})$ directly quantifies aperiodicity (`0` = perfectly periodic, `1` = aperiodic noise), yielding `confidence = clamp(1.0 - d'(tauBest), 0.0, 1.0)`.
6. **Acceptable cost for a single monophonic stream:** At `W = 1024`, $\tau_{\max} = 735$, naive YIN evaluates ~750k multiply-subtract-accumulate ops per hop (~86 hops/s) — straightforward to measure with Go benchmarks in Phase 4.2 and optimize to YinFFT in Phase 4.5 only if needed.

### 6.3 Mathematical Specification (Core Steps)

Given a mono `float32` buffer $x[0 \dots N-1]$ and active sample rate $f_s$, with integration window $W = 1024$ and lag bounds $[\tau_{\min}, \tau_{\max}]$:

1. **Difference Function** (for $\tau = 0 \dots \tau_{\max}$):
   $$d(\tau) = \sum_{j=0}^{W-1} \bigl(x[j] - x[j + \tau]\bigr)^2$$

2. **Cumulative Mean Normalized Difference Function (CMNDF):**
   $$d'(\tau) = \begin{cases} 1, & \tau = 0 \\ \dfrac{d(\tau)}{\frac{1}{\tau}\sum_{k=1}^{\tau} d(k)}, & \tau > 0 \end{cases}$$

3. **Absolute Thresholding (First-Dip Local Minimum):**
   - Scan $\tau$ from $\tau_{\min}$ to $\tau_{\max}$ for the **first** lag where $d'(\tau) < \theta$ (initial default **$\theta = 0.12$**, tunable in `[0.10, 0.20]`).
   - Continue advancing while $d'(\tau + 1) < d'(\tau)$ to reach the true local minimum $\tau^*$.
   - *Fallback (only for confidence reporting, never forced lock):* If no dip falls below $\theta$, optionally report the global minimum only as an **unvoiced / low-confidence** candidate so the stability gate rejects it cleanly.

4. **Parabolic Interpolation (Sub-Sample Precision):**
   For interior minimum $0 < \tau^* < \tau_{\max}$ with neighbors $y_{-1} = d'(\tau^* - 1)$, $y_0 = d'(\tau^*)$, $y_{+1} = d'(\tau^* + 1)$:
   $$\delta = \frac{y_{-1} - y_{+1}}{2\,(y_{-1} - 2y_0 + y_{+1})}, \qquad \tau_{\text{refined}} = \tau^* + \delta$$
   Guard against near-zero denominator ($|y_{-1} - 2y_0 + y_{+1}| < 10^{-12}$), and clamp $|\delta| \le 0.5$.

5. **Frequency & Confidence:**
   $$f_0 = \frac{f_s}{\tau_{\text{refined}}}, \qquad \text{confidence} = \text{clamp}\bigl(1.0 - d'(\tau^*),\, 0.0,\, 1.0\bigr)$$

*(Sub-harmonic check against $2\tau^*$ is discussed in §8.1 to mitigate octave-up harmonic errors without introducing octave-down regressions.)*

---

## 7. Signal Processing Pipeline

### 7.1 Initial Implementation vs. Deferred Techniques

To avoid overengineering Phase 4, each DSP stage is explicitly classified:

| Stage | Technique | Status | Rationale |
| :--- | :--- | :--- | :--- |
| **1. Channel Extraction** | Select single mono channel (`auto` / `left` / `right`) or `mono_mix` from interleaved `FormatF32`. | **Initial (Essential)** | Prevents -6 dB loss and noise injection on 2-channel USB interfaces. |
| **2. DC Offset Removal** | Single-pole high-pass DC blocker ($y[n] = x[n] - x[n-1] + R \cdot y[n-1]$, $R \approx 0.995$). | **Initial (Essential)** | Low-cost USB interfaces and preamps frequently carry small DC bias that skews RMS and difference sums. |
| **3. Band-Limiting Filters** | Lightweight 2nd-order Butterworth IIR **HPF** (~55 Hz) + **LPF** (~1500–1800 Hz) applied to the *DSP analysis copy* (keep raw RMS/clipping check pre-filter). | **Initial (Essential)** | HPF attenuates 50/60 Hz mains hum and handling rumble; LPF attenuates harsh pick clatter, fret buzz, and high-gain distortion fizz. |
| **4. RMS, dBFS & Clipping** | Per-hop RMS (`sqrt(mean(x^2))`), `20*log10(rms)`, and peak check (`|x| >= 0.99`). | **Initial (Essential)** | Drives `audio:level` meter, clipping warning, and silence noise gate. |
| **5. Noise Gate (Hysteresis)** | Open threshold from `AudioSettings.DetectionThreshold` (e.g., default `-45 dBFS`); close threshold `4–6 dB` lower. | **Initial (Essential)** | Suppresses ambient room noise, idle hiss, and decaying note tails without chattering at the threshold boundary. |
| **6. Input Normalization / AGC** | Gain scaling / automatic gain control before YIN. | **Not Needed** | **[Acoustics / DSP Fact]** YIN's CMNDF divides $d(\tau)$ by its running mean, making it mathematically **scale-invariant**. AGC would only amplify background noise during silence. |
| **7. Tapering Window (Hann/Hamming)** | Multiply time-domain frame by bell curve before YIN. | **Not Needed (for YIN)** | **[Acoustics / DSP Fact]** YIN uses a **rectangular window**; bell tapering attenuates samples near edges and biases difference lags. Windowing applies only to FFT/YinFFT methods. |
| **8. Pitch Estimation** | YIN + parabolic interpolation (§6.3). | **Initial (Essential)** | Core monophonic $f_0$ estimator. |
| **9. Confidence Scoring** | `confidence = 1 - d'(tauBest)`, gated by minimum threshold (e.g., `>= 0.80` initial candidate, tunable). | **Initial (Essential)** | Rejects pick transients, fret buzz, muted dead notes, and chords. |
| **10. Temporal Stability Filter** | Multi-frame confirmation (2–3 consecutive consistent hops), 3-frame rolling median (in Hz/fractional MIDI), and semitone-boundary hysteresis (±5–10 cents around ±50-cent midpoints). | **Initial (Essential)** | Eliminates single-frame octave glitches, unstable attacks, and note-name flicker. |
| **11. Onset / Energy-Jump Reset** | Fast RMS rise detector (e.g., > +6 dB jump within 1–2 hops) clears prior median history and briefly waits for post-attack stability. | **Initial (Lightweight)** | Ensures rapid note transitions do not smear old pitches into newly plucked notes. |
| **12. Harmonic / Sub-Harmonic Verification** | Compare $d'(\tau^*)$ vs. $d'(2\tau^*)$ when $f_0 \ge 150\text{ Hz}$ and $2\tau^* \le \tau_{\max}$. | **Phase 4.3 Tuning** | Only enabled if real-guitar WAV fixtures show octave-up lock on bridge pickups. |
| **13. Spectral Noise Suppression** | Adaptive noise-floor profiling / Wiener filtering. | **Deferred** | Complex, risk of distorting harmonic phase/envelope; unnecessary for typical direct USB/clean guitar input. |
| **14. Neural Onset / pYIN HMM** | Viterbi sequence decoding or ML onset detectors. | **Deferred** | Adds lookahead latency and runtime complexity beyond initial product needs. |

> **Filter State Note:** Apply the DC blocker and biquad HPF/LPF **sequentially on incoming hop samples** (maintaining continuous filter state across hops) *before* writing into the sliding `N = 2048` DSP analysis buffer—never re-filter the entire overlapping `2048` window from scratch on every hop, which would introduce edge discontinuities and waste CPU.

### 7.2 Temporal Stability State Machine

```mermaid
stateDiagram-v2
    [*] --> Silent
    Silent --> AttackOrUnstable: "RMS >= GateOpen"
    AttackOrUnstable --> Silent: "RMS < GateClose"
    AttackOrUnstable --> Locked: "K consecutive frames: Conf >= MinConf & spread <= tol"
    Locked --> AttackOrUnstable: "Onset spike (RMS jump) OR large pitch jump"
    Locked --> Locked: "Sustained note (3-frame median + boundary hysteresis)"
    Locked --> DecayHold: "Conf drops below MinConf while RMS >= GateClose"
    DecayHold --> Locked: "Conf recovers within HoldFrames"
    DecayHold --> Silent: "RMS < GateClose OR HoldFrames expired"
```

- **Attack suppression:** During initial `2–3` hops after silence or an onset jump (~20–35 ms), `AttackOrUnstable` suppresses transient garbage from being displayed as a confirmed note.
- **Decay hold:** When a sustained note fades naturally into noise, holding briefly (e.g., `2–4` hops) avoids strobing the SVG highlight before clearing cleanly to `Silent`.
- **Stability score (`Stability ∈ [0, 1]`):** Computed over a short sliding window (e.g., last 5 voiced frames) from the maximum pitch dispersion in cents (e.g., `clamp(1.0 - (stdDevCents / 35.0), 0.0, 1.0)`), scaled down to `0` while `AttackOrUnstable` or `Silent`.

---

## 8. Guitar-Specific Detection Challenges

### 8.1 Fundamental Frequency vs. Harmonics

**[Acoustics / DSP Fact]** Real plucked guitar strings rarely have the fundamental ($f_0$) as their strongest spectral peak:
- **Bridge pickups** sit close to the bridge saddle where the fundamental vibration node has small displacement, routinely making the **2nd or 3rd harmonic stronger than $f_0$**.
- **Wound-string stiffness (inharmonicity):** Thick wound strings (Strings 6–4) act partially as stiff bars, stretching upper partials slightly sharp:
  $$f_n = n \cdot f_0 \sqrt{1 + B n^2}$$
  where $B > 0$ is the string's inharmonicity coefficient.
- **Distortion / overdrive** applies nonlinear waveshaping that generates dense even and odd harmonics and intermodulation products, flattening waveform crests and boosting upper overtones.
- **Missing fundamental:** Even if an EQ, high-pass filter, or small pickup severely attenuates `82.41 Hz`, the sum of harmonics (`164.82 Hz`, `247.23 Hz`, `329.63 Hz`, ...) still repeats every `12.13 ms`.

**Mitigation Strategy in Fretless:**
1. **Time-domain YIN (`CMNDF`):** Looks for the **longest-period (lowest-frequency) strong repetition** via first-dip scanning—inherently robust against missing/weak fundamentals.
2. **Low-pass filter (~1500–1800 Hz):** Attenuates high-frequency harmonic clutter and distortion fizz above E6 (`1318.5 Hz`) while preserving the fundamental and lower harmonics needed for periodicity.
3. **Optional octave-up sanity check (Phase 4.3):** If the chosen lag $\tau^*$ corresponds to a frequency above ~150 Hz and $2\tau^* \le \tau_{\max}$, verify whether $d'(2\tau^*)$ is also deep (e.g., $< 0.12$ and comparable to $d'(\tau^*)$). Only prefer $2\tau^*$ if corroborated across consecutive frames—avoiding false octave-down jumps when a true high note is played.
4. **Clear user expectation:** Document in the UI (compact tip/hint) that clean/neck-pickup signals track most accurately; heavy high-gain distortion and octave/reverb FX reduce confidence.

### 8.2 Low-Frequency Notes (`E2 = 82.41 Hz` and Alternate Tunings)

**[Acoustics / DSP Fact]** Reliable time-domain periodicity detection requires observing at least **~2 complete wave cycles** inside the analysis buffer (and for YIN with fixed lag comparison window $W = N - \tau_{\max}$, both $W$ and $\tau_{\max}$ must accommodate the fundamental period $T_0 = 1/f_0$):

| Note (Sounding Pitch) | Tuning Context | Frequency (Hz) | Period $T_0$ (ms) | Samples / Cycle @ 44.1 kHz | Samples / Cycle @ 48 kHz | 2 Cycles (ms) | Fit in `N=2048` (`W=1024`)? |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :--- |
| **`E1`** (MIDI 28) | Future 4-str bass | `41.20` | `24.27` | `1070` | `1165` | `48.54` | **No** — needs `N = 4096` |
| **`B1`** (MIDI 35) | Future 7-str low B | `61.74` | `16.20` | `714` | `777` | `32.40` | Tight (borderline @ 48 kHz) |
| **`D2`** (MIDI 38) | Drop D / DADGAD | `73.42` | `13.62` | `601` | `654` | `27.24` | **Yes** (`W` holds ~1.5–1.7 cycles, `N` holds ~3.1–3.4) |
| **`Eb2`** (MIDI 39) | Eb Standard | `77.78` | `12.86` | `567` | `617` | `25.71` | **Yes** |
| **`E2`** (MIDI 40) | **Standard Low E** | **`82.41`** | **`12.13`** | **`535`** | **`582`** | **`24.27`** | **Yes** (`N` holds **~3.5–3.8 cycles**) |
| **`A2`** (MIDI 45) | Standard String 5 | `110.00` | `9.09` | `401` | `436` | `18.18` | **Yes** |
| **`E4`** (MIDI 64) | Standard String 1 | `329.63` | `3.03` | `134` | `146` | `6.07` | **Yes** |
| **`D6`** (MIDI 86) | 22-fret Str 1 Fret 22 | `1174.66` | `0.85` | `38` | `41` | `1.70` | **Yes** |
| **`E6`** (MIDI 88) | 24-fret Str 1 Fret 24 | `1318.51` | `0.76` | `33` | `36` | `1.52` | **Yes** |

**Resolution vs. Latency Trade-off (`[Design Decision]`):**
- **`N = 2048` @ 44.1 kHz (~46.4 ms) / 48 kHz (~42.7 ms)** with **`H = 512` (~10.7–11.6 ms)** is the sweet spot for standard 6-string guitar tunings (including Drop D and Eb Standard): it spans >3 full cycles of `E2` and >3 cycles of `D2` while keeping single-note responsiveness quick.
- **`N = 1024` (~23.2 ms)** is **too short** for reliable low-E2/Drop-D detection because `W = 512` cannot even fit one full `E2` period (`535` samples at 44.1 kHz).
- **`N = 4096` (~92.9 ms)** doubles latency unnecessarily for 6-string guitar, though it should be used later if **7-string (`B1`)** or **bass (`E1`)** tunings are enabled in Fretless.

### 8.3 Note Transitions and Expressive Playing

| Signal Event | Acoustic Behavior | Expected Pipeline Behavior |
| :--- | :--- | :--- |
| **Pick attack (initial ~10–30 ms)** | Broadband non-harmonic burst, fret buzz, high crest factor. | Energy-jump onset reset clears old history; `AttackOrUnstable` suppresses display until 2–3 consistent voiced hops agree. |
| **Sustained note** | Smooth harmonic decay, stable period. | High `Confidence` & `Stability`; locked pitch updates cents continuously; MIDI note held steady via boundary hysteresis. |
| **Decay tail / silence** | Harmonic energy drops toward noise floor; pitch jitters. | Low `Confidence` triggers brief `DecayHold` (~2–4 hops), then `GateClose` clears the detected note cleanly. |
| **Muted / dead notes** | Very short broadband thump with no stable pitch. | Fails confidence threshold and/or confirmation hop count; **not** shown as a false note. |
| **Rapid note changes (scale runs)** | Quick successive plucks separated by brief attacks. | Short hop (`~11 ms`) + small confirmation count (`2–3` hops) allows tracking clean eighth/quarter-note practice runs without trailing stale notes; onset reset avoids cross-note median smearing. |
| **Vibrato & natural pitch drift** | Smooth cyclic pitch modulation (typically ±10–40 cents) or slight sharp initial pluck (~5–20 cents sharp on hard pick strokes). | Continuous Hz & cents track the fluctuation smoothly; discrete MIDI note stays locked unless deviation sustainably crosses the hysteresis zone (e.g., ±58 cents past current note center). *(Reminder: teaching vibrato/bends is out of scope per [product-design.md](./product-design.md) §12, but the detector must behave gracefully when a user naturally applies vibrato.)* |

### 8.4 Pitch vs. Fretboard Location (Crucial Domain Boundary)

**[Acoustics / DSP Fact]** Because adjacent guitar strings overlap in pitch range (intervals of P4-P4-P4-M3-P4 in Standard tuning), a detected frequency uniquely identifies an absolute **pitch** (`MIDINote`), **never** a unique physical `(string, fret)`.

Examples on a **22-fret Standard 6-string** guitar (aligned with [domain-model.md](./domain-model.md) §5.3):
- **`A3` (MIDI `57`, `220.00 Hz`)** → **4 valid locations:** `(3, 2)`, `(4, 7)`, `(5, 12)`, `(6, 17)`.
- **`E4` (MIDI `64`, `329.63 Hz`)** → **5 valid locations:** `(1, 0)`, `(2, 5)`, `(3, 9)`, `(4, 14)`, `(5, 19)`.

**[Design Decision]**
- `internal/domain/audio` knows **nothing** about strings, frets, tunings, or scales.
- `internal/domain/music` exposes `LocationsForPitch(instrument, midiNote)` and `ScaleInstance.DegreeOf(pitchClass)`.
- `internal/application/audio` joins the two, returning **every** plausible `FretLocation` within `InstrumentConfig.FretCount` and the user's optional `StringRange` filter. The UI highlights all returned locations and must never claim a single physical fret.

---

## 9. Go Backend Architecture

### 9.1 Package Layout and Responsibility Boundaries

Aligned directly with [architecture.md](./architecture.md) §3:

| Package | Responsibility | Allowed Imports | Key Components |
| :--- | :--- | :--- | :--- |
| **`internal/domain/audio`** | Pure acoustic/DSP logic and value objects. Zero hardware, UI, or guitar knowledge. | Go stdlib only (`errors`, `math`, `time`, `fmt`) | `DetectedPitch`, `AudioLevel`, `AudioStatus`, `AudioError`, `AudioErrorCode`, `DCBlocker`, `BiquadFilter`, `RMSMeter`, `NoiseGate`, `PitchEstimator` interface, `YINEstimator`, `StabilityFilter`, `HzToMIDI` / `CentsOffset` (delegating or matching `domain/music` formula cleanly). |
| **`internal/application/audio`** | Orchestration use cases, worker lifecycle, port interfaces, `domain/music` projection, event throttling. | `domain/audio`, `domain/music`, `domain/settings`, stdlib | `AudioCapturePort`, `EventEmitter`, `SettingsReader` ports; `UseCases` (`ListInputDevices`, `StartDetection`, `StopDetection`, `UpdateDetectionContext`, `Shutdown`); DSP worker goroutine; `ChannelExtractor`; `PitchMappingResult` assembly; 20–30 Hz event throttler. |
| **`internal/infrastructure/audio`** | Concrete `malgo` hardware adapter, device enumeration, lock-free SPSC ring buffer, disconnect watchdog signal. | `application/audio`, `domain/audio`, `github.com/gen2brain/malgo`, stdlib (`sync/atomic`, `unsafe`, `encoding/binary`) | `MalgoEngine`, `MalgoStream`, `Float32RingBuffer` (pre-allocated power-of-2 SPSC), device ID serialization, `Stop` callback bridge. |
| **`internal/delivery/wails`** | Thin Wails v3 adapter translating RPC calls, DTOs, typed events, and lifecycle hooks. | `application/audio`, `domain/*`, `wails/v3/pkg/application`, stdlib | `AudioService` (`ServiceShutdown`), `EventEmitter` adapter, `audio:pitch` / `audio:level` / `audio:status` registration in `events.go`, DTOs in `dto.go`, error mapping in `errors.go`. |

> **Avoiding Music-Theory Formula Duplication:** `internal/domain/music` is the single source of truth for 12-TET pitch conversions ([AGENTS.md](../AGENTS.md)). `internal/domain/audio` outputs `FrequencyHz`, `Confidence`, `Stability`, and `Timestamp`; `internal/application/audio` converts `FrequencyHz` using `domain/music`'s `FreqToMIDI(freq, refA4Hz)` / `CentsOffset` helpers (or shares the exact pure conversion without duplicating formula constants). If `domain/audio.DetectedPitch` carries `NearestMIDI` and `Cents` as in [domain-model.md](./domain-model.md) §12, `application/audio` populates those fields from `domain/music` during frame evaluation—keeping both packages free of circular imports.

### 9.2 Concurrency, Real-Time Callbacks, and CGO Constraints

```mermaid
flowchart TB
    subgraph OSThread["OS Real-Time Audio Thread (C / miniaudio)"]
        CB["malgo Data Callback (copy PCM bytes -> SPSC ring buffer, zero allocs)"]
        StopCB["malgo Stop Callback (atomic flag + non-blocking signal)"]
    end

    subgraph Shared["Pre-Allocated Lock-Free Boundary"]
        RB["Float32RingBuffer (power-of-2, atomic head/tail)"]
        FramesAt["atomic.Int64 lastFrameUnixNano"]
        StopCh["chan struct{} (buffered: 1)"]
    end

    subgraph Worker["DSP Worker Goroutine (Go)"]
        Loop["Select / Poll (ctx.Done, StopCh, hop timer / signal)"]
        DSP["Pre-allocated Scratch Buffers (Extract -> DC -> IIR -> RMS -> YIN -> Stability)"]
        Map["domain/music: Pitch -> SpelledNote + Scale Check + All FretLocations"]
        Throttle["Rate Limiter (20-30 Hz max, deduplicate)"]
    end

    subgraph Wails["Wails v3 Runtime"]
        Emit["app.Event.Emit (audio:pitch / audio:level / audio:status)"]
    end

    CB --> RB
    CB --> FramesAt
    StopCB --> StopCh
    RB --> Loop
    FramesAt --> Loop
    StopCh --> Loop
    Loop --> DSP --> Map --> Throttle --> Emit
```

Key Go / CGO / real-time engineering rules (informed by Ross Bencina's *Real-time audio programming 101* and official Go `cgo` / GC documentation):

1. **Real-Time Callback Discipline:** Inside `malgo`'s `Data` callback, **never**:
   - allocate Go heap memory (`make`, `append` beyond cap, escaping closures, `fmt.Sprintf`),
   - acquire mutexes (`sync.Mutex`), block on unbuffered channels, or do disk/network/DB I/O,
   - call logging (`log.Printf`, `slog`) or Wails APIs (`app.Event.Emit`),
   - call `device.Stop()` or `device.Uninit()`.
2. **CGO Callback Overhead Awareness:** C-to-Go callbacks (as used internally by `malgo`) must attach the foreign OS thread to Go's runtime (`g0` stack) on each invocation, making them significantly heavier than Go-to-C calls. Batching audio in `PeriodSizeInFrames` chunks (e.g., `256`–`512` frames, only ~86–172 callbacks/sec) keeps that overhead small while letting the callback do a single fast slice copy into the ring buffer.
3. **Lock-Free SPSC Ring Buffer:** Size the pre-allocated `Float32RingBuffer` as a power of two (e.g., `16384` samples ≈ `371 ms` mono buffer at 44.1 kHz, or `32768` interleaved `float32` slots ≈ `128 KB` for stereo). Use `atomic.Uint64` write/read indices so producer (callback) and consumer (DSP worker) never share a mutex. On overrun (worker stalled), **drop incoming frames or overwrite oldest safely** and increment an atomic overrun counter—never block the OS audio callback.
4. **Zero-Allocation Steady-State DSP Loop:** Pre-allocate `analysisBuf` (`N`), `diffBuf` (`tauMax+1`), `cmndfBuf` (`tauMax+1`), `hopBuf` (`H * maxChannels`), and scratch slices once when starting a detection session. Reusing them eliminates GC churn and prevents stop-the-world / assist pauses from causing jitter or ring-buffer overruns.
5. **Race-Free Context Updates:** When the user switches the active scale, root key, or `StringRange` mid-session via `UpdateDetectionContext`, store the immutable detection context snapshot in an `atomic.Pointer[DetectionContext]` so the DSP worker reads it lock-free on every hop.
6. **Clean Shutdown Ordering:**
   - `main.go` registers `AudioService` **after** `SettingsService` ([architecture.md](./architecture.md) §4).
   - Wails v3 invokes `ServiceShutdown()` in **reverse registration order**, so `AudioService.ServiceShutdown()` runs first:
     1. Cancel the DSP worker `context.Context`.
     2. Stop and uninitialize `malgo.Device` (outside callbacks).
     3. Wait on `sync.WaitGroup` for the worker goroutine to exit.
     4. Uninit and free `malgo.Context`.
     5. Only after all audio goroutines finish does SQLite close.

---

## 10. Wails and Frontend Integration

### 10.1 RPC Commands (`AudioService` in `internal/delivery/wails`)

| Method | Purpose | Request / Response | Notes |
| :--- | :--- | :--- | :--- |
| `ListInputDevices()` | Enumerate OS capture devices + native metadata. | `() -> ([]AudioInputDeviceDTO, error)` | Safe when idle or listening; never interrupts an active stream. |
| `StartDetection(req)` | Validate config, open `malgo` stream, start DSP worker. | `(StartDetectionRequestDTO) -> error` | Stops any existing active stream cleanly first; emits `audio:status`. |
| `StopDetection()` | Cancel DSP worker, close `malgo` device, return to `idle`. | `() -> error` | Idempotent (safe to call when already `idle`). |
| `UpdateDetectionContext(req)` | Update active `scaleID`, `rootKey`, optional `stringRange`, or tuning without restarting audio hardware. | `(DetectionContextDTO) -> error` | Atomic swap; zero capture glitch when changing scales/keys. |

- Helper methods remain unexported (`camelCase`) or marked `//wails:internal` / `//wails:ignore`.
- Never hand-edit `frontend/bindings/`; always regenerate with `wails3 generate bindings -ts -clean`.

### 10.2 Typed Pub/Sub Events

Registered at startup via `application.RegisterEvent[T]` in `internal/delivery/wails/events.go`:

| Event Name | Payload Type | Emit Policy & Throttling | Purpose |
| :--- | :--- | :--- | :--- |
| **`audio:pitch`** | `PitchDetectedEvent` | Emitted when a stable note locks, updates meaningfully (e.g., new MIDI note, >= 2 cents shift, or confidence/stability delta), or clears to silent (`active: false`). **Capped at ~20–30 Hz max** (every ~33–50 ms). | Drives note readout, Hz/cents display, scale-membership badge, confidence/stability indicators, and SVG fretboard overlay. |
| **`audio:level`** | `AudioLevelEvent` | Emitted periodically at **~20–30 Hz** while `status == listening` (and once with zeroed levels on stop). | Drives input level meter and clipping indicator. |
| **`audio:status`** | `AudioStatusEvent` | Emitted immediately on state transitions (`idle` ↔ `listening` ↔ `error`), device disconnect, or permission failure. | Keeps UI status, active device label, and error banner synchronized. |

### 10.3 Frontend Consumption & Visual Isolation

- **IPC isolation:** React components never import `frontend/bindings/*` directly. Calls go through `frontend/src/features/audio-detection/api/`; events subscribe via `frontend/src/shared/wails/useWailsEvent.ts`, which **always** returns the `unsubscribe` cleanup from `@wailsio/runtime` `Events.On`.
- **High-frequency render isolation ([architecture.md](./architecture.md) §7):**
  - Static fretboard geometry (wood/neck, frets, inlays, nut, strings, scale-note circles) is memoized independently of `detected` state.
  - Only the dedicated SVG `detected` overlay layer re-renders at 20–30 Hz, showing the temporary animated outline described in [front-end-design.md](./front-end-design.md) §6 without layout shifts.
- **Dark-only UI feedback ([front-end-design.md](./front-end-design.md) §§3–4):**
  - Detected note name & octave: prominent `Inter` text; frequency (Hz) & cents offset: optional `IBM Plex Mono`.
  - Scale membership conveyed with **both text/icon and color** (e.g., `Root` badge + orange `#fb8b24`, `In Scale` badge + deep teal `#0f4c5c`, `Outside Scale` label + muted neutral/burnt orange outline).
  - Confidence & stability: labeled meter/pill (e.g., `Stable` / `Settling` / `Weak Signal`), never color alone.
  - Clipping warning (`Clipped` badge in crimson `#9a031e` / burnt orange `#e36414`) and actionable error states (`#9a031e`) for unplugged devices or denied microphone permissions.

### 10.4 End-to-End Lifecycle Sequence

```mermaid
sequenceDiagram
    actor User
    participant FE as AudioDetection (React)
    participant Hook as useWailsEvent
    participant Svc as AudioService (Wails v3)
    participant UC as audio.UseCases + DSP Worker
    participant Malgo as MalgoEngine (miniaudio)

    User->>FE: Select Device & Click Start
    FE->>Svc: StartDetection(deviceID, scaleContext)
    Svc->>UC: Start(ctx, cfg)
    UC->>Malgo: OpenStream(cfg) + Start()
    Malgo-->>UC: actualSampleRate, actualChannels
    UC-->>Svc: ok
    Svc-->>FE: audio:status ("listening", deviceName)

    loop Live Guitar Audio (hop = 512 samples)
        Malgo->>UC: PCM frames via lock-free SPSC ring buffer
        UC->>UC: Filter -> RMS Gate -> YIN -> Stability -> Music Map
        UC->>Svc: Throttled Emit (<= 20-30 Hz)
        Svc-->>Hook: audio:pitch / audio:level
        Hook-->>FE: Update Readout + Isolated SVG Overlay
    end

    alt USB Device Disconnected
        Malgo-->>UC: Stop callback / heartbeat timeout
        UC->>Malgo: Teardown device safely (outside callback)
        UC->>Svc: Emit audio:status ("error", "device_disconnected")
        Svc-->>FE: Show disconnect banner + clear detected overlay
    else App Closing
        Svc->>UC: ServiceShutdown() -> cancel ctx, stop stream, wait WG
        UC->>Malgo: Stop + Uninit Device + Free Context
    end
```

---

## 11. Data Contracts

### 11.1 Distinguishing Pitch and Fretboard Concepts

To preserve strict separation between acoustics, music theory, and instrument geometry ([domain-model.md](./domain-model.md) §§3, 12):

| Concept | Layer Owner | Representation | Example (`A3` plucked on String 4, Fret 7) |
| :--- | :--- | :--- | :--- |
| **Raw Frequency** | `domain/audio` | `float64` (Hz) | `220.41` Hz |
| **Detected Pitch** | `domain/audio` (MIDI/cents computed via `domain/music`) | `DetectedPitch` (`FrequencyHz`, `NearestMIDI`, `Cents`, `Confidence`, `Stability`, `Timestamp`) | `220.41 Hz`, `MIDI 57`, `+3.2¢`, conf `0.94`, stab `0.91` |
| **Pitch Class** | `domain/music` | `music.PitchClass` (`0..11`) | `9` (`A`) |
| **Octave** | `domain/music` | `int` (SPN **sounding** octave) | `3` |
| **Spelled Note** | `domain/music` | `music.SpelledNote` (context-aware via scale/key or sharp/flat pref) | `A` (`Letter: A, Accidental: 0`) |
| **Possible Fretboard Locations** | `domain/music` (joined in `application/audio`) | `[]music.FretLocation` | `[(3,2), (4,7), (5,12), (6,17)]` (Standard 6-str, 22 frets) |

> **Reuse Note:** Do **not** redefine `music.PitchClass`, `music.SpelledNote`, `music.MIDINote`, `music.FretLocation`, `music.ScaleDegree`, or `settings.AudioSettings`. Reference `internal/domain/music` and `internal/domain/settings` directly as defined in [domain-model.md](./domain-model.md) §12.

### 11.2 Illustrative Go Structs

#### `internal/domain/audio` (Go standard library only)

```go
package audio

import "time"

type AudioStatus string

const (
	StatusIdle      AudioStatus = "idle"
	StatusListening AudioStatus = "listening"
	StatusError     AudioStatus = "error"
)

type ChannelMode string

const (
	ChannelAuto    ChannelMode = "auto"     // Mono -> ch0; stereo -> active channel w/ hysteresis
	ChannelLeft    ChannelMode = "left"     // Ch 1 (typical guitar Hi-Z input on 2-in interfaces)
	ChannelRight   ChannelMode = "right"    // Ch 2
	ChannelMonoMix ChannelMode = "mono_mix" // (L + R) * 0.5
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

// AudioError carries a stable machine-readable code while wrapping domain.ErrAudioUnavailable.
type AudioError struct {
	Code    AudioErrorCode
	Message string
	Cause   error
}

// AudioFrame represents one mono analysis buffer passed into preprocessing / pitch estimation.
type AudioFrame struct {
	Samples    []float32 // Normalized float32 samples in [-1.0, +1.0]
	SampleRate int       // Active hardware sample rate (e.g., 44100 or 48000)
	CapturedAt time.Time
}

// PitchEstimate is the pure acoustic output of a PitchEstimator (zero MIDI/guitar coupling).
type PitchEstimate struct {
	FrequencyHz float64
	Confidence  float64 // 1.0 - CMNDF dip, in [0, 1]
	Voiced      bool    // True if frame cleared confidence & range checks
}

// DetectedPitch aligns with docs/domain-model.md §12, adding Stability for UI feedback.
type DetectedPitch struct {
	FrequencyHz float64
	NearestMIDI uint8   // Populated by application/audio via domain/music
	Cents       float64 // Deviation in [-50, +50]
	Confidence  float64 // Frame periodicity clarity in [0, 1]
	Stability   float64 // Temporal consistency across recent frames in [0, 1]
	Timestamp   time.Time
}

type AudioLevel struct {
	RMS     float64
	DB      float64
	Clipped bool
}
```

#### `internal/application/audio` (Composes `domain/audio` + `domain/music`)

```go
package audio

import (
	"fretless/internal/domain/audio"
	"fretless/internal/domain/music"
)

type AudioInputDevice struct {
	ID              string // Serialized backend device ID
	Name            string
	IsDefault       bool
	MaxChannels     int
	SupportedRates  []int // Native rates reported by OS/device (e.g., [44100, 48000])
}

type AudioInputConfig struct {
	DeviceID           string
	FallbackDeviceName string // Used only to warn/re-match if OS re-indexes USB ID
	PreferredRateHz    int    // 0 = prefer device native in {44100, 48000}, else 44100
	ChannelMode        audio.ChannelMode
	PeriodSizeFrames   int     // OS callback hint (0 = backend default, or 256-512)
	ThresholdDB        float64 // Noise-gate open threshold (e.g., -45.0 dBFS)
	ReferenceA4Hz      float64 // Default 440.0
	MinFreqHz          float64 // Default 60.0 (covers Drop D2 / Eb2 / E2; 7-str B1 marginal)
	MaxFreqHz          float64 // Default 1400.0 (covers 22-24 fret high E string)
}

// DetectedNote joins an instrument-agnostic DetectedPitch with domain/music projection.
type DetectedNote struct {
	Active             bool // False when cleared after silence/decay
	Pitch              audio.DetectedPitch
	PitchClass         music.PitchClass
	SpelledNote        music.SpelledNote
	Octave             int // Scientific Pitch Notation sounding octave (E2 = low E)
	NoteLabel          string // Display label (e.g., "A", "Eb", "F#")
	InSelectedScale    bool
	ScaleActive        bool
	MatchedDegree      *music.ScaleDegree // nil if no scale active or outside scale
	CandidateLocations []music.FretLocation // ALL plausible locations (never guessed single fret)
}

type DetectionStatus struct {
	Status     audio.AudioStatus
	DeviceID   string
	DeviceName string
	SampleRate int
	Channels   int
	ErrorCode  audio.AudioErrorCode // Empty when not in error state
	ErrorMsg   string
}
```

> **Wails v3 DTO Mapping:** `internal/delivery/wails/dto.go` mirrors these cleanly into JSON-tagged event/RPC structs (`PitchDetectedEvent`, `AudioLevelEvent`, `AudioStatusEvent`, `AudioInputDeviceDTO`, `StartDetectionRequestDTO`) so generated TypeScript bindings in `frontend/bindings/` remain flat and stable.

---

## 12. Performance and Reliability Requirements

> **Important:** Every numeric figure below is a **`[Design Goal — Unvalidated]`**. No benchmarks have been run yet because application code does not exist. All targets must be measured and adjusted during Phase 4.5 using Go benchmarks (`testing.B`), `pprof`, and real hardware.

### 12.1 Proposed Targets

| Metric | Target (`[Design Goal — Unvalidated]`) | Trade-Off / Validation Method |
| :--- | :--- | :--- |
| **End-to-end detection latency** | **~50–90 ms** for initial stable note lock (from string vibration stabilization to screen highlight); **~20–45 ms** sustained update responsiveness. | Governed by OS period + `N=2048` window (~43–46 ms) + 2–3 hop stability confirmation (~22–35 ms) + UI throttle (33–50 ms). Faster locking risks attack-transient false positives. |
| **Internal DSP hop rate** | ~86 Hz (44.1 kHz) / ~93.75 Hz (48 kHz) (`H = 512`). | Higher hop rate reduces latency at higher CPU cost. |
| **UI event emission rate** | **20–30 Hz max** (deduplicated). | Smooth visual feedback without flooding Wails IPC or React renders. |
| **Frequency accuracy** | **±5–10 cents** on clean sustained single notes across E2–E6 (`82.4–1318.5 Hz`); **≥ 95%** correct semitone classification on clean prerecorded test corpus. | Parabolic interpolation yields sub-sample precision; real-string accuracy depends on pluck transient, intonation, and inharmonicity. |
| **CPU utilization** | Low single-digit % of one CPU core during active detection on a typical modern desktop CPU. | Measure with `pprof` CPU profile & `testing.B`; trigger YinFFT optimization if naive YIN exceeds budget. |
| **Memory & GC allocations** | **0 allocs/op** in the `malgo` callback and per-hop DSP processing path (excluding DTO emission boundary). Fixed ring buffer ~128–256 KB. | Verify with `testing.AllocsPerRun` and Go `-race` tests. |
| **Silence recovery** | Clear active note cleanly within **~100–200 ms** of signal dropping below `GateClose` or decaying into noise. | Balances avoiding abrupt flicker against clearing stale notes promptly. |
| **Device disconnect handling** | Detect and transition to `error` within **≤ 1 second** of USB unplug (via `Stop` callback or frame heartbeat watchdog) without crashing or deadlocking. | Test physically on Windows WASAPI first, then macOS/Linux. |

### 12.2 Illustrative Latency Budget Breakdown (`[Design Goal — Unvalidated]`)

Assuming `44.1 kHz`, `PeriodSizeFrames = 441` (~10 ms WASAPI shared mode), `N = 2048`, `H = 512`:

| Stage | Approximate Time | Notes |
| :--- | :---: | :--- |
| OS capture / USB interface ADC + callback period | ~10–20 ms | Hardware/driver dependent; varies across interfaces. |
| Hop accumulation (`H = 512`) | 0–11.6 ms | Average ~5.8 ms wait for next hop. |
| DSP compute (filter + RMS + naive YIN) | ~0.5–3 ms *(goal)* | **Unvalidated** — must benchmark on real target CPU. |
| Stability confirmation (`2`–`3` hops) | ~23–35 ms | Eliminates pick-attack false detections. |
| Wails event throttle + WebView SVG render | ~0–33 ms | Average ~16 ms at 30 Hz max event rate. |
| **Illustrative Total (Initial Lock)** | **~50–100 ms** | Validate empirically with acoustic-to-screen timing tests. |

---

## 13. Error Handling and Resource Management

### 13.1 Failure-Mode Matrix

| Failure Mode | Detection Mechanism | `AudioErrorCode` | System Action | User-Facing Recovery |
| :--- | :--- | :--- | :--- | :--- |
| **No capture devices** | `len(devices) == 0` on `ListInputDevices` or `StartDetection`. | `no_devices` | Stay `idle` (or empty-state list). | Display empty state prompting user to connect a mic/interface and click Refresh. |
| **Permission denied** (macOS TCC / Windows privacy) | `malgo.InitDevice` / `device.Start` fails with permission error, or prolonged pure-zero input warning. | `permission_denied` | Transition to `error`; do not busy-retry. | Show OS-specific instruction to grant microphone access and retry. |
| **Device busy / unavailable** | `malgo.InitDevice` / `Start` fails (e.g., held in exclusive mode by DAW). | `device_busy` | Release partial resources; emit `error`. | Suggest closing exclusive-mode audio apps or choosing another device. |
| **Selected device missing** | `DeviceID` not found on start. | `device_not_found` | Attempt fallback match by `FallbackDeviceName` with warning; else emit `error`. | Prompt user to re-select an available input device. |
| **Unsupported format / rate** | `malgo.InitDevice` fails negotiation. | `unsupported_format` | Retry once letting `miniaudio` choose defaults (`SampleRate=0`); if still failing, emit `error`. | Report device incompatibility cleanly. |
| **USB unplug mid-session** | `Stop` callback or `750 ms` frame heartbeat timeout. | `device_disconnected` | Stop worker outside callback; close device; clear detected note; emit `error`. | Keep device selector enabled with Refresh + Start button. |
| **Ring buffer overrun** | Producer writes faster than worker consumes. | *(metric counter)* | Never block callback; advance/drop safely and reset DSP filter/median state on next read. | Invisible unless chronic (log debug warning throttled). |
| **App shutdown while listening** | `AudioService.ServiceShutdown()`. | *(none)* | Cancel worker ctx → stop/uninit device → wait WG → uninit/free `malgo.Context` → SQLite closes later. | Immediate clean exit with zero zombie threads or locked hardware. |

### 13.2 Resource Ownership & Lifetimes

- **`malgo.Context`:** Owned by `MalgoEngine` (`internal/infrastructure/audio`). Freed exactly once during shutdown after any active `malgo.Device` is uninitialized.
- **`malgo.Device`:** Owned per active stream by `MalgoStream`. Always stopped and uninitialized from the control/application goroutine, **never** inside `Data` or `Stop` callbacks.
- **DSP Worker Goroutine:** Owned by `application/audio.UseCases`. Guarded by a `sync.Mutex` on lifecycle transitions (`Start`/`Stop`/`Shutdown`) plus `context.CancelFunc` and `sync.WaitGroup` so starting twice never leaks a goroutine.
- **Frontend Listeners:** Every `Events.On` registration in `shared/wails/useWailsEvent.ts` unsubscribes on component unmount.

---

## 14. Testing Strategy

Aligned with [AGENTS.md](../AGENTS.md) (**TDD** across Go and TypeScript) and [architecture.md](./architecture.md) §9:

### 14.1 Unit Tests (Pure Go — No CGO, No Hardware)

Run fast in CI and on any machine via `go test ./internal/domain/... ./internal/application/...`:

- **Pitch math & conversion:** Table-driven tests across `A4 = 440 Hz`, alternate `referenceA4Hz` (e.g., `432 Hz`, `442 Hz`), `E2`–`E6`, `Drop D2`, `C4 = MIDI 60`, boundary cents (`-50.0` to `+50.0`).
- **YIN estimator (`domain/audio`):**
  - Pure synthetic sine waves across standard 6-string guitar range (`E2` to `E6`), Drop D2 (`73.42 Hz`), and Eb2 (`77.78 Hz`), asserting frequency error within ±5 cents.
  - **Harmonic-rich waveforms:** Sawtooth/plucked-string harmonic sums with `0%` (missing fundamental), `20%`, and `100%` fundamental energy verifying no octave-up errors.
  - **Inharmonic string partials:** Stretched partials $f_n = n f_0 \sqrt{1 + B n^2}$ representing thick wound low strings.
  - **Noise & silence:** All-zero buffers, white/pink noise, 50/60 Hz mains hum, DC-offset sine waves verifying gate rejection and low confidence.
- **Preprocessing & stability:** DC blocker convergence, HPF/LPF attenuation checks, hysteresis noise gate (no chatter around threshold), multi-frame attack rejection, single-frame octave glitch rejection via 3-frame median, semitone-boundary hysteresis, synthetic ADSR envelopes, rapid note switches, and vibrato (±25 cents staying locked on the same MIDI note).
- **Zero-allocation check:** `testing.AllocsPerRun` confirming steady-state `Estimate`, filter, and `StabilityFilter` paths allocate `0` bytes/op.
- **Ring buffer tests:** Single-producer/single-consumer wraparound, full/empty edge cases, overrun recovery, and `go test -race` concurrent stress test.

### 14.2 Integration Tests

- **Application pipeline (`application/audio`):** Use a fake `AudioCapturePort` feeding deterministic PCM slices / `.wav` files into the real DSP worker and capturing emitted events in a fake `EventEmitter`. Verify:
  - Throttling caps emissions at ≤ 30 Hz and deduplicates unchanged silence.
  - Multi-fret mapping returns **all** plausible `(string, fret)` locations (e.g., `E4` → 5 locations, `A3` → 4 locations on 22-fret Standard 6-string).
  - Scale-membership flag and `ScaleDegree` update immediately when `UpdateDetectionContext` changes mid-stream.
  - Simulated disconnect/stop signal transitions cleanly to `error` and releases the fake port.
  - Repeated `Start`/`Stop`/`Shutdown` cycles pass under `go test -race ./...` with zero goroutine leaks.
- **Frontend tests (Vitest + RTL):** Verify `useWailsEvent` unsubscribes on unmount, `AudioDetection` renders `idle`/`listening`/`error`/permission-denied states and clipping warnings, and the isolated SVG detected-note layer highlights multiple locations without re-rendering static scale elements unnecessarily.
- **Build-tagged hardware smoke test (`//go:build audio_hardware`):** Optional manual test enumerating real `malgo` capture devices, opening the default stream briefly, and shutting down cleanly. Excluded from headless CI.

### 14.3 Real-World Hardware Testing & Repeatable WAV Fixture Corpus

Synthetic sine waves never replace real guitar physics. Build a small, versioned (or locally stored) **prerecorded mono WAV fixture corpus** (`44.1 kHz` and `48 kHz`, clean DI + processed) so regressions can be reproduced deterministically before testing live:

| Test Scenario | Signal Variations | What to Verify |
| :--- | :--- | :--- |
| **Clean electric guitar** | Neck pickup, bridge pickup, single-coil vs. humbucker | Accurate `E2`–`D6` locking; no octave-up errors on bridge pickup's weak fundamental. |
| **Distorted / overdriven guitar** | Light crunch, medium overdrive, high-gain lead | Graceful confidence degradation on fizz; reasonable single-note tracking without wild jumps. |
| **Low-E & alternate tunings** | Open `E2`, fretted `F2`/`F#2`, Drop `D2`, `Eb2` | Reliable lock without octave jumping; confirm Drop D2 fits `N = 2048`. |
| **Input gain levels** | Very low (-35 dBFS), nominal (-18 to -12 dBFS), hot/clipping (0 dBFS) | Gate usability, accurate `audio:level` meter, clipping badge triggers properly. |
| **USB guitar processors** | M-Vave Tank-G (dry/clean patch vs. reverb/delay patch) + a standard 2-in USB interface (guitar on Ch 1 only) | `auto`/`left` channel selection avoids silent-channel attenuation; dry vs. wet confidence difference. |
| **Acoustic / background noise** | Built-in mic, room fan/hum, string buzz | Noise gate rejects idle room noise; HPF suppresses hum. |
| **Playing articulations** | Long sustained notes, palm-muted notes, dead muted plucks, rapid pentatonic runs, vibrato | Dead notes suppressed; clean onset transition on scale runs; no note-name flicker on sustain/vibrato. |
| **Hardware lifecycle** | Unplug USB cable mid-detection; deny macOS mic permission; close app while listening | Safe error state within ≤ 1 s; no deadlock/crash; clean shutdown. |

---

## 15. Implementation Phases

This roadmap breaks repo-level **Phase 4** ([architecture.md](./architecture.md) §10) into five sequential, verifiable sub-phases:

### Phase 4.1 — Audio Device Discovery & Port Abstraction
- **Depends on:** Phases 0–3 complete (`SettingsService`, `domain/music`, Wails v3 shell, MinGW-w64/CGO toolchain ready).
- **Deliverables:** `AudioCapturePort` / `EventEmitter` interfaces in `internal/application/audio`; `malgo.Context` + `ListInputDevices()` in `internal/infrastructure/audio`; `AudioService.ListInputDevices()`; Settings/Audio Detection device selector UI with empty/error states and saved `InputDeviceID` + fallback name.
- **Exit Check:** Real OS capture devices (including USB interfaces like Tank-G when connected) appear accurately in the UI and persist across restarts.

### Phase 4.2 — Basic Capture & Core Pitch Detection
- **Depends on:** Phase 4.1.
- **Deliverables:** Lock-free SPSC `Float32RingBuffer`; `malgo` stream capture (`FormatF32`, native rate preference, channel extraction); DC blocker + RMS/clipping meter + hysteresis noise gate; pure-Go `PitchEstimator` interface + `YINEstimator` with parabolic interpolation; `Hz -> MIDI/cents` conversion via `domain/music`; minimal live readout (note, octave, Hz, cents, input level).
- **Exit Check:** Pure-Go unit tests pass on synthetic `E2`–`E6` & missing-fundamental waves; live single guitar notes display accurate pitch readout; `go test -race ./...` passes.

### Phase 4.3 — Signal Conditioning & Detection Stability
- **Depends on:** Phase 4.2.
- **Deliverables:** 2nd-order Butterworth HPF/LPF; confidence gating; `StabilityFilter` (attack suppression, 3-frame median, boundary hysteresis, onset reset, decay hold); optional sub-harmonic check tuned against recorded guitar WAVs; `Stop` callback + heartbeat disconnect watchdog; actionable `AudioErrorCode` messages.
- **Exit Check:** Prerecorded clean guitar WAV corpus tracks cleanly without transient spikes, dead-note false positives, or sustain flicker; unplugging USB cable transitions cleanly to `error` without crashing.

### Phase 4.4 — Fretboard & Scale Integration
- **Depends on:** Phase 4.3 and Phase 2's `shared/fretboard/`.
- **Deliverables:** `application/audio` joins `DetectedPitch` with `domain/music.LocationsForPitch` and optional `ScaleInstance` membership/degree; `UpdateDetectionContext` atomic swap; throttled `audio:pitch` / `audio:level` / `audio:status` Wails v3 events (20–30 Hz max); `useWailsEvent` subscription; isolated SVG `detected` overlay showing **all** plausible locations + optional `StringRange` filter + scale-membership/confidence/stability indicators.
- **Exit Check:** Playing `E4` highlights all 5 plausible locations on a 22-fret Standard neck; switching scale/key/string filter updates highlighting without restarting capture; dark-only accessibility rules verified (text/icons alongside color).

### Phase 4.5 — Profiling, Optimization & Hardware Validation
- **Depends on:** Phase 4.4.
- **Deliverables:** Go benchmarks (`testing.B`) and `pprof` CPU/memory profiles against §12 design goals; `AllocsPerRun == 0` verification on steady-state DSP; head-to-head **YIN vs. MPM** evaluation on real guitar WAV fixtures; **YinFFT** upgrade *only if* profiling shows naive YIN exceeds CPU budget; cross-platform verification (Windows WASAPI, macOS CoreAudio + `Info.plist`, Linux PipeWire/ALSA); update §12 goals with measured results.
- **Exit Check:** Measured latency, CPU, accuracy, and disconnect recovery validated on real hardware and documented.

---

## 16. Design Decisions and Trade-offs

| # | Decision | Classification | Alternative Considered | Rationale | Trade-off |
| :---: | :--- | :--- | :--- | :--- | :--- |
| 1 | **`gen2brain/malgo` (`miniaudio`)** | Design Decision | PortAudio, RtAudio, Web Audio `getUserMedia` | Native cross-platform capture with zero external DLLs/headers on Windows/macOS; avoids WebView permission/AGC quirks; aligned with [architecture.md](./architecture.md). | Requires CGO (`CGO_ENABLED=1` + GCC/MinGW-w64 on Windows) and lacks `malgo` binding for `notificationCallback`. |
| 2 | **Time-domain YIN behind `PitchEstimator` interface** | Design Decision | Raw ACF, FFT peak, HPS, MPM, pYIN, CREPE | Accurate down to E2/D2, handles weak/missing fundamentals, simple pure-Go code with zero external deps, natural confidence score. | $O(W \cdot \tau_{\max})$ naive cost (may optimize to YinFFT in Phase 4.5); slightly more sensitive to threshold tuning than MPM. |
| 3 | **`N = 2048` window, `H = 512` hop** | Design Decision | `N = 1024` or `N = 4096` | Covers >3 full cycles of `E2` and `D2` (~43–46 ms) while keeping hop updates quick (~11 ms). | Insufficient for 4-string bass (`E1`) or reliably comfortable for low `B1` without switching to `N = 4096`. |
| 4 | **Native `44.1 / 48 kHz`, `FormatF32`** | Design Decision | Force `16 kHz` or `S16` | Avoids unnecessary resampling on standard interfaces (e.g., Tank-G 44.1 kHz, WASAPI 48 kHz) and keeps DSP float-uniform. | Slightly larger window buffer than downsampled `16 kHz` DSP. |
| 5 | **Native stereo capture + explicit `ChannelMode`** | Design Decision | Always request mono capture / `(L+R)/2` | Prevents -6 dB attenuation, right-channel noise bleed, and stereo FX phase cancellation on 2-channel USB interfaces. | Ring buffer holds 2× samples on stereo devices (still ~128–256 KB). |
| 6 | **Lock-free SPSC ring buffer** | Design Decision | Mutex-protected slice or buffered Go channel | Guarantees zero locking/blocking/allocation in the OS audio callback per real-time audio engineering rules. | Requires careful atomic index design and thorough `-race` unit tests. |
| 7 | **No AGC / No tapering window for YIN** | Acoustics / DSP Fact | Apply Hann window + peak normalize | YIN's CMNDF is inherently scale-invariant and requires a rectangular window; AGC amplifies noise during silence. | Must switch to Hann window only if moving to FFT/YinFFT later. |
| 8 | **`Stop` callback + heartbeat watchdog** | Design Decision | Rely on `malgo` callback alone | `malgo` v1 exposes `StopProc` rather than miniaudio's full `notificationCallback`; watchdog catches silent stalls across OS backends. | Adds up to `750 ms` detection delay on silent driver hangs. |
| 9 | **Validate/stabilize in Hz before MIDI conversion** | Design Decision | Convert raw frame Hz immediately | Prevents semitone-boundary flicker and allows clean median filtering over continuous pitch. | Adds ~2–3 hops (~23–35 ms) to initial note lock. |
| 10 | **Throttle UI events to 20–30 Hz** | Design Decision | Emit every DSP hop (~86–94 Hz) | Prevents IPC/React saturation while keeping SVG overlay smooth. | Slight quantization of display updates (≤ 33–50 ms max). |

### Reconciliation with Existing Documentation

- **`docs/architecture.md`:** Fully aligned (packages, `malgo`, 5 services, `audio:*` events, shutdown order, isolated SVG layer). Additive detail: explicit `PitchEstimator` interface, stability stage before note conversion, and sub-phases 4.1–4.5.
- **`docs/domain-model.md`:** Fully aligned (`DetectedPitch`, `AudioLevel`, `AudioStatus`, `PitchMappingResult`, sounding pitch `E2 = MIDI 40`, all plausible `[]FretLocation`s). Additive fields: `Stability` on `DetectedPitch`, `AudioErrorCode`, optional `ChannelMode` & fallback device name.
- **`docs/product-design.md` & `docs/front-end-design.md`:** Fully aligned (monophonic only, pitch-location honesty, dark-only palette, `IBM Plex Mono` readouts, non-color-only state cues).

---

## 17. Limitations and Future Improvements

### 17.1 Known Limitations of Initial Design

- **Monophonic only:** Chords, double-stops, or unmuted sympathetic open strings cause erratic or rejected detections.
- **High-gain distortion & dense wet FX:** Heavy overdrive, fuzz, octave pedals, long delay trails, or dense reverb degrade periodicity and lower confidence/accuracy.
- **Physical fret ambiguity:** Monophonic pitch detection physically cannot distinguish `(1,0)` from `(2,5)` or `(3,9)` for `E4`. Users must read all highlighted positions or apply a `StringRange` filter.
- **Low extended-range tunings:** `N = 2048` is tuned for 6-string guitar (`D2–E6`). Drop A / 7-string `B1` / bass `E1` require a larger window (`N = 4096`).
- **WASAPI Shared Mode latency:** Higher than dedicated ASIO/exclusive drivers, though sufficient for visual scale learning rather than real-time amp monitoring.
- **Manual reconnect on unplug:** Initial scope transitions safely to `error` rather than silently auto-switching devices or hot-plug polling.

### 17.2 Deferred / Future Improvements

- **YinFFT acceleration:** FFT-based difference calculation ($O(N \log N)$) if Phase 4.5 profiling shows naive YIN CPU usage is excessive.
- **MPM evaluation / selectable estimator:** Compare MPM vs. YIN on the real-guitar WAV corpus and adopt whichever demonstrates lower octave/transient error across pickups.
- **Adaptive window sizing:** Automatically switch to `N = 4096` when an extended-range or bass tuning (`< 65 Hz` open string) is active.
- **Multi-channel routing (>2 inputs):** Expose explicit input channel selection (e.g., Inputs 3/4) for studio interfaces with 4+ channels.
- **Onset-aware / pYIN tracking:** Optional hybrid onset/probabilistic tracking if practicing fast legato or distorted leads becomes a priority.
- **Audio-assisted practice trainers:** Feeding validated detected notes into **Fretboard Trainer** / **Pattern Trainer** exercises (out of scope for initial Phase 4).
- **Dedicated chromatic tuner view:** Compact strobe/needle-style cents tuner built atop the same `domain/audio` stream.
- **Auto-reconnect on USB hot-plug:** Optional background device watcher once cross-platform unplug behavior is verified.

---

## 18. External References

### Pitch Detection Research Papers
- **de Cheveigné, A. & Kawahara, H. (2002).** *"YIN, a fundamental frequency estimator for speech and music."* *Journal of the Acoustical Society of America*, 111(4), 1917–1930.  
  DOI: https://doi.org/10.1121/1.1458024 · PubMed: https://pubmed.ncbi.nlm.nih.gov/12002874/  
  *Primary reference for YIN's difference function, CMNDF, absolute thresholding, and parabolic interpolation.*
- **McLeod, P. & Wyvill, G. (2005).** *"A Smarter Way to Find Pitch."* *Proceedings of the International Computer Music Conference (ICMC 2005).*  
  PDF: http://www.cs.otago.ac.nz/tartini/papers/A_Smarter_Way_to_Find_Pitch.pdf · ResearchGate: https://www.researchgate.net/publication/230554927_A_smarter_way_to_find_pitch  
  *Primary reference for the McLeod Pitch Method (MPM), NSDF, key maxima, and relative peak thresholding.*
- **Mauch, M. & Dixon, S. (2014).** *"pYIN: A fundamental frequency estimator using probabilistic threshold distributions."* *IEEE ICASSP 2014.*  
  DOI: https://doi.org/10.1109/ICASSP.2014.6853678  
  *Explains probabilistic threshold distributions and HMM Viterbi decoding evaluated as a deferred alternative.*

### Audio Capture Libraries and Native Backends
- **`gen2brain/malgo`** — https://github.com/gen2brain/malgo · Go docs: https://pkg.go.dev/github.com/gen2brain/malgo  
  *Selected Go bindings for `miniaudio`; documents `InitContext`, `Devices`, `DeviceInfo`, `FormatF32`, `PeriodSizeInFrames`, and `DeviceCallbacks` (`Data`, `Stop`).*
- **`miniaudio` Manual & Repository** — https://miniaud.io/docs/manual/index.html · https://github.com/mackron/miniaudio  
  *Documents single-header architecture, `ma_data_converter` resampling, WASAPI/CoreAudio/ALSA/PulseAudio backends, and callback deadlock constraints.*
- **PortAudio** — http://www.portaudio.com/ · Go wrapper: https://github.com/gordonklaus/portaudio  
  *Evaluated cross-platform C audio I/O alternative and its external system library/CGO packaging trade-offs.*
- **RtAudio** — https://www.music.mcgill.ca/~gary/rtaudio/  
  *Evaluated C++ cross-platform audio API alternative and Go binding fragmentation considerations.*

### Open-Source DSP & Pitch-Detection References
- **`aubio`** — https://github.com/aubio/aubio · Pitch C API: https://aubio.org/doc/latest/pitch_8h.html  
  *Reference open-source audio analysis library documenting `yinfft`, `yin`, buffer/hop sizing, and tolerance thresholds.*
- **`sevagh/pitch-detection`** — https://github.com/sevagh/pitch-detection  
  *Reference implementations comparing YIN, MPM, and FFT-accelerated variants in native code.*

### Real-Time Audio, Go Runtime & Wails Engineering
- **Ross Bencina — *Real-time audio programming 101: time waits for nothing*** — http://www.rossbencina.com/code/real-time-audio-programming-101-time-waits-for-nothing  
  *Foundational rules against memory allocation, blocking locks, I/O, and unbounded work inside real-time audio callbacks.*
- **Go `cgo` Command Documentation** — https://pkg.go.dev/cmd/cgo  
  *Official documentation on Go/C interoperability, pointer-passing rules, and cross-boundary call mechanics.*
- **A Guide to the Go Garbage Collector** — https://go.dev/doc/gc-guide  
  *Official reference explaining how allocation rates drive GC CPU overhead and pause behavior, motivating pre-allocated DSP buffers.*
- **Wails v3 Documentation** — https://v3alpha.wails.io/  
  *Reference for Wails v3 services, `ServiceShutdown` reverse lifecycle ordering, `application.RegisterEvent[T]`, and `@wailsio/runtime` events.*

### Guitar Acoustics & Pitch Standards
- **UNSW Music Acoustics — Guitar Acoustics** — https://www.phys.unsw.edu.au/jw/guitars.html  
  *Reference for guitar string vibration, sounding pitch (`E2 ≈ 82.4 Hz`), harmonic behavior, and string physics.*
- **UNSW Music Acoustics — Note names, MIDI numbers and frequencies** — https://www.phys.unsw.edu.au/jw/notes.html  
  *Reference for 12-TET frequency-to-MIDI formulas and standard `A4 = 440 Hz` tuning.*
