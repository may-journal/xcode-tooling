// The address names a device, then one of its screens, as in #phone/note, or one of its parts, as in #phone/parts/2.
import { all, allOf, needOf } from './dom.ts';
import { NAMES } from './names.ts';

export interface Address {
  device: string;
  /** The screen that is open, or nothing on the map. */
  screen: string | null;
  /** The part of the map it points at: 1 is the first, and 0 the opening. */
  part: number | null;
}

const switches = new Map(
  allOf(HTMLAnchorElement, NAMES.switch).map((link) => [link.dataset.name ?? '', link])
);
const articles = new Map(all(NAMES.screen).map((article) => [article.id, article]));
const first = needOf(HTMLAnchorElement, NAMES.switch).dataset.name ?? '';

/** The page of one screen, by its address without the hash. */
export function articleAt(address: string): HTMLElement {
  const found = articles.get(address);
  if (!found) throw new Error(`the page has no screen at ${address}`);
  return found;
}

/** The screen a device shows for this one: itself, or the one that stands in for it, or none. */
export function onDevice(device: string, screen: string): string | null {
  const instead: unknown = JSON.parse(switches.get(device)?.dataset.instead ?? '{}');
  const other = isWords(instead) ? (instead[screen] ?? screen) : screen;
  return articles.has(`${device}/${other}`) ? other : null;
}

function isWords(value: unknown): value is Record<string, string> {
  return (
    typeof value === 'object' &&
    value !== null &&
    Object.values(value).every((word) => typeof word === 'string')
  );
}

export function readAddress(): Address {
  const [device = '', screen, place] = decoded().split('/');
  if (!switches.has(device)) return { device: first, screen: null, part: null };
  if (screen === 'parts' && place) return { device, screen: null, part: Number(place) };
  return { device, screen: screen ? onDevice(device, screen) : null, part: null };
}

/** The address, or nothing when it is damaged. */
function decoded(): string {
  try {
    return decodeURIComponent(location.hash.slice(1));
  } catch {
    return '';
  }
}

/** Takes the ids away, so that the browser stops moving the page by itself and the script does it all. */
export function takeOver(): void {
  for (const item of all('.device, .hero__device, .part, .screen')) item.removeAttribute('id');
}
