// What is wrong with how a page lies there, found by measuring it: something past the edge of the window, text that
// lies on other text or on a button, and text squeezed into a column of single words. Runs inside of the page.
function measure() {
  const found = [];
  const say = (what, el) => { if (found.length < 8) found.push(`${what}: ${(el.className?.baseVal ?? el.className) || el.tagName} “${el.textContent.trim().slice(0, 50)}”`); };
  const style = new Map();
  const css = (el) => style.get(el) || style.set(el, getComputedStyle(el)).get(el);
  // seen cuts a box to what can be seen of it, in the boxes that scroll or hide what is too long.
  const seen = (el, b) => {
    let [l, t, r, d] = [b.left, b.top, b.right, b.bottom];
    for (let p = el; p && p !== document.body; p = p.parentElement) {
      const s = css(p);
      if (s.visibility === 'hidden' || Number(s.opacity) === 0) return null;
      if (s.overflowX === 'visible' && s.overflowY === 'visible') continue;
      const c = p.getBoundingClientRect();
      [l, t, r, d] = [Math.max(l, c.left), Math.max(t, c.top), Math.min(r, c.right), Math.min(d, c.bottom)];
    }
    return r - l > 1 && d - t > 1 ? { l, t, r, d } : null;
  };
  // What stays in sight lies over the rest on purpose: compared is only what is in the same layer.
  const layer = (el) => { for (let p = el; p && p !== document.body; p = p.parentElement) if (['fixed', 'sticky', 'absolute'].includes(css(p).position)) return p; return document.body; };
  const wide = document.documentElement.clientWidth;
  if (document.documentElement.scrollWidth > wide) found.push(`the page is ${document.documentElement.scrollWidth} wide in a window of ${wide}`);
  const boxes = [];
  for (const el of document.querySelectorAll('body *')) {
    if (el.closest('svg, canvas, .worldmap, .unseen') || !el.checkVisibility()) continue;
    const at = el.getBoundingClientRect();
    const control = el.matches('.button, button, select, input, textarea, .badge');
    const b = at.width && seen(el, at);
    if (b && (b.r > wide + 1 || b.l < -1)) say('outside of the window', el);
    if (control && b && Number(css(el).opacity) > 0) boxes.push({ el, ...b, control, layer: layer(el) });
    for (const node of el.childNodes) {
      if (node.nodeType !== Node.TEXT_NODE || !node.data.trim()) continue;
      const range = document.createRange();
      range.selectNodeContents(node);
      const lines = [...range.getClientRects()].filter((r) => r.width > 1);
      const rows = new Set(lines.map((r) => Math.round(r.top))).size;
      const most = Math.max(...lines.map((r) => r.width));
      if (rows > 3 && most < 7 * parseFloat(css(el).fontSize)) say('squeezed', el);
      for (const r of lines) { const cut = seen(el, r); if (cut) boxes.push({ el, ...cut, layer: layer(el) }); }
    }
  }
  boxes.sort((a, b) => a.t - b.t);
  for (let i = 0; i < boxes.length; i++) {
    const a = boxes[i];
    for (let k = i + 1; k < boxes.length && boxes[k].t < a.d - 3; k++) {
      const b = boxes[k];
      if (a.layer !== b.layer || a.el === b.el || a.el.contains(b.el) || b.el.contains(a.el)) continue;
      if (Math.min(a.r, b.r) - Math.max(a.l, b.l) > 3 && Math.min(a.d, b.d) - b.t > 3) say(`on top of “${a.el.textContent.trim().slice(0, 30)}”`, b.el);
    }
  }
  return found;
}
module.exports = { faults: (page) => page.evaluate(measure) };
