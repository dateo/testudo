# Documentation log

## 2026-12-04
* **Update**: [Testudo documentation](README.md)
* **Update**: [The managed daemons](architecture/daemons.md)
* **Update**: [The live channel](architecture/live-channel.md)
* **Update**: [Architecture overview](architecture/overview.md)
* **Update**: [Write and keep the documentation current](development/documentation.md)
* **Update**: [802.1X, EAP and MAC authentication](explanations/8021x-and-eap.md)
* **Update**: [DHCP, router advertisements and SLAAC](explanations/dhcp-and-slaac.md)
* **Update**: [DNS](explanations/dns.md)
* **Update**: [A change to DHCP or DNS is refused with a check error. Why?](faq/a-change-to-dhcp-or-dns-is-refused-with-a-check-error-why.md)
* **Update**: [How do I scrape Testudo with Prometheus?](faq/how-do-i-scrape-testudo-with-prometheus.md)
* **Update**: [What happens to traffic when the cluster loses its majority?](faq/what-happens-to-traffic-when-the-cluster-loses-its-majority.md)
* **Update**: [Where are private keys and passwords stored?](faq/where-are-private-keys-and-passwords-stored.md)
* **Update**: [Where are the logs of the managed daemons?](faq/where-are-the-logs-of-the-managed-daemons.md)
* **Update**: [Why did my change undo itself after a minute?](faq/why-did-my-change-undo-itself-after-a-minute.md)
* **Update**: [Why is PEAP off for network access?](faq/why-is-peap-off-for-network-access.md)
* **Update**: [DHCP](features/network/dhcp.md)
* **Update**: [DNS](features/network/dns.md)
* **Update**: [Dynamic DNS](features/network/dynamic-dns.md)
* **Update**: [Interfaces](features/network/interfaces.md)
* **Update**: [Load balancing](features/network/load-balancing.md)
* **Update**: [NTP](features/network/ntp.md)
* **Update**: [Routing](features/network/routing.md)
* **Update**: [VPN](features/network/vpn.md)
* **Update**: [Dynamic lists](features/objects/dynamic-lists.md)
* **Update**: [Services & groups](features/objects/services.md)
* **Update**: [Guest access](features/policy/guest-access.md)
* **Update**: [NAT & port forwarding](features/policy/nat.md)
* **Update**: [Threat prevention](features/policy/threat-prevention.md)
* **Update**: [Certificates & credentials](features/system/certificates.md)
* **Update**: [Changes](features/system/changes.md)
* **Update**: [Cluster & HA](features/system/cluster-and-ha.md)
* **Update**: [Settings](features/system/settings.md)
* **Update**: [Wizard: Internet access for a zone](features/wizards/internet-access-for-a-zone.md)
* **Update**: [Wizard: Load balancing](features/wizards/load-balancing.md)
* **Update**: [Wizard: New network segment](features/wizards/new-network-segment.md)
* **Update**: [Wizard: Port forward](features/wizards/port-forward.md)
* **Update**: [Wizard: Publish from a home line](features/wizards/publish-from-a-home-line.md)
* **Update**: [Wizard: Publish a web service](features/wizards/publish-web-service.md)
* **Update**: [Wizard: Remote access VPN](features/wizards/remote-access-vpn.md)
* **Update**: [Wizard: Set up network access](features/wizards/set-up-network-access.md)
* **Update**: [Wizard: Site-to-site VPN](features/wizards/site-to-site-vpn.md)
* **Update**: [Wizard: Threat protection](features/wizards/threat-protection.md)
* **Update**: [Connect a site with IPsec](how-to/connect-a-site-with-ipsec.md)
* **Update**: [Enable network access control in Monitor mode](how-to/enable-nac-in-monitor-mode.md)
* **Update**: [Give a zone internet access](how-to/give-a-zone-internet-access.md)
* **Update**: [Load-balance a service](how-to/load-balance-a-service.md)
* **Update**: [Publish a server](how-to/publish-a-server.md)
* **Update**: [Publish a web service over HTTPS](how-to/publish-a-web-service.md)
* **Update**: [Publish services from a home line](how-to/publish-services-from-a-home-line.md)
* **Update**: [Set up a remote access VPN](how-to/remote-access-vpn.md)
* **Update**: [Serve DHCP, DNS and NTP](how-to/serve-dhcp-dns-ntp.md)
* **Update**: [Turn on threat protection](how-to/turn-on-threat-protection.md)
* **Update**: [First steps after installing](operations/first-steps.md)
* **Update**: [Install Testudo](operations/install.md)
* **Update**: [Monitor Testudo](operations/monitoring.md)
* **Update**: [Locked out by a change](operations/runbooks/locked-out.md)
* **Update**: [A service's configuration check is refused](operations/runbooks/service-check-refused.md)
* **Update**: [A site cut off from the cluster](operations/runbooks/site-cut-off.md)
* **Update**: [Upgrade Testudo](operations/upgrades.md)
* **Update**: [chrony](technologies/daemons/chrony.md)
* **Update**: [radvd](technologies/daemons/radvd.md)
* **Update**: [SNMP: Net-SNMP and gosnmp](technologies/daemons/snmp.md)
* **Update**: [Unbound](technologies/daemons/unbound.md)
* **Update**: [uuid](technologies/go/uuid.md)
* **Update**: [validator](technologies/go/validator.md)
* **Update**: [YAML (gopkg.in/yaml.v3)](technologies/go/yaml.md)
* **Update**: [Archify](technologies/tools/archify.md)
* **Update**: [Debian packaging](technologies/tools/debian-packaging.md)
* **Update**: [Network access with 802.1X](tutorials/network-access-with-8021x.md)

## 2026-12-03
* **Update**: the dated records that call Testudo MPL-2.0 note that it is Apache-2.0 since 2026-12-03: [ADR 0002](decisions/0002-raft-library.md), the AI research ([inventory](ai/research/inventory.md), [ml](ai/research/ml.md), [molekai](ai/research/molekai.md), [reuse](ai/research/reuse.md), [security-engine](ai/research/security-engine.md)) and [the network devices audit](references/audits/network-devices-audit.md). `make docs-deps` runs `go mod download` first, so `docs-check` finds the module licences on a fresh module cache.
* **Update**: every concept carries `tags`, `status` and `timestamp`, deprecated stubs carry `generated`, concepts with `sources` end with a `# Citations` section, and twelve descriptions are one sentence now; `docgen` writes all of these into the generated concepts and `docgen check` fails without them ([conventions](okf-types.md), [workflow](development/documentation.md)).
* **Update**: Testudo is relicensed under Apache-2.0; releases up to v1.0.0 stay under MPL-2.0. The branding terms moved from NOTICE to TRADEMARKS.md, NOTICE now carries the copyright and third-party attributions; [the licence FAQ](faq/under-which-licence-is-testudo-and-may-i-fork-it.md), [third-party software](technologies/third-party-licences.md) and [what the name means](overview/the-name.md) follow.

## 2026-11-27
* **Creation**: [what the name means](overview/the-name.md), the story of the old README (the tortoise genus, the Roman formation, the mascot) kept as a concept, with a short section in the root README.
* **Update**: [the web console](features/console.md) split into concepts of one subject each: [where each object lives](features/console-navigation.md), [the rule table and the wizards](features/console-rules-and-wizards.md), [empty states](development/design-system/empty-states.md) (the catalogue `empty.test.cjs` checks) and [what is built, laws, words and tests](development/console-status.md).
* **Creation**: the remaining checks (step 2.11): a [Component](components/index.md) concept per Go package, generated from its doc comment and imports; freshness (`docgen stale`, `make docs-stale`, `stale_after`); `docgen review` in `docs-check` lists stale and long concepts and fails on a move without a stub (48 missing stubs of the design system added); [product principles](overview/principles.md) and [how the documentation is kept](development/documentation.md). Code comments and doc tags now name the documents' new paths.
* **Creation**: the evaluation set (step 2.10): [doc-eval.yaml](development/doc-eval.yaml) with 184 questions, each with its answer and the concepts that hold it, one or more for every technology; `docs-check` runs a BM25 retriever over the bundle and fails under 90 % top-5 recall (94.6 % now). The misses it showed led to better descriptions of the storage, identity and NAC concepts, among others.
* **Creation**: FAQ and glossary (step 2.9): 34 [questions](faq/index.md) seeded from the prompts and reviews, each with `question:`, a short answer, the answer with its source and where to read more; 100 [glossary terms](glossary/index.md) from the console's vocabulary and the networking glossary of the old README, each with what the console calls it. `docs-check` fails on an FAQ without its question.
* **Creation**: explanations and tutorials (step 2.8): eleven [explanations](explanations/index.md) of the networking and security background (zones, connection tracking, NAT, VRRP, consensus, 802.1X, routing, DNS, DHCP, IPS, VPNs, flows) and five tutorials as [learning paths](tutorials/learning-paths.md), each with prerequisites, the concepts it builds on and questions to check yourself.
* **Creation**: how-tos and runbooks (step 2.7): the operating guide split into one concept per task in [operations](operations/index.md) and [runbooks](operations/runbooks/index.md), with the navigation of today's console; [how-tos](how-to/index.md) for publishing a server or a web service, load balancing, internet access for a zone, remote access and site-to-site VPN, threat protection, NAC in Monitor mode, just-in-time access, interfaces and DHCP, DNS and NTP. [Operating Testudo](operations/operating-testudo.md) is now their overview; the package ships both directories.
* **Creation**: the technologies (step 2.6): one concept per technology, in [daemons](technologies/daemons/index.md), [Go modules](technologies/go/index.md), [front-end libraries](technologies/frontend/index.md) and [tools](technologies/tools/index.md), each with why Testudo uses it, how, how to debug it and its upstream; `make docs` writes the version, licence and where it is declared from the repository, and `docs-check` fails when a dependency has no concept.
* **Creation**: the features (step 2.5): one concept per entry of the console's navigation, per wizard and for the [terminal UI](features/tui.md), each with what it does, why, how to use it, where it is, its model kinds and permissions; `docs-check` fails when an entry or wizard has none. The topology document of before prompt 12 moved to [history](references/history/topology-before-prompt-12.md).
* **Creation**: the architecture (step 2.4): [overview](architecture/overview.md), [configuration pipeline](architecture/config-pipeline.md), [processes and privilege separation](architecture/process-model.md), [cluster and HA](architecture/cluster-and-ha.md), [live channel](architecture/live-channel.md), [observability](architecture/observability.md), [discovery and inventory](architecture/discovery-and-inventory.md), [network access control](architecture/nac.md), [the managed daemons](architecture/daemons.md) and [the security model](architecture/security-model.md), each with a diagram and its text equivalent; the runtime as an Archify diagram, validated and rendered by `make docs-check`.
* **Update**: the root README answers why, what, who, how and where in about a thousand words, with one diagram; its former content is kept as [history](references/history/readme-before-prompt-18.md) until its parts move into concepts. `llms.txt` maps the bundle for tools (step 2.3).
* **Creation**: the generated concepts (step 2.2): one per [model kind](model/index.md), [permission resource](permissions/index.md), [API path](api/index.md) (the configuration API from openapi.json, the console's routes from its route table), [log category](logs/index.md) and [CLI command](cli/index.md); `make docs-check` fails when one no longer matches the code.
* **Initialization**: docs/ became an OKF v0.2 bundle (prompt 18, step 2.1): every document has frontmatter with a type from [okf-types.md](okf-types.md), the layout of [the audit](development/documentation-audit.md) (architecture, features, decisions, references, development, operations, technologies), an index.md in every directory, and a deprecated stub at the old path of each moved document.
