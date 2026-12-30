import { useCallback, useEffect, useRef, useState } from "react";
import type { FretLocationView } from "@shared/fretboard";
import { useNavigationStore } from "@stores/useNavigationStore";
import { useSettingsStore } from "@stores/useSettingsStore";
import {
  type ActiveSessionView,
  type AnswerFeedbackView,
  type DifficultyLevel,
  type FretboardExerciseConfig,
  type RootKeyDTO,
  type ScaleSummaryDTO,
  type SessionSummaryDTO,
  abandonFretboardSession,
  completeFretboardSession,
  fetchTrainerCatalog,
  startFretboardSession,
  submitFretboardAnswer,
} from "../api/fretboardTrainerApi";

function defaultRangesForDifficulty(
  difficulty: DifficultyLevel,
  fretCount: number
): { stringRange: { min: number; max: number }; fretRange: { min: number; max: number } } {
  if (difficulty === "beginner") {
    return {
      stringRange: { min: 1, max: 4 },
      fretRange: { min: 0, max: Math.min(5, fretCount) },
    };
  }
  if (difficulty === "intermediate") {
    return {
      stringRange: { min: 1, max: 6 },
      fretRange: { min: 0, max: Math.min(12, fretCount) },
    };
  }
  return {
    stringRange: { min: 1, max: 6 },
    fretRange: { min: 0, max: fretCount },
  };
}

function normalizeDifficulty(raw: string | undefined): DifficultyLevel {
  if (raw === "intermediate" || raw === "advanced") return raw;
  return "beginner";
}

function extractError(error: unknown, fallback: string): string {
  if (error instanceof Error && error.message.trim().length > 0) {
    return error.message;
  }
  if (typeof error === "string" && error.trim().length > 0) {
    return error;
  }
  return fallback;
}

