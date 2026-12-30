// Draws the opening, the branching tree and a page for each screen from data.js, which map.py writes beside it.
// Another map joins by adding an entry to MAPS, and a new kind of frame by adding to LOOKS and journey.css.
'use strict';

const $ = (selector, from = document) => from.querySelector(selector);
const $$ = (selector, from = document) => [...from.querySelectorAll(selector)];
const calm = matchMedia('(prefers-reduced-motion: reduce)');
const narrow = matchMedia('(max-width: 759px)');
const EASE = 'cubic-bezier(.32, .72, 0, 1)';

// `edge` is a body's width as a share of its glass, and `small` repeats the next four for a phone.
// The four are its glass in the opening, alone, as a way on, and in the tree as a share of the page.
const LOOKS = {
  phone: {
    edge: 1.076,
    hero: 360,
    alone: 350,
    way: 164,
    tree: 0.138,
    small: [230, 256, 150, 118],
  },
  'fold-closed': {
    edge: 1.068,
    hero: 480,
    alone: 440,
    way: 176,
    tree: 0.15,
    small: [270, 300, 152, 136],
  },
  'fold-open': {
    edge: 1.044,
    hero: 600,
    alone: 580,
    way: 232,
    tree: 0.172,
    small: [325, 325, 154, 158],
  },
  tablet: {
    edge: 1.068,
    hero: 540,
    alone: 480,
    way: 180,
    tree: 0.166,
    small: [290, 300, 152, 140],
  },
  window: { edge: 1, hero: 640, alone: 640, way: 250, tree: 0.178, small: [330, 338, 156, 164] },
};

// These class names, directions and values come up again and again below.
const [FRAME, NODE, STAGE, STAGED, VIEW, WAY] = [
  '.frame',
  '.node',
  '.stage',
  '.stage .frame',
  '.view',
  '.way',
];
const [DOWN, RIGHT, PENCIL, INK, OFF, TRUNK, REST] = [
  'down',
  'right',
  'pencil',
  'ink',
  'off',
  'trunk',
  'none',
];

const map = $('.map'),
  close = $('.sheet');
let atlas = MAPS[0],
  kind = '',
  chart,
  view = null,
  wanted = null;
const drawn = new Set();

