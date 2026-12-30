// Opens every screen of a built map in headless Chromium, at four window sizes, and stops on a fault.
import { execSync, spawn } from 'node:child_process';
import {
  createReadStream,
  existsSync,
  mkdirSync,
  mkdtempSync,
  rmSync,
  writeFileSync,
} from 'node:fs';
import { createServer } from 'node:http';
import { tmpdir } from 'node:os';
import { extname, join, resolve } from 'node:path';

const SIZES = [
  [1440, 900],
  [1024, 768],
  [768, 1024],
  [390, 844],
];
// The whole run ends after this many milliseconds, ten minutes.
const LIMIT = 600000;
const UNDER = '/some/other/site/';
const TYPES = {
  '.css': 'text/css',
  '.html': 'text/html',
  '.jpg': 'image/jpeg',
  '.js': 'text/javascript',
};

/** Runs in the page, beside journey.js and its names: opens every address with motion reduced, and lists the faults. */
async function finds() {
  const faults = [];
  const counts = { pictures: 0, screens: 0 };
  const wait = (time) => new Promise((done) => setTimeout(done, time));
  const box = (part) => part.getBoundingClientRect();
  const meet = (a, b) =>
    a.left < b.right - 1 && b.left < a.right - 1 && a.top < b.bottom - 1 && b.top < a.bottom - 1;
  const goes = async (to, ready) => {
    location.hash = to;
    for (let tries = 0; tries < 100; tries++) {
      await wait(30);
      if (ready()) return;
    }
    faults.push(`${to}: never opened`);
  };
  const overlaps = (where, parts) =>
    parts.forEach(([name, a], place) => {
      for (const [other, b] of parts.slice(place + 1))
        if (meet(a, b)) faults.push(`${where}: ${name} is over ${other}`);
    });
  const pictures = async (where, within) => {
    for (const image of $$('img:not(.large)', within)) {
      for (let tries = 0; !image.naturalWidth && tries < 100; tries++) await wait(50);
      const ratio =
        image.offsetWidth / image.offsetHeight / (image.naturalWidth / image.naturalHeight);
      counts.pictures++;
      if (!(Math.abs(ratio - 1) < 0.012))
        faults.push(`${where}: the picture of ${image.alt} is missing or out of shape`);
    }
  };
  for (const [device, chart] of Object.entries(MAPS[0].variants)) {
    await goes(device, () => close.hidden && $(NODE, map)?.hash.startsWith(`#${device}/`));
    const nodes = $$('#map .node');
    if (nodes.length !== Object.keys(chart.nodes).length)
      faults.push(`${device}: ${nodes.length} screens on the map`);
    if (document.documentElement.scrollWidth > innerWidth)
      faults.push(`${device}: the map scrolls sideways`);
    await pictures(device, document.querySelector('#map'));
    const seen = $$('.node .frame, .node b, .node .tap, .part h2, .part header p').filter(
      (part) => part.offsetWidth
    );
    const named = seen.map((part) => [
      `${part.closest(NODE)?.dataset.node ?? 'a heading'} ${part.className}`,
      box(part),
    ]);
    for (const [name, part] of named)
      if (part.right > innerWidth || part.left < 0)
        faults.push(`${device}: ${name} leaves the window`);
    overlaps(device, named);
    for (const [name, node] of Object.entries(chart.nodes)) {
      const where = `${device}/${name}`;
      await goes(where, () => $$(VIEW).length === 1 && $(VIEW).dataset.key === name);
      // Let the last of the fade end, so nothing is measured on its way.
      await Promise.allSettled(document.getAnimations().map((moving) => moving.finished));
      counts.screens++;
      const view = $(VIEW);
      await pictures(where, view);
      const ways = $$(WAY, view);
      if (ways.length !== node.ways.length) faults.push(`${where}: ${ways.length} ways on`);
      for (const link of $$('a', view)) {
        const [kind, to] = link.hash.slice(1).split('/');
        if (kind !== device || (to && !chart.nodes[to]))
          faults.push(`${where}: a link leads nowhere`);
      }
      if (close.scrollWidth > close.clientWidth) faults.push(`${where}: scrolls sideways`);
      const parts = [$(STAGED, view), ...$$('h1, .words p, .way, .crumbs ol', view)];
      overlaps(
        where,
        parts.map((part) => [part.textContent || 'the screen', box(part)])
      );
      if (innerWidth > 760 && box(parts[0]).bottom > innerHeight)
        faults.push(`${where}: the screen is cut off`);
    }
    for (let steps = 0; location.hash.includes('/') && steps < 9; steps++) {
      dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
      await wait(60);
    }
    await wait(400);
    if (!close.hidden) faults.push(`${device}: Escape never reached the map`);
  }
  return { faults, ...counts };
}

