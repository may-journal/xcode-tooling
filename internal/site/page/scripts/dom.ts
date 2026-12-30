// The page's parts, and what the reader's window asks for.

/** The first match, which the builder always writes. */
export function need<T extends Element = HTMLElement>(
  selector: string,
  from: ParentNode = document
): T {
  const found = from.querySelector<T>(selector);
  if (!found) throw new Error(`the page has no ${selector}`);
  return found;
}

export function all<T extends Element = HTMLElement>(
  selector: string,
  from: ParentNode = document
): T[] {
  return [...from.querySelectorAll<T>(selector)];
}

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
export const map = need('.map');
export const calm = matchMedia('(prefers-reduced-motion: reduce)');
export const narrow = matchMedia('(width < 47.5rem)');

/** Moves the page by this much at once, whatever its style says. */
export function jump(by: number): void {
  scrollBy({ top: by, behavior: 'instant' });
}
