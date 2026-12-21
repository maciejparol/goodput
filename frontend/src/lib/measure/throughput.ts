export interface Sample {
  bytes: number;
  at: number;
}

interface Stream {
  samples: Sample[];
  startedAt: number;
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
    const known = this.#streams.get(stream);
    const samples = known?.samples ?? [];
    samples.push(sample);
    this.#streams.set(stream, {
      samples,
      startedAt: known?.startedAt ?? now,
      heardAt: now,
    });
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

  curve(from: number, intervalMs: number, now = performance.now()): number[] {
    const streams = [...this.#streams.values()];
    const end = Math.min(now, ...streams.map((stream) => knownUntil(stream, now)));
    const length = Math.max(0, Math.floor((end - from) / intervalMs));
    const bytes = Array.from({ length: length + 1 }, (_, index) =>
      streams.reduce(
        (sum, stream) => sum + bytesBy(stream, from + index * intervalMs),
        0,
      ),
    );
    return bytes
      .slice(1)
      .map((total, index) =>
        Math.round(((total - (bytes[index] ?? 0)) * 8 * 1000) / intervalMs),
      );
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

function knownUntil({ samples, startedAt, heardAt }: Stream, now: number): number {
  if (now - heardAt > STALLED_MS) return now;
  return startedAt + (samples.at(-1)?.at ?? 0) - (samples[0]?.at ?? 0);
}

function bytesBy({ samples, startedAt }: Stream, time: number): number {
  const at = time - startedAt + (samples[0]?.at ?? 0);
  const next = samples.findIndex((sample) => sample.at > at);
  if (next === 0) return samples[0]?.bytes ?? 0;
  const from = samples.at(next === -1 ? -1 : next - 1);
  const to = samples[next];
  if (!from || !to) return from?.bytes ?? 0;
  return from.bytes + ((to.bytes - from.bytes) * (at - from.at)) / (to.at - from.at);
}

function bitsPerSecond(
  from: Sample | undefined,
  to: Sample | undefined,
  stalledMs = 0,
): number {
  if (!from || !to || to.at <= from.at) return 0;
  return ((to.bytes - from.bytes) * 8 * 1000) / (to.at - from.at + stalledMs);
}
