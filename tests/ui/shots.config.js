// Takes a picture of every screen, with the test station's made-up data.
// SHOTS_DIR says where they go.
module.exports = {
  ...require('./playwright.config.js'), testDir: './shots',
  use: { viewport: { width: 1360, height: 900 }, deviceScaleFactor: 2, timezoneId: 'America/Los_Angeles', trace: 'off' },
};
