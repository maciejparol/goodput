import { language } from "./i18n";

export interface Quantity {
  value: string;
  unit: string;
}

const perSecond = language === "pl" ? "b/s" : "bps";
const speedUnits = [
  { size: 1e9, unit: `G${perSecond}` },
  { size: 1e6, unit: `M${perSecond}` },
  { size: 1e3, unit: `k${perSecond}` },
] as const;

const threeDigits = new Intl.NumberFormat(language, {
  minimumSignificantDigits: 3,
  maximumSignificantDigits: 3,
});
const oneDecimal = new Intl.NumberFormat(language, {
  minimumFractionDigits: 1,
  maximumFractionDigits: 1,
});
const whole = new Intl.NumberFormat(language, { maximumFractionDigits: 0 });

const DAY_MS = 24 * 60 * 60 * 1000;
const timeOfDay = new Intl.DateTimeFormat(language, { timeStyle: "short" });
const relativeDay = new Intl.RelativeTimeFormat(language, { numeric: "auto" });
const dayOfYear = new Intl.DateTimeFormat(language, { day: "numeric", month: "long" });
const fullDate = new Intl.DateTimeFormat(language, { dateStyle: "long" });

export function splitSpeed(bitsPerSecond: number): Quantity {
  if (bitsPerSecond === 0) return { value: "0", unit: `M${perSecond}` };
  const { size, unit } = speedUnit(bitsPerSecond);
  return { value: threeDigits.format(bitsPerSecond / size), unit };
}

function speedUnit(bitsPerSecond: number): (typeof speedUnits)[number] {
  const rounded = Number(bitsPerSecond.toPrecision(3));
  return speedUnits.find(({ size }) => rounded >= size) ?? speedUnits[2];
}

export function splitMs(ms: number): Quantity {
  return { value: (ms < 10 ? oneDecimal : whole).format(ms), unit: "ms" };
}

export function formatMs(ms: number): string {
  const { value, unit } = splitMs(ms);
  return `${value} ${unit}`;
}

export function formatSpeed(bitsPerSecond: number): string {
  const { value, unit } = splitSpeed(bitsPerSecond);
  return `${value} ${unit}`;
}

export function formatRoundSpeed(bitsPerSecond: number): string {
  const { size, unit } = speedUnit(bitsPerSecond);
  return `${whole.format(bitsPerSecond / size)} ${unit}`;
}

export function formatSeconds(ms: number): string {
  return `${oneDecimal.format(ms / 1000)} s`;
}

export function formatRange(from: number, to: number, total: number): string {
  return `${whole.format(from)}–${whole.format(to)} / ${whole.format(total)}`;
}

export function formatMark(bitsPerSecond: number): string {
  const { size, unit } = speedUnit(bitsPerSecond);
  const value = whole.format(bitsPerSecond / size);
  return bitsPerSecond < 1e9 ? value : `${value} ${unit}`;
}

export function formatTime(time: string, now = new Date()): string {
  const date = new Date(time);
  return `${capitalize(formatDay(date, now))}, ${timeOfDay.format(date)}`;
}

function formatDay(date: Date, now: Date): string {
  const daysAgo = Math.round((startOfDay(now) - startOfDay(date)) / DAY_MS);
  if (daysAgo < 2) return relativeDay.format(-daysAgo, "day");
  return (date.getFullYear() === now.getFullYear() ? dayOfYear : fullDate).format(date);
}

function startOfDay(date: Date): number {
  return new Date(date).setHours(0, 0, 0, 0);
}

function capitalize(text: string): string {
  return text.charAt(0).toLocaleUpperCase(language) + text.slice(1);
}
