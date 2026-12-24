// The browser tests. See docs/UI.md.
module.exports = {
  testDir: './specs',
  globalSetup: require.resolve('./build.js'),
  timeout: 45_000,
  expect: { timeout: 8_000 },
  workers: 3,
  reporter: [['list']],
  use: { viewport: { width: 1360, height: 900 }, timezoneId: 'America/Los_Angeles', trace: 'off' },
};
