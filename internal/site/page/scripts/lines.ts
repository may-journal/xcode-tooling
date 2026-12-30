// Draws the lines of the map over the screens the style has laid out.
import { all, asHtml, make, map, narrow, need, setAll } from './dom.ts';
import { DOWN, LEFT, betweenScreens, drawn, fromTrunk, outline, stretch } from './geometry.ts';
import type { Place, Stretch } from './geometry.ts';
import { NAMES } from './names.ts';

const SVG = 'http://www.w3.org/2000/svg';
/** A line grows by this many pixels each millisecond. */
const SPEED = 1.5;
/** The ink follows the pencil by this many milliseconds. */
const BEHIND = 260;
const PAD = 8;

/** How long after a line starts its pencil reaches the end, by the line. */
export const arrivals = new WeakMap<Element, number>();

/** The screen a node hangs from, or null for one in the first row. */
export function above(node: HTMLElement): HTMLElement | null {
  return asHtml(node.closest('.tree__branches')?.parentElement?.querySelector(':scope > .node'));
}

/** One shape of a drawing, with everything it is drawn by. */
function shape(kind: string, values: Record<string, string | number>): SVGElement {
  const made = document.createElementNS(SVG, kind);
  for (const [name, value] of Object.entries(values)) made.setAttribute(name, String(value));
  return made;
}

function drawing({ path, dot }: Stretch, box: number[], ink: boolean): SVGElement {
  const [, , width = 0, height = 0] = box;
  const svg = shape('svg', { width, height, viewBox: box.join(' '), 'aria-hidden': 'true' });
  svg.classList.add('stretch__drawing');
  const line = shape('path', { d: path });
  line.classList.add('stretch__path');
  svg.append(line);
  if (dot) {
    const end = shape('circle', { cx: dot[0], cy: dot[1], r: ink ? 5.5 : 4 });
    end.classList.add('stretch__dot');
    svg.append(end);
  }
  return svg;
}

/** One stretch under a cover that slides off it, and how long that takes. */
function covered(one: Stretch, wait: number, ink: boolean): { cover: HTMLElement; time: number } {
  const [x1, y1, x2, y2] = one.box;
  const [left, top] = [Math.min(x1, x2) - PAD, Math.min(y1, y2) - PAD];
  const [wide, high] = [Math.abs(x2 - x1) + 2 * PAD, Math.abs(y2 - y1) + 2 * PAD];
  const time = Math.max(160, Math.min(1000, (one.way === DOWN ? high : wide) / SPEED));
  const cover = make(`stretch stretch--${one.way}`);
  setAll(cover, {
    x: `${left}px`,
    y: `${top}px`,
    w: `${wide}px`,
    h: `${high}px`,
    time: `${time}ms`,
    late: `${wait}ms`,
  });
  cover.append(drawing(one, [left, top, wide, high], ink));
  return { cover, time };
}

function layer(
  stretches: Stretch[],
  ink: boolean,
  late: number
): { held: HTMLElement; arrives: number } {
  const held = make(`line__layer line__layer--${ink ? 'ink' : 'pencil'}`);
  let wait = late;
  for (const one of stretches) {
    const { cover, time } = covered(one, wait, ink);
    held.append(cover);
    wait += time;
  }
  return { held, arrives: wait };
}

/** A line under its covers. A screen with no picture yet is only ever in pencil. */
function lineOf(stretches: Stretch[], inked: boolean, late = 0): HTMLElement {
  const line = make('line is-off');
  const pencil = layer(stretches, false, late);
  line.append(pencil.held);
  if (inked) line.append(layer(stretches, true, late + BEHIND).held);
  arrivals.set(line, pencil.arrives);
  return line;
}

function placeOf(node: HTMLElement, origin: DOMRect): Place {
  const box = node.getBoundingClientRect();
  const picture = need('.node__picture', node).getBoundingClientRect();
  return {
    left: box.left - origin.left,
    top: box.top - origin.top,
    outer: narrow.matches ? picture.width : box.width,
    height: narrow.matches ? picture.height : box.height,
  };
}

