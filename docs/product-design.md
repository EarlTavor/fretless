# Fretless — Product Design Specification

## 1. Product Experience

**Fretless** is a desktop application for learning guitar scales
and memorizing the fretboard.

The core experience is: 1. Select a scale. 2. Select a root key. 3.
Explore its notes on the fretboard. 4. Study individual scale positions.
5. Understand how positions connect. 6. Practice note and scale-degree
recognition. 7. Optionally use audio input to identify played single
notes.

The product should introduce theory progressively. Do not overwhelm
users with advanced information before they need it.

## 2. Core Navigation

Primary modules: - Dashboard - Scale Explorer - Pattern Trainer -
Fretboard Trainer - Audio Detection

Settings are accessible separately.

Keep navigation shallow. Users should not need to move through multiple
pages just to select a scale, key, or position.

## 3. Scale Explorer

The Scale Explorer is the primary module and the main product
experience.

### 3.1 Selection flow

Example: 1. Open Scale Explorer. 2. Select Minor Pentatonic. 3. Select A
as the root key. 4. Choose Position View or Full Fretboard View. 5.
Explore the scale.

The selected scale and key must remain visible while changing positions
or viewing modes.

### 3.2 Initial scale catalog

**Pentatonic** - Minor Pentatonic - Major Pentatonic

**Major and Minor** - Major Scale - Natural Minor

**Blues** - Minor Blues - Major Blues

Organize scales by category. Add search or filtering when the catalog
grows.

### 3.3 Root key selection

Support all twelve chromatic root keys. Changing the key updates the
scale notes and fretboard without changing the selected scale type.

### 3.4 Scale information

Display: - Scale name and root key. - Scale formula. - Notes in the
scale. - Scale degrees. - Interval information.

Secondary theory information should be collapsible so it does not
compete with the fretboard.

## 4. Fretboard Viewing Modes

The product must support two primary viewing modes:

1.  Position View
2.  Full Fretboard View

Users can switch between them without losing the selected scale or key.

### 4.1 Position View

**Purpose:** Learn and memorize one scale pattern at a time.

Example: A Minor Pentatonic --- Position 1.

When a position is selected: - Automatically focus the fretboard
viewport on the relevant fret range. - Make the selected pattern
visually prominent. - Highlight the notes belonging to the selected
position. - Highlight root notes distinctly. - Show note names, scale
degrees, or no labels, according to the user's setting. - De-emphasize
notes outside the selected position. - Preserve enough neighboring
fretboard context to show where the pattern sits.

#### Zoom and focus behavior

Selecting a position should automatically move the fretboard viewport to
that position. This is a contextual focus or zoom, not a destructive
change to the fretboard.

Requirements: - Keep the selected position centered or comfortably
visible. - Use a smooth, brief transition. - Do not crop strings or note
markers. - Provide manual zoom and horizontal scrolling. - Provide an
obvious way to return to Full Fretboard View.

#### Position navigation

For a five-position pentatonic system, show:

``` text
[Position 1] [Position 2] [Position 3]
[Position 4] [Position 5]
```

The selected position must have a clear active state. Previous and next
controls may supplement the position selector.

Selecting another position moves the viewport to the corresponding fret
range.

The position system must be configurable by scale and teaching system.
Do not assume every scale has five positions.

### 4.2 Full Fretboard View

**Purpose:** Understand the selected scale across the entire neck.

Example: A Minor Pentatonic --- Full Fretboard.

Expected behavior: - Display all frets in the configured fretboard
range. - Highlight every fretboard note belonging to the selected
scale. - Highlight all root notes. - Show the scale positions or
position regions where the selected teaching system defines them. - Make
relationships between positions visible. - Preserve note-name and
scale-degree display options.

#### Position identification

For five-position pentatonic patterns: - Make each position identifiable
using a number, subtle boundary, or optional overlay. - Keep the note
colors consistent across positions. - Avoid assigning five saturated
colors to every note. - Keep root notes visually prominent.

#### Selecting a position from Full View

When the user selects a position: - Mark it as selected. - Display its
position number. - Offer an action to focus that position. - Preserve
the current scale and key. - Allow the user to return to Full View
without resetting their selection.

#### Scrolling

If the fretboard is wider than the available window: - Enable horizontal
scrolling. - Keep string labels visible where practical. - Preserve
note-to-fret alignment. - Do not shrink the fretboard to the point that
labels become unreadable.

## 5. Fretboard Display Controls

Provide a compact toolbar near the fretboard.

### View selector

``` text
[Position View] [Full Fretboard]
```

### Label selector

``` text
[Note Names] [Scale Degrees] [Hidden]
```

### Additional controls

-   Show or hide root-note emphasis.
-   Show or hide position boundaries.
-   Zoom in and out.
-   Reset zoom.

Keep frequently used controls visible. Put advanced options in a compact
menu.

