import { memo } from "react";
import type { FretboardLayout } from "./geometry";
import type {
  FretLocationView,
  FretboardLabelMode,
  FretboardNoteView,
} from "./types";

interface FretboardNotesLayerProps {
  layout: FretboardLayout;
  notes: readonly FretboardNoteView[];
  stringRowByNumber: ReadonlyMap<number, number>;
  labelMode: FretboardLabelMode;
  emphasizeRoots: boolean;
  selectedKeySet: ReadonlySet<string>;
  onNoteClick?: (loc: FretLocationView) => void;
  onClearSelection?: () => void;
  onNoteHover?: (note: FretboardNoteView | null, x: number, y: number) => void;
}

function noteKey(stringNumber: number, fret: number): string {
  return `${stringNumber}:${fret}`;
}

export const FretboardNotesLayer = memo(function FretboardNotesLayer({
  layout,
  notes,
  stringRowByNumber,
  labelMode,
  emphasizeRoots,
  selectedKeySet,
  onNoteClick,
  onClearSelection,
  onNoteHover,
}: FretboardNotesLayerProps) {
  return (
    <g data-testid="fretboard-notes-layer">
      {notes.map((note) => {
        const row = stringRowByNumber.get(note.stringNumber);
        if (row === undefined) {
          return null;
        }
        const cx = layout.fretCenterX(note.fret);
        const cy = layout.stringY(row);
        const isMuted = note.state === "muted";
        const isSelected = selectedKeySet.has(
          noteKey(note.stringNumber, note.fret)
        );
        const showAsRoot = note.isRoot && emphasizeRoots && !isMuted;

        const baseRadius = showAsRoot
          ? layout.noteRadius + 1.5
          : isMuted
            ? Math.max(9.5, layout.noteRadius - 2)
            : layout.noteRadius;

        const fill = isMuted
          ? "var(--color-bg)"
          : showAsRoot
            ? "var(--color-brand-orange)"
            : "var(--color-brand-teal)";
        const stroke = isSelected
          ? "var(--color-brand-burnt)"
          : showAsRoot
            ? "var(--color-text-primary)"
            : isMuted
              ? "var(--color-text-muted)"
              : "var(--color-border)";
        const textFill = isMuted
          ? "var(--color-text-muted)"
          : showAsRoot
            ? "var(--color-bg)"
            : "var(--color-text-primary)";

        const label =
          labelMode === "note"
            ? note.noteName
            : labelMode === "degree"
              ? note.degree
              : "";

        const ariaLabel = [
          `${note.noteName}${note.octave}`,
          note.isRoot ? "root" : null,
          note.degree ? `scale degree ${note.degree}` : null,
          `String ${note.stringNumber}`,
          `Fret ${note.fret}`,
        ]
          .filter(Boolean)
          .join(", ");

        return (
          <g
            key={noteKey(note.stringNumber, note.fret)}
            role="button"
            tabIndex={0}
            aria-label={ariaLabel}
            aria-pressed={isSelected}
            data-note-state={note.state}
            data-testid={`note-${note.stringNumber}-${note.fret}`}
            opacity={isMuted ? 0.45 : 1}
            className="cursor-pointer focus:outline-none"
            onClick={() =>
              onNoteClick?.({
                stringNumber: note.stringNumber,
                fret: note.fret,
              })
            }
            onKeyDown={(e) => {
              if (e.key === "Enter" || e.key === " ") {
                e.preventDefault();
                onNoteClick?.({
                  stringNumber: note.stringNumber,
                  fret: note.fret,
                });
              } else if (e.key === "Escape") {
                e.preventDefault();
                onClearSelection?.();
              }
            }}
            onMouseEnter={() => onNoteHover?.(note, cx, cy - baseRadius)}
            onMouseLeave={() => onNoteHover?.(null, 0, 0)}
            onFocus={() => onNoteHover?.(note, cx, cy - baseRadius)}
            onBlur={() => onNoteHover?.(null, 0, 0)}
          >
            {isSelected ? (
              <circle
                cx={cx}
                cy={cy}
                r={baseRadius + 4}
                fill="none"
                stroke="var(--color-brand-orange)"
                strokeWidth={2}
              />
            ) : null}

            <circle
              cx={cx}
              cy={cy}
              r={baseRadius}
              fill={fill}
              stroke={stroke}
              strokeWidth={showAsRoot || isSelected ? 2 : 1.25}
              strokeDasharray={isMuted ? "3 2" : undefined}
            />

            {label ? (
              <text
                x={cx}
                y={cy + 4}
                textAnchor="middle"
                fontSize={label.length > 2 ? 10 : labelMode === "degree" ? 11.5 : 12.5}
                fontWeight={600}
                fill={textFill}
                pointerEvents="none"
              >
                {label}
              </text>
            ) : null}
          </g>
        );
      })}
    </g>
  );
});
