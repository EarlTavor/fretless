import type { AudioInputDeviceDTO, DetectionStatusDTO } from "../api/audioApi";

interface DeviceControlBarProps {
  devices: readonly AudioInputDeviceDTO[];
  selectedDeviceId: string;
  status: DetectionStatusDTO;
  busy: boolean;
  onDeviceChange: (deviceId: string) => void;
  onRefresh: () => void;
  onStart: () => void;
  onStop: () => void;
}

export function DeviceControlBar({
  devices,
  selectedDeviceId,
  status,
  busy,
  onDeviceChange,
  onRefresh,
  onStart,
  onStop,
}: DeviceControlBarProps) {
  const isListening = status.status === "listening";

  const statusPill = isListening
    ? {
        label: "Listening",
        cls: "border-brand-orange bg-brand-teal/40 text-text-primary",
        dot: "bg-brand-orange",
      }
    : status.status === "error"
      ? {
          label: "Error",
          cls: "border-brand-crimson bg-brand-crimson/20 text-text-primary",
          dot: "bg-brand-crimson",
        }
      : {
          label: "Idle",
          cls: "border-border bg-elevated text-text-secondary",
          dot: "bg-text-muted",
        };

  return (
    <div className="flex flex-col gap-2 rounded-lg border border-border bg-surface px-4 py-3">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div className="flex flex-wrap items-end gap-2.5">
          <div className="flex min-w-[14rem] flex-col gap-1">
            <label
              htmlFor="audio-input-device"
              className="text-xs font-medium text-text-secondary"
            >
              Input device
            </label>
            <select
              id="audio-input-device"
              value={selectedDeviceId}
              disabled={busy}
              onChange={(e) => onDeviceChange(e.target.value)}
              className="rounded-md border border-border bg-elevated px-3 py-1.5 text-sm text-text-primary transition-colors hover:border-text-muted disabled:cursor-not-allowed disabled:opacity-50"
            >
              <option value="">System default</option>
              {devices.map((d) => (
                <option key={d.id} value={d.id}>
                  {d.name}
                  {d.isDefault ? " (Default)" : ""}
                </option>
              ))}
            </select>
          </div>

          <button
            type="button"
            disabled={busy}
            onClick={onRefresh}
            className="rounded-md border border-border bg-elevated px-3 py-1.5 text-sm font-medium text-text-secondary transition-colors hover:border-text-muted hover:text-text-primary disabled:cursor-not-allowed disabled:opacity-50"
          >
            Refresh
          </button>

          {isListening ? (
            <button
              type="button"
              disabled={busy}
              onClick={onStop}
              className="rounded-md border border-brand-crimson bg-brand-crimson/25 px-4 py-1.5 text-sm font-semibold text-text-primary transition-colors hover:bg-brand-crimson/40 disabled:cursor-not-allowed disabled:opacity-50"
            >
              Stop Detection
            </button>
          ) : (
            <button
              type="button"
              disabled={busy}
              onClick={onStart}
              className="rounded-md border border-brand-orange bg-brand-teal px-4 py-1.5 text-sm font-semibold text-text-primary transition-colors hover:bg-brand-teal/85 disabled:cursor-not-allowed disabled:opacity-50"
            >
              Start Detection
            </button>
          )}
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <span
            className={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-xs font-medium ${statusPill.cls}`}
          >
            <span
              aria-hidden="true"
              className={`h-2 w-2 rounded-full ${statusPill.dot}`}
            />
            {statusPill.label}
          </span>
          {isListening && status.sampleRate > 0 ? (
            <span className="rounded border border-border bg-elevated px-2 py-1 font-mono text-xs text-text-secondary">
              {status.sampleRate} Hz · {status.channels} ch
            </span>
          ) : null}
        </div>
      </div>

      <p className="text-xs text-text-muted">
        Clean or neck-pickup single notes track best; heavy distortion and reverb reduce confidence.
      </p>
    </div>
  );
}
