// Opens the page of a screen by growing its picture from where it is, and closes it the same way back.
import { articleAt } from './address.ts';
import { all, calm, jump, map, need, root } from './dom.ts';
import { branchOf, focusOn } from './focus.ts';
import { REST, arrive, fadeIn, fadeSheet, lasting, move, settle, shift } from './motion.ts';
import { NAMES } from './names.ts';
import { standIn } from './pictures.ts';
import { markSeen, watch } from './reveal.ts';

const sheet = need(NAMES.screens);
const shade = need('.screens__shade');
/** The page that is open, by its address, and nothing on the map. */
const open: { address: string | null; article: HTMLElement | null } = {
  address: null,
  article: null,
};
let closing = 0;

export const openAddress = (): string | null => open.address;

const frameIn = (item: Element): HTMLElement => need(NAMES.frame, item);
const stageOf = (article: HTMLElement): HTMLElement => need('.screen__stage', article);
const partsOf = (article: HTMLElement): HTMLElement[] =>
  all('.screen__top, .screen__words, .screen__next', article);

/** Where a screen is on the map: in the opening, or in its tree. */
function homeOf(address: string): HTMLElement | null {
  return map.querySelector<HTMLElement>(`[data-screen="${CSS.escape(address)}"]`);
}

/** The screen that grew leaves its place on the map empty while it is away. */
function markAway(address: string | null): void {
  for (const item of all(NAMES.placed, map))
    item.classList.toggle('is-away', item.dataset.screen === address);
}

/** The picture that was chosen: a way on, or the screen's own place on the map. */
function sourceOf(address: string): HTMLElement | null {
  if (!open.article) return homeOf(address);
  return open.article.querySelector<HTMLElement>(`.way[data-screen="${CSS.escape(address)}"]`);
}

/** The box a picture grows from, if any of it is in the window. */
function boxOf(item: HTMLElement | null): DOMRect | null {
  const box = item && frameIn(item).getBoundingClientRect();
  return box && box.bottom > 0 && box.top < innerHeight ? box : null;
}

function grow(stage: HTMLElement, from: DOMRect): void {
  const frame = frameIn(stage);
  const rest = frame.getBoundingClientRect();
  arrive(frame, [{ transform: shift(from, rest) }, { transform: 'translate(0, 0) scale(1)' }], 540);
}

/** Lets go of every move an earlier choice left running. */
function clear(article: HTMLElement): void {
  article.classList.remove('is-leaving');
  article.inert = false;
  for (const moving of article.getAnimations({ subtree: true })) moving.cancel();
  for (const way of all('.is-gone', article)) way.classList.remove('is-gone');
}

/** Sends the page that was open off to one side. */
function leave(article: HTMLElement, back: boolean, chosen: HTMLElement | null): void {
  article.style.setProperty('--scrolled', `${sheet.scrollTop}px`);
  article.classList.replace(NAMES.open, 'is-leaving');
  article.inert = true;
  chosen?.classList.add('is-gone');
  const aside = calm.matches ? REST : `translateX(${back ? 120 : -120}px)`;
  const going = move(
    article,
    [
      { opacity: 1, transform: REST },
      { opacity: 0, transform: aside },
    ],
    calm.matches ? 160 : 300
  );
  going.finished.then(
    () => clear(article),
    () => undefined
  );
}

function enter(article: HTMLElement, from: DOMRect | null, back: boolean): void {
  const stage = stageOf(article);
  if (calm.matches) fadeIn(stage, 160);
  else if (from) grow(stage, from);
  else
    arrive(
      stage,
      [
        { opacity: 0, transform: `translateX(${back ? -160 : 160}px)` },
        { opacity: 1, transform: REST },
      ],
      540
    );
  settle(partsOf(article), back ? -40 : 40, 90);
}

function lift(article: HTMLElement, from: DOMRect | null): void {
  fadeSheet(shade, 1);
  const stage = stageOf(article);
  if (from && !calm.matches) grow(stage, from);
  else fadeIn(stage, lasting(260));
  settle(partsOf(article), 0, 160);
}

