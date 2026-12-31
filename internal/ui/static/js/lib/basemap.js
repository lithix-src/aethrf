// The map below the markers: coasts, lakes, borders and names, from files that the station
// itself serves. tools/basemap made them from Natural Earth. Nothing comes from elsewhere.
import { version } from './dom.js';
import { lonOf, latOf, xOf, yOf, zoomAt } from './mercator.js';

const SIZE = 15; // Degrees. See tools/basemap.
const DETAIL = 4.2; // From this zoom on, the tiles are worth loading.
const UNITS = 1e5; // Paths are drawn in small units, so that rounding stays below a pixel.
const files = new Map(); // By name: a tile that is there, or null while it is on its way.
const colors = { sea: '#0a151c', land: '#1f2c33', border: '#60747f', state: '#33444d', grid: '#14242d', town: '#9fb0b8', mark: '#7e929c', halo: '#121b20' };

function shape(west, south, tile) {
  const [left, top] = [xOf(west), yOf(south)];
  const path = (lines, closed) => {
    const p = new Path2D();
    for (const line of lines || []) {
      let [x, y] = [0, 0];
      for (let i = 0; i < line.length; i += 2) {
        x += line[i]; y += line[i + 1];
        p[i ? 'lineTo' : 'moveTo']((xOf(west + x / tile.per_degree) - left) * UNITS, (yOf(south + y / tile.per_degree) - top) * UNITS);
      }
      if (closed) p.closePath();
    }
    return p;
  };
  const names = (list, kind) => (list || []).map(([name, x, y, zoom]) => ({ name, kind, zoom: zoom / 10, x: xOf(west + x / tile.per_degree), y: yOf(south + y / tile.per_degree) }));
  return {
    left, top, tiles: new Set(tile.tiles), land: path(tile.land, true), lakes: path(tile.lakes, true), borders: path(tile.borders), states: path(tile.states),
    names: [...names(tile.towns, 'town'), ...names(tile.airports, 'airport'), ...names(tile.ports, 'port')],
  };
}

async function fetched(name, west, south, done) {
  files.set(name, null);
  try {
    const response = await fetch(`/assets/map/${name}.json?v=${version}`, { credentials: 'omit' });
    if (!response.ok) throw new Error(name);
    files.set(name, shape(west, south, await response.json()));
    done();
  } catch { setTimeout(() => files.delete(name), 5000); /* Asked again when the map is next drawn. */ }
}

// wanted returns the tiles in a view that exist, or null while some are still on their way.
function wanted(view, w, h, world, done) {
  const [west, east] = [lonOf(view.x - w / 2 / view.width), lonOf(view.x + w / 2 / view.width)];
  const [north, south] = [latOf(view.y - h / 2 / view.width), latOf(view.y + h / 2 / view.width)];
  const out = [];
  let missing = false;
  for (let lat = Math.floor(south / SIZE) * SIZE; lat < north; lat += SIZE) {
    for (let lon = Math.floor(west / SIZE) * SIZE; lon < east; lon += SIZE) {
      const real = ((((lon + 180) % 360) + 360) % 360) - 180;
      const name = `${lat}_${real}`;
      if (!world.tiles.has(name)) continue;
      if (!files.has(name)) fetched(name, real, lat, done);
      if (files.get(name)) out.push({ ...files.get(name), turn: (lon - real) / 360 });
      else missing = true;
    }
  }
  return missing ? null : out;
}

const steps = [30, 15, 10, 5, 2, 1, 0.5, 0.2, 0.1];
const degrees = (v, [plus, minus]) => `${Number(Math.abs(v).toFixed(1))}°${v > 0 ? plus : v < 0 ? minus : ''}`;

