import { useEffect, useState } from "react";
import { Card } from "@shared/ui/Card";
import { type AppSettingsDTO, useSettingsStore } from "@stores/useSettingsStore";
import { AppearanceSection } from "./AppearanceSection";
import { AudioSection } from "./AudioSection";
import { FretboardSection } from "./FretboardSection";
import { PracticeSection } from "./PracticeSection";

function isSettingsEqual(a: AppSettingsDTO, b: AppSettingsDTO): boolean {
  return JSON.stringify(a) === JSON.stringify(b);
}

function hasValidationErrors(draft: AppSettingsDTO): boolean {
  const { fretboard, audio, practice } = draft;
  if (
    !Number.isInteger(fretboard.fretCount) ||
    fretboard.fretCount < 12 ||
    fretboard.fretCount > 24
  ) {
    return true;
  }
  if (
    Number.isNaN(audio.detectionThreshold) ||
    audio.detectionThreshold < -80 ||
    audio.detectionThreshold > -5
  ) {
    return true;
  }
  if (
    Number.isNaN(audio.referenceA4Hz) ||
    audio.referenceA4Hz < 415 ||
    audio.referenceA4Hz > 466
  ) {
    return true;
  }
  if (
    !Number.isInteger(practice.defaultQuestionCount) ||
    practice.defaultQuestionCount < 5 ||
    practice.defaultQuestionCount > 50
  ) {
    return true;
  }
  return false;
}

export function SettingsView() {
  const settings = useSettingsStore((s) => s.settings);
  const tunings = useSettingsStore((s) => s.tunings);
  const loadStatus = useSettingsStore((s) => s.loadStatus);
  const saveStatus = useSettingsStore((s) => s.saveStatus);
  const errorMessage = useSettingsStore((s) => s.errorMessage);
  const loadSettings = useSettingsStore((s) => s.loadSettings);
  const saveSettings = useSettingsStore((s) => s.saveSettings);
  const resetSettings = useSettingsStore((s) => s.resetSettings);
  const clearSaveStatus = useSettingsStore((s) => s.clearSaveStatus);

  const [draft, setDraft] = useState<AppSettingsDTO | null>(null);

  useEffect(() => {
    if (loadStatus === "idle") {
      void loadSettings();
    }
  }, [loadStatus, loadSettings]);

  if (loadStatus === "error") {
    return (
      <div className="mx-auto w-full max-w-4xl p-6">
        <Card title="Unable to Load Settings">
          <div className="flex flex-col gap-4 rounded-md border border-brand-crimson bg-brand-crimson/15 p-4 sm:flex-row sm:items-center sm:justify-between">
            <div className="space-y-1">
              <p className="text-sm font-medium text-text-primary">
                Settings could not be retrieved from local storage.
              </p>
              <p className="text-xs text-text-secondary">
                {errorMessage ?? "Unable to load settings from the backend."}
              </p>
            </div>
            <button
              type="button"
              onClick={() => void loadSettings()}
              className="shrink-0 rounded-md border border-brand-crimson bg-elevated px-3 py-1.5 text-sm font-medium text-text-primary transition-colors hover:bg-brand-crimson/30"
            >
              Retry
            </button>
          </div>
        </Card>
      </div>
    );
  }

  if (!settings || loadStatus === "loading" || loadStatus === "idle") {
    return (
      <div className="mx-auto w-full max-w-4xl p-6">
        <Card title="Settings">
          <p className="text-sm text-text-secondary">Loading preferences...</p>
        </Card>
      </div>
    );
  }

  const current = draft ?? settings;
  const isDirty = draft !== null && !isSettingsEqual(draft, settings);
  const isSaving = saveStatus === "saving";
  const hasErrors = hasValidationErrors(current);

  const updateDraft = (updater: (prev: AppSettingsDTO) => AppSettingsDTO) => {
    if (saveStatus === "saved" || saveStatus === "error") {
      clearSaveStatus();
    }
    setDraft((prev) => updater(prev ?? settings));
  };

  const handleSave = async () => {
    if (!isDirty || hasErrors || isSaving) {
      return;
    }
    const ok = await saveSettings(current);
    if (ok) {
      setDraft(null);
    }
  };

  const handleCancel = () => {
    clearSaveStatus();
    setDraft(null);
  };

  const handleReset = async () => {
    if (isSaving) {
      return;
    }
    const ok = await resetSettings();
    if (ok) {
      setDraft(null);
    }
  };

  return (
    <div className="mx-auto flex w-full max-w-4xl flex-col gap-6 p-6 pb-10">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-sm text-text-secondary">
          Configure fretboard defaults, audio detection thresholds, practice
          options, and interface scaling.
        </p>

        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            disabled={isSaving}
            onClick={() => void handleReset()}
            className="rounded-md border border-border bg-elevated px-3 py-1.5 text-sm font-medium text-text-secondary transition-colors hover:border-text-muted hover:text-text-primary disabled:cursor-not-allowed disabled:opacity-50"
          >
            Reset to Defaults
          </button>
          <button
            type="button"
            disabled={!isDirty || isSaving}
            onClick={handleCancel}
            className="rounded-md border border-border bg-elevated px-3 py-1.5 text-sm font-medium text-text-primary transition-colors hover:bg-surface disabled:cursor-not-allowed disabled:opacity-50"
          >
            Cancel
          </button>
          <button
            type="button"
            disabled={!isDirty || hasErrors || isSaving}
            onClick={() => void handleSave()}
            className="rounded-md border border-brand-orange bg-brand-teal px-3.5 py-1.5 text-sm font-medium text-text-primary transition-colors hover:bg-brand-teal/80 disabled:cursor-not-allowed disabled:border-border disabled:bg-elevated disabled:text-text-muted"
          >
            {isSaving ? "Saving..." : "Save Changes"}
          </button>
        </div>
      </div>

      {saveStatus === "saved" && !isDirty ? (
        <div
          role="status"
          className="rounded-md border border-brand-teal bg-brand-teal/20 px-4 py-2.5 text-sm text-text-primary"
        >
          Settings saved.
        </div>
      ) : null}

      {saveStatus === "error" && errorMessage ? (
        <div
          role="alert"
          className="rounded-md border border-brand-crimson bg-brand-crimson/15 px-4 py-2.5 text-sm text-text-primary"
        >
          {errorMessage}
        </div>
      ) : null}

      <FretboardSection
        value={current.fretboard}
        tunings={tunings}
        onChange={(fretboard) =>
          updateDraft((prev) => ({ ...prev, fretboard }))
        }
      />

      <AudioSection
        value={current.audio}
        savedDeviceId={settings.audio.inputDeviceId}
        onChange={(audio) => updateDraft((prev) => ({ ...prev, audio }))}
      />

      <PracticeSection
        value={current.practice}
        onChange={(practice) => updateDraft((prev) => ({ ...prev, practice }))}
      />

      <AppearanceSection
        value={current.appearance}
        onChange={(appearance) =>
          updateDraft((prev) => ({ ...prev, appearance }))
        }
      />
    </div>
  );
}
