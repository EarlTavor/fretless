import { KeySelector, ScaleSelector } from "@features/scale-explorer";
import { Card } from "@shared/ui/Card";
import { SegmentedControl, type SegmentedOption } from "@shared/ui/SegmentedControl";
import { ToggleField } from "@shared/ui/ToggleField";
import type {
  DifficultyLevel,
  ExerciseCategory,
  FretboardExerciseConfig,
  RootKeyDTO,
  ScaleSummaryDTO,
} from "../api/fretboardTrainerApi";

interface ExerciseConfigPanelProps {
  config: FretboardExerciseConfig;
  fretCount: number;
  scales: readonly ScaleSummaryDTO[];
  rootKeys: readonly RootKeyDTO[];
  starting: boolean;
  onUpdate: (patch: Partial<FretboardExerciseConfig>) => void;
  onDifficultyChange: (level: DifficultyLevel) => void;
  onStart: () => void;
}

const CATEGORY_OPTIONS: readonly SegmentedOption<ExerciseCategory>[] = [
  { value: "note_id", label: "Note ID" },
  { value: "find_note", label: "Find the Note" },
  { value: "scale_id", label: "Scale ID" },
  { value: "degree_id", label: "Scale Degree ID" },
];

const DIFFICULTY_OPTIONS: readonly SegmentedOption<DifficultyLevel>[] = [
  { value: "beginner", label: "Beginner" },
  { value: "intermediate", label: "Intermediate" },
  { value: "advanced", label: "Advanced" },
];

export function ExerciseConfigPanel({
  config,
  fretCount,
  scales,
  rootKeys,
  starting,
  onUpdate,
  onDifficultyChange,
  onStart,
}: ExerciseConfigPanelProps) {
  const needsScale =
    config.category === "scale_id" || config.category === "degree_id";

  return (
    <Card title="Configure Fretboard Exercise">
      <div className="flex flex-col gap-5">
        <SegmentedControl<ExerciseCategory>
          label="Exercise Category"
          options={CATEGORY_OPTIONS}
          value={config.category}
          onChange={(category) => onUpdate({ category })}
        />

        <div className="flex flex-wrap items-end gap-4">
          <SegmentedControl<DifficultyLevel>
            label="Difficulty"
            options={DIFFICULTY_OPTIONS}
            value={config.difficulty}
            onChange={onDifficultyChange}
          />

          <div className="flex flex-col gap-1">
            <label
              htmlFor="trainer-question-count"
              className="text-xs font-medium text-text-secondary"
            >
              Questions (5–50)
            </label>
            <input
              id="trainer-question-count"
              type="number"
              min={5}
              max={50}
              value={config.questionCount}
              onChange={(e) => {
                const parsed = Number(e.target.value);
                if (Number.isFinite(parsed)) {
                  onUpdate({
                    questionCount: Math.max(5, Math.min(50, Math.round(parsed))),
                  });
                }
              }}
              className="w-24 rounded-md border border-border bg-elevated px-3 py-1.5 font-mono text-sm text-text-primary"
            />
          </div>
        </div>

        {needsScale ? (
          <div className="flex flex-wrap items-end gap-4">
            <ScaleSelector
              scales={scales}
              value={config.scaleId}
              disabled={scales.length === 0}
              onChange={(scaleId) => onUpdate({ scaleId })}
            />
            <KeySelector
              rootKeys={rootKeys}
              value={config.rootKey}
              disabled={rootKeys.length === 0}
              onChange={(rootKey) => onUpdate({ rootKey })}
            />
          </div>
        ) : null}

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <div className="flex flex-col gap-1">
            <label
              htmlFor="trainer-string-min"
              className="text-xs font-medium text-text-secondary"
            >
              Min String (1=high)
            </label>
            <input
              id="trainer-string-min"
              type="number"
              min={1}
              max={config.stringRange.max}
              value={config.stringRange.min}
              onChange={(e) => {
                const v = Math.max(
                  1,
                  Math.min(config.stringRange.max, Number(e.target.value) || 1)
                );
                onUpdate({ stringRange: { ...config.stringRange, min: v } });
              }}
              className="rounded-md border border-border bg-elevated px-3 py-1.5 font-mono text-sm text-text-primary"
            />
          </div>

          <div className="flex flex-col gap-1">
            <label
              htmlFor="trainer-string-max"
              className="text-xs font-medium text-text-secondary"
            >
              Max String (6=low)
            </label>
            <input
              id="trainer-string-max"
              type="number"
              min={config.stringRange.min}
              max={6}
              value={config.stringRange.max}
              onChange={(e) => {
                const v = Math.max(
                  config.stringRange.min,
                  Math.min(6, Number(e.target.value) || 6)
                );
                onUpdate({ stringRange: { ...config.stringRange, max: v } });
              }}
              className="rounded-md border border-border bg-elevated px-3 py-1.5 font-mono text-sm text-text-primary"
            />
          </div>

          <div className="flex flex-col gap-1">
            <label
              htmlFor="trainer-fret-min"
              className="text-xs font-medium text-text-secondary"
            >
              Min Fret
            </label>
            <input
              id="trainer-fret-min"
              type="number"
              min={0}
              max={config.fretRange.max}
              value={config.fretRange.min}
              onChange={(e) => {
                const v = Math.max(
                  0,
                  Math.min(config.fretRange.max, Number(e.target.value) || 0)
                );
                onUpdate({ fretRange: { ...config.fretRange, min: v } });
              }}
              className="rounded-md border border-border bg-elevated px-3 py-1.5 font-mono text-sm text-text-primary"
            />
          </div>

          <div className="flex flex-col gap-1">
            <label
              htmlFor="trainer-fret-max"
              className="text-xs font-medium text-text-secondary"
            >
              Max Fret
            </label>
            <input
              id="trainer-fret-max"
              type="number"
              min={config.fretRange.min}
              max={fretCount}
              value={config.fretRange.max}
              onChange={(e) => {
                const v = Math.max(
                  config.fretRange.min,
                  Math.min(fretCount, Number(e.target.value) || fretCount)
                );
                onUpdate({ fretRange: { ...config.fretRange, max: v } });
              }}
              className="rounded-md border border-border bg-elevated px-3 py-1.5 font-mono text-sm text-text-primary"
            />
          </div>
        </div>

        {config.category === "note_id" ? (
          <ToggleField
            id="trainer-strict-spelling"
            label="Strict Enharmonic Spelling"
            description="Require exact sharp/flat spelling instead of pitch-class equivalence."
            checked={config.strictSpelling}
            onChange={(strictSpelling) => onUpdate({ strictSpelling })}
          />
        ) : null}

        <div className="flex justify-end">
          <button
            type="button"
            disabled={starting}
            onClick={onStart}
            className="rounded-md border border-brand-orange bg-brand-teal px-5 py-2 text-sm font-semibold text-text-primary transition-colors hover:bg-brand-teal/85 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {starting ? "Starting..." : "Start Exercise"}
          </button>
        </div>
      </div>
    </Card>
  );
}
