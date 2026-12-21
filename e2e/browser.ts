import { spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtemp } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { setTimeout as wait } from "node:timers/promises";
import { chromium } from "playwright";

const DEBUGGING = "http://127.0.0.1:9222";
const MAX_TRIES = 50;

const signal = AbortSignal.timeout(90_000);

const [url] = process.argv.slice(2);
if (!url) throw new Error("usage: node browser.ts <url>");

async function runTest(): Promise<string> {
  const deadline = Date.now() + 60_000;
  const poll = async <T>(find: () => T | null | Promise<T | null>): Promise<T> => {
    while (Date.now() < deadline) {
      const found = await find();
      if (found) return found;
      await new Promise((resolve) => setTimeout(resolve, 200));
    }
    throw new Error(`timed out; the page says: ${document.body.innerText}`);
  };
  (await poll(() => document.querySelector<HTMLElement>("button.start"))).click();
  const result = await poll(async () => {
    const response = await fetch("api/results");
    const { results } = (await response.json()) as { results: unknown[] };
    return results[0];
  });
  return JSON.stringify(result);
}

async function pageDebugger(address: string): Promise<string> {
  for (;;) {
    signal.throwIfAborted();
    try {
      const response = await fetch(`${DEBUGGING}/json`, { signal });
      const targets = (await response.json()) as {
        type: string;
        url: string;
        webSocketDebuggerUrl: string;
      }[];
      const page = targets.find(
        (target) => target.type === "page" && target.url.startsWith(address),
      );
      if (page) return page.webSocketDebuggerUrl;
    } catch {}
    await wait(100);
  }
}

interface Evaluation {
  result?: { result: { value: string }; exceptionDetails?: unknown };
  error?: { message: string };
}

async function evaluate(debuggerUrl: string, expression: string): Promise<string> {
  const socket = new WebSocket(debuggerUrl);
  await once(socket, "open", { signal });
  const params = { expression, awaitPromise: true, returnByValue: true };
  for (let id = 1; ; id++) {
    socket.send(JSON.stringify({ id, method: "Runtime.evaluate", params }));
    const [reply] = (await once(socket, "message", { signal })) as [
      MessageEvent<string>,
    ];
    const { result, error } = JSON.parse(reply.data) as Evaluation;
    if (result?.exceptionDetails) throw new Error(JSON.stringify(result));
    if (result) return result.result.value;
    if (id === MAX_TRIES) throw new Error(`Chromium: ${error?.message ?? reply.data}`);
    await wait(100);
  }
}

const browser = spawn(
  chromium.executablePath(),
  [
    "--headless",
    "--no-sandbox",
    "--ignore-certificate-errors",
    "--remote-debugging-port=9222",
    `--user-data-dir=${await mkdtemp(join(tmpdir(), "goodput-"))}`,
    url,
  ],
  { stdio: "ignore" },
);
try {
  console.log(await evaluate(await pageDebugger(url), `(${runTest.toString()})()`));
} finally {
  browser.kill();
}
