import type { ReactElement } from "react";
import {
  type ModuleId,
  NAV_MODULES,
  useNavigationStore,
} from "@stores/useNavigationStore";

function ModuleIcon({ id }: { id: ModuleId }): ReactElement {
  const common = {
    className: "h-4 w-4 shrink-0",
    viewBox: "0 0 24 24",
    fill: "none",
    stroke: "currentColor",
    strokeWidth: 1.75,
    strokeLinecap: "round" as const,
    strokeLinejoin: "round" as const,
    "aria-hidden": true,
  };

  switch (id) {
    case "dashboard":
      return (
        <svg {...common}>
          <rect x="3" y="3" width="7" height="7" rx="1" />
          <rect x="14" y="3" width="7" height="7" rx="1" />
          <rect x="3" y="14" width="7" height="7" rx="1" />
          <rect x="14" y="14" width="7" height="7" rx="1" />
        </svg>
      );
    case "scale-explorer":
      return (
        <svg {...common}>
          <rect x="3" y="6" width="18" height="12" rx="1.5" />
          <line x1="9" y1="6" x2="9" y2="18" />
          <line x1="15" y1="6" x2="15" y2="18" />
          <line x1="3" y1="12" x2="21" y2="12" />
        </svg>
      );
    case "pattern-trainer":
      return (
        <svg {...common}>
          <circle cx="6" cy="18" r="2" />
          <circle cx="12" cy="12" r="2" />
          <circle cx="18" cy="6" r="2" />
          <line x1="7.5" y1="16.5" x2="10.5" y2="13.5" />
          <line x1="13.5" y1="10.5" x2="16.5" y2="7.5" />
        </svg>
      );
    case "fretboard-trainer":
      return (
        <svg {...common}>
          <circle cx="12" cy="12" r="9" />
          <circle cx="12" cy="12" r="4" />
          <circle cx="12" cy="12" r="1" />
        </svg>
      );
    case "audio-detection":
      return (
        <svg {...common}>
          <path d="M12 3a3 3 0 0 0-3 3v6a3 3 0 0 0 6 0V6a3 3 0 0 0-3-3Z" />
          <path d="M19 10v2a7 7 0 0 1-14 0v-2" />
          <line x1="12" y1="19" x2="12" y2="22" />
        </svg>
      );
    case "settings":
      return (
        <svg {...common}>
          <circle cx="12" cy="12" r="3" />
          <path d="M12 2v3M12 19v3M4.93 4.93l2.12 2.12M16.95 16.95l2.12 2.12M2 12h3M19 12h3M4.93 19.07l2.12-2.12M16.95 7.05l2.12-2.12" />
        </svg>
      );
  }
}

export function AppSidebar() {
  const activeModule = useNavigationStore((s) => s.activeModule);
  const isCollapsed = useNavigationStore((s) => s.isSidebarCollapsed);
  const setActiveModule = useNavigationStore((s) => s.setActiveModule);
  const toggleSidebar = useNavigationStore((s) => s.toggleSidebar);

  return (
    <aside
      aria-label="Primary navigation"
      className={`flex shrink-0 flex-col border-r border-border bg-surface transition-[width] duration-150 ${
        isCollapsed ? "w-16" : "w-60"
      }`}
    >
      <div className="flex h-14 items-center justify-between border-b border-border px-3">
        <div className="flex min-w-0 items-center gap-2.5 overflow-hidden">
          <span
            aria-hidden="true"
            className="flex h-7 w-7 shrink-0 items-center justify-center rounded-md border border-brand-plum bg-elevated text-xs font-semibold text-brand-orange"
          >
            F
          </span>
          {!isCollapsed ? (
            <span className="truncate text-base font-semibold tracking-tight text-text-primary">
              Fretless
            </span>
          ) : null}
        </div>
        <button
          type="button"
          onClick={toggleSidebar}
          aria-expanded={!isCollapsed}
          aria-label={isCollapsed ? "Expand sidebar" : "Collapse sidebar"}
          className="flex h-7 w-7 shrink-0 items-center justify-center rounded text-text-secondary transition-colors hover:bg-elevated hover:text-text-primary"
        >
          <svg
            className="h-4 w-4"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.75"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            {isCollapsed ? (
              <polyline points="9 18 15 12 9 6" />
            ) : (
              <polyline points="15 18 9 12 15 6" />
            )}
          </svg>
        </button>
      </div>

      <nav className="flex-1 space-y-1 p-2">
        {NAV_MODULES.map((mod) => {
          const isActive = mod.id === activeModule;
          return (
            <button
              key={mod.id}
              type="button"
              onClick={() => setActiveModule(mod.id)}
              aria-current={isActive ? "page" : undefined}
              aria-label={mod.label}
              title={isCollapsed ? mod.label : undefined}
              className={`flex w-full items-center gap-3 rounded-md border-l-2 px-2.5 py-2 text-left text-sm font-medium transition-colors ${
                isActive
                  ? "border-brand-orange bg-brand-teal text-text-primary"
                  : "border-transparent text-text-secondary hover:bg-elevated hover:text-text-primary"
              } ${isCollapsed ? "justify-center px-0" : ""}`}
            >
              <ModuleIcon id={mod.id} />
              {!isCollapsed ? (
                <span className="truncate">{mod.label}</span>
              ) : null}
            </button>
          );
        })}
      </nav>
    </aside>
  );
}
