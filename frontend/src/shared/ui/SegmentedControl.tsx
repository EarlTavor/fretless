export interface SegmentedOption<T extends string | number> {
  value: T;
  label: string;
  disabled?: boolean;
  title?: string;
}

interface SegmentedControlProps<T extends string | number> {
  label: string;
  options: readonly SegmentedOption<T>[];
  value: T;
  onChange: (value: T) => void;
  description?: string;
  disabled?: boolean;
  monospace?: boolean;
}

export function SegmentedControl<T extends string | number>({
  label,
  options,
  value,
  onChange,
  description,
  disabled = false,
  monospace = false,
}: SegmentedControlProps<T>) {
  return (
    <div className="flex flex-col gap-1.5">
      <span
        className={`text-sm font-medium ${
          disabled ? "text-text-muted" : "text-text-primary"
        }`}
      >
        {label}
      </span>
      <div
        role="radiogroup"
        aria-label={label}
        className="inline-flex flex-wrap gap-1 rounded-md border border-border bg-bg p-1"
      >
        {options.map((opt) => {
          const isSelected = opt.value === value;
          return (
            <button
              key={String(opt.value)}
              type="button"
              role="radio"
              aria-checked={isSelected}
              disabled={disabled || opt.disabled}
              title={opt.title}
              onClick={() => onChange(opt.value)}
              className={`rounded px-3 py-1.5 text-sm font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-50 ${
                monospace ? "font-mono" : ""
              } ${
                isSelected
                  ? "border border-brand-orange bg-brand-teal text-text-primary"
                  : "border border-transparent text-text-secondary hover:bg-elevated hover:text-text-primary"
              }`}
            >
              {opt.label}
            </button>
          );
        })}
      </div>
      {description ? (
        <p className="text-xs text-text-muted">{description}</p>
      ) : null}
    </div>
  );
}
