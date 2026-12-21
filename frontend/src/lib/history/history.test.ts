import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { PAGE_SIZE } from "../api";
import { History } from "./history.svelte";

let stored: number[];

function fill(count: number): void {
  stored = Array.from({ length: count }, (_, index) => count - index);
}

function answer(path: string, method: string): Response {
  if (method === "DELETE") {
    const id = Number(path.split("/").at(-1));
    const found = stored.includes(id);
    stored = stored.filter((other) => other !== id);
    return new Response(null, { status: found ? 204 : 404 });
  }
  const before = Number(/before=(\d+)/.exec(path)?.[1] ?? Infinity);
  const results = stored.filter((id) => id < before).slice(0, PAGE_SIZE);
  return Response.json({
    results: results.map((id) => ({ id })),
    total: stored.length,
  });
}

function ids(history: History): number[] {
  return history.results.map(({ id }) => id);
}

async function opened(): Promise<History> {
  const history = new History();
  await history.load();
  return history;
}

beforeEach(() => {
  fill(2 * PAGE_SIZE + 1);
  vi.stubGlobal("fetch", (path: string, { method }: RequestInit) =>
    Promise.resolve(answer(path, method ?? "GET")),
  );
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("History", () => {
  it("goes to older results and back", async () => {
    const history = await opened();
    const newest = ids(history);
    expect(history.hasNewer).toBe(false);

    await history.showOlder();
    await history.showOlder();
    expect(ids(history)).toEqual([1]);
    expect(history.skipped).toBe(2 * PAGE_SIZE);
    expect(history.hasOlder).toBe(false);

    await history.showNewer();
    await history.showNewer();
    expect(ids(history)).toEqual(newest);
  });

  it("offers nothing older after a full last page", async () => {
    fill(PAGE_SIZE);
    expect((await opened()).hasOlder).toBe(false);
  });

  it("turns one page on a double click", async () => {
    const history = await opened();
    await Promise.all([history.showOlder(), history.showOlder()]);
    expect(history.skipped).toBe(PAGE_SIZE);
  });

  it("shows a new result instead of a page that comes late", async () => {
    const history = await opened();
    let respond: (response: Response) => void = () => undefined;
    const slow = new Promise<Response>((resolve) => (respond = resolve));
    const quick = fetch;
    vi.stubGlobal("fetch", () => slow);
    const older = history.showOlder();

    vi.stubGlobal("fetch", quick);
    const added = 2 * PAGE_SIZE + 2;
    stored.unshift(added);
    await history.load();
    respond(Response.json({ results: [{ id: 1 }], total: 1 }));
    await older;
    expect(ids(history)[0]).toBe(added);
  });

  it("fills the page after a result is deleted", async () => {
    const history = await opened();
    const [first] = history.results;
    if (!first) throw new Error("nothing loaded");
    await history.remove(first);
    expect(ids(history)).toHaveLength(PAGE_SIZE);
    expect(ids(history)).not.toContain(first.id);
  });

  it("drops a result that was deleted before", async () => {
    const history = await opened();
    const [first] = history.results;
    if (!first) throw new Error("nothing loaded");
    stored.shift();
    await history.remove(first);
    expect(ids(history)).not.toContain(first.id);
  });

  it("goes back when the last page becomes empty", async () => {
    const history = await opened();
    await history.showOlder();
    await history.showOlder();
    const [last] = history.results;
    if (!last) throw new Error("nothing loaded");
    await history.remove(last);
    expect(history.skipped).toBe(PAGE_SIZE);
    expect(ids(history)).toHaveLength(PAGE_SIZE);
  });

  it("keeps a result the server could not delete", async () => {
    const history = await opened();
    const [first] = history.results;
    if (!first) throw new Error("nothing loaded");
    vi.stubGlobal("fetch", () => Promise.resolve(new Response(null, { status: 500 })));
    await expect(history.remove(first)).rejects.toThrow();
    expect(ids(history)).toContain(first.id);
  });
});
