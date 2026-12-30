import { Card } from "@shared/ui/Card";
import { SegmentedControl } from "@shared/ui/SegmentedControl";
import { SelectField } from "@shared/ui/SelectField";
import type { AppSettingsDTO, TuningSummaryDTO } from "@stores/useSettingsStore";

interface FretboardSectionProps {
  value: AppSettingsDTO["fretboard"];
  tunings: TuningSummaryDTO[];
  onChange: (next: AppSettingsDTO["fretboard"]) => void;
}

const LABEL_MODE_OPTIONS = [
  { value: "note", label: "Notes" },
  { value: "degree", label: "Degrees" },
  { value: "hidden", label: "Hidden" },
] as const;

const VIEW_MODE_OPTIONS = [
  { value: "full", label: "Full Fretboard" },
  { value: "position", label: "Position" },
] as const;

const ACCIDENTAL_OPTIONS = [
  { value: "auto", label: "Auto" },
  { value: "sharp", label: "Sharps (#)" },
  { value: "flat", label: "Flats (b)" },
] as const;

export function FretboardSection({
  value,
  tunings,
  onChange,
}: FretboardSectionProps) {
  const tuningOptions = tunings.map((t) => ({
    value: t.id,
    label:
      t.labels && t.labels.length > 0
        ? `${t.name} (${t.labels.join(" ")})`
        : t.name,
  }));

  const fretOutOfRange =
    !Number.isInteger(value.fretCount) ||
    value.fretCount < 12 ||
    value.fretCount > 24;

  return (
    <Card title="Fretboard">
      <div className="space-y-5">
        <div className="grid grid-cols-1 gap-5 md:grid-cols-2">
          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="settings-fret-count"
              className="text-sm font-medium text-text-primary"
            >
              Number of frets
            </label>
            <input
              id="settings-fret-count"
              type="number"
              min={12}
              max={24}
              step={1}
              value={Number.isNaN(value.fretCount) ? "" : value.fretCount}
              aria-invalid={fretOutOfRange || undefined}
              onChange={(event) =>
                onChange({
                  ...value,
                  fretCount: Number.parseInt(event.target.value, 10),
                })
              }
              className={`w-full rounded-md border bg-elevated px-3 py-2 font-mono text-sm text-text-primary transition-colors hover:border-text-muted ${
                fretOutOfRange ? "border-brand-crimson" : "border-border"
              }`}
            />
            <p className="text-xs text-text-muted">
              Supported range: 12 to 24 frets (default 22).
            </p>
            {fretOutOfRange ? (
              <p role="alert" className="text-xs text-brand-orange">
                Enter a whole number between 12 and 24.
              </p>
            ) : null}
          </div>

          <SelectField
            id="settings-tuning"
            label="Guitar tuning"
            value={value.tuningId}
            options={tuningOptions}
            onChange={(tuningId) => onChange({ ...value, tuningId })}
            description="Applied as the default neck configuration across modules."
          />
        </div>

        <SegmentedControl
          label="Default label mode"
          options={LABEL_MODE_OPTIONS}
          value={value.defaultLabelMode}
          onChange={(defaultLabelMode) =>
            onChange({ ...value, defaultLabelMode })
          }
        />

        <div className="grid grid-cols-1 gap-5 md:grid-cols-2">
          <SegmentedControl
            label="Default view mode"
            options={VIEW_MODE_OPTIONS}
            value={value.defaultViewMode}
            onChange={(defaultViewMode) =>
              onChange({ ...value, defaultViewMode })
            }
          />
          <SegmentedControl
            label="Preferred accidental"
            options={ACCIDENTAL_OPTIONS}
            value={value.preferredAccidental}
            onChange={(preferredAccidental) =>
              onChange({ ...value, preferredAccidental })
            }
          />
        </div>
      </div>
    </Card>
  );
}
