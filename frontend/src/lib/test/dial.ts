export const WIDTH = 500;
export const HEIGHT = 440;

const CENTER = { x: 250, y: 245 };
const RADIUS = 205;
const LABEL_RADIUS = 158;

const START = 135;
const SWEEP = 270;

const MEGABIT = 1e6;

export const marks = [1, 10, 100, 1000, 10_000].map((megabits) => megabits * MEGABIT);

const DECADES = marks.length - 1;

export function fill(bitsPerSecond: number): number {
  const decades = Math.log10(Math.max(bitsPerSecond / MEGABIT, 1));
  return Math.min(decades / DECADES, 1);
}

interface Point {
  x: number;
  y: number;
}

function pointAt(share: number, radius: number): Point {
  const angle = ((START + SWEEP * share) * Math.PI) / 180;
  return {
    x: CENTER.x + radius * Math.cos(angle),
    y: CENTER.y + radius * Math.sin(angle),
  };
}

export function labelPosition(bitsPerSecond: number): Point {
  return pointAt(fill(bitsPerSecond), LABEL_RADIUS);
}

export function arcPath(): string {
  const from = pointAt(0, RADIUS);
  const to = pointAt(1, RADIUS);
  const radius = String(RADIUS);
  return `M${coordinates(from)} A${radius} ${radius} 0 1 1 ${coordinates(to)}`;
}

function coordinates({ x, y }: Point): string {
  return `${x.toFixed(1)} ${y.toFixed(1)}`;
}
