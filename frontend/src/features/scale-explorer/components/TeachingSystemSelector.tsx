export interface TeachingSystemOption {
  id: string;
  name: string;
  description: string;
  compatibleWithActiveTuning: boolean;
  incompatibilityReason: string;
}

interface TeachingSystemSelectorProps {
  systems: readonly TeachingSystemOption[];
  value: string;
  tuningName: string;
  disabled?: boolean;
  onChange: (systemId: string) => void;
}

export function TeachingSystemSelector({
  systems,
  value,
  tuningName,
  disabled = false,
  onChange,
}: TeachingSystemSelectorProps) {
  const hasCompatible = systems.some((s) => s.compatibleWithActiveTuning);

  return (
    <div className="flex min-w-[14rem] flex-col gap-1">
      <div className="flex items-center justify-between gap-2">
        <label
          htmlFor="teaching-system-selector"
          className="text-xs font-medium text-text-secondary"
        >
          Teaching System
        </label>
        {tuningName ? (
          <span className="text-[11px] text-text-muted">{tuningName}</span>
        ) : null}
      </div>
      <select
        id="teaching-system-selector"
        value={value}
        disabled={disabled || !hasCompatible}
        onChange={(e) => onChange(e.target.value)}
        className="rounded-md border border-border bg-elevated px-3 py-1.5 text-sm font-medium text-text-primary transition-colors hover:border-text-muted disabled:cursor-not-allowed disabled:opacity-50"
      >
        {!hasCompatible ? (
          <option value="">None compatible</option>
        ) : null}
        {systems.map((sys) => (
          <option
            key={sys.id}
            value={sys.id}
            disabled={!sys.compatibleWithActiveTuning}
            title={
              !sys.compatibleWithActiveTuning
                ? sys.incompatibilityReason
                : sys.description
            }
          >
            {sys.compatibleWithActiveTuning
              ? sys.name
              : `${sys.name} (incompatible)`}
          </option>
        ))}
      </select>
    </div>
  );
}
