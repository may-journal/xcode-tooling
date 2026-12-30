// Where the lines run: each is a few stretches, and each stretch is a path that looks drawn by a steady hand.

export const DOWN = 'down';
export const RIGHT = 'right';
export const LEFT = 'left';
export type Direction = typeof DOWN | typeof RIGHT | typeof LEFT;
export type Point = [x: number, y: number];
export type Box = [x1: number, y1: number, x2: number, y2: number];

export interface Stretch {
  /** The way it is uncovered. */
  way: Direction;
  path: string;
  box: Box;
  dot?: Point;
}

/** A straight run between two places, along one axis. */
interface Run {
  from: number;
  to: number;
  /** Where it is on the other axis. */
  still: number;
  across: boolean;
  /** How far it strays, where 1 is usual. */
  much?: number;
}

const wave = (at: number, much: number): number =>
  much * (1.7 * Math.sin(at / 83) + 0.9 * Math.sin(at / 37 + 1.3));
const short = (value: number): string => value.toFixed(1);

function points({ from, to, still, across, much = 1 }: Run): Point[] {
  const steps = Math.max(1, Math.round(Math.abs(to - from) / 22));
  return Array.from({ length: steps + 1 }, (_, step): Point => {
    const at = from + ((to - from) * step) / steps;
    // It starts and ends true, so that two stretches meet.
    const off = still + wave(at, much) * Math.min(1, Math.min(step, steps - step) / 2);
    return across ? [at, off] : [off, at];
  });
}

/** A soft line through points along a run. */
export function drawn(run: Run): string {
  const all = points(run);
  return all
    .slice(1)
    .map(([x, y], place) => {
      const next = all[place + 2];
      if (!next) return `L${short(x)} ${short(y)}`;
      return `Q${short(x)} ${short(y)} ${short((x + next[0]) / 2)} ${short((y + next[1]) / 2)}`;
    })
    .join('');
}

export function stretch(
  way: Direction,
  start: Point,
  path: string,
  end: Point,
  dot?: Point
): Stretch {
  return {
    way,
    path: `M${short(start[0])} ${short(start[1])}${path}`,
    box: [...start, ...end],
    dot,
  };
}

/** A screen on the map: its box, and the box of the one it hangs from. */
export interface Place {
  left: number;
  top: number;
  /** How wide the device is, without the words beside it. */
  outer: number;
  /** How high the device and its title are, or the device alone on a narrow screen. */
  height: number;
}

/** From the trunk along a bus, then down to a screen of the first row. */
export function fromTrunk(trunk: number, bus: number, to: Place, radius: number): Stretch[] {
  const middle = to.left + to.outer / 2;
  const over = to.top - 14;
  return [
    stretch(
      RIGHT,
      [trunk, bus - radius],
      `Q${trunk} ${bus} ${trunk + radius} ${bus}${drawn({ from: trunk + radius, to: middle - radius, still: bus, across: true })}`,
      [middle - radius, bus + 2]
    ),
    stretch(
      DOWN,
      [middle - radius, bus],
      `Q${middle} ${bus} ${middle} ${bus + radius}${drawn({ from: bus + radius, to: over, still: middle, across: false, much: 0.6 })}`,
      [middle, over],
      [middle, over]
    ),
  ];
}

/** From under one screen to over the next, straight down or round two corners. */
export function betweenScreens(up: Place, to: Place): Stretch[] {
  const stem = up.left + up.outer / 2;
  const middle = to.left + to.outer / 2;
  const begin = up.top + up.height + 12;
  const over = to.top - 14;
  const side = Math.sign(Math.round(middle - stem));
  if (side === 0) {
    const path = drawn({ from: begin, to: over, still: stem, across: false, much: 0.8 });
    return [stretch(DOWN, [stem, begin], path, [stem, over], [stem, over])];
  }
  const [bus, bend] = [to.top - 104, 24];
  const [near, far] = [stem + side * bend, middle - side * bend];
  return [
    stretch(
      DOWN,
      [stem, begin],
      drawn({ from: begin, to: bus - bend, still: stem, across: false, much: 0.5 }),
      [stem, bus - bend]
    ),
    stretch(
      side > 0 ? RIGHT : LEFT,
      [stem, bus - bend],
      `Q${stem} ${bus} ${near} ${bus}${drawn({ from: near, to: far, still: bus, across: true })}`,
      [far, bus + 2]
    ),
    stretch(
      DOWN,
      [far, bus],
      `Q${middle} ${bus} ${middle} ${bus + bend}${drawn({ from: bus + bend, to: over, still: middle, across: false, much: 0.5 })}`,
      [middle, over],
      [middle, over]
    ),
  ];
}

/** On a narrow screen, down a rail and round to the side of a screen. */
export function outline(trunk: number, up: Place | null, to: Place): Stretch[] {
  const rail = up ? up.left + 12 : trunk;
  const turn = to.top + 52;
  const end = to.left - 7;
  const across =
    to.left - rail > 26
      ? drawn({ from: rail + 12, to: end, still: turn, across: true, much: 0.4 })
      : `L${end} ${turn}`;
  const branch = stretch(
    RIGHT,
    [rail, turn - 16],
    `Q${rail} ${turn} ${rail + 12} ${turn}${across}`,
    [end, turn],
    [end, turn]
  );
  if (!up) return [branch];
  const begin = up.top + up.height + 8;
  return [
    stretch(
      DOWN,
      [rail, begin],
      drawn({ from: begin, to: turn - 16, still: rail, across: false, much: 0.5 }),
      [rail, turn - 16]
    ),
    branch,
  ];
}
