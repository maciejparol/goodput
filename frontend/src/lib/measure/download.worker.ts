import { openSocket, post } from "./messages";

const REPORT_INTERVAL_MS = 100;

addEventListener("message", ({ data: url }: MessageEvent<string>) => {
  const socket = openSocket(url);
  socket.binaryType = "arraybuffer";

  let bytes = 0;
  let reportedAt = -Infinity;
  socket.addEventListener("message", ({ data }: MessageEvent<ArrayBuffer>) => {
    bytes += data.byteLength;
    const at = performance.now();
    if (at - reportedAt < REPORT_INTERVAL_MS) return;
    reportedAt = at;
    post({ kind: "sample", sample: { bytes, at } });
  });
});
