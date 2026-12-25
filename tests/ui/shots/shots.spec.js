const path = require('node:path');
const { test, expect, open, go, ready } = require('../fixture');

const shot = (page, name) => page.screenshot({ path: path.join(process.env.SHOTS_DIR || 'test-results/shots', `${name}.png`), fullPage: true });

test('the screens of a healthy station', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await page.getByTestId('signals').getByRole('button', { name: /^98\.5 MHz/ }).click();
  await shot(page, '01-station');
  await page.getByRole('link', { name: 'Inspect change' }).click();
  await ready(page, 'history');
  await page.getByRole('radio', { name: '24 h' }).click();
  await expect(page.getByTestId('findings')).toContainText('USB connection lost');
  await shot(page, '02-history');
  await page.getByRole('link', { name: 'Plan a follow-up' }).click();
  await ready(page, 'plan');
  await shot(page, '03-plan');
  await go(page, 'recipes');
  await shot(page, '04-recipes');
  await page.goto(`${station.url}/#/setup`);
  await ready(page, 'setup');
  await shot(page, '05-setup');
});

test('an agent at work, and its record', async ({ page, station }) => {
  await station.idle();
  const agent = await station.agent('run-84f');
  await agent.scan('shot-0001');
  await station.idle();
  await station.heal(15_000);
  await open(page, station, 'queue');
  await agent.scan('shot-0002');
  await expect(page.getByTestId('now')).toContainText('scout');
  await shot(page, '06-queue');
  await page.goto(`${station.url}/#/settings/access`);
  await expect(page.getByTestId('grant')).toBeVisible();
  await shot(page, '07-access');
  await go(page, 'records');
  await shot(page, '08-records');
  await page.getByTestId('record').first().click();
  await ready(page, 'record');
  await page.getByLabel('Compare with').selectOption({ index: 1 });
  await expect(page.getByTestId('comparison')).toBeVisible();
  await shot(page, '09-record');
});

test('manual tuning', async ({ page, station }) => {
  await station.idle();
  await open(page, station, 'settings');
  await page.getByRole('switch', { name: 'Advanced RF controls' }).click();
  await expect(page.getByRole('switch', { name: 'Advanced RF controls' })).toBeChecked();
  await shot(page, '10-settings');
  await go(page, 'station');
  await page.getByRole('button', { name: 'Tune' }).click();
  await page.getByRole('slider', { name: 'IF / LNA gain' }).fill('24');
  await page.getByRole('radio', { name: '50 kHz' }).check();
  await expect(page.getByTestId('impact')).toContainText('404 B');
  await shot(page, '11-tuning');
});

test('a disconnected receiver', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await station.fail('usb_disconnected');
  await station.call('POST', '/v1/jobs', { profile_id: 'fm_baseline', start_within_seconds: 60 }, { key: 'fails-now' });
  await go(page, 'health');
  await expect(page.getByRole('heading', { name: 'Receiver disconnected' })).toBeVisible();
  await shot(page, '12-recovery');
});

test('on a phone', async ({ page, station }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await station.idle();
  await open(page, station);
  await shot(page, '13-phone');
});
