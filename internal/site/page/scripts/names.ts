// The names that the page's markup, its style and its code share with the check that opens it.

export const NAMES = {
  appName: '.bar__name',
  device: '.device',
  frame: '.frame',
  looking: 'is-looking',
  node: '.node',
  on: 'is-on',
  open: 'is-open',
  placed: '[data-screen]',
  screen: '.screen',
  screens: '.screens',
  switch: '.switch__device',
} as const;

export type Names = typeof NAMES;
