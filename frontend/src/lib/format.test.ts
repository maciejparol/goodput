import { describe, expect, it } from "vitest";
import { formatMark, formatMs, formatTime, splitSpeed } from "./format";

describe("splitSpeed", () => {
  it.each([
    [0, "0 Mbps"],
    [512_300, "512 kbps"],
    [19_123_456, "19.1 Mbps"],
    [940_400_000, "940 Mbps"],
    [96_000_000, "96.0 Mbps"],
    [999_600_000, "1.00 Gbps"],
    [2_354_000_000, "2.35 Gbps"],
  ])("shows %d as %s", (bitsPerSecond, text) => {
    const { value, unit } = splitSpeed(bitsPerSecond);
    expect(`${value} ${unit}`).toBe(text);
  });
});

describe("formatMs", () => {
  it("keeps a decimal only where it matters", () => {
    expect(formatMs(0.64)).toBe("0.6 ms");
    expect(formatMs(48.6)).toBe("49 ms");
  });
});

describe("formatMark", () => {
  it("names the unit only where it changes", () => {
    expect([10e6, 1e9, 10e9].map(formatMark)).toEqual(["10", "1 Gbps", "10 Gbps"]);
  });
});

describe("formatTime", () => {
  const now = new Date(2026, 11, 13, 0, 30);

  it.each([
    [new Date(2026, 11, 13, 0, 5), "Today, 12:05"],
    [new Date(2026, 11, 12, 23, 50), "Yesterday, 11:50"],
    [new Date(2026, 9, 2, 9, 0), "October 2, 9:00"],
    [new Date(2025, 11, 13, 9, 0), "December 13, 2025, 9:00"],
  ])("shows %s as %s", (date, text) => {
    expect(formatTime(date.toISOString(), now)).toContain(text);
  });
});
