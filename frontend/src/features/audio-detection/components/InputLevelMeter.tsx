import type { AudioLevelEventDTO } from "../api/audioApi";

interface InputLevelMeterProps {
  level: AudioLevelEventDTO;
  thresholdDB: number;
  active: boolean;
}

const MIN_DB = -80;
const MAX_DB = 0;

function dbToPercent(db: number): number {
  const clamped = Math.min(MAX_DB, Math.max(MIN_DB, db));
  return ((clamped - MIN_DB) / (MAX_DB - MIN_DB)) * 100;
}

export function InputLevelMeter({
  level,
  thresholdDB,
  active,
}: InputLevelMeterProps) {
  const fillPct = active ? dbToPercent(level.db) : 0;
  const thresholdPct = dbToPercent(thresholdDB);
  const aboveGate = active && level.db >= thresholdDB;

  return (
    <div className="flex flex-col gap-1.5 rounded-lg border border-border bg-surface px-4 py-2.5">
      <div className="flex items-center justify-between gap-2">
        <span className="text-xs font-medium text-text-secondary">
          Input level
        </span>
        <div className="flex items-center gap-2">
          {active && level.clipped ? (
            <span
              data-testid="clipping-badge"
              className="rounded border border-brand-crimson bg-brand-crimson/25 px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-text-primary"
            >
              Clipped
            </span>
          ) : null}
          <span className="min-w-[4.5rem] text-right font-mono text-xs text-text-primary">
            {active ? `${level.db.toFixed(1)} dBFS` : "-- dBFS"}
          </span>
        </div>
      </div>

      <div
        role="meter"
        aria-label="Input audio level"
        aria-valuemin={MIN_DB}
        aria-valuemax={MAX_DB}
        aria-valuenow={active ? Math.max(MIN_DB, Math.round(level.db)) : MIN_DB}
        className="relative h-2.5 w-full overflow-hidden rounded-full bg-elevated"
      >
        <div
          className={`h-full transition-all duration-75 ${
            level.clipped
              ? "bg-brand-crimson"
              : aboveGate
                ? "bg-brand-orange"
                : "bg-brand-teal"
          }`}
          style={{ width: `${fillPct}%` }}
        />
        <span
          data-testid="threshold-marker"
          title={`Gate threshold: ${thresholdDB.toFixed(1)} dBFS`}
          className="absolute top-0 h-full w-0.5 bg-text-primary"
          style={{ left: `${thresholdPct}%` }}
        />
      </div>

      <div className="flex justify-between font-mono text-[10px] text-text-muted">
        <span>-80 dB</span>
        <span>Gate {thresholdDB.toFixed(1)} dB</span>
        <span>0 dB</span>
      </div>
    </div>
  );
}
