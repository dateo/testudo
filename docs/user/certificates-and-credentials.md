---
type: How-to
title: "Certificates and credentials"
description: "System › Certificates & credentials in the console: TLS certificates from the local authority, Let's Encrypt or an import, write-only credentials for every secret an integration needs, and the certificate authorities network access and the load balancer trust."
status: draft
tags: [user-guide, certificates, credentials, pki, secrets]
sources:
  - id: cert
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/entities.go"
    title: "The certificate kind"
  - id: cred
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/credentials.go"
    title: "The credential kind"
  - id: ca
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/nac.go"
    title: "The certificate authority kind"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The certificate and credential forms"
  - id: overview
    resource: "https://github.com/dateo/testudo/blob/main/internal/overview/defs/certs.json"
    title: "The Certificates & credentials overview"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Certificates and credentials

Every secret Testudo uses is kept in one place and referred to by name.
A **certificate** is a TLS certificate whose private key stays in the
node's secret store. A **credential** is a password, token or key that
an integration uses: an SNMP key, a mail password, a Sentry DSN, an API
token. An **authority** is a certificate authority whose certificates
Testudo trusts. Objects that need a secret pick it by name; the value
itself never enters the configuration model, the logs or the audit
log.[^cred] In the console this is **System › Certificates &
credentials**.

## The page

| Tab | What it is for |
| --- | --- |
| Overview | What expires or fails soon |
| Certificates | TLS certificates: issued by the local authority, by Let's Encrypt, or imported |
| Credentials | Write-only secrets, by name |
| Authorities | Certificate authorities: Testudo's own, or an existing PKI's |

**Overview** counts **Certificates**, those **Expiring 30 d**,
**Credentials** and those **Failing**, and shows an **Expiry calendar**
and the **Failed renewals and credentials**.[^overview]

