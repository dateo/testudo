// The component gallery (/console/_gallery): every component of the design
// guide in every state, drawn from fixtures, to compare with the guide's
// previews in light and dark. Nothing here talks to the API.
import { ObjectPicker } from './components/object-picker.js';
import { ListInput, OrderedList, KeyValue } from './components/list-input.js';

const SPRITE = '/static/vendor/lucide/sprite.svg#';
function h(tag, attrs = {}, ...kids) {
  const n = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (v == null || v === false) continue;
    if (k === 'text') n.textContent = v;
    else if (k.startsWith('on')) n.addEventListener(k.slice(2), v);
    else n.setAttribute(k, v === true ? '' : v);
  }
  for (const k of kids.flat()) if (k != null) n.append(k);
  return n;
}
function icon(name) {
  const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  s.setAttribute('class', 'i');
  s.setAttribute('aria-hidden', 'true');
  const u = document.createElementNS('http://www.w3.org/2000/svg', 'use');
  u.setAttribute('href', SPRITE + name);
  s.append(u);
  return s;
}
const fill = (key, ...kids) => document.querySelector(`[data-fill="${key}"]`)?.replaceChildren(...kids.flat());

// ---- theme and table of contents ----
for (const b of document.querySelectorAll('[data-theme-set]')) {
  b.addEventListener('click', () => {
    document.documentElement.dataset.theme = b.dataset.themeSet;
    for (const x of document.querySelectorAll('[data-theme-set]')) x.setAttribute('aria-pressed', String(x === b));
  });
}
document.querySelector('.gal-toc').append(...[...document.querySelectorAll('.gal-sec')].map(s => h('a', { href: '#' + s.id, text: s.querySelector('h2').textContent })));

// ---- StatusBadge ----
const badge = (cls, ic, text) => h('span', { class: 'badge ' + cls }, icon(ic), text);
fill('badges', badge('badge-success', 'circle-check-big', 'Applied'), badge('badge-warning', 'clock', 'Pending'), badge('badge-info', 'loader-circle', 'Applying'),
  badge('badge-danger', 'circle-x', 'Failed'), badge('', 'ban', 'Disabled'), badge('', 'info', 'Default'), badge('', 'info', 'Generated'), badge('badge-info', 'pencil', 'Editing'));
const verdict = (v, ic, text) => h('span', { class: 'verdict verdict-' + v }, icon(ic), text);
fill('verdicts', verdict('allow', 'circle-check-big', 'Allow'), verdict('block', 'ban', 'Block'), verdict('reject', 'circle-x', 'Reject'), verdict('inspect', 'shield-check', 'Allow + inspect'));

// ---- ObjectPill ----
const pill = (ic, text, extra = '', mono = false) => h('a', { class: 'pill ' + extra, href: '#pill', title: text }, icon(ic), h('span', { class: 't' + (mono ? ' mono' : ''), text }));
fill('pills', pill('server', 'web-01'), pill('layers', 'Domain controllers'), pill('network', 'Clients'), pill('ethernet-port', 'WAN 1 · eth0'),
  pill('plug', 'HTTPS'), pill('hash', '10.20.0.0/24', '', true), pill('list-filter', 'Feodo C2 list'), pill('layers', 'Print servers', 'pill-neg'),
  h('span', { class: 'pill pill-more', text: '+4 more' }));

// ---- ObjectPicker (fixture sources) ----
const hosts = [{ id: 'h1', name: 'web-01', addresses: ['10.20.0.15'] }, { id: 'h2', name: 'web-02', addresses: ['10.20.0.16'] }, { id: 'h3', name: 'dc-01', addresses: ['10.30.0.10'] }];
const groups = [{ id: 'g1', name: 'Domain controllers', members: ['h3'] }, { id: 'g2', name: 'Web servers', members: ['h1', 'h2'] }];
const zones = [{ id: 'z1', name: 'Clients' }, { id: 'z2', name: 'Servers' }, { id: 'z3', name: 'Internet' }];
const first = o => o.members ? `${o.members.length} members` : (o.addresses || []).join(', ');
const multi = ObjectPicker({ id: 'gal-pick-src', label: 'Source', multiple: true, literal: 'address', value: ['g2'], literals: ['10.40.0.0/16'],
  sources: [{ kind: 'host', title: 'Hosts', icon: 'server', load: async () => hosts, value: first },
    { kind: 'host_group', title: 'Host groups', icon: 'layers', load: async () => groups, value: first }] });
