# Fretless — Domain Model Specification

> **References:** [Product Design Specification](./product-design.md) · [Frontend Design Specification](./front-end-design.md) · [Software Architecture Specification](./architecture.md) · [Repository Guide](../AGENTS.md)  
> **Scope:** Conceptual and technical domain model for `internal/domain/` (Go standard library only), guiding future backend, SQLite, frontend projection, and audio-detection work.

> **Epistemic Convention**  
> Throughout this document, claims are explicitly labeled to separate objective domain truth from project choices:
> - **[Music Theory Fact]** — Established Western music theory, acoustics standard, or instrument geometry convention (e.g., 12-TET, ISO 16 `A4 = 440 Hz`, Scientific Pitch Notation, MIDI note numbering).
> - **[Design Decision]** — Fretless-specific software modeling choice designed for clarity, extensibility, and solo-developer maintainability within the Wails v3 + Go + SQLite stack.

---

## 1. Purpose and Scope

This document defines the **ubiquitous language**, core types, relationships, invariants, and architectural boundaries of **Fretless**. It bridges product requirements ([product-design.md](./product-design.md)), visual rendering contracts ([front-end-design.md](./front-end-design.md)), and Clean Architecture layers ([architecture.md](./architecture.md)) so that all future code shares a single, musically accurate mental model.

### In-Scope Sub-Domains

1. **Musical Foundation** (`internal/domain/music` — instrument-agnostic): pitch classes, enharmonic spelling, absolute pitch, frequency/cents conversions, intervals, scale degrees, scale definitions, and scale instances.
2. **Guitar and Fretboard Geometry** (`internal/domain/music` — instrument-specific): instrument configurations, tunings, string numbering, fret numbering, forward/inverse pitch-to-location calculations.
3. **Scales, Patterns, and Configurable Position Systems** (`internal/domain/music`): pluggable `PositionStrategy` systems (5-position pentatonic, CAGED, 3NPS, and future systems), octave repeats, adjacent-position overlaps, and Position View / Full Fretboard View projections.
4. **Learning and Practice** (`internal/domain/practice` + `internal/domain/settings`): study history, Pattern Trainer modes and memorization stages, Fretboard Trainer exercise categories, sessions, attempts, evaluation, and minimal dashboard progress summaries.
5. **Future Audio Detection Boundary** (`internal/domain/audio` — **Phase 4**): monophonic pitch representation kept strictly independent of guitar fretboard coordinates and hardware libraries.

### Explicit Non-Goals & Scope Boundaries

- This specification does **not** define Go implementation code, database migration scripts, Wails IPC boilerplate, or React components.
- Audio Detection is **not** part of Phase 1; it is scheduled for Phase 4 ([architecture.md](./architecture.md) §10). Its domain boundary is defined here strictly to prevent coupling when Phase 4 is built.
- Out of scope per [product-design.md](./product-design.md) §12: bends, vibrato, slides, hammer-ons, pull-offs, phrasing instruction, solo composition/generation, AI-generated solos, backing-track library, song learning, guitar effects processing, tab editor, chord progression generator, polyphonic chord detection, social features, cloud synchronization, and user accounts.

---

## 2. Domain Modeling Principles

1. **Zero UI Coupling:** Core music theory lives exclusively in `internal/domain/music` as the single source of truth. React components never compute notes, intervals, scale degrees, frequencies, or fretboard positions—they render backend-projected DTOs.
2. **Separate Music from Instrument:** Abstract musical types (`PitchClass`, `SpelledNote`, `MIDINote`, `Interval`, `ScaleDefinition`, `ScaleInstance`) know nothing about strings, frets, or guitar tunings.
3. **Separate Scale Formulas from Fingering Systems:** A scale's musical identity (`ScaleDefinition`) is independent of how guitarists organize it on the neck (`TeachingSystem` / `PositionStrategy`). One scale can be viewed through multiple fingering systems simultaneously.
4. **No Duplicated Musical Data:** Static catalogs (scales, tunings, teaching systems) reside in Go code. Derived values (scale notes in a key, fretboard locations, frequencies, overlaps) are computed deterministically rather than stored in SQLite.
5. **No Hardcoded Structural Assumptions:** Never assume every scale has 5 positions, every guitar has 6 strings or 22 frets, or every tuning is Standard EADGBE. Keep the model open to alternative tunings (Drop D, Eb Standard, DADGAD), extended-range instruments (7-string, 4-string bass), and additional fingering systems (CAGED, 3NPS, Berklee, etc.).
6. **Explicit Relationships and Invariants:** Prefer named types, explicit 1-based string identifiers, and validated invariants over implicit slice indices or magic constants.
7. **Pragmatic Solo-Developer Simplicity:** Model only the concepts needed to support Fretless's 6 modules cleanly. Avoid enterprise DDD ceremony (event buses, aggregate event sourcing, unnecessary repositories).
8. **No Speculative Abstractions:** Do not model chords, progressions, rhythm/meter, notation clefs, voice leading, or polyphony until a concrete product requirement demands them.
9. **Clean Go & SQLite Mapping:** Favor flat immutable value objects, small interfaces, and stable string catalog IDs that map straightforwardly to Go structs and `modernc.org/sqlite` tables.
10. **Strict Dependency Isolation:** `internal/domain` imports only the Go standard library (`errors`, `fmt`, `math`, `slices`, `time`). It has zero dependency on Wails, `database/sql`, `modernc.org/sqlite`, React, or `malgo`.

---

## 3. Core Domain Concepts

Fretless organizes domain logic into the 4 cohesive packages defined in [architecture.md](./architecture.md) §3, plus shared sentinel errors in `internal/domain/errors.go`:

| Package | Responsibility | Depends On |
| :--- | :--- | :--- |
| `internal/domain/music` | Instrument-agnostic theory (notes, intervals, scales) **and** guitar fretboard/position projection. Internally kept cleanly separated by file/type boundaries. | Go stdlib only |
| `internal/domain/practice` | Pattern Trainer modes, Fretboard Trainer exercises, session lifecycle, evaluation rules, study history, and dashboard summary read model. | `domain/music` |
| `internal/domain/settings` | User-configurable fretboard, audio, practice, and dark-only appearance settings. | `domain/music` (IDs/enums) |
| `internal/domain/audio` | Pure acoustic/pitch types (`DetectedPitch`, `AudioLevel`, `AudioStatus`) and DSP estimator contracts (**Phase 4**). | Go stdlib only |

> **[Design Decision]** Keeping abstract music theory and fretboard geometry inside `internal/domain/music` (rather than splitting into two separate packages) matches the repository layout already specified in `docs/architecture.md` §3 while keeping their types strictly decoupled. If `domain/music` ever grows large enough to warrant splitting, the type boundaries defined below allow a clean move to `domain/theory` and `domain/fretboard`.

### Ubiquitous Language Glossary

