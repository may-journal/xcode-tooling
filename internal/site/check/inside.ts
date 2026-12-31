// What the check does inside the page. Each function runs there alone, so it is given every name it needs.
import type { Names } from '../page/scripts/names.ts';

export interface Found {
  faults: string[];
  screens: number;
  pictures: number;
}

/** Opens every address of one device in turn, with motion reduced, and lists what is wrong there. */
export async function readScreens({
  device,
  names,
}: {
  device: string;
  names: Names;
}): Promise<Found> {
  const faults: string[] = [];
  let pictures = 0;
  const wait = (time: number): Promise<void> => new Promise((done) => setTimeout(done, time));
  const all = (selector: string, from: ParentNode = document): HTMLElement[] => [
    ...from.querySelectorAll<HTMLElement>(selector),
  ];
  const shown = (item: HTMLElement): boolean => item.getClientRects().length > 0;
  const meet = (a: DOMRect, b: DOMRect): boolean =>
    a.left < b.right - 1 && b.left < a.right - 1 && a.top < b.bottom - 1 && b.top < a.bottom - 1;

  const until = async (what: string, ready: () => boolean): Promise<void> => {
    for (let tries = 0; tries < 100; tries++) {
      if (ready()) return;
      await wait(30);
    }
    faults.push(`${what}: never opened`);
  };
  const overlaps = (where: string, items: HTMLElement[]): void => {
    const boxes = items.map((item): [string, DOMRect] => [
      item.textContent?.trim() || item.className,
      item.getBoundingClientRect(),
    ]);
    for (const [place, [name, box]] of boxes.entries()) {
      for (const [other, beside] of boxes.slice(place + 1))
        if (meet(box, beside)) faults.push(`${where}: ${name} is over ${other}`);
    }
  };
  const measure = async (where: string, from: ParentNode): Promise<void> => {
    // A page that is one file draws each picture from the one copy it holds.
    for (const drawn of [...from.querySelectorAll('use')].filter(
      (use) => use.getClientRects().length > 0
    )) {
      pictures += 1;
      const held = document.getElementById(drawn.href.baseVal.slice(1));
      if (!held?.querySelector('image'))
        faults.push(`${where}: the page lacks ${drawn.href.baseVal}`);
    }
    for (const image of [...from.querySelectorAll('img')].filter(shown)) {
      image.loading = 'eager';
      for (let tries = 0; image.naturalWidth === 0 && tries < 100; tries++) await wait(50);
      const ratio =
        image.offsetWidth /
        image.offsetHeight /
        (Number(image.getAttribute('width')) / Number(image.getAttribute('height')));
      const kept = Math.abs(
        image.offsetWidth / image.offsetHeight / (image.naturalWidth / image.naturalHeight) - 1
      );
      pictures += 1;
      if (!(Math.abs(ratio - 1) < 0.012 && kept < 0.012))
        faults.push(
          `${where}: the picture ${image.currentSrc.slice(-60)} is missing or out of shape`
        );
    }
  };

  const screens = document.querySelector<HTMLElement>(names.screens);
  const closed = (): boolean => !screens?.classList.contains(names.open);
  location.hash = device;
  await until(device, () => document.documentElement.dataset.shown === device && closed());
  await measure(device, document);
  if (document.documentElement.scrollWidth > innerWidth)
    faults.push(`${device}: the map scrolls sideways`);
  const parts = all('.node .frame, .node__title, .node__tap, .part__title, .part__says').filter(
    shown
  );
  for (const part of parts) {
    const box = part.getBoundingClientRect();
    if (box.right > innerWidth || box.left < 0)
      faults.push(`${device}: ${part.textContent?.trim()} leaves the window`);
  }
  overlaps(device, parts);
  for (const words of all('.node__title, .node__tap, .part__title, .switch__device').filter(shown))
    if (words.scrollWidth > words.clientWidth + 1)
      faults.push(`${device}: ${words.textContent?.trim()} runs out of its place`);

  const addresses = [
    ...new Set(all('.map [data-screen]').map((item) => item.dataset.screen ?? '')),
  ].filter((address) => address.startsWith(`${device}/`));
  for (const address of addresses) {
    location.hash = address;
    const openTitle = (): string | undefined =>
      all(names.screen)
        .filter(shown)
        .map((screen) => screen.getAttribute('aria-labelledby') ?? '')
        .join();
    await until(address, () => openTitle() === `${address}-title`);
    await Promise.allSettled(document.getAnimations().map((moving) => moving.finished));
    const screen = all(names.screen).find(shown);
    if (!screen) continue;
    await measure(address, screen);
    for (const link of screen.querySelectorAll('a')) {
      const to = link.hash.slice(1);
      if (to !== device && !addresses.includes(to))
        faults.push(`${address}: a link leads nowhere, to ${to}`);
    }
    if (screens && screens.scrollWidth > screens.clientWidth)
      faults.push(`${address}: scrolls sideways`);
    const frame = all('.screen__stage .frame', screen);
    overlaps(address, [
      ...frame,
      ...all('.screen__title, .screen__says, .screen__requirement, .way, .crumbs', screen),
    ]);
    if (innerWidth > 760 && frame.some((one) => one.getBoundingClientRect().bottom > innerHeight))
      faults.push(`${address}: the screen is cut off`);
  }
  for (let steps = 0; location.hash.includes('/') && steps < 9; steps++) {
    dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
    await wait(60);
  }
  await until(`${device}, by Escape`, closed);
  return { faults, screens: addresses.length, pictures };
}

