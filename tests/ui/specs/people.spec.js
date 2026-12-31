const { part, test, expect, open } = require('../fixture');

// Scenario BT: other people's phones. The places are in Greenwich, and nobody's home.
const greenwich = { latitude: 51.4779, longitude: 0, accuracy: 20 };
const card = (page) => page.getByTestId('others');
const people = async (station) => (await station.call('GET', '/v1/people')).people;

// A phone of someone else: it has the link and nothing of the owner.
async function phone(browser, station, url, permissions = ['geolocation']) {
  const context = await browser.newContext({ viewport: { width: 360, height: 740 }, hasTouch: true, isMobile: true, geolocation: greenwich, permissions });
  const page = await context.newPage();
  const asked = [];
  page.on('request', (r) => asked.push(r.url()));
  await expect.poll(() => fetch(`${station.guest}/share`).then((r) => r.status, () => 0)).toBe(200);
  await page.goto(station.guest + url.slice(url.indexOf('/share')));
  return { page, asked, context };
}

test.describe('with an address for links', () => {
  test.use({ flags: ['-people'] });

  test('someone is added, agrees on their own phone, is on the map, and stops', async ({ page, browser, station, traffic }) => {
    await station.idle();
    await station.call('PUT', '/v1/place', { latitude: 51.5, longitude: -0.12, accuracy_m: 20, source: 'map' });
    await open(page, station, 'map');
    await part(page, 'People');
    await expect(card(page)).toContainText('A phone number does not say where a phone is');
    await card(page).getByRole('button', { name: 'Add someone' }).click();
    await card(page).getByLabel('Name', { exact: true }).fill('Ana');
    await card(page).getByLabel('Phone number').fill('+1 (555) 010-0100');
    await card(page).getByRole('button', { name: 'Add', exact: true }).click();
    await card(page).getByRole('button', { name: 'Ask Ana' }).click();
    const dialog = page.getByRole('dialog', { name: 'Ask Ana' });
    await dialog.getByLabel('Your name').fill('Sam');
    await dialog.getByRole('button', { name: 'Make the link' }).click();
    const text = await dialog.getByTestId('link').textContent();
    expect(text).toMatch(/^Sam asks where you are, for 1 hour\. .*https:\/\/my-pc\.example\.net:8443\/share#atl/);
    const href = await dialog.getByRole('link', { name: 'Text it' }).getAttribute('href');
    expect(href).toBe(`sms:+15550100100?&body=${encodeURIComponent(text)}`);
    await dialog.getByRole('button', { name: 'Done' }).click();
    await expect(card(page)).toContainText('did not answer yet');

    const guest = await phone(browser, station, text.slice(text.indexOf('https')));
    await expect(guest.page.getByRole('heading')).toHaveText('Sam asks where you are');
    await expect(guest.page.locator('main')).toContainText('for 1 hour');
    expect((await people(station))[0].state).toBe('asked');
    await guest.page.getByRole('button', { name: 'Share my location' }).click();
    await expect(guest.page.locator('main')).toContainText('Sharing is on');
    // To about 1 km is the usual choice, and the station never gets more.
    expect((await people(station))[0].place).toMatchObject({ latitude: 51.48, longitude: 0 });
    expect(await guest.page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);

    await page.reload();
    await expect(page.getByTestId('map').getByRole('button', { name: /^Ana/ })).toBeVisible();
    await card(page).getByRole('button', { name: /^Ana/ }).click();
    await expect(page.getByTestId('chosen')).toContainText('Was here');
    await expect(page.getByTestId('chosen')).toContainText('of us');

    // Opened again, the page still knows that it shares.
    await guest.page.reload();
    await guest.page.getByRole('button', { name: 'Stop sharing' }).click();
    await expect(guest.page.getByRole('heading')).toHaveText('You stopped sharing');
    expect((await people(station))[0]).toMatchObject({ state: 'not_asked' });
    expect(guest.asked.filter((url) => !url.startsWith(`${station.guest}/share`))).toEqual([]);
    expect(traffic.requests.filter((r) => r.url.startsWith('http') && !r.url.startsWith(station.url))).toEqual([]);
    await guest.context.close();
  });

  test('a phone that refuses agreed to nothing, and no ends the link', async ({ browser, station }) => {
    const { id } = await station.call('POST', '/v1/admin/people', { name: 'Bo' });
    const { url } = await station.call('POST', `/v1/admin/people/${id}/link`, { from: 'Sam', minutes: 15 });
    const guest = await phone(browser, station, url, []);
    await guest.page.getByRole('button', { name: 'Share my location' }).click();
    await expect(guest.page.getByRole('alert')).toContainText('did not allow it');
    expect((await people(station))[0].state).toBe('asked');
    await guest.page.getByRole('button', { name: 'No, thanks' }).click();
    await expect(guest.page.getByRole('heading')).toHaveText('Nothing was shared');
    expect((await people(station))[0].state).toBe('not_asked');
    await guest.context.close();
  });

  test('only those who were picked reach the station', async ({ page, station }) => {
    await page.addInitScript(() => {
      window.ContactsManager = class {};
      Object.defineProperty(navigator, 'contacts', { value: { select: async () => [{ name: ['Cy'], tel: ['+1 555 0111 ext. 5'] }, { name: ['Di'], tel: [] }] } });
    });
    await open(page, station, 'map');
    await part(page, 'People');
    await card(page).getByRole('button', { name: 'Pick from contacts' }).click();
    await expect(card(page).getByTestId('people')).toContainText('Di');
    expect((await people(station)).map((p) => [p.name, p.number])).toEqual([['Cy', '+1 555 0111'], ['Di', undefined]]);
  });
});

test('without an address it says what to do', async ({ page, station }) => {
  await station.call('POST', '/v1/admin/people', { name: 'Ana' });
  await open(page, station, 'map');
  await part(page, 'People');
  await expect(card(page).getByTestId('no-door')).toContainText('task phone:links');
  await expect(card(page).getByRole('button', { name: 'Ask Ana' })).toHaveCount(0);
});
