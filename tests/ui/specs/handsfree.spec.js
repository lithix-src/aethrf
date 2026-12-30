const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { test, expect, open, ready } = require('../fixture');

// A made-up voice, again and again: one second of quiet, one that is loud, and two of quiet.
const RATE = 16_000;
const wav = path.join(os.tmpdir(), `aetherrf-voice-${process.pid}.wav`);
const samples = Int16Array.from({ length: 4 * RATE }, (_, i) => {
  const loud = i >= RATE && i < 2 * RATE;
  return (loud ? 9000 : 20) * Math.sin(i / 5) * (0.6 + 0.4 * Math.sin(i / 900));
});
const head = Buffer.alloc(44);
head.write('RIFF', 0); head.writeUInt32LE(36 + samples.byteLength, 4); head.write('WAVEfmt ', 8); head.writeUInt32LE(16, 16);
head.writeUInt16LE(1, 20); head.writeUInt16LE(1, 22); head.writeUInt32LE(RATE, 24); head.writeUInt32LE(2 * RATE, 28);
head.writeUInt16LE(2, 32); head.writeUInt16LE(16, 34); head.write('data', 36); head.writeUInt32LE(samples.byteLength, 40);
fs.writeFileSync(wav, Buffer.concat([head, Buffer.from(samples.buffer)]));
test.afterAll(() => fs.rmSync(wav, { force: true }));

test.use({
  launchOptions: { args: ['--use-fake-device-for-media-stream', '--use-fake-ui-for-media-stream', `--use-file-for-fake-audio-capture=${wav}`] },
  flags: ['-model=agent', '-hears=Okay radio, what stands out?'],
});

const mic = (page) => page.getByTestId('mic');
const state = (page) => page.getByTestId('voice-state');
const posts = (traffic, part) => traffic.requests.filter((r) => r.method === 'POST' && r.url.includes(part));
const choose = async (page, station, way, wake = 'okay_radio') => {
  await page.goto(station.link('settings/voice'));
  await ready(page, 'settings');
  await page.getByLabel('It starts').selectOption(way);
  if (way === 'word') await page.getByLabel(/^Wake word/).selectOption(wake);
  await page.locator('nav a[href="#/station"]').click();
  await ready(page, 'station');
};

test('with a wake word, what follows it is asked, and the microphone stays open until a press', async ({ page, station, traffic }) => {
  await choose(page, station, 'word');
  await expect(mic(page)).toHaveText('Listen');
  await page.waitForTimeout(500);
  expect(posts(traffic, '/voice/')).toHaveLength(0); // Nothing is heard before the press.
  await mic(page).click();
  await expect(state(page)).toContainText('Waiting for “Okay radio”');
  await expect(page.getByTestId('turn').first()).toContainText('what stands out?', { timeout: 15_000 });
  expect(posts(traffic, '/voice/')[0].url).toContain('wake=okay_radio');
  await expect(state(page)).toContainText('Speaking', { timeout: 15_000 });
  await expect(mic(page)).toHaveText('Stop');
  await mic(page).click();
  await expect(state(page)).toContainText('Microphone closed');
  const before = posts(traffic, '/voice/').length;
  await page.waitForTimeout(4500);
  expect(posts(traffic, '/voice/').length).toBe(before);
});

test('without a wake word any voice counts, but not while the page plays', async ({ page, station, traffic }) => {
  await choose(page, station, 'sound');
  await mic(page).click();
  await expect(state(page)).toContainText('Microphone open');
  await expect(page.getByTestId('turn').first()).toContainText('Okay radio, what stands out?', { timeout: 15_000 });
  expect(posts(traffic, '/voice/')[0].url).not.toContain('wake=');
  await expect(state(page)).toContainText('Speaking', { timeout: 15_000 });
  await expect(page.getByTestId('voice-line')).not.toBeEmpty();
});

test('leaving the page closes the microphone', async ({ page, station, traffic }) => {
  await choose(page, station, 'word');
  await mic(page).click();
  await expect(state(page)).toContainText('Waiting for');
  await page.locator('nav a[href="#/records"]').click();
  await ready(page, 'records');
  await page.waitForTimeout(300);
  const before = posts(traffic, '/voice/').length;
  await page.waitForTimeout(4500);
  expect(posts(traffic, '/voice/').length).toBe(before);
});

test.describe('people who talk to each other', () => {
  test.use({ flags: ['-model=agent', '-hears=The elephants like this radio.'] });
  test('nothing of it is asked or shown', async ({ page, station, traffic }) => {
    await choose(page, station, 'word');
    await mic(page).click();
    await expect.poll(() => posts(traffic, '/voice/').length, { timeout: 15_000 }).toBeGreaterThan(0);
    await page.waitForTimeout(800);
    expect(posts(traffic, '/v1/discussions')).toHaveLength(0);
    await expect(page.locator('body')).not.toContainText('elephants');
    await expect(state(page)).toContainText('Waiting for');
  });
});

test.describe('the wake word alone', () => {
  test.use({ flags: ['-model=agent', '-hears=Okay radio.'] });
  test('what someone begins to say soon after it is asked, also if it ends later', async ({ page, station, traffic }) => {
    await choose(page, station, 'word');
    await mic(page).click();
    await expect(page.getByTestId('voice-line')).toContainText('Say what you want', { timeout: 15_000 });
    // The next voice ends 4 seconds from now. With 5 more it is after the 8 that someone has, and its beginning is before.
    await page.evaluate(() => { const now = Date.now; Date.now = () => now() + 5000; });
    await expect(page.getByTestId('turn').first()).toContainText('Okay radio.', { timeout: 15_000 });
    const [first, second] = posts(traffic, '/voice/');
    expect(first.url).toContain('wake=');
    expect(second.url).not.toContain('wake=');
  });
});

