// Goes through the page with the keyboard alone, where every stop has to be in sight.
import { setTimeout as wait } from 'node:timers/promises';
import { NAMES } from '../page/scripts/names.ts';
import type { Names } from '../page/scripts/names.ts';
import { TAB } from './browser.ts';
import type { Tab } from './browser.ts';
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

/** Checks the keyboard on the screen that is open at an address. */
export async function checkKeys(tab: Tab, address: string): Promise<string[]> {
  await tab.run(goTo, address, String);
  await wait(ANSWER);
  const faults = await stepBack(tab, NAMES.close, 6);
  return faults.map((fault) => `by keyboard: ${fault}`);
}
