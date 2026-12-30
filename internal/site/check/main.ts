// Opens every screen of a built map in Chromium, at four window sizes, and stops on a fault. journey-check.sh runs it with the map's folder.
import { mkdirSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { NAMES } from '../page/scripts/names.ts';
import type { Names } from '../page/scripts/names.ts';
import { findChromium, start } from './browser.ts';
import type { Browser, Size, Tab } from './browser.ts';
import { afterTurn, readScreens, tryMotion } from './inside.ts';
import type { Found } from './inside.ts';
import { checkPlain } from './plain.ts';
import { readFound, readTexts } from './reads.ts';
import { serve } from './server.ts';

const SIZES: Size[] = [
  [1440, 900],
  [1024, 768],
  [768, 1024],
  [390, 844],
];
const NARROW: Size = [390, 844];
/** The run ends after this many milliseconds, ten minutes unless JOURNEY_LIMIT says less. */
const LIMIT = Number(process.env.JOURNEY_LIMIT ?? 600_000);
/** The exit code for a tool that is not there. */
const UNAVAILABLE = 69;

const devicesIn = (names: Names): string[] =>
  [...document.querySelectorAll<HTMLElement>(names.switch)].map((link) => link.dataset.name ?? '');

/** Everything one window size is checked for. */
async function checkSize(browser: Browser, address: string, size: Size): Promise<Found> {
  const total: Found = { faults: [], screens: 0, pictures: 0 };
  const calm = await browser.open(address, { size, motion: false, script: true });
  for (const device of await calm.run(devicesIn, NAMES, readTexts)) {
    const found = await calm.run(readScreens, { device, names: NAMES }, readFound);
    total.faults.push(...found.faults);
    total.screens += found.screens;
    total.pictures += found.pictures;
  }
  await shoot(calm, size);
  await calm.close();

  const moving = await browser.open(address, { size, motion: true, script: true });
  total.faults.push(...(await moving.run(tryMotion, NAMES, readTexts)));
  await moving.resize(NARROW);
  total.faults.push(...(await moving.run(afterTurn, undefined, readTexts)));
  await moving.close();

  const plain = await browser.open(address, { size, motion: false, script: false });
  total.faults.push(...(await checkPlain(plain)));
  await plain.close();
  return total;
}

/** Takes a picture of each device's map, and of each address JOURNEY_SHOOT names, when JOURNEY_SHOTS names a folder. */
async function shoot(tab: Tab, [width]: Size): Promise<void> {
  const folder = process.env.JOURNEY_SHOTS;
  if (!folder) return;
  mkdirSync(folder, { recursive: true });
  const named = (process.env.JOURNEY_SHOOT ?? '').split(' ').filter((address) => address !== '');
  for (const address of [...(await tab.run(devicesIn, NAMES, readTexts)), ...named]) {
    await tab.run(show, address, String);
    writeFileSync(
      join(folder, `${address.replaceAll('/', '-')}-${width}.png`),
      await tab.picture()
    );
  }
}

/** Runs in the page: shows an address, and a map from where its tree starts. */
async function show(address: string): Promise<string> {
  const wait = (time: number): Promise<void> => new Promise((done) => setTimeout(done, time));
  location.hash = address;
  await wait(1200);
  const part = [...document.querySelectorAll<HTMLElement>('.part')].find(
    (one) => one.getClientRects().length > 0
  );
  scrollTo({
    top: address.includes('/') || !part ? 0 : part.getBoundingClientRect().top + scrollY,
  });
  await wait(600);
  return address;
}

function report(size: Size, { faults, screens, pictures }: Found): void {
  console.log(
    `${size.join('x')}: ${screens} screens, ${pictures} pictures, ${faults.length} faults`
  );
  for (const fault of new Set(faults)) console.log(`  ${fault}`);
}

/** Opens the map at each size and counts the faults. */
async function check(browser: Browser, address: string): Promise<number> {
  let faults = 0;
  for (const size of SIZES) {
    const found = await checkSize(browser, address, size);
    report(size, found);
    faults += found.faults.length;
  }
  for (const error of browser.errors) console.log(`  console: ${error}`);
  return faults + browser.errors.length;
}

async function main(folder: string | undefined): Promise<number> {
  const chromium = findChromium();
  if (!folder || !chromium) {
    console.error('journey-check: needs a browser; run `npx playwright install chromium`');
    return UNAVAILABLE;
  }
  const site = await serve(resolve(folder));
  const browser = await start(chromium);
  try {
    return (await Promise.race([check(browser, site.address), cutShort()])) > 0 ? 1 : 0;
  } finally {
    await browser.close();
    site.close();
  }
}

/** Fails when the time is up or someone stops the run, so that the browser still ends. */
function cutShort(): Promise<never> {
  return new Promise((_, fails) => {
    setTimeout(() => fails(new Error('the map stopped answering')), LIMIT).unref();
    for (const signal of ['SIGINT', 'SIGTERM', 'SIGHUP'] as const)
      process.once(signal, () => fails(new Error(`stopped by ${signal}`)));
  });
}

main(process.argv[2]).then(
  (code) => process.exit(code),
  (error: unknown) => {
    console.error(`journey-check: ${error instanceof Error ? error.message : String(error)}`);
    process.exit(1);
  }
);
