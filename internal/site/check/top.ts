// Looks at the top of the map, and at a screen that is opened by its own address.
import { setTimeout as wait } from 'node:timers/promises';
import { NAMES } from '../page/scripts/names.ts';
import type { Names } from '../page/scripts/names.ts';
import type { Browser, Look, Size, Tab } from './browser.ts';
import { goTo } from './inside.ts';
import { readTexts } from './reads.ts';

/** How long the page has to open an address, or to draw its lines again in a window of a new size. */
const ANSWER = 500;
/** How much higher the window gets, in pixels. */
const TALLER = 90;

/** Runs in the page: what is wrong with the app's name in the bar, and with the line under the title. */
function atTop(names: Names): string[] {
  const faults: string[] = [];
  const name = document.querySelector<HTMLElement>(names.appName);
  const bar = document.querySelector<HTMLElement>(names.bar);
  const title = document.querySelector('h1')?.getBoundingClientRect();
  if (!name || !bar || !title) return ['the map has no bar or no title'];
  const words = document.createRange();
  words.selectNodeContents(name);
  const rows = new Set([...words.getClientRects()].map(({ top }) => Math.round(top))).size;
  if (rows !== 1) faults.push(`the name in the bar takes ${rows} lines`);
  if (bar.scrollWidth > bar.clientWidth) faults.push('the bar is wider than the window');
  const touched = [...document.querySelectorAll('.stretch')].some((stretch) => {
    const { left, right, top, bottom } = stretch.getBoundingClientRect();
    return left < title.right && right > title.left && top < title.bottom && bottom > title.top;
  });
  if (touched) faults.push('a line touches the title');
  return faults;
}

/** Looks at the top of each device's map, as it opens and once its window is taller. */
export async function checkTop(
  tab: Tab,
  devices: string[],
  [width, height]: Size
): Promise<string[]> {
  const faults: string[] = [];
  for (const device of devices) {
    await tab.run(goTo, device, String);
    await wait(ANSWER);
    const first = await tab.run(atTop, NAMES, readTexts);
    await tab.resize([width, height + TALLER]);
    await wait(ANSWER);
    const later = await tab.run(atTop, NAMES, readTexts);
    await tab.resize([width, height]);
    await wait(ANSWER);
    faults.push(...first.map((fault) => `${device}: ${fault}`));
    faults.push(...later.map((fault) => `${device}, in a window that grew: ${fault}`));
  }
  return faults;
}

/** Runs in the page: the address of the last screen on one device's map, the farthest from its top. */
const lastScreen = ({ names, device }: { names: Names; device: string }): string =>
  [...document.querySelectorAll<HTMLElement>(names.node)].findLast((node) =>
    node.dataset.screen?.startsWith(`${device}/`)
  )?.dataset.screen ?? '';

/** Runs in the page: what of the screen that was asked for can't be seen. */
function inSight({ names, address }: { names: Names; address: string }): string[] {
  const title = document.getElementById(`${address}-title`);
  const screen = title?.closest(names.screen);
  const clear = (item: Element | null): number =>
    item ? Number(getComputedStyle(item).opacity) * clear(item.parentElement) : 1;
  const seen = (item: Element | null | undefined): boolean => {
    if (!item) return false;
    const { left, top, width, height } = item.getBoundingClientRect();
    const found = document.elementFromPoint(
      left + width / 2,
      top + Math.min(height, innerHeight - top) / 2
    );
    return item.contains(found) && clear(item) === 1;
  };
  // On a narrow screen, the title is under the picture and can start below the window.
  return seen(screen?.querySelector(names.frame)) ? [] : ['the screen is not in sight'];
}

/** Opens the page at the address of a screen, as someone does with a link they were sent. */
export async function checkScreenAddress(
  browser: Browser,
  address: string,
  look: Look,
  device: string
): Promise<string[]> {
  const first = await browser.open(address, look);
  const screen = await first.run(lastScreen, { names: NAMES, device }, String);
  await first.close();
  const tab = await browser.open(`${address}#${screen}`, look);
  await wait(ANSWER);
  const faults = await tab.run(inSight, { names: NAMES, address: screen }, readTexts);
  await tab.close();
  return faults.map((fault) => `#${screen}${look.script ? '' : ' without script'}: ${fault}`);
}
