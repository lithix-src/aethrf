// Where the source of this station is. Whoever changes the station and lets others use it over a network has
// to offer them the changed source (section 13 of the license), so they put its address here.
import { h } from './dom.js';

const source = 'https://github.com/lithix-src/aethrf';

const away = (href, text) => h('a', { href, target: '_blank', rel: 'noopener noreferrer' }, text);

export const license = () => h('span', { class: 'license', 'data-testid': 'license' }, '© 2026 Makeintellex, LLC / Free software without warranty, under ',
  away('https://www.gnu.org/licenses/agpl-3.0.html', 'AGPL 3.0'), ' / ', away(source, 'Source code'));
