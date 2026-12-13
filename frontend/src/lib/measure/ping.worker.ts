import { openSocket, post } from "./messages";

const INTERVAL_MS = 50;

addEventListener("message", ({ data: url }: MessageEvent<string>) => {
  const socket = openSocket(url);

  let sentAt = 0;
  const ping = (): void => {
    if (socket.readyState !== WebSocket.OPEN) return;
    sentAt = performance.now();
    socket.send("ping");
  };
  socket.addEventListener("open", ping);
  socket.addEventListener("message", () => {
    post({ kind: "roundTrip", ms: performance.now() - sentAt });
    setTimeout(ping, INTERVAL_MS);
  });
});
