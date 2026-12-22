export interface Latency {
  ping: number;
  jitter: number;
}

export interface RoundTrip {
  at: number;
  ms: number;
}

const PING_INTERVAL_MS = 50;

export function pingDelay(random = Math.random()): number {
  return PING_INTERVAL_MS * (0.5 + random);
}

export function summarizeLatency(roundTrips: readonly number[]): Latency {
  return { ping: median(roundTrips), jitter: meanDifference(roundTrips) };
}

export function pingCurve(
  roundTrips: readonly RoundTrip[],
  from: number,
  intervalMs: number,
): number[] {
  const curve: number[] = [];
  let waiting = 0;
  let index = 0;
  let times: number[] = [];
  const close = (): void => {
    if (times.length === 0) return;
    const ping = Math.round(median(times) * 10) / 10;
    while (waiting <= index) {
      curve.push(ping);
      waiting++;
    }
    times = [];
  };
  for (const { at, ms } of roundTrips) {
    const next = Math.floor((at - from) / intervalMs);
    if (next !== index) close();
    index = next;
    times.push(ms);
  }
  close();
  return curve;
}

function median(values: readonly number[]): number {
  if (values.length === 0) return 0;
  const sorted = values.toSorted((a, b) => a - b);
  const middle = Math.floor(sorted.length / 2);
  const upper = sorted[middle] ?? 0;
  if (sorted.length % 2 === 1) return upper;
  return ((sorted[middle - 1] ?? 0) + upper) / 2;
}

function meanDifference(values: readonly number[]): number {
  if (values.length < 2) return 0;
  let total = 0;
  let previous = values[0] ?? 0;
  for (const value of values.slice(1)) {
    total += Math.abs(value - previous);
    previous = value;
  }
  return total / (values.length - 1);
}
