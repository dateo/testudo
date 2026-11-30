// pages: access
// SSH by name (docs/decisions/0036-access-by-name.md, DA6; issues #13 and
// #14): an ssh resource with a host key shows on the Access tab with the
// known_hosts line for the host CA and a button for its host certificate;
// the button issues one, shows it with how to install it, and the state
// next to it says until when it is valid.
import { generateKeyPairSync } from 'node:crypto';
import { test, expect, a11y } from '../fixtures.mjs';

// hostKey is a fresh Ed25519 public key in authorized_keys form.
function hostKey() {
  const { publicKey } = generateKeyPairSync('ed25519');
  const raw = Buffer.from(publicKey.export({ format: 'jwk' }).x, 'base64url');
  const str = b => { const l = Buffer.alloc(4); l.writeUInt32BE(b.length); return Buffer.concat([l, b]); };
  return 'ssh-ed25519 ' + Buffer.concat([str(Buffer.from('ssh-ed25519')), str(raw)]).toString('base64') + ' root@db1';
}

test('access tab: known_hosts line and host certificates', async ({ page, api }) => {
  const tag = Date.now().toString(36);
  const name = 'e2e-ssh-' + tag;
  const made = await api.send('POST', '/api/v1/access-resources', {
    name, type: 'ssh', target: '192.0.2.21', names: [`ssh-${tag}.corp.example`], protocol: 'tcp', ports: '22', host_key: hostKey(),
  });
  expect(made.status, JSON.stringify(made.body)).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');

  await page.evaluate(() => { location.hash = '#/live/access'; });
  const pane = page.locator('section[data-pane="access"]');
  // The known_hosts line names the resource's name, its virtual address and
  // its target, for the host CA.
  const known = pane.locator('#pam-known-hosts');
  await expect(known).toContainText('@cert-authority ');
  await expect(known).toContainText(`ssh-${tag}.corp.example`);
  await expect(known).toContainText('192.0.2.21');
  await expect(known).toContainText('ssh-ed25519 ');

  // Nothing issued yet; the button issues one.
  const button = pane.getByRole('button', { name: 'Host certificate for ' + name });
  await expect(button).toBeVisible();
  const row = pane.locator('#pam-host-keys > div', { hasText: 'Host certificate for ' + name });
  await expect(row).toContainText('no host certificate issued yet');
  await a11y(page, 'the access tab with host keys');
  await button.click();
  const result = pane.locator('#pam-cert-result');
  await expect(result).toBeVisible();
  await expect(pane.locator('#pam-cert-text')).toContainText('ssh-ed25519-cert-v01@openssh.com ');
  await expect(pane.locator('#pam-cert-hint')).toContainText('HostCertificate');
  // The state next to the button follows: valid for a year.
  await expect(row).toContainText('valid until ' + (new Date().getUTCFullYear() + 1));

  const cur = (await api.send('GET', `/api/v1/access-resources/${made.body.id}`)).body;
  expect((await api.send('DELETE', `/api/v1/access-resources/${cur.id}`, undefined, { 'If-Match': String(cur.version) })).status).toBe(204);
  await api.send('POST', '/api/v1/apply/confirm');
});
