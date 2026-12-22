import { TRACE_INTERVAL_MS, type Curves, type Trace } from "../trace/trace";
import DownloadWorker from "./download.worker?worker";
import { pingCurve, summarizeLatency, type Latency, type RoundTrip } from "./latency";
import type { StreamFailure, WorkerMessage } from "./messages";
import PingWorker from "./ping.worker?worker";
import { ThroughputMeter } from "./throughput";
import UploadWorker from "./upload.worker?worker";

export type Phase = "latency" | "download" | "upload";
type Direction = Exclude<Phase, "latency">;

export interface Measurement {
  download: number;
  upload: number;
  ping: number;
  jitter: number;
  downloadPing: number;
  uploadPing: number;
}

export interface FinishedTest extends Measurement {
  trace: Trace;
}

export interface Progress {
  phase: Phase;
  finished: boolean;
  speed: number;
  ping: number;
  trace: Partial<Trace>;
}

export type TestFailure = StreamFailure | "notLoaded";

export class SpeedTestError extends Error {
  override readonly name = "SpeedTestError";

  constructor(readonly failure: TestFailure) {
    super(`the test failed: ${failure}`);
  }
}

const CONNECT_MS = 10_000;
const LATENCY_MS = 2500;
export const THROUGHPUT_MS = 10_000;
export const WARMUP_MS = 2000;
const STREAMS = 4;

const SETTLE_MS = 500;
const PROGRESS_INTERVAL_MS = 100;

const LIVE_PINGS = 5;

const TRACE_POINTS = THROUGHPUT_MS / TRACE_INTERVAL_MS;

const workers: Record<Direction, new () => Worker> = {
  download: DownloadWorker,
  upload: UploadWorker,
};

export async function runSpeedTest(
  onProgress: (progress: Progress) => void,
  signal: AbortSignal,
): Promise<FinishedTest> {
  const test = new SpeedTest(onProgress, signal);
  try {
    return await test.run();
  } finally {
    test.stop();
  }
}

class SpeedTest {
  readonly #onProgress: (progress: Progress) => void;
  readonly #trace: Partial<Trace> = {};
  readonly #failure = new AbortController();
  readonly #signal: AbortSignal;
  readonly #running = new Set<Worker>();
  #roundTrips: RoundTrip[] = [];

  constructor(onProgress: (progress: Progress) => void, signal: AbortSignal) {
    this.#onProgress = onProgress;
    this.#signal = AbortSignal.any([signal, this.#failure.signal]);
  }

  async run(): Promise<FinishedTest> {
    await this.#startPinging();
    const idle = await this.#latency();
    const download = await this.#throughput("download");
    await wait(SETTLE_MS, this.#signal);
    const upload = await this.#throughput("upload");
    return {
      download: download.speed,
      upload: upload.speed,
      ping: idle.ping,
      jitter: idle.jitter,
      downloadPing: download.latency.ping,
      uploadPing: upload.latency.ping,
      trace: { download: download.curves, upload: upload.curves },
    };
  }

  stop(): void {
    for (const worker of this.#running) worker.terminate();
    this.#running.clear();
  }

  async #startPinging(): Promise<void> {
    this.#start(PingWorker, "ping", (message) => {
      if (message.kind === "roundTrip") {
        this.#roundTrips.push({ at: performance.now(), ms: message.ms });
      }
    });
    this.#report({ phase: "latency", finished: false, speed: 0, ping: 0 });
    const start = performance.now();
    while (this.#roundTrips.length === 0) {
      if (performance.now() - start > CONNECT_MS) throw new SpeedTestError("refused");
      await wait(PROGRESS_INTERVAL_MS, this.#signal);
    }
  }

  async #latency(): Promise<Latency> {
    await this.#during("latency", LATENCY_MS, () => 0);
    const latency = summarizeLatency(times(this.#roundTrips));
    this.#report({
      phase: "latency",
      finished: true,
      speed: 0,
      ping: latency.ping,
    });
    return latency;
  }

  async #throughput(
    direction: Direction,
  ): Promise<{ speed: number; latency: Latency; curves: Curves }> {
    const meter = new ThroughputMeter(WARMUP_MS);
    const streams = Array.from({ length: STREAMS }, (_, stream) =>
      this.#start(workers[direction], direction, (message) => {
        if (message.kind === "sample") meter.record(stream, message.sample);
      }),
    );
    this.#roundTrips = [];
    const start = performance.now();
    const curves = (): Curves => ({
      speed: meter.curve(start, TRACE_INTERVAL_MS).slice(0, TRACE_POINTS),
      ping: pingCurve(this.#roundTrips, start, TRACE_INTERVAL_MS).slice(
        0,
        TRACE_POINTS,
      ),
    });
    await this.#during(direction, THROUGHPUT_MS, () => {
      this.#trace[direction] = curves();
      return meter.live();
    });

    for (const worker of streams) {
      worker.terminate();
      this.#running.delete(worker);
    }
    const speed = meter.result();
    if (this.#roundTrips.length === 0 || speed === 0) {
      throw new SpeedTestError("interrupted");
    }
    const finished = curves();
    this.#trace[direction] = finished;
    const latency = summarizeLatency(times(this.#roundTrips));
    this.#report({ phase: direction, finished: true, speed, ping: latency.ping });
    return { speed, latency, curves: finished };
  }

  async #during(phase: Phase, duration: number, speed: () => number): Promise<void> {
    const start = performance.now();
    while (performance.now() - start < duration) {
      const { ping } = summarizeLatency(times(this.#roundTrips.slice(-LIVE_PINGS)));
      this.#report({ phase, finished: false, speed: speed(), ping });
      await wait(PROGRESS_INTERVAL_MS, this.#signal);
    }
  }

  #report(progress: Omit<Progress, "trace">): void {
    this.#onProgress({ ...progress, trace: { ...this.#trace } });
  }

  #start(
    WorkerClass: new () => Worker,
    endpoint: string,
    onMessage: (message: WorkerMessage) => void,
  ): Worker {
    const worker = new WorkerClass();
    worker.addEventListener("message", ({ data }: MessageEvent<WorkerMessage>) => {
      if (data.kind === "failed") this.#fail(data.failure);
      else onMessage(data);
    });
    worker.addEventListener("error", () => {
      this.#fail("notLoaded");
    });
    worker.postMessage(streamUrl(endpoint));
    this.#running.add(worker);
    return worker;
  }

  #fail(failure: TestFailure): void {
    this.#failure.abort(new SpeedTestError(failure));
  }
}

function times(roundTrips: readonly RoundTrip[]): number[] {
  return roundTrips.map(({ ms }) => ms);
}

function streamUrl(endpoint: string): string {
  const url = new URL(`api/measure/${endpoint}`, document.baseURI);
  url.protocol = url.protocol.replace("http", "ws");
  return url.href;
}

function wait(ms: number, signal: AbortSignal): Promise<void> {
  return new Promise((resolve, reject) => {
    const abort = (): void => {
      clearTimeout(timer);
      reject(signal.reason as Error);
    };
    const timer = setTimeout(() => {
      signal.removeEventListener("abort", abort);
      resolve();
    }, ms);
    if (signal.aborted) abort();
    else signal.addEventListener("abort", abort, { once: true });
  });
}
