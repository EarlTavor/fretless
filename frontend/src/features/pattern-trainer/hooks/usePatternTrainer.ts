import { useCallback, useEffect, useRef, useState } from "react";
import { useNavigationStore } from "@stores/useNavigationStore";
import { useSettingsStore } from "@stores/useSettingsStore";
import {
  type ActiveSessionView,
  type AnswerFeedbackView,
  type MemorizationStage,
  type PatternTrainerMode,
  type PatternViewModel,
  type PositionConnectionModel,
  type RootKeyDTO,
  type ScaleSummaryDTO,
  type SessionSummaryDTO,
  type TeachingSystemDTO,
  abandonRecallSession,
  completeRecallSession,
  fetchPatternCatalog,
  fetchPatternView,
  fetchPositionConnection,
  fetchTeachingSystems,
  startPatternRecallSession,
  submitRecallAnswer,
} from "../api/patternTrainerApi";

function extractError(error: unknown, fallback: string): string {
  if (error instanceof Error && error.message.trim().length > 0) {
    return error.message;
  }
  if (typeof error === "string" && error.trim().length > 0) {
    return error;
  }
  return fallback;
}

function resolveCompatibleSystem(
  systems: readonly TeachingSystemDTO[],
  preferred: string
): string {
  if (
    preferred &&
    systems.some((s) => s.id === preferred && s.compatibleWithActiveTuning)
  ) {
    return preferred;
  }
  return systems.find((s) => s.compatibleWithActiveTuning)?.id ?? "";
}

