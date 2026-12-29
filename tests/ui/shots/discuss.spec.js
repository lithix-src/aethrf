const path = require('node:path');
const { test, open } = require('../fixture');

test.use({ flags: ['-model=agent'] });
test('asking about a highlight', async ({ page, station }) => {
  await station.idle();
  const { observations } = await station.call('GET', '/v1/observations?limit=1&profile_id=fm_baseline');
  await open(page, station);
  await page.goto(`${station.url}/#/record/${observations[0].id}`);
  await page.getByRole('button', { name: 'Discuss it' }).first().click();
  await page.screenshot({ path: path.join(process.env.SHOTS_DIR || 'test-results/shots', '63-discuss.png'), fullPage: true });
});
