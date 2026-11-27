# Reference

* [Architecture: current state](architecture-current.md) - What existed in the repository before the appliance work started; kept as the reference point it was written as.
* [Phase 1: data model and configuration core](phase-1-config-core.md) - Design note for Phase 1. The status at the end says what later phases still owe.
* [Phase 10: Intra-site HA, hardening and operations](phase-10-ha.md) - A site can now run two nodes as an active/standby pair: the service addresses move with VRRP, and the connections move with them because the standby has the active node's connection table.
* [Phase 11: DHCP, DNS and NTP per interface](phase-11-services.md) - A node now hands out addresses, answers name lookups and serves time to the networks behind it.
* [Phase 12: one source of truth](phase-12-consolidation.md) - Phases 1 to 11 put every new subsystem on the configuration model, but the code from before the model kept working next to it: a firewall manager with its own policy file, a WireGuard provisioner, users in a JSON file, access resources…
* [Phase 13: interfaces for real networks](phase-13-interfaces.md) - The interface stage (Phase 12) configured existing devices.
* [Phase 14: logging, SIEM and monitoring](phase-14-logging.md) - What a security team asks of a firewall before it goes in: every logged packet and every change where their SIEM can see it, an audit trail nobody can quietly rewrite, SNMP for the network monitoring, and flow records in the format…
* [Phase 15: IPsec site-to-site](phase-15-ipsec.md) - Partners, branch offices running other vendors' firewalls and cloud VPN gateways (AWS, Azure, Google) speak IKEv2/IPsec, not WireGuard.
* [Phase 16: directories, single sign-on and users on the LAN](phase-16-identity.md) - Enterprises keep their people in Active Directory or another LDAP directory, sign in through an identity provider, and run RADIUS or TACACS+ for the administrators of network devices.
* [Phase 17: network intelligence, DNS filtering and the IPS](phase-17-intel-ips.md) - Countries and autonomous systems, the ranges of cloud and SaaS services, and lists of hostile addresses and names all come from outside sources, in as many formats as there are vendors.
* [Phase 18: fast path, early drop and scale](phase-18-performance.md) - A firewall that does everything right still has to keep up.
* [Phase 19: fencing, backups of the cluster, a canary of your choice](phase-19-ha-cluster.md) - Three gaps that matter when a site or the whole cluster goes wrong.
* [Phase 2: packet filter and NAT](phase-2-packet-filter.md) - Design note. The status at the end says what was enforced at the end of the phase and what was still owed. Since Phase 12 the firewall manager and the bridge are gone and the model's ruleset is the only one (phase-12-consolidation.md).
* [Phase 20: the IPS on its own, application rules, early drop, the SYN proxy](phase-20-ips-and-early-drop.md) - Follow-ups of phases 17 and 18, and what they left open.
* [Phase 21: the captive portal](phase-21-captive-portal.md) - Guests and devices that do not do 802.1X get onto a network by signing in on a page of the firewall.
* [Phase 3: routing](phase-3-routing.md) - Design note. The status at the end says what is verified and what is not.
* [Phase 4: WireGuard and identity-aware access](phase-4-vpn.md) - Design note. The status at the end says what is verified and what is not.
* [Phase 5: Load balancing, SNI routing and certificates](phase-5-load-balancing.md) - Design: ADR 0001. The model's load-balancer objects now drive two data planes from one definition: a managed proxy (Traefik) for HTTP, TLS and SNI, and the packet filter for plain TCP and UDP at kernel speed.
* [Phase 6: PAM, OIDC, roles and audit](phase-6-identity.md) - Who someone is can be proven in four ways.
* [Phase 7: The cluster core](phase-7-cluster.md) - Decisions: ADR 0002 (hashicorp/raft), ADR 0004 (pairs inside a site, which arrive with Phase 10).
* [Phase 8: The fabric between the sites](phase-8-fabric.md) - The network between the sites is not configured; it is derived.
* [Phase 9: Flow analysis for the new paths](phase-9-flows.md) - The capture pipeline from before is unchanged in what it counts: one entry per interface and connection, bytes and packets per direction (the Phase 0 baseline guards it at every commit).
* [Prompt 17 report: everything works together](prompt-17-report.md) - Step 4 of prompt 17: the journey map before and after, with every journey's tests and status, and what is left.
* [The README before prompt 18](readme-before-prompt-18.md) - The root README as it was before the documentation became a bundle; its feature list, glossary, CLI reference and configuration move into concepts of their own.
* [Topology](topology-before-prompt-12.md) - The topology subsystem builds an in-memory graph of devices and the conversations between them.
* [Web console, third round: concept](webui-concept-3.md) - The principle: every change is applied live, so each thing has one place.
* [Web console, round 4: firewall first, an overview per area, answers that stay](webui-concept-4.md) - Audits: webui-ia.md §8 (navigation, tasks, tree test) and webui-feedback.md (toasts, dialogs, loading, empty states).
* [Web console: tables, live views, dashboard (concept)](webui-concept.md) - Every page and every view state is a route, so back, forward, reload and a pasted link restore it (audit A1, M6):
* [Web console: how it answers](webui-feedback.md) - Audit for round 4 of the web console (2026-11-22): every way the console tells the operator what happened, what is loading, what is empty and what needs a decision.
* [Web console: one place per thing](webui-ia.md) - Audit of the console's structure as of commit f1c12bd, for the third round (structure and behaviour, not colours).
* [Web console: references](webui-references.md) - What the console takes from other design systems and libraries.
