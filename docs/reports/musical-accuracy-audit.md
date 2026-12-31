# Fretless — Musical Accuracy Audit Report

**Date:** 2026-12-31  
**Workflow:** Investigate → Validate → Plan → Implement → Report  
**Scope Type:** Full application musical correctness audit across Phases 1–5 (not a new development phase)

---

## 1. Audit Scope

### Documentation Inspected (All Present — Zero Missing)
- `AGENTS.md`
- `docs/architecture.md`
- `docs/front-end-design.md`
- `docs/product-design.md`
- `docs/domain-model.md`
- `docs/audio-processing.md`
- `docs/phases/phase-1-initial-development.md`
- `docs/phases/phase-2-domain-sqlite-settings.md`
- `docs/phases/phase-3-scale-explorer-fretboard.md`
- `docs/phases/phase-4-trainers-and-dashboard.md`
- `docs/phases/phase-5-audio-detection.md`

### Implementation Inspected
- **Go backend (`internal/domain/{music,practice,settings,audio}`, `internal/application/*`, `internal/infrastructure/*`, `internal/delivery/wails/*`):** Pitch class & MIDI/Hz/cents math, enharmonic spelling, interval/scale catalog, guitar tunings, fret-to-note and inverse mappings, `pentatonic_5pos`, `caged`, and `3nps` position strategies, position connections, fretboard projection, exercise generation, answer evaluation, dashboard summaries, audio DSP pipeline (DC blocker, Butterworth HPF/LPF, RMS/dBFS/clipping, hysteresis noise gate, YIN pitch estimation, stability filter), lock-free SPSC ring buffer, `malgo` engine, channel extraction, event throttling, and settings hot-reload.
- **React frontend (`frontend/src/{app,stores,shared,features}/*`):** SVG fretboard rendering and geometry (`shared/fretboard/*`), `NoteAnswerPicker`, `ScaleExplorerView`, `PatternTrainerView`, `FretboardTrainerView`, `AudioDetectionView`, `SettingsView`, and Zustand stores.

---

## 2. Findings

### Issues Found & Fixed in This Full Audit (Phases 1–5)

| Severity | Count | Summary |
| :--- | :---: | :--- |
| **Critical** | 0 | No critical musical inaccuracies found in Phases 1–5 (prior Phase 1–4 critical fixes remain verified) |
| **Major** | 3 | `EventThrottler` suppressed sustained-note updates when `CandidateLocations`, `NoteLabel`, or `Octave` changed; `useAudioDetection` kept a stale `scaleProjection` when tuning/fret/accidental/A4 settings changed; Pattern Trainer Stage 5 exposed bogus placeholder octave `"A0"` / `"0"` in tooltips and `aria-label`s after feedback |
| **Minor** | 2 | `StabilityFilter.handleAttack` left stale transient pitches in `medianBuf`/`historyBuf` on unvoiced gaps or attack jumps; hardcoded `"Position N"` labels in `PatternTrainerView` Stage 5 and `FretboardControls` Focus button |

#### Major
1. **Stale fret locations and spellings suppressed on sustained notes (`internal/application/audio/throttle.go`):**
   - `pitchContextChanged` only checked `NearestMIDI`, `ScaleActive`, `InSelectedScale`, and `MatchedDegree.Label`. Changing `StringRange`, `TuningID` (e.g., `standard_6` → `drop_d`), `FretCount`, `PreferredAccidental`, or enharmonic octave spelling (`B3` → `Cb4`) while sustaining a steady note was suppressed inside the throttle window / dedup epsilon, leaving musically stale coordinates or spellings on screen.
   - `recordPitch` also stored `note.CandidateLocations` without cloning, allowing caller slice mutation to mask subsequent changes.
2. **Stale `scaleProjection` in Audio Detection on settings change (`frontend/src/features/audio-detection/hooks/useAudioDetection.ts`):**
   - The `useEffect` fetching `scaleProjection` depended only on `[scaleActive, scaleId, rootKey]`. When `Compare with Scale` was enabled and settings changed (`tuningId`, `fretCount`, `preferredAccidental`, `referenceA4Hz`), the fretboard displayed the old tuning's strings and scale notes alongside live detected markers mapped for the new tuning.
3. **Bogus placeholder octave `"A0"` / `"0"` shown in Pattern Trainer Stage 5 after feedback (`frontend/src/features/pattern-trainer/components/PatternTrainerView.tsx`):**
   - `recallNotes` hardcoded placeholder `midi: 0, octave: 0` (and `noteName: ""` on non-target dots), while `<Fretboard>` received `suppressAnswerHints={!pt.feedback}`. Once answered, hovering the target note showed `"A0"` and `aria-label="A0, correct, String 6, Fret 5"`, and non-target muted dots exposed `aria-label="0, String 6, Fret 8"`.

