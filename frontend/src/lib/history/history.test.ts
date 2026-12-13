import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { PAGE_SIZE, type Result } from "../api";
import { History } from "./history.svelte";

const NEWEST = 250;

function results(newest: number): Pick<Result, "id">[] {
  const length = Math.min(newest, PAGE_SIZE);
  return Array.from({ length }, (_, index) => ({ id: newest - index }));
}

function ids(history: History): number[] {
  return history.results.map(({ id }) => id);
}

function serve(newest: number): void {
  vi.stubGlobal("fetch", (path: string) => {
    const before = /before=(\d+)/.exec(path)?.[1];
    return Promise.resolve(
      Response.json(results(before ? Number(before) - 1 : newest)),
    );
  });
}

beforeEach(() => {
  serve(NEWEST);
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("History", () => {
  it("goes back page by page", async () => {
    const history = new History();
    await history.load();
    await history.loadOlder();
    expect(history.hasOlder).toBe(true);
    await history.loadOlder();
    expect(ids(history)).toEqual(Array.from({ length: NEWEST }, (_, i) => NEWEST - i));
    expect(history.hasOlder).toBe(false);
  });

  it("shows older results once, also after a double click", async () => {
    const history = new History();
    await history.load();
    await Promise.all([history.loadOlder(), history.loadOlder()]);
    expect(ids(history)).toHaveLength(2 * PAGE_SIZE);
    expect(new Set(ids(history)).size).toBe(2 * PAGE_SIZE);
  });

  it("leaves no gap when a new result comes before the older ones", async () => {
    const history = new History();
    await history.load();

    let answer: (response: Response) => void = () => undefined;
    const slow = new Promise<Response>((resolve) => (answer = resolve));
    vi.stubGlobal("fetch", () => slow);
    const older = history.loadOlder();

    serve(NEWEST + 1);
    await history.load();
    answer(Response.json(results(NEWEST - PAGE_SIZE)));
    await older;
    expect(ids(history)).toEqual(results(NEWEST + 1).map(({ id }) => id));
  });

  it.each([
    [204, "deleted now"],
    [404, "deleted before"],
  ])("drops a result on %d, %s", async (status) => {
    const history = new History();
    await history.load();
    const [first] = history.results;
    if (!first) throw new Error("nothing loaded");

    vi.stubGlobal("fetch", () => Promise.resolve(new Response(null, { status })));
    await history.remove(first);
    expect(ids(history)).not.toContain(first.id);
  });

  it("keeps a result the server could not delete", async () => {
    const history = new History();
    await history.load();
    const [first] = history.results;
    if (!first) throw new Error("nothing loaded");

    vi.stubGlobal("fetch", () => Promise.resolve(new Response(null, { status: 500 })));
    await expect(history.remove(first)).rejects.toThrow();
    expect(ids(history)).toContain(first.id);
  });
});
