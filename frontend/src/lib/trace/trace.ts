export interface Curves {
  speed: number[];
  ping: number[];
}

export interface Trace {
  download: Curves;
  upload: Curves;
}

export const TRACE_INTERVAL_MS = 250;
