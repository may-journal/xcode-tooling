// The moves of the page. Each changes only a transform or an opacity, and can be cut short.
import { calm, root } from './dom.ts';

/** The style's own curve, so that both move alike. */
const EASE = getComputedStyle(root).getPropertyValue('--ease').trim();
const SHORT = 160;
/** The transform of an item where the style puts it. */
export const REST = 'translate(0)';

/** How long a move takes, which is short for a reader who asked for less motion. */
export const lasting = (time: number): number => (calm.matches ? SHORT : time);

/** Moves an item and leaves it where the move ends. */
export function move(
  item: Element,
  frames: Keyframe[],
  time: number,
  more: KeyframeAnimationOptions = {}
): Animation {
  return item.animate(frames, { duration: time, easing: EASE, fill: 'forwards', ...more });
}

/** Moves an item to where it already rests. Letting go of it then keeps its text sharp. */
export function arrive(
  item: Element,
  frames: Keyframe[],
  time: number,
  more: KeyframeAnimationOptions = {}
): void {
  const moving = move(item, frames, time, { fill: 'backwards', ...more });
  moving.finished.then(
    () => moving.cancel(),
    () => undefined
  );
}

export function fadeIn(item: Element, time: number): void {
  arrive(item, [{ opacity: 0 }, { opacity: 1 }], time);
}

/** The transform that puts one box where another is. */
export function shift(from: DOMRect, to: DOMRect): string {
  return `translate(${from.left - to.left}px, ${from.top - to.top}px) scale(${from.width / to.width})`;
}

/** Fades a sheet of paper from where it is now. */
export function fadeSheet(sheet: HTMLElement, to: 0 | 1): void {
  const now = sheet.getAnimations().length > 0 ? getComputedStyle(sheet).opacity : String(1 - to);
  for (const old of sheet.getAnimations()) old.cancel();
  move(sheet, [{ opacity: now }, { opacity: to }], lasting(to === 1 ? 340 : 420), {
    easing: 'ease-out',
  });
}

/** Brings in the parts of a page one after another, from the side when it comes from another page. */
export function settle(parts: Element[], sideways: number, late: number): void {
  for (const [place, part] of parts.entries()) {
    if (calm.matches) fadeIn(part, SHORT);
    else {
      const from = `translate(${sideways}px, ${sideways === 0 ? 14 : 0}px)`;
      arrive(
        part,
        [
          { opacity: 0, transform: from },
          { opacity: 1, transform: REST },
        ],
        480,
        { delay: late + place * 45 }
      );
    }
  }
}
