// The names of the page's parts, which the check hands to what it runs in there.

export const NAMES = {
  bezel: '.stage .frame',
  chosen: '[aria-current]',
  device: '.switch a',
  hidden: 'hidden',
  line: '.line:not(.off) .mark',
  map: '#map',
  node: '.tree .node',
  part: 'section.part',
  sheet: '#close',
  start: '.hero .node',
  view: '.view',
  way: '.way',
} as const;

export type Names = typeof NAMES;
