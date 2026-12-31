import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { FretlessLogo } from "@shared/ui/FretlessLogo";

describe("FretlessLogo", () => {
  it("renders a decorative SVG by default with a 32x32 viewBox and custom className", () => {
    const { container } = render(<FretlessLogo className="h-7 w-7 shrink-0" />);

    const svg = container.querySelector("svg");
    expect(svg).toBeInTheDocument();
    expect(svg).toHaveAttribute("viewBox", "0 0 32 32");
    expect(svg).toHaveAttribute("aria-hidden", "true");
    expect(svg).not.toHaveAttribute("role", "img");
    expect(svg).toHaveClass("h-7", "w-7", "shrink-0");
  });

  it("renders an accessible image when label is provided", () => {
    render(<FretlessLogo label="Fretless logo" />);

    const img = screen.getByRole("img", { name: "Fretless logo" });
    expect(img.tagName.toLowerCase()).toBe("svg");
    expect(img).not.toHaveAttribute("aria-hidden");
  });

  it("includes the root-note highlight circle and fretboard F geometry", () => {
    const { container } = render(<FretlessLogo />);

    const rootNote = container.querySelector('circle[fill="#fb8b24"]');
    expect(rootNote).toBeInTheDocument();

    const scaleNote = container.querySelector('circle[fill="#0f4c5c"]');
    expect(scaleNote).toBeInTheDocument();

    const rects = container.querySelectorAll("rect");
    expect(rects.length).toBeGreaterThanOrEqual(4);
  });
});