const single = ObjectPicker({ id: 'gal-pick-zone', label: 'From', multiple: false, value: ['z1'],
  sources: [{ kind: '__self', title: 'This firewall', icon: 'shield', load: async () => [{ id: '__self', name: 'This firewall' }] },
    { kind: 'zone', title: 'Zones', icon: 'network', load: async () => zones }] });
fill('picker-multi', multi.node);
fill('picker-single', single.node);

// ListInput and its variants, each with values that show its states.
fill('li-ports', ListInput({ id: 'gal-li-ports', type: 'port-range', rule: 'portrange', label: 'Always-open UDP ports', value: ['53', '123', '500', '4500', '70000'] }).node);
fill('li-addr', ListInput({ id: 'gal-li-addr', type: 'address', rule: 'hostaddr', label: 'Address list', value: ['10.20.0.0/24', '192.168.10.0 255.255.255.0', 'FD00:20::/64'] }).node);
fill('li-dom', ListInput({ id: 'gal-li-dom', type: 'domain', rule: 'fqdn_or_wildcard', label: 'Domains', value: ['example.com', '*.corp.example', 'münchen.de'] }).node);
fill('li-dns', OrderedList({ id: 'gal-li-dns', type: 'server', rule: 'dnsupstream', label: 'DNS servers', value: ['1.1.1.1', '9.9.9.9#dns.quad9.net'], max: 8,
  describe: v => v.startsWith('1.1.1.1') ? '14 ms' : '180 ms · slow' }).node);
fill('li-kv', KeyValue({ label: 'Agent options', keyLabel: 'Option', valueLabel: 'Value', addLabel: 'Add option', value: { lanplus: '1', plug: '4' } }).node);
{
  const big = [];
  for (let i = 0; i < 4212; i++) big.push(`10.${(i >> 8) & 255}.${i & 255}.0/24`);
  big.push('10.0.0.300', '10.1.2.0/33', 'nas.example', '10.0.1.0/24', '10.0.2.0/24');
  fill('li-big', ListInput({ id: 'gal-li-big', type: 'address', rule: 'cidr', label: 'Alias entries', value: big, max: 65536 }).node);
}

// ---- EmptyState: the six variants ----
const empty = (ic, title, text, act, primary) => h('div', { class: 'card empty' }, h('div', { class: 'ico' }, icon(ic)), h('h4', { text: title }), h('p', { text }),
  act ? h('div', { class: 'row' }, h('button', { type: 'button', class: 'btn' + (primary ? ' btn-primary' : ''), text: act })) : null);
fill('empties',
  empty('plus', 'No port forwards', 'Publish a server to the internet with a port forward.', 'Publish a server', true),
  empty('clock', 'No sessions yet', 'Sessions appear as traffic passes.'),
  empty('circle-alert', 'Network scans need nmap', 'Install nmap on this node to scan for devices.', 'Copy install command'),
  empty('list-filter', 'Nothing matches name:web', 'Change the filter, or clear it to see every row.', 'Clear filters'),
  empty('lock-keyhole', 'Your role cannot read this', 'It needs firewall:read; an administrator grants it under Users & authentication.'),
  empty('circle-x', 'The rules could not be read', 'The server did not answer within 15 s.', 'Retry'));

// ---- Overview: four KPI tiles, rows filled to 12, chart states ----
const kpi = (ic, label, value, unit, foot, tone) => h('a', { class: 'card kpi s3', href: '#kpi' }, h('span', { class: 'kpi-label' }, icon(ic), h('span', { text: label })),
  h('span', { class: 'kpi-value' }, value, unit ? h('small', { text: unit }) : null), h('span', { class: 'kpi-foot' + (tone ? ' delta-' + tone : ''), text: foot }));