/** Says whether an address is above the page that is open, so the move goes back. */
function isAbove(address: string): boolean {
  const steps = open.article ? all<HTMLAnchorElement>('.crumbs__link', open.article) : [];
  return steps.some((step) => step.hash === `#${address}`);
}

/** Opens the page of a screen, from the map or from another page. */
export function openScreen(address: string, moved: boolean): void {
  const [before, article, chosen, back] = [
    open.article,
    articleAt(address),
    sourceOf(address),
    isAbove(address),
  ];
  // Changed my mind on the way back: the same picture turns round from where it is now.
  const turning = !before && article.classList.contains(NAMES.open) && !sheet.matches('[hidden]');
  const from = turning ? frameIn(stageOf(article)).getBoundingClientRect() : boxOf(chosen);
  closing += 1;
  clear(article);
  for (const other of all('.screen.is-leaving')) clear(other);
  if (before && before !== article) leave(before, back, chosen);
  if (!before) for (const other of all('.screen.is-open')) other.classList.remove(NAMES.open);
  article.classList.add(NAMES.open);
  sheet.classList.add(NAMES.open);
  sheet.scrollTop = 0;
  root.classList.add(NAMES.looking);
  Object.assign(open, { address, article });
  standIn(article, chosen?.querySelector('img') ?? null);
  if (before) enter(article, from, back);
  else lift(article, from);
  markAway(address);
  map.inert = true;
  if (moved) need('.screen__title', article).focus({ preventScroll: true });
}

/** Shows the same screen on another device, where only its frame and its ways on change. */
export function swapScreen(address: string): void {
  const [before, article] = [open.article, articleAt(address)];
  before?.classList.remove(NAMES.open);
  clear(article);
  article.classList.add(NAMES.open);
  Object.assign(open, { address, article });
  if (!calm.matches)
    arrive(
      stageOf(article),
      [
        { opacity: 0, transform: 'scale(0.96)' },
        { opacity: 1, transform: REST },
      ],
      460
    );
  settle(partsOf(article), 0, 0);
  markAway(address);
}

/** Sends the map to a screen that is out of the window, since its ways on can lead anywhere. */
function bringHome(home: HTMLElement): void {
  const box = home.getBoundingClientRect();
  if (box.bottom < 120 || box.top > innerHeight - 120)
    jump(box.top + box.height / 2 - innerHeight / 2);
}

/** Closes the page that is open, over the map of a device that may not have that screen. */
export function closeScreen(home: string): void {
  const [article, spot] = [open.article, homeOf(home)];
  if (!article || !spot) return;
  Object.assign(open, { address: null, article: null });
  for (const other of all('.screen.is-leaving')) clear(other);
  map.inert = false;
  root.classList.remove(NAMES.looking);
  bringHome(spot);
  if (spot.matches(NAMES.node)) markSeen(branchOf(spot));
  watch(root.dataset.shown ?? '');
  shrink(article, frameIn(spot).getBoundingClientRect());
  spot.focus({ preventScroll: true });
  focusOn(null);
}

function shrink(article: HTMLElement, to: DOMRect): void {
  const frame = frameIn(stageOf(article));
  const now = frame.getBoundingClientRect();
  for (const moving of frame.getAnimations()) moving.cancel();
  const rest = frame.getBoundingClientRect();
  article.inert = true;
  for (const part of partsOf(article))
    move(part, [{ opacity: getComputedStyle(part).opacity }, { opacity: 0 }], 180);
  fadeSheet(shade, 0);
  const seen = now.bottom > 0 && now.top < innerHeight;
  const ending =
    calm.matches || !seen
      ? move(stageOf(article), [{ opacity: 1 }, { opacity: 0 }], 160)
      : move(frame, [{ transform: shift(now, rest) }, { transform: shift(to, rest) }], 500);
  closing += 1;
  const mine = closing;
  ending.finished.then(
    () => closed(article, mine),
    () => undefined
  );
}

/** Puts the page away, unless a later choice opened one again. */
function closed(article: HTMLElement, mine: number): void {
  if (mine !== closing) return;
  sheet.classList.remove(NAMES.open);
  article.classList.remove(NAMES.open);
  clear(article);
  for (const old of shade.getAnimations()) old.cancel();
  markAway(null);
}
