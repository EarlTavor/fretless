import { Card } from "@shared/ui/Card";
import { SegmentedControl } from "@shared/ui/SegmentedControl";
import { SelectField } from "@shared/ui/SelectField";
import type { AppSettingsDTO } from "@stores/useSettingsStore";
import { useSettingsAudio } from "../hooks/useSettingsAudio";

interface AudioSectionProps {
  value: AppSettingsDTO["audio"];
  savedDeviceId: string;
  onChange: (next: AppSettingsDTO["audio"]) => void;
}

const CHANNEL_MODE_OPTIONS = [
  { value: "auto", label: "Auto" },
  { value: "left", label: "Left (Ch 1)" },
  { value: "right", label: "Right (Ch 2)" },
  { value: "mono_mix", label: "Mono Mix" },
] as const;

const MIN_DB = -80;
const MAX_DB = 0;

function dbToPercent(db: number): number {
  const clamped = Math.min(MAX_DB, Math.max(MIN_DB, db));
  return ((clamped - MIN_DB) / (MAX_DB - MIN_DB)) * 100;
}

export function AudioSection({
  value,
  savedDeviceId,
  onChange,
}: AudioSectionProps) {
  const audio = useSettingsAudio();

  const thresholdInvalid =
    Number.isNaN(value.detectionThreshold) ||
    value.detectionThreshold < -80 ||
    value.detectionThreshold > -5;

  const refInvalid =
    Number.isNaN(value.referenceA4Hz) ||
    value.referenceA4Hz < 415 ||
    value.referenceA4Hz > 466;

  const deviceOptions = [
    { value: "", label: "System default" },
    ...audio.devices.map((dev) => ({
      value: dev.id,
      label: `${dev.name}${dev.isDefault ? " (Default)" : ""}`,
    })),
  ];

  const handleDeviceChange = (inputDeviceId: string) => {
    const match = audio.devices.find((d) => d.id === inputDeviceId);
    const inputDeviceName = match?.name ?? "";
    onChange({ ...value, inputDeviceId, inputDeviceName });
    if (audio.isTesting) {
      void audio.startTest(inputDeviceId, inputDeviceName);
    }
  };

  const levelPct = audio.isTesting ? dbToPercent(audio.level.db) : 0;
  const thresholdPct = dbToPercent(
    thresholdInvalid ? -45 : value.detectionThreshold
  );
  const aboveGate =
    audio.isTesting &&
    !thresholdInvalid &&
    audio.level.db >= value.detectionThreshold;
  const testingUnsavedDevice =
    audio.isTesting && value.inputDeviceId !== savedDeviceId;

  return (
    <Card title="Audio">
      <div className="space-y-5">
        {audio.audioError ? (
          <div
            role="alert"
            className="rounded-md border border-brand-crimson bg-brand-crimson/15 px-3 py-2 text-xs text-text-primary"
          >
            {audio.audioError}
          </div>
        ) : null}

        <div className="grid grid-cols-1 gap-5 md:grid-cols-2">
          <div className="flex flex-col gap-2">
            <div className="flex items-end gap-2">
              <div className="min-w-0 flex-1">
                <SelectField
                  id="settings-input-device"
                  label="Input device"
                  value={value.inputDeviceId}
                  options={deviceOptions}
                  onChange={handleDeviceChange}
                  disabled={audio.busy}
                />
              </div>
              <button
                type="button"
                disabled={audio.busy}
                onClick={() => void audio.refreshDevices()}
                className="shrink-0 rounded-md border border-border bg-elevated px-3 py-2 text-sm font-medium text-text-secondary transition-colors hover:border-text-muted hover:text-text-primary disabled:cursor-not-allowed disabled:opacity-50"
              >
                Refresh
              </button>
            </div>
            {testingUnsavedDevice ? (
              <p className="text-xs text-brand-orange">
                Testing unsaved device selection. Click Save Changes to persist.
              </p>
            ) : null}
          </div>

          <div className="flex flex-col gap-1.5">
            <div className="flex items-center justify-between gap-2">
              <span className="text-sm font-medium text-text-primary">
                Input level
              </span>
              <div className="flex items-center gap-2">
                {audio.isTesting && audio.level.clipped ? (
                  <span
                    data-testid="settings-clipping-badge"
                    className="rounded border border-brand-crimson bg-brand-crimson/25 px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-text-primary"
                  >
                    Clipped
                  </span>
                ) : null}
                {audio.isTesting ? (
                  <button
                    type="button"
                    disabled={audio.busy}
                    onClick={() => void audio.stopTest()}
                    className="rounded-md border border-brand-crimson bg-brand-crimson/25 px-2.5 py-1 text-xs font-semibold text-text-primary transition-colors hover:bg-brand-crimson/40 disabled:cursor-not-allowed disabled:opacity-50"
                  >
                    Stop Test
                  </button>
                ) : (
                  <button
                    type="button"
                    disabled={audio.busy}
                    onClick={() =>
                      void audio.startTest(
                        value.inputDeviceId,
                        value.inputDeviceName
                      )
                    }
                    className="rounded-md border border-brand-orange bg-brand-teal px-2.5 py-1 text-xs font-semibold text-text-primary transition-colors hover:bg-brand-teal/85 disabled:cursor-not-allowed disabled:opacity-50"
                  >
                    Test Input
                  </button>
                )}
              </div>
            </div>
            <div
              role="meter"
              aria-label="Settings input audio level"
              aria-valuemin={MIN_DB}
              aria-valuemax={MAX_DB}
              aria-valuenow={
                audio.isTesting ? Math.max(MIN_DB, Math.round(audio.level.db)) : MIN_DB
              }
              className="flex h-10 items-center gap-3 rounded-md border border-border bg-bg px-3"
            >
              <div className="relative h-2.5 flex-1 overflow-hidden rounded-full bg-elevated">
                <div
                  className={`h-full transition-all duration-75 ${
                    audio.level.clipped
                      ? "bg-brand-crimson"
                      : aboveGate
                        ? "bg-brand-orange"
                        : "bg-brand-teal"
                  }`}
                  style={{ width: `${levelPct}%` }}
                />
                <span
                  data-testid="settings-threshold-marker"
                  className="absolute top-0 h-full w-0.5 bg-text-primary"
                  style={{ left: `${thresholdPct}%` }}
                />
              </div>
              <span className="min-w-[4.5rem] text-right font-mono text-xs text-text-primary">
                {audio.isTesting ? `${audio.level.db.toFixed(1)} dBFS` : "-- dBFS"}
              </span>
            </div>
            <p className="text-xs text-text-muted">
              Click Test Input to calibrate your noise gate threshold against live signal levels.
            </p>
          </div>
        </div>

        <SegmentedControl
          label="Channel mode"
          options={CHANNEL_MODE_OPTIONS}
          value={value.channelMode}
          onChange={(channelMode) => onChange({ ...value, channelMode })}
          description="Select Left (Ch 1) if your guitar interface routes your instrument to a single mono input."
        />

        <div className="grid grid-cols-1 gap-5 md:grid-cols-2">
          <div className="flex flex-col gap-1.5">
            <div className="flex items-baseline justify-between gap-2">
              <label
                htmlFor="settings-threshold"
                className="text-sm font-medium text-text-primary"
              >
                Detection threshold
              </label>
              <span className="font-mono text-xs text-brand-orange">
                {thresholdInvalid
                  ? "-- dBFS"
                  : `${value.detectionThreshold.toFixed(1)} dBFS`}
              </span>
            </div>
            <input
              id="settings-threshold"
              type="range"
              min={-80}
              max={-5}
              step={0.5}
              value={thresholdInvalid ? -45 : value.detectionThreshold}
              onChange={(event) =>
                onChange({
                  ...value,
                  detectionThreshold: Number.parseFloat(event.target.value),
                })
              }
              className="w-full accent-[#fb8b24]"
            />
            <p className="text-xs text-text-muted">
              Noise gate floor between -80.0 and -5.0 dBFS (default -45.0 dBFS).
            </p>
          </div>

          <div className="flex flex-col gap-1.5">
            <div className="flex items-baseline justify-between gap-2">
              <label
                htmlFor="settings-reference-a4"
                className="text-sm font-medium text-text-primary"
              >
                Reference A4 frequency
              </label>
              <span className="font-mono text-xs text-text-secondary">
                {refInvalid ? "-- Hz" : `${value.referenceA4Hz.toFixed(1)} Hz`}
              </span>
            </div>
            <input
              id="settings-reference-a4"
              type="number"
              min={415}
              max={466}
              step={0.1}
              value={Number.isNaN(value.referenceA4Hz) ? "" : value.referenceA4Hz}
              aria-invalid={refInvalid || undefined}
              onChange={(event) =>
                onChange({
                  ...value,
                  referenceA4Hz: Number.parseFloat(event.target.value),
                })
              }
              className={`w-full rounded-md border bg-elevated px-3 py-2 font-mono text-sm text-text-primary transition-colors hover:border-text-muted ${
                refInvalid ? "border-brand-crimson" : "border-border"
              }`}
            />
            <p className="text-xs text-text-muted">
              Concert pitch between 415.0 and 466.0 Hz (default 440.0 Hz).
            </p>
            {refInvalid ? (
              <p role="alert" className="text-xs text-brand-orange">
                Enter a frequency between 415.0 and 466.0 Hz.
              </p>
            ) : null}
          </div>
        </div>
      </div>
    </Card>
  );
}
