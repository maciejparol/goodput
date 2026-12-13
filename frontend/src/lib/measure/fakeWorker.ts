import type { WorkerMessage } from "./messages";

export class FakeWorker extends EventTarget {
  static readonly started: FakeWorker[] = [];
  static connectMs = 100;

  #timer: ReturnType<typeof setInterval> | undefined;

  constructor(readonly endpoint: string) {
    super();
    FakeWorker.started.push(this);
  }

  static running(endpoint: string): FakeWorker[] {
    return FakeWorker.started.filter(
      (worker) => worker.endpoint === endpoint && worker.#timer !== undefined,
    );
  }

  postMessage(): void {
    const connectedAt = performance.now() + FakeWorker.connectMs;
    this.#timer = setInterval(() => {
      const at = performance.now() - connectedAt;
      if (at < 0) return;
      this.#send(
        this.endpoint === "ping"
          ? { kind: "roundTrip", ms: 20 }
          : { kind: "sample", sample: { bytes: at * 125, at } },
      );
    }, 100);
  }

  terminate(): void {
    clearInterval(this.#timer);
    this.#timer = undefined;
  }

  #send(data: WorkerMessage): void {
    this.dispatchEvent(new MessageEvent("message", { data }));
  }
}

export function workerFor(endpoint: string): { default: new () => FakeWorker } {
  return {
    default: class extends FakeWorker {
      constructor() {
        super(endpoint);
      }
    },
  };
}
