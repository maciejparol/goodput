import type { Measurement } from "./measure/speedtest";

export interface Session {
  signedIn: boolean;
  hasPassword: boolean;
  version: string;
}

export interface Result extends Measurement {
  id: number;
  createdAt: string;
  address: string;
  system: string;
  browser: string;
}

export const PAGE_SIZE = 100;

export class ApiError extends Error {
  override readonly name = "ApiError";

  constructor(
    readonly status: number,
    message: string,
  ) {
    super(message);
  }
}

export function getSession(): Promise<Session> {
  return request("GET", "session");
}

export function signIn(username: string, password: string): Promise<void> {
  return request("POST", "session", { username, password });
}

export function signOut(): Promise<void> {
  return request("DELETE", "session");
}

export function getResults(before?: number): Promise<Result[]> {
  return request("GET", before ? `results?before=${String(before)}` : "results");
}

export function saveResult(measurement: Measurement): Promise<Result> {
  return request("POST", "results", measurement);
}

export function deleteResult(id: number): Promise<void> {
  return request("DELETE", `results/${String(id)}`);
}

export const EXPORT_URL = "api/results.csv";

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const response = await fetch(`api/${path}`, {
    method,
    ...(body !== undefined && {
      body: JSON.stringify(body),
      headers: { "Content-Type": "application/json" },
    }),
  });
  if (!response.ok) {
    throw new ApiError(response.status, (await response.text()).trim());
  }
  return (response.status === 204 ? undefined : await response.json()) as T;
}
