import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { NoteAnswerPicker } from "./NoteAnswerPicker";

describe("NoteAnswerPicker", () => {
  it("renders 12 canonical buttons when strictSpelling is false and invokes onSelect", async () => {
    const user = userEvent.setup();
    const onSelect = vi.fn();

    render(
      <NoteAnswerPicker
        strictSpelling={false}
        selectedNote="A"
        onSelect={onSelect}
      />
    );

    const buttons = screen.getAllByRole("button");
    expect(buttons).toHaveLength(12);
    expect(screen.getByRole("button", { name: "A" })).toHaveAttribute(
      "aria-pressed",
      "true"
    );

    await user.click(screen.getByRole("button", { name: "F#" }));
    expect(onSelect).toHaveBeenCalledWith("F#");
  });

  it("renders enharmonic sharp and flat choices when strictSpelling is true", async () => {
    const user = userEvent.setup();
    const onSelect = vi.fn();

    render(
      <NoteAnswerPicker
        strictSpelling={true}
        selectedNote=""
        onSelect={onSelect}
      />
    );

    expect(screen.getByRole("button", { name: "A#" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Bb" })).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Bb" }));
    expect(onSelect).toHaveBeenCalledWith("Bb");
  });

  it("includes all 7 sharp and 7 flat enharmonic spellings in strict mode without double flats by default", async () => {
    const user = userEvent.setup();
    const onSelect = vi.fn();

    render(
      <NoteAnswerPicker
        strictSpelling={true}
        selectedNote=""
        onSelect={onSelect}
      />
    );

    for (const note of ["C#", "D#", "E#", "F#", "G#", "A#", "B#"]) {
      expect(screen.getByRole("button", { name: note })).toBeInTheDocument();
    }
    for (const note of ["Cb", "Db", "Eb", "Fb", "Gb", "Ab", "Bb"]) {
      expect(screen.getByRole("button", { name: note })).toBeInTheDocument();
    }
    expect(screen.queryByRole("button", { name: "Bbb" })).not.toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "E#" }));
    expect(onSelect).toHaveBeenCalledWith("E#");

    await user.click(screen.getByRole("button", { name: "Cb" }));
    expect(onSelect).toHaveBeenCalledWith("Cb");
  });

  it("renders double-flat enharmonic spellings when allowDoubleAccidentals is true", async () => {
    const user = userEvent.setup();
    const onSelect = vi.fn();

    render(
      <NoteAnswerPicker
        strictSpelling={true}
        allowDoubleAccidentals={true}
        selectedNote=""
        onSelect={onSelect}
      />
    );

    for (const note of ["Cbb", "Dbb", "Ebb", "Fbb", "Gbb", "Abb", "Bbb"]) {
      expect(screen.getByRole("button", { name: note })).toBeInTheDocument();
    }

    await user.click(screen.getByRole("button", { name: "Bbb" }));
    expect(onSelect).toHaveBeenCalledWith("Bbb");
  });
});
