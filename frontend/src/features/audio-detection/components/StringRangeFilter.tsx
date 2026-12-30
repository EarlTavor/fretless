import type { FretboardStringView, StringRangeView } from "@shared/fretboard";

interface StringRangeFilterProps {
  strings: readonly FretboardStringView[];
  value: StringRangeView | null;
  onChange: (next: StringRangeView | null) => void;
}

export function StringRangeFilter({
  strings,
  value,
  onChange,
}: StringRangeFilterProps) {
  const stringCount = strings.length || 6;
  const minVal = value?.min ?? 1;
  const maxVal = value?.max ?? stringCount;
  const isFiltered = value !== null;

  const updateRange = (nextMin: number, nextMax: number) => {
    const safeMin = Math.min(nextMin, nextMax);
    const safeMax = Math.max(nextMin, nextMax);
    if (safeMin <= 1 && safeMax >= stringCount) {
      onChange(null);
      return;
    }
    onChange({ min: safeMin, max: safeMax });
  };

  return (
    <div className="flex flex-wrap items-end gap-3 rounded-lg border border-border bg-surface px-4 py-2.5">
      <div className="flex flex-col gap-1">
        <label
          htmlFor="audio-string-min"
          className="text-xs font-medium text-text-secondary"
        >
          From string
        </label>
        <select
          id="audio-string-min"
          value={String(minVal)}
          onChange={(e) => updateRange(Number(e.target.value), maxVal)}
          className="rounded-md border border-border bg-elevated px-2.5 py-1.5 font-mono text-xs text-text-primary hover:border-text-muted"
        >
          {strings.map((s) => (
            <option key={s.number} value={String(s.number)}>
              S{s.number} ({s.label})
            </option>
          ))}
        </select>
      </div>

      <div className="flex flex-col gap-1">
        <label
          htmlFor="audio-string-max"
          className="text-xs font-medium text-text-secondary"
        >
          To string
        </label>
        <select
          id="audio-string-max"
          value={String(maxVal)}
          onChange={(e) => updateRange(minVal, Number(e.target.value))}
          className="rounded-md border border-border bg-elevated px-2.5 py-1.5 font-mono text-xs text-text-primary hover:border-text-muted"
        >
          {strings.map((s) => (
            <option key={s.number} value={String(s.number)}>
              S{s.number} ({s.label})
            </option>
          ))}
        </select>
      </div>

      {isFiltered ? (
        <button
          type="button"
          onClick={() => onChange(null)}
          className="rounded-md border border-border bg-elevated px-2.5 py-1.5 text-xs font-medium text-text-secondary transition-colors hover:border-text-muted hover:text-text-primary"
        >
          All strings
        </button>
      ) : null}
    </div>
  );
}
