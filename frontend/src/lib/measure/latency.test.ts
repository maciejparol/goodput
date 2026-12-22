import { describe, expect, it } from "vitest";
import cases from "../../../../internal/speedtest/testdata/cases.json";
import { pingCurve, pingDelay, summarizeLatency } from "./latency";

describe("latency, as measured from a terminal too", () => {
  it.each(cases.latency)("$name", ({ roundTrips, from, interval, ...expected }) => {
    const { ping, jitter } = summarizeLatency(roundTrips.map(({ ms }) => ms));
    expect(ping).toBeCloseTo(expected.ping, 6);
    expect(jitter).toBeCloseTo(expected.jitter, 6);
    expect(pingCurve(roundTrips, from, interval)).toEqual(expected.curve);
  });
});

describe("pingDelay", () => {
  it("varies, so that pings do not fall into step with the queue", () => {
    expect([0, 0.5, 1].map((random) => pingDelay(random))).toEqual([25, 50, 75]);
    expect(new Set(Array.from({ length: 20 }, () => pingDelay())).size).toBeGreaterThan(
      1,
    );
  });
});
