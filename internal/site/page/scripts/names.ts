// The names that the page's markup, its style and its code share with the check that opens it.

export const NAMES = {
  appName: '.bar__name',
  bar: '.bar',
  close: '.screen__close',
  device: '.device',
  frame: '.frame',
  lone: '.node--lone',
  looking: 'is-looking',
  node: '.node',
  on: 'is-on',
  open: 'is-open',
  part: '.part',
  partLink: '.bar__part',
  partTitle: '.part__title',
  placed: '[data-screen]',
  screen: '.screen',
  screens: '.screens',
  skip: '.skip',
  switch: '.switch__device',
  without: '.without',
} as const;

export type Names = typeof NAMES;
