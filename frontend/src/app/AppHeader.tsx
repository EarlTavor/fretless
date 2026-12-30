import { NAV_MODULES, useNavigationStore } from "@stores/useNavigationStore";
import { useSystemStore } from "@stores/useSystemStore";

export function AppHeader() {
  const activeModule = useNavigationStore((s) => s.activeModule);
  const status = useSystemStore((s) => s.status);

  const current =
    NAV_MODULES.find((mod) => mod.id === activeModule) ?? NAV_MODULES[0];

  const badge = (() => {
    switch (status) {
      case "ready":
        return {
          label: "Connected",
          dotClass: "bg-brand-orange",
          containerClass: "border-brand-teal bg-brand-teal/25 text-text-primary",
        };
      case "error":
        return {
          label: "Backend Error",
          dotClass: "bg-brand-crimson",
          containerClass:
            "border-brand-crimson bg-brand-crimson/20 text-text-primary",
        };
      case "loading":
      case "idle":
        return {
          label: "Connecting...",
          dotClass: "bg-text-muted",
          containerClass: "border-border bg-elevated text-text-secondary",
        };
    }
  })();

  return (
    <header className="flex h-14 shrink-0 items-center justify-between border-b border-border bg-surface px-6">
      <h1 className="text-2xl font-semibold leading-tight text-text-primary">
        {current?.label ?? "Dashboard"}
      </h1>
      <span
        role="status"
        className={`inline-flex items-center gap-2 rounded-full border px-3 py-1 text-xs font-medium ${badge.containerClass}`}
      >
        <span
          aria-hidden="true"
          className={`h-2 w-2 rounded-full ${badge.dotClass}`}
        />
        {badge.label}
      </span>
    </header>
  );
}
