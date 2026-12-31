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
  suppressAnswerHints?: boolean;
  onNoteClick?: (loc: FretLocationView) => void;
  onClearSelection?: () => void;
  onNoteHover?: (note: FretboardNoteView | null, x: number, y: number) => void;
}

function noteKey(stringNumber: number, fret: number): string {
  return `${stringNumber}:${fret}`;
}

interface NoteVisualStyle {
  radius: number;
  fill: string;
  stroke: string;
  strokeWidth: number;
  strokeDasharray?: string;
  textFill: string;
  opacity: number;
  doubleRing: boolean;
  diamond: boolean;
  symbol?: string;
}

function resolveNoteStyle(
  note: FretboardNoteView,
  baseRadius: number,
  emphasizeRoots: boolean,
  isSelected: boolean,
  suppressAnswerHints: boolean
): NoteVisualStyle {
  if (note.connectionRole === "shared") {
    return {
      radius: baseRadius + 1.5,
      fill: "var(--color-brand-orange)",
      stroke: "var(--color-brand-teal)",
      strokeWidth: 2.25,
      textFill: "var(--color-bg)",
      opacity: 1,
      doubleRing: true,
      diamond: true,
    };
  }
  if (note.connectionRole === "adjacent") {
    return {
      radius: baseRadius,
      fill: "var(--color-elevated)",
      stroke: "var(--color-brand-burnt)",
      strokeWidth: 2,
      textFill: "var(--color-text-primary)",
      opacity: 1,
      doubleRing: false,
      diamond: false,
    };
  }
  if (note.connectionRole === "primary") {
    return {
      radius: baseRadius,
      fill: "var(--color-brand-teal)",
      stroke: "var(--color-border)",
      strokeWidth: 1.5,
      textFill: "var(--color-text-primary)",
      opacity: 1,
      doubleRing: false,
      diamond: false,
    };
  }

  switch (note.state) {
    case "target":
      return {
        radius: baseRadius + 1.5,
        fill: "var(--color-elevated)",
        stroke: "var(--color-brand-orange)",
        strokeWidth: 2.25,
        strokeDasharray: "4 2",
        textFill: "var(--color-brand-orange)",
        opacity: 1,
        doubleRing: false,
        diamond: false,
        symbol: "?",
      };
    case "correct":
      return {
        radius: baseRadius + 1,
        fill: "var(--color-brand-teal)",
        stroke: "var(--color-text-primary)",
        strokeWidth: 2,
        textFill: "var(--color-text-primary)",
        opacity: 1,
        doubleRing: true,
        diamond: false,
        symbol: "✓",
      };
    case "missed":
      return {
        radius: baseRadius + 1,
        fill: "var(--color-bg)",
        stroke: "var(--color-brand-burnt)",
        strokeWidth: 2.25,
        strokeDasharray: "4 2",
        textFill: "var(--color-brand-burnt)",
        opacity: 1,
        doubleRing: false,
        diamond: false,
        symbol: "!",
      };
    case "incorrect":
      return {
        radius: baseRadius + 1,
        fill: "var(--color-brand-crimson)",
        stroke: "var(--color-text-primary)",
        strokeWidth: 2,
        textFill: "var(--color-text-primary)",
        opacity: 1,
        doubleRing: false,
        diamond: false,
        symbol: "×",
      };
    case "muted":
      return {
        radius: Math.max(9.5, baseRadius - 2),
        fill: "var(--color-bg)",
        stroke: "var(--color-text-muted)",
        strokeWidth: 1.25,
        strokeDasharray: "3 2",
        textFill: "var(--color-text-muted)",
        opacity: suppressAnswerHints ? 0.35 : 0.45,
        doubleRing: false,
        diamond: false,
      };
    case "root":
    case "scale":
    case "selected":
    case "detected": {
      const showAsRoot = note.isRoot && emphasizeRoots;
      return {
        radius: showAsRoot ? baseRadius + 1.5 : baseRadius,
        fill: showAsRoot ? "var(--color-brand-orange)" : "var(--color-brand-teal)",
        stroke: isSelected
          ? "var(--color-brand-burnt)"
          : showAsRoot
            ? "var(--color-text-primary)"
            : "var(--color-border)",
        strokeWidth: showAsRoot || isSelected ? 2 : 1.25,
        textFill: showAsRoot ? "var(--color-bg)" : "var(--color-text-primary)",
        opacity: 1,
        doubleRing: false,
        diamond: false,
      };
    }
  }
}

