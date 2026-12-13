import { describe, expect, it } from "vitest";
import { summarizeLatency } from "./latency";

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
