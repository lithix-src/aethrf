const { execFileSync } = require('node:child_process');
const path = require('node:path');

// Compiles the test station once, with the UI files as they are now.
module.exports = () => {
  const root = path.resolve(__dirname, '../..');
  execFileSync('go', ['build', '-o', path.join(__dirname, '.build/station'), './tests/ui/station'], { cwd: root, stdio: 'inherit' });
};
