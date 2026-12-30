// Goes through the page with the keyboard alone, where every stop has to be in sight.
import { setTimeout as wait } from 'node:timers/promises';
import { NAMES } from '../page/scripts/names.ts';
import type { Names } from '../page/scripts/names.ts';
import { ENTER, TAB } from './browser.ts';
import type { Browser, Look, Tab } from './browser.ts';
import { goTo } from './inside.ts';
import { readTexts } from './reads.ts';

/** How long the page has to answer a key. */
const ANSWER = 400;

/** Runs in the page: what hides the item that has the focus, or nothing. */
function hidden(names: Names): string[] {
  const item = document.activeElement;
  if (!item || item === document.body) return [];
  const box = item.getBoundingClientRect();
  const bar = document.querySelector(names.bar);
  const what = `${item.className} ${item.textContent?.trim().slice(0, 40)}`;
  const top = document.elementFromPoint(
    Math.min(Math.max(box.left + box.width / 2, 0), innerWidth - 1),
    Math.min(Math.max(box.top + Math.min(box.height, innerHeight) / 2, 0), innerHeight - 1)
  );
  if (!top || !(item.contains(top) || top.contains(item))) return [`${what} is covered`];
  const under = bar && !bar.contains(item) && box.top < bar.getBoundingClientRect().bottom - 1;
  return under && !item.matches(names.skip) ? [`${what} is partly under the bar`] : [];
}

/** Runs in the page: gives the focus to the last match that is there. */
function focusLast(selector: string): string {
  const found = [...document.querySelectorAll<HTMLElement>(selector)].findLast(
    (item) => item.getClientRects().length > 0
  );
  found?.focus();
  return found?.className ?? '';
}

/** Steps back through the page and names each stop out of sight. */
async function stepBack(tab: Tab, from: string, steps: number): Promise<string[]> {
  const faults: string[] = [];
  await tab.run(focusLast, from, String);
  for (let step = 0; step < steps; step++) {
    await tab.press(TAB, true);
    await wait(60);
    faults.push(...(await tab.run(hidden, NAMES, readTexts)));
  }
  return faults;
}

/** Runs in the page: what the skip link did wrong. */
function skipped({ names, device }: { names: Names; device: string }): string[] {
  const shown = [...document.querySelectorAll(names.device)].filter(
    (item) => item.getClientRects().length > 0
  );
  const right = shown.length === 1 && shown[0]?.getAttribute('data-device') === device;
  return right ? [] : [`the skip link left the map of ${device}`];
}

/** Uses the skip link on one device's map, which has to stay. */
async function checkSkip(tab: Tab, device: string): Promise<string[]> {
  await tab.run(goTo, device, String);
  await wait(ANSWER);
  await tab.run(focusLast, NAMES.skip, String);
  await tab.press(ENTER);
  await wait(ANSWER);
  return tab.run(skipped, { names: NAMES, device }, readTexts);
}

/** Runs in the page: what is wrong once the last part has been asked for. */
function atPart({ names, focused }: { names: Names; focused: boolean }): string[] {
  const part = [...document.querySelectorAll(names.part)].findLast(
    (item) => item.getClientRects().length > 0
  );
  const title = part?.querySelector(names.partTitle);
  const top = Math.round(title?.getBoundingClientRect().top ?? -1);
  const bar = document.querySelector(names.bar)?.getBoundingClientRect().bottom ?? 0;
  if (top < bar || top > innerHeight) return [`the title of the part is at ${top} px`];
  return focused && document.activeElement !== title ? ['the keyboard is not at the part'] : [];
}

/** Runs in the page: the address of the last part of one device. */
const lastPart = ({ names, device }: { names: Names; device: string }): string =>
  [...document.querySelectorAll<HTMLAnchorElement>(names.partLink)].findLast((link) =>
    link.hash.startsWith(`#${device}/`)
  )?.hash ?? '';

/** Goes to the last part by its link, when the bar has room for one. Only a script gives its title the focus. */
async function checkPartLink(tab: Tab, device: string, focused: boolean): Promise<string[]> {
  await tab.run(goTo, device, String);
  await wait(ANSWER);
  if ((await tab.run(focusLast, NAMES.partLink, String)) === '') return [];
  await tab.press(ENTER);
  await wait(ANSWER);
  return tab.run(atPart, { names: NAMES, focused }, readTexts);
}

/** Opens the page at the address of a part, as someone does with a link they were sent. */
export async function checkPartAddress(
  browser: Browser,
  address: string,
  look: Look,
  device: string
): Promise<string[]> {
  const first = await browser.open(address, look);
  const part = await first.run(lastPart, { names: NAMES, device }, String);
  await first.close();
  const tab = await browser.open(address + part, look);
  await wait(ANSWER);
  const faults = await tab.run(atPart, { names: NAMES, focused: false }, readTexts);
  await tab.close();
  return faults.map((fault) => `${part}${look.script ? '' : ' without script'}: ${fault}`);
}

/** Checks the keyboard on a map, then on the screen that is open at an address. */
export async function checkKeys(
  tab: Tab,
  script: boolean,
  [device, address]: [string, string]
): Promise<string[]> {
  const faults = await checkSkip(tab, device);
  faults.push(...(await checkPartLink(tab, device, script)));
  await tab.run(goTo, device, String);
  await wait(ANSWER);
  faults.push(...(await stepBack(tab, NAMES.node, 3)));
  await tab.run(goTo, address, String);
  await wait(ANSWER);
  faults.push(...(await stepBack(tab, NAMES.close, 6)));
  return faults.map((fault) => `by keyboard: ${fault}`);
}