const panel = (span, title, unit, body) => h('div', { class: `chart-panel card panel s${span} h-chart` },
  h('div', { class: 'chart-head' }, h('h3', {}, title, h('span', { class: 'muted', text: ' ' + unit }))), h('div', { class: 'chart-plot' }, body));
const bars = rows => h('div', { class: 'stack' }, rows.map(([l, v, max]) => h('div', { class: 'bar-row' }, h('span', { text: l }),
  h('span', { class: 'track' }, h('span', { class: 'fill', style: `width: ${Math.round(100 * v / max)}%; display: block` })), h('span', { class: 'v', text: v.toLocaleString() }))));
const state = (strong, text, act) => h('div', { class: 'state' }, h('strong', { text: strong }), h('span', { text }), act ? h('button', { type: 'button', class: 'btn btn-sm', text: act }) : null);
fill('overview',
  kpi('shield', 'Firewall', 'Applied', '', 'Default: Block · 148 rules'), kpi('arrow-down-up', 'Sessions', '23,418', '', '18% of 131,072'),
  kpi('bell', 'Open alerts', '3', '', '1 critical', 'down'), kpi('activity', 'Network quality', '–', '', 'Collecting since 10:31'),
  panel(8, 'Blocked by the firewall', 'packets per second, 1 h', h('div', { class: 'skel', style: 'height: 100%', 'aria-busy': 'true' })),
  panel(4, 'Top blocked ports', 'logged connections, 1 h', bars([['port 23', 3118, 3118], ['port 445', 1204, 3118], ['port 3389', 611, 3118]])),
  panel(6, 'Logged connections by verdict', 'per second, 1 h', state('Nothing recorded in the last 1 h', 'Only rules that log appear here.', 'Turn on logging')),
  panel(6, 'Rules by hits', 'since the rules were applied', state('The hit counts could not be read', 'The engine did not answer.', 'Retry')));

// ---- DataTable: the rule table ----
const td = (...k) => h('td', {}, ...k);
fill('table', h('table', { class: 'rule-table' },
  h('thead', {}, h('tr', {}, ['#', 'Name', 'Source', 'Destination', 'Service', 'Verdict', 'Hits 24 h'].map(t => h('th', { text: t })))),
  h('tbody', {},
    h('tr', { class: 'rule-section' }, h('th', { colspan: 7 }, 'Traffic through')),
    h('tr', { class: 'rule-group' }, h('th', { colspan: 7 }, 'Clients › Internet', h('span', { class: 'muted', text: '2 rules' }))),
    h('tr', { class: 'rule-row' }, td(h('span', { class: 'mono', text: '4' })), td(h('a', { href: '#table', text: 'Clients to internet (web)' })), td(pill('network', 'Clients VLAN 20')),
      td(pill('globe', 'Internet')), td(pill('plug', 'Web browsing')), td(verdict('allow', 'circle-check-big', 'Allow')), h('td', { class: 'num', text: '2.81 M' })),
    h('tr', { class: 'rule-row open' }, td(h('span', { class: 'mono', text: '5' })), td(h('a', { href: '#table', text: 'Block Feodo C2' })), td(pill('network', 'Clients')),
      td(pill('list-filter', 'Feodo C2 list')), td(h('span', { class: 'dim', text: 'Any' })), td(verdict('block', 'ban', 'Block')), h('td', { class: 'num', text: '3,118' })),
    h('tr', { class: 'rule-row off' }, td(h('span', { class: 'mono', text: '6' })), td(h('a', { href: '#table', text: 'Old FTP' }), ' ', badge('', 'ban', 'Disabled')), td(pill('network', 'Clients')),
      td(pill('server', 'ftp-01')), td(pill('plug', '21/TCP', '', true)), td(verdict('allow', 'circle-check-big', 'Allow')), h('td', { class: 'num', text: '0' })),
    h('tr', { class: 'rule-default' }, td('·'), td('Everything else'), h('td', { colspan: 3, class: 'dim', text: 'What no rule above decided' }),
      td(verdict('block', 'ban', 'Block')), td(h('span', { class: 'owner-default', text: 'Default' }))))),
  h('div', { class: 'tbl-foot', text: '148 rules · 3 shown · Updated 10:42' }));

