import { AppHeader } from "@app/AppHeader";
import { AppSidebar } from "@app/AppSidebar";
import { PlaceholderModuleView } from "@app/PlaceholderModuleView";

export function MainLayout() {
  return (
    <div className="flex h-screen w-screen overflow-hidden bg-bg text-text-primary">
      <AppSidebar />
      <div className="flex min-w-0 flex-1 flex-col overflow-hidden">
        <AppHeader />
        <main className="flex-1 overflow-y-auto">
          <PlaceholderModuleView />
        </main>
      </div>
    </div>
  );
}