function buildAriaLabel(
  note: FretboardNoteView,
  suppressAnswerHints: boolean
): string {
  if (suppressAnswerHints) {
    return [
      `String ${note.stringNumber}`,
      `Fret ${note.fret}`,
      note.state === "target" ? "target" : null,
    ]
      .filter(Boolean)
      .join(", ");
  }

  return [
    `${note.noteName}${note.octave}`,
    note.isRoot ? "root" : null,
    note.degree ? `scale degree ${note.degree}` : null,
    note.connectionRole === "shared" ? "shared" : null,
    note.state === "correct" ? "correct" : null,
    note.state === "missed" ? "missed" : null,
    note.state === "incorrect" ? "incorrect" : null,
    `String ${note.stringNumber}`,
    `Fret ${note.fret}`,
  ]
    .filter(Boolean)
    .join(", ");
}

export const FretboardNotesLayer = memo(function FretboardNotesLayer({
  layout,
  notes,
  stringRowByNumber,
  labelMode,
  emphasizeRoots,
  selectedKeySet,
  suppressAnswerHints = false,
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
        const isSelected = selectedKeySet.has(
          noteKey(note.stringNumber, note.fret)
        );
        const style = resolveNoteStyle(
          note,
          layout.noteRadius,
          emphasizeRoots,
          isSelected,
          suppressAnswerHints
        );

        const baseLabel =
          suppressAnswerHints
            ? ""
            : labelMode === "note"
              ? note.noteName
              : labelMode === "degree"
                ? note.degree
                : "";
        const label = style.symbol ?? baseLabel;
        const ariaLabel = buildAriaLabel(note, suppressAnswerHints);

        return (
          <g
            key={noteKey(note.stringNumber, note.fret)}
            role="button"
            tabIndex={0}
            aria-label={ariaLabel}
            aria-pressed={isSelected}
            data-note-state={note.state}
            data-connection-role={note.connectionRole}
            data-testid={`note-${note.stringNumber}-${note.fret}`}
            opacity={style.opacity}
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
            onMouseEnter={() => {
              if (!suppressAnswerHints) {
                onNoteHover?.(note, cx, cy - style.radius);
              }
            }}
            onMouseLeave={() => onNoteHover?.(null, 0, 0)}
            onFocus={() => {
              if (!suppressAnswerHints) {
                onNoteHover?.(note, cx, cy - style.radius);
              }
            }}
            onBlur={() => onNoteHover?.(null, 0, 0)}
          >
            {isSelected || style.doubleRing ? (
              <circle
                cx={cx}
                cy={cy}
                r={style.radius + 4}
                fill="none"
                stroke={
                  style.doubleRing && note.state === "correct"
                    ? "var(--color-brand-teal)"
                    : "var(--color-brand-orange)"
                }
                strokeWidth={2}
              />
            ) : null}

            {style.diamond ? (
              <rect
                x={cx - style.radius}
                y={cy - style.radius}
                width={style.radius * 2}
                height={style.radius * 2}
                rx={3}
                transform={`rotate(45 ${cx} ${cy})`}
                fill={style.fill}
                stroke={style.stroke}
                strokeWidth={style.strokeWidth}
              />
            ) : (
              <circle
                cx={cx}
                cy={cy}
                r={style.radius}
                fill={style.fill}
                stroke={style.stroke}
                strokeWidth={style.strokeWidth}
                strokeDasharray={style.strokeDasharray}
              />
            )}

            {label ? (
              <text
                x={cx}
                y={cy + 4}
                textAnchor="middle"
                fontSize={label.length > 2 ? 10 : labelMode === "degree" ? 11.5 : 12.5}
                fontWeight={700}
                fill={style.textFill}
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