test.describe('the name of the agent', () => {
  test.use({ flags: ['-model=agent', '-hears=Hey Maxwell, what stands out?'] });
  test('begins a question, and the page shows it', async ({ page, station, traffic }) => {
    await choose(page, station, 'word', 'name');
    await expect(page.getByTestId('ask').getByRole('heading', { name: 'Ask Maxwell' })).toBeVisible();
    await mic(page).click();
    await expect(state(page)).toContainText('Waiting for “Maxwell”');
    await expect(page.getByTestId('turn').first()).toContainText('what stands out?', { timeout: 15_000 });
    expect(posts(traffic, '/voice/')[0].url).toContain('wake=name');
  });

  test('can be changed, is tried by the station, and by the person', async ({ page, station }) => {
    await page.goto(station.link('settings/voice'));
    await ready(page, 'settings');
    const card = page.getByTestId('agent-name');
    await expect(card.getByLabel('Name')).toHaveValue('Maxwell');
    await card.getByRole('button', { name: 'Save and try it' }).click();
    await expect(page.getByTestId('name-result')).toContainText('A good name', { timeout: 15_000 });
    await card.getByLabel('Name').fill('R2-D2');
    await card.getByRole('button', { name: 'Save and try it' }).click();
    await expect(page.getByTestId('name-result')).toContainText('English letters');
    await card.getByLabel('Name').fill('Igor');
    await card.getByRole('button', { name: 'Save and try it' }).click();
    await expect(page.getByTestId('name-result')).toContainText('often missed', { timeout: 15_000 });
    await page.getByLabel('It starts').selectOption('word');
    await expect(page.getByLabel(/^Wake word/)).toContainText('Igor');
    await mic(page).click();
    await expect(page.getByTestId('calls')).toContainText('Say “Igor, can you hear me?”');
    await expect(page.getByTestId('calls')).toContainText('Begun with “Igor”: 0 of 1.', { timeout: 15_000 });
    await page.locator('nav a[href="#/station"]').click();
    await ready(page, 'station');
    await expect(page.getByTestId('ask').getByRole('heading', { name: 'Ask Igor' })).toBeVisible();
  });
});

test('a voice is told from the room, a click and a television', async ({ page, station }) => {
  await open(page, station);
  const found = await page.evaluate(async () => {
    const { makeEar } = await import('/assets/js/lib/ear.js');
    const { loudness } = await import('/assets/js/lib/mic.js');
    const rate = 16000;
    // Each step is [seconds, how loud]. What comes back are the seconds of each thing that was said.
    const hear = (steps, options) => {
      const ear = makeEar(options);
      const out = [];
      let seed = 1;
      for (const [seconds, level] of steps) {
        for (let i = 0; i < Math.round((seconds * rate) / 1024); i += 1) {
          const piece = Float32Array.from({ length: 1024 }, () => { seed = (seed * 16807) % 2147483647; return level * (seed / 1073741823.5 - 1); });
          const said = ear.take(piece, loudness(piece), rate);
          if (said) out.push(said.reduce((n, p) => n + p.length, 0) / rate);
        }
      }
      return out;
    };
    const quiet = [2, 0.002];
    return {
      said: hear([quiet, [2, 0.2], quiet]),
      twice: hear([quiet, [1, 0.2], quiet, [1, 0.2], quiet]).length,
      pause: hear([quiet, [1, 0.2], [0.5, 0.002], [1, 0.2], quiet]).length,
      click: hear([quiet, [0.04, 0.5], quiet]).length,
      silence: hear([[20, 0.0005]]).length,
      fan: hear([quiet, [60, 0.02], [3, 0.02]]).length,
      overFan: hear([[5, 0.02], [2, 0.3], [2, 0.02]]).length,
      television: hear([quiet, [50, 0.2], [2, 0.002]]).length,
      afterTelevision: hear([quiet, [50, 0.2], [6, 0.002], [1, 0.2], quiet]).length,
      faint: hear([[5, 0.01], [1, 0.05], [2, 0.01]], { sense: 'low' }).length,
      faintToo: hear([[5, 0.01], [1, 0.05], [2, 0.01]], { sense: 'high' }).length,
    };
  });
  expect(found.said).toHaveLength(1);
  expect(found.said[0]).toBeGreaterThan(2.2);
  expect(found.said[0]).toBeLessThan(3.6);
  expect({ ...found, said: undefined }).toEqual({ said: undefined, twice: 2, pause: 1, click: 0, silence: 0, fan: 0, overFan: 1, television: 0, afterTelevision: 1, faint: 0, faintToo: 1 });
});

test('the summary of a view is read once, if whoever arranged it asked for that', async ({ page, station, traffic }) => {
  const arrange = (panel, speak) => station.call('PUT', '/v1/dashboard/view', { panels: [panel], ...(speak && { speak_summary: true }) });
  const spoken = () => traffic.requests.filter((r) => r.url.includes('/v1/dashboard/speech')).length;
  await arrange({ panel: 'situation_board' }, true);
  await open(page, station);
  await expect(page.getByTestId('arranged')).toBeVisible();
  await page.getByRole('heading', { name: 'Receiver' }).click(); // A browser is silent before the first click.
  await page.waitForTimeout(1500);
  expect(spoken()).toBe(0); // It was there before.
  await arrange({ panel: 'geo_map' }, false);
  await expect(page.getByTestId('arranged')).toBeVisible();
  await page.waitForTimeout(2500);
  expect(spoken()).toBe(0);
  await arrange({ panel: 'situation_board' }, true);
  await expect.poll(spoken, { timeout: 45_000 }).toBeGreaterThan(0);
  await expect(state(page)).toContainText('Speaking');
});
