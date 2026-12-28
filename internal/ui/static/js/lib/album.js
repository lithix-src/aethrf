// The pictures of the live session, drawn line by line as they arrive. They are drawn also
// while another screen is open. What did not arrive stays transparent.

const MOST = 12; // The record has all of them.
const shots = new Map(); // By number. Each has the last message about it, and a canvas.
const listeners = new Set();
const tell = () => { for (const f of listeners) f(); };

async function draw(shot, { data, from_line, done }) {
  const strip = await createImageBitmap(new Blob([Uint8Array.from(atob(data), (c) => c.charCodeAt(0))], { type: 'image/png' }));
  const at = shot.canvas.getContext('2d');
  if (done) at.clearRect(0, 0, shot.canvas.width, shot.canvas.height);
  at.drawImage(strip, 0, from_line);
  strip.close();
}

export const album = {
  // all has the newest one first.
  all: () => [...shots.values()].reverse(),
  take(message) {
    let shot = shots.get(message.number);
    if (!shot) {
      const canvas = document.createElement('canvas');
      shot = { canvas, drawn: Promise.resolve() };
      Object.assign(canvas, { width: message.width, height: message.height });
      shots.set(message.number, shot);
      if (shots.size > MOST) shots.delete(shots.keys().next().value);
    }
    const { data, ...about } = message;
    // A picture whose start was missed can become shorter once all of it is known.
    shot.drawn = shot.drawn.then(() => {
      if (shot.canvas.height !== about.height) shot.canvas.height = about.height;
      return draw(shot, message);
    }).catch(() => { /* A strip that cannot be read leaves its lines empty. */ });
    shot.about = about;
    tell();
  },
  clear() { shots.clear(); },
  watch(f) { listeners.add(f); return () => listeners.delete(f); },
};
