export type FretboardViewMode = "position" | "full";
export type FretboardLabelMode = "note" | "degree" | "hidden";
export type FretboardNoteState =
  | "root"
  | "scale"
  | "selected"
  | "detected"
  | "muted"
  | "target"
  | "correct"
  | "missed"
  | "incorrect";

export type FretboardConnectionRole = "primary" | "adjacent" | "shared";

export interface FretLocationView {
  stringNumber: number;
  fret: number;
}

export interface FretRangeView {
  min: number;
  max: number;
}

export interface StringRangeView {
  min: number;
  max: number;
}

export interface FretboardStringView {
  number: number;
  label: string;
}

export interface FretboardPositionView {
  index: number;
  label: string;
  fretRange: FretRangeView;
  octaveVariants: readonly FretRangeView[];
  locations: readonly FretLocationView[];
}

export interface FretboardNoteView {
  stringNumber: number;
  fret: number;
  midi: number;
  noteName: string;
  octave: number;
  frequencyHz: number;
  degree: string;
  isRoot: boolean;
  state: FretboardNoteState;
  positionId: number;
  connectionRole?: FretboardConnectionRole;
}

export interface DetectedFretMarker {
  stringNumber: number;
  fret: number;
  inScale?: boolean;
  isRoot?: boolean;
  noteName?: string;
  degree?: string;
  hasUnderlyingNote?: boolean;
}

export interface FretboardProps {
  strings: readonly FretboardStringView[];
  fretCount: number;
  inlayFrets: readonly number[];
  notes: readonly FretboardNoteView[];
  positions: readonly FretboardPositionView[];
  viewMode: FretboardViewMode;
  labelMode: FretboardLabelMode;
  activePosition: number;
  viewportFocusRange: FretRangeView;
  showPositionBoundaries: boolean;
  emphasizeRoots: boolean;
  zoomLevel: number;
  selectedLocations: readonly FretLocationView[];
  detectedLocations?: readonly DetectedFretMarker[];
  interactiveGrid?: boolean;
  activeFretRange?: FretRangeView;
  activeStringRange?: StringRangeView;
  suppressAnswerHints?: boolean;
  onNoteClick?: (loc: FretLocationView) => void;
  onClearSelection?: () => void;
  onPositionSelect?: (index: number) => void;
}
