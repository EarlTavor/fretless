import { useState } from "react";
import type { ScaleNoteView } from "@stores/useScaleSelectionStore";

interface ScaleInfoPanelProps {
  rootKey: string;
  scaleName: string;
  formula: string;
  stepPattern: string;
  description: string;
  scaleNotes: readonly ScaleNoteView[];
}

export function ScaleInfoPanel({
  rootKey,
  scaleName,
  formula,
  stepPattern,
  description,
  scaleNotes,
}: ScaleInfoPanelProps) {
  const [expanded, setExpanded] = useState(false);

  return (
    <section className="rounded-lg border border-border bg-surface">
      <button
        type="button"
        aria-expanded={expanded}
        onClick={() => setExpanded((prev) => !prev)}
        className="flex w-full items-center justify-between px-4 py-3 text-left text-sm font-medium text-text-primary transition-colors hover:bg-elevated/60"
      >
        <span>
          Scale Information — {rootKey} {scaleName}
        </span>
        <span aria-hidden="true" className="text-xs text-text-secondary">
          {expanded ? "Hide" : "Show"}
        </span>
      </button>

      {expanded ? (
        <div className="space-y-4 border-t border-border px-4 py-4 text-sm">
          {description ? (
            <p className="text-text-secondary">{description}</p>
          ) : null}

          <dl className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <dt className="text-xs font-medium text-text-muted">Formula</dt>
              <dd className="mt-1 font-medium text-text-primary">{formula}</dd>
            </div>
            <div>
              <dt className="text-xs font-medium text-text-muted">
                Step Pattern
              </dt>
              <dd className="mt-1 font-medium text-text-primary">
                {stepPattern}
              </dd>
            </div>
          </dl>

          <div>
            <h3 className="mb-2 text-xs font-medium text-text-muted">
              Notes &amp; Scale Degrees
            </h3>
            <ul className="flex flex-wrap gap-2">
              {scaleNotes.map((n) => (
                <li
                  key={`${n.name}-${n.degree}`}
                  className={`inline-flex items-center gap-1.5 rounded-md border px-2.5 py-1 text-xs font-medium ${
                    n.isRoot
                      ? "border-brand-orange bg-brand-orange/20 text-text-primary"
                      : "border-border bg-elevated text-text-primary"
                  }`}
                >
                  <span>{n.name}</span>
                  <span className="text-text-secondary">({n.degree})</span>
                </li>
              ))}
            </ul>
          </div>
        </div>
      ) : null}
    </section>
  );
}
