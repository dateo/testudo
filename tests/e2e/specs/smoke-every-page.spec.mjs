// pages: dashboard, sites, anomalies, flows, devices, ifaces, wifi, routes, firewall, nat, wireguard, tcpdump
// pages: talkers, probes, alerts, history, health, access, logs, sessions, kroutes, neighbours, traffic, sessions-overview
// pages: firewall-overview, scans, netdev, netdev-overview, netdev-devices, netdev-device, netdev-port, vpn-overview, ifaces-overview, routing-overview, devices-overview, health-overview
// pages: assistant-health, ov-threat, ov-nat, ov-hosts, consistency, ov-services, ov-lists, ov-logs, ov-dhcp, ov-dns, ov-lb, ov-users
// pages: signed-in, ov-certs, ov-integrations, ov-access, ov-guest, diagnose, diagnostics, lb, dhcp, dns, ntp, cluster
// pages: changes, topology, objects, ips, intel, svccat, certs, identity, guests, nac, nac-overview, nac-policies
// pages: nac-sessions, nac-settings, settings
// pages: objects/access-grants, objects/access-policies, objects/access-resources, objects/access-settings, objects/ai-endpoints, objects/aliases, objects/api-tokens, objects/app-rules, objects/bgp-neighbors, objects/bonds, objects/bridges, objects/captive-portals
// pages: objects/certificate-authorities, objects/certificates, objects/check-exceptions, objects/cluster-nodes, objects/credentials, objects/data-defaults, objects/device-certificates, objects/device-classes, objects/device-merges, objects/dhcp-relays, objects/dhcp-scopes, objects/dhcpv6-clients
// pages: objects/dns-records, objects/dns-resolvers, objects/dynamic-dns, objects/fabrics, objects/fence-devices, objects/filter-rules, objects/firewall-policies, objects/firmware-baselines, objects/gateways, objects/geo-regions, objects/groups, objects/ha-pairs, objects/holiday-calendars
// pages: objects/host-groups, objects/hosts, objects/infra-discoveries, objects/intel-sources, objects/interfaces, objects/ips-policies, objects/ips-rule-sources, objects/ipsec-tunnels, objects/lb-backend-pools, objects/lb-routers, objects/lb-services, objects/ldap-directories, objects/mdm-connections
// pages: objects/log-exports, objects/middlewares, objects/mobile-devices, objects/nac-endpoints, objects/nac-policies, objects/nac-roles, objects/nac-scopes, objects/nac-settings, objects/nat-rules, objects/network-devices, objects/node-settings, objects/ntp-services, objects/oidc-providers
// pages: objects/ospf-areas, objects/path-policies, objects/policy-routes, objects/policy-set-instances, objects/policy-sets, objects/pppoe, objects/radius-accounting, objects/radius-clients, objects/radius-servers, objects/roles, objects/rollout-policies, objects/router-adverts
// pages: objects/routes, objects/saml-providers, objects/scan-schedules, objects/service-groups, objects/services, objects/sign-in-settings, objects/sites, objects/snmp-agents, objects/snmp-profiles, objects/snmp-users, objects/spiffe-settings, objects/tacacs-servers, objects/users
// pages: objects/update-policies, objects/vlans, objects/voucher-batches, objects/vrfs, objects/wall-displays, objects/wg-peers, objects/wg-tunnels, objects/wifi-networks, objects/wifi-radios, objects/wifi-roaming-groups, objects/wireless-controllers, objects/xdp-filters, objects/zones
// pages: wizard/Port forward, wizard/Publish a web service, wizard/Publish from a home line, wizard/Load balancing, wizard/Internet access for a zone, wizard/Site-to-site VPN
// pages: wizard/Remote access VPN, wizard/Threat protection, wizard/Wi-Fi network, wizard/Guest Wi-Fi, wizard/Enterprise Wi-Fi, wizard/New network segment
// pages: wizard/Set up network access, wizard/First setup
// Every page of the console, every object list and every wizard, opened
// signed in as the administrator: it draws, shows content or a state that
// says why not, makes no script error, gets no server error from the
// console, and passes the accessibility check. The other specs test what
// a page does; this one makes sure none is left untested at all. The
// lists above are checked against index.html, the model and wizards.js by
// internal/web/completeness_test.go, so a new page lands here.
import { test, expect, a11y } from '../fixtures.mjs';