/** Opens the list of what has no picture, if the map has one, and lists what is wrong there. */
export function readList(names: Names): string[] {
  const list = document.querySelector<HTMLDetailsElement>(names.without);
  if (!list) return [];
  const faults = list.open ? ['the list of what has no picture is open at first'] : [];
  list.open = true;
  const wide = [...list.querySelectorAll<HTMLElement>('summary, h2, li')].some((item) => {
    const { left, right } = item.getBoundingClientRect();
    return left < 0 || right > innerWidth;
  });
  if (wide) faults.push('the list of what has no picture is wider than the window');
  list.open = false;
  return faults;
}

/** Zooms into a screen and back with the page's motion, turns a zoom round halfway, and changes device on the way. */
export async function tryMotion(names: Names): Promise<string[]> {
  const faults: string[] = [];
  const wait = (time: number): Promise<void> => new Promise((done) => setTimeout(done, time));
  const all = (selector: string): HTMLElement[] => [
    ...document.querySelectorAll<HTMLElement>(selector),
  ];
  const shown = (item: HTMLElement): boolean => item.getClientRects().length > 0;
  const until = async (what: string, right: () => boolean): Promise<void> => {
    for (let tries = 0; tries < 100; tries++) {
      if (right()) return;
      await wait(50);
    }
    faults.push(`motion: ${what}`);
  };
  const still = (): boolean =>
    document.getAnimations().every((moving) => moving.playState !== 'running');
  const closed = (): boolean =>
    !document.querySelector(names.screens)?.classList.contains(names.open);
  const openOnes = (): HTMLElement[] => all(names.screen).filter(shown);

  await wait(300);
  const early = all('.line--trunk:not(.is-off) .line__mark').filter(
    (mark) => mark.getBoundingClientRect().top > innerHeight
  );
  if (early.length > 0) faults.push('motion: a trunk drew itself before anyone reached it');

  const nodes = all(names.node).filter(shown);
  const node =
    nodes.findLast((item) => item.parentElement?.querySelector('.tree__branches') !== null) ??
    nodes.at(-1);
  if (!node) return ['motion: the map has no screen to open'];
  node.scrollIntoView({ block: 'center' });
  const spot = (): string =>
    JSON.stringify([scrollY, node.querySelector(names.frame)?.getBoundingClientRect()]);
  await until(
    'the map never finished drawing',
    () => !node.classList.contains('is-off') && still()
  );
  const before = spot();
  node.click();
  await until('a zoom never ended', () => !closed() && still());
  history.back();
  await until('a zoom back never ended', () => closed() && still());
  if (spot() !== before) faults.push('motion: the map moved while a screen was open');
  if (document.activeElement !== node) faults.push('motion: the keyboard lost its place');

  node.click();
  await wait(180);
  history.back();
  await until('the address never went back', () => !location.hash.includes('/'));
  await wait(60);
  node.click();
  await until(
    'a zoom that turned round did not leave one screen',
    () => !closed() && openOnes().length === 1 && still()
  );

  for (const link of all(names.switch)) {
    const name = link.dataset.name ?? '';
    location.hash = all('.way').filter(shown)[0]?.dataset.screen ?? name;
    await wait(200);
    location.hash = name;
    await until(
      `${name} stayed under a screen`,
      () => document.documentElement.dataset.shown === name && closed() && still()
    );
  }
  const last = all('.hero__screen').findLast(shown);
  location.hash = last?.dataset.screen ?? '';
  await until('the first screen never opened', () => openOnes().length === 1 && still());
  return faults;
}

