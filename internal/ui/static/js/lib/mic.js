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

// listen opens the microphone `id`, or the usual one if that is gone. level(0 to 1) is called while
// it hears, and full() once after `most` seconds. It resolves when the microphone really hears.
export async function listen({ id, most, level, full, lost }) {
  // The page made the context in the press, because a browser wants that.
  const ctx = new AudioContext();
  let stream;
  const pieces = [];
  let count = 0;
  const close = () => { stream?.getTracks().forEach((t) => t.stop()); ctx.close().catch(() => {}); };
  try {
    const got = await connect(id);
    ({ stream } = got);
    await ctx.audioWorklet.addModule(new URL('./mic-worklet.js', import.meta.url));
    await ctx.resume();
    const take = new AudioWorkletNode(ctx, 'take', { numberOfOutputs: 0, channelCount: 1, channelCountMode: 'explicit' });
    const { sampleRate } = ctx;
    await new Promise((resolve, reject) => {
      const late = setTimeout(() => reject(new Error('The microphone sends no sound. Try another one under Settings, Voice.')), 8000);
      take.port.onmessage = ({ data }) => {
        clearTimeout(late);
        resolve();
        if (count >= most * sampleRate) return;
        pieces.push(data);
        count += data.length;
        level(Math.min(1, 4 * Math.sqrt(data.reduce((sum, x) => sum + x * x, 0) / data.length)));
        if (count >= most * sampleRate) full();
      };
      new MediaStreamAudioSourceNode(ctx, { mediaStream: stream }).connect(take);
    });
    stream.getAudioTracks()[0].addEventListener('ended', () => lost?.());
    return {
      other: got.other,
      name: stream.getAudioTracks()[0].label,
      close,
      // end closes the microphone and returns what was said as a WAV file, and how loud it became.
      async end() {
        close();
        const all = new Float32Array(Math.min(count, Math.floor(most * sampleRate)));
        let at = 0;
        for (const p of pieces) { all.set(p.subarray(0, all.length - at), at); at += p.length; if (at >= all.length) break; }
        const seconds = all.length / sampleRate;
        if (!seconds) return { seconds: 0, loudest: 0 };
        const loudest = all.reduce((m, x) => Math.max(m, Math.abs(x)), 0);
        return { seconds, loudest, wav: wav(await resample(all, sampleRate)) };
      },
    };
  } catch (err) {
    close();
    throw problems[err.name] ? new Error(problems[err.name]) : err;
  }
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
