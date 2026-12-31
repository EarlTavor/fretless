import { useMemo } from "react";
import {
  KeySelector,
  PositionSelector,
  ScaleSelector,
  TeachingSystemSelector,
} from "@features/scale-explorer";
import { Fretboard, type FretboardNoteView } from "@shared/fretboard";
import { NoteAnswerPicker } from "@shared/ui/NoteAnswerPicker";
import { SegmentedControl, type SegmentedOption } from "@shared/ui/SegmentedControl";
import type { PatternTrainerMode } from "../api/patternTrainerApi";
import { usePatternTrainer } from "../hooks/usePatternTrainer";
import { MemorizationStageBar } from "./MemorizationStageBar";
import { PositionConnectionLegend } from "./PositionConnectionLegend";

const MODE_OPTIONS: readonly SegmentedOption<PatternTrainerMode>[] = [
  { value: "learning", label: "Learning" },
  { value: "memorization", label: "Memorization" },
  { value: "position_connection", label: "Position Connection" },
];

export function PatternTrainerView() {
  const pt = usePatternTrainer();

  const positionsAvailable = pt.patternView?.positionsAvailable ?? false;
  const activeQuestion = pt.activeSession?.questions[pt.questionIndex] ?? null;
  const activePositionLabel =
    pt.patternView?.projection.positions.find(
      (p) => p.index === pt.positionIndex
    )?.label ?? `Position ${pt.positionIndex}`;

  const recallNotes = useMemo<FretboardNoteView[]>(() => {
    if (!pt.activeSession || !activeQuestion) return [];
    const target = activeQuestion.targetLocation;
    return pt.activeSession.positionLocations.map((loc) => {
      const isTarget =
        target !== null &&
        loc.stringNumber === target.stringNumber &&
        loc.fret === target.fret;
      let state: FretboardNoteView["state"] = isTarget ? "target" : "muted";
      if (isTarget && pt.feedback) {
        state = pt.feedback.isCorrect ? "correct" : "incorrect";
      }
      return {
        stringNumber: loc.stringNumber,
        fret: loc.fret,
        midi: 0,
        noteName: pt.feedback && isTarget ? pt.feedback.expectedNote : "",
        octave: 0,
        frequencyHz: 0,
        degree: "",
        isRoot: false,
        state,
        positionId: pt.activeSession?.positionIndex ?? 1,
      };
    });
  }, [pt.activeSession, activeQuestion, pt.feedback]);

  const activeBoard =
    pt.mode === "position_connection" && pt.connection
      ? pt.connection.projection
      : pt.patternView?.projection ?? null;

  const isStage5Idle =
    pt.mode === "memorization" &&
    pt.stage === 5 &&
    !pt.activeSession &&
    !pt.summary;

  return (
    <div className="flex h-full min-h-0 w-full flex-col gap-3 p-5">
      {/* Persistent Scale, Key, System & Mode controls */}
      <div className="flex flex-wrap items-end justify-between gap-4 rounded-lg border border-border bg-surface px-4 py-3">
        <div className="flex flex-wrap items-end gap-4">
          <ScaleSelector
            scales={pt.scales}
            value={pt.scaleId}
            disabled={pt.scales.length === 0 || pt.activeSession !== null}
            onChange={pt.handleScaleChange}
          />
          <KeySelector
            rootKeys={pt.rootKeys}
            value={pt.rootKey}
            disabled={pt.rootKeys.length === 0 || pt.activeSession !== null}
            onChange={pt.handleRootKeyChange}
          />
          <TeachingSystemSelector
            systems={pt.teachingSystems}
            value={pt.teachingSystemId}
            tuningName={activeBoard?.tuningName ?? ""}
            disabled={
              pt.teachingSystems.length === 0 || pt.activeSession !== null
            }
            onChange={pt.handleSystemChange}
          />
        </div>

        <SegmentedControl<PatternTrainerMode>
          label="Mode"
          options={MODE_OPTIONS}
          value={pt.mode}
          disabled={!positionsAvailable || pt.activeSession !== null}
          onChange={pt.handleModeChange}
        />
      </div>

      {/* Alternate-tuning fallback notice */}
      {pt.patternView && !positionsAvailable ? (
        <div
          role="status"
          className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-brand-burnt/70 bg-brand-burnt/10 px-4 py-3"
        >
          <span className="text-sm text-text-primary">
            {pt.patternView.positionsUnavailableReason}
          </span>
          <button
            type="button"
            onClick={() => pt.openInScaleExplorer("full")}
            className="shrink-0 rounded-md border border-brand-orange bg-brand-teal px-3 py-1.5 text-xs font-medium text-text-primary transition-colors hover:bg-brand-teal/85"
          >
            Open in Scale Explorer
          </button>
        </div>
      ) : null}

      {/* Error banner */}
      {pt.errorMessage ? (
        <div
          role="alert"
          className="flex items-center justify-between gap-3 rounded-lg border border-brand-crimson bg-brand-crimson/15 px-4 py-2.5"
        >
          <span className="text-sm text-text-primary">{pt.errorMessage}</span>
          <button
            type="button"
            onClick={pt.retry}
            className="rounded-md border border-brand-crimson bg-elevated px-3 py-1 text-xs font-medium text-text-primary"
          >
            Retry
          </button>
        </div>
      ) : null}

      {/* Mode-specific controls */}
      {positionsAvailable && pt.mode === "learning" && pt.patternView ? (
        <div className="flex flex-wrap items-center justify-between gap-3">
          <PositionSelector
            positions={pt.patternView.projection.positions}
            activePosition={pt.positionIndex}
            onSelect={pt.handlePositionChange}
          />
          <button
            type="button"
            onClick={pt.handleToggleLearningDegrees}
            className="rounded-md border border-border bg-elevated px-3 py-1.5 text-xs font-medium text-text-primary hover:border-brand-orange/70"
          >
            Labels: {pt.learningShowDegrees ? "Scale Degrees" : "Note Names"}
          </button>
        </div>
      ) : null}

      {positionsAvailable && pt.mode === "memorization" ? (
        <div className="flex flex-col gap-3">
          <MemorizationStageBar
            stage={pt.stage}
            disabled={pt.activeSession !== null}
            onChange={pt.handleStageChange}
          />
          {pt.patternView && !pt.activeSession ? (
            <PositionSelector
              positions={pt.patternView.projection.positions}
              activePosition={pt.positionIndex}
              onSelect={pt.handlePositionChange}
            />
          ) : null}
        </div>
      ) : null}

      {positionsAvailable &&
      pt.mode === "position_connection" &&
      pt.connection ? (
        <PositionConnectionLegend
          primaryLabel={pt.connection.primaryLabel}
          adjacentLabel={pt.connection.adjacentLabel}
          primaryOnlyCount={pt.connection.primaryOnlyLocations.length}
          adjacentOnlyCount={pt.connection.adjacentOnlyLocations.length}
          sharedCount={pt.connection.sharedLocations.length}
          onPrevPair={() => pt.handlePositionChange(pt.positionIndex - 1)}
          onNextPair={() => pt.handlePositionChange(pt.positionIndex + 1)}
          onOpenFullFretboard={() => pt.openInScaleExplorer("full")}
        />
      ) : null}

      {/* Stage 5 launch prompt */}
      {positionsAvailable && isStage5Idle ? (
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-border bg-surface px-4 py-3">
          <div className="space-y-0.5">
            <h2 className="text-sm font-semibold text-text-primary">
              Stage 5 — {activePositionLabel} Recall Drill
            </h2>
            <p className="text-xs text-text-secondary">
              Identify highlighted notes inside this position with hints hidden.
            </p>
          </div>
          <button
            type="button"
            onClick={() => void pt.startRecallDrill()}
            className="rounded-md border border-brand-orange bg-brand-teal px-4 py-2 text-sm font-medium text-text-primary hover:bg-brand-teal/85"
          >
            Start Recall Drill
          </button>
        </div>
      ) : null}

      {/* Stage 5 summary card */}
      {pt.summary ? (
        <div className="flex flex-wrap items-center justify-between gap-4 rounded-lg border border-brand-teal bg-surface px-5 py-4">
          <div className="space-y-1">
            <h2 className="text-base font-semibold text-text-primary">
              Recall Drill Complete
            </h2>
            <p className="font-mono text-sm text-text-secondary">
              Score: {pt.summary.correctCount}/{pt.summary.totalQuestions} (
              {Math.round(pt.summary.accuracy * 100)}%) · {pt.summary.durationSec}s
            </p>
          </div>
          <button
            type="button"
            onClick={() => void pt.startRecallDrill()}
            className="rounded-md border border-brand-orange bg-brand-teal px-4 py-2 text-sm font-medium text-text-primary"
          >
            Practice Again
          </button>
        </div>
      ) : null}

      {/* Active Stage 5 prompt bar */}
      {pt.activeSession && activeQuestion ? (
        <div className="flex flex-col gap-3 rounded-lg border border-border bg-surface px-4 py-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span className="font-mono text-xs text-text-secondary">
              Question {pt.questionIndex + 1} of {pt.activeSession.totalQuestions}
            </span>
            <button
              type="button"
              onClick={() => void pt.abandonRecall()}
              className="rounded-md border border-border bg-elevated px-3 py-1 text-xs font-medium text-text-secondary hover:text-text-primary"
            >
              Abandon
            </button>
          </div>
          <p className="text-sm font-semibold text-text-primary">
            {activeQuestion.promptText}
          </p>
          <div className="flex flex-wrap items-center gap-3">
            <NoteAnswerPicker
              strictSpelling={pt.activeSession.strictSpelling}
              allowDoubleAccidentals={true}
              selectedNote={pt.selectedNote}
              disabled={pt.feedback !== null || pt.submitting}
              onSelect={pt.setSelectedNote}
            />
            {!pt.feedback ? (
              <button
                type="button"
                disabled={!pt.selectedNote || pt.submitting}
                onClick={() => void pt.submitRecall()}
                className="rounded-md border border-brand-orange bg-brand-teal px-4 py-2 text-sm font-medium text-text-primary disabled:cursor-not-allowed disabled:opacity-50"
              >
                Submit Answer
              </button>
            ) : (
              <button
                type="button"
                onClick={() => void pt.nextRecallQuestion()}
                className="rounded-md border border-brand-orange bg-elevated px-4 py-2 text-sm font-medium text-text-primary"
              >
                {pt.questionIndex >= pt.activeSession.questions.length - 1
                  ? "Finish Drill"
                  : "Next Question"}
              </button>
            )}
          </div>
          <div className="min-h-[1.5rem]">
            {pt.feedback ? (
              <p
                role="status"
                className={`text-sm font-medium ${
                  pt.feedback.isCorrect
                    ? "text-brand-orange"
                    : "text-brand-burnt"
                }`}
              >
                {pt.feedback.isCorrect ? "✓ " : "× "}
                {pt.feedback.explanation}
              </p>
            ) : null}
          </div>
        </div>
      ) : null}

      {/* Dominant SVG fretboard */}
      {pt.activeSession && activeQuestion ? (
        <div className="min-w-0 flex-1">
          <Fretboard
            strings={pt.activeSession.strings.map((s) => ({
              number: s.number,
              label: s.label,
            }))}
            fretCount={pt.activeSession.fretCount}
            inlayFrets={pt.activeSession.inlayFrets}
            notes={recallNotes}
            positions={[]}
            viewMode="position"
            labelMode="hidden"
            activePosition={pt.activeSession.positionIndex}
            viewportFocusRange={{
              min: Math.max(0, pt.activeSession.fretRange.min - 1),
              max: Math.min(
                pt.activeSession.fretCount,
                pt.activeSession.fretRange.max + 1
              ),
            }}
            showPositionBoundaries={false}
            emphasizeRoots={false}
            zoomLevel={1}
            selectedLocations={[]}
            suppressAnswerHints={true}
          />
        </div>
      ) : activeBoard ? (
        <div className="min-w-0 flex-1">
          <Fretboard
            strings={activeBoard.strings}
            fretCount={activeBoard.fretCount}
            inlayFrets={activeBoard.inlayFrets}
            notes={activeBoard.notes}
            positions={activeBoard.positions}
            viewMode="position"
            labelMode={activeBoard.labelMode}
            activePosition={activeBoard.activePosition}
            viewportFocusRange={activeBoard.viewportFocusRange}
            showPositionBoundaries={false}
            emphasizeRoots={pt.mode !== "position_connection"}
            zoomLevel={1}
            selectedLocations={[]}
            suppressAnswerHints={
              pt.mode !== "position_connection" &&
              (pt.patternView?.suppressAnswerHints ?? false)
            }
          />
        </div>
      ) : pt.status === "loading" ? (
        <div className="flex min-h-[16rem] items-center justify-center rounded-lg border border-border bg-surface text-sm text-text-secondary">
          Loading pattern trainer...
        </div>
      ) : null}
    </div>
  );
}