#### Minor
4. **Stale transient pitches polluting `StabilityFilter` during attack (`internal/domain/audio/stability.go`):**
   - `handleAttack` only cleared `confirmCount` and `lastConfirmHz` on `!valid` (leaving stale entries in `medianBuf`/`historyBuf`), and did not reset `historyCount`/`historyIdx` on pitch jumps > 50 cents during attack. Subsequent locks reported artificially low `Stability` (0.0 / "Weak").
5. **Hardcoded `"Position N"` labels for CAGED / 3NPS (`PatternTrainerView.tsx`, `FretboardControls.tsx`, `ScaleExplorerView.tsx`):**
   - Stage 5 recall drill header and the Full View focus button hardcoded `Position N` even when CAGED shapes (`A Shape`, `C Shape`, etc.) or 3NPS patterns (`Pattern 1 (Ionian)`, etc.) were active.

### Previously Fixed Phase 1–4 Findings (Remain Verified)
- **Critical (3):** CAGED `A Shape` missing 4th degree (`maxOffset` expanded to `-6..-2`), `pentatonic_5pos` E/Eb Major & Blues Position 1 skipping the 3rd (low-string underflow shift), and `3nps` skipping low-string tones on Drop D/DADGAD.
- **Major (3):** Short-neck (`12–16` fret) out-of-bounds clamping, strict `NoteAnswerPicker` missing `E#`/`B#`/`Cb`/`Fb` and double flats, and `fretRangeBounds` Fret 1 alignment at `layout.nutX`.
- **Minor (2):** Floor division in `SpelledOctave` below MIDI 2 and system-appropriate bracket labels in `FretboardPositionLayer`.

### Independently Verified Correct
- All 4 six-string tunings (`standard_6`: `E2-A2-D3-G3-B3-E4` = MIDI `40, 45, 50, 55, 59, 64`; `drop_d`, `eb_standard`, `dadgad`) and explicit 1-based string numbering (`1` = thinnest/top, `6` = thickest/bottom).
- 12-TET pitch, MIDI, frequency (`A4 = 440.0 Hz` default and configurable), and cents math.
- All **72 scale instances** (6 scales × 12 canonical root keys) verified against an explicit hardcoded independent spelling, pitch-class, and degree table.
- All 10 independent C Major standard-tuning fret sanity checks (`(6,8)=C3`, `(6,10)=D3`, `(6,12)=E3`, `(5,3)=C3`, `(5,5)=D3`, `(5,7)=E3`, `(4,5)=G3`, `(3,5)=C4`, `(2,1)=C4`, `(1,8)=C5`).
- A Minor Pentatonic (`1, b3, 4, 5, b7` → `A, C, D, E, G`) Positions 1–5, octave variants, and 6-note adjacent overlaps.
- All **51 guitar pitches** (`MIDI 38 D2` through `MIDI 88 E6`) at both `44100 Hz` and `48000 Hz` through the full conditioned DSP chain (`DCBlocker → HPF → LPF → YINEstimator`), accurate within ±5 cents with exact MIDI mapping.
- `A4 = 432 Hz` reference mapping (`432.0 Hz` → `A4`, MIDI `69`, all 4 standard 22-fret locations) and `Eb Natural Minor` enharmonic octave spelling (`246.94 Hz`, MIDI `59` → `Cb4`, degree `b6`).
- Scale Explorer view switching preserves scale, root key, and teaching system; Full Fretboard View and Position View project from the same `ScaleInstance` and `ScalePosition` data.

---

## 3. Corrections

| File | Change |
| :--- | :--- |
| `internal/application/audio/throttle.go` | Updated `pitchContextChanged` to also detect `NoteLabel`, `Octave`, and `CandidateLocations` changes; cloned `CandidateLocations` in `recordPitch` to prevent slice aliasing. |
| `internal/domain/audio/stability.go` | Called `clearTracking()` on `!valid` during `handleAttack` and reset `historyCount`/`historyIdx` on attack pitch jumps > 50 cents. |
| `frontend/src/features/audio-detection/hooks/useAudioDetection.ts` | Added `tuningId`, `fretCount`, `preferredAccidental`, and `referenceA4Hz` to the `scaleProjection` `useEffect` dependency array. |
| `frontend/src/features/pattern-trainer/components/PatternTrainerView.tsx` | Used the active position's actual `label` (`Position N`, `A Shape`, `Pattern N (...)`) in the Stage 5 recall drill header, and set `suppressAnswerHints={true}` on the Stage 5 recall fretboard so placeholder `octave: 0` never renders in tooltips or `aria-label`s after feedback. |
| `frontend/src/shared/fretboard/FretboardControls.tsx` | Added optional `activePositionLabel` prop for the Full View Focus button (`Focus {activePositionLabel \|\| Position N}`). |
| `frontend/src/features/scale-explorer/components/ScaleExplorerView.tsx` | Passed `activePositionLabel` from the active projection position to `FretboardControls`. |

No Wails service signatures or DTO schemas changed; `frontend/bindings/` was not modified.

