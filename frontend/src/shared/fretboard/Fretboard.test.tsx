import { fireEvent, render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { Fretboard } from "./Fretboard";
import type {
  DetectedFretMarker,
  FretboardNoteView,
  FretboardPositionView,
  FretboardProps,
  FretboardStringView,
} from "./types";

const STRINGS: readonly FretboardStringView[] = [
  { number: 1, label: "e" },
  { number: 2, label: "B" },
  { number: 3, label: "G" },
  { number: 4, label: "D" },
  { number: 5, label: "A" },
  { number: 6, label: "E" },
];

const NOTES: readonly FretboardNoteView[] = [
  {
    stringNumber: 6,
    fret: 5,
    midi: 45,
    noteName: "A",
    octave: 2,
    frequencyHz: 110,
    degree: "1",
    isRoot: true,
    state: "root",
    positionId: 1,
  },
  {
    stringNumber: 6,
    fret: 8,
    midi: 48,
    noteName: "C",
    octave: 3,
    frequencyHz: 130.81,
    degree: "b3",
    isRoot: false,
    state: "scale",
    positionId: 1,
  },
  {
    stringNumber: 4,
    fret: 7,
    midi: 57,
    noteName: "A",
    octave: 3,
    frequencyHz: 220,
    degree: "1",
    isRoot: true,
    state: "root",
    positionId: 1,
  },
  {
    stringNumber: 1,
    fret: 12,
    midi: 76,
    noteName: "E",
    octave: 5,
    frequencyHz: 659.25,
    degree: "5",
    isRoot: false,
    state: "muted",
    positionId: 0,
  },
];

const POSITIONS: readonly FretboardPositionView[] = [
  {
    index: 1,
    label: "Position 1",
    fretRange: { min: 5, max: 8 },
    octaveVariants: [{ min: 17, max: 20 }],
    locations: [
      { stringNumber: 6, fret: 5 },
      { stringNumber: 6, fret: 8 },
      { stringNumber: 4, fret: 7 },
    ],
  },
  {
    index: 2,
    label: "Position 2",
    fretRange: { min: 7, max: 10 },
    octaveVariants: [],
    locations: [{ stringNumber: 6, fret: 8 }],
  },
  {
    index: 4,
    label: "Position 4",
    fretRange: { min: 12, max: 15 },
    octaveVariants: [{ min: 0, max: 3 }],
    locations: [],
  },
];

function baseProps(overrides: Partial<FretboardProps> = {}): FretboardProps {
  return {
    strings: STRINGS,
    fretCount: 22,
    inlayFrets: [3, 5, 7, 9, 12, 15, 17, 19, 21],
    notes: NOTES,
    positions: POSITIONS,
    viewMode: "full",
    labelMode: "note",
    activePosition: 1,
    viewportFocusRange: { min: 0, max: 22 },
    showPositionBoundaries: true,
    emphasizeRoots: true,
    zoomLevel: 1.0,
    selectedLocations: [],
    ...overrides,
  };
}

describe("Fretboard", () => {
  beforeEach(() => {
    Object.defineProperty(HTMLElement.prototype, "scrollTo", {
      configurable: true,
      writable: true,
      value: vi.fn(),
    });
    Object.defineProperty(HTMLElement.prototype, "clientWidth", {
      configurable: true,
      get: () => 680,
    });
    Object.defineProperty(window, "matchMedia", {
      configurable: true,
      writable: true,
      value: vi.fn().mockImplementation(() => ({
        matches: false,
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
      })),
    });
  });

  it("renders sticky string labels, inlays including double 12th fret, and root vs scale markers", () => {
    const { container } = render(<Fretboard {...baseProps()} />);

    const labelColumn = screen.getByTestId("fretboard-string-labels");
    for (const s of STRINGS) {
      expect(labelColumn).toHaveTextContent(s.label);
    }

    expect(container.querySelectorAll('[data-testid^="inlay-dot-3-"]')).toHaveLength(1);
    expect(container.querySelectorAll('[data-testid^="inlay-dot-12-"]')).toHaveLength(2);

    const rootBtn = screen.getByRole("button", {
      name: /A2, root, scale degree 1, String 6, Fret 5/i,
    });
    const scaleBtn = screen.getByRole("button", {
      name: /C3, scale degree b3, String 6, Fret 8/i,
    });
    expect(rootBtn).toHaveAttribute("data-note-state", "root");
    expect(scaleBtn).toHaveAttribute("data-note-state", "scale");
  });

  it("switches labelMode between note names, scale degrees, and hidden while preserving aria-label", () => {
    const { rerender } = render(<Fretboard {...baseProps({ labelMode: "note" })} />);

    const target = () =>
      screen.getByRole("button", {
        name: /C3, scale degree b3, String 6, Fret 8/i,
      });

    expect(target()).toHaveTextContent("C");

    rerender(<Fretboard {...baseProps({ labelMode: "degree" })} />);
    expect(target()).toHaveTextContent("b3");

    rerender(<Fretboard {...baseProps({ labelMode: "hidden" })} />);
    expect(target()).toHaveTextContent("");
    expect(target()).toHaveAttribute(
      "aria-label",
      "C3, scale degree b3, String 6, Fret 8"
    );
  });

  it("auto-focuses Position View viewport and respects prefers-reduced-motion", () => {
    const scrollSpy = HTMLElement.prototype.scrollTo as ReturnType<typeof vi.fn>;
    const { rerender } = render(
      <Fretboard
        {...baseProps({
          viewMode: "position",
          activePosition: 1,
          viewportFocusRange: { min: 4, max: 9 },
        })}
      />
    );

    expect(scrollSpy).toHaveBeenCalledWith(
      expect.objectContaining({ behavior: "smooth" })
    );

    scrollSpy.mockClear();
    window.matchMedia = vi.fn().mockImplementation(() => ({
      matches: true,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    }));

    rerender(
      <Fretboard
        {...baseProps({
          viewMode: "position",
          activePosition: 4,
          viewportFocusRange: { min: 11, max: 16 },
        })}
      />
    );

    expect(scrollSpy).toHaveBeenCalledWith(
      expect.objectContaining({ behavior: "auto" })
    );
  });

  it("renders Full View brackets, selected tint band, dashed octave variants, and handles click", () => {
    const onPositionSelect = vi.fn();
    render(
      <Fretboard
        {...baseProps({
          viewMode: "full",
          activePosition: 4,
          showPositionBoundaries: true,
          onPositionSelect,
        })}
      />
    );

    expect(screen.getByTestId("position-tint-4")).toBeInTheDocument();
    expect(screen.getByTestId("position-octave-4-0")).toHaveAttribute(
      "stroke-dasharray"
    );

    fireEvent.click(screen.getByRole("button", { name: /Select Position 2/i }));
    expect(onPositionSelect).toHaveBeenCalledWith(2);
  });

  it("supports controlled selection, keyboard Enter/Space/Escape, and hover tooltip", () => {
    const onNoteClick = vi.fn();
    const onClearSelection = vi.fn();

    render(
      <Fretboard
        {...baseProps({
          selectedLocations: [{ stringNumber: 4, fret: 7 }],
          onNoteClick,
          onClearSelection,
        })}
      />
    );

    const selected = screen.getByRole("button", {
      name: /A3, root, scale degree 1, String 4, Fret 7/i,
    });
    expect(selected).toHaveAttribute("aria-pressed", "true");

    fireEvent.focus(selected);
    expect(screen.getByRole("tooltip")).toHaveTextContent("A3");
    expect(screen.getByRole("tooltip")).toHaveTextContent("String 4 · Fret 7");

    fireEvent.keyDown(selected, { key: "Enter" });
    expect(onNoteClick).toHaveBeenCalledWith({ stringNumber: 4, fret: 7 });

    fireEvent.keyDown(selected, { key: " " });
    expect(onNoteClick).toHaveBeenCalledTimes(2);

    fireEvent.keyDown(selected, { key: "Escape" });
    expect(onClearSelection).toHaveBeenCalledTimes(1);
  });

  it("isolates high-frequency detectedLocations updates from static neck, position, and note layers", () => {
    const onNoteClick = vi.fn();
    const onClearSelection = vi.fn();
    const onPositionSelect = vi.fn();
    const selectedLocations = [] as const;
    const props = baseProps({
      onNoteClick,
      onClearSelection,
      onPositionSelect,
      selectedLocations,
      detectedLocations: [] as readonly DetectedFretMarker[],
    });

    const { rerender, container } = render(<Fretboard {...props} />);
    const neckNode = container.querySelector('[data-testid="fretboard-neck-layer"]');
    const posNode = container.querySelector('[data-testid="fretboard-position-layer"]');
    const notesNode = container.querySelector('[data-testid="fretboard-notes-layer"]');

    expect(neckNode).toBeInTheDocument();
    expect(posNode).toBeInTheDocument();
    expect(notesNode).toBeInTheDocument();

    const neckSpy = vi.fn();
    const posSpy = vi.fn();
    const notesSpy = vi.fn();
    const observer = new MutationObserver((mutations) => {
      for (const m of mutations) {
        if (neckNode?.contains(m.target)) neckSpy();
        if (posNode?.contains(m.target)) posSpy();
        if (notesNode?.contains(m.target)) notesSpy();
      }
    });
    observer.observe(container, { subtree: true, childList: true, attributes: true });

    rerender(
      <Fretboard
        {...props}
        detectedLocations={[{ stringNumber: 4, fret: 7, inScale: true, isRoot: true }]}
      />
    );

    expect(screen.getByTestId("detected-marker-4-7")).toBeInTheDocument();
    expect(neckSpy).not.toHaveBeenCalled();
    expect(posSpy).not.toHaveBeenCalled();
    expect(notesSpy).not.toHaveBeenCalled();
    observer.disconnect();
  });
});