function make(tag, name, inside = '') {
  const made = document.createElement(tag);
  if (name) made.className = name;
  made.innerHTML = inside;
  return made;
}
const div = (name, inside) => make('div', name, inside);
// Moves the page at once, or smoothly where motion is welcome.
const jump = (by) => scrollBy({ top: by, behavior: 'instant' });
const glide = (top) => scrollTo({ top, behavior: calm.matches ? 'auto' : 'smooth' });
const safe = (words) => words.replace(/[&<>"]/g, (c) => `&#${c.charCodeAt(0)};`);
const sizeOf = (key) => chart.nodes[key].size ?? chart.size;
// A window much taller than its device's screen, such as one of settings, is narrower than the rest.
const slim = (key) =>
  sizeOf(key)[1] / sizeOf(key)[0] > (1.6 * chart.size[1]) / chart.size[0] ? 0.68 : 1;
// A page that is one file holds one picture of each screen, whatever its size.
const picture = (key, size) =>
  typeof INSIDE === 'undefined' ? `img/${kind}/${size}/${key}.jpg` : INSIDE[`${kind}/${key}`];
const address = (key) => `#${kind}${key ? '/' + key : ''}`;

function frame(key, width, large) {
  const node = chart.nodes[key],
    [across, down] = sizeOf(key);
  const inside = node.picture
    ? `<img data-src="${picture(key, 'small')}" width="${across}" height="${down}" alt="${safe(node.title)}" draggable="false">` +
      (large ? `<img class="large" width="${across}" height="${down}" alt="">` : '')
    : `<span>${safe(chart.labels.missing)}</span>`;
  const size =
    (width ? `--w:${width * slim(key)}px;` : `--tall:${down / across};`) +
    (slim(key) < 1 ? '--round:.034;' : '');
  return `<span class="frame ${chart.frame}${node.picture ? '' : ' blank'}" style="${size}--across:${across};--down:${down}"><span class="black"><span class="glass">${inside}</span></span></span>`;
}

function trail(key) {
  const way = [key];
  for (
    let up;
    (up = Object.keys(chart.nodes).find((name) => chart.nodes[name].children.includes(way[0])));
  )
    way.unshift(up);
  return way;
}
const below = (key) => chart.nodes[key].children.flatMap((child) => [child, ...below(child)]);

// Three pictures load at a time, newest request first, since a small home server drops more than a few.
const queue = [],
  loads = new Map();
let busy = 0;
function load(from, urgent) {
  if (!loads.has(from))
    loads.set(
      from,
      new Promise((done) => queue[urgent ? 'unshift' : 'push']({ from, done, tries: 0 }))
    );
  else if (urgent) {
    const at = queue.findIndex((one) => one.from === from);
    if (at > 0) queue.unshift(...queue.splice(at, 1));
  }
  pull();
  return loads.get(from);
}
function pull() {
  while (busy < 3 && queue.length) {
    const one = queue.shift(),
      image = new Image();
    busy++;
    image.onload = () => {
      busy--;
      one.done();
      pull();
    };
    image.onerror = () => {
      busy--;
      if (one.tries++ < 4)
        setTimeout(() => {
          queue.push(one);
          pull();
        }, 300 * one.tries);
      pull();
    };
    image.src = one.from;
  }
}
function fill(within, urgent) {
  for (const image of $$('img[data-src]', within)) {
    const from = image.dataset.src;
    image.removeAttribute('data-src');
    load(from, urgent).then(() => {
      image.src = from;
    });
  }
}

// Side by side: a parent stands over the middle of its children, and branches sit as close as their outlines allow.
function wide(keys) {
  const lay = (key) => {
    const spots = [[key, 0, 0]],
      kids = beside(chart.nodes[key].children.map(lay));
    if (kids.length) {
      const roots = kids.filter((spot) => spot[2] === 0),
        middle = (roots[0][1] + roots[roots.length - 1][1]) / 2;
      for (const [name, x, depth] of kids) spots.push([name, x - middle, depth + 1]);
    }
    return spots;
  };
  const beside = (groups) => {
    const all = [],
      edge = [];
    for (const group of groups) {
      const push = all.length
        ? Math.max(
            ...group.map(([, x, depth]) =>
              edge[depth] === undefined ? -Infinity : edge[depth] + 1 - x
            )
          )
        : 0;
      for (const [name, x, depth] of group) all.push([name, x + push, depth]);
      for (const [, x, depth] of all) edge[depth] = Math.max(edge[depth] ?? -Infinity, x);
    }
    const least = Math.min(...all.map((spot) => spot[1]));
    return all.map(([name, x, depth]) => [name, x - least, depth]);
  };
  return beside(keys.map(lay));
}

const wave = (at, much = 1) => much * (1.7 * Math.sin(at / 83) + 0.9 * Math.sin(at / 37 + 1.3));

// A soft line through points sampled along a straight run, so it looks drawn by a steady hand.
function run(from, to, still, across, much) {
  const steps = Math.max(1, Math.round(Math.abs(to - from) / 22)),
    points = [];
  for (let i = 0; i <= steps; i++) {
    const at = from + ((to - from) * i) / steps,
      ends = Math.min(1, Math.min(i, steps - i) / 2);
    const off = still + wave(at, much) * ends;
    points.push(across ? [at, off] : [off, at]);
  }
  let path = '';
  for (let i = 1; i < points.length; i++) {
    const [x, y] = points[i],
      next = points[i + 1];
    path += next
      ? `Q${x.toFixed(1)} ${y.toFixed(1)} ${((x + next[0]) / 2).toFixed(1)} ${((y + next[1]) / 2).toFixed(1)}`
      : `L${x.toFixed(1)} ${y.toFixed(1)}`;
  }
  return path;
}

// One stretch of a line: which way it is uncovered, its path, its box, and a dot at its end.
function stretch(way, start, path, box, dot) {
  return { way, path: `M${start[0].toFixed(1)} ${start[1].toFixed(1)}${path}`, box, dot };
}

// A line grows by this many pixels each millisecond.
const SPEED = 1.5;

function line(key, stretches, late = 0) {
  const group = div('line off');
  group.dataset.line = key;
  for (const layer of [PENCIL, INK]) {
    if (layer === INK && chart.nodes[key] && !chart.nodes[key].picture) continue;
    const held = div(layer);
    held.dataset.line = key;
    let wait = late + (layer === INK ? 260 : 0);
    for (const { way, path, box, dot } of stretches) {
      const pad = 8,
        [x1, y1, x2, y2] = box,
        left = Math.min(x1, x2) - pad,
        top = Math.min(y1, y2) - pad;
      const w = Math.abs(x2 - x1) + 2 * pad,
        h = Math.abs(y2 - y1) + 2 * pad;
      const time = Math.max(160, Math.min(1000, (way === DOWN ? h : w) / SPEED));
      const wipe = div(
        `wipe ${way}`,
        `<svg width="${w}" height="${h}" viewBox="${left} ${top} ${w} ${h}" aria-hidden="true"><path d="${path}"/>${dot ? `<circle cx="${dot[0]}" cy="${dot[1]}" r="${layer === INK ? 5.5 : 4}"/>` : ''}</svg>`
      );
      wipe.style.cssText = `left:${left}px;top:${top}px;width:${w}px;height:${h}px;--time:${time}ms;--late:${wait}ms`;
      held.append(wipe);
      wait += time;
    }
    group.append(held);
    if (layer === PENCIL) group.arrives = wait;
  }
  return group;
}

function draw() {
  const small = narrow.matches,
    look = LOOKS[chart.frame];
  const [across, down] = chart.size;
  const first = chart.first;
  document.documentElement.style.setProperty(
    '--hero',
    (small ? look.small[0] : Math.min(look.hero, innerWidth * (across > down ? 0.42 : 0.36))) + 'px'
  );
  document.documentElement.style.setProperty(
    '--alone',
    (small ? look.small[1] : Math.min(look.alone, innerWidth * 0.42)) + 'px'
  );
  document.documentElement.style.setProperty(
    '--way',
    (small ? look.small[2] : (innerWidth < 1100 ? look.way * 0.9 : look.way) * look.edge) + 'px'
  );
  map.replaceChildren();
  map.className = across > down ? 'low' : '';

  const hero = make(
    'section',
    'hero',
    `<div><h1>${safe(atlas.headline)}</h1><p>${safe(chart.says)}</p><p>${safe(chart.labels.choose)}</p></div>`
  );
  const start = make('a', 'node', `<span class="lift">${frame(first, 0, true)}</span>`);
  start.href = address(first);
  start.dataset.node = first;
  start.setAttribute('aria-label', chart.nodes[first].title);
  start.style.width = 'fit-content';
  start.style.position = 'relative';
  hero.append(start);
  map.append(hero);
  fill(start, true);
  sharpen(start, first);

  const lines = div('lines');
  map.append(lines);
  const trunk = small ? 26 : hero.firstChild.offsetLeft;
  const parts = [
    ...chart.sections,
    ...(chart.outside.length ? [{ ...chart.elsewhere, branches: chart.outside, alone: true }] : []),
  ];

  // The first line leaves the phone, underlines the title, and turns down the page.
  const headline = $('h1', hero),
    radius = small ? 20 : 30;
  const body = $(FRAME, start),
    at = place(body);
  const under = small
    ? at.top + at.height * 0.86
    : place(headline).top + headline.offsetHeight + 22;
  const leaves = at.left + 6;
  let from = under + radius;
  const heroTurn = `Q${trunk} ${under} ${trunk} ${under + radius}`;

  for (const [index, part] of parts.entries()) {
    const section = make(
      'section',
      'part',
      `<header><h2>${safe(part.title)}</h2><p>${safe(part.says)}</p></header>`
    );
    const tree = div('tree');
    section.append(tree);
    map.append(section);
    const width = tree.clientWidth;
    const laid = small ? [] : wide(part.branches),
      span = Math.max(0, ...laid.map((spot) => spot[1]));
    // Many branches side by side make each one smaller, so none stands over the next.
    const room = (width - 8 * span) / (span + 1) / look.edge,
      usual = Math.max(chart.frame === 'phone' ? 146 : 152, width * look.tree);
    const glass = small ? look.small[3] : Math.min(usual, room);
    const outer = glass * look.edge;
    const high = (key) => glass * slim(key) * (sizeOf(key)[1] / sizeOf(key)[0] + look.edge - 1);
    const reach = part.alone ? 58 : 128,
      spots = new Map();
    tree.style.setProperty('--outer', outer + 'px');
    const put = (key, x, y) => {
      const node = chart.nodes[key],
        says = tapOn(key),
        item = make('a', 'node off');
      item.href = address(key);
      item.dataset.node = key;
      item.innerHTML = `<span class="rise"><span class="lift">${frame(key, glass)}</span><b>${safe(node.title)}</b></span><span class="beside">${says ? `<span class="tap">${safe(says)}</span>` : ''}<b>${safe(node.title)}</b></span>`;
      item.style.left = x + 'px';
      item.style.top = y + 'px';
      tree.append(item);
      spots.set(key, { x, y, item });
      return item;
    };

    if (small) {
      let y = part.alone ? 0 : 26;
      const lay = (key, depth) => {
        put(key, depth * 26, y).style.right = '0';
        y += high(key) + 40;
        for (const child of chart.nodes[key].children) lay(child, depth + 1);
      };
      for (const key of part.branches) lay(key, 0);
      tree.style.height = y + 'px';
    } else {
      const deep = Math.max(...laid.map((spot) => spot[2]));
      const pitch = Math.min((width - outer) / Math.max(span, 1), outer * 1.72);
      const tops = [reach];
      for (let depth = 0; depth <= deep; depth++) {
        const row = laid
          .filter((spot) => spot[2] === depth)
          .map(([key, x]) => put(key, x * pitch, tops[depth]));
        tops[depth + 1] = tops[depth] + Math.max(...row.map((item) => item.offsetHeight)) + 156;
      }
      tree.style.height = tops[deep + 1] - 156 + 'px';
      // What to tap sits against the line, over the phone it leads to.
      for (const [key, { x, item }] of spots) {
        if (!tapOn(key)) continue;
        const tap = make('span', 'tap', safe(tapOn(key)));
        tap.style.cssText = `left:${outer / 2 + 15}px;width:max-content;max-width:${Math.min(190, pitch - 34, Math.max(84, width - x - outer / 2 + 8))}px;bottom:calc(100% + 24px)`;
        item.append(tap);
      }
    }
    if (part.alone) continue;

    // The lines, once every phone stands in its place.
    const origin = place(tree),
      ends = [];
    for (const [key, { x, y, item }] of spots) {
      const parent = trail(key).at(-2),
        up = spots.get(parent),
        left = origin.left + x,
        top = origin.top + y;
      const middle = left + outer / 2,
        stretches = [];
      if (small) {
        const rail = up ? origin.left + up.x + 12 : trunk,
          turn = top + 52,
          begin = up ? origin.top + up.y + high(parent) + 8 : turn - 20;
        if (up)
          stretches.push(
            stretch(DOWN, [rail, begin], run(begin, turn - 16, rail, false, 0.5), [
              rail,
              begin,
              rail,
              turn - 16,
            ])
          );
        stretches.push(
          stretch(
            RIGHT,
            [rail, turn - 16],
            `Q${rail} ${turn} ${rail + 12} ${turn}` +
              (left - rail > 26
                ? run(rail + 12, left - 7, turn, true, 0.4)
                : `L${left - 7} ${turn}`),
            [rail, turn - 16, left - 7, turn],
            [left - 7, turn]
          )
        );
        ends.push(up ? 0 : turn - 16);
      } else {
        const over = top - 14;
        if (!up) {
          const bus = origin.top + 26;
          stretches.push(
            stretch(
              RIGHT,
              [trunk, bus - radius],
              `Q${trunk} ${bus} ${trunk + radius} ${bus}` +
                run(trunk + radius, middle - radius, bus, true),
              [trunk, bus - radius, middle - radius, bus + 2]
            )
          );
          stretches.push(
            stretch(
              DOWN,
              [middle - radius, bus],
              `Q${middle} ${bus} ${middle} ${bus + radius}` +
                run(bus + radius, over, middle, false, 0.6),
              [middle - radius, bus, middle, over],
              [middle, over]
            )
          );
          ends.push(bus - radius);
        } else {
          const stem = origin.left + up.x + outer / 2,
            begin = origin.top + up.y + up.item.offsetHeight + 12,
            bus = top - 104,
            way = Math.sign(Math.round(middle - stem));
          if (!way)
            stretches.push(
              stretch(
                DOWN,
                [stem, begin],
                run(begin, over, stem, false, 0.8),
                [stem, begin, stem, over],
                [stem, over]
              )
            );
          else {
            const bend = 24;
            stretches.push(
              stretch(DOWN, [stem, begin], run(begin, bus - bend, stem, false, 0.5), [
                stem,
                begin,
                stem,
                bus - bend,
              ])
            );
            stretches.push(
              stretch(
                way > 0 ? RIGHT : 'left',
                [stem, bus - bend],
                `Q${stem} ${bus} ${stem + way * bend} ${bus}` +
                  run(stem + way * bend, middle - way * bend, bus, true),
                [stem, bus - bend, middle - way * bend, bus + 2]
              )
            );
            stretches.push(
              stretch(
                DOWN,
                [middle - way * bend, bus],
                `Q${middle} ${bus} ${middle} ${bus + bend}` +
                  run(bus + bend, over, middle, false, 0.5),
                [middle - way * bend, bus, middle, over],
                [middle, over]
              )
            );
          }
        }
      }
      lines.append(line(key, stretches));
    }

    // The trunk runs from the last part to this one.
    const reached = Math.max(...ends),
      stretches = [];
    if (!index)
      stretches.push(
        stretch(
          'left',
          [leaves, under],
          run(leaves, trunk + radius, under, true, small ? 0.6 : 1.5) + heroTurn,
          [leaves, under - 3, trunk, under + radius]
        )
      );
    stretches.push(
      stretch(DOWN, [trunk, from], run(from, reached, trunk, false, 0.8), [
        trunk,
        from,
        trunk,
        reached,
      ])
    );
    const piece = line(TRUNK, stretches, index ? 0 : 350);
    piece.dataset.keys = part.branches.join(' ');
    piece.dataset.part = index;
    // A trunk is drawn once the reader reaches its top, which this mark stands over.
    const mark = div('mark');
    mark.style.cssText = `top:${index ? from : 0}px;height:${reached - (index ? from : 0)}px`;
    piece.append(mark);
    lines.append(piece);
    from = reached;
  }
  $('.parts').innerHTML = parts
    .map((part) => `<button type="button">${safe(part.title.replace(/\.$/, ''))}</button>`)
    .join('');
  fill(map);
  watch();
  reading();
}

function tapOn(key) {
  const parent = trail(key).at(-2);
  return parent && chart.nodes[parent].ways.find(([to]) => to === key)?.[1];
}

// Where something stands on the map, whatever is moving.
function place(item) {
  let left = 0,
    top = 0,
    width = item.offsetWidth,
    height = item.offsetHeight;
  for (; item && item !== map; item = item.offsetParent) {
    left += item.offsetLeft;
    top += item.offsetTop;
  }
  return { left, top, width, height };
}

// A node goes by its name, and a trunk by the part it leads to.
const named = (item) => item.dataset.node ?? TRUNK + item.closest('.line').dataset.part;
const lineOf = (item) =>
  item.dataset.node
    ? $(`.line[data-line="${CSS.escape(item.dataset.node)}"]`)
    : item.closest('.line');

let watcher;
function watch() {
  watcher?.disconnect();
  const show = (item) => {
    const key = named(item);
    watcher.unobserve(item);
    if (drawn.has(key)) return;
    drawn.add(key);
    const its = lineOf(item);
    its?.classList.remove(OFF);
    if (item.dataset.node)
      setTimeout(
        () => item.classList.remove(OFF),
        calm.matches ? 0 : Math.max(0, (its?.arrives ?? 100) - 240)
      );
  };
  watcher = new IntersectionObserver(
    (seen) => {
      for (const { target, isIntersecting, boundingClientRect } of seen)
        if (isIntersecting || boundingClientRect.bottom < 0) show(target);
    },
    { rootMargin: '0px 0px -8% 0px' }
  );
  for (const item of $$('.node.off, .mark', map)) {
    const key = named(item);
    if (calm.matches || drawn.has(key)) {
      item.classList.remove(OFF);
      lineOf(item)?.classList.remove(OFF);
    } else watcher.observe(item);
  }
}

let resting;
function focusOn(key) {
  clearTimeout(resting);
  resting = setTimeout(
    () => {
      const on = key && key !== chart.first ? new Set([...trail(key), ...below(key)]) : null;
      map.classList.toggle('focus', !!on);
      if (!on) return;
      for (const item of $$(NODE, map)) item.classList.toggle('on', on.has(item.dataset.node));
      let reached = false;
      for (const piece of $$('.line[data-line=trunk]', map).reverse()) {
        reached ||= piece.dataset.keys.split(' ').some((name) => on.has(name));
        $('.ink', piece).classList.toggle('on', reached);
      }
      for (const ink of $$('.ink:not([data-line=trunk])', map))
        ink.classList.toggle('on', on.has(ink.dataset.line));
    },
    key ? 140 : 220
  );
}
map.addEventListener('pointerover', (event) => {
  if (event.pointerType === 'mouse') focusOn(event.target.closest(NODE)?.dataset.node);
});
map.addEventListener('pointerleave', () => focusOn());
map.addEventListener('focusin', (event) => {
  if (event.target.matches(':focus-visible')) focusOn(event.target.closest(NODE)?.dataset.node);
});
map.addEventListener('focusout', () => focusOn());

// Puts the large picture over the small one once it is ready to paint.
function sharpen(within, key) {
  const large = $('img.large', within);
  if (!large) return;
  const from = picture(key, 'large');
  load(from, true)
    .then(() => {
      large.src = from;
      return large.decode?.();
    })
    .then(
      () => large.classList.add('ready'),
      () => {}
    );
}

// A way on is this wide in a window of this size, before its frame.
const wayWide = () => {
  const { edge, small, way } = LOOKS[chart.frame];
  if (narrow.matches) return small[2] / edge;
  return innerWidth < 1100 ? way * 0.9 : way;
};

function build(key) {
  const node = chart.nodes[key],
    way = trail(key);
  const steps = way
    .slice(0, -1)
    .map((name) => `<li><a href="${address(name)}">${safe(chart.nodes[name].title)}</a></li>`)
    .join('');
  const ways = node.ways
    .map(
      ([to, says]) =>
        `<a class="way" href="${address(to)}" data-to="${to}">${frame(to, wayWide())}<b>${safe(says)}</b><span class="to">${safe(chart.nodes[to].title)}</span></a>`
    )
    .join('');
  const made = make(
    'article',
    'view',
    `
    <nav class="crumbs" aria-label="${safe(chart.labels.where)}"><ol><li><a href="${address()}">${safe(atlas.title)}</a></li>${steps}<li aria-current="page">${safe(node.title)}</li></ol>
      <a class="x" href="${address()}" aria-label="${safe(chart.labels.back)}"><svg viewBox="0 0 12 12"><path d="M1 1l10 10M11 1L1 11"/></svg></a></nav>
    <div class="look"><div class="stage">${frame(key, 0, true)}</div>
      <div class="words"><h1 tabindex="-1">${safe(node.title)}</h1><p>${safe(node.says)}</p><p class="requirement">${safe(chart.labels.requirement)} ${safe(node.requirement)}</p></div>
      <div class="on-from">${ways ? `<h2>${safe(chart.labels.next)}</h2><div class="ways">${ways}</div>` : ''}</div></div>`
  );
  made.dataset.key = key;
  fill($('.on-from', made), true);
  fill($(STAGE, made), true);
  return made;
}

const long = () => (calm.matches ? 160 : 540);
const move = (item, frames, time = long(), more = {}) =>
  item.animate(frames, { duration: time, easing: EASE, fill: 'forwards', ...more });
// The same, for a move that ends where the item already rests: letting go of it keeps the text sharp.
function arrive(item, frames, time, more) {
  const moving = move(item, frames, time, { fill: 'backwards', ...more });
  moving.finished.then(
    () => moving.cancel(),
    () => {}
  );
  return moving;
}

// Grows a phone from where `from` was to where it now stands. Only its transform changes.
function grow(stage, from) {
  const body = $(FRAME, stage),
    to = body.getBoundingClientRect();
  if (calm.matches || !from)
    return arrive(stage, [{ opacity: 0 }, { opacity: 1 }], calm.matches ? 160 : 260);
  return arrive(body, [
    { transform: shift(from, to) },
    { transform: 'translate(0px, 0px) scale(1)' },
  ]);
}
const shift = (from, to) =>
  `translate(${from.left - to.left}px, ${from.top - to.top}px) scale(${from.width / to.width})`;

function shade(to) {
  let sheet = $('.shade', close);
  const now = sheet ? getComputedStyle(sheet).opacity : 0;
  if (!sheet) {
    sheet = div('shade');
    close.prepend(sheet);
  }
  for (const old of sheet.getAnimations()) old.cancel();
  return move(sheet, [{ opacity: now }, { opacity: to }], calm.matches ? 160 : to ? 340 : 420, {
    easing: 'ease-out',
  });
}

function settle(item, sideways, late = 90) {
  for (const [index, part] of ['.crumbs', '.words', '.on-from'].entries()) {
    const found = $(part, item);
    if (calm.matches) arrive(found, [{ opacity: 0 }, { opacity: 1 }]);
    else
      arrive(
        found,
        [
          { opacity: 0, transform: `translate(${sideways}px, ${sideways ? 0 : 14}px)` },
          { opacity: 1, transform: REST },
        ],
        480,
        { delay: late + index * 45 }
      );
  }
}

function open(key, moved) {
  const before = view,
    onMap = $(`.node[data-node="${CSS.escape(key)}"]`, map);
  const tapped = before ? $$(WAY, before).find((way) => way.dataset.to === key) : null;
  const back = before && trail(before.dataset.key).slice(0, -1).includes(key);
  let source = tapped && $(FRAME, tapped).getBoundingClientRect();
  if (!before && onMap) source = $(FRAME, onMap).getBoundingClientRect();
  if (source && (source.bottom < 0 || source.top > innerHeight)) source = null;
  // Changed my mind on the way back: the same phone turns round from where it is now.
  const going = !before && $(VIEW, close);
  if (going && going.dataset.key === key) source = $(STAGED, going).getBoundingClientRect();
  for (const old of $$(VIEW, close)) if (old !== before) old.remove();

  view = build(key);
  close.hidden = false;
  document.documentElement.classList.add('looking');
  if (before) {
    const scrolled = close.scrollTop;
    before.classList.add('leaving');
    before.style.transform = `translateY(${-scrolled}px)`;
    before.inert = true;
  }
  close.append(view);
  close.scrollTop = 0;
  sharpen($(STAGE, view), key);
  const stage = $(STAGE, view);

  if (before) {
    const scrolled = before.style.transform,
      away = back ? 120 : -120;
    if (tapped) $(FRAME, tapped).style.visibility = 'hidden';
    move(
      before,
      calm.matches
        ? [{ opacity: 1 }, { opacity: 0 }]
        : [
            { opacity: 1, transform: scrolled },
            { opacity: 0, transform: `translateX(${away}px) ${scrolled}` },
          ],
      300
    ).finished.then(
      () => before.remove(),
      () => {}
    );
    if (source) grow(stage, source);
    else if (calm.matches) grow(stage);
    else
      arrive(stage, [
        { opacity: 0, transform: `translateX(${back ? -160 : 160}px)` },
        { opacity: 1, transform: REST },
      ]);
    settle(view, back ? -40 : 40);
  } else {
    shade(1);
    grow(stage, source);
    settle(view, 0, 160);
  }
  away(key);
  map.inert = true;
  if (moved) $('h1', view).focus({ preventScroll: true });
}

// The phone on the map is the one that grew, so its place stays empty while it is away.
function away(key) {
  for (const item of $$(NODE, map)) item.classList.toggle('away', item.dataset.node === key);
}

function shut() {
  if (!view) return;
  // The address may have changed device too, and that one may lack this screen.
  const leaving = view,
    named = chart.instead[view.dataset.key] ?? view.dataset.key,
    key = chart.nodes[named] ? named : chart.first,
    home = $(`.node[data-node="${CSS.escape(key)}"]`, map),
    body = $(STAGED, leaving);
  view = null;
  $$('.view.leaving', close).forEach((old) => old.remove());
  map.inert = false;
  document.documentElement.classList.remove('looking');
  // A screen reached by its ways on may stand elsewhere on the map, so the map goes there first.
  const seen = home.getBoundingClientRect();
  if (seen.bottom < 120 || seen.top > innerHeight - 120)
    jump(seen.top + seen.height / 2 - innerHeight / 2);
  for (const name of [...trail(key), ...below(key)]) drawn.add(name);
  watch();
  const now = body.getBoundingClientRect(),
    visible = now.bottom > 0 && now.top < innerHeight;
  for (const moving of body.getAnimations()) moving.cancel();
  const rest = body.getBoundingClientRect(),
    to = $(FRAME, home).getBoundingClientRect();
  leaving.inert = true;
  for (const part of $$('.crumbs, .words, .on-from', leaving)) {
    const seenAt = getComputedStyle(part).opacity;
    move(part, [{ opacity: seenAt }, { opacity: 0 }], 180);
  }
  shade(0);
  const ending =
    calm.matches || !visible
      ? move($(STAGE, leaving), [{ opacity: 1 }, { opacity: 0 }], 160)
      : move(body, [{ transform: shift(now, rest) }, { transform: shift(to, rest) }], 500);
  const done = () => {
    if (view) return;
    close.hidden = true;
    close.replaceChildren();
    away();
  };
  ending.finished.then(done, () => {});
  home.focus({ preventScroll: true });
  focusOn();
}

// Marks the chosen one of a few in the words a screen reader listens for.
function choose(item, chosen) {
  if (chosen) item.setAttribute('aria-current', 'true');
  else item.removeAttribute('aria-current');
}

function bar() {
  const kinds = Object.keys(atlas.variants),
    held = $('.switch'),
    key = view?.dataset.key;
  if (!held.children.length)
    held.innerHTML =
      '<i></i>' +
      kinds
        .map((name) => `<a data-kind="${name}">${safe(atlas.variants[name].title)}</a>`)
        .join('');
  held.style.setProperty('--count', kinds.length);
  held.style.setProperty('--at', kinds.indexOf(kind));
  for (const item of $$('a', held)) {
    const name = item.dataset.kind,
      other = atlas.variants[name];
    item.href = `#${name}` + (key ? '/' + (other.instead[key] ?? key) : '');
    choose(item, name === kind);
  }
  const tabs = $('.tabs');
  tabs.hidden = MAPS.length < 2;
  if (!tabs.hidden) {
    tabs.innerHTML = MAPS.map(
      (one) => `<a href="#${Object.keys(one.variants)[0]}">${safe(one.title)}</a>`
    ).join('');
    $$('a', tabs).forEach((tab, index) => choose(tab, MAPS[index] === atlas));
  }
  $('.name').href = address();
  document.title = key
    ? `${chart.nodes[key].title}, ${atlas.app}`
    : atlas.headline.replace(/\.$/, '');
}

function change(to) {
  // Keep looking at the same screen: note the one nearest the middle, and put it back there.
  const middle = innerHeight / 2,
    near =
      chart &&
      scrollY > 200 &&
      $$(NODE, map)
        .map((item) => [item.dataset.node, item.getBoundingClientRect()])
        .sort(
          (a, b) =>
            Math.abs(a[1].top + a[1].height / 2 - middle) -
            Math.abs(b[1].top + b[1].height / 2 - middle)
        )[0];
  const again = !!chart;
  atlas = MAPS.find((one) => one.variants[to]);
  kind = to;
  chart = atlas.variants[to];
  if (again && near) for (const name of Object.keys(chart.nodes)) drawn.add(name);
  draw();
  if (near) {
    const same = $(`.node[data-node="${CSS.escape(chart.instead[near[0]] ?? near[0])}"]`, map),
      box = same.getBoundingClientRect();
    jump(box.top + box.height / 2 - middle);
  }
  if (again && !view) {
    arrive(map, [{ opacity: 0 }, { opacity: 1 }], 380, { easing: 'ease-out' });
    if (!calm.matches)
      for (const item of $$('.node .lift', map))
        arrive(item, [{ transform: 'scale(.95)' }, { transform: 'scale(1)' }], 520);
  }
}

function go() {
  const every = MAPS.flatMap((one) => Object.keys(one.variants));
  let [name, key] = decodeURIComponent(location.hash.slice(1)).split('/');
  // An address from before the map had devices names a screen alone, which is the first device's.
  if (!every.includes(name)) [name, key] = [every[0], name];
  const swapped = name !== kind,
    firstTime = !chart;
  if (swapped) change(name);
  key = chart.instead[key] ?? key;
  if (!chart.nodes[key]) key = null;
  if (key && swapped && view) {
    // The same screen on another device: only its frame and its ways on change.
    view.remove();
    view = null;
    $$(VIEW, close).forEach((old) => old.remove());
    view = build(key);
    close.append(view);
    sharpen($(STAGE, view), key);
    if (!calm.matches)
      arrive(
        $(STAGE, view),
        [
          { opacity: 0, transform: 'scale(.96)' },
          { opacity: 1, transform: REST },
        ],
        460
      );
    settle(view, 0, 0);
    away(key);
  } else if (key && view?.dataset.key !== key) {
    if (firstTime)
      $(`.node[data-node="${CSS.escape(key)}"]`, map).scrollIntoView({
        block: 'center',
        behavior: 'instant',
      });
    open(key, !firstTime);
  } else if (!key) shut();
  bar();
}

addEventListener('hashchange', go);
addEventListener('keydown', (event) => {
  if (event.key !== 'Escape' || !view || event.defaultPrevented) return;
  location.hash = address(trail(view.dataset.key).at(-2));
});
// The top of the map again, for a click on the name while it is already open.
$('.name').addEventListener('click', () => {
  if (!view) glide(0);
});
for (const event of ['pointerover', 'focusin'])
  document.addEventListener(event, ({ target }) => {
    const key = target.closest?.('.node, .way')?.getAttribute('href')?.split('/')[1];
    if (key && chart.nodes[key]?.picture && wanted !== key) {
      wanted = key;
      load(picture(key, 'large'), true);
    }
  });
// The bar names the part being read, and a click on a name goes there.
function reading() {
  document.documentElement.classList.toggle('scrolled', scrollY > 8);
  const tops = $$('.part', map).map(
    (part) => part.getBoundingClientRect().top < innerHeight * 0.45
  );
  $$('.parts button').forEach((name, index) => choose(name, index === tops.lastIndexOf(true)));
}
$('.parts').addEventListener('click', ({ target }) => {
  const index = $$('.parts button').indexOf(target.closest('button'));
  if (index >= 0) glide(place($$('.part', map)[index]).top + 34);
});
addEventListener('scroll', reading, { passive: true });
let width = innerWidth,
  resized;
addEventListener('resize', () => {
  // On a phone, the browser's bars come and go without changing the width.
  if (innerWidth === width && narrow.matches) return;
  clearTimeout(resized);
  resized = setTimeout(() => {
    width = innerWidth;
    const open = view?.dataset.key;
    draw();
    if (!open) return;
    away(open);
    for (const way of $$(WAY, view))
      $(FRAME, way).style.setProperty('--w', `${wayWide() * slim(way.dataset.to)}px`);
  }, 120);
});
go();
