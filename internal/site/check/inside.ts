// What the check does inside the page. Each function runs there alone, so it is given every name it needs.
import type { Names } from './names.ts';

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
      for (const [other, beside] of boxes.slice(place + 1)) {
        if (meet(box, beside)) faults.push(`${where}: ${name} is over ${other}`);
      }
    }
  };
  const measure = async (where: string, from: ParentNode): Promise<void> => {
    for (const image of from.querySelectorAll<HTMLImageElement>('img:not(.large)')) {
      for (let tries = 0; image.naturalWidth === 0 && tries < 100; tries++) await wait(50);
      const kept =
        image.offsetWidth / image.offsetHeight / (image.naturalWidth / image.naturalHeight);
      pictures += 1;
      if (!(Math.abs(kept - 1) < 0.012)) {
        faults.push(`${where}: the picture of ${image.alt} is missing or out of shape`);
      }
    }
  };

  const map = all(names.map)[0];
  const sheet = all(names.sheet)[0];
  if (!map || !sheet) return { faults: ['the page has no map'], screens: 0, pictures };
  const addresses = (): string[] => [
    ...new Set(
      [...map.querySelectorAll<HTMLAnchorElement>('.node')].map((node) => node.hash.slice(1))
    ),
  ];
  location.hash = device;
  await until(
    device,
    () =>
      sheet.hasAttribute(names.hidden) &&
      addresses().some((address) => address.startsWith(`${device}/`))
  );
  await measure(device, map);
  if (document.documentElement.scrollWidth > innerWidth)
    faults.push(`${device}: the map scrolls sideways`);
  const parts = all('.node .frame, .node b, .node .tap, .part h2, .part header p').filter(
    (part) => part.offsetWidth > 0
  );
  for (const part of parts) {
    const box = part.getBoundingClientRect();
    if (box.right > innerWidth || box.left < 0)
      faults.push(`${device}: ${part.textContent?.trim()} leaves the window`);
  }
  overlaps(device, parts);

  const every = addresses();
  for (const address of every) {
    location.hash = address;
    await until(
      address,
      () => all(names.view).length === 1 && address.endsWith(`/${all(names.view)[0]?.dataset.key}`)
    );
    await Promise.allSettled(document.getAnimations().map((moving) => moving.finished));
    const view = all(names.view)[0];
    if (!view) continue;
    await measure(address, view);
    for (const link of view.querySelectorAll('a')) {
      const to = link.hash.slice(1);
      if (to !== device && !every.includes(to))
        faults.push(`${address}: a link leads nowhere, to ${to}`);
    }
    if (sheet.scrollWidth > sheet.clientWidth) faults.push(`${address}: scrolls sideways`);
    const frame = all(names.bezel, view);
    overlaps(address, [...frame, ...all('h1, .words p, .way, .crumbs ol', view)]);
    if (innerWidth > 760 && frame.some((one) => one.getBoundingClientRect().bottom > innerHeight)) {
      faults.push(`${address}: the screen is cut off`);
    }
  }
  for (let steps = 0; location.hash.includes('/') && steps < 9; steps++) {
    dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
    await wait(60);
  }
  await until(`${device}, by Escape`, () => sheet.hasAttribute(names.hidden));
  return { faults, screens: every.length, pictures };
}

/** Zooms into a screen and back with the page's motion, turns a zoom round halfway, and changes device on the way. */
export async function tryMotion(names: Names): Promise<string[]> {
  const faults: string[] = [];
  const wait = (time: number): Promise<void> => new Promise((done) => setTimeout(done, time));
  const all = (selector: string): HTMLElement[] => [
    ...document.querySelectorAll<HTMLElement>(selector),
  ];
  const until = async (what: string, right: () => boolean): Promise<void> => {
    for (let tries = 0; tries < 100; tries++) {
      if (right()) return;
      await wait(50);
    }
    faults.push(`motion: ${what}`);
  };
  const still = (): boolean =>
    document.getAnimations().every((moving) => moving.playState !== 'running');
  const closed = (): boolean => all(names.sheet).every((sheet) => sheet.hasAttribute(names.hidden));

  await wait(300);
  const early = all(names.line).filter((mark) => mark.getBoundingClientRect().top > innerHeight);
  if (early.length > 0) faults.push('motion: a trunk drew itself before anyone reached it');

  const node = all(names.node).at(-2);
  if (!node) return ['motion: the map has no screens'];
  node.scrollIntoView({ block: 'center' });
  const spot = (): string =>
    JSON.stringify([scrollY, node.querySelector('.frame')?.getBoundingClientRect()]);
  await until('the map never finished drawing', () => !node.matches('.off') && still());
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
    () => !closed() && all(names.view).length === 1 && still()
  );

  for (const link of all(names.device)) {
    const name = link.dataset.kind ?? '';
    await wait(200);
    location.hash = name;
    await until(
      `${name} stayed under a screen`,
      () => closed() && link.matches(names.chosen) && still()
    );
    const first = document.querySelector<HTMLAnchorElement>(names.start);
    location.hash = first?.hash ?? '';
    await until(
      `the first screen of ${name} never opened`,
      () => all(names.view).length === 1 && still()
    );
  }
  return faults;
}

/** Looks at an open screen once its window has turned from wide to narrow: each way on has to fit in it. */
export async function afterTurn(names: Names): Promise<string[]> {
  await new Promise((done) => setTimeout(done, 800));
  const ways = [...document.querySelectorAll<HTMLElement>(names.way)];
  const out = ways.filter((way) => way.getBoundingClientRect().right > innerWidth + 1);
  return out.map((way) => `a turned window left ${way.textContent?.trim()} outside it`);
}