const PANES = ["dashboard", "sites", "anomalies", "flows", "devices", "ifaces", "wifi", "routes", "firewall", "nat", "wireguard", "tcpdump", "talkers", "probes", "alerts", "history", "health", "access", "logs", "sessions", "kroutes", "neighbours", "traffic", "sessions-overview", "firewall-overview", "scans", "netdev", "netdev-overview", "netdev-devices", "netdev-device", "netdev-port", "vpn-overview", "ifaces-overview", "routing-overview", "devices-overview", "health-overview", "assistant-health", "ov-threat", "ov-nat", "ov-hosts", "consistency", "ov-services", "ov-lists", "ov-logs", "ov-dhcp", "ov-dns", "ov-lb", "ov-users", "signed-in", "ov-certs", "ov-integrations", "ov-access", "ov-guest", "diagnose", "diagnostics", "lb", "dhcp", "dns", "ntp", "cluster", "changes", "topology", "objects", "ips", "intel", "svccat", "certs", "identity", "guests", "nac", "nac-overview", "nac-policies", "nac-sessions", "nac-settings", "settings"];
const LISTS = ["access-grants", "access-policies", "access-resources", "access-settings", "ai-endpoints", "aliases", "api-tokens", "app-rules", "bgp-neighbors", "bonds", "bridges", "captive-portals", "certificate-authorities", "certificates", "check-exceptions", "cluster-nodes", "credentials", "data-defaults", "device-certificates", "device-classes", "device-merges", "dhcp-relays", "dhcp-scopes", "dhcpv6-clients", "dns-records", "dns-resolvers", "dynamic-dns", "fabrics", "fence-devices", "filter-rules", "firewall-policies", "firmware-baselines", "gateways", "geo-regions", "groups", "ha-pairs", "holiday-calendars", "host-groups", "hosts", "infra-discoveries", "intel-sources", "interfaces", "ips-policies", "ips-rule-sources", "ipsec-tunnels", "lb-backend-pools", "lb-routers", "lb-services", "ldap-directories", "log-exports", "mdm-connections", "middlewares", "mobile-devices", "nac-endpoints", "nac-policies", "nac-roles", "nac-scopes", "nac-settings", "nat-rules", "network-devices", "node-settings", "ntp-services", "oidc-providers", "ospf-areas", "path-policies", "policy-routes", "policy-set-instances", "policy-sets", "pppoe", "radius-accounting", "radius-clients", "radius-servers", "roles", "rollout-policies", "router-adverts", "routes", "saml-providers", "scan-schedules", "service-groups", "services", "sign-in-settings", "sites", "snmp-agents", "snmp-profiles", "snmp-users", "spiffe-settings", "tacacs-servers", "update-policies", "users", "vlans", "voucher-batches", "vrfs", "wall-displays", "wg-peers", "wg-tunnels", "wifi-networks", "wifi-radios", "wifi-roaming-groups", "wireless-controllers", "xdp-filters", "zones"];
const WIZARDS = ["Port forward", "Publish a web service", "Publish from a home line", "Load balancing", "Internet access for a zone", "Site-to-site VPN", "Remote access VPN", "Threat protection", "Wi-Fi network", "Guest Wi-Fi", "Enterprise Wi-Fi", "New network segment", "Set up network access", "First setup"];

// A kind edited on a page of its own rather than a list.
const LIST_AT = { 'data-defaults': 'default-data' };

// Panes that show one thing need its id; an unknown one must be said so.
const QUERY = { 'netdev-device': '?id=00:00:5e:00:53:01', 'netdev-port': '?device=00:00:5e:00:53:01&port=1' };

