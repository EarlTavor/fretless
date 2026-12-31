import type { PitchDetectedEventDTO } from "../api/audioApi";

interface DetectedPitchCardProps {
  pitch: PitchDetectedEventDTO | null;
  listening: boolean;
}

function stabilityLabel(score: number): string {
  if (score >= 0.75) return "Stable";
  if (score >= 0.45) return "Settling";
  return "Weak";
}

function formatCents(cents: number): string {
  const sign = cents > 0 ? "+" : "";
  return `${sign}${cents.toFixed(1)} ¢`;
}

export function DetectedPitchCard({
  pitch,
  listening,
}: DetectedPitchCardProps) {
  const active = pitch !== null && pitch.active;

  const scaleBadge = (() => {
    if (!active) return null;
    if (!pitch.scaleActive) {
      return {
        label: "Chromatic",
        cls: "border-brand-burnt bg-elevated text-text-primary",
      };
    }
    if (pitch.isRoot) {
      return {
        label: `Root${pitch.degree ? ` (${pitch.degree})` : ""}`,
        cls: "border-brand-orange bg-brand-orange text-bg",
      };
    }
    if (pitch.inSelectedScale) {
      return {
        label: `In Scale${pitch.degree ? ` (${pitch.degree})` : ""}`,
        cls: "border-brand-teal bg-brand-teal text-text-primary",
      };
    }
    return {
      label: "Outside Scale",
      cls: "border-brand-crimson bg-brand-crimson/25 text-text-primary",
    };
  })();

  return (
    <div className="flex min-h-[5.5rem] flex-wrap items-center justify-between gap-4 rounded-lg border border-border bg-surface px-5 py-3">
      {/* Primary note & tuning readout */}
      <div className="flex items-center gap-4">
        <div
          data-testid="detected-note-label"
          className="flex h-14 w-16 shrink-0 items-center justify-center rounded-md border border-border bg-elevated font-mono text-2xl font-bold text-text-primary"
        >
          {active ? `${pitch.noteName}${pitch.octave}` : "—"}
        </div>

        <div className="min-w-[11rem] space-y-1">
          <div className="flex items-center gap-2">
            <span className="font-mono text-sm font-medium text-text-primary">
              {active ? `${pitch.frequencyHz.toFixed(1)} Hz` : "--.- Hz"}
            </span>
            <span className="font-mono text-xs text-text-secondary">
              {active ? formatCents(pitch.cents) : "-- ¢"}
            </span>
          </div>
          {active && scaleBadge ? (
            <span
              className={`inline-block rounded-full border px-2 py-0.5 text-xs font-semibold ${scaleBadge.cls}`}
            >
              {scaleBadge.label}
            </span>
          ) : (
            <span className="text-xs text-text-muted">
              {listening
                ? "Play a clean single note..."
                : "Click Start Detection to begin tracking."}
            </span>
          )}
        </div>
      </div>

      {/* Confidence & Stability indicators */}
      <div className="flex min-w-[13rem] flex-col gap-2">
        <div className="flex items-center gap-2">
          <span className="w-20 text-xs text-text-secondary">Confidence</span>
          <div className="h-2 w-24 overflow-hidden rounded-full bg-elevated">
            <div
              className="h-full bg-brand-teal transition-all duration-75"
              style={{ width: active ? `${Math.round(pitch.confidence * 100)}%` : "0%" }}
            />
          </div>
          <span className="w-9 text-right font-mono text-xs text-text-secondary">
            {active ? `${Math.round(pitch.confidence * 100)}%` : "--"}
          </span>
        </div>

        <div className="flex items-center gap-2">
          <span className="w-20 text-xs text-text-secondary">Stability</span>
          <div className="h-2 w-24 overflow-hidden rounded-full bg-elevated">
            <div
              className="h-full bg-brand-orange transition-all duration-75"
              style={{ width: active ? `${Math.round(pitch.stability * 100)}%` : "0%" }}
            />
          </div>
          <span className="w-14 text-right text-xs text-text-secondary">
            {active ? stabilityLabel(pitch.stability) : "--"}
          </span>
        </div>
      </div>

      {/* All plausible physical fretboard locations */}
      <div className="flex min-w-[14rem] flex-col gap-1">
        <span className="text-xs font-medium text-text-secondary">
          Possible locations
        </span>
        <div className="flex min-h-[1.75rem] flex-wrap items-center gap-1.5">
          {active && (pitch.candidateLocations ?? []).length > 0 ? (
            (pitch.candidateLocations ?? []).map((loc) => (
              <span
                key={`${loc.stringNumber}-${loc.fret}`}
                className="rounded border border-border bg-elevated px-2 py-0.5 font-mono text-xs text-text-primary"
              >
                {`S${loc.stringNumber} F${loc.fret}`}
              </span>
            ))
          ) : (
            <span className="text-xs text-text-muted">None</span>
          )}
        </div>
      </div>
    </div>
  );
}