export function useFretboardTrainer() {
  const settings = useSettingsStore((s) => s.settings);
  const consumeResumePayload = useNavigationStore(
    (s) => s.consumeResumePayload
  );
  const setActiveModule = useNavigationStore((s) => s.setActiveModule);

  const fretCount = settings?.fretboard.fretCount ?? 22;
  const initialDiff = normalizeDifficulty(settings?.practice.defaultDifficulty);
  const initialRanges = defaultRangesForDifficulty(initialDiff, fretCount);

  const [config, setConfig] = useState<FretboardExerciseConfig>(() => {
    const pending = useNavigationStore.getState().resumePayload;
    if (pending && pending.kind === "fretboard-trainer") {
      const diff = pending.difficulty ?? initialDiff;
      const ranges = defaultRangesForDifficulty(diff, fretCount);
      return {
        category: pending.category ?? "note_id",
        difficulty: diff,
        scaleId: pending.scaleId ?? "minor_pentatonic",
        rootKey: pending.rootKey ?? "A",
        stringRange: ranges.stringRange,
        fretRange: ranges.fretRange,
        strictSpelling: settings?.practice.strictSpelling ?? false,
        questionCount: settings?.practice.defaultQuestionCount ?? 10,
      };
    }
    return {
      category: "note_id",
      difficulty: initialDiff,
      scaleId: "minor_pentatonic",
      rootKey: "A",
      stringRange: initialRanges.stringRange,
      fretRange: initialRanges.fretRange,
      strictSpelling: settings?.practice.strictSpelling ?? false,
      questionCount: settings?.practice.defaultQuestionCount ?? 10,
    };
  });

  const [scales, setScales] = useState<ScaleSummaryDTO[]>([]);
  const [rootKeys, setRootKeys] = useState<RootKeyDTO[]>([]);
  const [activeSession, setActiveSession] = useState<ActiveSessionView | null>(
    null
  );
  const [lastConfig, setLastConfig] = useState<FretboardExerciseConfig | null>(
    null
  );
  const [questionIndex, setQuestionIndex] = useState(0);
  const [selectedNote, setSelectedNote] = useState("");
  const [selectedLocations, setSelectedLocations] = useState<
    FretLocationView[]
  >([]);
  const [feedback, setFeedback] = useState<AnswerFeedbackView | null>(null);
  const [summary, setSummary] = useState<SessionSummaryDTO | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [starting, setStarting] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const questionStartRef = useRef<number>(0);

  // Load scale/root catalogs and consume any pending resume payload
  useEffect(() => {
    void fetchTrainerCatalog()
      .then((res) => {
        setScales(res.scales);
        setRootKeys(res.rootKeys);
      })
      .catch(() => undefined);
  }, []);

  useEffect(() => {
    consumeResumePayload();
  }, [consumeResumePayload]);

  const updateDifficulty = (difficulty: DifficultyLevel) => {
    const ranges = defaultRangesForDifficulty(difficulty, fretCount);
    setConfig((prev) => ({
      ...prev,
      difficulty,
      stringRange: ranges.stringRange,
      fretRange: ranges.fretRange,
    }));
  };

  const updateConfig = (patch: Partial<FretboardExerciseConfig>) => {
    setConfig((prev) => ({ ...prev, ...patch }));
  };

  const startExercise = useCallback(async (override?: FretboardExerciseConfig) => {
    const chosen = override ?? config;
    setStarting(true);
    setErrorMessage(null);
    setSummary(null);
    setFeedback(null);
    setSelectedNote("");
    setSelectedLocations([]);

    try {
      const session = await startFretboardSession(chosen);
      setLastConfig(chosen);
      setActiveSession(session);
      setQuestionIndex(0);
      questionStartRef.current = Date.now();
    } catch (error) {
      setErrorMessage(extractError(error, "Unable to start exercise."));
    } finally {
      setStarting(false);
    }
  }, [config]);

  const toggleLocation = useCallback(
    (loc: FretLocationView) => {
      if (feedback) return;
      setSelectedLocations((prev) => {
        const exists = prev.some(
          (p) => p.stringNumber === loc.stringNumber && p.fret === loc.fret
        );
        if (exists) {
          return prev.filter(
            (p) => p.stringNumber !== loc.stringNumber || p.fret !== loc.fret
          );
        }
        return [...prev, loc];
      });
    },
    [feedback]
  );

  const clearLocations = useCallback(() => {
    if (!feedback) {
      setSelectedLocations([]);
    }
  }, [feedback]);

  const submitAnswer = async () => {
    if (!activeSession || feedback || submitting) return;
    const isNoteId = activeSession.category === "note_id";
    if (isNoteId && !selectedNote) return;

    setSubmitting(true);
    setErrorMessage(null);
    try {
      const res = await submitFretboardAnswer({
        sessionId: activeSession.sessionId,
        questionIndex,
        spelledNote: isNoteId ? selectedNote : "",
        locations: isNoteId ? [] : selectedLocations,
        responseTimeMs: Math.max(0, Date.now() - questionStartRef.current),
      });
      setFeedback(res);
    } catch (error) {
      setErrorMessage(extractError(error, "Unable to submit answer."));
    } finally {
      setSubmitting(false);
    }
  };

  const nextQuestion = async () => {
    if (!activeSession) return;
    const isLast = questionIndex >= activeSession.questions.length - 1;
    if (isLast) {
      setSubmitting(true);
      try {
        const done = await completeFretboardSession(activeSession.sessionId);
        setSummary(done);
        setActiveSession(null);
        setFeedback(null);
        setSelectedNote("");
        setSelectedLocations([]);
      } catch (error) {
        setErrorMessage(extractError(error, "Unable to finish session."));
      } finally {
        setSubmitting(false);
      }
      return;
    }
    setQuestionIndex((i) => i + 1);
    setFeedback(null);
    setSelectedNote("");
    setSelectedLocations([]);
    questionStartRef.current = Date.now();
  };

  const abandonSession = async () => {
    if (!activeSession) return;
    try {
      await abandonFretboardSession(activeSession.sessionId);
    } catch {
      // Return to configuration screen even if session was already finalized.
    } finally {
      setActiveSession(null);
      setFeedback(null);
      setSelectedNote("");
      setSelectedLocations([]);
    }
  };

  const repeatSession = () => {
    void startExercise(lastConfig ?? config);
  };

  const resetToConfig = () => {
    setSummary(null);
    setActiveSession(null);
    setFeedback(null);
    setSelectedNote("");
    setSelectedLocations([]);
  };

  const openDashboard = () => {
    setActiveModule("dashboard");
  };

  return {
    config,
    fretCount,
    scales,
    rootKeys,
    activeSession,
    questionIndex,
    selectedNote,
    selectedLocations,
    feedback,
    summary,
    starting,
    submitting,
    errorMessage,
    setSelectedNote,
    updateDifficulty,
    updateConfig,
    startExercise,
    toggleLocation,
    clearLocations,
    submitAnswer,
    nextQuestion,
    abandonSession,
    repeatSession,
    resetToConfig,
    openDashboard,
  };
}
