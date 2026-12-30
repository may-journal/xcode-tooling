// The bar: which device is chosen, which part is being read, and links that go there.
import { onDevice } from './address.ts';
import type { Address } from './address.ts';
import { all, allOf, calm, map, need, needOf, root } from './dom.ts';
import { NAMES } from './names.ts';

const headline = document.title;
const app = need(NAMES.appName).textContent?.trim() ?? '';

/** Marks the chosen one of a few in the words a screen reader listens for. */
function choose(item: Element, chosen: boolean): void {
  if (chosen) item.setAttribute('aria-current', 'true');
  else item.removeAttribute('aria-current');
}

/** Points each device at what the reader sees now, and names the page after it. */
export function showChosen({ device, screen }: Address): void {
  for (const link of allOf(HTMLAnchorElement, NAMES.switch)) {
    const name = link.dataset.name ?? '';
    const same = screen === null ? null : onDevice(name, screen);
    link.hash = same === null ? name : `${name}/${same}`;
    choose(link, name === device);
  }
  needOf(HTMLAnchorElement, NAMES.appName).hash = device;
  const title = document.querySelector('.screen.is-open .screen__title')?.textContent;
  document.title = screen === null || !title ? headline : `${title}, ${app}`;
}

const shownParts = (): HTMLElement[] => all(`.device[data-device="${root.dataset.shown}"] .part`);
const shownLinks = (): HTMLAnchorElement[] =>
  allOf(HTMLAnchorElement, `.bar__parts[data-device="${root.dataset.shown}"] .bar__part`);

/** Names the part being read. */
export function reading(): void {
  root.classList.toggle('is-scrolled', scrollY > 8);
  const reached = shownParts().map((part) => part.getBoundingClientRect().top < innerHeight * 0.45);
  for (const [place, link] of shownLinks().entries())
    choose(link, place === reached.lastIndexOf(true));
}

function glide(top: number): void {
  scrollTo({ top, behavior: calm.matches ? 'auto' : 'smooth' });
}

function toPart(event: MouseEvent): void {
  const link = event.target instanceof Element ? event.target.closest('.bar__part') : null;
  const part = shownParts()[shownLinks().findIndex((one) => one === link)];
  if (!part) return;
  event.preventDefault();
  glide(part.getBoundingClientRect().top - map.getBoundingClientRect().top + 34);
}

export function startBar(): void {
  for (const parts of all('.bar__parts')) parts.addEventListener('click', toPart);
  need(NAMES.appName).addEventListener('click', () => {
    if (!root.classList.contains(NAMES.looking)) glide(0);
  });
  addEventListener('scroll', reading, { passive: true });
}
