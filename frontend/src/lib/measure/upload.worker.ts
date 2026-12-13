import { openSocket, post } from "./messages";

const CHUNK_SIZE = 256 * 1024;
const MIN_QUEUE = CHUNK_SIZE;
const MAX_QUEUE = 16 * 1024 * 1024;

const RANDOM_BLOCK = 65_536;

interface ServerReport {
  bytes: number;
  micros: number;
}

function randomChunk(): Uint8Array<ArrayBuffer> {
  const chunk = new Uint8Array(CHUNK_SIZE);
  for (let start = 0; start < chunk.length; start += RANDOM_BLOCK) {
    crypto.getRandomValues(chunk.subarray(start, start + RANDOM_BLOCK));
  }
  return chunk;
}

function keepSending(socket: WebSocket, chunk: Uint8Array<ArrayBuffer>): void {
  let queue = MIN_QUEUE;
  const refill = (): void => {
    if (socket.readyState !== WebSocket.OPEN) return;
    if (socket.bufferedAmount === 0) queue = Math.min(queue * 2, MAX_QUEUE);
    while (socket.bufferedAmount < queue) socket.send(chunk);
    setTimeout(refill);
  };
  refill();
}

addEventListener("message", ({ data: url }: MessageEvent<string>) => {
  const chunk = randomChunk();
  const socket = openSocket(url);
  socket.addEventListener("open", () => {
    keepSending(socket, chunk);
  });
  socket.addEventListener("message", ({ data }: MessageEvent<string>) => {
    const { bytes, micros } = JSON.parse(data) as ServerReport;
    post({ kind: "sample", sample: { bytes, at: micros / 1000 } });
  });
});
