export interface RootKeyOption {
  value: string;
  label: string;
}

interface KeySelectorProps {
  rootKeys: readonly RootKeyOption[];
  value: string;
  disabled?: boolean;
  onChange: (rootKey: string) => void;
}

export function KeySelector({
  rootKeys,
  value,
  disabled = false,
  onChange,
}: KeySelectorProps) {
  return (
    <div className="flex min-w-[6.5rem] flex-col gap-1">
      <label
        htmlFor="root-key-selector"
        className="text-xs font-medium text-text-secondary"
      >
        Root Key
      </label>
      <select
        id="root-key-selector"
        value={value}
        disabled={disabled}
        onChange={(e) => onChange(e.target.value)}
        className="rounded-md border border-border bg-elevated px-3 py-1.5 text-sm font-medium text-text-primary transition-colors hover:border-text-muted disabled:cursor-not-allowed disabled:opacity-50"
      >
        {rootKeys.map((key) => (
          <option key={key.value} value={key.value}>
            {key.label}
          </option>
        ))}
      </select>
    </div>
  );
}