// watch records what goes wrong in the page while one page is open.
function watch(page) {
  const seen = { errors: [], server: [] };
  page.on('pageerror', e => seen.errors.push(e.message));
  page.on('response', r => {
    if (r.status() >= 500) seen.server.push(`${r.status()} ${r.request().method()} ${new URL(r.url()).pathname}`);
  });
  return seen;
}

async function settle(page) {
  // Let the page fetch and draw; live data streams, so no network idle.
  await page.waitForTimeout(400);
}

async function check(page, seen, what) {
  await settle(page);
  expect.soft(seen.errors, `no script error on ${what}`).toEqual([]);
  expect.soft(seen.server, `no server error on ${what}`).toEqual([]);
  seen.errors.length = 0;
  seen.server.length = 0;
}

for (const pane of PANES) {
  test(`pane ${pane} draws`, async ({ page }) => {
    const seen = watch(page);
    await page.evaluate(h => { location.hash = h; }, `#/live/${pane}${QUERY[pane] || ''}`);
    // A section's entry (firewall, nat, dhcp, …) goes on to the section's
    // first page: a live pane or a configuration view.
    await settle(page);
    const hash = await page.evaluate(() => location.hash);
    if (hash.startsWith('#/live/')) {
      const shown = hash.slice('#/live/'.length).split('?')[0];
      expect(PANES, `#/live/${pane} went to ${hash}`).toContain(shown);
      const el = page.locator(`.pane.active[data-pane="${shown}"]`);
      await expect(el).toBeVisible();
      await expect(el).not.toBeEmpty();
    } else {
      const main = page.locator('#cfg-main');
      await expect(main, `#/live/${pane} went to ${hash}`).toBeVisible();
      await expect(main.locator('h1, h2').first()).toBeVisible();
    }
    await check(page, seen, pane);
    await a11y(page, `the ${pane} pane`);
  });
}

for (const plural of LISTS) {
  test(`list ${plural} draws and its form opens`, async ({ page }) => {
    const seen = watch(page);
    await page.evaluate(h => { location.hash = h; }, `#/${LIST_AT[plural] || plural}`);
    const main = page.locator('#cfg-main');
    await expect(main).toBeVisible();
    await expect(main.locator('h1, h2').first()).toBeVisible();
    await expect(main.locator('table, .empty, .ovp-state, [role="status"], .card, section, form').filter({ visible: true }).first()).toBeVisible();
    await check(page, seen, plural);
    await a11y(page, `the ${plural} list`);
    // The form for a new one, where the console offers it.
    const add = main.locator('header button.btn-primary').first();
    if (await add.count() && await add.isEnabled()) {
      await add.click();
      const sheet = page.locator('aside.sheet');
      if (await sheet.isVisible().catch(() => false)) {
        await expect(sheet.locator('input, select, textarea, [role="combobox"]').first()).toBeAttached();
        await check(page, seen, `the new ${plural} form`);
        await a11y(page, `the new ${plural} form`);
      }
    }
  });
}

for (const title of WIZARDS) {
  test(`wizard ${title} opens`, async ({ page }) => {
    const seen = watch(page);
    // Wizards start from the configuration view.
    await page.evaluate(() => { location.hash = '#/zones'; });
    await expect(page.locator('#cfg-main')).toBeVisible();
    await page.evaluate(t => window.Wizards.list.find(w => w.title === t).run(), title);
    // It opens, or says what it needs first (First setup needs an
    // uplink, which this console does not have).
    const sheet = page.locator('aside.sheet');
    const needs = page.getByRole('alert').filter({ hasText: /needs/ });
    await expect(sheet.or(needs).first()).toBeVisible();
    if (await sheet.isVisible()) await expect(sheet.locator('.sheet-foot .btn-primary')).toBeVisible();
    await check(page, seen, title);
    await a11y(page, `the ${title} wizard`);
  });
}
