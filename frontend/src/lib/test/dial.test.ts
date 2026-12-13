import { describe, expect, it } from "vitest";
import { arcPath, fill, labelPosition } from "./dial";

describe("fill", () => {
  it.each([
    [0, 0],
    [1e6, 0],
    [100e6, 0.5],
    [10e9, 1],
    [40e9, 1],
  ])("fills the dial for %d bps to %d", (speed, share) => {
    expect(fill(speed)).toBe(share);
  });
});

describe("geometry", () => {
  it("puts the middle of the scale at the top", () => {
    const { x, y } = labelPosition(100e6);
    expect(x).toBeCloseTo(250);
    expect(y).toBeCloseTo(87);
  });

  it("draws the arc evenly around the vertical axis", () => {
    expect(arcPath()).toBe("M105.0 390.0 A205 205 0 1 1 395.0 390.0");
  });
});
