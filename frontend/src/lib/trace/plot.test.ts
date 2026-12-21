import { describe, expect, it } from "vitest";
import { areaPath, indexAt, linePath, roundUp, type Plot } from "./plot";

const plot: Plot = { width: 400, top: 0, bottom: 100, points: 4, max: 200 };

describe("roundUp", () => {
  it.each([
    [0, 0],
    [1, 1],
    [941e6, 1e9],
    [287e6, 300e6],
    [0.7, 0.8],
    [12, 20],
  ])("puts %d under %d", (value, max) => {
    expect(roundUp(value)).toBeCloseTo(max);
  });
});

describe("paths", () => {
  it("draws each value in the middle of its time", () => {
    expect(linePath([0, 100, 200], plot)).toBe("M50.0 100.0L150.0 50.0L250.0 0.0");
  });

  it("continues where another line ended", () => {
    expect(linePath([200], plot, 3)).toBe("M350.0 0.0");
  });

  it("closes the area at the bottom", () => {
    expect(areaPath([200, 200], plot)).toBe("M50.0 0.0L150.0 0.0L150.0 100L50.0 100Z");
    expect(areaPath([], plot)).toBe("");
  });

  it("stays at the bottom while there is no speed", () => {
    expect(linePath([0], { ...plot, max: 0 })).toBe("M50.0 100.0");
  });
});

describe("indexAt", () => {
  it("finds the value under the pointer", () => {
    expect(indexAt(150, plot, 4)).toBe(1);
    expect(indexAt(390, plot, 2)).toBe(1);
    expect(indexAt(-5, plot, 4)).toBe(0);
  });
});
