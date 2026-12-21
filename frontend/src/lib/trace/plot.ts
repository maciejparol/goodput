export interface Plot {
  width: number;
  top: number;
  bottom: number;
  points: number;
  max: number;
}

const STEPS = [1, 2, 3, 4, 5, 6, 8, 10];

export function roundUp(value: number): number {
  if (value <= 0) return 0;
  const decade = 10 ** Math.floor(Math.log10(value));
  return (STEPS.find((step) => step * decade >= value) ?? 10) * decade;
}

export function xOf(index: number, { width, points }: Plot): number {
  return ((index + 0.5) * width) / points;
}

export function yOf(value: number, { top, bottom, max }: Plot): number {
  if (max === 0) return bottom;
  return bottom - Math.min(value / max, 1) * (bottom - top);
}

export function linePath(values: readonly number[], plot: Plot, first = 0): string {
  return values
    .map((value, index) => {
      const x = xOf(first + index, plot).toFixed(1);
      return `${index === 0 ? "M" : "L"}${x} ${yOf(value, plot).toFixed(1)}`;
    })
    .join("");
}

export function areaPath(values: readonly number[], plot: Plot, first = 0): string {
  if (values.length === 0) return "";
  const start = xOf(first, plot).toFixed(1);
  const end = xOf(first + values.length - 1, plot).toFixed(1);
  const bottom = String(plot.bottom);
  return `${linePath(values, plot, first)}L${end} ${bottom}L${start} ${bottom}Z`;
}

export function indexAt(x: number, { width, points }: Plot, length: number): number {
  const index = Math.floor((x / width) * points);
  return Math.max(0, Math.min(index, length - 1));
}