// ---- SideSheet: view, edit, discard ----
const frame = (cls, kind, title, badges, head, body, foot) => h('div', { class: 'gal-sheet-frame' }, h('aside', { class: 'sheet cfg gal-static ' + cls, 'aria-label': title },
  h('div', { class: 'sheet-nav' }, h('span', { class: 'kind' }, icon('server'), h('span', { text: kind })), h('span', { class: 'sheet-pos', text: '3 of 42' }), h('span', { class: 'spacer' }),
    h('button', { class: 'btn btn-sm btn-ghost btn-icon', type: 'button', 'aria-label': 'Close' }, icon('x'))),
  h('header', { class: 'sheet-head' }, h('div', { class: 'sheet-title' }, h('h2', { text: title }), h('span', { class: 'sheet-badges' }, badges)), head),
  h('div', { class: 'sheet-body' }, body), foot ? h('footer', { class: 'sheet-foot' + (foot.asking ? ' asking' : '') }, foot.kids) : null));
const facts = h('div', { class: 'sheet-facts' }, h('span', { class: 'sheet-fact' }, h('span', { class: 'subtle', text: 'Addresses ' }), h('span', { class: 'mono', text: '10.20.0.15' })),
  h('span', { class: 'sheet-fact' }, h('span', { class: 'subtle', text: 'Zone ' }), 'Servers'));
const actions = h('div', { class: 'sheet-actions' }, h('button', { class: 'btn btn-primary', type: 'button' }, icon('pencil'), 'Edit'),
  h('a', { class: 'btn', href: '#sheet' }, icon('shield'), 'Create rule'), h('a', { class: 'btn', href: '#sheet' }, icon('scroll-text'), 'Show logs'),
  h('span', { class: 'sheet-more-wrap' }, h('button', { class: 'btn btn-icon', type: 'button', 'aria-label': 'More actions' }, icon('ellipsis'))));
const tabs = h('div', { class: 'tabs sheet-tabs', role: 'tablist' }, ['Overview', 'References', 'History'].map((t, i) => h('button', { class: 'tab', role: 'tab', type: 'button', 'aria-selected': String(i === 0), text: t })));
const props = h('table', { class: 'cfg-table kv' }, h('tbody', {}, [['Kind', 'Host'], ['Description', 'Public web server'], ['Used by', '2 rules, 1 port forward'], ['Changed', '2 min ago by a.meyer']]
  .map(([k, v]) => h('tr', {}, h('th', { text: k }), h('td', { text: v })))));
const field = (label, value, help) => h('label', { class: 'cfg-field' }, h('span', { class: 'lbl', text: label }), h('input', { class: 'input', value }), help ? h('small', { text: help }) : null);
const footEdit = { kids: [h('span', { class: 'sheet-status', text: '1 unsaved change' }), h('span', { class: 'spacer' }), h('button', { class: 'btn', type: 'button', text: 'Cancel' }),
  h('span', { class: 'btn-split' }, h('button', { class: 'btn btn-primary', type: 'button', text: 'Apply' }), h('button', { class: 'btn btn-primary', type: 'button', 'aria-label': 'Add to change set' }, icon('chevron-down')))] };
const footAsk = { asking: true, kids: [h('div', { class: 'sheet-ask' }, h('span', { text: 'Discard 1 unsaved change?' }), h('button', { class: 'btn', type: 'button', text: 'Keep editing' }),
  h('button', { class: 'btn btn-danger', type: 'button', text: 'Discard' }))] };
fill('sheets',
  frame('', 'Host', 'web-01', badge('badge-success', 'circle-check-big', 'Applied'), [facts, actions, tabs], h('div', { class: 'sheet-panel' }, props)),
  frame('', 'Host', 'web-01', badge('badge-info', 'pencil', 'Editing'), null, [field('Name', 'web-01', 'Unique per type'), field('Addresses', '10.20.0.15')], footEdit),
  frame('', 'Host', 'web-01', badge('badge-info', 'pencil', 'Editing'), null, [field('Name', 'web-02')], footAsk));