| Term | Exact Meaning in Fretless | Do Not Confuse With |
| :--- | :--- | :--- |
| **PitchClass** | Integer `0..11` representing a chromatic tone modulo octave and enharmonic spelling (`C=0`, `C#/Db=1`, …, `B=11`). | A specific octave (`E4`), a spelled note (`Db` vs `C#`), or a fretboard location. |
| **SpelledNote** | A `Letter` (`C..B`) plus `Accidental` (`bb, b, natural, #, ##`). Captures harmonic/diatonic spelling. | `PitchClass` (loses spelling) or `MIDINote` (adds octave). |
| **MIDINote** | Integer `0..127` representing an absolute sounding pitch in 12-TET (`C4=60`, `A4=69`). | `PitchClass` (no octave) or written guitar pitch (transposed +1 octave). |
| **Interval** | Distance between two pitches combining semitone count (`Semitones`) and diatonic letter distance (`GenericStep`), plus quality (`P, m, M, A, d`). | `ScaleDegree` (an interval contextualized relative to a scale's root). |
| **ScaleDegree** | Functional label of a note relative to a scale's root (e.g., `1`, `b3`, `4`, `b5`, `5`, `b7`), backed by an `Interval`. | Absolute note name (which changes with root key). |
| **ScaleDefinition** | Root-independent, instrument-independent scale formula (e.g., Minor Pentatonic = `1 - b3 - 4 - 5 - b7`). | `ScaleInstance` (bound to a key) or a guitar box pattern. |
| **ScaleInstance** | A `ScaleDefinition` instantiated with a concrete root key (`SpelledNote`), yielding spelled scale notes and degrees. | A fretboard pattern or position. |
| **TeachingSystem** | Named pedagogical framework for organizing a scale across a guitar neck (e.g., 5-Position Pentatonic, CAGED, 3NPS). | `ScaleDefinition` (a scale can have multiple teaching systems). |
| **PositionStrategy** | Pluggable algorithm/rule set implementing a `TeachingSystem` to compute `ScalePosition`s for a `ScaleInstance` + `InstrumentConfig`. | A hardcoded 5-position table. |
| **ScalePosition** | One contiguous playable region generated by a `PositionStrategy`, containing its fret range, label/index, and exact `FretLocation`s. | A `FretboardProjection` (the full view DTO sent to the UI). |
| **FretLocation** | Physical coordinate `(StringNumber, Fret)` on a specific instrument neck (`Fret=0` is an open string). | A musical pitch (different locations share the same pitch). |
| **ProjectedNote** | A `FretLocation` enriched with its computed sounding pitch, spelled note, optional scale degree, and UI note state (`root`, `scale`, `selected`, `detected`, `muted`). | `FretLocation` alone (pure geometry). |
| **FretboardProjection** | Complete view-ready output for the SVG fretboard, covering both Position View and Full Fretboard View. | Persisted database state (always computed on demand). |
| **StudyRecord** | Persisted history entry recording the most recent study timestamp of a `(scale_id, root_key, teaching_system_id)`. | `PracticeSession` (graded trainer activity). |
| **PracticeSession** | Persisted record of a Pattern Trainer or Fretboard Trainer session with timing, configuration, and score aggregates. | `StudyRecord` (passive exploration in Scale Explorer). |
| **ExerciseAttempt** | Persisted single question/answer/evaluation record belonging to a `PracticeSession`. | Session-level summary metrics. |
| **DetectedPitch** | Pure acoustic/musical estimate from monophonic audio DSP (`FrequencyHz`, `NearestMIDI`, `Cents`, `Confidence`). | A physical guitar string/fret location. |
| **PitchMappingResult** | Output of combining a `DetectedPitch` with an `InstrumentConfig` (and optional `ScaleInstance`), yielding **all plausible** `[]FretLocation`s. | A single guessed `(string, fret)`. |

---

## 4. Musical Theory Model (Instrument-Agnostic)

Everything in this section is independent of guitars, strings, frets, and audio hardware.

### 4.1 12-Tone Equal Temperament & `PitchClass`

- **[Music Theory Fact]** Western 12-tone equal temperament (12-TET) divides each octave into 12 logarithmically equal semitones (frequency ratio $2^{1/12} \approx 1.059463$ per semitone).
- **[Music Theory Fact]** Under integer notation (*Open Music Theory*), all pitches separated by octaves and all enharmonic equivalents map to a single **pitch class** integer in `0..11`:

| Integer | `0` | `1` | `2` | `3` | `4` | `5` | `6` | `7` | `8` | `9` | `10` | `11` |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **Canonical Names** | `C` | `C#` / `Db` | `D` | `D#` / `Eb` | `E` | `F` | `F#` / `Gb` | `G` | `G#` / `Ab` | `A` | `A#` / `Bb` | `B` |

### 4.2 Enharmonic Spelling (`Letter`, `Accidental`, `SpelledNote`)

- **[Music Theory Fact]** Enharmonic equivalents (e.g., `C#` and `Db`) share the same pitch class and frequency in 12-TET, yet represent different diatonic letters and harmonic functions. For example, **F Major** contains `Bb` (4th degree), never `A#` (which would leave `B` unused and duplicate `A`).
- **[Design Decision]** Fretless separates `PitchClass` (used for fast set membership, MIDI math, and fretboard matching) from `SpelledNote` (used for display labels, scale construction, and theory readouts):
  - `Letter`: `0=C, 1=D, 2=E, 3=F, 4=G, 5=A, 6=B` with natural pitch classes `[0, 2, 4, 5, 7, 9, 11]`.
  - `Accidental`: integer semitone offset (`-2=bb`, `-1=b`, `0=natural`, `+1=#`, `+2=##`).
  - Pitch-class derivation:

$$\text{PitchClass} = \bigl((\text{naturalPC}[\text{Letter}] + \text{Accidental}) \bmod 12 + 12\bigr) \bmod 12$$

- **[Design Decision] Canonical Root Key Spellings (12 Chromatic Keys):** To avoid awkward double-sharps or double-flats in common keys (e.g., `D# Major` requires `F##` and `C##`), the default root-key selector uses the standard practical spellings: `C, Db, D, Eb, E, F, F#/Gb, G, Ab, A, Bb, B`. Users or callers may still pass any valid `SpelledNote` (e.g., `C#` or `Gb`). Display preference (`preferSharps` / `preferFlats`) can be applied when labeling chromatic/outside-scale notes.
- **[Design Decision] Blues Scale Spelling Convention:** In standard guitar pedagogy, the "blue note" in Minor Blues is most commonly written as `b5` (e.g., `Eb` in A Minor Blues), though `#4` (`D#`) is enharmonically identical. Fretless defaults to `b5` for Minor Blues (`1 - b3 - 4 - b5 - 5 - b7`) and `b3` for Major Blues (`1 - 2 - b3 - 3 - 5 - 6`).

### 4.3 Absolute Pitch, Octave, Scientific Pitch Notation & Frequency

- **[Music Theory Fact]** A **pitch** specifies both a pitch class and an octave register (e.g., `E2` vs. `E4`). Under **Scientific Pitch Notation (SPN)** and the **MIDI 1.0 Specification**, Middle C is `C4 = MIDI 60` and concert reference pitch is `A4 = MIDI 69`.
- **[Music Theory Fact]** **ISO 16:1975** establishes the standard tuning pitch `A4 = 440.0 Hz`.
- **[Music Theory Fact] Crucial Guitar Sounding-Pitch Fact:** Standard guitar sheet music is written in octave-transposed treble clef (sounding one octave *lower* than written). **Fretless always models sounding pitch**—the open low E string is **`E2` (MIDI 40, ≈ 82.41 Hz)**, *not* written `E3`.

#### Standard 12-TET Conversions

For MIDI note number $m \in [0, 127]$, frequency $f$ in Hz, and reference pitch $f_{\text{ref}}$ (default `440.0` Hz):

$$f(m) = f_{\text{ref}} \times 2^{\frac{m - 69}{12}}$$

$$m_{\text{exact}}(f) = 69 + 12 \times \log_2\!\left(\frac{f}{f_{\text{ref}}}\right)$$

$$\text{cents}(f, m_{\text{nearest}}) = 1200 \times \log_2\!\left(\frac{f}{f(m_{\text{nearest}})}\right) \in [-50, +50]$$

- **Octave from MIDI integer:** `octave = (midi / 12) - 1`, `pc = midi % 12`.
- **Enharmonic Octave Boundary Edge Case:** `B#3` equals MIDI `60` (same sound as `C4`), and `Cb4` equals MIDI `59` (same sound as `B3`). When displaying a `SpelledNote` paired with a `MIDINote`, compute the displayed octave from the underlying natural letter pitch:

$$\text{spelledOctave} = \frac{\text{midi} - \text{accidental}}{12} - 1$$

- **[Design Decision]** All frequency conversion helpers accept an explicit `referenceA4Hz` parameter (defaulting to `440.0`) rather than embedding a magic constant throughout the codebase.

### 4.4 Intervals and Scale Degrees

- **[Music Theory Fact]** An interval has both a **chromatic size** (semitones) and a **generic diatonic size** (number of letter steps). For example, an augmented second (`A2`) and a minor third (`m3`) both span 3 semitones, yet occupy different letter positions.
- **[Design Decision]** Every `Interval` stores both `Semitones` (`0..11` for simple intervals; `>= 0` if compound intervals are added later) and `GenericStep` (`0..6`, where `0` = unison/1st, `2` = 3rd, `4` = 5th, `6` = 7th), plus `Quality` (`P`, `m`, `M`, `A`, `d`) and canonical short `Symbol` (`1`, `b2`, `2`, `b3`, `3`, `4`, `b5`, `5`, `#5`, `b6`, `6`, `b7`, `7`).
- **Deterministic Scale Spelling Algorithm:** Given any `Root SpelledNote` and `ScaleDegree`, compute:
  1. `targetLetter = (root.Letter + degree.GenericStep) % 7`
  2. `targetPC = (root.PitchClass() + degree.Semitones) % 12`
  3. `rawDiff = (targetPC - naturalPC[targetLetter] + 12) % 12`
  4. Map `rawDiff` into signed shortest accidental offset (`0..6` → `+0..+6`, `7..11` → `-5..-1`; valid spellings fall in `-2..+2`).

  This single algorithm correctly spells **5-note pentatonics**, **6-note blues scales**, **7-note diatonic scales**, and future modes, harmonic minor, or melodic minor without special cases.

### 4.5 Scale Definitions vs. Scale Instances

- **`ScaleDefinition`:** Immutable, root-independent, instrument-independent scale formula (`ID`, `Name`, `Category`, `Degrees []ScaleDegree`, `StepPattern`, `Description`).
- **`ScaleInstance`:** A `ScaleDefinition` bound to a concrete root `SpelledNote`. It exposes the ordered `[]ScaleNote` list, fast `PitchClass` membership check (`ContainsPitchClass`), degree lookup (`DegreeOf`), and root lookup.

#### Initial Scale Catalog (Aligned with [product-design.md](./product-design.md) §3.2)

| ID | Name | Category | Formula | Semitones | Generic Steps | Step Pattern | Concrete Example |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `minor_pentatonic` | Minor Pentatonic | `pentatonic` | `1 - b3 - 4 - 5 - b7` | `[0, 3, 5, 7, 10]` | `[0, 2, 3, 4, 6]` | `m3 - W - W - m3 - W` | **A:** `A, C, D, E, G` |
| `major_pentatonic` | Major Pentatonic | `pentatonic` | `1 - 2 - 3 - 5 - 6` | `[0, 2, 4, 7, 9]` | `[0, 1, 2, 4, 5]` | `W - W - m3 - W - m3` | **C:** `C, D, E, G, A` |
| `major_scale` | Major Scale | `major_minor` | `1 - 2 - 3 - 4 - 5 - 6 - 7` | `[0, 2, 4, 5, 7, 9, 11]` | `[0, 1, 2, 3, 4, 5, 6]` | `W - W - H - W - W - W - H` | **C:** `C, D, E, F, G, A, B` |
| `natural_minor` | Natural Minor | `major_minor` | `1 - 2 - b3 - 4 - 5 - b6 - b7` | `[0, 2, 3, 5, 7, 8, 10]` | `[0, 1, 2, 3, 4, 5, 6]` | `W - H - W - W - H - W - W` | **A:** `A, B, C, D, E, F, G` |
| `minor_blues` | Minor Blues | `blues` | `1 - b3 - 4 - b5 - 5 - b7` | `[0, 3, 5, 6, 7, 10]` | `[0, 2, 3, 4, 4, 6]` | `m3 - W - H - H - m3 - W` | **A:** `A, C, D, Eb, E, G` |
| `major_blues` | Major Blues | `blues` | `1 - 2 - b3 - 3 - 5 - 6` | `[0, 2, 3, 4, 7, 9]` | `[0, 1, 2, 2, 4, 5]` | `W - H - H - m3 - W - m3` | **C:** `C, D, Eb, E, G, A` |

*(Where `H` = 1 semitone, `W` = 2 semitones, `m3` = 3 semitones.)*

---

## 5. Guitar and Fretboard Model (Instrument-Specific)

This layer maps abstract pitches onto a physical fretted instrument neck.

### 5.1 `InstrumentConfig`, `Tuning`, and `StringSpec`

- **[Music Theory Fact]** Standard guitar terminology numbers strings from **thinnest/highest (`1`)** to **thickest/lowest (`6` on a standard guitar)**.
- **[Design Decision]** Fretless stores `StringNumber` **explicitly** (1-based) on each `StringSpec{Number, OpenPitch, Label}` rather than relying on fragile 0-based slice index ordering. This eliminates off-by-one ambiguity between backend math, SVG top-to-bottom rendering (String 1 at top, String N at bottom), and user-facing labels.
- **`InstrumentConfig`** combines a `Tuning` with `FretCount` (default **`22`**, configurable e.g. `12..24`). Fret inlay markers (`[3, 5, 7, 9, 12, 15, 17, 19, 21, 24]`, double dot at `12` and `24`) are derived up to `FretCount`.

#### Standard 6-String Tuning (`standard_6`) — Sounding Pitch

| `StringNumber` | Label | Open Pitch (SPN) | MIDI Note | Frequency (A4 = 440 Hz) | Fret 22 Pitch |
| :---: | :---: | :---: | :---: | :---: | :---: |
| `1` (thinnest / top) | `e` | `E4` | `64` | `329.63 Hz` | `D6` (MIDI `86`, `1174.66 Hz`) |
| `2` | `B` | `B3` | `59` | `246.94 Hz` | `A5` (MIDI `81`, `880.00 Hz`) |
| `3` | `G` | `G3` | `55` | `196.00 Hz` | `F5` (MIDI `77`, `698.46 Hz`) |
| `4` | `D` | `D3` | `50` | `146.83 Hz` | `C5` (MIDI `72`, `523.25 Hz`) |
| `5` | `A` | `A2` | `45` | `110.00 Hz` | `G4` (MIDI `67`, `392.00 Hz`) |
| `6` (thickest / bottom) | `E` | `E2` | `40` | `82.41 Hz` | `D4` (MIDI `62`, `293.66 Hz`) |

*(On a 24-fret guitar, String 1 Fret 24 reaches `E6`, MIDI `88`, `1318.51 Hz`.)*

#### Alternative Tunings & Future String Configurations

Because `Tuning` is a list of `StringSpec` entries rather than a fixed `[6]int` array, alternate tunings and other fretted instruments fit with zero structural changes:

| Tuning ID | Name | Strings (Low → High) | MIDI Open Pitches |
| :--- | :--- | :--- | :--- |
| `standard_6` | Standard (E) | `E2 - A2 - D3 - G3 - B3 - E4` | `[40, 45, 50, 55, 59, 64]` |
| `drop_d` | Drop D | `D2 - A2 - D3 - G3 - B3 - E4` | `[38, 45, 50, 55, 59, 64]` |
| `eb_standard` | Eb Standard | `Eb2 - Ab2 - Db3 - Gb3 - Bb3 - Eb4` | `[39, 44, 49, 54, 58, 63]` |
| `dadgad` | DADGAD | `D2 - A2 - D3 - G3 - A3 - D4` | `[38, 45, 50, 55, 57, 62]` |
| *(future)* `standard_7` | 7-String Standard | `B1 - E2 - A2 - D3 - G3 - B3 - E4` | `[35, 40, 45, 50, 55, 59, 64]` |
| *(future)* `bass_4` | 4-String Bass | `E1 - A1 - D2 - G2` | `[28, 33, 38, 43]` |

### 5.2 Fret Numbering & Forward / Inverse Note Calculations

- `FretLocation{StringNumber, Fret}` uses `Fret = 0` for the open string and `Fret ∈ [1, FretCount]` for fretted notes.
- **Forward Calculation (`FretLocation` → `MIDINote`):**

$$\text{MIDINote}(\text{tuning}, \text{string}, \text{fret}) = \text{openPitch}[\text{string}] + \text{fret}$$

- **Inverse Calculation — Absolute Pitch (`MIDINote` → `[]FretLocation`):**  
  For each string $s$ in `tuning.Strings`:
  - $\text{fret} = \text{targetMIDI} - s.\text{OpenPitch}$
  - Include `(s.Number, fret)` if and only if $0 \le \text{fret} \le \text{FretCount}$.
- **Inverse Calculation — Pitch Class (`PitchClass` → `[]FretLocation`):**  
  For each string $s$ and each fret $f \in [0, \text{FretCount}]$:
  - Include `(s.Number, f)` if and only if $(s.\text{OpenPitch} + f) \bmod 12 = \text{targetPC}$.

### 5.3 One Pitch, Multiple Fretboard Locations

**[Music Theory Fact]** Because adjacent guitar strings overlap in pitch range (tuned mostly in perfect fourths = 5 semitones, with a major third = 4 semitones between Strings 3 and 2), the same exact pitch often exists at **multiple distinct physical `(string, fret)` locations**.

```mermaid
flowchart LR
    Pitch["E4 (MIDI 64 · 329.63 Hz)"]
    Neck["22-Fret Standard 6-String Neck"]
    Pitch --> Neck

    Neck --> L1["String 1 (E4=64), Fret 0 (Open)"]
    Neck --> L2["String 2 (B3=59), Fret 5"]
    Neck --> L3["String 3 (G3=55), Fret 9"]
    Neck --> L4["String 4 (D3=50), Fret 14"]
    Neck --> L5["String 5 (A2=45), Fret 19"]
    Neck -. "Excluded (>22 frets)" .-> L6["String 6 (E2=40), Fret 24 (24-fret only)"]
```

Another common example—**`A3` (MIDI `57`, `220.00 Hz`)** on Standard 6-string tuning:

| String | Open Pitch (MIDI) | Calculation | Resulting Location |
| :---: | :---: | :---: | :---: |
| String 1 (`E4`) | `64` | `57 - 64 = -7` | *Out of range (too high)* |
| String 2 (`B3`) | `59` | `57 - 59 = -2` | *Out of range (too high)* |
| String 3 (`G3`) | `55` | `57 - 55 = 2` | `(String 3, Fret 2)` |
| String 4 (`D3`) | `50` | `57 - 50 = 7` | `(String 4, Fret 7)` |
| String 5 (`A2`) | `45` | `57 - 45 = 12` | `(String 5, Fret 12)` |
| String 6 (`E2`) | `40` | `57 - 40 = 17` | `(String 6, Fret 17)` |

---

## 6. Scale and Pattern Model

**[Music Theory Fact]** A scale's musical formula defines *which pitch classes* belong to the scale. It does **not** dictate how a guitarist divides those notes across strings and frets.

Fretless enforces a 4-layer decomposition:

1. **`ScaleDefinition`** — Root-independent musical formula (`minor_pentatonic`, `major_scale`, etc.).
2. **`ScaleInstance`** — Formula resolved to a root key (`A Minor Pentatonic = {A, C, D, E, G}`).
3. **`TeachingSystem` + `PositionStrategy`** — Pluggable fretboard organization rule compatible with the scale and instrument.
4. **`ScalePosition` + `FretboardProjection`** — Concrete fretboard locations, fret ranges, overlaps, and visual states for **Position View** and **Full Fretboard View**.

### 6.1 Coexisting Fingering / Teaching Systems

Different pedagogical systems exist because guitarists optimize for different musical and ergonomic goals. Fretless **never hardcodes 5 positions across all scales**:

| Teaching System ID | Name | Compatible Scales | Position Count | Notes / String | Typical Fret Span | Primary Pedagogical Focus |
| :--- | :--- | :--- | :---: | :---: | :---: | :--- |
| `pentatonic_5pos` | 5-Position Pentatonic | Pentatonic, Blues | **5** | 2 (pentatonic), 2–3 (blues w/ blue note) | 3–5 frets | Box memorization, blues/rock navigation, octave repeats |
| `caged` | CAGED System | Major, Natural Minor, Pentatonic | **5** (`C, A, G, E, D`) | Mixed 2 and 3 | 4–5 frets | Chord-shape anchoring and compact hand positions |
| `3nps` | Three-Notes-Per-String | 7-note diatonic scales (Major, Natural Minor, future Modes) | **7** (1 per degree) | Strictly **3** | 4–6 frets | Mechanical symmetry across strings and linear shifting |
| *(extensible)* | e.g., Berklee 7-Pos, Segovia, 4NPS | Varies by rule | Varies | Varies | Varies | Added later by registering a new `PositionStrategy` |

### 6.2 How `PositionStrategy` Handles Alternate Tunings

- **Algorithmic strategies** (e.g., `3nps` or 2NPS pentatonic walking): Can compute positions dynamically for *any* tuning and *any* string count by starting each pattern on degree $k$ on the lowest string and selecting the next $n$ consecutive scale tones per string.
- **Template/box-anchored strategies** (e.g., `caged`, classic `pentatonic_5pos`): Anchor shapes around standard interval spacing (`P4-P4-P4-M3-P4`). When a tuning preserves those relative intervals (e.g., `eb_standard`), shapes simply transpose unchanged. When a tuning breaks them (e.g., `dadgad`), the strategy either adapts via constrained fret-window search or declares itself incompatible (`ErrIncompatibleStrategy`) so the UI falls back to Full Fretboard View or an algorithmic strategy.

### 6.3 Octave Repeats on a 22-Fret Neck

On a 22-fret neck, every pattern repeats exactly **+12 frets** higher whenever the shifted range fits within `[0, FretCount]`. For example, in **A Minor Pentatonic** (Standard 6-string, 22 frets):
- **Position 4** sits naturally at both **Frets `0–3`** (open position) and **Frets `12–15`** (+1 octave).
- **Position 5** sits at both **Frets `2–5`** and **Frets `14–17`**.
- **Position 1** sits at both **Frets `5–8`** and **Frets `17–20`**.

**[Design Decision]** Each `ScalePosition` stores its canonical placement (`FretRange` + `Locations`) plus optional `OctaveVariants` (`[]FretRange`) so Position View focuses cleanly on the canonical box while Full Fretboard View and Pattern Trainer remain aware of octave-equivalent positions without duplicating position definitions.

### 6.4 Adjacent Position Overlap (`PositionConnection`)

Adjacent positions share boundary notes on every string. Formally, for adjacent positions $A$ and $B$:

$$\text{SharedLocations}(A, B) = A.\text{Locations} \cap B.\text{Locations}$$

This set intersection powers Pattern Trainer's **Position Connection Mode** ([product-design.md](./product-design.md) §6.3), helping users see how patterns interlock across the neck rather than as isolated boxes.

### 6.5 Supporting Position View & Full Fretboard View

Both viewing modes are projections of the **same `ScaleInstance` and `Positions`**:
- **Full Fretboard View (`viewMode = full`):** Displays every scale note across `0..FretCount` with optional position boundary overlays. Selecting a position marks it active without hiding other notes.
- **Position View (`viewMode = position`):** Keeps the complete `FretboardProjection` data, emphasizes notes inside `activePosition.Locations` (`root` / `scale`), de-emphasizes outside-position notes (`muted`), and supplies `ViewportFocusRange` (the position's `FretRange` padded with 1–2 neighboring frets for spatial context).
- **Invariant:** Switching between `position` and `full` never resets `ScaleID`, `RootKey`, or `TeachingSystemID`.

### 6.6 Scale → Root Key → Strategy → Position Relationship Diagram

```mermaid
flowchart TD
    subgraph Formulas["Scale Definitions (Root-Independent)"]
        MP["minor_pentatonic (1 - b3 - 4 - 5 - b7)"]
        MAJ["major_scale (1 - 2 - 3 - 4 - 5 - 6 - 7)"]
    end

    subgraph Instances["Scale Instances (Formula + Root Key)"]
        AMP["A Minor Pentatonic: A, C, D, E, G"]
        CMJ["C Major: C, D, E, F, G, A, B"]
    end

    MP -- "Root: A" --> AMP
    MAJ -- "Root: C" --> CMJ

    subgraph Systems["Teaching Systems / PositionStrategy"]
        P5["pentatonic_5pos (5 Positions)"]
        CAGED["caged (5 Chord-Anchored Shapes)"]
        TNPS["3nps (7 Positions, 3/string)"]
    end

    AMP --> P5
    CMJ --> CAGED
    CMJ --> TNPS

    P5 --> P5Out["Pos 1 (5-8) <-> Pos 2 (7-10) ... Pos 5 (14-17 / 2-5)"]
    CAGED --> COut["C, A, G, E (7-10), D Shapes"]
    TNPS --> TOut["Pattern 1 (8-13) ... Pattern 7"]

    P5Out --> Proj["FretboardProjection (Position View or Full Fretboard View)"]
    COut --> Proj
    TOut --> Proj
```

### 6.7 Verified Fretboard Pattern Tables

#### Table A: A Minor Pentatonic — 5-Position System (Standard 6-String, 22 Frets)

Scale notes: **`A (1)` · `C (b3)` · `D (4)` · `E (5)` · `G (b7)`**

| Position | Canonical Range | Octave Repeat | Str 6 (`E2`) | Str 5 (`A2`) | Str 4 (`D3`) | Str 3 (`G3`) | Str 2 (`B3`) | Str 1 (`E4`) |
| :---: | :---: | :---: | :--- | :--- | :--- | :--- | :--- | :--- |
| **Pos 1** | `5–8` | `17–20` | `5(A,1), 8(C,b3)` | `5(D,4), 7(E,5)` | `5(G,b7), 7(A,1)` | `5(C,b3), 7(D,4)` | `5(E,5), 8(G,b7)` | `5(A,1), 8(C,b3)` |
| **Pos 2** | `7–10` | `19–22` | `8(C,b3), 10(D,4)` | `7(E,5), 10(G,b7)` | `7(A,1), 10(C,b3)` | `7(D,4), 9(E,5)` | `8(G,b7), 10(A,1)` | `8(C,b3), 10(D,4)` |
| **Pos 3** | `9–13` | — | `10(D,4), 12(E,5)` | `10(G,b7), 12(A,1)` | `10(C,b3), 12(D,4)` | `9(E,5), 12(G,b7)` | `10(A,1), 13(C,b3)` | `10(D,4), 12(E,5)` |
| **Pos 4** | `12–15` | **`0–3`** (open) | `12(E,5), 15(G,b7)` | `12(A,1), 15(C,b3)` | `12(D,4), 14(E,5)` | `12(G,b7), 14(A,1)` | `13(C,b3), 15(D,4)` | `12(E,5), 15(G,b7)` |
| **Pos 5** | `14–17` | **`2–5`** | `15(G,b7), 17(A,1)` | `15(C,b3), 17(D,4)` | `14(E,5), 17(G,b7)` | `14(A,1), 17(C,b3)` | `15(D,4), 17(E,5)` | `15(G,b7), 17(A,1)` |

- **Shared overlap between Pos 1 (`5–8`) and Pos 2 (`7–10`):** 6 locations — `(6,8) C3`, `(5,7) E3`, `(4,7) A3 [Root]`, `(3,7) D4`, `(2,8) G4`, `(1,8) C5`.
- *Check open-neck wraparound:* Open **Pos 5 (`2–5`)** shares `(6,5) A2 [Root]`, `(5,5) D3`, `(4,5) G3`, `(3,5) C4`, `(2,5) E4`, `(1,5) A4 [Root]` with canonical **Pos 1 (`5–8`)**.

#### Table B: C Major — CAGED E-Shape vs. 3NPS Pattern 1 (Same `ScaleInstance`)

Scale notes: **`C (1)` · `D (2)` · `E (3)` · `F (4)` · `G (5)` · `A (6)` · `B (7)`**

| String (Open) | CAGED E-Shape (`7–10`, 17 notes, mixed 2/3 per string) | 3NPS Pattern 1 / Ionian (`8–13`, 18 notes, strict 3 per string) |
| :--- | :--- | :--- |
| **Str 6 (`E2`)** | `7(B,7), 8(C,1), 10(D,2)` *(3)* | `8(C,1), 10(D,2), 12(E,3)` *(3)* |
| **Str 5 (`A2`)** | `7(E,3), 8(F,4), 10(G,5)` *(3)* | `8(F,4), 10(G,5), 12(A,6)` *(3)* |
| **Str 4 (`D3`)** | `7(A,6), 9(B,7), 10(C,1)` *(3)* | `9(B,7), 10(C,1), 12(D,2)` *(3)* |
| **Str 3 (`G3`)** | `7(D,2), 9(E,3), 10(F,4)` *(3)* | `9(E,3), 10(F,4), 12(G,5)` *(3)* |
| **Str 2 (`B3`)** | `8(G,5), 10(A,6)` *(2)* | `10(A,6), 12(B,7), 13(C,1)` *(3)* |
| **Str 1 (`E4`)** | `7(B,7), 8(C,1), 10(D,2)` *(3)* | `10(D,2), 12(E,3), 13(F,4)` *(3)* |

*(Notice the B-string shift: because String 3 → String 2 is a Major 3rd instead of a Perfect 4th, both strategies shift up one fret relative to lower strings on Strings 2 and 1.)*

---

## 7. Learning and Practice Model

This sub-domain models structured learning, exercises, progress tracking, and the minimal Dashboard per [product-design.md](./product-design.md) §§6, 7, 9.

### 7.1 Study History (`StudyRecord`)

Tracks passive exploration in Scale Explorer (distinct from graded practice):
- Key: `(ScaleID, RootKey, TeachingSystemID)` (unique upsert tuple).
- Value: `LastStudiedAt` timestamp.
- Powers Dashboard's *"Recently studied scales"* and one-click resume.

### 7.2 Pattern Trainer

Focuses on memorizing individual patterns and seeing how adjacent patterns connect:

- **`PatternTrainerMode`:** `learning` | `memorization` | `position_connection`.
- **`MemorizationStage` (`1..5`, directly selectable by user—never locked to a forced linear sequence):**
  1. `all_note_names` — Full pattern with note names visible.
  2. `scale_degrees_only` — Note names hidden; scale degrees visible.
  3. `degrees_hidden` — Labels hidden; pattern markers visible.
  4. `pattern_only` — Pattern silhouette / root anchors emphasized only.
  5. `manual_note_recall` — Interactive recall prompt where the user identifies notes manually.
- **`PositionConnectionView`:** Pairs two neighboring positions (`PrimaryPositionIndex`, `AdjacentPositionIndex`) and classifies locations into `PrimaryOnly`, `AdjacentOnly`, and `SharedLocations`.

### 7.3 Fretboard Trainer & Exercise Model

Shared exercise infrastructure serves graded Pattern Trainer drills (`manual_note_recall`) and all four Fretboard Trainer categories:

| `ExerciseCategory` | Prompt | Expected Answer | Grading Rule |
| :--- | :--- | :--- | :--- |
| `note_id` | "What note is at `(String, Fret)`?" | `PitchClass` / `SpelledNote` | Pitch-class match by default; optional strict spelling mode. |
| `find_note` | "Find every occurrence of `G` in range." | Set of `FretLocation`s | Exact set match within active `(StringRange, FretRange)`. |
| `scale_id` | "Identify all notes belonging to A Minor Pentatonic." | Set of `FretLocation`s | Exact set match within active `(StringRange, FretRange)`. |
| `degree_id` | "Find the `b3` of A Minor Pentatonic." | Matching `FretLocation`(s) or `SpelledNote` | Exact match against degree's pitch class / locations in range. |

- **`DifficultyLevel`:** `beginner` | `intermediate` | `advanced` — supplies sensible defaults for `FretRange` (e.g., `0–5`, `0–12`, `0–22`), `StringRange`, key accidental complexity, and `MemorizationStage`. Users may override `StringRange` and `FretRange` directly.
- **`PracticeSession`:** Tracks `ID`, `Module` (`pattern_trainer` | `fretboard_trainer`), optional `Category`, optional `(ScaleID, RootKey, TeachingSystemID, PositionIndex)`, `Difficulty`, `Status` (`in_progress` | `completed` | `abandoned`), `StartedAt`, `EndedAt`, `DurationSec`, `TotalQuestions`, and `CorrectCount`.
- **`ExerciseAttempt`:** Links to `PracticeSession.ID`; stores `QuestionIndex`, `Category`, serialized `Prompt`, `ExpectedAnswer`, `SubmittedAnswer`, `IsCorrect`, `ResponseTimeMs`, and `AnsweredAt`. Enables immediate corrective feedback and per-category accuracy tracking.

### 7.4 Dashboard Progress Read Model (`DashboardSummary`)

A minimal computed read model aggregating SQLite history and session records (never a heavy analytics suite):
- `RecentScales` (latest `StudyRecord`s)
- `RecentSessions` (latest `PracticeSession`s)
- `TotalPracticeDurationSec`
- `OverallAccuracy` (`correct / total`)
- `CategoryAccuracies` (per `ExerciseCategory`)
- `QuickResumeTarget` (most recent scale or session target)

---

## 8. Domain Relationships

```mermaid
erDiagram
    SCALE_DEFINITION ||--o{ SCALE_INSTANCE : "instantiated in key"
    SCALE_DEFINITION ||--|{ SCALE_DEGREE : "composed of"
    SCALE_DEGREE }|--|| INTERVAL : "backed by"
    SCALE_INSTANCE ||--|{ SCALE_NOTE : "spells"
    SCALE_NOTE }|--|| SPELLED_NOTE : "has"
    SCALE_INSTANCE }o--o{ TEACHING_SYSTEM : "mapped by compatible"
    TEACHING_SYSTEM ||--|| POSITION_STRATEGY : "executes"
    INSTRUMENT_CONFIG ||--|| TUNING : "uses"
    TUNING ||--|{ STRING_SPEC : "defines"
    SCALE_INSTANCE ||--o{ FRETBOARD_PROJECTION : "projected into"
    INSTRUMENT_CONFIG ||--o{ FRETBOARD_PROJECTION : "bounds"
    TEACHING_SYSTEM ||--o{ SCALE_POSITION : "generates"
    SCALE_POSITION ||--|{ FRET_LOCATION : "contains"
    SCALE_POSITION ||--o{ POSITION_CONNECTION : "overlaps adjacent"
    FRETBOARD_PROJECTION ||--|{ PROJECTED_NOTE : "renders"
    FRETBOARD_PROJECTION ||--o{ SCALE_POSITION : "overlays"

    SCALE_DEFINITION ||--o{ STUDY_RECORD : "referenced by id"
    PRACTICE_SESSION ||--o{ EXERCISE_ATTEMPT : "records"
    SCALE_DEFINITION ||--o{ PRACTICE_SESSION : "optional scope"

    APP_SETTINGS ||--|| FRETBOARD_SETTINGS : "contains"
    APP_SETTINGS ||--|| AUDIO_SETTINGS : "contains"
    APP_SETTINGS ||--|| PRACTICE_SETTINGS : "contains"
    APP_SETTINGS ||--|| APPEARANCE_SETTINGS : "contains"

    DETECTED_PITCH ||--o{ PITCH_MAPPING_RESULT : "mapped into"
    INSTRUMENT_CONFIG ||--o{ PITCH_MAPPING_RESULT : "resolves locations"
    SCALE_INSTANCE ||--o{ PITCH_MAPPING_RESULT : "optional membership"
```

### Package Dependency Direction

- `domain/music` → **nothing** (Go stdlib only).
- `domain/audio` → **nothing** (Go stdlib only).
- `domain/practice` → `domain/music`.
- `domain/settings` → `domain/music` (catalog IDs and view/label enums).
- `application/audio` → `domain/audio` + `domain/music` (coordinates pitch detection with fretboard mapping).

---

## 9. Entity and Value Object Definitions

| Classification | Type | Key / Identity | Mutability | Storage |
| :--- | :--- | :--- | :--- | :--- |
| **Value Object** | `PitchClass`, `Letter`, `Accidental`, `SpelledNote` | Value equality | Immutable | In-memory |
| **Value Object** | `MIDINote`, `FrequencyHz`, `Cents` | Value equality | Immutable | In-memory |
| **Value Object** | `Interval`, `ScaleDegree`, `ScaleNote` | Value equality | Immutable | In-memory |
| **Value Object** | `StringSpec`, `FretLocation`, `FretRange`, `StringRange` | Value equality | Immutable | In-memory |
| **Value Object** | `PositionConnection`, `ProjectedNote` | Value equality | Immutable | In-memory |
| **Value Object** | `DetectedPitch`, `AudioLevel`, `PitchMappingResult` | Value equality | Immutable | In-memory (ephemeral stream) |
| **Value Object** | `FretboardSettings`, `AudioSettings`, `PracticeSettings`, `AppearanceSettings` | Owned by `AppSettings` | Immutable copy on update | SQLite (`app_settings`) |
| **Catalog Entity** | `ScaleDefinition` | `ID` (e.g., `minor_pentatonic`) | Immutable | Static Go catalog |
| **Catalog Entity** | `Tuning` | `ID` (e.g., `standard_6`) | Immutable | Static Go catalog |
| **Catalog Entity** | `TeachingSystem` | `ID` (e.g., `pentatonic_5pos`, `caged`, `3nps`) | Immutable | Static Go catalog |
| **Computed Projection** | `ScaleInstance`, `ScalePosition`, `FretboardProjection`, `DashboardSummary` | Derived from inputs | Ephemeral / immutable | Computed on demand |
| **Stateful Entity** | `AppSettings` | Singleton `id = 1` | Mutable | SQLite (`app_settings`) |
| **Stateful Entity** | `StudyRecord` | `(scale_id, root_key, teaching_system_id)` | Upsert `LastStudiedAt` | SQLite (`study_history`) |
| **Stateful Entity** | `PracticeSession` | `ID` (UUID / int64) | Lifecycle state changes | SQLite (`practice_sessions`) |
| **Stateful Entity** | `ExerciseAttempt` | `ID` (FK → `PracticeSession`) | Append-only | SQLite (`exercise_attempts`) |

---

## 10. Domain Invariants and Validation Rules

Validation failures map to sentinel errors in `internal/domain/errors.go` (`ErrInvalidInput`, `ErrNotFound`, `ErrIncompatibleStrategy`, `ErrAudioUnavailable`):

### Music Theory (`domain/music`)
1. `PitchClass` MUST satisfy `0 <= pc <= 11`.
2. `Letter` MUST satisfy `0 <= letter <= 6`; `Accidental` MUST satisfy `-2 <= acc <= 2` for standard spellings.
3. `MIDINote` MUST satisfy `0 <= midi <= 127`.
4. `ReferenceA4Hz` MUST be finite and `> 0` (default `440.0`).
5. Every `ScaleDefinition` MUST have a non-empty `ID` and `Name`, at least 2 degrees, first degree `Semitones == 0` and `GenericStep == 0`, and strictly increasing unique `Semitones` in `[0, 11]`.
6. Every 7-note diatonic `ScaleDefinition` (`major_scale`, `natural_minor`, future modes) MUST contain each `GenericStep` `0..6` exactly once.

### Guitar & Fretboard (`domain/music`)
7. Every `Tuning` MUST have `len(Strings) >= 1`, unique 1-based `StringNumber` values covering `1..len(Strings)`, and valid `MIDINote` open pitches.
8. `InstrumentConfig.FretCount` MUST be within supported bounds (e.g., `12 <= FretCount <= 24`, default `22`).
9. Every `FretLocation` validated against an `InstrumentConfig` MUST satisfy `1 <= StringNumber <= len(Tuning.Strings)` and `0 <= Fret <= FretCount`.
10. Every `StringRange` satisfies `1 <= Min <= Max <= len(Tuning.Strings)`; every `FretRange` satisfies `0 <= Min <= Max <= FretCount`.

### Scale & Pattern (`domain/music`)
11. **Scale Membership Integrity:** Every `FretLocation` inside a generated `ScalePosition.Locations` MUST satisfy `scaleInstance.ContainsPitchClass(PitchAt(tuning, loc).PitchClass())`.
12. `PositionStrategy.Supports(scaleDef, tuning)` MUST return `true` before generating positions; otherwise return `ErrIncompatibleStrategy`.
13. `PositionIndex` MUST be in `1..len(Positions)`.
14. Switching `ViewMode` (`position` ↔ `full`) MUST NOT mutate `ScaleID`, `RootKey`, or `TeachingSystemID`.

### Learning & Practice (`domain/practice`)
15. `PracticeSession.TotalQuestions >= 0` and `0 <= CorrectCount <= TotalQuestions`.
16. If `EndedAt` is set, `EndedAt >= StartedAt` and `DurationSec >= 0`.
17. Every `ExerciseAttempt` MUST reference an existing `PracticeSession.ID`.
18. Grading `find_note` and `scale_id` computes expected locations strictly from the session's `InstrumentConfig` and active `(StringRange, FretRange)`—never from a different neck length or tuning.
19. `MemorizationStage` MUST be in `1..5`.

### Future Audio Detection (`domain/audio` + `application/audio`)
20. Initial detection is **monophonic single-note only** (one `DetectedPitch` per event frame).
21. `FrequencyHz > 0`, `Cents ∈ [-50, +50]`, `Confidence ∈ [0, 1]`.
22. **Pitch-Location Honesty:** `PitchMappingResult.CandidateLocations` MUST contain **all** valid `(StringNumber, Fret)` locations matching `DetectedPitch.NearestMIDI` within `InstrumentConfig` (and optional user `StringRange`). It must never fabricate a single unique physical fret.

---

## 11. Example Domain Scenarios

### Scenario 1: A Minor Pentatonic — Position View → Full View → Position Connection
1. User selects `minor_pentatonic` and root `A` in Scale Explorer (`standard_6`, `22` frets, `pentatonic_5pos`).
2. `ScaleInstance` resolves `{A(1), C(b3), D(4), E(5), G(b7)}`.
3. `PositionStrategy` generates 5 canonical positions (Table A in §6.7). User chooses **Position 1** (`FretRange{5, 8}`). `FretboardProjection` marks Position 1's 12 locations as `root` (`A`) or `scale`, marks outside notes as `muted`, and focuses viewport on frets `4–9` (box + 1 fret context).
4. User switches to **Full Fretboard View**. `ScaleID` (`minor_pentatonic`) and `RootKey` (`A`) are preserved; every matching location across frets `0–22` becomes active with subtle position boundaries.
5. In Pattern Trainer's **Position Connection Mode**, user inspects Positions 1 and 2 together. `PositionConnection(1, 2)` yields 6 shared boundary notes: `(6,8) C3`, `(5,7) E3`, `(4,7) A3 [Root]`, `(3,7) D4`, `(2,8) G4`, `(1,8) C5`.

### Scenario 2: C Major — Coexisting CAGED (5 Positions) and 3NPS (7 Positions)
1. Same `ScaleInstance`: `major_scale` + `C` → `{C, D, E, F, G, A, B}`.
2. Switching `TeachingSystem` from `caged` to `3nps` leaves `ScaleDefinition`, `RootKey`, and `ScaleInstance` completely unchanged.
3. Under `caged`, `PositionStrategy` returns **5** chord-anchored shapes (e.g., E-Shape at Frets `7–10`, 17 notes, mixed 2/3 per string).
4. Under `3nps`, `PositionStrategy` returns **7** mode-indexed shapes (e.g., Pattern 1 / Ionian at Frets `8–13`, 18 notes, strictly 3 per string).

### Scenario 3: Fretboard Trainer — `find_note` & `degree_id`
1. **Find the Note (`G`, frets `0–12`, `standard_6`):** Target `PitchClass = 7`. Expected location set is the 7 locations: `(6,3), (5,10), (4,5), (3,0), (3,12), (2,8), (1,3)`. If the user submits only 6 (missing open `(3,0)`), `EvaluationResult.IsCorrect = false` and returns the complete 7-location set with immediate feedback.
2. **Scale Degree Identification (`b3` of A Minor Pentatonic, frets `5–8`):** Target `ScaleDegree = b3` (`PitchClass = 0`, `C`). Valid locations in range: `(6,8) C3`, `(3,5) C4`, `(1,8) C5`.
3. Every submission appends an `ExerciseAttempt` to the active `PracticeSession`; completing the session updates `EndedAt`, `DurationSec`, `CorrectCount`, and Dashboard summaries.

### Scenario 4: Alternate Tuning — Drop D (`D2-A2-D3-G3-B3-E4`)
1. User changes `FretboardSettings.TuningID` from `standard_6` to `drop_d`. Only String 6's open pitch changes (`40` → `38`).
2. `ScaleDefinition` and `ScaleInstance` are untouched.
3. `PitchAt(dropD, {6, 7})` yields `38 + 7 = 45 (A2)`—shifted +2 frets compared to Standard `{6, 5}`.
4. `LocationsForPitch(dropD, E4=64)` keeps Strings 1–5 identical (`(1,0), (2,5), (3,9), (4,14), (5,19)`) while String 6 would require fret `26` (excluded on both 22- and 24-fret necks).

---

## 12. Go Struct Representation (Illustrative)

> The snippets below are **illustrative domain blueprints**, not final implementation code. All packages import Go standard library types only.

### `package music` (`internal/domain/music`)

```go
package music

// --- Instrument-Agnostic Music Theory ---

type PitchClass uint8 // 0..11 (C=0, ..., B=11)
type Letter uint8     // 0..6 (C=0, D=1, E=2, F=3, G=4, A=5, B=6)
type Accidental int8  // -2=bb, -1=b, 0=natural, +1=#, +2=##
type MIDINote uint8   // 0..127 (C4=60, A4=69; guitar sounding pitch E2=40)
type FrequencyHz float64

type SpelledNote struct {
	Letter     Letter
	Accidental Accidental
}

type IntervalQuality string // "P", "m", "M", "A", "d"

type Interval struct {
	Semitones   int             // 0..11 (or >= 0 if extended later)
	GenericStep int             // 0..6 (0=unison, 2=third, 4=fifth, 6=seventh)
	Quality     IntervalQuality
	Symbol      string          // e.g., "1", "b3", "4", "b5", "5", "b7"
}

type ScaleDegree struct {
	Interval Interval
	IsRoot   bool
}

type ScaleCategory string

const (
	CategoryPentatonic ScaleCategory = "pentatonic"
	CategoryMajorMinor ScaleCategory = "major_minor"
	CategoryBlues      ScaleCategory = "blues"
)

type ScaleDefinition struct {
	ID          string        // e.g., "minor_pentatonic"
	Name        string
	Category    ScaleCategory
	Degrees     []ScaleDegree
	StepPattern string        // e.g., "m3 - W - W - m3 - W"
	Description string
}

type ScaleNote struct {
	Spelled    SpelledNote
	PitchClass PitchClass
	Degree     ScaleDegree
}

type ScaleInstance struct {
	Definition ScaleDefinition
	Root       SpelledNote
	Notes      []ScaleNote
}

// --- Guitar & Fretboard Geometry ---

type StringSpec struct {
	Number    int      // 1-based: 1 = highest/thinnest, N = lowest/thickest
	OpenPitch MIDINote // Sounding pitch (e.g., E2=40 for Standard low E)
	Label     string   // e.g., "e", "B", "G", "D", "A", "E"
}

type Tuning struct {
	ID      string       // e.g., "standard_6", "drop_d"
	Name    string
	Strings []StringSpec
}

type InstrumentConfig struct {
	Tuning    Tuning
	FretCount int // Default 22; e.g., 12..24
}

type FretLocation struct {
	StringNumber int // 1-based
	Fret         int // 0 = open string
}

type FretRange struct {
	Min int
	Max int
}

type StringRange struct {
	Min int // 1-based (thinnest)
	Max int // 1-based (thickest)
}

// --- Teaching Systems, Positions & Projections ---

type ViewMode string // "position" | "full"
type LabelMode string // "note" | "degree" | "hidden"
type NoteState string // "root" | "scale" | "selected" | "detected" | "muted"

type ScalePosition struct {
	Index          int            // 1-based within teaching system
	Label          string         // e.g., "Position 1", "E Shape", "Ionian"
	FretRange      FretRange
	OctaveVariants []FretRange
	Locations      []FretLocation
}

type PositionConnection struct {
	PrimaryIndex    int
	AdjacentIndex   int
	SharedLocations []FretLocation
	PrimaryOnly     []FretLocation
	AdjacentOnly    []FretLocation
}

type ProjectedNote struct {
	Location   FretLocation
	Pitch      MIDINote
	Spelled    SpelledNote
	Octave     int
	Frequency  FrequencyHz
	Degree     *ScaleDegree // nil if outside scale
	State      NoteState
	PositionID int          // 0 if unassigned
}

type FretboardProjection struct {
	Scale              ScaleInstance
	Instrument         InstrumentConfig
	TeachingSystemID   string
	ViewMode           ViewMode
	LabelMode          LabelMode
	ActivePosition     int       // 0 if none selected
	ViewportFocusRange FretRange // Position + neighboring context frets
	Positions          []ScalePosition
	Notes              []ProjectedNote
}

type TeachingSystem struct {
	ID                 string // e.g., "pentatonic_5pos", "caged", "3nps"
	Name               string
	Description        string
	CompatibleScaleIDs []string
}

type PositionStrategy interface {
	System() TeachingSystem
	Supports(scale ScaleDefinition, tuning Tuning) bool
	Generate(instance ScaleInstance, instrument InstrumentConfig) ([]ScalePosition, error)
}
```

### `package practice` (`internal/domain/practice`)

```go
package practice

import (
	"time"
	"fretless/internal/domain/music"
)

type PracticeModule string     // "pattern_trainer" | "fretboard_trainer"
type ExerciseCategory string   // "note_id" | "find_note" | "scale_id" | "degree_id"
type DifficultyLevel string    // "beginner" | "intermediate" | "advanced"
type PatternTrainerMode string // "learning" | "memorization" | "position_connection"
type MemorizationStage uint8   // 1..5
type SessionStatus string      // "in_progress" | "completed" | "abandoned"

type ExerciseConfig struct {
	Module           PracticeModule
	Category         ExerciseCategory
	Difficulty       DifficultyLevel
	ScaleID          string
	RootKey          music.SpelledNote
	TeachingSystemID string
	PositionIndex    int
	StringRange      music.StringRange
	FretRange        music.FretRange
	StrictSpelling   bool
}

type ExerciseQuestion struct {
	Index          int
	Category       ExerciseCategory
	PromptText     string
	TargetLocation *music.FretLocation
	TargetPitch    *music.PitchClass
	TargetDegree   *music.ScaleDegree
	StringRange    music.StringRange
	FretRange      music.FretRange
}

type ExerciseAnswer struct {
	SpelledNote *music.SpelledNote
	Locations   []music.FretLocation
}

type EvaluationResult struct {
	IsCorrect   bool
	Expected    ExerciseAnswer
	Explanation string
}

type PracticeSession struct {
	ID               string
	Module           PracticeModule
	Category         ExerciseCategory
	ScaleID          string
	RootKey          string
	TeachingSystemID string
	PositionIndex    int
	Difficulty       DifficultyLevel
	Status           SessionStatus
	StartedAt        time.Time
	EndedAt          *time.Time
	DurationSec      int
	TotalQuestions   int
	CorrectCount     int
}

type ExerciseAttempt struct {
	ID              int64
	SessionID       string
	QuestionIndex   int
	Category        ExerciseCategory
	PromptJSON      string
	ExpectedJSON    string
	SubmittedJSON   string
	IsCorrect       bool
	ResponseTimeMs  int
	AnsweredAt      time.Time
}

type StudyRecord struct {
	ScaleID          string
	RootKey          string
	TeachingSystemID string
	LastStudiedAt    time.Time
}

type DashboardSummary struct {
	RecentScales             []StudyRecord
	RecentSessions           []PracticeSession
	TotalPracticeDurationSec int
	OverallAccuracy          float64
	CategoryAccuracies       map[ExerciseCategory]float64
	QuickResumeTarget        *StudyRecord
}
```

### `package settings` (`internal/domain/settings`)

```go
package settings

import "fretless/internal/domain/music"

type FretboardSettings struct {
	FretCount         int             // Default 22
	TuningID          string          // Default "standard_6"
	DefaultLabelMode  music.LabelMode // "note" | "degree" | "hidden"
	DefaultViewMode   music.ViewMode  // "position" | "full"
	PreferredAccident string          // "auto" | "sharp" | "flat"
}

type AudioSettings struct {
	InputDeviceID      string
	DetectionThreshold float64 // RMS/level gate threshold
	ReferenceA4Hz      float64 // Default 440.0
}

type PracticeSettings struct {
	DefaultDifficulty string // "beginner" | "intermediate" | "advanced"
	StrictSpelling    bool
	DefaultQuestionCount int
}

type AppearanceSettings struct {
	// Dark mode only — no theme toggle or light-mode fields
	UIScale float64 // Default 1.0
}

type AppSettings struct {
	Fretboard  FretboardSettings
	Audio      AudioSettings
	Practice   PracticeSettings
	Appearance AppearanceSettings
}
```

### `package audio` (`internal/domain/audio` — Future Phase 4)

```go
package audio

import "time"

type AudioStatus string // "idle" | "listening" | "error"

// DetectedPitch is strictly instrument-agnostic: zero string/fret fields.
type DetectedPitch struct {
	FrequencyHz float64
	NearestMIDI uint8
	Cents       float64 // Deviation in [-50, +50]
	Confidence  float64 // Estimator clarity in [0, 1]
	Timestamp   time.Time
}

type AudioLevel struct {
	RMS     float64
	DB      float64
	Clipped bool
}
```

*(In `internal/application/audio`, a `PitchMappingResult` pairs `audio.DetectedPitch` with `[]music.FretLocation`, `InSelectedScale bool`, and `*music.ScaleDegree`.)*

---

## 13. SQLite Persistence Considerations

Per [architecture.md](./architecture.md) §6, persistence uses pure-Go **`modernc.org/sqlite`** in WAL mode (`journal_mode(WAL)`, `busy_timeout(5000)`, `foreign_keys(1)`, `SetMaxOpenConns(1)`) with forward-only embedded SQL migrations (`//go:embed migrations/*.sql`).

### Static Go Catalogs vs. Persisted SQLite Data

| Data | Location | Rationale |
| :--- | :--- | :--- |
| `ScaleDefinition`, `Tuning`, `TeachingSystem`, `PositionStrategy` | Static Go code (`internal/domain/music`) | Deterministic, version-controlled, unit-tested, zero migration drift. Referenced by stable string IDs. |
| `ScaleInstance`, `ScalePosition`, `FretboardProjection`, `FrequencyHz` | Computed in memory | Pure functions of catalog + root + instrument config; storing them would duplicate truth. |
| `AppSettings`, `StudyRecord`, `PracticeSession`, `ExerciseAttempt` | SQLite (`fretless.db`) | User-generated mutable state requiring ACID durability across restarts. |

### Entity-to-Table Mapping (Aligned with [architecture.md](./architecture.md) §6)

1. **`app_settings`** — Singleton row (`id = 1`) holding typed columns or JSON blobs for `fretboard`, `audio`, `practice`, and `appearance` settings.
2. **`study_history`** — Stores `(scale_id, root_key, teaching_system_id, last_studied_at)` with a `UNIQUE(scale_id, root_key, teaching_system_id)` constraint for idempotent upserts.
3. **`practice_sessions`** — Stores `id`, `module`, `category`, `scale_id`, `root_key`, `teaching_system_id`, `position_index`, `difficulty`, `status`, `started_at`, `ended_at`, `duration_seconds`, `total_questions`, `correct_count`. Indexed by `started_at DESC` for Dashboard queries.
4. **`exercise_attempts`** — Stores `id`, `session_id` (`REFERENCES practice_sessions(id) ON DELETE CASCADE`), `question_index`, `category`, `prompt_json`, `expected_json`, `submitted_json`, `is_correct`, `response_time_ms`, `answered_at`. Using JSON columns for polymorphic prompt/answer payloads avoids sparse wide tables or excessive EAV joins.
5. **`schema_migrations`** — Tracks applied forward-only embedded migrations.

### Integrity & Future Extensibility Notes
- **Catalog ID Stability:** Once persisted in `study_history` or `practice_sessions`, never rename existing catalog IDs (e.g., `minor_pentatonic`, `standard_6`). If an ID is deprecated later, keep a read-only alias table in Go so historical records still resolve cleanly.
- **Deferred Tables:** Do not create `custom_tunings` or `pattern_progress` tables in Phase 1. Per-position accuracy can already be aggregated from `practice_sessions` + `exercise_attempts`; add dedicated tables only when a concrete product feature requires them.

---

## 14. Future Audio Detection Integration (Phase 4)

Audio Detection is implemented in **Phase 4** ([architecture.md](./architecture.md) §10) and is strictly **monophonic single-note detection**. Chord recognition is out of scope.

### Strict Decoupling Architecture

```mermaid
flowchart LR
    Capture["infrastructure/audio (malgo lock-free ring buffer)"] --> DSP["domain/audio (YIN / MPM pitch estimator)"]
    DSP --> DP["DetectedPitch (FrequencyHz, NearestMIDI, Cents, Confidence)"]
    DP --> Mapper["application/audio (Pitch-to-Fretboard Mapper)"]
    Config["InstrumentConfig + Optional StringRange"] --> Mapper
    Scale["Optional ScaleInstance"] --> Mapper
    Mapper --> Out["PitchMappingResult (All plausible FretLocations, InSelectedScale, MatchedDegree)"]
    Out --> Emit["Typed Event: audio:pitch (20-30 Hz throttled)"]
```

- **`domain/audio` knows nothing about guitars:** `DetectedPitch` is an acoustic observation usable even for a tuner or non-guitar instrument.
- **`domain/music` knows nothing about audio:** It simply exposes `LocationsForPitch(instrument, midiNote)` and `ScaleInstance.DegreeOf(pitchClass)`.
- **Pitch-Location Honesty ([product-design.md](./product-design.md) §8):** When the user plays `E4` (`329.63 Hz`), `PitchMappingResult` returns **all 5** valid locations on a 22-fret Standard neck (`(1,0), (2,5), (3,9), (4,14), (5,19)`), narrowed only when the user explicitly sets a `StringRange` filter.
- **Optional Scale Feedback:** When a scale and key are active, `application/audio` checks `scaleInstance.ContainsPitchClass(pc)` and attaches the matching `ScaleDegree` (`root` or `scale`) without coupling DSP math to UI state.

---

## 15. Design Decisions and Trade-offs

| # | Decision | Type | Alternative Considered | Rationale | Trade-off |
| :---: | :--- | :--- | :--- | :--- | :--- |
| 1 | Separate `PitchClass`, `SpelledNote`, and `MIDINote` | Fact + Design | Plain string notes (e.g., `"C#4"`) | Supports accurate diatonic spelling, fast modulo-12 math, and exact MIDI/Hz conversions without string parsing. | Slightly more types to map into JSON/TS DTOs. |
| 2 | Always model **sounding pitch** (`E2 = MIDI 40`) | Music Theory Fact | Written guitar pitch (`E3 = MIDI 52`) | Matches real acoustic frequencies, MIDI hardware, and YIN/MPM DSP detections directly. | Developers reading standard guitar sheet music must remember the -1 octave offset. |
| 3 | Pluggable `PositionStrategy` interface | Design Decision | Static 5-position fret tables per scale | Allows 5-position pentatonic, CAGED, 3NPS (7 positions), and future systems to coexist cleanly. | Requires explicit compatibility checks for alternate tunings (e.g., DADGAD). |
| 4 | Static Go catalogs + SQLite user state | Design Decision | Seed scales/tunings into SQLite tables | Pure-Go deterministic truth, easy testing, zero seed-migration drift. | Adding user-defined custom scales/tunings later will require new persistence tables. |
| 5 | Explicit 1-based `StringNumber` (`1` = thinnest) | Fact + Design | 0-based slice index | Matches universal guitar convention and prevents upside-down rendering bugs across string counts. | Must convert cleanly when indexing slices or rendering SVG rows. |
| 6 | Canonical position + `OctaveVariants` | Design Decision | Duplicate positions (e.g., Pos 1a & Pos 1b) | Keeps position selectors concise (5 buttons for pentatonic, not 8) while still modeling octave repeats on 22-fret necks. | UI must decide whether to highlight canonical, open, or both variants in Full View. |
| 7 | Pitch-class equivalence by default in `note_id` | Design Decision | Always require exact enharmonic spelling | Friendlier for guitar learners (accepts `C#` or `Db` outside strict theory drills) while offering a `StrictSpelling` option. | Strict enharmonic fluency requires explicitly enabling `StrictSpelling`. |
| 8 | Return all plausible `(string, fret)` locations in audio | Fact + Design | Heuristic "best single fret" guess | Monophonic pitch alone physically cannot identify the plucked string/fret; honesty prevents misleading beginners. | Higher visual density on the SVG overlay unless the user filters by `StringRange`. |

---

## 16. External References

### Music Theory, Pitch & Standards
- **Open Music Theory** (VIVA Pressbooks) — [https://viva.pressbooks.pub/openmusictheory/](https://viva.pressbooks.pub/openmusictheory/)  
  *Validates pitch vs. pitch class, enharmonic equivalence, integer notation (`0..11`), intervals, scale degrees, and diatonic/pentatonic collections.*
- **UNSW Music Acoustics — Note names, MIDI numbers and frequencies** (Prof. Joe Wolfe) — [https://www.phys.unsw.edu.au/jw/notes.html](https://www.phys.unsw.edu.au/jw/notes.html)  
  *Validates 12-TET frequency ↔ MIDI conversion formulas and standard concert pitch `A4 = 440 Hz`.*
- **UNSW Music Acoustics — Guitar Acoustics** — [https://www.phys.unsw.edu.au/jw/guitars.html](https://www.phys.unsw.edu.au/jw/guitars.html)  
  *Validates guitar sounding pitch (`E2 ≈ 82.4 Hz`) vs. octave-transposed standard guitar notation.*
- **The MIDI Association — MIDI 1.0 Specifications** — [https://www.midi.org/specs](https://www.midi.org/specs)  
  *Validates MIDI note numbering `0..127` (`C4 = 60`, `A4 = 69`).*
- **ISO 16:1975 — Acoustics — Standard tuning frequency (Standard musical pitch)** — [https://www.iso.org](https://www.iso.org)  
  *International standard specifying `A4 = 440 Hz` concert pitch.*
- **MusicTheory.net** — [https://www.musictheory.net](https://www.musictheory.net)  
  *Validates generic vs. specific intervals and major/minor scale construction.*

### Guitar Pedagogy & Fingering Systems
- **JustinGuitar — Minor Pentatonic: The 5 Patterns** — [https://www.justinguitar.com/guitar-lessons/minor-pentatonic-the-5-patterns-sc-304](https://www.justinguitar.com/guitar-lessons/minor-pentatonic-the-5-patterns-sc-304)  
  *Validates the 5-position minor pentatonic box layouts and adjacent pattern connections.*
- **JustinGuitar — The CAGED System** — [https://www.justinguitar.com/classes/caged-system](https://www.justinguitar.com/classes/caged-system)  
  *Validates the 5 chord-anchored fretboard zones (`C, A, G, E, D`) and mixed 2/3-notes-per-string geometry.*

### Open-Source Software References (Architectural Inspiration)
- **Tonal (`tonaljs/tonal`)** — [https://github.com/tonaljs/tonal](https://github.com/tonaljs/tonal)  
  *Inspiration for pure, immutable note/interval/scale modeling and enharmonic tokenization.*
- **music21 Documentation** — [https://www.music21.org/music21docs/](https://www.music21.org/music21docs/)  
  *Reference for separating diatonic letter, accidental, pitch class, and octave cleanly.*
- **TuxGuitar (`helge17/tuxguitar`)** — [https://github.com/helge17/tuxguitar](https://github.com/helge17/tuxguitar)  
  *Reference for modeling string specifications, tunings, and `(string, fret)` coordinates on fretted instruments.*

### Monophonic Pitch Detection Algorithms (Future Phase 4 Reference)
- de Cheveigné, A. & Kawahara, H. (2002). *"YIN, a fundamental frequency estimator for speech and music."* *The Journal of the Acoustical Society of America*, 111(4), 1917–1930.  
  DOI: [https://doi.org/10.1121/1.1458024](https://doi.org/10.1121/1.1458024) · PubMed: [https://pubmed.ncbi.nlm.nih.gov/12002874/](https://pubmed.ncbi.nlm.nih.gov/12002874/)
- McLeod, P. & Wyvill, G. (2005). *"A Smarter Way to Find Pitch."* *Proceedings of the International Computer Music Conference (ICMC 2005)*.  
  PDF: [http://www.cs.otago.ac.nz/tartini/papers/A_Smarter_Way_to_Find_Pitch.pdf](http://www.cs.otago.ac.nz/tartini/papers/A_Smarter_Way_to_Find_Pitch.pdf) · ResearchGate: [https://www.researchgate.net/publication/230554927_A_smarter_way_to_find_pitch](https://www.researchgate.net/publication/230554927_A_smarter_way_to_find_pitch)