![Certificates: Brightwater's portal-corp-example, issued by the local authority for portal.corp.example and tracking.corp.example](images/certificates.png)

## Issue a certificate from the local authority

For internal names, such as a captive portal or a service behind the
load balancer, the appliance's own authority is the quickest way:

1. **Certificates › Create certificate**.
2. **Name**: `portal-corp-example`.
3. **Domains**: `portal.corp.example`, `tracking.corp.example`. A
   wildcard covers one label (`*.corp.example`).
4. Click **Issue from the local authority**. The form says how long the
   certificate is valid; **Source** becomes *Local authority*.[^page]
5. Click **Apply**.

Clients trust it only if they trust the local authority. On an existing
certificate the button reads **Issue again from the local authority**.

## Get a certificate from Let's Encrypt

1. **Create certificate**, with **Source** *Let's Encrypt* and the
   **Domains**.
2. **Let's Encrypt challenge**:[^cert]
   - *HTTP-01 (port 80)* or *TLS-ALPN-01 (port 443)*: Let's Encrypt must
     reach this firewall on that port under each name.
   - *DNS-01 (wildcards)*: the proof is a DNS record. Pick a dynamic DNS
     entry in **DNS from** (Cloudflare, deSEC, RFC 2136 or DuckDNS) so its
     provider and credential set the record. This works for wildcards and
     for lines with port 80 closed.
3. **Let's Encrypt account email**: the address Let's Encrypt writes to
   about expiry and problems.
4. To try a setup out, tick **Use the Let's Encrypt staging environment**:
   no rate limits, but browsers do not trust the result.
5. To use another ACME server, such as a company's step-ca, fill in
   **ACME directory** and, if needed, **ACME server's authority (PEM)**.
6. Apply.

The load balancer's proxy orders and renews these certificates itself.
If one is missing, Testudo restarts the proxy after 5 minutes, then
waits longer each time, up to an hour, so it does not run into Let's
Encrypt's limits.

## Import a certificate

1. **Create certificate**, then paste the certificate and its
   intermediates into **Certificate chain (PEM)**.
2. Open **Import a certificate with its private key**, paste the private
   key and click **Check and store the key**. The key is checked against
   the certificate, stored on the node and not shown again.[^page]
3. Apply.

## Where certificates are used

A certificate is picked by name in a load balancer router that
terminates TLS, a zero-trust resource, the network access server
certificate, a SAML provider's signing certificate, and a credential of
type `mtls`.[^cert] The **Used by** column counts them; *unused* means
nothing picks it yet.

## Create a credential

1. **Credentials › Create credential**.
2. **Name**: `snmp-auth`.
3. **Type**, which says how the value is presented:[^cred]

   | Type | Value asked for | Other fields |
   | --- | --- | --- |
   | `password` | Password | |
   | `psk` | Pre-shared key | |
   | `bearer` | Token | |
   | `header` | Key | **Header**, such as `X-API-Key` |
   | `query` | Key | **Query parameter** |
   | `basic` | Password | **User name** |
   | `oauth2_client` | Client secret | **Token URL**, **Client ID**, **Scopes** |
   | `mtls` | none | **Client certificate** |

4. Enter the value. It is *stored on the node, never shown again*.
5. Optional: **Expires**, the last day it works. Testudo warns two weeks
   ahead.
6. Apply.

The list's **State** column says whether a value is set, when and by
whom, when it expires, when this node last used it, and whether its
last test failed.

![Credentials: snmp-auth and snmp-priv, two passwords set on 12/4/2026 by testudo, each used by one object](images/credentials.png)

## Replace or test a credential

Open the credential. Its **Value** card has:

- **Replace the value**: the old value stops working here at once.
- **Test**: each object that uses the credential tries it the way it
  uses it, and the card lists which work.

Nobody can read a value back, in the console or through the API. If you lose a password, set a new one on both ends.

## Add a certificate authority

**Authorities › Create certificate authority** names an authority whose
certificates Testudo trusts:[^ca]

- **Source** *testudo*: one of the appliance's own authorities.
  **Authority** `nac` issues client certificates for network access.
- **Source** *external*: an existing PKI such as AD CS. Paste the
  issuing authority and those above it into **Certificates (PEM)**.
- **Revocation**: **CRL addresses** (empty takes those in the
  certificates), **OCSP responder**, **Ask OCSP** and **Fetch the CRL
  every** (empty is 1h).
- **Enrolment**: an **EST service** and its **EST account** credential.

Authorities are picked by network access (trusted for client
certificates) and by the load balancer and zero-trust resources (the
backend authority). The SSH certificate authority for privileged access
is not here: it is shown under **Policy › Zero-trust access › Grants**
([Privileged access](privileged-access.md)).

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| A credential shows *no value* | It was made without a value | Open it and **Replace the value** |
| A credential shows *test failed for …* | The value is wrong or expired on the other end | Fix the value; **Test** again |
| A Let's Encrypt certificate never arrives | The challenge port is closed, a name does not point here, or the DNS-01 credential is wrong | Check the challenge; see [load balancing](load-balancing.md) |
| Browsers warn about a local-authority certificate | Clients do not trust the local authority | Distribute the authority's certificate, or use Let's Encrypt for public names |
| **Check and store the key** refuses the key | The key does not belong to the certificate | Paste the matching key |

## Related

- [Where are private keys and passwords stored?](../faq/where-are-private-keys-and-passwords-stored.md)
- [Renew SSH host certificates](../how-to/renew-ssh-host-certificates.md)
- [Network access control](network-access-control.md)
- [Settings and integrations](settings-and-integrations.md): the
  integrations that use credentials.
- Feature reference: [Certificates & credentials](../features/system/certificates.md)

# Citations

- `cert`: [The certificate kind](https://github.com/dateo/testudo/blob/main/internal/model/entities.go)
- `cred`: [The credential kind](https://github.com/dateo/testudo/blob/main/internal/model/credentials.go)
- `ca`: [The certificate authority kind](https://github.com/dateo/testudo/blob/main/internal/model/nac.go)
- `page`: [The certificate and credential forms](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)
- `overview`: [The Certificates & credentials overview](https://github.com/dateo/testudo/blob/main/internal/overview/defs/certs.json)

[^cert]: The certificate kind
[^cred]: The credential kind
[^ca]: The certificate authority kind
[^page]: The certificate and credential forms
[^overview]: The Certificates & credentials overview