/** Runs in the page, with its motion: zooms into a screen and back, then turns a zoom round halfway. */
async function moves() {
  const faults = [];
  const wait = (time) => new Promise((done) => setTimeout(done, time));
  const inTree = $$('.tree .node');
  const node =
    inTree.filter((item) => chart.nodes[item.dataset.node].children.length).pop() ?? inTree[0];
  await wait(300);
  const early = $$('.mark').filter(
    (mark) => mark.getBoundingClientRect().top > innerHeight && !lineOf(mark).matches('.off')
  );
  if (early.length) faults.push('motion: a trunk drew itself before anyone reached it');
  node.scrollIntoView({ block: 'center' });
  const spot = () => JSON.stringify([scrollY, $(FRAME, node).getBoundingClientRect()]);
  const ends = async (what, right) => {
    for (let tries = 0; tries < 100; tries++) {
      if (right()) return;
      await wait(50);
    }
    faults.push(`motion: ${what}`);
  };
  const still = () => document.getAnimations().every((moving) => moving.playState !== 'running');
  await ends('the map never finished drawing', () => !node.matches('.off') && still());
  const before = spot();
  node.click();
  await ends('a zoom never ended', () => !close.hidden && still());
  history.back();
  await ends('a zoom back never ended', () => close.hidden && still());
  if (spot() !== before) faults.push('motion: the map moved while a screen was open');
  if (document.activeElement !== node) faults.push('motion: the keyboard lost its place');
  node.click();
  await wait(180);
  history.back();
  await wait(120);
  node.click();
  await ends('a zoom that turned round left two screens', () => $$(VIEW).length === 1 && still());
  if (close.hidden) faults.push('motion: a zoom that turned round closed the screen');
  const opens = async (address) => {
    location.hash = address;
    await ends(
      `${address} never opened`,
      () => address.endsWith(`/${$(VIEW)?.dataset.key}`) && still()
    );
  };
  // A device can lack a screen another has, and its map still has to open from there.
  const variants = Object.entries(MAPS[0].variants);
  const lacking = variants.find(([, other]) => Object.keys(other.instead).length);
  if (lacking) {
    const [name] = Object.keys(lacking[1].instead);
    await opens(`${variants.find(([, other]) => other.nodes[name])[0]}/${name}`);
    location.hash = lacking[0];
    await ends(`${lacking[0]} stayed under ${name}, which it lacks`, () => close.hidden && still());
  }
  const [last, { first }] = variants.at(-1);
  await opens(`${last}/${first}`);
  return faults;
}

/** Runs in the page once its window has turned from wide to narrow: each way on must fit in it. */
async function turns() {
  await new Promise((done) => setTimeout(done, 800));
  const out = $$(WAY).filter((way) => way.getBoundingClientRect().right > innerWidth + 1);
  return out.map((way) => `a turned window left "${way.textContent}" outside it`);
}

/** Serves a folder on a free port, only below UNDER, so an address that is not relative fails. */
async function serves(folder) {
  const server = createServer((ask, answer) => {
    const { pathname } = new URL(ask.url, 'http://localhost');
    const file = resolve(folder, decodeURIComponent(pathname.slice(UNDER.length)) || 'index.html');
    if (!pathname.startsWith(UNDER) || !file.startsWith(folder) || !existsSync(file))
      return answer.writeHead(404).end();
    answer.writeHead(200, { 'Content-Type': TYPES[extname(file)] ?? 'application/octet-stream' });
    return createReadStream(file).pipe(answer);
  });
  await new Promise((done) => server.listen(0, '127.0.0.1', done));
  return server;
}

/** Starts Chromium and returns a way to speak to it, the errors its pages log, and a way to end it. */
async function browses() {
  const find =
    "find ~/Library/Caches/ms-playwright -type f -perm +111 -name 'Google Chrome for Testing' | sort | tail -1";
  const chromium = execSync(find).toString().trim();
  if (!chromium) {
    console.error('journey-check: needs a browser; run `npx playwright install chromium`');
    process.exit(69);
  }
  const profile = mkdtempSync(join(tmpdir(), 'journey-'));
  const flags = [
    '--headless',
    '--hide-scrollbars',
    '--remote-debugging-port=0',
    '--no-first-run',
    `--user-data-dir=${profile}`,
  ];
  const browser = spawn(chromium, [...flags, 'about:blank'], {
    stdio: ['ignore', 'ignore', 'pipe'],
  });
  const address = await new Promise((done, fails) => {
    let told = '';
    browser.on('exit', () => fails(new Error(`journey-check: Chromium ended early. ${told}`)));
    browser.stderr.on('data', (more) => {
      told += more;
      const found = told.match(/ws:\/\/\S+/);
      if (found) done(found[0]);
    });
  });
  const socket = new WebSocket(address);
  await new Promise((done) => (socket.onopen = done));
  const [waiting, errors] = [new Map(), []];
  let asked = 0;
  socket.onmessage = ({ data }) => {
    const { id, result, error, method, params } = JSON.parse(data);
    if (id) waiting.get(id)(result ?? { error });
    if (method === 'Runtime.exceptionThrown')
      errors.push(params.exceptionDetails.exception?.description ?? params.exceptionDetails.text);
    if (method === 'Runtime.consoleAPICalled' && params.type === 'error')
      errors.push(params.args.map((arg) => arg.value).join(' '));
    if (method === 'Log.entryAdded' && params.entry.level === 'error')
      errors.push(`${params.entry.text} ${params.entry.url ?? ''}`);
  };
  const send = (method, params, sessionId) =>
    new Promise((done) => {
      waiting.set(++asked, done);
      socket.send(JSON.stringify({ id: asked, method, params, sessionId }));
    });
  const ends = async () => {
    await Promise.race([send('Browser.close'), new Promise((done) => setTimeout(done, 2000))]);
    browser.kill();
    rmSync(profile, { recursive: true, force: true, maxRetries: 5 });
  };
  return { ends, errors, send };
}

