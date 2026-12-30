import { AppHeader } from "@app/AppHeader";
import { AppSidebar } from "@app/AppSidebar";
import { PlaceholderModuleView } from "@app/PlaceholderModuleView";
import { DashboardView } from "@features/dashboard";
import { FretboardTrainerView } from "@features/fretboard-trainer";
import { PatternTrainerView } from "@features/pattern-trainer";
import { ScaleExplorerView } from "@features/scale-explorer";
import { SettingsView } from "@features/settings";
import { useNavigationStore } from "@stores/useNavigationStore";

export function MainLayout() {
  const activeModule = useNavigationStore((s) => s.activeModule);

  const renderModule = () => {
    switch (activeModule) {
      case "dashboard":
        return <DashboardView />;
      case "scale-explorer":
        return <ScaleExplorerView />;
      case "pattern-trainer":
        return <PatternTrainerView />;
      case "fretboard-trainer":
        return <FretboardTrainerView />;
      case "settings":
        return <SettingsView />;
      case "audio-detection":
        return <PlaceholderModuleView />;
    }
  };

  return (
    <div className="flex h-screen w-screen overflow-hidden bg-bg text-text-primary">
      <AppSidebar />
      <div className="flex min-w-0 flex-1 flex-col overflow-hidden">
        <AppHeader />
        <main className="flex-1 overflow-y-auto">{renderModule()}</main>
      </div>
    </div>
  );
}