// ---- Wizard ----
const step = (cls, n, t) => h('li', { class: cls }, h('span', {}, cls === 'done' ? icon('check') : h('span', { class: 'n', text: String(n) }), t));
fill('wizard', h('aside', { class: 'sheet cfg gal-static wizard-sheet', 'aria-label': 'Publish a server' },
  h('div', { class: 'sheet-nav' }, h('span', { class: 'kind' }, icon('plus'), h('span', { text: 'Guided' }))),
  h('header', { class: 'sheet-head' }, h('div', { class: 'sheet-title' }, h('h2', { text: 'Publish a server' })),
    h('ol', { class: 'wizard-steps' }, step('done', 1, 'Server'), step('done', 2, 'Access'), step('on', 3, 'Certificate'), step('', 4, 'Review'))),
  h('div', { class: 'sheet-body' }, h('p', { class: 'wizard-q', text: 'Which certificate does web-01 present on HTTPS?' }),
    h('ul', { class: 'wizard-review' }, h('li', {}, icon('arrow-right-left'), h('span', { class: 'wr-kind subtle', text: 'NAT rule' }), h('span', { class: 'wr-name', text: 'web-01 HTTPS' }), badge('badge-success', 'plus', 'New')),
      h('li', {}, icon('server'), h('span', { class: 'wr-kind subtle', text: 'Host' }), h('span', { class: 'wr-name', text: 'web-01' }), h('span', { class: 'badge badge-info', text: 'Reused' })))),
  h('footer', { class: 'sheet-foot' }, h('button', { class: 'btn', type: 'button', text: 'Back' }), h('span', { class: 'spacer' }),
    h('span', { class: 'wizard-count subtle', text: 'Step 3 of 4' }), h('button', { class: 'btn btn-primary', type: 'button', text: 'Next' }))));

