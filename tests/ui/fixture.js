const base = require('@playwright/test');
const { spawn } = require('node:child_process');
const path = require('node:path');

// One station per test, with its own disk. `options` are the station's flags.
async function boot(options) {
  const child = spawn(path.join(__dirname, '.build/station'), options, { stdio: ['ignore', 'pipe', 'inherit'] });
  const ready = await new Promise((resolve, reject) => {
    let out = '';
    child.stdout.on('data', (chunk) => {
      out += chunk;
      if (out.includes('\n')) resolve(JSON.parse(out));
    });
    child.on('exit', (code) => reject(new Error(`station exited with ${code}`)));
  });
  const call = async (method, where, body, { token = ready.token, key } = {}) => {
    const headers = { Authorization: `Bearer ${token}` };
    if (key) headers['Idempotency-Key'] = key;
    const response = await fetch(ready.url + where, { method, headers, body: body && JSON.stringify(body) });
    const text = await response.text();
    if (!response.ok) throw new Error(`${method} ${where}: ${response.status} ${text}`);
    return text ? JSON.parse(text) : null;
  };
  return {
    ...ready,
    call,
    link: (view = '') => `${ready.url}/#sign-in=${ready.token}${view && `&to=${view}`}`,
    fail: (reason) => fetch(`${ready.control}/fail/${reason}`, { method: 'POST' }),
    heal: (ms = 300) => fetch(`${ready.control}/heal/${ms}`, { method: 'POST' }),
    // The duties run once at every start. idle waits until that is over.
    idle: () => base.expect.poll(async () => {
      const [{ duties }, { receiver }] = await Promise.all([call('GET', '/v1/duties'), call('GET', '/v1/station')]);
      return !receiver.active_job_id && duties.every((d) => Date.parse(d.next_due_at) > Date.now());
    }).toBe(true),
    // An agent system that runs one agent with a grant of its own.
    async agent(run, scopes = ['observe', 'submit']) {
      const broker = await call('POST', '/v1/admin/clients', { name: `system-${run.toLowerCase().replace(/[^a-z0-9]+/g, '-').slice(0, 40)}`, kind: 'broker', level: 'operate' });
      const grant = await call('POST', '/v1/grants', {
        agent_id: 'scout', team_id: 'rf', run_id: run, scopes, profiles: ['fm_baseline'], ttl_seconds: 900, max_jobs: 3,
      }, { token: broker.secret, key: `mint-${run}` });
      return { broker, grant, scan: (key, body = {}) => call('POST', '/v1/jobs',
        { profile_id: 'fm_baseline', start_within_seconds: 60, ...body }, { token: grant.token, key }) };
    },
    async stop() {
      if (child.exitCode !== null) return;
      const gone = new Promise((resolve) => child.once('exit', resolve));
      child.kill('SIGTERM');
      await gone;
    },
  };
}

const test = base.test.extend({
  flags: [[], { option: true }],
  station: async ({ flags }, use) => {
    const station = await boot(flags);
    await use(station);
    await station.stop();
  },
  // A second station with the port for other devices, and a login there that may only read.
  cabin: async ({ cabinFlags }, use) => {
    const cabin = await boot(['-direct', '-name=cabin-1', ...cabinFlags]);
    // The port makes its certificate when it opens, which can be after the first login.
    let network;
    await base.expect.poll(async () => {
      ({ network } = await cabin.call('GET', '/v1/admin/configuration'));
      return network.direct?.certificate_sha256;
    }).toBeTruthy();
    const login = await cabin.call('POST', '/v1/admin/clients', { name: 'home', kind: 'standalone', level: 'read' });
    await use({ ...cabin, address: cabin.phone.replace('https://', ''), fingerprint: network.direct.certificate_sha256, login });
    await cabin.stop();
  },
  cabinFlags: [[], { option: true }],
  // Every request the page makes, and every error it logs.
  traffic: async ({ page }, use) => {
    const seen = { requests: [], errors: [] };
    page.on('request', (r) => seen.requests.push({ method: r.method(), url: r.url() }));
    page.on('pageerror', (e) => seen.errors.push(String(e)));
    await use(seen);
    base.expect(seen.errors).toEqual([]);
  },
});

const views = ['station', 'map', 'history', 'queue', 'records', 'recipes', 'health', 'settings'];

// open signs in and waits until a view has its data.
async function open(page, station, view = 'station') {
  await page.goto(station.link(view));
  await ready(page, view);
}

async function ready(page, view) {
  await base.expect(page.locator(`main[data-view="${view}"][data-ready="true"]`)).toBeVisible();
}

async function go(page, view) {
  await page.locator(`nav a[href="#/${view}"]`).click();
  await ready(page, view);
}

module.exports = { test, expect: base.expect, open, go, ready, views };
