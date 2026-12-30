// Follows the address: it shows one device's map, and opens and closes its screens.
import { articleAt, onDevice, readAddress, takeOver } from './address.ts';
import type { Address } from './address.ts';
import { goToPart, reading, showChosen, startBar } from './bar.ts';
import { all, allOf, asHtml, calm, jump, map, narrow, need, root } from './dom.ts';
import { startFocus } from './focus.ts';
import { drawLines } from './lines.ts';
import { arrive } from './motion.ts';
import { NAMES } from './names.ts';
import { readyLarge, startPictures } from './pictures.ts';
import { markSeen, watch } from './reveal.ts';
import { closeScreen, openAddress, openScreen, swapScreen } from './screens.ts';

const screenOf = (address: string): string => address.slice(address.indexOf('/') + 1);
const nodesOf = (device: string): HTMLElement[] =>
  all(`.device[data-device="${device}"] .node, .hero__screen[data-device="${device}"]`);

function draw(device: string): void {
  drawLines(device);
  watch(device);
  reading();
}

/** The screen nearest the middle of the window, and where it is. */
function nearest(device: string): { address: string; middle: number } | null {
  if (scrollY <= 200) return null;
  const middles = nodesOf(device).map((node) => {
    const box = node.getBoundingClientRect();
    return { address: node.dataset.screen ?? '', middle: box.top + box.height / 2 };
  });
  const away = ({ middle }: { middle: number }): number => Math.abs(middle - innerHeight / 2);
  return middles.sort((a, b) => away(a) - away(b))[0] ?? null;
}

/** Shows another device's map, with the same screen in the middle of the window. */
function change(device: string): void {
  const before = root.dataset.shown;
  const near = before === undefined ? null : nearest(before);
  root.dataset.shown = device;
  if (near) {
    markSeen(nodesOf(device).map((node) => node.dataset.screen ?? ''));
    const screen = onDevice(device, screenOf(near.address));
    const same = nodesOf(device).find((node) => node.dataset.screen === `${device}/${screen}`);
    const box = same?.getBoundingClientRect();
    if (box) jump(box.top + box.height / 2 - innerHeight / 2);
  }
  draw(device);
  if (before !== undefined && openAddress() === null) swapMap(device);
}

function swapMap(device: string): void {
  arrive(map, [{ opacity: 0 }, { opacity: 1 }], 380, { easing: 'ease-out' });
  if (calm.matches) return;
  for (const node of nodesOf(device))
    arrive(need(NAMES.frame, node), [{ transform: 'scale(0.95)' }, { transform: 'scale(1)' }], 520);
}

/** The place on the map to go back to: the same screen, or the first one on a device that lacks it. */
function homeFor({ device }: Address, from: string): string {
  const screen = onDevice(device, screenOf(from));
  return screen === null ? (nodesOf(device)[0]?.dataset.screen ?? '') : `${device}/${screen}`;
}

function follow(): void {
  const to = readAddress();
  const before = root.dataset.shown;
  const swapped = before !== to.device;
  if (swapped) change(to.device);
  const [from, next] = [openAddress(), to.screen === null ? null : `${to.device}/${to.screen}`];
  if (next === null) {
    if (from !== null) closeScreen(homeFor(to, from));
    else if (to.part !== null) goToPart(to.part, before !== undefined);
  } else if (from !== null && swapped) swapScreen(next);
  else if (from !== next) {
    if (before === undefined)
      nodesOf(to.device)
        .find((node) => node.dataset.screen === next)
        ?.scrollIntoView({ block: 'center', behavior: 'instant' });
    openScreen(next, before !== undefined);
  }
  showChosen(to);
}

/** Goes up one level: to the page above this one, or to the map. */
function goUp(event: KeyboardEvent): void {
  const address = openAddress();
  if (event.key !== 'Escape' || address === null || event.defaultPrevented) return;
  location.hash = allOf(HTMLAnchorElement, '.crumbs__link', articleAt(address)).at(-1)?.hash ?? '';
}

/** Asks for a large picture while the pointer is still on its way. */
function prepare({ target }: Event): void {
  const chosen = target instanceof Element ? asHtml(target.closest(NAMES.placed)) : null;
  if (!chosen || chosen.querySelector('.frame--blank')) return;
  readyLarge(articleAt(chosen.dataset.screen ?? '')).catch(() => undefined);
}

function startResize(): void {
  let [wide, waiting]: [number, ReturnType<typeof setTimeout> | undefined] = [
    innerWidth,
    undefined,
  ];
  addEventListener('resize', () => {
    // On a phone, the browser's bars come and go without changing the width.
    if (innerWidth === wide && narrow.matches) return;
    clearTimeout(waiting);
    waiting = setTimeout(() => {
      wide = innerWidth;
      draw(root.dataset.shown ?? '');
    }, 120);
  });
}

takeOver();
startPictures();
startBar();
startFocus();
startResize();
addEventListener('hashchange', follow);
addEventListener('keydown', goUp);
document.addEventListener('pointerover', prepare);
document.addEventListener('focusin', prepare);
follow();