function grid(ctx, view, w, h) {
  const step = steps.filter((d) => (d / 360) * view.width >= 90).pop() || steps[0];
  ctx.strokeStyle = colors.grid;
  ctx.beginPath();
  const labels = [];
  for (let lon = Math.ceil(lonOf(view.x - w / 2 / view.width) / step) * step; (xOf(lon) - view.x) * view.width < w / 2; lon += step) {
    const x = Math.round((xOf(lon) - view.x) * view.width + w / 2) + 0.5;
    ctx.moveTo(x, 0); ctx.lineTo(x, h);
    labels.push([degrees(((((lon + 180) % 360) + 360) % 360) - 180, ['E', 'W']), x + 4, h - 6]);
  }
  for (let lat = Math.ceil(latOf(view.y + h / 2 / view.width) / step) * step; lat < 85 && (yOf(lat) - view.y) * view.width > -h / 2; lat += step) {
    const y = Math.round((yOf(lat) - view.y) * view.width + h / 2) + 0.5;
    ctx.moveTo(0, y); ctx.lineTo(w, y);
    labels.push([degrees(lat, ['N', 'S']), 6, y - 4]);
  }
  ctx.stroke();
  return () => { ctx.font = '10px Mono, monospace'; ctx.fillStyle = '#5d737e'; labels.forEach(([text, x, y]) => { if (x > 40 || (y > 50 && y < h - 20)) ctx.fillText(text, x, y); }); };
}

function names(ctx, parts, view, w, h) {
  const zoom = zoomAt(view.width);
  const taken = [];
  ctx.textBaseline = 'middle';
  ctx.lineJoin = 'round';
  const all = parts.flatMap((t) => t.names.filter((n) => n.zoom <= zoom + 0.6).map((n) => ({ ...n, x: n.x + t.turn }))).sort((a, b) => a.zoom - b.zoom);
  for (const n of all) {
    const [x, y] = [(n.x - view.x) * view.width + w / 2, (n.y - view.y) * view.width + h / 2];
    if (x < -100 || y < 0 || x > w || y > h - 20) continue;
    ctx.font = `${n.kind === 'town' ? '500 11.5px' : '10.5px'} Inter, sans-serif`;
    const box = [x - 4, y - 8, x + ctx.measureText(n.name).width + 10, y + 8];
    if (taken.some((b) => box[0] < b[2] && box[2] > b[0] && box[1] < b[3] && box[3] > b[1])) continue;
    taken.push(box);
    ctx.fillStyle = n.kind === 'town' ? colors.town : colors.mark;
    ctx.beginPath();
    if (n.kind === 'airport') { ctx.moveTo(x - 3, y + 3); ctx.lineTo(x, y - 4); ctx.lineTo(x + 3, y + 3); } else if (n.kind === 'port') ctx.rect(x - 2, y - 2, 4, 4); else ctx.arc(x, y, 1.8, 0, 7);
    ctx.fill();
    ctx.strokeStyle = colors.halo;
    ctx.lineWidth = 3;
    ctx.strokeText(n.name, x + 6, y);
    ctx.fillText(n.name, x + 6, y);
  }
  ctx.textBaseline = 'alphabetic';
}

// draw paints what is there, and calls done when more has arrived.
export function draw(ctx, view, w, h, done) {
  ctx.lineWidth = 1;
  ctx.fillStyle = colors.sea;
  ctx.fillRect(0, 0, w, h);
  if (!files.has('world')) fetched('world', -180, -90, done);
  const world = files.get('world');
  const labels = grid(ctx, view, w, h);
  if (!world) { labels(); return; }
  const near = zoomAt(view.width) >= DETAIL && wanted(view, w, h, world, done);
  const parts = near || [-1, 0, 1].filter((turn) => (turn + 1 - view.x) * view.width > -w / 2 && (turn - view.x) * view.width < w / 2).map((turn) => ({ ...world, turn }));
  const scale = view.width / UNITS;
  const each = (paint) => parts.forEach((t) => {
    ctx.save();
    ctx.translate((t.left + t.turn - view.x) * view.width + w / 2, (t.top - view.y) * view.width + h / 2);
    ctx.scale(scale, scale);
    ctx.lineWidth = 1 / scale;
    paint(t);
    ctx.restore();
  });
  // Some islands are in it twice, so the direction of a ring says whether it is land or a hole.
  // The line around the land has its color. It only closes the hair between two tiles.
  each((t) => { ctx.fillStyle = ctx.strokeStyle = colors.land; ctx.fill(t.land); ctx.stroke(t.land); });
  each((t) => { ctx.fillStyle = colors.sea; ctx.fill(t.lakes, 'evenodd'); });
  each((t) => { ctx.strokeStyle = colors.state; ctx.stroke(t.states); ctx.strokeStyle = colors.border; ctx.stroke(t.borders); });
  if (near) names(ctx, parts, view, w, h);
  labels();
}
