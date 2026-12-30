import { type ReactNode, useEffect, useRef } from "react";
import { computeFocusScrollLeft, type FretboardLayout } from "./geometry";
import type { FretRangeView, FretboardViewMode } from "./types";

interface FretboardViewportProps {
  viewMode: FretboardViewMode;
  activePosition: number;
  viewportFocusRange: FretRangeView;
  zoomLevel: number;
  layout: FretboardLayout;
  children: ReactNode;
}

function prefersReducedMotion(): boolean {
  if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
    return false;
  }
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

export function FretboardViewport({
  viewMode,
  activePosition,
  viewportFocusRange,
  zoomLevel,
  layout,
  children,
}: FretboardViewportProps) {
  const scrollRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    const el = scrollRef.current;
    if (!el || viewMode !== "position") {
      return;
    }

    const left = computeFocusScrollLeft(
      viewportFocusRange,
      el.clientWidth,
      layout
    );
    const behavior: ScrollBehavior = prefersReducedMotion() ? "auto" : "smooth";
    if (typeof el.scrollTo === "function") {
      el.scrollTo({ left, behavior });
    } else {
      el.scrollLeft = left;
    }
  }, [
    viewMode,
    activePosition,
    viewportFocusRange,
    zoomLevel,
    layout,
  ]);

  return (
    <div
      ref={scrollRef}
      data-testid="fretboard-viewport"
      className="relative flex w-full overflow-x-auto rounded-lg border border-border bg-bg"
    >
      {children}
    </div>
  );
}
