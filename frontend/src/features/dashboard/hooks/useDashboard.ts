import { useCallback, useEffect, useState } from "react";
import { useNavigationStore } from "@stores/useNavigationStore";
import {
  type DashboardRecentScaleDTO,
  type DashboardSummaryView,
  type QuickResumeTargetDTO,
  type SessionSummaryDTO,
  fetchDashboardSummary,
} from "../api/dashboardApi";

function extractError(error: unknown, fallback: string): string {
  if (error instanceof Error && error.message.trim().length > 0) {
    return error.message;
  }
  if (typeof error === "string" && error.trim().length > 0) {
    return error;
  }
  return fallback;
}

function normalizeCategory(
  raw: string
): "note_id" | "find_note" | "scale_id" | "degree_id" | undefined {
  if (
    raw === "note_id" ||
    raw === "find_note" ||
    raw === "scale_id" ||
    raw === "degree_id"
  ) {
    return raw;
  }
  return undefined;
}

function normalizeDifficulty(
  raw: string
): "beginner" | "intermediate" | "advanced" | undefined {
  if (raw === "beginner" || raw === "intermediate" || raw === "advanced") {
    return raw;
  }
  return undefined;
}

export function useDashboard() {
  const navigateWithResume = useNavigationStore((s) => s.navigateWithResume);
  const setActiveModule = useNavigationStore((s) => s.setActiveModule);

  const [summary, setSummary] = useState<DashboardSummaryView | null>(null);
  const [status, setStatus] = useState<"loading" | "ready" | "error">(
    "loading"
  );
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  const load = useCallback(async () => {
    setStatus("loading");
    setErrorMessage(null);
    try {
      const data = await fetchDashboardSummary();
      setSummary(data);
      setStatus("ready");
    } catch (error) {
      setStatus("error");
      setErrorMessage(extractError(error, "Unable to load dashboard summary."));
    }
  }, []);

  useEffect(() => {
    let active = true;
    void fetchDashboardSummary()
      .then((data) => {
        if (!active) return;
        setSummary(data);
        setStatus("ready");
      })
      .catch((error: unknown) => {
        if (!active) return;
        setStatus("error");
        setErrorMessage(
          extractError(error, "Unable to load dashboard summary.")
        );
      });
    return () => {
      active = false;
    };
  }, []);

  const resumeScale = (item: DashboardRecentScaleDTO) => {
    navigateWithResume("scale-explorer", {
      kind: "scale",
      scaleId: item.scaleId,
      rootKey: item.rootKey,
      teachingSystemId: item.teachingSystemId || undefined,
      viewMode: item.teachingSystemId ? "position" : "full",
    });
  };

  const practiceSessionAgain = (sess: SessionSummaryDTO) => {
    if (sess.module === "pattern_trainer" && sess.scaleId && sess.rootKey) {
      navigateWithResume("pattern-trainer", {
        kind: "pattern-trainer",
        scaleId: sess.scaleId,
        rootKey: sess.rootKey,
        teachingSystemId: sess.teachingSystemId || undefined,
        positionIndex: sess.positionIndex || undefined,
      });
      return;
    }

    navigateWithResume("fretboard-trainer", {
      kind: "fretboard-trainer",
      category: normalizeCategory(sess.category),
      difficulty: normalizeDifficulty(sess.difficulty),
      scaleId: sess.scaleId || undefined,
      rootKey: sess.rootKey || undefined,
    });
  };

  const resumeQuickTarget = (target: QuickResumeTargetDTO) => {
    if (target.kind === "scale") {
      navigateWithResume("scale-explorer", {
        kind: "scale",
        scaleId: target.scaleId,
        rootKey: target.rootKey,
        teachingSystemId: target.teachingSystemId || undefined,
        viewMode: target.teachingSystemId ? "position" : "full",
      });
      return;
    }

    if (
      target.module === "pattern_trainer" &&
      target.scaleId &&
      target.rootKey
    ) {
      navigateWithResume("pattern-trainer", {
        kind: "pattern-trainer",
        scaleId: target.scaleId,
        rootKey: target.rootKey,
        teachingSystemId: target.teachingSystemId || undefined,
        positionIndex: target.positionIndex || undefined,
      });
      return;
    }

    navigateWithResume("fretboard-trainer", {
      kind: "fretboard-trainer",
      category: normalizeCategory(target.category),
      difficulty: normalizeDifficulty(target.difficulty),
      scaleId: target.scaleId || undefined,
      rootKey: target.rootKey || undefined,
    });
  };

  return {
    summary,
    status,
    errorMessage,
    retry: load,
    resumeScale,
    practiceSessionAgain,
    resumeQuickTarget,
    openScaleExplorer: () => setActiveModule("scale-explorer"),
    openFretboardTrainer: () => setActiveModule("fretboard-trainer"),
  };
}