/** What stays the same for every part of one device's map. */
interface Sheet {
  origin: DOMRect;
  trunk: number;
  radius: number;
  held: HTMLElement;
}

/** Draws the lines to every screen of one part, and returns where they leave the trunk. */
function drawPart(sheet: Sheet, part: HTMLElement): number {
  const tree = need('.tree', part).getBoundingClientRect();
  const top = tree.top - sheet.origin.top;
  let leaves = top + 26 - sheet.radius;
  for (const node of all(`${NAMES.node}:not(${NAMES.lone})`, part)) {
    const [up, to] = [above(node), placeOf(node, sheet.origin)];
    // A row under the first has less room over it, so its line runs as close as one between two screens.
    const bus = node.classList.contains('row-0') ? top + 26 : to.top - 104;
    if (!up) leaves = Math.max(leaves, bus - sheet.radius);
    const from = up && placeOf(up, sheet.origin);
    const line = lineOf(stretchesTo(sheet, from, to, bus), !node.querySelector('.frame--blank'));
    line.dataset.line = node.dataset.screen;
    sheet.held.append(line);
    if (narrow.matches && !up) leaves = to.top + 36;
  }
  return leaves;
}

function stretchesTo(sheet: Sheet, from: Place | null, to: Place, bus: number): Stretch[] {
  if (narrow.matches) return outline(sheet.trunk, from, to);
  return from ? betweenScreens(from, to) : fromTrunk(sheet.trunk, bus, to, sheet.radius);
}

/** The first line leaves the device in the opening, underlines the title, and turns down the page. */
function opening({ origin, trunk, radius }: Sheet, device: string): Stretch {
  const frame = need(`.hero__screen[data-device="${device}"]`).getBoundingClientRect();
  const title = need('.hero__title').getBoundingClientRect();
  const under = narrow.matches
    ? frame.top + frame.height * 0.86 - origin.top
    : title.bottom + 22 - origin.top;
  const leaves = frame.left + 6 - origin.left;
  const line = drawn({
    from: leaves,
    to: trunk + radius,
    still: under,
    across: true,
    much: narrow.matches ? 0.6 : 1.5,
  });
  const turn = `Q${trunk} ${under} ${trunk} ${under + radius}`;
  return {
    ...stretch(LEFT, [leaves, under], line + turn, [trunk, under + radius]),
    box: [leaves, under - 3, trunk, under + radius],
  };
}

/** A piece of the trunk, with a mark over the room it takes, so it draws itself as the reader gets there. */
function trunkPiece(stretches: Stretch[], from: number, to: number, late: number): HTMLElement {
  const piece = lineOf(stretches, true, late);
  piece.classList.add('line--trunk');
  const mark = make('line__mark');
  setAll(mark, { from: `${from}px`, reach: `${to - from}px` });
  piece.append(mark);
  return piece;
}

/** Draws every line of one device's map, in place of the ones that were there. */
export function drawLines(device: string): void {
  document.querySelector('.lines')?.remove();
  const held = make('lines');
  const origin = map.getBoundingClientRect();
  const words = need('.hero__words').getBoundingClientRect();
  const sheet: Sheet = {
    origin,
    trunk: narrow.matches ? 26 : words.left - origin.left,
    radius: narrow.matches ? 20 : 30,
    held,
  };
  let from = 0;
  for (const [place, part] of all(
    `.device[data-device="${device}"] .part:not(.part--alone)`
  ).entries()) {
    const first = place === 0 ? opening(sheet, device) : null;
    const start = first?.box[3] ?? from;
    const reached = drawPart(sheet, part);
    const down = stretch(
      DOWN,
      [sheet.trunk, start],
      drawn({ from: start, to: reached, still: sheet.trunk, across: false, much: 0.8 }),
      [sheet.trunk, reached]
    );
    const piece = trunkPiece(first ? [first, down] : [down], from, reached, place === 0 ? 350 : 0);
    piece.dataset.part = String(place);
    held.append(piece);
    from = reached;
  }
  need('.hero').after(held);
}
