import { describe, expect, it } from "vitest";
import { ThroughputMeter } from "./throughput";

const MEGABIT_PER_MS = 125;

describe("ThroughputMeter", () => {
  it("measures nothing before two samples", () => {
    const meter = new ThroughputMeter(0);
    expect(meter.result()).toBe(0);
    meter.record(0, { bytes: 1000, at: 10 });
    expect(meter.result()).toBe(0);
    expect(meter.live()).toBe(0);
  });

  it("leaves the warm-up out of the result", () => {
    const meter = new ThroughputMeter(2000);
    meter.record(0, { bytes: 0, at: 0 });
    meter.record(0, { bytes: 10, at: 1000 });
    meter.record(0, { bytes: 20, at: 2000 });
    meter.record(0, { bytes: 20 + 3000 * MEGABIT_PER_MS, at: 5000 });
    expect(meter.result()).toBe(1_000_000);
  });

  it("adds streams up, each on its own clock", () => {
    const meter = new ThroughputMeter(0);
    meter.record(0, { bytes: 0, at: 0 });
    meter.record(1, { bytes: 500, at: 900_000 });
    meter.record(0, { bytes: 1000 * MEGABIT_PER_MS, at: 1000 });
    meter.record(1, { bytes: 500 + 4000 * MEGABIT_PER_MS, at: 902_000 });
    expect(meter.result()).toBe(3_000_000);
  });

  it("counts the time in which a stream has stalled", () => {
    const meter = new ThroughputMeter(0);
    const pageStart = 500_000;
    meter.record(0, { bytes: 0, at: 0 }, pageStart);
    meter.record(0, { bytes: 3000 * MEGABIT_PER_MS, at: 3000 }, pageStart + 3000);
    meter.record(0, { bytes: 4000 * MEGABIT_PER_MS, at: 4000 }, pageStart + 4000);

    expect(meter.live(pageStart + 5500)).toBe(1_000_000);
    expect(meter.result(pageStart + 5500)).toBe(1_000_000);
    expect(meter.live(pageStart + 8000)).toBe(0);
    expect(meter.result(pageStart + 8000)).toBe(500_000);
  });

  it("shows the last second while running", () => {
    const meter = new ThroughputMeter(0);
    meter.record(0, { bytes: 0, at: 0 });
    meter.record(0, { bytes: 9_000_000, at: 4000 });
    meter.record(0, { bytes: 9_000_000 + 1000 * MEGABIT_PER_MS, at: 5000 });
    expect(meter.live()).toBe(1_000_000);
  });
});
