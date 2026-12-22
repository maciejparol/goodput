import { pingDelay } from "./latency";
import { openSocket, post } from "./messages";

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
    setTimeout(ping, pingDelay());
  });
});
