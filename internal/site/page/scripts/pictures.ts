// Loads the pictures a zoom needs in time, and tries again when a small server drops one.
import { allOf } from './dom.ts';

const TRIES = 4;
const tries = new WeakMap<HTMLImageElement, number>();
const asked = new Map<string, Promise<void>>();

/** Asks for the large picture of a screen, once. */
export function readyLarge(article: HTMLElement): Promise<void> {
  // A page that is one file holds every picture already, and has no image to wait for.
  const [image] = allOf(HTMLImageElement, '.screen__stage img', article);
  if (!image) return Promise.resolve();
  const from = image.src;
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

export function startPictures(): void {
  document.addEventListener('error', again, { capture: true });
}
