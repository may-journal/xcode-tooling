// Loads the pictures a zoom needs in time, and tries again when a small server drops one.
import { allOf, needOf } from './dom.ts';

const TRIES = 4;
const tries = new WeakMap<HTMLImageElement, number>();
const asked = new Map<string, Promise<void>>();

/** Asks for the large picture of a screen, once. */
export function readyLarge(article: HTMLElement): Promise<void> {
  const from = needOf(HTMLImageElement, '.screen__stage img', article).src;
  const before = asked.get(from);
  if (before) return before;
  const large = new Image();
  large.src = from;
  const loaded = large.decode();
  asked.set(from, loaded);
  return loaded;
}

/** Shows a small picture that is here already while the large one is on its way. */
export function standIn(article: HTMLElement, small: HTMLImageElement | null): void {
  const [shown] = allOf(HTMLImageElement, '.screen__stage img', article);
  if (!shown || shown.complete || !small?.complete) return;
  const large = shown.src;
  const show = (): void => {
    shown.src = large;
  };
  const loaded = readyLarge(article);
  shown.src = small.src;
  loaded.then(show, show);
}

function again(event: Event): void {
  const image = event.target;
  if (!(image instanceof HTMLImageElement)) return;
  const count = (tries.get(image) ?? 0) + 1;
  tries.set(image, count);
  if (count > TRIES) return;
  setTimeout(() => {
    image.src = image.src;
  }, 300 * count);
}

/** Gives each picture its source when the page is one file, which holds every picture once. */
function fill(): void {
  const held = document.querySelector('#pictures');
  if (!held) return;
  const inside: unknown = JSON.parse(held.textContent ?? '{}');
  if (typeof inside !== 'object' || inside === null) return;
  const sources = new Map<string, unknown>(Object.entries(inside));
  for (const image of allOf(HTMLImageElement, 'img[data-picture]')) {
    const source = sources.get(image.dataset.picture ?? '');
    if (typeof source === 'string') image.src = source;
  }
}

export function startPictures(): void {
  fill();
  document.addEventListener('error', again, { capture: true });
}
