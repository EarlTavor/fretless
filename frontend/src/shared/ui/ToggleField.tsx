interface ToggleFieldProps {
  id: string;
  label: string;
  checked: boolean;
  onChange: (checked: boolean) => void;
  description?: string;
  disabled?: boolean;
}

export function ToggleField({
  id,
  label,
  checked,
  onChange,
  description,
  disabled = false,
}: ToggleFieldProps) {
  const descriptionId = description ? `${id}-description` : undefined;

  return (
    <div className="flex items-start justify-between gap-4">
      <div className="space-y-1">
        <label
          htmlFor={id}
          className={`text-sm font-medium ${
            disabled ? "text-text-muted" : "text-text-primary"
          }`}
        >
          {label}
        </label>
        {description ? (
          <p id={descriptionId} className="text-xs text-text-muted">
            {description}
          </p>
        ) : null}
      </div>
      <button
        id={id}
        type="button"
        role="switch"
        aria-checked={checked}
        aria-describedby={descriptionId}
        disabled={disabled}
        onClick={() => onChange(!checked)}
        className={`inline-flex shrink-0 items-center gap-2 rounded-full border px-3 py-1 text-xs font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-50 ${
          checked
            ? "border-brand-orange bg-brand-teal text-text-primary"
            : "border-border bg-elevated text-text-secondary hover:text-text-primary"
        }`}
      >
        <span
          aria-hidden="true"
          className={`h-2 w-2 rounded-full ${
            checked ? "bg-brand-orange" : "bg-text-muted"
          }`}
        />
        {checked ? "On" : "Off"}
      </button>
    </div>
  );
}
