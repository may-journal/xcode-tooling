// The bar: which device is chosen, which part is being read, and the way there.
import { onDevice } from './address.ts';
import type { Address } from './address.ts';
import { all, allOf, main, need, needOf, pace, root } from './dom.ts';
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

/** Shows a part under the bar, and gives its title the keyboard once the reader has asked for it. */
export function goToPart(place: number, asked: boolean): void {
  const part = shownParts()[place - 1];
  if (!part) return;
  part.scrollIntoView({ behavior: pace(asked) });
  if (asked) need(NAMES.partTitle, part).focus({ preventScroll: true });
}

/** A second click on the same part changes no address, so it goes there from here. */
function again(event: MouseEvent, link: HTMLAnchorElement, place: number): void {
  const elsewhere = event.metaKey || event.ctrlKey || event.shiftKey || event.altKey;
  if (!elsewhere && link.hash === location.hash) goToPart(place, true);
}

/** Moves the keyboard past the bar, on the device and the screen that are open. */
function skip(event: MouseEvent): void {
  event.preventDefault();
  main.focus({ preventScroll: true });
}

const onClick = (item: HTMLElement, does: (event: MouseEvent) => void): void =>
  item.addEventListener('click', does);

export function startBar(): void {
  for (const parts of all('.bar__parts'))
    for (const [at, link] of allOf(HTMLAnchorElement, NAMES.partLink, parts).entries())
      onClick(link, (event) => again(event, link, at + 1));
  for (const link of all(NAMES.skip)) onClick(link, skip);
  onClick(need(NAMES.appName), () => {
    if (!root.classList.contains(NAMES.looking)) scrollTo({ top: 0, behavior: pace(true) });
  });
  addEventListener('scroll', reading, { passive: true });
}
