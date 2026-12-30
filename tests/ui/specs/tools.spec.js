const { test, expect, open, go } = require('../fixture');

const writes = (traffic) => traffic.requests.filter((r) => r.method !== 'GET').map((r) => `${r.method} ${new URL(r.url).pathname.replace(/dis_[a-z0-9]+/, 'ID')}`);
const own = (page) => page.getByTestId('tool-servers');

async function connect(page) {
  await go(page, 'settings');
  await page.getByRole('link', { name: 'Models', exact: true }).click();
  await own(page).getByRole('heading', { name: 'Tools of your own' }).click();
  await own(page).getByRole('button', { name: 'Connect a tool server' }).click();
  await own(page).getByLabel('Name', { exact: true }).fill('Workshop');
  await own(page).getByLabel('Address', { exact: true }).fill('tools.lan:9000/mcp');
  await own(page).getByLabel('Token', { exact: true }).fill('tok-12345678');
}

async function ask(page, text) {
  await page.getByRole('textbox', { name: 'Your question' }).fill(text);
  await page.getByRole('button', { name: 'Ask', exact: true }).click();
}

test.describe('with a model', () => {
  test.use({ flags: ['-model=agent'] });

  test('an owner connects a server, turns tools on, and a click sends what is shown', async ({ page, station, traffic }) => {
    await station.idle();
    await open(page, station);
    await connect(page);
    expect(writes(traffic)).toEqual([]);
    await own(page).getByRole('button', { name: 'Save and look at its tools' }).click();
    const tools = own(page).getByTestId('own-tool');
    await expect(tools).toHaveCount(2);
    await expect(own(page)).toContainText('All off');
    await expect(tools.last()).toContainText('It says that it only reads.');
    await expect(tools.first()).toContainText('It may change something.');
    await expect(own(page)).toContainText('Set, never shown');
    await expect(own(page)).not.toContainText('tok-12345678');
    expect(writes(traffic)).toEqual(['PUT /v1/admin/tool-servers/workshop', 'POST /v1/admin/tool-servers/workshop/look']);
    await own(page).getByLabel('Use look_book').selectOption('itself');
    await expect(own(page)).toContainText('1 on');
    await own(page).getByLabel('Use lamp').selectOption('ask');
    await expect(own(page)).toContainText('2 on');

    await go(page, 'station');
    await expect(page.getByTestId('ask')).toContainText('It may use tools of your own: Workshop.');
    await page.getByRole('checkbox', { name: 'Let it start scans itself' }).uncheck();
    await ask(page, 'What is 98.5 in the notebook?');
    const call = page.getByTestId('own-call');
    await expect(call).toHaveAttribute('data-state', 'done');
    await expect(call).toContainText('It used look_book on Workshop');
    await expect(page.getByTestId('from-own')).toContainText('did not measure it');
    await page.getByRole('button', { name: 'Source 4, from a tool of your own' }).click();
    const source = page.getByRole('dialog', { name: 'Source 4' });
    await expect(source).toContainText('The station measured none of it');
    await source.getByRole('button', { name: 'Close' }).click();

    await page.getByRole('button', { name: 'New discussion' }).click();
    await ask(page, 'Turn on the lamp');
    await expect(call).toHaveAttribute('data-state', 'waiting');
    await expect(call).toContainText('on');
    await expect(call).toContainText('true');
    expect(writes(traffic).filter((w) => w.includes('/calls/'))).toEqual([]);
    await call.getByRole('button', { name: 'Send it to Workshop' }).click();
    await expect(call).toHaveAttribute('data-state', 'done');
    expect(writes(traffic).filter((w) => w.includes('/calls/'))).toEqual(['POST /v1/discussions/ID/calls/1']);
    await call.getByRole('button', { name: 'Go on with the result' }).click();
    await expect(page.getByTestId('turn').last()).toContainText('The lamp is on, says your workshop');
  });

  test('a program without MCP, a wrong address, and forgetting one', async ({ page, station }) => {
    await open(page, station);
    await connect(page);
    await own(page).getByLabel('Address', { exact: true }).fill('nowhere.lan:9000/mcp');
    await own(page).getByRole('button', { name: 'Save and look at its tools' }).click();
    await expect(own(page)).toContainText('leads nowhere');
    await own(page).getByRole('button', { name: 'Change', exact: true }).click();
    await own(page).getByLabel('How it is reached').selectOption('http');
    await own(page).getByLabel('Address', { exact: true }).fill('tools.lan:8123');
    await own(page).getByLabel('What it can do, as JSON').fill('{');
    await own(page).getByRole('button', { name: 'Save and look at its tools' }).click();
    await expect(own(page).getByRole('alert')).toContainText('not valid JSON');
    await own(page).getByLabel('What it can do, as JSON').fill('[{"name":"weather","description":"Reads the weather.","method":"GET","path":"/weather"}]');
    await own(page).getByRole('button', { name: 'Save and look at its tools' }).click();
    await expect(own(page).getByTestId('own-tool')).toContainText('weather');
    await own(page).getByRole('button', { name: 'Forget Workshop' }).click();
    await page.getByRole('button', { name: 'Forget it' }).click();
    await expect(own(page).getByTestId('tool-server')).toHaveCount(0);
  });
});
