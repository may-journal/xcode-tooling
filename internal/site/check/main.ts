// Opens every screen of a built map in Chromium, at each window size, and stops on a fault.
import { mkdirSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { setTimeout as wait } from 'node:timers/promises';
import { parseArgs } from 'node:util';
import { NAMES } from '../page/scripts/names.ts';
import type { Names } from '../page/scripts/names.ts';
import { findChromium, start } from './browser.ts';
import type { Browser, Size, Tab } from './browser.ts';
import { addressesIn, afterTurn, onPaper, readList, readScreens, tryMotion } from './inside.ts';
import type { Found } from './inside.ts';
import { checkKeys, checkPartAddress } from './keys.ts';
import { checkPlain } from './plain.ts';
import { readFound, readTexts } from './reads.ts';
import { serve } from './server.ts';
import { checkScreenAddress, checkTop } from './top.ts';

/** What cmd/journey asks for. Its flags say what each one is. */
const { values: asked, positionals } = parseArgs({
  allowPositionals: true,
  options: {
    limit: { type: 'string', default: '' },
    shoot: { type: 'string', default: '' },
    shots: { type: 'string', default: '' },
    sizes: { type: 'string', default: '' },
  },
});
const SIZES = asked.sizes.split(' ').map((size): Size => {
  const [width = 0, height = 0] = size.split('x').map(Number);
  return [width, height];
});
/** The longest fade on the page, in milliseconds. */
const FADE = 1000;
const NARROW: Size = [390, 844];
/** The run ends after this many milliseconds. */
const LIMIT = Number(asked.limit);
/** The exit code for a tool that is not there. */
const UNAVAILABLE = 69;

const devicesIn = (names: Names): string[] =>
  [...document.querySelectorAll<HTMLElement>(names.switch)].map((link) => link.dataset.name ?? '');

/** Everything one window size is checked for. */
async function checkSize(browser: Browser, address: string, size: Size): Promise<Found> {
  const total: Found = { faults: [], screens: 0, pictures: 0 };
  const calm = await browser.open(address, { size, motion: false, script: true });
  const devices = await calm.run(devicesIn, NAMES, readTexts);
  for (const device of devices) {
    const found = await calm.run(readScreens, { device, names: NAMES }, readFound);
    total.faults.push(...found.faults);
    total.screens += found.screens;
    total.pictures += found.pictures;
  }
  total.faults.push(...(await calm.run(readList, NAMES, readTexts)));
  total.faults.push(...(await checkTop(calm, devices, size)));
  await shoot(calm, size);
  await calm.close();

  const moving = await browser.open(address, { size, motion: true, script: true });
  await moving.send('Emulation.setEmulatedMedia', { media: 'print' });
  await wait(FADE);
  total.faults.push(...(await moving.run(onPaper, NAMES, readTexts)));
  await moving.close();
  total.faults.push(...(await tryPaths(browser, address, size)));
  return total;
}

/** Everything a reader does on the way: with motion, with the keyboard alone, and with no script. */
async function tryPaths(browser: Browser, address: string, size: Size): Promise<string[]> {
  const faults: string[] = [];
  const moving = await browser.open(address, { size, motion: true, script: true });
  faults.push(...(await moving.run(tryMotion, NAMES, readTexts)));
  await moving.resize(NARROW);
  faults.push(...(await moving.run(afterTurn, undefined, readTexts)));
  await moving.close();

  for (const script of [true, false]) {
    const look = { size, motion: false, script };
    const tab = await browser.open(address, look);
    if (!script) faults.push(...(await checkPlain(tab)));
    const device = (await tab.run(devicesIn, NAMES, readTexts)).at(-1) ?? '';
    const [screen = ''] = (await tab.run(addressesIn, NAMES, readTexts)).filter((one) =>
      one.startsWith(`${device}/`)
    );
    faults.push(...(await checkKeys(tab, script, [device, screen])));
    await tab.close();
    faults.push(...(await checkPartAddress(browser, address, look, device)));
    faults.push(...(await checkScreenAddress(browser, address, look, device)));
  }
  return faults;
}

/** Takes a picture of each device's map, and of each address to shoot, when there is a folder for them. */
async function shoot(tab: Tab, [width]: Size): Promise<void> {
  const folder = asked.shots;
  if (!folder) return;
  mkdirSync(folder, { recursive: true });
  const named = asked.shoot.split(' ').filter((address) => address !== '');
  for (const address of [...(await tab.run(devicesIn, NAMES, readTexts)), ...named]) {
    await tab.run(show, { address, part: NAMES.part }, String);
    writeFileSync(
      join(folder, `${address.replaceAll('/', '-')}-${width}.png`),
      await tab.picture()
    );
  }
}

/** Runs in the page: shows an address, and a map from where its tree starts. */
async function show({ address, part: name }: { address: string; part: string }): Promise<string> {
  const wait = (time: number): Promise<void> => new Promise((done) => setTimeout(done, time));
  location.hash = address;
  await wait(1200);
  const part = [...document.querySelectorAll<HTMLElement>(name)].find(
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
  const stopped = cutShort();
  const browser = await start(chromium, stopped);
  try {
    return (await Promise.race([check(browser, site.address), stopped])) > 0 ? 1 : 0;
  } finally {
    await browser.close();
    site.close();
  }
}

/** Fails when the time is up or someone stops the run, from before the browser starts, so that it always ends. */
function cutShort(): Promise<never> {
  return new Promise((_, fails) => {
    setTimeout(() => fails(new Error('the map stopped answering')), LIMIT).unref();
    for (const signal of ['SIGINT', 'SIGTERM', 'SIGHUP'] as const)
      process.once(signal, () => fails(new Error(`stopped by ${signal}`)));
  });
}

main(positionals[0]).then(
  (code) => process.exit(code),
  (error: unknown) => {
    console.error(`journey-check: ${error instanceof Error ? error.message : String(error)}`);
    process.exit(1);
  }
);
