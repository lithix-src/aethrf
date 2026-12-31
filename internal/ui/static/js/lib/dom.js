// Builds page elements. Text always goes in as text, so nothing that came from outside can
// become markup.

// The version of the page that is open, and the address of one of its files.
export const version = /\/v-([^/]+)\//.exec(import.meta.url)?.[1] || '';
export const asset = (name) => new URL(`../../${name}`, import.meta.url).pathname;

const SVG = 'http://www.w3.org/2000/svg';

function fill(el, props, children) {
  for (const [key, value] of Object.entries(props || {})) {
    if (value === undefined || value === null || value === false) continue;
    if (key.startsWith('on')) el.addEventListener(key.slice(2), value);
    else if (key === 'vars') for (const [name, v] of Object.entries(value)) el.style.setProperty(name, v);
    else if (key === 'value' || key === 'checked' || key === 'disabled') el[key] = value;
    else el.setAttribute(key, value === true ? '' : value);
  }
  put(el, ...children);
  return el;
}

export function put(el, ...children) {
  el.append(...children.flat(3).filter((c) => c !== null && c !== undefined && c !== false));
  return el;
}

export const h = (tag, props, ...children) => fill(document.createElement(tag), props, children);
export const s = (tag, props, ...children) => fill(document.createElementNS(SVG, tag), props, children);

export function swap(el, ...children) {
  el.replaceChildren();
  return put(el, ...children);
}

// region redraws only when what it depends on has changed, so a poll never takes the
// focus or a half-made click away.
export function region(props, depends, draw) {
  const el = h('div', props);
  let last;
  el.update = () => {
    const now = JSON.stringify(depends());
    if (now === last) return;
    last = now;
    swap(el, draw());
  };
  el.update();
  return el;
}

// narrow says whether the page has the width of a phone, as css/narrow.css does.
export const narrow = () => matchMedia('(max-width: 700px)').matches;

// ticking is text that changes by itself, such as an age or a countdown.
const clocks = new Set();
export function ticking(text, props) {
  const el = h('span', props, text());
  clocks.add(new WeakRef(Object.assign(el, { tick: () => { const t = text(); if (el.textContent !== t) el.textContent = t; } })));
  return el;
}
setInterval(() => {
  for (const ref of clocks) {
    const el = ref.deref();
    if (!el) clocks.delete(ref);
    else el.tick();
  }
}, 500);

const paths = {
  pulse: 'M2 12h4l3-8 5 16 3-8h5',
  search: 'M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14M16 16l5 5',
  history: 'M3 12a9 9 0 1 0 3-6.7L3 8M3 3v5h5M12 7v5l3 2',
  live: 'M12 10a2 2 0 1 0 0 4 2 2 0 0 0 0-4M8 8a6 6 0 0 0 0 8M16 8a6 6 0 0 1 0 8M5 5a10 10 0 0 0 0 14M19 5a10 10 0 0 1 0 14',
  screen: 'M3 5h18v12H3zM8 21h8',
  picture: 'M3 5h18v14H3zM3 16l5-5 4 4 3-3 6 6M15 9h1',
  expand: 'M4 9V4h5M15 4h5v5M20 15v5h-5M9 20H4v-5',
  sound: 'M4 9v6h4l5 4V5L8 9zM16 9a4 4 0 0 1 0 6M18.5 6.5a8 8 0 0 1 0 11',
  mic: 'M12 3a3 3 0 0 0-3 3v5a3 3 0 0 0 6 0V6a3 3 0 0 0-3-3M6 11a6 6 0 0 0 12 0M12 17v4M9 21h6',
  record: 'M12 7a5 5 0 1 0 0 10 5 5 0 0 0 0-10',
  queue: 'M8 6h13M8 12h13M8 18h13M3 6h1M3 12h1M3 18h1',
  records: 'M5 3h14v18H5zM9 7h6M9 11h6M9 15h3',
  recipes: 'M4 5h7v6H4zM13 5h7v6h-7zM4 13h7v6H4zM13 13h7v6h-7z',
  settings: 'M4 7h9M17 7h3M4 17h3M11 17h9M15 5v4M9 15v4',
  agent: 'M5 9h14v10H5zM12 9V5M12 5h.01M9 13v2M15 13v2M2 13v3M22 13v3',
  chip: 'M7 7h10v10H7zM10 10h4v4h-4zM9 3v4M15 3v4M9 17v4M15 17v4M3 9h4M3 15h4M17 9h4M17 15h4',
  warn: 'M12 3 2 20h20zM12 10v4M12 17v.5',
  info: 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18M12 11v5M12 8v.5',
  check: 'M5 12l5 5 9-10',
  stop: 'M6 6h12v12H6z',
  play: 'M7 4l12 8-12 8z',
  pause: 'M8 5v14M16 5v14',
  plus: 'M12 5v14M5 12h14',
  minus: 'M5 12h14',
  map: 'M12 21s7-6.5 7-11.5a7 7 0 0 0-14 0C5 14.5 12 21 12 21M12 7a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5',
  arrow: 'M5 12h14M13 6l6 6-6 6',
  tune: 'M5 4v7M5 15v5M12 4v3M12 11v9M19 4v9M19 17v3M3 13h4M10 9h4M17 15h4',
  link: 'M9 15l6-6M8 8H6a4 4 0 0 0 0 8h2M16 8h2a4 4 0 0 1 0 8h-2',
  fold: 'M12 6l-6 6 6 6M19 6l-6 6 6 6',
  unfold: 'M5 6l6 6-6 6M12 6l6 6-6 6',
  out: 'M13 4h6v16h-6M3 12h11M10 8l4 4-4 4',
  grip: 'M9 6v.01M15 6v.01M9 12v.01M15 12v.01M9 18v.01M15 18v.01',
  down: 'M12 4v11M7 11l5 5 5-5M4 20h16',
  lock: 'M6 11h12v9H6zM8 11V8a4 4 0 0 1 8 0v3',
};

export const icon = (name) => s('svg', { viewBox: '0 0 24 24', class: 'icon', 'aria-hidden': 'true' }, s('path', { d: paths[name] }));
