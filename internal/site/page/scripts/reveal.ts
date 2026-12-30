// Draws each line, and then its screen, as the reader reaches it.
import { all, calm, map } from './dom.ts';
import { arrivals } from './lines.ts';

const OFF = 'is-off';
const seen = new Set<string>();
let watcher: IntersectionObserver | null = null;

/** A node goes by its address, and a trunk by its device and the part it leads to. */
function nameOf(item: HTMLElement): string {
  return (
    item.dataset.screen ?? `${document.documentElement.dataset.shown}:${lineTo(item)?.dataset.part}`
  );
}

function lineTo(item: HTMLElement): HTMLElement | null {
  const address = item.dataset.screen;
  if (address === undefined) return item.closest<HTMLElement>('.line');
  return map.querySelector<HTMLElement>(`.line[data-line="${CSS.escape(address)}"]`);
}

function show(item: HTMLElement): void {
  seen.add(nameOf(item));
  const line = lineTo(item);
  line?.classList.remove(OFF);
  const wait = Math.max(0, ((line && arrivals.get(line)) ?? 100) - 240);
  setTimeout(() => item.classList.remove(OFF), calm.matches ? 0 : wait);
}

function noticed(entries: IntersectionObserverEntry[]): void {
  for (const { target, isIntersecting, boundingClientRect } of entries) {
    if (!(target instanceof HTMLElement) || !(isIntersecting || boundingClientRect.bottom < 0))
      continue;
    watcher?.unobserve(target);
    show(target);
  }
}

/** Marks screens as seen, so that their lines are there at once. */
export function markSeen(addresses: Iterable<string>): void {
  for (const address of addresses) seen.add(address);
}

/** Covers what the reader has not reached yet on one device's map, and waits for it. */
export function watch(device: string): void {
  watcher?.disconnect();
  watcher = new IntersectionObserver(noticed, { rootMargin: '0px 0px -8% 0px' });
  for (const item of all(`.device[data-device="${device}"] .node, .line__mark`)) {
    const shown = calm.matches || seen.has(nameOf(item));
    item.classList.toggle(OFF, !shown);
    if (shown) lineTo(item)?.classList.remove(OFF);
    else watcher.observe(item);
  }
}