---

## 4. Validation

### New Independent Regression Tests (TDD RED → GREEN)
- `internal/domain/music/scale_test.go`: `TestScaleCatalog_IndependentAll72ScaleSpellings` — explicit hardcoded reference covering all 6 scales × 12 canonical keys (72 combinations), verifying exact spellings, independently computed pitch classes, and degree labels.
- `internal/domain/music/fretboard_test.go`: `TestStandardTuning_AllStringsAll24FretsOctaveTransitions` — all 6 standard strings across frets `0..24` (150 coordinates) checking `+1 semitone/fret` progression and SPN `B → C` octave transitions.
- `internal/domain/music/strategy_test.go`: `TestPentatonic5Pos_AMinorPentatonicPos1ExactCoordinates` — exact verification of all 12 `(string, fret, MIDI, note, octave, degree, isRoot)` locations for A Minor Pentatonic Position 1 (`5–8`).
- `internal/domain/audio/audio_test.go`:
  - `TestStabilityFilter_AttackClearsStaleTransientHistory` — verifying unvoiced gaps and pitch jumps during attack clear stale transient history (`Stability >= 0.95`).
  - `TestYINEstimator_FullGuitarRangeConditioned` — all 51 guitar pitches (`MIDI 38..88`) at `44100 Hz` and `48000 Hz` through `DCBlocker → HPF → LPF → YINEstimator` (±5¢, exact MIDI).
- `internal/application/audio/usecases_test.go`:
  - `TestEventThrottler_EmitsOnLocationSpellingAndOctaveChanges` — immediate emission on location/spelling/octave changes and slice-aliasing safety.
  - `TestUseCases_SustainedNoteContextAndSettingsMusicalAccuracy` — sustained chromatic `StringRange` narrowing, live `standard_6` → `drop_d` `A2` and 24-fret `E4` remapping, `A4 = 432 Hz` reference mapping, `F# Major` `E#3 (7)` and `Eb Natural Minor` `Cb4 (b6)` enharmonic octave spellings.
- `frontend/src/features/audio-detection/AudioDetectionView.test.tsx`: Re-fetching `scaleProjection` and updating Drop D string labels when settings change while `Compare with Scale` is active.
- `frontend/src/features/pattern-trainer/PatternTrainerView.test.tsx`: Stage 5 header shows `"Stage 5 — A Shape Recall Drill"` for CAGED `A Shape`, and no placeholder `"A0"` / `"0"` octave leaks into `aria-label` or tooltips after feedback.
- `frontend/src/features/scale-explorer/ScaleExplorerView.test.tsx`: Focus button shows `"Focus A Shape"` for CAGED `A Shape`.

### Automated Checks Executed
- `go test -race . ./internal/...` — PASS
- `golangci-lint run` — PASS (0 issues)
- `go build . ./internal/...` — PASS
- `pnpm --dir frontend typecheck` — PASS
- `pnpm --dir frontend lint` — PASS
- `pnpm --dir frontend test` — PASS
- `pnpm --dir frontend build` — PASS

---

## 5. Remaining Concerns

1. **Live physical-hardware audio testing:** Automated tests verify synthetic and conditioned DSP waveforms across the full guitar range, `malgo` ring-buffer concurrency, and application/UI pipelines. Real-world acoustic validation (WASAPI capture, USB guitar interfaces such as M-Vave Tank-G, bridge-pickup extreme weak-fundamental harmonics, and ambient mic noise) remains a manual desktop test using `//go:build audio_hardware`.
2. **Short necks (`12–16` frets):** Positions that geometrically cross fret 12 and cannot shift down another octave are clamped to `[0, FretCount]` rather than emitting out-of-bounds frets. Full continuous boxes are geometrically guaranteed on `22–24` fret necks.
3. **Preserved pedagogical conventions:**
   - **CAGED minor labeling:** `natural_minor` and `minor_pentatonic` use relative-major chord-shape labels (`C Shape`, `A Shape`, `G Shape`, `E Shape`, `D Shape`), matching `docs/domain-model.md`.
   - **Canonical 12 roots & blues spelling:** Using the fixed 12 practical root keys (`C, Db, D, Eb, E, F, F#, G, Ab, A, Bb, B`) with `b5` Minor Blues yields theoretically correct double flats (`Bbb`, `Ebb`, `Abb`) in `Db`/`Eb`/`Ab` minor/blues keys, supported in strict Pattern Trainer drills.

---

## 6. Final Assessment

**Verified for all software-testable modules across Phases 1–5.**  
Notes, octaves, frequencies, scale formulas, scale degrees, enharmonic spellings (all 72 scale/key combinations), fretboard coordinates, position patterns (`pentatonic_5pos`, `caged`, `3nps`), adjacent overlaps, trainer grading, and synthetic/unit-tested audio DSP pitch detection and fretboard mapping are independently verified and protected by regression tests. Only live physical-hardware audio testing remains manual.