export function usePatternTrainer() {
  const settings = useSettingsStore((s) => s.settings);
  const consumeResumePayload = useNavigationStore(
    (s) => s.consumeResumePayload
  );
  const navigateWithResume = useNavigationStore((s) => s.navigateWithResume);

  const [mode, setMode] = useState<PatternTrainerMode>("learning");
  const [stage, setStage] = useState<MemorizationStage>(1);
  const [learningShowDegrees, setLearningShowDegrees] = useState(false);

  const [scaleId, setScaleId] = useState("minor_pentatonic");
  const [rootKey, setRootKey] = useState("A");
  const [teachingSystemId, setTeachingSystemId] = useState("");
  const [positionIndex, setPositionIndex] = useState(1);

  const [scales, setScales] = useState<ScaleSummaryDTO[]>([]);
  const [rootKeys, setRootKeys] = useState<RootKeyDTO[]>([]);
  const [teachingSystems, setTeachingSystems] = useState<TeachingSystemDTO[]>(
    []
  );
  const [patternView, setPatternView] = useState<PatternViewModel | null>(null);
  const [connection, setConnection] = useState<PositionConnectionModel | null>(
    null
  );
  const [status, setStatus] = useState<"loading" | "ready" | "error">(
    "loading"
  );
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  // Stage 5 recall drill state
  const [activeSession, setActiveSession] = useState<ActiveSessionView | null>(
    null
  );
  const [questionIndex, setQuestionIndex] = useState(0);
  const [selectedNote, setSelectedNote] = useState("");
  const [feedback, setFeedback] = useState<AnswerFeedbackView | null>(null);
  const [summary, setSummary] = useState<SessionSummaryDTO | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const questionStartRef = useRef<number>(0);
  const requestIdRef = useRef(0);
  const initializedRef = useRef(false);

  const tuningSignature = settings
    ? `${settings.fretboard.tuningId}|${settings.fretboard.fretCount}`
    : "";

  const effectiveStage: MemorizationStage =
    mode === "learning" ? (learningShowDegrees ? 2 : 1) : stage;

  const refreshView = useCallback(
    async (opts: {
      scaleId: string;
      rootKey: string;
      teachingSystemId: string;
      positionIndex: number;
      mode: PatternTrainerMode;
      stage: MemorizationStage;
      refreshSystems?: boolean;
    }) => {
      const reqId = requestIdRef.current + 1;
      requestIdRef.current = reqId;
      setStatus("loading");
      setErrorMessage(null);

      try {
        let sysId = opts.teachingSystemId;
        if (opts.refreshSystems) {
          const systems = await fetchTeachingSystems(opts.scaleId);
          if (requestIdRef.current !== reqId) return;
          setTeachingSystems(systems);
          sysId = resolveCompatibleSystem(systems, sysId);
          setTeachingSystemId(sysId);
        }

        const viewStage: MemorizationStage = opts.stage === 5 ? 4 : opts.stage;
        const pv = await fetchPatternView({
          scaleId: opts.scaleId,
          rootKey: opts.rootKey,
          teachingSystemId: sysId,
          positionIndex: opts.positionIndex,
          stage: viewStage,
        });
        if (requestIdRef.current !== reqId) return;
        setPatternView(pv);
        if (pv.projection.teachingSystemId) {
          setTeachingSystemId(pv.projection.teachingSystemId);
        }

        if (
          opts.mode === "position_connection" &&
          pv.positionsAvailable &&
          pv.projection.positions.length >= 2
        ) {
          const count = pv.projection.positions.length;
          const safePrimary = Math.min(count, Math.max(1, opts.positionIndex));
          const adjacent = safePrimary === count ? 1 : safePrimary + 1;
          const conn = await fetchPositionConnection({
            scaleId: opts.scaleId,
            rootKey: opts.rootKey,
            teachingSystemId: pv.projection.teachingSystemId || sysId,
            primaryIndex: safePrimary,
            adjacentIndex: adjacent,
          });
          if (requestIdRef.current !== reqId) return;
          setConnection(conn);
        } else {
          setConnection(null);
        }

        setStatus("ready");
      } catch (error) {
        if (requestIdRef.current !== reqId) return;
        setStatus("error");
        setErrorMessage(
          extractError(error, "Unable to load pattern view.")
        );
      }
    },
    []
  );

  // Initial load + consume optional resume payload
  useEffect(() => {
    if (initializedRef.current) return;
    initializedRef.current = true;

    const pending = consumeResumePayload();
    const initialScale =
      pending?.kind === "pattern-trainer" ? pending.scaleId : "minor_pentatonic";
    const initialRoot =
      pending?.kind === "pattern-trainer" ? pending.rootKey : "A";
    const initialSys =
      pending?.kind === "pattern-trainer"
        ? (pending.teachingSystemId ?? "")
        : "";
    const initialPos =
      pending?.kind === "pattern-trainer" ? (pending.positionIndex ?? 1) : 1;

    setScaleId(initialScale);
    setRootKey(initialRoot);
    setTeachingSystemId(initialSys);
    setPositionIndex(initialPos);

    void (async () => {
      try {
        const catalog = await fetchPatternCatalog();
        setScales(catalog.scales);
        setRootKeys(catalog.rootKeys);
        await refreshView({
          scaleId: initialScale,
          rootKey: initialRoot,
          teachingSystemId: initialSys,
          positionIndex: initialPos,
          mode: "learning",
          stage: 1,
          refreshSystems: true,
        });
      } catch (error) {
        setStatus("error");
        setErrorMessage(
          extractError(error, "Unable to load scale catalog.")
        );
      }
    })();
  }, [consumeResumePayload, refreshView]);

  // Re-sync when tuning or fret count changes in Settings
  const lastTuningSigRef = useRef("");
  useEffect(() => {
    if (!initializedRef.current || !tuningSignature) return;
    if (lastTuningSigRef.current === "") {
      lastTuningSigRef.current = tuningSignature;
      return;
    }
    if (lastTuningSigRef.current !== tuningSignature) {
      lastTuningSigRef.current = tuningSignature;
      setActiveSession(null);
      setSummary(null);
      setFeedback(null);
      void refreshView({
        scaleId,
        rootKey,
        teachingSystemId,
        positionIndex,
        mode,
        stage: effectiveStage,
        refreshSystems: true,
      });
    }
  }, [
    tuningSignature,
    scaleId,
    rootKey,
    teachingSystemId,
    positionIndex,
    mode,
    effectiveStage,
    refreshView,
  ]);

  const clearRecallState = useCallback(() => {
    setActiveSession(null);
    setQuestionIndex(0);
    setSelectedNote("");
    setFeedback(null);
    setSummary(null);
  }, []);

  const handleScaleChange = (nextScale: string) => {
    clearRecallState();
    setScaleId(nextScale);
    setPositionIndex(1);
    void refreshView({
      scaleId: nextScale,
      rootKey,
      teachingSystemId: "",
      positionIndex: 1,
      mode,
      stage: effectiveStage,
      refreshSystems: true,
    });
  };

  const handleRootKeyChange = (nextRoot: string) => {
    clearRecallState();
    setRootKey(nextRoot);
    void refreshView({
      scaleId,
      rootKey: nextRoot,
      teachingSystemId,
      positionIndex,
      mode,
      stage: effectiveStage,
    });
  };

  const handleSystemChange = (nextSystem: string) => {
    clearRecallState();
    setTeachingSystemId(nextSystem);
    setPositionIndex(1);
    void refreshView({
      scaleId,
      rootKey,
      teachingSystemId: nextSystem,
      positionIndex: 1,
      mode,
      stage: effectiveStage,
    });
  };

  const handlePositionChange = (nextPos: number) => {
    clearRecallState();
    const count = patternView?.projection.positions.length ?? 0;
    let wrapped = nextPos;
    if (count > 0) {
      if (nextPos < 1) wrapped = count;
      else if (nextPos > count) wrapped = 1;
    }
    setPositionIndex(wrapped);
    void refreshView({
      scaleId,
      rootKey,
      teachingSystemId,
      positionIndex: wrapped,
      mode,
      stage: effectiveStage,
    });
  };

  const handleModeChange = (nextMode: PatternTrainerMode) => {
    clearRecallState();
    setMode(nextMode);
    const nextStage: MemorizationStage =
      nextMode === "learning" ? (learningShowDegrees ? 2 : 1) : stage;
    void refreshView({
      scaleId,
      rootKey,
      teachingSystemId,
      positionIndex,
      mode: nextMode,
      stage: nextStage,
    });
  };

  const handleStageChange = (nextStage: MemorizationStage) => {
    clearRecallState();
    setStage(nextStage);
    if (nextStage !== 5) {
      void refreshView({
        scaleId,
        rootKey,
        teachingSystemId,
        positionIndex,
        mode: "memorization",
        stage: nextStage,
      });
    }
  };

  const handleToggleLearningDegrees = () => {
    const next = !learningShowDegrees;
    setLearningShowDegrees(next);
    void refreshView({
      scaleId,
      rootKey,
      teachingSystemId,
      positionIndex,
      mode: "learning",
      stage: next ? 2 : 1,
    });
  };

  const startRecallDrill = async () => {
    setErrorMessage(null);
    setSummary(null);
    setFeedback(null);
    setSelectedNote("");
    try {
      const session = await startPatternRecallSession({
        scaleId,
        rootKey,
        teachingSystemId,
        positionIndex,
        questionCount: settings?.practice.defaultQuestionCount ?? 10,
      });
      setActiveSession(session);
      setQuestionIndex(0);
      questionStartRef.current = Date.now();
    } catch (error) {
      setErrorMessage(extractError(error, "Unable to start recall drill."));
    }
  };

  const submitRecall = async () => {
    if (!activeSession || !selectedNote || feedback || submitting) return;
    setSubmitting(true);
    setErrorMessage(null);
    try {
      const res = await submitRecallAnswer({
        sessionId: activeSession.sessionId,
        questionIndex,
        spelledNote: selectedNote,
        responseTimeMs: Math.max(0, Date.now() - questionStartRef.current),
      });
      setFeedback(res);
    } catch (error) {
      setErrorMessage(extractError(error, "Unable to submit answer."));
    } finally {
      setSubmitting(false);
    }
  };

  const nextRecallQuestion = async () => {
    if (!activeSession) return;
    const isLast = questionIndex >= activeSession.questions.length - 1;
    if (isLast) {
      setSubmitting(true);
      try {
        const done = await completeRecallSession(activeSession.sessionId);
        setSummary(done);
        setActiveSession(null);
        setFeedback(null);
        setSelectedNote("");
      } catch (error) {
        setErrorMessage(extractError(error, "Unable to complete session."));
      } finally {
        setSubmitting(false);
      }
      return;
    }
    setQuestionIndex((i) => i + 1);
    setFeedback(null);
    setSelectedNote("");
    questionStartRef.current = Date.now();
  };

  const abandonRecall = async () => {
    if (!activeSession) return;
    try {
      await abandonRecallSession(activeSession.sessionId);
    } catch {
      // Ignore cleanup error and exit drill UI.
    } finally {
      clearRecallState();
    }
  };

  const openInScaleExplorer = (viewMode: "full" | "position" = "full") => {
    navigateWithResume("scale-explorer", {
      kind: "scale",
      scaleId,
      rootKey,
      teachingSystemId,
      viewMode,
      positionIndex,
    });
  };

  const retry = () => {
    void refreshView({
      scaleId,
      rootKey,
      teachingSystemId,
      positionIndex,
      mode,
      stage: effectiveStage,
      refreshSystems: true,
    });
  };

  return {
    mode,
    stage,
    learningShowDegrees,
    scaleId,
    rootKey,
    teachingSystemId,
    positionIndex,
    scales,
    rootKeys,
    teachingSystems,
    patternView,
    connection,
    status,
    errorMessage,
    activeSession,
    questionIndex,
    selectedNote,
    feedback,
    summary,
    submitting,
    setSelectedNote,
    handleScaleChange,
    handleRootKeyChange,
    handleSystemChange,
    handlePositionChange,
    handleModeChange,
    handleStageChange,
    handleToggleLearningDegrees,
    startRecallDrill,
    submitRecall,
    nextRecallQuestion,
    abandonRecall,
    openInScaleExplorer,
    retry,
  };
}
