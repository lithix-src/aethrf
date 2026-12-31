// "Phone": the ways to this page from the owner's other devices, and what to run for each.
// It only shows them. They are turned on where the station runs, because a page that could
// open the station to others would be worth stealing a login for.
import { h } from '../lib/dom.js';
import { onlyHere } from '../lib/agents.js';
import { state } from '../lib/store.js';
import { badge, card, copy, link, note } from './fields.js';

const run = (command) => h('div', { class: 'inline command' }, h('code', {}, command), copy(() => command));
const places = (list) => h('ul', { class: 'list' }, list.map((at) => h('li', {}, h('div', { class: 'mono' }, at), copy(() => at))));
// As a browser shows it: pairs of capital letters.
const spaced = (mark) => mark.toUpperCase().match(/../g).join(' ');

const inFront = (addresses = []) => card({ is: ['set', 'One way'], 'data-testid': 'in-front' }, h('header', {}, h('h2', {}, 'Tailscale, or another address in front'), badge(addresses.length ? 'good' : '', addresses.length ? 'Set up' : 'Off')),
  h('p', { class: 'soft' }, 'A program on the station’s computer takes the connection, encrypts it and passes it on. With Tailscale the phone reaches it at home and away, and nobody outside of your own network of devices does.'),
  addresses.length > 0 && places(addresses), !addresses.length && h('p', { class: 'small' }, 'Install Tailscale on the computer and on the phone, sign in on both, and run:'), !addresses.length && run('task phone:tailscale'));

const direct = (port) => card({ is: ['set', 'Another way'], 'data-testid': 'direct' }, h('header', {}, h('h2', {}, 'Home Wi-Fi, or your router’s VPN'), badge(port ? 'good' : '', port ? 'On' : 'Off')),
  h('p', { class: 'soft' }, 'The station opens a second port, which is always encrypted. Every device in your home network can reach it, also through a VPN of your router, and still needs a login.'),
  port ? [places(port.addresses), port.certificate_sha256 && h('div', {}, h('p', { class: 'small' }, 'The browser warns once, because the station made its certificate itself. Compare the SHA-256 fingerprint there with this one:'), h('div', { class: 'secret' }, spaced(port.certificate_sha256)))]
    : [h('p', { class: 'small' }, 'Run this on the station’s computer. It finds the computer’s address in your home network, and says what your firewall needs:'), run('task phone:direct')]);

export function phone() {
  const net = state.config.network;
  const any = net.direct || net.addresses?.length;
  return h('div', { class: 'split' }, h('div', { class: 'stack' },
    location.protocol === 'https:' && !onlyHere(location.hostname) && note('This device is connected', `It uses ${location.origin}.`, 'good', 'check'),
    inFront(net.addresses), direct(net.direct)),
  h('div', { class: 'stack' }, card({ is: 'set' }, h('h2', {}, 'Sign a phone in'), any ? [h('p', { class: 'soft' }, 'Run this on the station’s computer, and scan the code that it prints with the phone’s camera. The code works once, and for 15 minutes:'), run('task phone:link')]
    : h('p', { class: 'soft' }, 'First turn on one of the two ways. Then a command prints a code to scan: task phone:link.'),
  h('p', { class: 'dim small' }, 'Each phone gets a login of its own, so that you can end one without the others. This page cannot make it: only the station’s computer can make a login for an owner.'),
  h('div', { class: 'actions' }, link('#/settings/access', 'Logins', '', 'link'))),
  card({ is: 'set' }, h('h2', {}, 'Use the Android app'), h('p', { class: 'soft' }, 'It gets a code of its own, here on the page.'), h('div', { class: 'actions' }, link('#/settings/devices', 'Connect a phone', '', 'link'))),
  card({ is: 'set' }, h('h2', {}, 'Turn both off'), run('task phone:off'), h('p', { class: 'dim small' }, 'Neither way is for the internet. Do not forward these ports in your router. The guide is docs/PHONE.md.'))));
}
