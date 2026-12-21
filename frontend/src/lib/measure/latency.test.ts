import { describe, expect, it } from "vitest";
import { pingCurve, summarizeLatency } from "./latency";

describe("summarizeLatency", () => {
  it("takes the median, so one slow reply does not move it", () => {
    expect(summarizeLatency([2, 1, 90, 3, 2]).ping).toBe(2);
    expect(summarizeLatency([1, 2, 3, 4]).ping).toBe(2.5);
  });

  it("averages how much consecutive round trips differ", () => {
    expect(summarizeLatency([1, 4, 2]).jitter).toBe(2.5);
    expect(summarizeLatency([5, 5, 5]).jitter).toBe(0);
  });

  it("is zero without samples", () => {
    expect(summarizeLatency([])).toEqual({ ping: 0, jitter: 0 });
  });
});

describe("pingCurve", () => {
  it("takes the median of every interval", () => {
    const roundTrips = [
      { at: 1010, ms: 2 },
      { at: 1050, ms: 90 },
      { at: 1090, ms: 3 },
      { at: 1150, ms: 7.04 },
    ];
    expect(pingCurve(roundTrips, 1000, 100)).toEqual([3, 7]);
  });

  it("fills the time spent waiting with the reply that ended it", () => {
    const roundTrips = [
      { at: 50, ms: 5 },
      { at: 350, ms: 300 },
    ];
    expect(pingCurve(roundTrips, 0, 100)).toEqual([5, 300, 300, 300]);
  });

  it("is empty before the first reply", () => {
    expect(pingCurve([], 0, 100)).toEqual([]);
  });
});
