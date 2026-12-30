import { useEffect } from "react";
import { MainLayout } from "@app/MainLayout";
import { useSystemStore } from "@stores/useSystemStore";

export default function App() {
  const fetchAppInfo = useSystemStore((s) => s.fetchAppInfo);

  useEffect(() => {
    void fetchAppInfo();
  }, [fetchAppInfo]);

  return <MainLayout />;
}
