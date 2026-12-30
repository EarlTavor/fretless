import { Card } from "@shared/ui/Card";
import { SegmentedControl } from "@shared/ui/SegmentedControl";
import type { AppSettingsDTO } from "@stores/useSettingsStore";

interface AppearanceSectionProps {
  value: AppSettingsDTO["appearance"];
  onChange: (next: AppSettingsDTO["appearance"]) => void;
}

const UI_SCALE_OPTIONS = [
  { value: 0.9, label: "90%" },
  { value: 1, label: "100%" },
  { value: 1.1, label: "110%" },
  { value: 1.25, label: "125%" },
] as const;

export function AppearanceSection({ value, onChange }: AppearanceSectionProps) {
  return (
    <Card title="Appearance">
      <div className="space-y-5">
        <div className="flex items-center justify-between gap-4 border-b border-border pb-4">
          <div className="space-y-1">
            <p className="text-sm font-medium text-text-primary">Color mode</p>
            <p className="text-xs text-text-muted">
              Fretless uses a focused dark instrument palette exclusively.
            </p>
          </div>
          <span className="inline-flex shrink-0 items-center gap-2 rounded-full border border-brand-plum bg-elevated px-3 py-1 text-xs font-medium text-text-primary">
            <span
              aria-hidden="true"
              className="h-2 w-2 rounded-full bg-brand-orange"
            />
            Dark mode only
          </span>
        </div>

        <SegmentedControl
          label="UI scale"
          options={UI_SCALE_OPTIONS}
          value={value.uiScale}
          onChange={(uiScale) => onChange({ ...value, uiScale })}
          monospace
          description="Applies on save and scales interface typography and spacing proportionally."
        />
      </div>
    </Card>
  );
}
