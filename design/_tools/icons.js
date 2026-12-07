/* icons.js — 线性图标，viewBox 24。按名字去重：每个图标只在 <defs> 里定义一次，正文用 <use> 引用。 */
const PATHS = {
  play: `<path d="M8 5.5v13l11-6.5z" fill="currentColor" stroke="none"/>`,
  pause: `<rect x="7" y="5" width="3.5" height="14" rx="1" fill="currentColor" stroke="none"/><rect x="13.5" y="5" width="3.5" height="14" rx="1" fill="currentColor" stroke="none"/>`,
  plus: `<path d="M12 5v14M5 12h14"/>`,
  search: `<circle cx="11" cy="11" r="7"/><path d="m20 20-3.6-3.6"/>`,
  home: `<path d="M4 10.5 12 4l8 6.5V20a1 1 0 0 1-1 1h-4.5v-6h-5v6H5a1 1 0 0 1-1-1z"/>`,
  film: `<rect x="3" y="4" width="18" height="16" rx="2.5"/><path d="M7 4v16M17 4v16M3 9h4M3 15h4M17 9h4M17 15h4"/>`,
  bookmark: `<path d="M6 4.5A1.5 1.5 0 0 1 7.5 3h9A1.5 1.5 0 0 1 18 4.5V21l-6-4-6 4z"/>`,
  user: `<circle cx="12" cy="8" r="4"/><path d="M4.5 21c1.2-4 4-6 7.5-6s6.3 2 7.5 6"/>`,
  tv: `<rect x="3" y="5" width="18" height="12.5" rx="2"/><path d="M8 21h8M12 17.5V21"/>`,
  download: `<path d="M12 4v11m-4.5-4.5L12 15l4.5-4.5M5 19.5h14"/>`,
  server: `<rect x="3.5" y="4" width="17" height="6.5" rx="1.6"/><rect x="3.5" y="13.5" width="17" height="6.5" rx="1.6"/><path d="M7 7.2h.01M7 16.7h.01"/>`,
  settings: `<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.6 1.6 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.6 1.6 0 0 0-1.8-.3 1.6 1.6 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.6 1.6 0 0 0-1-1.5 1.6 1.6 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.6 1.6 0 0 0 .3-1.8 1.6 1.6 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.6 1.6 0 0 0 1.5-1 1.6 1.6 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.6 1.6 0 0 0 1.8.3H9a1.6 1.6 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.6 1.6 0 0 0 1 1.5 1.6 1.6 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.6 1.6 0 0 0-.3 1.8V9a1.6 1.6 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.6 1.6 0 0 0-1.5 1z"/>`,
  chevronR: `<path d="m9 5 7 7-7 7"/>`,
  chevronL: `<path d="m15 5-7 7 7 7"/>`,
  chevronD: `<path d="m5 9 7 7 7-7"/>`,
  x: `<path d="M6 6l12 12M18 6 6 18"/>`,
  cast: `<path d="M4 9V6a1 1 0 0 1 1-1h14a1 1 0 0 1 1 1v12a1 1 0 0 1-1 1h-7"/><path d="M2.5 20a1.5 1.5 0 0 0 1.5 1.5"/><path d="M2.5 16a5.5 5.5 0 0 1 5.5 5.5"/><path d="M2.5 11.5a10 10 0 0 1 10 10"/>`,
  volume: `<path d="M4 9.5h3.5L12 5.5v13L7.5 14.5H4z"/><path d="M16 9a4 4 0 0 1 0 6M18.5 6.5a8 8 0 0 1 0 11"/>`,
  fullscreen: `<path d="M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5"/>`,
  subtitle: `<rect x="3" y="5" width="18" height="14" rx="2.5"/><path d="M7 12h4M13 12h4M7 15.5h6"/>`,
  episode: `<rect x="3.5" y="4" width="17" height="16" rx="2.5"/><path d="m10 9 5 3-5 3z"/>`,
  message: `<path d="M21 12a8 8 0 0 1-11.6 7.2L4 21l1.8-5.4A8 8 0 1 1 21 12z"/>`,
  grid: `<rect x="4" y="4" width="7" height="7" rx="1.5"/><rect x="13" y="4" width="7" height="7" rx="1.5"/><rect x="4" y="13" width="7" height="7" rx="1.5"/><rect x="13" y="13" width="7" height="7" rx="1.5"/>`,
  signal: `<path d="M5 18v-4M9.5 18V9M14 18V5.5M18.5 18v-7"/>`,
  check: `<path d="m5 12.5 4.5 4.5L19 7.5"/>`,
  star: `<path d="m12 3.5 2.6 5.6 6 .8-4.4 4.2 1.1 6L12 17.2l-5.3 2.9 1.1-6-4.4-4.2 6-.8z"/>`,
  fire: `<path d="M12 21c-4 0-6.5-2.6-6.5-6 0-3 2-4.6 3-6.5.6 1.5 1.2 2.2 2.3 2.8C10.4 8 11 5.5 13 3c.2 2.8 1.4 3.9 2.7 5.3C17.1 9.8 18.5 11.6 18.5 15c0 3.4-2.5 6-6.5 6z"/>`,
  moon: `<path d="M20 14.5A8 8 0 0 1 9.5 4 8 8 0 1 0 20 14.5z"/>`,
  arrowR: `<path d="M5 12h14M13 6l6 6-6 6"/>`,
  more: `<circle cx="5" cy="12" r="1.4" fill="currentColor"/><circle cx="12" cy="12" r="1.4" fill="currentColor"/><circle cx="19" cy="12" r="1.4" fill="currentColor"/>`,
  bell: `<path d="M6 16V11a6 6 0 1 1 12 0v5l2 2.5H4z"/><path d="M10 21h4"/>`,
  lock: `<rect x="5" y="10.5" width="14" height="10" rx="2.2"/><path d="M8.5 10.5V8a3.5 3.5 0 0 1 7 0v2.5"/>`,
  phone: `<rect x="6.5" y="2.5" width="11" height="19" rx="2.5"/><path d="M10.5 18.5h3"/>`,
  monitor: `<rect x="2.5" y="4" width="19" height="12.5" rx="1.8"/><path d="M8 20.5h8M12 16.5v4"/>`,
  skipF: `<path d="M6 5.5v13l9-6.5z" fill="currentColor" stroke="none"/><path d="M17.5 5.5v13"/>`,
  skipB: `<path d="M18 5.5v13l-9-6.5z" fill="currentColor" stroke="none"/><path d="M6.5 5.5v13"/>`,
  userAdd: `<circle cx="9.5" cy="8" r="4"/><path d="M2.5 21c1.2-4 3.7-6 7-6s5.8 2 7 6"/><path d="M19 8v6M16 11h6"/>`,
  clock: `<circle cx="12" cy="12" r="8.5"/><path d="M12 7.5V12l3 2"/>`,
};

function n2(v) { return Math.round(v * 100) / 100; }
function icon(s, name, x, y, size, color, sw = 1.7, extra = "") {
  if (!icon._ids) icon._ids = {};
  const key = `${name}|${sw}`;
  let id = icon._ids[key];
  if (!id) { id = s.id("ic" + name); icon._ids[key] = id; s.def(`<g id="${id}" stroke-width="${sw}" stroke-linecap="round" stroke-linejoin="round" fill="none">${PATHS[name] || ""}</g>`); }
  s.put(`<g transform="translate(${n2(x)} ${n2(y)}) scale(${n2(size / 24)})" color="${color}" stroke="${color}" ${extra}><use href="#${id}"/></g>`);
  return s;
}

module.exports = { icon, PATHS };