## 6. Pattern Trainer

The Pattern Trainer focuses on memorizing individual positions and
understanding how positions connect.

### 6.1 Learning Mode

Display: - Selected scale and key. - Selected position. - Complete
pattern. - Root notes. - Note names. - Scale degrees.

Users can inspect the pattern without answering questions.

### 6.2 Memorization Mode

Gradually hide information: 1. Show all note names. 2. Hide note names
but show scale degrees. 3. Hide scale degrees. 4. Show only the pattern.
5. Ask the user to identify notes manually.

The user should be able to choose a difficulty rather than being forced
through a fixed sequence.

### 6.3 Position Connection Mode

Help users understand adjacent patterns.

Requirements: - Display two neighboring positions. - Highlight shared
notes or overlapping areas. - Show where the patterns connect. - Allow
navigation through neighboring positions. - Allow switching to Full
Fretboard View.

The goal is to help users see the fretboard as a connected map rather
than isolated boxes.

## 7. Fretboard Trainer

The Fretboard Trainer focuses on note recognition.

### Exercise categories

**Note Identification** Question: What note is at the selected string
and fret?

**Find the Note** Question: Find every occurrence of G on the fretboard.

**Scale Identification** Question: Identify all notes belonging to A
Minor Pentatonic.

**Scale Degree Identification** Question: Find the b3 of A Minor
Pentatonic.

### Exercise behavior

-   Randomize questions.
-   Provide immediate feedback.
-   Show the correct answer after an incorrect response.
-   Track accuracy and completion.
-   Allow exercises to be repeated.
-   Allow users to configure strings and fret ranges where relevant.

Difficulty should increase progressively.

## 8. Audio Detection

Audio Detection lets users play individual notes and see the detected
pitch represented on the fretboard.

### User flow

1.  Open Audio Detection.
2.  Select an audio input device.
3.  Connect the guitar.
4.  Optionally select a scale and key for scale-membership feedback.
5.  Play a single note.
6.  Display the detected pitch and possible fretboard locations.

### Display requirements

-   Detected note name.
-   Octave.
-   Frequency.
-   Possible fretboard locations.
-   Whether the note belongs to the selected scale, if one is active.

### Important pitch limitation

Pitch detection identifies the note's pitch, not the physical string or
fret used to play it. The same pitch may exist in multiple fretboard
locations.

The application must show all plausible locations or let the user narrow
the string range. It must not claim to know the exact physical fret
without additional information.

Initial scope is monophonic, single-note detection. Chord recognition is
out of scope.

## 9. Dashboard

Keep the dashboard minimal and useful.

Display: - Recently studied scales. - Recent practice sessions. - Total
practice duration. - Exercise accuracy. - Learning progress. - Quick
access to resume a recent activity.

Do not turn the dashboard into a complex analytics page.

## 10. Settings

### Fretboard

-   Number of frets.
-   Guitar tuning.
-   Default label mode.
-   Default viewing mode.

### Audio

-   Input device.
-   Input level.
-   Detection threshold.

### Practice

-   Default exercise difficulty.
-   Exercise preferences.

### Appearance

-   Dark mode only.
-   Optional UI scaling.

Do not implement a light theme or theme selector.

## 11. User Experience Rules

1.  Keep the selected scale and key visible.
2.  Switching viewing modes must not reset the selected scale or key.
3.  Selecting a position must automatically focus the fretboard on that
    region.
4.  Always provide a clear route back to Full Fretboard View.
5.  Let users choose note names, scale degrees, or hidden labels.
6.  Keep root notes visually distinguishable.
7.  Keep the fretboard as the primary focus.
8.  Introduce advanced theory progressively.
9.  Use consistent navigation and controls.
10. Never imply that pitch detection can identify a unique physical fret
    when the same pitch has multiple possible locations.

## 12. Scope Boundaries

The product focuses on scales, patterns, intervals, fretboard knowledge,
and structured practice.

Out of scope: - Teaching bends, vibrato, slides, hammer-ons, or
pull-offs. - Teaching phrasing or solo composition. - Backing-track
library. - Song learning. - Guitar effects processing. - Guitar tab
editor. - Chord progression generator. - AI-generated solos. - Social
features. - Cloud synchronization. - User accounts.

## 13. Product Acceptance Criteria

The product experience is successful when: 1. A user can select a scale
and key quickly. 2. Position View automatically focuses the correct
fretboard region. 3. Full Fretboard View displays all matching scale
notes across the neck. 4. Users can navigate positions without losing
context. 5. Root notes and other scale notes are distinguishable. 6.
Users can switch between note names and scale degrees. 7. Pattern and
note-recognition exercises are straightforward. 8. Audio detection
identifies single-note pitches and shows possible fretboard locations.
9. The application remains easy to navigate as more scales are added.
10. The entire application consistently uses dark mode.
