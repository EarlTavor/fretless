import { SegmentedControl, type SegmentedOption } from "@shared/ui/SegmentedControl";
import type { MemorizationStage } from "../api/patternTrainerApi";

interface MemorizationStageBarProps {
  stage: MemorizationStage;
  disabled?: boolean;
  onChange: (stage: MemorizationStage) => void;
}

const STAGE_OPTIONS: readonly SegmentedOption<MemorizationStage>[] = [
  { value: 1, label: "1 Notes", title: "Full pattern with note names" },
  { value: 2, label: "2 Degrees", title: "Scale degrees only" },
  { value: 3, label: "3 Hidden", title: "Pattern dots with labels hidden" },
  { value: 4, label: "4 Roots Only", title: "Root anchors only" },
  { value: 5, label: "5 Recall Drill", title: "Graded note recall scoped to this position" },
];

export function MemorizationStageBar({
  stage,
  disabled = false,
  onChange,
}: MemorizationStageBarProps) {
  return (
    <div className="rounded-lg border border-border bg-surface px-4 py-3">
      <SegmentedControl<MemorizationStage>
        label="Memorization Stage"
        options={STAGE_OPTIONS}
        value={stage}
        disabled={disabled}
        onChange={onChange}
      />
    </div>
  );
}
