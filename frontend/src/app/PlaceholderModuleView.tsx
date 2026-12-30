import { Card } from "@shared/ui/Card";
import { NAV_MODULES, useNavigationStore } from "@stores/useNavigationStore";
import { useSystemStore } from "@stores/useSystemStore";

export function PlaceholderModuleView() {
  const activeModule = useNavigationStore((s) => s.activeModule);
  const appInfo = useSystemStore((s) => s.appInfo);
  const status = useSystemStore((s) => s.status);
  const errorMessage = useSystemStore((s) => s.errorMessage);
  const fetchAppInfo = useSystemStore((s) => s.fetchAppInfo);

  const current =
    NAV_MODULES.find((mod) => mod.id === activeModule) ?? NAV_MODULES[0];

  return (
    <div className="mx-auto flex w-full max-w-4xl flex-col gap-6 p-6">
      <section className="space-y-2">
        <p className="text-sm text-text-secondary">
          {current?.description} Coming in a later phase.
        </p>
      </section>

      <Card title="Backend Connection Diagnostics">
        {status === "idle" || status === "loading" ? (
          <p className="text-sm text-text-secondary">
            Connecting to the Go backend service...
          </p>
        ) : null}

        {status === "error" ? (
          <div className="flex flex-col gap-3 rounded-md border border-brand-crimson bg-brand-crimson/15 p-4 sm:flex-row sm:items-center sm:justify-between">
            <div className="space-y-1">
              <p className="text-sm font-medium text-text-primary">
                Backend connection failed
              </p>
              <p className="text-xs text-text-secondary">
                {errorMessage ?? "Unable to reach the Go backend service."}
              </p>
            </div>
            <button
              type="button"
              onClick={() => void fetchAppInfo()}
              className="shrink-0 rounded-md border border-brand-crimson bg-elevated px-3 py-1.5 text-sm font-medium text-text-primary transition-colors hover:bg-brand-crimson/30"
            >
              Retry
            </button>
          </div>
        ) : null}

        {status === "ready" && appInfo ? (
          <dl className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <div className="rounded-md border border-border bg-elevated p-3">
              <dt className="text-xs text-text-muted">Application</dt>
              <dd className="mt-1 font-mono text-sm text-text-primary">
                {appInfo.name}
              </dd>
            </div>
            <div className="rounded-md border border-border bg-elevated p-3">
              <dt className="text-xs text-text-muted">Version</dt>
              <dd className="mt-1 font-mono text-sm text-text-primary">
                {appInfo.version}
              </dd>
            </div>
            <div className="rounded-md border border-border bg-elevated p-3">
              <dt className="text-xs text-text-muted">Go Runtime</dt>
              <dd className="mt-1 font-mono text-sm text-text-primary">
                {appInfo.goVersion}
              </dd>
            </div>
            <div className="rounded-md border border-border bg-elevated p-3">
              <dt className="text-xs text-text-muted">Platform</dt>
              <dd className="mt-1 font-mono text-sm text-text-primary">
                {appInfo.os}/{appInfo.arch}
              </dd>
            </div>
            <div className="rounded-md border border-border bg-elevated p-3">
              <dt className="text-xs text-text-muted">Status</dt>
              <dd className="mt-1 font-mono text-sm text-brand-orange">
                {appInfo.status}
              </dd>
            </div>
          </dl>
        ) : null}
      </Card>
    </div>
  );
}
