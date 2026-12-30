// Reads what the page gives back, which could be anything until it is looked at.
import type { Found } from './inside.ts';

const isTexts = (value: unknown): value is string[] =>
  Array.isArray(value) && value.every((one) => typeof one === 'string');

export function readTexts(value: unknown): string[] {
  return isTexts(value) ? value : ['the page gave no answer'];
}

export function readFound(value: unknown): Found {
  const blank = { faults: ['the page gave no answer'], screens: 0, pictures: 0 };
  if (typeof value !== 'object' || value === null) return blank;
  if (!('faults' in value && 'screens' in value && 'pictures' in value)) return blank;
  return {
    faults: readTexts(value.faults),
    screens: Number(value.screens),
    pictures: Number(value.pictures),
  };
}
