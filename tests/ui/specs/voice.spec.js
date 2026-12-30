const { test, expect, open, ready } = require('../fixture');

// Chromium's made-up microphone beeps once a second. What it is taken for is scripted.
test.use({
  launchOptions: { args: ['--use-fake-device-for-media-stream', '--use-fake-ui-for-media-stream', '--autoplay-policy=user-gesture-required'] },
  flags: ['-model=agent', '-hears=What stands out?'],
});

const mic = (page) => page.getByTestId('mic');
const line = (page) => page.getByTestId('voice-line');
const asked = (traffic, part) => traffic.requests.filter((r) => r.url.includes(part));
// Whether the browser has a microphone open for the page, as its own sign in the tab says.
const watchMicrophone = (page) => page.addInitScript(() => {
  window.tracks = [];
  const get = navigator.mediaDevices?.getUserMedia.bind(navigator.mediaDevices);
  if (get) navigator.mediaDevices.getUserMedia = async (wish) => { const s = await get(wish); window.tracks.push(...s.getTracks()); return s; };
});
const openMicrophones = (page) => page.evaluate(() => window.tracks.filter((t) => t.readyState === 'live').length);

test('someone holds the button, speaks, and hears the answer', async ({ page, station, traffic }) => {
  await watchMicrophone(page);
  const sent = page.waitForRequest((r) => r.url().endsWith('/v1/discussions') && r.method() === 'POST');
  await open(page, station);
  await expect(mic(page)).toHaveText('Talk');
  expect(await openMicrophones(page)).toBe(0);
  expect(asked(traffic, '/voice/transcriptions')).toHaveLength(0);

  await mic(page).hover();
  await page.mouse.down();
  await expect(line(page)).toContainText('Listening');
  await expect(page.getByTestId('voice-state')).toContainText('Listening to you');
  expect(await openMicrophones(page)).toBe(1);
  await page.waitForTimeout(1200);
  await page.mouse.up();
  await expect.poll(() => openMicrophones(page)).toBe(0);

  const { question, spoken } = (await sent).postDataJSON();
  expect({ question, spoken }).toEqual({ question: 'What stands out?', spoken: true });
  await expect(page.getByTestId('turn')).toHaveAttribute('data-state', 'answered');
  await expect.poll(() => asked(traffic, '/speech?sentence=1').length).toBe(1);
  await expect(page.getByTestId('voice-state')).toContainText('Speaking');
  await expect(line(page)).toContainText('I looked again');
  await expect(page.getByTestId('voice-state')).toContainText('Microphone closed', { timeout: 15_000 });
  await page.getByRole('button', { name: 'Hear it' }).click();
  await expect.poll(() => asked(traffic, '/speech?sentence=1').length).toBe(2);
});

test('a tap starts and a tap ends, and talking stops the voice of the station', async ({ page, station }) => {
  await watchMicrophone(page);
  await open(page, station);
  await mic(page).click();
  await expect(line(page)).toContainText('Listening');
  await page.waitForTimeout(700);
  await expect(mic(page)).toHaveAttribute('aria-pressed', 'true');
  await mic(page).click();
  await expect(page.getByTestId('voice-state')).toContainText('Speaking', { timeout: 15_000 });
  await page.keyboard.down('F8');
  await expect(page.getByTestId('voice-state')).toContainText('Listening to you');
  await page.waitForTimeout(700);
  await page.keyboard.up('F8');
  await expect(page.getByTestId('turn')).toHaveCount(2);
});

test('live radio is silent while someone speaks, and comes back', async ({ page, station }) => {
  await open(page, station);
  const part = () => page.evaluate(async () => {
    const { speaker } = await import('/assets/js/lib/sound.js');
    return speaker.part();
  });
  expect(await part()).toBe(1);
  await mic(page).click();
  await expect(line(page)).toContainText('Listening');
  expect(await part()).toBe(0);
  await page.waitForTimeout(700);
  await mic(page).click();
  await expect(page.getByTestId('voice-state')).toContainText('Speaking', { timeout: 15_000 });
  expect(await part()).toBeGreaterThan(0);
  expect(await part()).toBeLessThan(0.5);
  await page.getByTestId('voice-state').getByRole('button', { name: 'Stop' }).click();
  expect(await part()).toBe(1);
});

