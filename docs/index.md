---
okf_version: "0.2"
---

# Directories

* [adr](adr/) - 19 concepts
* [ai](ai/) - 12 concepts
* [api](api/) - The routes of the API (generated)
* [architecture](architecture/) - Components, boundaries, and the data and control flows between them
* [cli](cli/) - The commands of the CLI and the TUI
* [components](components/) - The Go packages and services
* [decisions](decisions/) - Architecture decisions (ADRs)
* [design](design/) - 79 concepts
* [development](development/) - Contributing, tests, the design system, releases
* [explanations](explanations/) - The networking and security background Testudo builds on
* [faq](faq/) - Questions users ask, one per concept
* [features](features/) - Every area of the console and every wizard: what it does and how to use it
* [glossary](glossary/) - Terms, one per concept
* [how-to](how-to/) - The steps of one task each
* [integration](integration/) - 3 concepts
* [logs](logs/) - The categories of the log store
* [model](model/) - The kinds of the configuration model (generated)
* [operations](operations/) - Install, upgrade, back up, run in HA, monitor, troubleshoot
* [overview](overview/) - What Testudo is, its principles, and who makes it
* [permissions](permissions/) - The permission catalogue (generated)
* [references](references/) - Material the docs rely on: audits, history and mirrors
* [technologies](technologies/) - Every external technology and tool Testudo uses
* [testing](testing/) - 5 concepts
* [tutorials](tutorials/) - Learning paths from zero to a result
* [user](user/) - User guides: working with the console, page by page, with screenshots

# Overview

* [Testudo documentation](README.md) - Where to start in the documentation bundle: the index, the areas it covers and how it is kept current.

# Reference

* [Concept types](okf-types.md) - The OKF type values this bundle uses, what each is for, and whether it is written or generated; the docs check accepts no other.

# Moved

* [Architecture: current state](ARCHITECTURE-current.md) - Moved to references/history/architecture-current.md; this stub stays for one release.
* [Gap analysis: current state vs target appliance](GAP-ANALYSIS.md) - Moved to references/audits/gap-analysis.md; this stub stays for one release.
* [Third-party software](THIRD_PARTY.md) - Moved to technologies/third-party-licences.md; this stub stays for one release.
* [Alerts](alerts.md) - Moved to features/logs-monitoring/alerts.md; this stub stays for one release.
* [Architecture](architecture.md) - Moved to architecture/overview.md; this stub stays for one release.
* [Firewall](firewall.md) - Moved to architecture/firewall.md; this stub stays for one release.
* [Identity, roles and audit](identity.md) - Moved to architecture/identity-and-permissions.md; this stub stays for one release.
* [Threat intel: import, export and credentials](intel-import-export.md) - Moved to features/policy/threat-intel-import-export.md; this stub stays for one release.
* [Operating Testudo](operations.md) - Moved to operations/operating-testudo.md; this stub stays for one release.
* [Privileged access (PAM)](pam.md) - Moved to architecture/privileged-access.md; this stub stays for one release.
* [Phase 1: data model and configuration core](phase-1-config-core.md) - Moved to references/history/phase-1-config-core.md; this stub stays for one release.
* [Phase 10: Intra-site HA, hardening and operations](phase-10-ha.md) - Moved to references/history/phase-10-ha.md; this stub stays for one release.
* [Phase 11: DHCP, DNS and NTP per interface](phase-11-services.md) - Moved to references/history/phase-11-services.md; this stub stays for one release.
* [Phase 12: one source of truth](phase-12-consolidation.md) - Moved to references/history/phase-12-consolidation.md; this stub stays for one release.
* [Phase 13: interfaces for real networks](phase-13-interfaces.md) - Moved to references/history/phase-13-interfaces.md; this stub stays for one release.
* [Phase 14: logging, SIEM and monitoring](phase-14-logging.md) - Moved to references/history/phase-14-logging.md; this stub stays for one release.
* [Phase 15: IPsec site-to-site](phase-15-ipsec.md) - Moved to references/history/phase-15-ipsec.md; this stub stays for one release.
* [Phase 16: directories, single sign-on and users on the LAN](phase-16-identity.md) - Moved to references/history/phase-16-identity.md; this stub stays for one release.
* [Phase 17: network intelligence, DNS filtering and the IPS](phase-17-intel-ips.md) - Moved to references/history/phase-17-intel-ips.md; this stub stays for one release.
* [Phase 18: fast path, early drop and scale](phase-18-performance.md) - Moved to references/history/phase-18-performance.md; this stub stays for one release.
* [Phase 19: fencing, backups of the cluster, a canary of your choice](phase-19-ha-cluster.md) - Moved to references/history/phase-19-ha-cluster.md; this stub stays for one release.
* [Phase 2: packet filter and NAT](phase-2-packet-filter.md) - Moved to references/history/phase-2-packet-filter.md; this stub stays for one release.
* [Phase 20: the IPS on its own, application rules, early drop, the SYN proxy](phase-20-ips-and-early-drop.md) - Moved to references/history/phase-20-ips-and-early-drop.md; this stub stays for one release.
* [Phase 21: the captive portal](phase-21-captive-portal.md) - Moved to references/history/phase-21-captive-portal.md; this stub stays for one release.
* [Phase 3: routing](phase-3-routing.md) - Moved to references/history/phase-3-routing.md; this stub stays for one release.
* [Phase 4: WireGuard and identity-aware access](phase-4-vpn.md) - Moved to references/history/phase-4-vpn.md; this stub stays for one release.
* [Phase 5: Load balancing, SNI routing and certificates](phase-5-load-balancing.md) - Moved to references/history/phase-5-load-balancing.md; this stub stays for one release.
* [Phase 6: PAM, OIDC, roles and audit](phase-6-identity.md) - Moved to references/history/phase-6-identity.md; this stub stays for one release.
* [Phase 7: The cluster core](phase-7-cluster.md) - Moved to references/history/phase-7-cluster.md; this stub stays for one release.
* [Phase 8: The fabric between the sites](phase-8-fabric.md) - Moved to references/history/phase-8-fabric.md; this stub stays for one release.
* [Phase 9: Flow analysis for the new paths](phase-9-flows.md) - Moved to references/history/phase-9-flows.md; this stub stays for one release.
* [Replay](replay.md) - Moved to features/logs-monitoring/replay.md; this stub stays for one release.
* [Storage Layers](storage.md) - Moved to architecture/storage-and-retention.md; this stub stays for one release.
* [Topology](topology.md) - Moved to references/history/topology-before-prompt-12.md; this stub stays for one release.
* [Web console audit](webui-audit.md) - Moved to references/audits/webui-audit.md; this stub stays for one release.
* [Web console, third round: concept](webui-concept-3.md) - Moved to references/history/webui-concept-3.md; this stub stays for one release.
* [Web console, round 4: firewall first, an overview per area, answers that stay](webui-concept-4.md) - Moved to references/history/webui-concept-4.md; this stub stays for one release.
* [Web console: tables, live views, dashboard (concept)](webui-concept.md) - Moved to references/history/webui-concept.md; this stub stays for one release.
* [Web console: how it answers](webui-feedback.md) - Moved to references/history/webui-feedback.md; this stub stays for one release.
* [Web console: one place per thing](webui-ia.md) - Moved to references/history/webui-ia.md; this stub stays for one release.
* [Web console: references](webui-references.md) - Moved to references/history/webui-references.md; this stub stays for one release.
* [The web console](webui.md) - Moved to features/console.md; this stub stays for one release.
* [WireGuard](wireguard.md) - Moved to architecture/wireguard.md; this stub stays for one release.
