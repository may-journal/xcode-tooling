// Starts Chromium without a window and speaks its DevTools protocol, with nothing but what Node has.
import { spawn } from 'node:child_process';
import type { ChildProcess } from 'node:child_process';
import { globSync, mkdtempSync, rmSync } from 'node:fs';
import { homedir, tmpdir } from 'node:os';
import { join } from 'node:path';

const CHROMIUM = 'Library/Caches/ms-playwright/chromium-*/*/*.app/Contents/MacOS/*';
/** Chromium has this many milliseconds to start. */
const START = 30_000;
/** What a run says when Chromium is gone before its work is done. */
const EARLY = 'Chromium ended early';

type Fields = Record<string, unknown>;

/** Reads one field of an answer by its path, as in result.value, whatever the answer holds. */
function field(value: unknown, path: string): unknown {
  return path
    .split('.')
    .reduce<unknown>((held, name) => (isFields(held) ? held[name] : undefined), value);
}

const isFields = (value: unknown): value is Fields => typeof value === 'object' && value !== null;

export type Size = [width: number, height: number];

/** How a tab is opened: its window, and what its reader asked for. */
export interface Look {
  size: Size;
  motion: boolean;
  script: boolean;
}

/** A key, by the names and the number a browser knows it by, and what it types. */
interface Key {
  key: string;
  code: number;
  text?: string;
}

export const TAB: Key = { key: 'Tab', code: 9 };
export const ENTER: Key = { key: 'Enter', code: 13, text: '\r' };

export class Tab {
  readonly #browser: Browser;
  readonly #session: string;

  constructor(browser: Browser, session: string) {
    this.#browser = browser;
    this.#session = session;
  }

  send(method: string, params: Fields = {}): Promise<unknown> {
    return this.#browser.send(method, params, this.#session);
  }

  resize([width, height]: Size): Promise<unknown> {
    return this.send('Emulation.setDeviceMetricsOverride', {
      width,
      height,
      deviceScaleFactor: 1,
      mobile: false,
    });
  }

  /** Presses a key as a person does, so that the page can't tell the difference. */
  async press({ key, code, text }: Key, shift = false): Promise<void> {
    const modifiers = shift ? 8 : 0;
    const pressed = { key, code: key, windowsVirtualKeyCode: code, modifiers };
    await this.send('Input.dispatchKeyEvent', { ...pressed, type: 'keyDown', text });
    await this.send('Input.dispatchKeyEvent', { ...pressed, type: 'keyUp' });
  }

  /** Runs a function in the page and gives back what it returns. It can use nothing from outside itself. */
  async run<Given, T>(
    inside: (given: Given) => T | Promise<T>,
    given: Given,
    reads: (value: unknown) => T
  ): Promise<T> {
    const answer = await this.send('Runtime.evaluate', {
      expression: `(${inside})(${JSON.stringify(given)})`,
      awaitPromise: true,
      returnByValue: true,
    });
    const fault = field(answer, 'exceptionDetails.exception.description');
    if (fault !== undefined) throw new Error(String(fault));
    return reads(field(answer, 'result.value'));
  }

  async picture(): Promise<Buffer> {
    return Buffer.from(
      String(field(await this.send('Page.captureScreenshot', { format: 'png' }), 'data')),
      'base64'
    );
  }

  close(): Promise<unknown> {
    return this.send('Page.close');
  }
}

interface Waiting {
  done: (answer: unknown) => void;
  fails: (fault: Error) => void;
}

export class Browser {
  /** What pages logged as errors. */
  readonly errors: string[] = [];
  readonly #waiting = new Map<number, Waiting>();
  readonly #loads = new Map<string, Waiting>();
  readonly #socket: WebSocket;
  readonly #end: () => Promise<void>;
  #asked = 0;
  #gone = false;

