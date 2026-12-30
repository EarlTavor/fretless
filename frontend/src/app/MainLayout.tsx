import { AppHeader } from "@app/AppHeader";
import { AppSidebar } from "@app/AppSidebar";
import { PlaceholderModuleView } from "@app/PlaceholderModuleView";
import { ScaleExplorerView } from "@features/scale-explorer";
import { SettingsView } from "@features/settings";
import { useNavigationStore } from "@stores/useNavigationStore";

export function MainLayout() {
  const activeModule = useNavigationStore((s) => s.activeModule);

  return (
    <div className="flex h-screen w-screen overflow-hidden bg-bg text-text-primary">
      <AppSidebar />
      <div className="flex min-w-0 flex-1 flex-col overflow-hidden">
        <AppHeader />
        <main className="flex-1 overflow-y-auto">
          {activeModule === "scale-explorer" ? (
            <ScaleExplorerView />
          ) : activeModule === "settings" ? (
            <SettingsView />
          ) : (
            <PlaceholderModuleView />
          )}
        </main>
      </div>
    </div>
  );
}
