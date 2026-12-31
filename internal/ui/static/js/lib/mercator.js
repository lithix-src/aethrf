// Where a place is on the map. The world is a square from 0 to 1, with 0, 0 in the
// northwest (Web Mercator). A view is the point in the middle and how many pixels wide the
// world is.
const EDGE = 85.05; // Nearer to the poles this projection has no end.

export const xOf = (lon) => (lon + 180) / 360;
export function yOf(lat) {
  const s = Math.sin((Math.max(-EDGE, Math.min(EDGE, lat)) * Math.PI) / 180);
  return 0.5 - Math.log((1 + s) / (1 - s)) / (4 * Math.PI);
}
export const lonOf = (x) => x * 360 - 180;
export const latOf = (y) => (Math.atan(Math.sinh(Math.PI * (1 - 2 * y))) * 180) / Math.PI;

const TILE = 256;
export const widthAt = (zoom) => TILE * 2 ** zoom;
export const zoomAt = (width) => Math.log2(width / TILE);

// near returns x, or the same place one turn around the world, whichever is nearer to middle.
export const near = (x, middle) => x - Math.round(x - middle);

const LIMITS = [2, 17];
export function bound(view, w, h) {
  const width = Math.max(w, h, widthAt(LIMITS[0]), Math.min(view.width, widthAt(LIMITS[1])));
  const half = h / 2 / width;
  return { x: ((view.x % 1) + 1) % 1, y: Math.max(half, Math.min(1 - half, view.y)), width };
}

// around returns the view that has all places in it, no closer than a zoom. It looks for the widest part of the
// world without any, so that places on both sides of the 180th meridian stay together.
export function around(places, w, h, closest = 8.5) {
  if (!places.length) return null;
  const xs = places.map((p) => xOf(p.lon)).sort((a, b) => a - b);
  let [gap, first] = [1 - xs[xs.length - 1] + xs[0], 0];
  xs.forEach((x, i) => { if (i && x - xs[i - 1] > gap) [gap, first] = [x - xs[i - 1], i]; });
  const ys = places.map((p) => yOf(p.lat));
  const [top, bottom] = [Math.min(...ys), Math.max(...ys)];
  const across = Math.max(1 - gap, 1e-9);
  const width = Math.min(widthAt(closest), (w * 0.72) / across, (h * 0.72) / Math.max(bottom - top, 1e-9));
  return bound({ x: xs[first] + across / 2, y: (top + bottom) / 2, width }, w, h);
}

const EQUATOR = 40_075_016.7;
export const metersPerPixel = (view) => (EQUATOR * Math.cos((latOf(view.y) * Math.PI) / 180)) / view.width;
