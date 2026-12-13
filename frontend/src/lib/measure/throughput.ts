export interface Sample {
  bytes: number;
  at: number;
}

interface Stream {
  samples: Sample[];
  heardAt: number;
}

const LIVE_WINDOW_MS = 1000;

const STALLED_MS = 2000;

export class ThroughputMeter {
  readonly #warmupMs: number;
  readonly #streams = new Map<number, Stream>();

  constructor(warmupMs: number) {
    this.#warmupMs = warmupMs;
  }

  record(stream: number, sample: Sample, now = performance.now()): void {
    const samples = this.#streams.get(stream)?.samples ?? [];
    samples.push(sample);
    this.#streams.set(stream, { samples, heardAt: now });
  }

  live(now = performance.now()): number {
    return this.#sum(now, (samples, stalledMs) => {
      if (stalledMs > 0) return 0;
      const last = samples.at(-1);
      const start = (last?.at ?? 0) - LIVE_WINDOW_MS;
      return bitsPerSecond(
        samples.find(({ at }) => at >= start),
        last,
      );
    });
  }

  result(now = performance.now()): number {
    return this.#sum(now, (samples, stalledMs) => {
      const start = (samples[0]?.at ?? 0) + this.#warmupMs;
      return bitsPerSecond(
        samples.find(({ at }) => at >= start),
        samples.at(-1),
        stalledMs,
      );
    });
  }

  #sum(now: number, speed: (samples: Sample[], stalledMs: number) => number): number {
    let total = 0;
    for (const { samples, heardAt } of this.#streams.values()) {
      const quietMs = now - heardAt;
      total += speed(samples, quietMs > STALLED_MS ? quietMs : 0);
    }
    return total;
  }
}

function bitsPerSecond(
  from: Sample | undefined,
  to: Sample | undefined,
  stalledMs = 0,
): number {
  if (!from || !to || to.at <= from.at) return 0;
  return ((to.bytes - from.bytes) * 8 * 1000) / (to.at - from.at + stalledMs);
}
