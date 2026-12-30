// Records what someone says, from any microphone that the browser knows: built in, wired, Bluetooth
// or a sound card. It is open only from the press to the end of it, and the sound goes to the
// station of this page and nowhere else.
const RATE = 16_000;

// unable says why this browser gives no microphone to this page, or nothing.
export const unable = () => (!window.isSecureContext ? 'insecure' : !navigator.mediaDevices?.getUserMedia || !window.AudioWorkletNode ? 'old' : '');

const problems = {
  NotAllowedError: 'The browser does not let this page use the microphone. Allow it in the settings of the browser for this page, and press again.',
  NotFoundError: 'This device has no microphone. Connect one, or a headset, and press again.',
  NotReadableError: 'The microphone does not start. Another program may be using it.',
};

// devices lists what is connected now. A browser gives names only after it allowed the microphone once.
export async function devices() {
  const all = await navigator.mediaDevices?.enumerateDevices?.().catch(() => []) || [];
  const of = (kind) => all.filter((d) => d.kind === kind && d.deviceId && !['default', 'communications'].includes(d.deviceId));
  return { microphones: of('audioinput'), speakers: of('audiooutput') };
}

async function connect(id) {
  const wish = { channelCount: 1, echoCancellation: true, noiseSuppression: true, autoGainControl: true };
  if (id) {
    try { return { stream: await navigator.mediaDevices.getUserMedia({ audio: { ...wish, deviceId: { exact: id } } }) }; } catch (err) {
      if (!['OverconstrainedError', 'NotFoundError'].includes(err.name)) throw err;
    }
  }
  return { stream: await navigator.mediaDevices.getUserMedia({ audio: wish }), other: Boolean(id) };
}

// connected opens the microphone `id`, or the usual one if that is gone, and gives its sound to
// piece(samples) until close(). It resolves when the microphone really hears. It has to be called
// from a press, because a browser wants that.
async function connected(id, piece, lost) {
  const ctx = new AudioContext();
  let stream;
  const close = () => { stream?.getTracks().forEach((t) => t.stop()); ctx.close().catch(() => {}); };
  try {
    const got = await connect(id);
    ({ stream } = got);
    await ctx.audioWorklet.addModule(new URL('./mic-worklet.js', import.meta.url));
    await ctx.resume();
    const take = new AudioWorkletNode(ctx, 'take', { numberOfOutputs: 0, channelCount: 1, channelCountMode: 'explicit' });
    await new Promise((resolve, reject) => {
      const late = setTimeout(() => reject(new Error('The microphone sends no sound. Try another one under Settings, Voice.')), 8000);
      take.port.onmessage = ({ data }) => { clearTimeout(late); resolve(); piece(data, ctx.sampleRate); };
      new MediaStreamAudioSourceNode(ctx, { mediaStream: stream }).connect(take);
    });
    const [track] = stream.getAudioTracks();
    track.addEventListener('ended', () => lost?.());
    return { other: got.other, name: track.label, close };
  } catch (err) {
    close();
    throw problems[err.name] ? new Error(problems[err.name]) : err;
  }
}

export const loudness = (samples) => Math.sqrt(samples.reduce((sum, x) => sum + x * x, 0) / samples.length);
export const shown = (loud) => Math.min(1, 4 * loud); // As the width of a bar.

// file makes a WAV file of the pieces, and says how long and how loud it is.
export async function file(pieces, rate, most) {
  const all = new Float32Array(Math.min(pieces.reduce((n, p) => n + p.length, 0), Math.floor(most * rate)));
  let at = 0;
  for (const p of pieces) { if (at >= all.length) break; all.set(p.subarray(0, all.length - at), at); at += p.length; }
  const seconds = all.length / rate;
  if (!seconds) return { seconds: 0, loudest: 0 };
  return { seconds, loudest: all.reduce((m, x) => Math.max(m, Math.abs(x)), 0), wav: wav(await resample(all, rate)) };
}

// listen records from now to end(), which closes the microphone and returns what was said. level(0 to 1) is
// called while it hears, and full() once after `most` seconds.
export async function listen({ id, most, level, full, lost }) {
  const pieces = [];
  let count = 0;
  let rate = 0;
  const mic = await connected(id, (data, sampleRate) => {
    rate = sampleRate;
    if (count >= most * rate) return;
    pieces.push(data);
    count += data.length;
    level(shown(loudness(data)));
    if (count >= most * rate) full();
  }, lost);
  return { ...mic, end() { mic.close(); return file(pieces, rate, most); } };
}

// overhear stays open until close(), and calls heard(what someone said) for each thing that ear.js finds.
export async function overhear({ id, ear, level, heard, lost }) {
  return connected(id, (data, rate) => {
    const loud = loudness(data);
    level(shown(loud));
    const said = ear.take(data, loud, rate);
    if (said) heard(() => file(said, rate, ear.most));
  }, lost);
}

async function resample(samples, from) {
  const length = Math.floor((samples.length * RATE) / from);
  const off = new OfflineAudioContext(1, Math.max(1, length), RATE);
  const buffer = off.createBuffer(1, samples.length, from);
  buffer.copyToChannel(samples, 0);
  const node = new AudioBufferSourceNode(off, { buffer });
  node.connect(off.destination);
  node.start();
  return (await off.startRendering()).getChannelData(0);
}

function wav(samples) {
  const out = new DataView(new ArrayBuffer(44 + 2 * samples.length));
  const text = (at, s) => [...s].forEach((c, i) => out.setUint8(at + i, c.charCodeAt(0)));
  text(0, 'RIFF'); out.setUint32(4, 36 + 2 * samples.length, true); text(8, 'WAVEfmt ');
  out.setUint32(16, 16, true); out.setUint16(20, 1, true); out.setUint16(22, 1, true);
  out.setUint32(24, RATE, true); out.setUint32(28, 2 * RATE, true); out.setUint16(32, 2, true); out.setUint16(34, 16, true);
  text(36, 'data'); out.setUint32(40, 2 * samples.length, true);
  samples.forEach((x, i) => out.setInt16(44 + 2 * i, Math.max(-1, Math.min(1, x)) * 32767, true));
  return new Blob([out.buffer], { type: 'audio/wav' });
}
