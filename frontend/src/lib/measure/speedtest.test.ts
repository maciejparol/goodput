import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { FakeWorker } from "./fakeWorker";
import type { WorkerMessage } from "./messages";
import { runSpeedTest, type Progress } from "./speedtest";

vi.mock("./ping.worker?worker", () =>
  import("./fakeWorker").then((fake) => fake.workerFor("ping")),
);
vi.mock("./download.worker?worker", () =>
  import("./fakeWorker").then((fake) => fake.workerFor("download")),
);
vi.mock("./upload.worker?worker", () =>
  import("./fakeWorker").then((fake) => fake.workerFor("upload")),
);

beforeEach(() => {
  vi.useFakeTimers();
  vi.stubGlobal("document", { baseURI: "http://localhost/" });
  FakeWorker.started.length = 0;
  FakeWorker.connectMs = 100;
});

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

interface Run {
  outcome: Promise<unknown>;
  progress: Progress[];
  stop: () => void;
}

function start(): Run {
  const progress: Progress[] = [];
  const controller = new AbortController();
  const outcome = runSpeedTest((next) => progress.push(next), controller.signal).catch(
    (error: unknown) => error,
  );
  return {
    outcome,
    progress,
    stop: () => {
      controller.abort();
    },
  };
}

describe("runSpeedTest", () => {
  it("measures one direction after the other", async () => {
    const { outcome, progress } = start();
    await vi.runAllTimersAsync();

    const curves = { speed: curve(4e6), ping: curve(20) };
    expect(await outcome).toEqual({
      download: 4e6,
      upload: 4e6,
      ping: 20,
      jitter: 0,
      downloadPing: 20,
      uploadPing: 20,
      trace: { download: curves, upload: curves },
    });
    expect(
      progress.filter(({ finished }) => finished).map(({ phase }) => phase),
    ).toEqual(["latency", "download", "upload"]);
    expect(FakeWorker.started).toHaveLength(9);
  });

  it("starts measuring only when the first ping is back", async () => {
    FakeWorker.connectMs = 4000;
    const { outcome } = start();
    await vi.runAllTimersAsync();
    expect(await outcome).toMatchObject({ ping: 20 });
  });

  it("gives up on a server that never answers", async () => {
    FakeWorker.connectMs = Infinity;
    const { outcome } = start();
    await vi.runAllTimersAsync();
    expect(await outcome).toMatchObject({ failure: "refused" });
  });

  it("does not take unanswered pings for a ping of zero", async () => {
    const { outcome } = start();
    await vi.advanceTimersByTimeAsync(2550);
    for (const worker of FakeWorker.running("ping")) worker.terminate();
    await vi.runAllTimersAsync();
    expect(await outcome).toMatchObject({ failure: "interrupted" });
  });

  it("does not take a download without data for a speed of zero", async () => {
    const { outcome } = start();
    await vi.advanceTimersByTimeAsync(2000);
    FakeWorker.connectMs = Infinity;
    await vi.runAllTimersAsync();
    expect(await outcome).toMatchObject({ failure: "interrupted" });
  });

  it.each([
    [
      "a stream that fails",
      new MessageEvent("message", { data: failed("busy") }),
      "busy",
    ],
    ["a worker that does not load", new Event("error"), "notLoaded"],
  ])("ends with %s", async (_, event, failure) => {
    const { outcome } = start();
    await vi.advanceTimersByTimeAsync(5000);
    FakeWorker.running("download")[0]?.dispatchEvent(event);

    expect(await outcome).toMatchObject({ failure });
    expect(FakeWorker.running("ping")).toHaveLength(0);
    expect(FakeWorker.running("download")).toHaveLength(0);
  });

  it("ends when it is stopped", async () => {
    const { outcome, stop } = start();
    await vi.advanceTimersByTimeAsync(5000);
    stop();

    expect(await outcome).toMatchObject({ name: "AbortError" });
    expect(FakeWorker.running("download")).toHaveLength(0);
  });
});

function failed(failure: "busy"): WorkerMessage {
  return { kind: "failed", failure };
}

function curve(value: number): unknown {
  return expect.toSatisfy(
    (points: number[]) =>
      points.length >= 38 &&
      points.length <= 40 &&
      points.slice(2).every((point) => point === value),
  );
}
