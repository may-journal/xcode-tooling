// Brings one branch forward while the reader points at it, and sends the others back to pencil.
import { all, asHtml, map } from './dom.ts';
import { above } from './lines.ts';
import { NAMES } from './names.ts';

let resting: ReturnType<typeof setTimeout> | undefined;

/** The addresses of a screen, the ones above it and the ones below it. */
export function branchOf(node: HTMLElement): Set<string> {
  const branch = new Set<string>();
  for (let up: HTMLElement | null = node; up; up = above(up)) branch.add(up.dataset.screen ?? '');
  for (const below of all(NAMES.node, node.parentElement ?? node))
    branch.add(below.dataset.screen ?? '');
  return branch;
}

function bring(node: HTMLElement | null): void {
  map.classList.toggle('has-focus', node !== null);
  if (!node) return;
  const branch = branchOf(node);
  const device = document.documentElement.dataset.shown;
  for (const item of all(NAMES.placed, map)) {
    const first = item.matches('.hero__screen') && item.dataset.device === device;
    item.classList.toggle(NAMES.on, first || branch.has(item.dataset.screen ?? ''));
  }
  for (const line of all('.line:not(.line--trunk)', map)) {
    line
      .querySelector('.line__layer--ink')
      ?.classList.toggle(NAMES.on, branch.has(line.dataset.line ?? ''));
  }
  bringTrunk(node);
}

/** The trunk is inked down to the part the branch is in. */
function bringTrunk(node: HTMLElement): void {
  const parts = all(NAMES.part, node.closest(NAMES.device) ?? map);
  const last = parts.findIndex((part) => part.contains(node));
  for (const trunk of all('.line--trunk', map)) {
    const reached = Number(trunk.dataset.part) <= last;
    trunk.querySelector('.line__layer--ink')?.classList.toggle(NAMES.on, reached);
  }
}

/** Waits a moment, so that a pointer on its way past changes nothing. */
export function focusOn(node: HTMLElement | null): void {
  clearTimeout(resting);
  resting = setTimeout(() => bring(node), node ? 140 : 220);
}

const nodeAt = (target: EventTarget | null): HTMLElement | null =>
  target instanceof Element ? asHtml(target.closest(NAMES.node)) : null;

export function startFocus(): void {
  map.addEventListener('pointerover', (event) => {
    if (event.pointerType === 'mouse') focusOn(nodeAt(event.target));
  });
  map.addEventListener('pointerleave', () => focusOn(null));
  map.addEventListener('focusin', (event) => {
    if (event.target instanceof Element && event.target.matches(':focus-visible'))
      focusOn(nodeAt(event.target));
  });
  map.addEventListener('focusout', () => focusOn(null));
}
