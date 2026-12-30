export interface ScaleOption {
  id: string;
  name: string;
  category: string;
}

interface ScaleSelectorProps {
  scales: readonly ScaleOption[];
  value: string;
  disabled?: boolean;
  onChange: (scaleId: string) => void;
}

const CATEGORY_GROUPS: readonly { key: string; label: string }[] = [
  { key: "pentatonic", label: "Pentatonic" },
  { key: "major_minor", label: "Major & Minor" },
  { key: "blues", label: "Blues" },
];

export function ScaleSelector({
  scales,
  value,
  disabled = false,
  onChange,
}: ScaleSelectorProps) {
  const knownKeys = new Set(CATEGORY_GROUPS.map((g) => g.key));
  const uncategorized = scales.filter((s) => !knownKeys.has(s.category));

  return (
    <div className="flex min-w-[12rem] flex-col gap-1">
      <label
        htmlFor="scale-selector"
        className="text-xs font-medium text-text-secondary"
      >
        Scale
      </label>
      <select
        id="scale-selector"
        value={value}
        disabled={disabled}
        onChange={(e) => onChange(e.target.value)}
        className="rounded-md border border-border bg-elevated px-3 py-1.5 text-sm font-medium text-text-primary transition-colors hover:border-text-muted disabled:cursor-not-allowed disabled:opacity-50"
      >
        {CATEGORY_GROUPS.map((group) => {
          const items = scales.filter((s) => s.category === group.key);
          if (items.length === 0) {
            return null;
          }
          return (
            <optgroup key={group.key} label={group.label}>
              {items.map((scale) => (
                <option key={scale.id} value={scale.id}>
                  {scale.name}
                </option>
              ))}
            </optgroup>
          );
        })}
        {uncategorized.length > 0 ? (
          <optgroup label="Other">
            {uncategorized.map((scale) => (
              <option key={scale.id} value={scale.id}>
                {scale.name}
              </option>
            ))}
          </optgroup>
        ) : null}
      </select>
    </div>
  );
}
