interface NoteAnswerPickerProps {
  strictSpelling: boolean;
  allowDoubleAccidentals?: boolean;
  selectedNote: string;
  disabled?: boolean;
  onSelect: (spelledNote: string) => void;
}

const CANONICAL_NOTES: readonly string[] = [
  "C",
  "Db",
  "D",
  "Eb",
  "E",
  "F",
  "F#",
  "G",
  "Ab",
  "A",
  "Bb",
  "B",
];

const NATURAL_NOTES: readonly string[] = ["C", "D", "E", "F", "G", "A", "B"];
const SHARP_NOTES: readonly string[] = ["C#", "D#", "E#", "F#", "G#", "A#", "B#"];
const FLAT_NOTES: readonly string[] = ["Cb", "Db", "Eb", "Fb", "Gb", "Ab", "Bb"];
const DOUBLE_FLAT_NOTES: readonly string[] = [
  "Cbb",
  "Dbb",
  "Ebb",
  "Fbb",
  "Gbb",
  "Abb",
  "Bbb",
];

function NoteButton({
  note,
  selected,
  disabled,
  onSelect,
}: {
  note: string;
  selected: boolean;
  disabled: boolean;
  onSelect: (note: string) => void;
}) {
  return (
    <button
      type="button"
      aria-pressed={selected}
      disabled={disabled}
      onClick={() => onSelect(note)}
      className={`min-w-[2.75rem] rounded-md border px-2.5 py-2 font-mono text-sm font-semibold transition-colors disabled:cursor-not-allowed disabled:opacity-50 ${
        selected
          ? "border-brand-orange bg-brand-teal text-text-primary"
          : "border-border bg-elevated text-text-primary hover:border-brand-orange/70 hover:bg-surface"
      }`}
    >
      {note}
    </button>
  );
}

export function NoteAnswerPicker({
  strictSpelling,
  allowDoubleAccidentals = false,
  selectedNote,
  disabled = false,
  onSelect,
}: NoteAnswerPickerProps) {
  if (!strictSpelling) {
    return (
      <div
        role="group"
        aria-label="Note answer picker"
        className="flex flex-wrap gap-1.5"
      >
        {CANONICAL_NOTES.map((note) => (
          <NoteButton
            key={note}
            note={note}
            selected={selectedNote === note}
            disabled={disabled}
            onSelect={onSelect}
          />
        ))}
      </div>
    );
  }

  return (
    <div
      role="group"
      aria-label="Note answer picker"
      className="flex flex-col gap-2"
    >
      <div className="flex flex-wrap items-center gap-1.5">
        <span className="w-14 text-xs text-text-muted">Natural</span>
        {NATURAL_NOTES.map((note) => (
          <NoteButton
            key={note}
            note={note}
            selected={selectedNote === note}
            disabled={disabled}
            onSelect={onSelect}
          />
        ))}
      </div>
      <div className="flex flex-wrap items-center gap-1.5">
        <span className="w-14 text-xs text-text-muted">Sharp</span>
        {SHARP_NOTES.map((note) => (
          <NoteButton
            key={note}
            note={note}
            selected={selectedNote === note}
            disabled={disabled}
            onSelect={onSelect}
          />
        ))}
      </div>
      <div className="flex flex-wrap items-center gap-1.5">
        <span className="w-14 text-xs text-text-muted">Flat</span>
        {FLAT_NOTES.map((note) => (
          <NoteButton
            key={note}
            note={note}
            selected={selectedNote === note}
            disabled={disabled}
            onSelect={onSelect}
          />
        ))}
      </div>
      {allowDoubleAccidentals ? (
        <div className="flex flex-wrap items-center gap-1.5">
          <span className="w-14 text-xs text-text-muted">Double b</span>
          {DOUBLE_FLAT_NOTES.map((note) => (
            <NoteButton
              key={note}
              note={note}
              selected={selectedNote === note}
              disabled={disabled}
              onSelect={onSelect}
            />
          ))}
        </div>
      ) : null}
    </div>
  );
}
