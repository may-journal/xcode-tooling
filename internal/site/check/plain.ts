// Follows links in a page with no script running, where the address alone has to open and close a screen.
import { setTimeout as wait } from 'node:timers/promises';
import { NAMES } from '../page/scripts/names.ts';
import type { Tab } from './browser.ts';
import { addressesIn, goTo, lookAt } from './inside.ts';
import type { Plain } from './inside.ts';
import { readTexts } from './reads.ts';

function readPlain(value: unknown): Plain {
  const blank: Plain = { maps: [], screens: [], waysBack: 0, mainHeadings: 0 };
  if (typeof value !== 'object' || value === null) return blank;
  if (!('maps' in value && 'screens' in value && 'waysBack' in value && 'mainHeadings' in value))
    return blank;
  return {
    maps: readTexts(value.maps),
    screens: readTexts(value.screens),
    waysBack: Number(value.waysBack),
    mainHeadings: Number(value.mainHeadings),
  };
}

/** What is wrong with what an address shows. */
function faultsAt(address: string, { maps, screens, waysBack, mainHeadings }: Plain): string[] {
  const [device = '', screen] = address.split('/');
  const opened = screen === undefined ? [] : [address];
  const checks: [string, boolean][] = [
    [`${address} shows the maps of ${maps.join(', ') || 'nothing'}`, maps.join() === device],
    [`${address} opens ${screens.join(', ') || 'nothing'}`, screens.join() === opened.join()],
    [`${address} has ${waysBack} ways back`, waysBack === opened.length],
    [`the page has ${mainHeadings} main headings`, mainHeadings === 1],
  ];
  return checks.filter(([, right]) => !right).map(([fault]) => `without script: ${fault}`);
}

export async function checkPlain(tab: Tab): Promise<string[]> {
  const faults: string[] = [];
  for (const address of await tab.run(addressesIn, NAMES, readTexts)) {
    await tab.run(goTo, address, String);
    await wait(100);
    faults.push(...faultsAt(address, await tab.run(lookAt, NAMES, readPlain)));
  }
  return faults;
}