test('the words can be checked first, and the page remembers how someone talks', async ({ page, station, traffic }) => {
  await page.goto(station.link('settings/voice'));
  await ready(page, 'settings');
  await page.getByRole('switch', { name: 'Let me check the words' }).click();
  await page.getByLabel('Key to talk').selectOption('F9');
  await page.locator('label.field', { has: page.getByText('Voice', { exact: true }) }).locator('select').selectOption('ben');
  await mic(page).click();
  await expect(line(page)).toContainText('Listening');
  await page.waitForTimeout(700);
  await mic(page).click();
  await expect(page.getByTestId('understood')).toContainText('What stands out?');
  await expect(page.getByLabel('Microphone')).toContainText('Fake');
  expect(asked(traffic, '/v1/discussions')).toHaveLength(0);

  await page.locator('nav a[href="#/station"]').click();
  await ready(page, 'station');
  await page.keyboard.press('F9');
  await expect(line(page)).toContainText('Listening');
  await page.waitForTimeout(700);
  await page.keyboard.press('F9');
  await expect(page.getByRole('textbox', { name: 'Your question' })).toHaveValue('What stands out?');
  await expect(page.getByTestId('turn')).toHaveCount(0);
});

test('on a phone the button is as large as a thumb', async ({ page, station }) => {
  await page.setViewportSize({ width: 360, height: 740 });
  await open(page, station);
  await mic(page).scrollIntoViewIfNeeded();
  const box = await mic(page).boundingBox();
  expect(box.height).toBeGreaterThanOrEqual(48);
  expect(box.width).toBeGreaterThanOrEqual(100);
});

test.describe('when it cannot', () => {
  test.describe('because the page is not encrypted', () => {
    test('it says so, and leads to the way in that is', async ({ page, station }) => {
      await page.addInitScript(() => Object.defineProperty(window, 'isSecureContext', { value: false }));
      await open(page, station);
      await mic(page).click();
      await expect(line(page)).toContainText('only over an encrypted connection');
      await expect(line(page).getByRole('link')).toHaveAttribute('href', '#/settings/phone');
    });
  });

  test.describe('because the microphone is refused', () => {
    test('it says what to do, and typing still works', async ({ page, station }) => {
      await open(page, station);
      await page.evaluate(() => { navigator.mediaDevices.getUserMedia = () => Promise.reject(new DOMException('no', 'NotAllowedError')); });
      await mic(page).click();
      await expect(line(page)).toContainText('Allow it in the settings of the browser');
      await expect(mic(page)).toHaveText('Talk');
    });
  });

  test.describe('because its program does not answer', () => {
    test.use({ flags: ['-model=agent', '-mumbling'] });
    test('it says that it is not ready', async ({ page, station }) => {
      await open(page, station);
      await expect(line(page)).not.toBeEmpty();
      await expect(page.getByTestId('voice-state')).toContainText('Not ready');
    });
  });

  test.describe('because nobody turned it on', () => {
    test.use({ flags: ['-model=agent'] });
    test('there is no button, and an owner is told how', async ({ page, station }) => {
      await open(page, station);
      await expect(mic(page)).toBeHidden();
      await expect(page.getByTestId('voice-state')).toBeEmpty();
      await page.getByRole('link', { name: 'Talk instead of typing' }).click();
      await expect(page.getByTestId('voice-off')).toContainText('task voice:on');
    });
  });
});

test.describe('from another device, over the encrypted port of the station', () => {
  test.use({ flags: ['-model=agent', '-hears=What stands out?', '-direct'], ignoreHTTPSErrors: true, viewport: { width: 390, height: 800 } });
  test('the microphone works, although the station made its certificate itself', async ({ page, station }) => {
    await page.goto(`${station.phone}/#sign-in=${station.token}`);
    await ready(page, 'station');
    expect(await page.evaluate(() => window.isSecureContext)).toBe(true);
    await mic(page).click();
    await expect(line(page)).toContainText('Listening');
    await page.waitForTimeout(700);
    await mic(page).click();
    await expect(page.getByTestId('turn')).toHaveAttribute('data-state', 'answered');
  });
});
