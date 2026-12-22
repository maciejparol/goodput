import { describe, expect, it } from "vitest";
import cases from "../../../../internal/speedtest/testdata/cases.json";
import { pingCurve, summarizeLatency } from "./latency";

describe("latency, as measured from a terminal too", () => {
  it.each(cases.latency)("$name", ({ roundTrips, from, interval, ...expected }) => {
    const { ping, jitter } = summarizeLatency(roundTrips.map(({ ms }) => ms));
    expect(ping).toBeCloseTo(expected.ping, 6);
    expect(jitter).toBeCloseTo(expected.jitter, 6);
    expect(pingCurve(roundTrips, from, interval)).toEqual(expected.curve);
  });
});
