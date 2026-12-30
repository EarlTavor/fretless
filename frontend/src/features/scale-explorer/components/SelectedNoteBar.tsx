import type { FretboardNoteView } from "@shared/fretboard";

interface SelectedNoteBarProps {
  note: FretboardNoteView | null;
  onClear: () => void;
}

export function SelectedNoteBar({ note, onClear }: SelectedNoteBarProps) {
  return (
    <div
      data-testid="selected-note-bar"
      className="flex min-h-[2.75rem] items-center justify-between gap-4 rounded-lg border border-border bg-surface px-4 py-2"
    >
      {note ? (
        <>
          <div className="flex flex-wrap items-center gap-3 text-sm">
            <span className="font-semibold text-text-primary">
              {note.noteName}
              {note.octave}
            </span>
            {note.isRoot ? (
              <span className="rounded border border-brand-orange bg-brand-orange/20 px-1.5 py-0.5 text-xs font-semibold text-brand-orange">
                Root
              </span>
            ) : null}
            {note.degree ? (
              <span className="text-text-secondary">
                Degree <span className="font-medium text-text-primary">{note.degree}</span>
              </span>
            ) : null}
            <span className="text-text-secondary">
              String {note.stringNumber} · Fret {note.fret}
            </span>
            <span className="font-mono text-xs text-text-primary">
              {note.frequencyHz.toFixed(2)} Hz
            </span>
          </div>

          <button
            type="button"
            onClick={onClear}
            className="shrink-0 rounded-md border border-border bg-elevated px-2.5 py-1 text-xs font-medium text-text-secondary transition-colors hover:text-text-primary"
          >
            Clear (Esc)
          </button>
        </>
      ) : (
        <p className="text-xs text-text-muted">
          Click a note on the fretboard to inspect pitch, degree, string/fret, and frequency.
        </p>
      )}
    </div>
  );
}
