import { describe, expect, it } from "vitest";
import cases from "../../../../internal/speedtest/testdata/cases.json";
import { ThroughputMeter } from "./throughput";

const MEGABIT_PER_MS = 125;

describe("throughput, as measured from a terminal too", () => {
  it.each(cases.throughput)("$name", ({ warmup, now, samples, speed, curve }) => {
    const meter = new ThroughputMeter(warmup);
    for (const { stream, bytes, at, now: heardAt } of samples) {
      meter.record(stream, { bytes, at }, heardAt);
    }
    expect(meter.result(now)).toBeCloseTo(speed, 6);
    if (curve) {
      expect(meter.curve(curve.from, curve.interval, now)).toEqual(curve.speeds);
    }
  });
});

describe("the live speed", () => {
  it("is zero before two samples", () => {
    const meter = new ThroughputMeter(0);
    expect(meter.live()).toBe(0);
    meter.record(0, { bytes: 1000, at: 10 });
    expect(meter.live()).toBe(0);
  });

  it("covers the last second", () => {
    const meter = new ThroughputMeter(0);
    meter.record(0, { bytes: 0, at: 0 });
    meter.record(0, { bytes: 9_000_000, at: 4000 });
    meter.record(0, { bytes: 9_000_000 + 1000 * MEGABIT_PER_MS, at: 5000 });
    expect(meter.live()).toBe(1_000_000);
  });

  it("is zero when a stream has stalled", () => {
    const meter = new ThroughputMeter(0);
    meter.record(0, { bytes: 0, at: 0 }, 0);
    meter.record(0, { bytes: 3000 * MEGABIT_PER_MS, at: 3000 }, 3000);
    meter.record(0, { bytes: 4000 * MEGABIT_PER_MS, at: 4000 }, 4000);
    expect(meter.live(5500)).toBe(1_000_000);
    expect(meter.live(8000)).toBe(0);
  });
});
