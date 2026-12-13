export interface Latency {
  ping: number;
  jitter: number;
}

export function summarizeLatency(roundTrips: readonly number[]): Latency {
  return { ping: median(roundTrips), jitter: meanDifference(roundTrips) };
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
