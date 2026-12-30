import { Card } from "@shared/ui/Card";
import { SegmentedControl } from "@shared/ui/SegmentedControl";
import { SelectField } from "@shared/ui/SelectField";
import type { AppSettingsDTO } from "@stores/useSettingsStore";

interface AudioSectionProps {
  value: AppSettingsDTO["audio"];
  onChange: (next: AppSettingsDTO["audio"]) => void;
}

const CHANNEL_MODE_OPTIONS = [
  { value: "auto", label: "Auto" },
  { value: "left", label: "Left (Ch 1)" },
  { value: "right", label: "Right (Ch 2)" },
  { value: "mono_mix", label: "Mono Mix" },
] as const;

const PLACEHOLDER_DEVICE_OPTIONS = [
  { value: "", label: "System default (live capture arrives in Phase 5)" },
] as const;

export function AudioSection({ value, onChange }: AudioSectionProps) {
  const thresholdInvalid =
    Number.isNaN(value.detectionThreshold) ||
    value.detectionThreshold < -80 ||
    value.detectionThreshold > -5;

  const refInvalid =
    Number.isNaN(value.referenceA4Hz) ||
    value.referenceA4Hz < 415 ||
    value.referenceA4Hz > 466;

  return (
    <Card title="Audio">
      <div className="space-y-5">
        <div className="rounded-md border border-border bg-bg p-3 text-xs text-text-secondary">
          Live microphone and guitar interface capture arrives in Phase 5 (Audio
          Detection). Detection preferences below are saved locally now and will
          be used automatically once capture is enabled.
        </div>

        <div className="grid grid-cols-1 gap-5 md:grid-cols-2">
          <SelectField
            id="settings-input-device"
            label="Input device"
            value={value.inputDeviceId}
            options={PLACEHOLDER_DEVICE_OPTIONS}
            onChange={(inputDeviceId) => onChange({ ...value, inputDeviceId })}
            disabled
            description="Hardware device enumeration is disabled until Phase 5."
          />

          <div className="flex flex-col gap-1.5">
            <span className="text-sm font-medium text-text-muted">
              Input level
            </span>
            <div
              aria-disabled="true"
              className="flex h-10 items-center gap-3 rounded-md border border-border bg-bg px-3"
            >
              <div className="h-2 flex-1 overflow-hidden rounded-full bg-elevated">
                <div className="h-full w-0 bg-brand-teal" />
              </div>
              <span className="font-mono text-xs text-text-muted">
                -- dBFS
              </span>
            </div>
            <p className="text-xs text-text-muted">
              Live input metering arrives in Phase 5.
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