/** Opens the map in a tab of one size, with its motion or without. */
async function opens({ errors, send }, address, [width, height], motion) {
  const { targetId } = await send('Target.createTarget', { url: 'about:blank' });
  const { sessionId } = await send('Target.attachToTarget', { targetId, flatten: true });
  const tab = (method, params = {}) => send(method, params, sessionId);
  const runs = async (code) => {
    const { result, exceptionDetails } = await tab('Runtime.evaluate', {
      expression: code,
      awaitPromise: true,
      returnByValue: true,
    });
    if (exceptionDetails)
      errors.push(exceptionDetails.exception?.description ?? exceptionDetails.text);
    return exceptionDetails ? undefined : result?.value;
  };
  await Promise.all([tab('Runtime.enable'), tab('Log.enable'), tab('Page.enable')]);
  const sizes = ([across, down]) =>
    tab('Emulation.setDeviceMetricsOverride', {
      width: across,
      height: down,
      deviceScaleFactor: 1,
      mobile: false,
    });
  await sizes([width, height]);
  await tab('Emulation.setEmulatedMedia', {
    features: [{ name: 'prefers-reduced-motion', value: motion ? 'no-preference' : 'reduce' }],
  });
  await tab('Page.navigate', { url: address });
  await runs(
    "new Promise((done) => document.readyState === 'complete' ? done() : addEventListener('load', done))"
  );
  const shoots = async (file) => {
    const { data } = await tab('Page.captureScreenshot', { format: 'png' });
    writeFileSync(file, Buffer.from(data, 'base64'));
  };
  return { closes: () => send('Target.closeTarget', { targetId }), runs, shoots, sizes };
}

/** Takes a picture of each device's map, where its tree starts, and of each address named. */
async function pictures({ runs, shoots }, to, width, addresses) {
  const maps = await runs('Object.keys(MAPS[0].variants)');
  for (const name of [...maps, ...addresses]) {
    await runs(`location.hash = "${name}"; new Promise((done) => setTimeout(done, 1200))`);
    await runs(
      `scrollTo(0, ${maps.includes(name) ? "document.querySelector('.part').offsetTop" : 0})`
    );
    await runs('new Promise((done) => setTimeout(done, 600))');
    await shoots(join(to, `${name.replace('/', '-')}-${width}.png`));
  }
}

if (!globalThis.WebSocket) {
  console.error('journey-check: needs Node 22 or later, for its WebSocket');
  process.exit(69);
}
const folder = resolve(process.argv[2]);
const to = process.env.JOURNEY_SHOTS;
const addresses = (process.env.JOURNEY_SHOOT ?? '').split(' ').filter(Boolean);
if (to) mkdirSync(to, { recursive: true });
const server = await serves(folder);
const browser = await browses();
const address = `http://127.0.0.1:${server.address().port}${UNDER}`;
// A page that stops answering must not leave the run, or its browser, waiting for ever.
const waited = setTimeout(async () => {
  console.error('journey-check: the map stopped answering');
  await browser.ends();
  process.exit(1);
}, LIMIT);
let faults = 0;
try {
  for (const size of SIZES) {
    const still = await opens(browser, address, size, false);
    const found = (await still.runs(`(${finds})()`)) ?? {
      faults: ['the check never ended'],
      pictures: 0,
      screens: 0,
    };
    if (to) await pictures(still, to, size[0], addresses);
    await still.closes();
    const moving = await opens(browser, address, size, true);
    found.faults.push(
      ...((await moving.runs(`(${moves})()`)) ?? ['motion: the check never ended'])
    );
    await moving.sizes(SIZES.at(-1));
    found.faults.push(...((await moving.runs(`(${turns})()`)) ?? ['a turned window: never ended']));
    await moving.closes();
    console.log(
      `${size.join('x')}: ${found.screens} screens, ${found.pictures} pictures, ${found.faults.length} faults`
    );
    for (const fault of new Set(found.faults)) console.log(`  ${fault}`);
    faults += found.faults.length;
  }
} finally {
  await browser.ends();
  server.close();
  clearTimeout(waited);
}
for (const error of browser.errors) console.log(`  console: ${error}`);
process.exit(faults + browser.errors.length ? 1 : 0);