  /** Takes a socket that is open, and a promise that fails once Chromium is gone. */
  constructor(socket: WebSocket, gone: Promise<never>, end: () => Promise<void>) {
    this.#socket = socket;
    this.#end = end;
    socket.addEventListener('message', ({ data }) => this.#hear(JSON.parse(String(data))));
    gone.catch(() => this.#fail());
  }

  send(method: string, params: Fields = {}, sessionId?: string): Promise<unknown> {
    // A socket that is closed drops what it is given, so nothing would ever answer.
    if (this.#gone || this.#socket.readyState !== WebSocket.OPEN)
      return Promise.reject(new Error(EARLY));
    this.#asked += 1;
    const id = this.#asked;
    this.#socket.send(JSON.stringify({ id, method, params, sessionId }));
    return new Promise((done, fails) => this.#waiting.set(id, { done, fails }));
  }

  /** Ends every call and every page that Chromium will not answer any more. */
  #fail(): void {
    this.#gone = true;
    for (const { fails } of [...this.#waiting.values(), ...this.#loads.values()])
      fails(new Error(EARLY));
    this.#waiting.clear();
  }

  #hear(message: unknown): void {
    const id = field(message, 'id');
    if (typeof id === 'number') {
      this.#waiting.get(id)?.done(field(message, 'result') ?? message);
      this.#waiting.delete(id);
      return;
    }
    if (field(message, 'method') === 'Page.loadEventFired')
      this.#loads.get(String(field(message, 'sessionId')))?.done(undefined);
    const error = errorIn(message);
    if (error) this.errors.push(error);
  }

  async open(address: string, { size, motion, script }: Look): Promise<Tab> {
    const target = field(
      await this.send('Target.createTarget', { url: 'about:blank' }),
      'targetId'
    );
    const session = String(
      field(
        await this.send('Target.attachToTarget', { targetId: target, flatten: true }),
        'sessionId'
      )
    );
    const tab = new Tab(this, session);
    await Promise.all(
      ['Runtime.enable', 'Log.enable', 'Page.enable'].map((method) => tab.send(method))
    );
    await tab.resize(size);
    await tab.send('Emulation.setEmulatedMedia', {
      features: [{ name: 'prefers-reduced-motion', value: motion ? 'no-preference' : 'reduce' }],
    });
    await tab.send('Emulation.setScriptExecutionDisabled', { value: !script });
    const loaded = new Promise((done, fails) => this.#loads.set(session, { done, fails }));
    // It can fail while the next call still waits, which fails too.
    loaded.catch(() => {});
    await tab.send('Page.navigate', { url: address });
    await loaded;
    return tab;
  }

  /** Ends Chromium and takes its profile away. */
  close(): Promise<void> {
    this.#socket.close();
    return this.#end();
  }
}

/** The words of an event that tells of an error, if it does. */
function errorIn(message: unknown): string | null {
  const method = field(message, 'method');
  if (method === 'Runtime.exceptionThrown')
    return String(field(message, 'params.exceptionDetails.exception.description'));
  if (method === 'Log.entryAdded' && field(message, 'params.entry.level') === 'error') {
    return `${field(message, 'params.entry.text')} ${field(message, 'params.entry.url') ?? ''}`;
  }
  return null;
}

/** Waits for Chromium to say where it listens. */
function listening(chromium: ChildProcess): Promise<string> {
  return new Promise((done, fails) => {
    let told = '';
    setTimeout(() => fails(new Error('Chromium never started')), START).unref();
    chromium.on('exit', () => fails(new Error(`${EARLY}. ${told}`)));
    chromium.stderr?.on('data', (more: Buffer) => {
      told += more.toString();
      const found = told.match(/ws:\/\/\S+/);
      if (found) done(found[0]);
    });
  });
}

/** Fails once Chromium ends or its socket closes, even before the socket was ever open. */
async function goes(ended: Promise<unknown>, socket: WebSocket): Promise<never> {
  const closed = new Promise((done) => socket.addEventListener('close', done, { once: true }));
  await Promise.race([ended, closed]);
  throw new Error(EARLY);
}

/** Where Playwright keeps its newest Chromium, or nothing. */
export function findChromium(): string | undefined {
  return globSync(CHROMIUM, { cwd: homedir() })
    .filter((path) => path.endsWith('Google Chrome for Testing'))
    .sort()
    .map((path) => join(homedir(), path))
    .at(-1);
}

/** Ends a program and every one it started. */
function endGroup(leader: number | undefined): void {
  if (leader === undefined) return;
  try {
    process.kill(-leader, 'SIGKILL');
  } catch {
    // The whole group has ended already, as after a crash.
  }
}

/** Starts Chromium, and ends it again when it never answers or when stopped fails first. */
export async function start(chromium: string, stopped: Promise<never>): Promise<Browser> {
  const profile = mkdtempSync(join(tmpdir(), 'journey-'));
  const flags = [
    '--headless',
    '--hide-scrollbars',
    '--remote-debugging-port=0',
    '--no-first-run',
    `--user-data-dir=${profile}`,
  ];
  // Detached, Chromium leads a group with its helpers in it, so one signal ends them all.
  const run = spawn(chromium, [...flags, 'about:blank'], {
    detached: true,
    stdio: ['ignore', 'ignore', 'pipe'],
  });
  const ended = new Promise((done) => run.once('exit', done));
  const end = async (): Promise<void> => {
    endGroup(run.pid);
    await ended;
    rmSync(profile, { recursive: true, force: true, maxRetries: 5 });
  };
  try {
    const socket = new WebSocket(await Promise.race([listening(run), stopped]));
    const open = new Promise((done) => socket.addEventListener('open', done, { once: true }));
    const gone = goes(ended, socket);
    await Promise.race([open, gone, stopped]);
    return new Browser(socket, gone, end);
  } catch (error) {
    await end();
    throw error;
  }
}
