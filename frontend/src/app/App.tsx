import { useEffect } from "react";
import { MainLayout } from "@app/MainLayout";
import { useWailsEvent } from "@shared/wails/useWailsEvent";
import {
  type AppSettingsDTO,
  useSettingsStore,
} from "@stores/useSettingsStore";
import { useSystemStore } from "@stores/useSystemStore";

export default function App() {
  const fetchAppInfo = useSystemStore((s) => s.fetchAppInfo);
  const loadSettings = useSettingsStore((s) => s.loadSettings);
  const applyExternalUpdate = useSettingsStore((s) => s.applyExternalUpdate);

  useEffect(() => {
    void fetchAppInfo();
    void loadSettings();
  }, [fetchAppInfo, loadSettings]);

  useWailsEvent<AppSettingsDTO>("settings:updated", applyExternalUpdate);

  return <MainLayout />;
}
