import {
  KeySelector,
  type RootKeyOption,
  type ScaleOption,
  ScaleSelector,
} from "@features/scale-explorer";
import { ToggleField } from "@shared/ui/ToggleField";

interface ScaleContextBarProps {
  scaleActive: boolean;
  scales: readonly ScaleOption[];
  rootKeys: readonly RootKeyOption[];
  scaleId: string;
  rootKey: string;
  onToggleScale: (enabled: boolean) => void;
  onScaleChange: (scaleId: string) => void;
  onRootKeyChange: (rootKey: string) => void;
}

export function ScaleContextBar({
  scaleActive,
  scales,
  rootKeys,
  scaleId,
  rootKey,
  onToggleScale,
  onScaleChange,
  onRootKeyChange,
}: ScaleContextBarProps) {
  return (
    <div className="flex flex-wrap items-end gap-4 rounded-lg border border-border bg-surface px-4 py-2.5">
      <div className="min-w-[14rem]">
        <ToggleField
          id="audio-compare-scale"
          label="Compare with Scale"
          checked={scaleActive}
          onChange={onToggleScale}
          description="Highlight root, in-scale, or outside-scale notes."
        />
      </div>

      {scaleActive ? (
        <div className="flex flex-wrap items-end gap-3">
          <ScaleSelector
            scales={scales}
            value={scaleId}
            disabled={scales.length === 0}
            onChange={onScaleChange}
          />
          <KeySelector
            rootKeys={rootKeys}
            value={rootKey}
            disabled={rootKeys.length === 0}
            onChange={onRootKeyChange}
          />
        </div>
      ) : null}
    </div>
  );
}
