import { execFile } from "node:child_process";
import { promisify } from "node:util";

interface Speeds {
  download: number;
  upload: number;
}

interface Result extends Speeds {
  downloadPing: number;
  uploadPing: number;
}

interface Target {
  service: string;
  url: string;
}

const targets: Target[] = [
  { service: "goodput", url: "http://goodput:8080" },
  { service: "traefik", url: "https://traefik" },
  { service: "nginx", url: "https://nginx" },
  { service: "caddy", url: "https://caddy" },
  { service: "haproxy", url: "https://haproxy" },
];

const links: Speeds[] = [
  { download: 20, upload: 5 },
  { download: 100, upload: 20 },
  { download: 900, upload: 300 },
];

const TOLERANCE = 0.05;
const TOLERANCE_MEGABITS = 0.1;

const QUEUE_MS = 50;
const PING_TOLERANCE = 0.2;
const PING_TOLERANCE_MS = 10;

const UPLOAD_SECONDS = { from: -9, to: -1 };
const DOWNLOAD_SECONDS = { from: -19.5, to: -11.5 };

const run = promisify(execFile);

async function compose(...args: string[]): Promise<string> {
  const { stdout } = await run("docker", ["compose", ...args], {
    cwd: import.meta.dirname,
    maxBuffer: 16 * 1024 * 1024,
  });
  return stdout;
}

function shell(service: string, script: string): Promise<string> {
  return compose("exec", "-T", service, "sh", "-euc", script);
}

function burstKilobytes(megabits: number): number {
  return Math.max(32, megabits);
}

async function limit(from: string, to: string, megabits: number): Promise<void> {
  const burst = burstKilobytes(megabits);
  await shell(
    `${from}-net`,
    `address=$(getent ahostsv4 ${to} | awk 'NR == 1 { print $1 }')
     device=$(ip -o route get "$address" | sed 's/.* dev \\([^ ]*\\).*/\\1/')
     tc qdisc replace dev "$device" root tbf rate ${megabits}mbit burst ${burst}kb latency ${QUEUE_MS}ms`,
  );
}

async function iperf(service: string): Promise<Speeds> {
  const measure = async (...flags: string[]): Promise<number> => {
    await shell(`${service}-net`, "iperf3 --server --one-off --daemon");
    const output = await shell(
      "browser-net",
      `iperf3 --client ${service} --time 8 --omit 2 --parallel 4 --json ${flags.join(" ")}`,
    );
    const report = JSON.parse(output) as {
      end: { sum_received: { bits_per_second: number } };
    };
    return report.end.sum_received.bits_per_second / 1e6;
  };
  return { upload: await measure(), download: await measure("--reverse") };
}

interface Pings {
  download: number;
  upload: number;
}

async function withPing(
  service: string,
  test: () => Promise<Result>,
): Promise<[Result, Pings]> {
  const log = "/tmp/ping.log";
  await shell(
    "browser-net",
    `ping -D -i 0.1 ${service} > ${log} 2>&1 & echo $! > /tmp/ping.pid`,
  );
  const result = await test();
  const output = await shell(
    "browser-net",
    `date +%s.%N; kill "$(cat /tmp/ping.pid)"; cat ${log}`,
  );
  const finishedAt = parseFloat(output);
  const replies = [...output.matchAll(/^\[([\d.]+)\].* time=([\d.]+) ms/gm)].map(
    ([, at, ms]) => ({ at: Number(at) - finishedAt, ms: Number(ms) }),
  );
  const during = ({ from, to }: { from: number; to: number }): number =>
    median(replies.filter(({ at }) => at >= from && at <= to).map(({ ms }) => ms));
  return [
    result,
    { download: during(DOWNLOAD_SECONDS), upload: during(UPLOAD_SECONDS) },
  ];
}

function median(values: number[]): number {
  const middle = values.toSorted((a, b) => a - b)[Math.floor(values.length / 2)];
  if (middle === undefined) throw new Error("ping got no replies");
  return middle;
}

async function goodput(url: string): Promise<Result> {
  return inMegabits(await compose("exec", "-T", "browser", "node", "browser.ts", url));
}

async function terminal(url: string): Promise<Result> {
  return inMegabits(
    await compose("exec", "-T", "terminal", "/goodput", "test", "--json", url),
  );
}

function inMegabits(output: string): Result {
  const result = JSON.parse(output) as Result;
  return {
    ...result,
    download: result.download / 1e6,
    upload: result.upload / 1e6,
  };
}

function print(
  name: string,
  [measured, pings]: [Result, Pings],
  reference: Speeds,
): void {
  console.log(
    name.padEnd(8),
    `down ${compare(measured.download, reference.download)}`.padEnd(34),
    checkPing(measured.downloadPing, pings.download).padEnd(20),
    `up ${compare(measured.upload, reference.upload)}`.padEnd(34),
    checkPing(measured.uploadPing, pings.upload),
  );
}

function compare(measured: number, reference: number): string {
  const difference = measured / reference - 1;
  const tolerance = TOLERANCE + TOLERANCE_MEGABITS / reference;
  if (Math.abs(difference) > tolerance) process.exitCode = 1;
  const sign = difference < 0 ? "-" : "+";
  const percent = (Math.abs(difference) * 100).toFixed(1);
  return `${measured.toFixed(1)} vs ${reference.toFixed(1)} (${sign}${percent}%)`;
}

function checkPing(measured: number, reference: number): string {
  const tolerance = PING_TOLERANCE_MS + PING_TOLERANCE * reference;
  if (Math.abs(measured - reference) > tolerance) process.exitCode = 1;
  return `ping ${measured.toFixed(0)} vs ${reference.toFixed(0)} ms`;
}

try {
  await compose("up", "--detach", "--build", "--wait");
  for (const link of links) {
    console.log(
      `\n${link.download} down / ${link.upload} up Mbps: goodput vs iperf3 and ping`,
    );
    for (const { service, url } of targets) {
      await limit(service, "browser", link.download);
      await limit("browser", service, link.upload);
      const reference = await iperf(service);
      print(service, await withPing(service, () => goodput(url)), reference);
      if (service === "goodput") {
        print("terminal", await withPing(service, () => terminal(url)), reference);
      }
    }
  }
} finally {
  await compose("down", "--volumes", "--rmi", "local");
}