// ---- Network device components (docs/design/components: PortTile …
// MismatchCallout), from fixtures ----
if (window.NetDev) {
  const N = window.NetDev;
  const port = (n, extra = {}) => ({ if_index: n, name: 'Gi1/0/' + n, oper: 'up', admin: 'up', speed_mbps: 1000, duplex: 'full', pvid: [10, 20, 30, 40][n % 4],
    position: { member: 1, number: n }, ...extra });
  const tiles = [port(1), port(2, { oper: 'down' }), port(3, { admin: 'down' }), port(4, { name: 'Gi1/0/4' }), port(5, { poe: { status: 'delivering' } }),
    port(6), port(7, { name: 'Te1/1/1', speed_mbps: 10000, position: { member: 1, number: 1 } }), port(8, { aggregator: 100 })];
  const panelPorts = Array.from({ length: 24 }, (_, i) => port(i + 1, i % 7 === 3 ? { oper: 'down' } : i % 5 === 0 ? { poe: { status: 'delivering' } } : {}))
    .concat([1, 2, 3, 4].map(n => port(100 + n, { name: 'Te1/1/' + n, speed_mbps: 10000, position: { member: 1, number: n }, tagged: [20, 30] })));
  const labelled = (el, t) => h('figure', { class: 'gal-nd-item' }, el, h('figcaption', { class: 'subtle', text: t }));
  const errs = new Set(['Gi1/0/4']);
  fill('netdev',
    h('h3', { text: 'PortTile' }),
    h('div', { class: 'row' }, labelled(N.portTile(tiles[0]), 'Up'), labelled(N.portTile(tiles[1]), 'No link'), labelled(N.portTile(tiles[2]), 'Disabled'),
      labelled(N.portTile(tiles[3], { errorPorts: errs }), 'Errors'), labelled(N.portTile(tiles[4]), 'PoE delivering'), labelled(N.portTile(tiles[5], { selected: true }), 'Selected'),
      labelled(N.portTile(tiles[6]), 'Uplink / SFP'), labelled(N.portTile(tiles[7]), 'LAG member')),
    h('h3', { text: 'FrontPanel (24 + 4)' }), N.frontPanel(panelPorts, { selected: 5 }).el, N.frontLegend('status', [{ id: 10, name: 'Management' }, { id: 20, name: 'Clients' }, { id: 30, name: 'Guests-IoT' }, { id: 40, name: 'Access points' }]),
    h('h3', { text: 'LinkBadge' }), h('div', { class: 'row' }, N.linkBadge(port(1)), N.linkBadge(port(1, { speed_mbps: 10000 })), N.linkBadge(port(1, { speed_mbps: 2500 })),
      N.linkBadge(port(1, { speed_mbps: 100, duplex: 'half' })), N.linkBadge(port(1, { oper: 'down' }))),
    h('h3', { text: 'PoeMeter' }), h('div', { class: 'row' }, N.poeMeter(212, 740), N.poeMeter(640, 740)),
    h('h3', { text: 'VlanChip and VLAN cell' }), h('div', { class: 'row' }, N.vlanChip(10, 'Management'), N.vlanChip(20, 'Clients'), N.vlanChip(30, 'Guests-IoT'),
      N.vlanCell('untagged', 20, 'Gi1/0/3'), N.vlanCell('tagged', 20, 'Te1/1/1'), N.vlanCell('missing', 40, 'Te1/1/1')),
    h('h3', { text: 'DataSourceChip' }), h('div', { class: 'row' }, N.sourceChip('snmpv3', new Date(Date.now() - 60e3), 60), N.sourceChip('snmpv2c'),
      N.sourceChip('lldp'), N.sourceChip('arp'), N.sourceChip('controller'), N.sourceChip('snmpv3', new Date(Date.now() - 3 * 3600e3), 60)),
    h('h3', { text: 'NeighbourRow and PathHop' }),
    h('div', { class: 'gal-grid2' }, N.neighbourRow({ name: 'sw-floor2', kind: 'switch', model: 'Aruba 2930F', what: 'bridge', localPort: 'Te1/1/3', remotePort: 'Gi1/0/49', down: true, known: true }),
      N.pathHops({ mac: '3c:7c:3f:12:9a:01', ip: '10.20.0.87', port: 'Gi1/0/14', mode: 'access', vlan: 30,
        path: [{ name: 'sw-core-01', out: 'Te1/1/1', trunk: true, vlans: [10, 20, 30], speed_mbps: 10000 }], testudo_port: 'eth2', interface: 'eth3.30', zone: 'Guests-IoT' })),
    h('h3', { text: 'ConfigDiffRow and MismatchCallout' }),
    N.diffRows([{ path: 'Gi1/0/14 · access VLAN', before: '20', after: '30', at: '09:42', effect: 'on the switch' }]),
    N.mismatch({ title: 'DESKTOP-7Q2K sits in VLAN 30 but is a Clients host', consequence: 'It reaches the firewall in Guests-IoT, so the rules for Clients no longer apply to it.',
      testudo: 'host DESKTOP-7Q2K in eth3.20 (VLAN 20, zone Clients)', other: 'sw-core-01 Gi1/0/14 puts it in VLAN 30', device_name: 'sw-core-01', severity: 'warn',
      actions: [{ label: 'Update the host', kind: 'testudo', href: '#' }, { label: 'Copy switch command', kind: 'copy', command: 'interface Gi1/0/14\n switchport access vlan 20' }, { label: 'Mark as intended', kind: 'intended' }] },
    { onIntended: () => {} }),
    h('h3', { text: 'Device kinds' }), h('div', { class: 'row' }, ['switch', 'router', 'firewall', 'access-point', 'phone', 'printer', 'camera', 'server', ''].map(k => h('span', { class: 'row' }, N.kindIcon(k), h('span', { text: N.kindName(k) })))));
}

// ---- Iconography: the sprite's catalogue ----
fetch('/static/vendor/lucide/icons.txt').then(r => r.ok ? r.text() : '').then(t => {
  const rows = t.split('\n').map(l => l.trim()).filter(l => l && !l.startsWith('#')).map(l => { const [name, ...rest] = l.split('#'); return [name.trim(), rest.join('#').trim()]; });
  fill('icons', rows.map(([name, meaning]) => h('figure', { class: 'gal-icon' }, icon(name), h('figcaption', {}, h('span', { class: 'mono', translate: 'no', text: name }), meaning ? h('span', { class: 'subtle', text: meaning }) : null))));
});
