// The page's parts, and what the reader's window asks for.

/** A class of element, such as HTMLImageElement. */
type Kind<T> = new () => T;

function checked<T extends Element>(found: unknown, kind: Kind<T>, selector: string): T {
  if (!(found instanceof kind)) throw new Error(`the page has no ${kind.name} at ${selector}`);
  return found;
}

/** The first match of one class, which the builder always writes. */
export const needOf = <T extends Element>(
  kind: Kind<T>,
  selector: string,
  from: ParentNode = document
): T => checked(from.querySelector(selector), kind, selector);

export const allOf = <T extends Element>(
  kind: Kind<T>,
  selector: string,
  from: ParentNode = document
): T[] => [...from.querySelectorAll(selector)].map((found) => checked(found, kind, selector));

export const need = (selector: string, from?: ParentNode): HTMLElement =>
  needOf(HTMLElement, selector, from);

export const all = (selector: string, from?: ParentNode): HTMLElement[] =>
  allOf(HTMLElement, selector, from);

/** An element of the page's HTML, or nothing. */
export const asHtml = (item: unknown): HTMLElement | null =>
  item instanceof HTMLElement ? item : null;

/** An element with a class, for what only a script can draw. */
export function make(name: string): HTMLElement {
  const made = document.createElement('div');
  made.className = name;
  return made;
}

/** Sets lengths and times that the style reads as custom properties. */
export function setAll(item: HTMLElement | SVGElement, values: Record<string, string>): void {
  for (const [name, value] of Object.entries(values)) item.style.setProperty(`--${name}`, value);
}

export const root = document.documentElement;
export const main = need('main');
export const map = need('.map');
export const calm = matchMedia('(prefers-reduced-motion: reduce)');
export const narrow = matchMedia('(width < 47.5rem)');

const AT_ONCE: ScrollBehavior = 'instant';
/** How to scroll: at once, or gently for a reader who asked to go there and takes motion. */
export const pace = (asked: boolean): ScrollBehavior =>
  asked && !calm.matches ? 'smooth' : AT_ONCE;

/** Moves the page by this much at once, whatever its style says. */
export function jump(by: number): void {
  scrollBy({ top: by, behavior: AT_ONCE });
}
