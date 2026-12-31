// The grid of the first page, in numbers: where each panel lies, how large it is, and which place fits best
// what someone holds. It lays panels out exactly as css/board.css does with `row dense`.
export const COLUMNS = 12;
export const GAP = 14;
export const ROW = 61; // With its gap a row is 75 px.
export const WIDE = 720; // Below it the page has one column.
export const MOST = 8;
const [LEAST_WIDE, LEAST_HIGH, MOST_HIGH] = [3, 2, 12];

// What a panel gets when nobody has sized it: what it needs to say everything it says at first.
const usual = { spectrum_focus: [8, 6], waterfall_slice: [6, 5], live_tuner: [4, 4], geo_map: [6, 7], band_context: [6, 6], situation_board: [4, 5] };
const widths = { single: [12], side_by_side: [6, 6], stacked: [12, 12], main_left: [8, 4, 4], columns: [4, 4, 4] };

const between = (v, low, high) => Math.min(high, Math.max(low, v));
export const wide = (v) => between(Math.round(v), LEAST_WIDE, COLUMNS);
export const high = (v) => between(Math.round(v), LEAST_HIGH, MOST_HIGH);
export const sizeOf = (name) => ({ width: usual[name][0], height: usual[name][1] });
export const rowsFor = (px) => high(Math.ceil((px + GAP) / (ROW + GAP) - 0.15));
export const widthIn = (layout, i, name) => widths[layout]?.[i] || usual[name][0];

// pack gives each size its column and row, in order, at the first place where it fits.
export function pack(sizes) {
  const taken = new Set();
  const free = (c, r, { width, height }) => {
    for (let y = r; y < r + height; y++) for (let x = c; x < c + width; x++) if (taken.has(y * COLUMNS + x)) return false;
    return true;
  };
  return sizes.map((size) => {
    for (let r = 0; ; r++) {
      for (let c = 0; c + size.width <= COLUMNS; c++) {
        if (!free(c, r, size)) continue;
        for (let y = r; y < r + size.height; y++) for (let x = c; x < c + size.width; x++) taken.add(y * COLUMNS + x);
        return { column: c, row: r, ...size };
      }
    }
  });
}

// rects are the places in pixels, in a box of this width.
export function rects(sizes, box) {
  const column = (box - (COLUMNS - 1) * GAP) / COLUMNS;
  return pack(sizes).map((p) => ({ x: p.column * (column + GAP), y: p.row * (ROW + GAP), w: p.width * (column + GAP) - GAP, h: p.height * (ROW + GAP) - GAP }));
}

// below puts panels of any height under one another, as a narrow page does.
export function below(heights, box) {
  let y = 0;
  return heights.map((h) => { const at = { x: 0, y, w: box, h }; y += h + GAP; return at; });
}

// far is how far a point is from a place. Inside of it the middle still counts a little, so that one of two wins.
export function far({ x, y }, r) {
  const [dx, dy] = [Math.max(r.x - x, 0, x - r.x - r.w), Math.max(r.y - y, 0, y - r.y - r.h)];
  return Math.hypot(dx, dy) + 0.1 * Math.hypot(r.x + r.w / 2 - x, r.y + r.h / 2 - y);
}
