import type { Sample } from "./throughput";

export type StreamFailure = "refused" | "busy" | "interrupted";

export type WorkerMessage =
  | { kind: "sample"; sample: Sample }
  | { kind: "roundTrip"; ms: number }
  | { kind: "failed"; failure: StreamFailure };

const TRY_AGAIN_LATER = 1013;

export function post(message: WorkerMessage): void {
  postMessage(message);
}

export function openSocket(url: string): WebSocket {
  const socket = new WebSocket(url);
  let opened = false;
  socket.addEventListener("open", () => (opened = true));
  socket.addEventListener("close", ({ code }) => {
    const ended = opened ? "interrupted" : "refused";
    post({ kind: "failed", failure: code === TRY_AGAIN_LATER ? "busy" : ended });
  });
  return socket;
}
