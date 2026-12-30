import { useMemo } from "react";
import { Fretboard, type FretboardNoteView } from "@shared/fretboard";
import { NoteAnswerPicker } from "@shared/ui/NoteAnswerPicker";
import { useFretboardTrainer } from "../hooks/useFretboardTrainer";
import { ExerciseConfigPanel } from "./ExerciseConfigPanel";
import { ExerciseFeedbackBanner } from "./ExerciseFeedbackBanner";
import { ExercisePromptCard } from "./ExercisePromptCard";
import { SessionSummaryCard } from "./SessionSummaryCard";

export function FretboardTrainerView() {
  const ft = useFretboardTrainer();
  const activeQuestion = ft.activeSession?.questions[ft.questionIndex] ?? null;

  const boardNotes = useMemo<FretboardNoteView[]>(() => {
    if (!ft.activeSession || !activeQuestion) return [];

    if (activeQuestion.category === "note_id" && activeQuestion.targetLocation) {
      const target = activeQuestion.targetLocation;
      let state: FretboardNoteView["state"] = "target";
      if (ft.feedback) {
        state = ft.feedback.isCorrect ? "correct" : "incorrect";
      }
      return [
        {
          stringNumber: target.stringNumber,
          fret: target.fret,
          midi: 0,
          noteName: ft.feedback ? ft.feedback.expectedNote : "",
          octave: 0,
          frequencyHz: 0,
          degree: "",
          isRoot: false,
          state,
          positionId: 0,
        },
      ];
    }

    if (!ft.feedback) return [];

    const result: FretboardNoteView[] = [];
    const pushAll = (
      locs: readonly { stringNumber: number; fret: number }[],
      state: FretboardNoteView["state"]
    ) => {
      for (const loc of locs) {
        result.push({
          stringNumber: loc.stringNumber,
          fret: loc.fret,
          midi: 0,
          noteName: "",
          octave: 0,
          frequencyHz: 0,
          degree: "",
          isRoot: false,
          state,
          positionId: 0,
        });
      }
    };
    pushAll(ft.feedback.matchedLocations, "correct");
    pushAll(ft.feedback.missedLocations, "missed");
    pushAll(ft.feedback.incorrectLocations, "incorrect");
    return result;
  }, [ft.activeSession, activeQuestion, ft.feedback]);

  const answeredCount = ft.feedback
    ? ft.feedback.totalAnswered
    : ft.questionIndex;
  const correctCount = ft.feedback ? ft.feedback.correctCount : 0;

  if (ft.summary) {
    return (
      <div className="mx-auto flex w-full max-w-4xl flex-col gap-4 p-5">
        <SessionSummaryCard
          summary={ft.summary}
          onRepeat={ft.repeatSession}
          onNewExercise={ft.resetToConfig}
          onViewDashboard={ft.openDashboard}
        />
      </div>
    );
  }

  if (!ft.activeSession || !activeQuestion) {
    return (
      <div className="mx-auto flex w-full max-w-4xl flex-col gap-4 p-5">
        {ft.errorMessage ? (
          <div
            role="alert"
            className="rounded-lg border border-brand-crimson bg-brand-crimson/15 px-4 py-3 text-sm text-text-primary"
          >
            {ft.errorMessage}
          </div>
        ) : null}
        <ExerciseConfigPanel
          config={ft.config}
          fretCount={ft.fretCount}
          scales={ft.scales}
          rootKeys={ft.rootKeys}
          starting={ft.starting}
          onUpdate={ft.updateConfig}
          onDifficultyChange={ft.updateDifficulty}
          onStart={() => void ft.startExercise()}
        />
      </div>
    );
  }

  const isNoteId = activeQuestion.category === "note_id";
  const isLast = ft.questionIndex >= ft.activeSession.questions.length - 1;

  return (
    <div className="flex h-full min-h-0 w-full flex-col gap-3 p-5">
      {ft.errorMessage ? (
        <div
          role="alert"
          className="rounded-lg border border-brand-crimson bg-brand-crimson/15 px-4 py-2 text-sm text-text-primary"
        >
          {ft.errorMessage}
        </div>
      ) : null}

      <ExercisePromptCard
        questionIndex={ft.questionIndex}
        totalQuestions={ft.activeSession.totalQuestions}
        answeredCount={answeredCount}
        correctCount={correctCount}
        promptText={activeQuestion.promptText}
        tuningName={ft.activeSession.tuningName}
        onAbandon={() => void ft.abandonSession()}
      />

      <div className="min-w-0 flex-1">
        <Fretboard
          strings={ft.activeSession.strings.map((s) => ({
            number: s.number,
            label: s.label,
          }))}
          fretCount={ft.activeSession.fretCount}
          inlayFrets={ft.activeSession.inlayFrets}
          notes={boardNotes}
          positions={[]}
          viewMode="position"
          labelMode="hidden"
          activePosition={0}
          viewportFocusRange={activeQuestion.fretRange}
          showPositionBoundaries={false}
          emphasizeRoots={false}
          zoomLevel={1}
          selectedLocations={isNoteId || ft.feedback ? [] : ft.selectedLocations}
          interactiveGrid={!isNoteId && !ft.feedback}
          activeFretRange={activeQuestion.fretRange}
          activeStringRange={activeQuestion.stringRange}
          suppressAnswerHints={true}
          onNoteClick={isNoteId || ft.feedback ? undefined : ft.toggleLocation}
          onClearSelection={ft.clearLocations}
        />
      </div>

      {/* Answer controls */}
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-border bg-surface px-4 py-3">
        {isNoteId ? (
          <NoteAnswerPicker
            strictSpelling={ft.activeSession.strictSpelling}
            selectedNote={ft.selectedNote}
            disabled={ft.feedback !== null || ft.submitting}
            onSelect={ft.setSelectedNote}
          />
        ) : (
          <div className="flex flex-wrap items-center gap-3 text-sm">
            <span className="rounded border border-border bg-elevated px-2.5 py-1 font-mono text-xs text-text-primary">
              {ft.selectedLocations.length} selected
            </span>
            <button
              type="button"
              disabled={
                ft.feedback !== null || ft.selectedLocations.length === 0
              }
              onClick={ft.clearLocations}
              className="rounded-md border border-border bg-elevated px-3 py-1 text-xs font-medium text-text-secondary hover:text-text-primary disabled:cursor-not-allowed disabled:opacity-50"
            >
              Clear
            </button>
          </div>
        )}

        {!ft.feedback ? (
          <button
            type="button"
            disabled={ft.submitting || (isNoteId && !ft.selectedNote)}
            onClick={() => void ft.submitAnswer()}
            className="shrink-0 rounded-md border border-brand-orange bg-brand-teal px-4 py-2 text-sm font-semibold text-text-primary transition-colors hover:bg-brand-teal/85 disabled:cursor-not-allowed disabled:opacity-50"
          >
            Submit Answer
          </button>
        ) : null}
      </div>

      <ExerciseFeedbackBanner
        feedback={ft.feedback}
        isLastQuestion={isLast}
        submitting={ft.submitting}
        onNext={() => void ft.nextQuestion()}
      />
    </div>
  );
}
