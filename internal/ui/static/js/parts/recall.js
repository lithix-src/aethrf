// Earlier questions in the question box, as in a terminal: Up goes back, Down goes forward
// to what was being typed. Nothing is kept in the browser: the questions are those of the
// discussions that the station has, and go with them.

// lines counts how many lines the box needs for a text, with those that it breaks itself.
function lines(field, text) {
  const probe = field.cloneNode();
  Object.assign(probe.style, { position: 'absolute', visibility: 'hidden', height: '0', minHeight: '0', fieldSizing: 'fixed', flex: 'none', width: `${field.offsetWidth}px` });
  field.after(probe);
  const tall = (value) => { probe.value = value; return probe.scrollHeight; };
  const [one, two] = [tall('x'), tall('x\nx')];
  const all = Math.round((tall(text) - one) / (two - one)) + 1;
  probe.remove();
  return all;
}

// upTo is the text up to the cursor, with the rest of its word, which may be on the next line.
const upTo = (field) => field.value.slice(0, field.selectionStart) + field.value.slice(field.selectionStart).match(/^\S*/)[0];

export function recall(field) {
  let asked = []; // { id: of the discussion, text }, oldest first.
  let older = []; // The same, from discussions that were not opened here.
  let walk = null; // Where someone is: the texts, with their own at the end, and the changes to them.

  const texts = () => [...older.filter((o) => !asked.some((a) => a.id === o.id)), ...asked].map((x) => x.text).filter((t, i, all) => t !== all[i - 1]);

  function go(step) {
    walk ||= (() => { const list = [...texts(), field.value]; return { list, at: list.length - 1 }; })();
    walk.list[walk.at] = field.value;
    const to = walk.at + step;
    if (to < 0 || to >= walk.list.length) return;
    walk.at = to;
    field.value = walk.list[to];
    field.setSelectionRange(field.value.length, field.value.length);
  }

  field.addEventListener('keydown', (e) => {
    const step = { ArrowUp: -1, ArrowDown: 1 }[e.key];
    if (!step || e.shiftKey || e.ctrlKey || e.altKey || e.metaKey || e.isComposing || field.selectionStart !== field.selectionEnd) return;
    if (step > 0 && !walk) return;
    const line = lines(field, upTo(field));
    if (line !== (step < 0 ? 1 : lines(field, field.value))) return;
    e.preventDefault();
    go(step);
  });

  return {
    // opened takes the questions of a discussion that is on the page, and listed those of the others.
    opened(d) { asked = [...asked.filter((a) => a.id !== d.id), ...d.turns.map((t) => ({ id: d.id, text: t.question }))]; },
    listed(all) { older = all.map((d) => ({ id: d.id, text: d.first_question })).reverse(); },
    dropped(id) { asked = asked.filter((a) => a.id !== id); this.reset(); },
    reset() { walk = null; },
  };
}
