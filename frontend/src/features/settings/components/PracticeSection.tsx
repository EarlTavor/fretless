import { Card } from "@shared/ui/Card";
import { SegmentedControl } from "@shared/ui/SegmentedControl";
import { ToggleField } from "@shared/ui/ToggleField";
import type { AppSettingsDTO } from "@stores/useSettingsStore";

interface PracticeSectionProps {
  value: AppSettingsDTO["practice"];
  onChange: (next: AppSettingsDTO["practice"]) => void;
}

const DIFFICULTY_OPTIONS = [
  { value: "beginner", label: "Beginner" },
  { value: "intermediate", label: "Intermediate" },
  { value: "advanced", label: "Advanced" },
] as const;

export function PracticeSection({ value, onChange }: PracticeSectionProps) {
  const countInvalid =
    !Number.isInteger(value.defaultQuestionCount) ||
    value.defaultQuestionCount < 5 ||
    value.defaultQuestionCount > 50;

  return (
    <Card title="Practice">
      <div className="space-y-5">
        <SegmentedControl
          label="Default difficulty"
          options={DIFFICULTY_OPTIONS}
          value={value.defaultDifficulty}
          onChange={(defaultDifficulty) =>
            onChange({ ...value, defaultDifficulty })
          }
          description="Sets initial fret range and prompt complexity for new trainer sessions."
        />

        <ToggleField
          id="settings-strict-spelling"
          label="Strict spelling"
          checked={value.strictSpelling}
          onChange={(strictSpelling) =>
            onChange({ ...value, strictSpelling })
          }
          description="Require exact enharmonic spelling (for example, Bb instead of A# in F Major)."
        />

        <div className="flex max-w-xs flex-col gap-1.5">
          <label
            htmlFor="settings-question-count"
            className="text-sm font-medium text-text-primary"
          >
            Default question count
          </label>
          <input
            id="settings-question-count"
            type="number"
            min={5}
            max={50}
            step={1}
            value={
              Number.isNaN(value.defaultQuestionCount)
                ? ""
                : value.defaultQuestionCount
            }
            aria-invalid={countInvalid || undefined}
            onChange={(event) =>
              onChange({
                ...value,
                defaultQuestionCount: Number.parseInt(event.target.value, 10),
              })
            }
            className={`w-full rounded-md border bg-elevated px-3 py-2 font-mono text-sm text-text-primary transition-colors hover:border-text-muted ${
              countInvalid ? "border-brand-crimson" : "border-border"
            }`}
          />
          <p className="text-xs text-text-muted">
            Questions per session between 5 and 50 (default 10).
          </p>
          {countInvalid ? (
            <p role="alert" className="text-xs text-brand-orange">
              Enter a whole number between 5 and 50.
            </p>
          ) : null}
        </div>
      </div>
    </Card>
  );
}