/** Looks at an open screen once its window has turned from wide to narrow: each way on has to fit in it. */
export async function afterTurn(): Promise<string[]> {
  await new Promise((done) => setTimeout(done, 800));
  const ways = [...document.querySelectorAll<HTMLElement>('.way')].filter(
    (way) => way.getClientRects().length > 0
  );
  const out = ways.filter((way) => way.getBoundingClientRect().right > innerWidth + 1);
  return out.map((way) => `a turned window left ${way.textContent?.trim()} outside it`);
}

/** What a page with no script shows at an address. Timers don't run there, so the waiting is done outside. */
export interface Plain {
  maps: string[];
  screens: string[];
  waysBack: number;
  mainHeadings: number;
}

export function goTo(address: string): string {
  location.hash = address;
  return address;
}

export function lookAt(names: Names): Plain {
  const shown = (selector: string): HTMLElement[] =>
    [...document.querySelectorAll<HTMLElement>(selector)].filter(
      (item) => item.getClientRects().length > 0
    );
  return {
    maps: shown(names.device).map((device) => device.id),
    screens: shown(names.screen).map((screen) => screen.id),
    // A link that something covers is no way back.
    waysBack: shown(names.close).filter((link) => {
      const { left, top, width, height } = link.getBoundingClientRect();
      return link.contains(document.elementFromPoint(left + width / 2, top + height / 2));
    }).length,
    mainHeadings: document.querySelectorAll('h1').length,
  };
}

/** The address of every device, and of the first screens on each one's map. */
export function addressesIn(names: Names): string[] {
  return [...document.querySelectorAll<HTMLElement>(names.device)].flatMap((device) => {
    const nodes = [...device.querySelectorAll<HTMLElement>(names.node)].slice(0, 2);
    return [device.id, ...nodes.flatMap((node) => [node.dataset.screen ?? '', device.id])];
  });
}

/** What would be missing from the map on paper, wherever the reader has got to. */
export function onPaper(names: Names): string[] {
  const shown = (selector: string): HTMLElement[] =>
    [...document.querySelectorAll<HTMLElement>(selector)].filter(
      (item) => item.getClientRects().length > 0
    );
  const clear = (item: Element | null): number =>
    item ? Number(getComputedStyle(item).opacity) * clear(item.parentElement) : 1;
  const faults = shown(`${names.node} ${names.frame}, ${names.partTitle}`)
    .filter((item) => clear(item) < 1)
    .map((item) => `${item.closest(names.node)?.textContent?.trim()} is not on paper`);
  for (const extra of [names.skip, names.bar, '.lines'])
    if (shown(extra).length > 0) faults.push(`${extra} is on every sheet of paper`);
  return faults;
}
