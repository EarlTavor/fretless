import type { DetectionStatusDTO } from "../api/audioApi";

interface AudioStatusBannerProps {
  status: DetectionStatusDTO;
  localError: string | null;
  noDevices: boolean;
  onRefresh: () => void;
  onRetry: () => void;
}

function errorGuidance(code: string): string {
  switch (code) {
    case "permission_denied":
      return "Enable desktop microphone access in your OS privacy settings, then retry.";
    case "device_busy":
      return "Close other audio apps (such as a DAW or exclusive-mode player), then retry.";
    case "device_disconnected":
      return "Reconnect your USB interface or microphone, click Refresh, and start detection again.";
    case "device_not_found":
      return "The saved audio device is unavailable. Refresh the list or select another input.";
    case "no_devices":
      return "Connect a microphone or USB guitar interface, then click Refresh.";
    default:
      return "Verify your input device is connected and ready, then retry.";
  }
}

export function AudioStatusBanner({
  status,
  localError,
  noDevices,
  onRefresh,
  onRetry,
}: AudioStatusBannerProps) {
  if (status.status === "error" || localError) {
    const message =
      status.errorMessage || localError || "Audio input is currently unavailable.";
    return (
      <div
        role="alert"
        className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-brand-crimson bg-brand-crimson/15 px-4 py-3"
      >
        <div className="space-y-0.5">
          <div className="flex items-center gap-2 text-sm font-semibold text-text-primary">
            <span className="rounded bg-brand-crimson px-1.5 py-0.5 font-mono text-[10px] uppercase tracking-wider text-text-primary">
              Error
            </span>
            <span>{message}</span>
          </div>
          <p className="text-xs text-text-secondary">
            {errorGuidance(status.errorCode)}
          </p>
        </div>
        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={onRefresh}
            className="rounded-md border border-border bg-elevated px-3 py-1.5 text-xs font-medium text-text-primary transition-colors hover:border-text-muted"
          >
            Refresh
          </button>
          <button
            type="button"
            onClick={onRetry}
            className="rounded-md border border-brand-crimson bg-elevated px-3 py-1.5 text-xs font-medium text-text-primary transition-colors hover:bg-brand-crimson/30"
          >
            Retry
          </button>
        </div>
      </div>
    );
  }

  if (status.warningMessage) {
    return (
      <div
        role="status"
        className="rounded-lg border border-brand-burnt/70 bg-brand-burnt/10 px-4 py-2 text-xs text-text-primary"
      >
        <span className="mr-2 font-semibold text-brand-orange">Notice:</span>
        {status.warningMessage}
      </div>
    );
  }

  if (noDevices) {
    return (
      <div
        role="status"
        className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-border bg-surface px-4 py-3"
      >
        <div className="space-y-0.5">
          <p className="text-sm font-medium text-text-primary">
            No audio input devices found
          </p>
          <p className="text-xs text-text-secondary">
            Connect a USB guitar interface, multi-FX unit, or microphone, then click Refresh.
          </p>
        </div>
        <button
          type="button"
          onClick={onRefresh}
          className="rounded-md border border-border bg-elevated px-3 py-1.5 text-xs font-medium text-text-primary transition-colors hover:border-text-muted"
        >
          Refresh
        </button>
      </div>
    );
  }

  return null;
}
