# Directories

* [a2ui](a2ui/) - 1 concepts
* [assistant](assistant/) - 4 concepts
* [docgen](docgen/) - 1 concepts
* [integrations](integrations/) - 3 concepts
* [model](model/) - 3 concepts
* [radrender](radrender/) - 1 concepts
* [services](services/) - 1 concepts
* [testnet](testnet/) - 2 concepts
* [testutil](testutil/) - 4 concepts
* [web](web/) - 2 concepts

# Component

* [internal/a2ui](a2ui.md) - Package a2ui is the agent side of A2UI v1.0 (https://a2ui.org, the schemas in spec/) for Testudo's assistant (docs/decisions/0034-ai-assistant.md, AI4 and AI5): the messages that build a surface in the browser, the dateo catalog of components the assistant may compose, and the validation every message passes before it is sent.
* [internal/aliasfeed](aliasfeed.md) - Package aliasfeed keeps the content of aliases that are filled at run time: URL tables (a list of addresses and networks fetched over HTTP) and GeoIP aliases (the networks of a set of countries, from a MaxMind database).
* [internal/analyzers](analyzers.md) - Package analyzers consumes events and emits AnomalyEvents on the bus.
* [internal/anomaly](anomaly.md) - Package anomaly finds and keeps the anomalies the overviews show (ADR O2, docs/decisions/0021-overview-dashboards.md).
* [internal/assistant](assistant.md) - Package assistant is Testudo's assistant (docs/decisions/0034-ai-assistant.md): it answers from the documentation and, in later slices, finds pages, troubleshoots with read-only tools and drafts changes for a person to review.
* [internal/auth](auth.md) - Package auth stores Web UI users in a JSON file at ~/.testudo/users.json: bcrypt password hashes, a role, and an optional TOTP secret.
* [internal/authz](authz.md) - Package authz decides what a principal may do (docs/decisions/0031-annotations-and-permissions.md, P1 to P5 and Z1): one function, Decide, for every route, change, operational action and AI tool call.
* [internal/backup](backup.md) - Package backup writes and restores an encrypted copy of what a node needs to come back after it is lost: the configuration model with its history, the secrets the model refers to (tunnel keys, certificate keys, the cluster's key and authority), the console's users, settings, the SSH user CA, TLS material and the ACME account.
* [internal/bindings](bindings.md) - Package bindings keeps who had an address when (§6.2 of docs/development/testing/journeys.md, ADR I6): the address ↔ device, host, user and MAC history that observations are resolved against, so traffic of an address that moved is still attributed to whoever had it at the time, never to whoever has it now.
* [internal/capture](capture.md) - Package capture provides pure-Go packet capture via AF_PACKET (Linux).
* [internal/cluster](cluster.md) - Package cluster replicates the control plane between nodes with Raft: the configuration model, change sets, the state of a rollout, secrets (sealed), and who the members are.
* [internal/collectors](collectors.md) - Package collectors gathers telemetry from the network stack and publishes it as events on the bus.
* [internal/confapi](confapi.md) - Package confapi is the HTTP API over the configuration model: the paths described by the generated OpenAPI document plus change sets, plan, apply, history and a live event stream.
* [internal/confapply](confapply.md) - Package confapply turns a change to the configuration model into a change of the running system, and takes it back unless the operator confirms.
* [internal/config](config.md) - Package config holds runtime configuration for Testudo.
* [internal/confimport](confimport.md) - Package confimport translates the state Testudo kept before the configuration model existed (firewall.json, live WireGuard devices) into model objects.
* [internal/confstore](confstore.md) - Package confstore is the versioned store behind the configuration model.
* [internal/counters](counters.md) - Package counters turns cumulative counters into deltas (ADR flow counters C4).
* [internal/ddns](ddns.md) - Package ddns keeps host names at a DNS provider pointed at the address a site has now (docs/decisions/0035-dynamic-dns.md).
* [internal/diagnose](diagnose.md) - Package diagnose answers "why can't A reach B": it follows one connection through the node as the kernel and the model see it, step by step, each with its evidence and where to look further (docs/references/history/webui-concept-3.md §9).
* [internal/dirauth](dirauth.md) - Package dirauth proves a user name and password against a directory: an LDAP server or Active Directory, or a RADIUS server.
* [internal/discovery](discovery.md) - Package discovery enumerates and tracks devices on local and routed networks.
* [internal/dnstap](dnstap.md) - Package dnstap reads what the resolver answered whom (§6.1 of docs/development/testing/journeys.md, ADR I6): Unbound writes dnstap to a Unix socket, this reads its client responses, and a flow to an address is joined with the name its client asked for just before ("the client resolved graph.microsoft.com"), not only the address.
* [internal/docgen](docgen.md) - Package docgen keeps docs/ a valid Open Knowledge Format bundle (prompt 18, docs/development/documentation-audit.md): it writes the index.md of every directory and the root log.md, and checks every concept: its frontmatter, its type against docs/okf-types.md, its description and its links.
* [internal/doctor](doctor.md) - Package doctor implements `testudo doctor`: a layered, first-failing-layer connectivity diagnosis built by composing Testudo's existing probe and netlink primitives (internal/probes, internal/netops).
* [internal/engine](engine.md) - Package engine wires collectors, analyzers, storage, correlation, and the metric/flow aggregators behind a single Start/Stop lifecycle.
* [internal/events](events.md) - Package events defines the event bus that decouples collectors, analyzers, storage, and the TUI.
* [internal/extdata](extdata.md) - Package extdata makes the node's external data readable (ADR 0032): one catalogue of every data object, whatever store holds its data (threat lists and reference sources in the intel store, URL-table aliases in the alias feed, IPS rule sources in the IPS rule store), each addressed by a key and described by the same entry.
* [internal/fence](fence.md) - Package fence powers off (or resets) a node through its management controller or its power: STONITH, "shoot the other node in the head", so that a node that takes over an HA pair's addresses knows the partner it lost contact with is really down and cannot hold them too.
* [internal/firewall](firewall.md) - Package firewall reads the policy file of the firewall manager Testudo had before the configuration model (firewall.json).
* [internal/flowattr](flowattr.md) - Package flowattr places flows in the appliance's own terms: which site, zone and VRF they were seen in, which tunnel and peer (and so which person) they belong to, what address translation did to them, and what the load balancer did with them.
* [internal/flowcorr](flowcorr.md) - Package flowcorr joins what several sites saw of the same connections.
* [internal/flows](flows.md) - Package flows aggregates packet-level updates into bidirectional 5-tuple summaries.
* [internal/frrender](frrender.md) - Package frrender turns the configuration model into the routing setup of one node: an FRRouting configuration (static routes, OSPF, BGP, BFD), the kernel VRF devices, and the policy-routing rules that send marked traffic through a chosen gateway.
* [internal/frrstage](frrstage.md) - Package frrstage applies the routing setup that internal/frrender produces: the routing daemon's configuration through FRR's own reload tool, and VRF devices and policy rules in the kernel.
* [internal/fwrender](fwrender.md) - Package fwrender turns the configuration model into one nftables ruleset for one node: zones as interface sets, aliases as address and port sets, ordered filter rules, the lock-out baseline, and NAT.
* [internal/fwstage](fwstage.md) - Package fwstage applies the nftables ruleset that internal/fwrender produces from the model: the policy and baseline, the rules, NAT, kernel load balancing, access grants.
* [internal/guacproto](guacproto.md) - Package guacproto speaks the Guacamole protocol to guacd: instructions as guacd writes them, and the select/connect handshake the console's tunnel makes before it copies a session's instructions both ways (docs/decisions/0046-managed-guacd.md).
* [internal/guacsession](guacsession.md) - Package guacsession keeps the console's open remote sessions on this node (docs/decisions/0046-managed-guacd.md): who has which grant's session open, the caps on them, and closing a grant's sessions when it ends.
* [internal/guacstage](guacstage.md) - Package guacstage runs guacd for the node's managed remote gateway (docs/decisions/0046-managed-guacd.md): on loopback only, through the privileged side as testudo-guacd, started while the model has an enabled managed gateway for the node and stopped when it has none.
* [internal/gwmon](gwmon.md) - Package gwmon watches gateways.
* [internal/harender](harender.md) - Package harender turns an HA pair of the model into what the two nodes run: keepalived (VRRP: which node holds the virtual addresses) and conntrackd (the connection table, kept in step over the sync link), and the two scripts that hand the connection table over when a node becomes active or steps back.
* [internal/hastage](hastage.md) - Package hastage applies an HA pair on a node: it writes the files that internal/harender produces and keeps keepalived and conntrackd running through the privileged side.
* [internal/health](health.md) - Package health tracks the runtime state of each Testudo subsystem so the TUI, Web UI, and Network Quality grade can show a first-class "which subsystems soft-failed" surface instead of letting collectors no-op silently.
* [internal/icmpecho](icmpecho.md) - Package icmpecho sends one ICMP echo request and waits for its reply.
* [internal/identity](identity.md) - Package identity turns a successful login into what the caller may do.
* [internal/ifstage](ifstage.md) - Package ifstage configures the network devices the model's interfaces name: their addresses, a DHCP client, the MTU and the link state.
* [internal/incidents](incidents.md) - Package incidents listens for CRITICAL anomalies and bundles a JSON snapshot of the surrounding flow / metric context onto disk.
* [internal/infra](infra.md) - Package infra maps the network infrastructure from what its switches and firewalls report over SNMP (ADR 0018): their identity, their ports with state and VLAN configuration, their LLDP and CDP neighbours, the MACs they learned and their ARP tables.
* [internal/integration](integration.md) - Package integration (internal/integration).
* [internal/intel](intel.md) - Package intel keeps network intelligence on the node: where addresses are (country), who runs them (autonomous system), which service they belong to (cloud and SaaS ranges), and which are known to be hostile (threat lists of addresses, domains and URLs).
* [internal/invsnap](invsnap.md) - Package invsnap keeps hourly snapshots of the inventory-like state the overviews compare over time (ADR O4, docs/development/design-system/dashboards/ adr-overviews.md): devices, neighbours, tunnels, intel feeds, certificates, listening services, destination countries and networks.
* [internal/ipfix](ipfix.md) - Package ipfix exports Testudo flow data over the IETF IPFIX protocol (RFC 7011).
* [internal/ips](ips.md) - Package ips runs Suricata as the appliance's intrusion prevention: its configuration, the rule sources kept on the node, the datasets made from the intelligence records, the control socket, and the events it writes.
* [internal/ipsecstage](ipsecstage.md) - Package ipsecstage applies the model's IPsec tunnels: strongSwan's charon runs as a managed daemon, and the tunnels are loaded into it over its control socket (vici) by the privileged side.
* [internal/ipsstage](ipsstage.md) - Package ipsstage applies the model's IPS policy: Suricata runs with a configuration rendered from it, the rule sources' rules as the policy changes them, and datasets of the threat domains the intelligence records list.
* [internal/jobs](jobs.md) - Package jobs runs the node's long tasks (scans, imports, feed refreshes, applies) so they outlive the request that started them, show progress and can be cancelled (ADR 0012).
* [internal/lanid](lanid.md) - Package lanid knows which user is behind an address of the LAN: the switches and access points that authenticate users with 802.1X, and VPN concentrators, report sessions over RADIUS accounting; WireGuard peers name their user in the model.
* [internal/lbhealth](lbhealth.md) - Package lbhealth checks the backends of services that are balanced in the packet filter.
* [internal/lbrender](lbrender.md) - Package lbrender turns the configuration model's load-balancing objects into the configuration of the managed proxy (Traefik): the static part with one entry point per listener, the dynamic part with routers, services and middlewares, and the certificate files.
* [internal/lbstage](lbstage.md) - Package lbstage applies the proxy configuration that internal/lbrender produces: it writes the proxy's files, keeps the proxy process running through the privileged side, and asks the proxy's own API whether it accepted what it was given.
* [internal/localauth](localauth.md) - Package localauth checks the passwords and one-time codes of the model's local users.
* [internal/logexport](logexport.md) - Package logexport sends Testudo's records to a log collector or SIEM: syslog (RFC 5424) or CEF over UDP, TCP or TLS, or JSON lines.
* [internal/logstore](logstore.md) - Package logstore keeps the node's log records (ADR 0011): one SQLite file per category and day under its directory, so retention is a file delete, each index stays small and log writes stay away from the main database.
* [internal/mailer](mailer.md) - Package mailer opens a session with a mail server for the few mails the console sends itself, such as a guest portal's registration codes.
* [internal/mdm](mdm.md) - Package mdm reads device records from an MDM (docs/decisions/0044-mdm-posture.md): Microsoft Intune through Microsoft Graph, and Jamf Pro.
* [internal/mesh](mesh.md) - Package mesh derives the network between the sites from the model: which tunnels a node has, their addresses, ports and keys, and the BGP sessions that run over them.
* [internal/metrics](metrics.md) - Package metrics maintains rolling per-target counters consumed by the TUI and persisted by the storage engine.
* [internal/model](model.md) - Package model is the single source of truth for everything the appliance can be configured to do.
* [internal/nac](nac.md) - Package nac is Testudo's network access control (docs/development/design-system/nac/ adr-nac.md): what one node's FreeRADIUS is configured with, and how a request is decided.
* [internal/namewatch](namewatch.md) - Package namewatch keeps DNS names resolved (ADR 0035, DD5): each name is asked again when its answer's TTL runs out, within bounds; a name that stops resolving keeps its last addresses for a while, then has none.
* [internal/netcheck](netcheck.md) - Package netcheck finds where the network devices and Testudo disagree, and what on a device needs a look (N8 of docs/development/design-system/network-devices/ adr-network-devices.md).
* [internal/netlabel](netlabel.md) - Package netlabel classifies an IP address into an operator-facing scope bucket (public / private / internal / multicast) and, for IPv4, the historical classful network (A-E).
* [internal/netops](netops.md) - Package netops wraps Linux netlink operations (interfaces, routes, firewall, NAT) behind a uniform read/write API.
* [internal/nflog](nflog.md) - Package nflog reads the packets that nftables rules log to a netfilter log group ("log group N"), over the kernel's nfnetlink_log interface.
* [internal/oidcauth](oidcauth.md) - Package oidcauth is the OpenID Connect relying party: the authorization code flow with PKCE, strict validation of ID tokens, refresh, logout at the provider and logout by the provider (back-channel).
* [internal/okf](okf.md) - Package okf reads an OKF documentation bundle: its concepts with their frontmatter, and a BM25 index over them.
* [internal/overview](overview.md) - Package overview holds the overview dashboards as data (ADR O5, docs/decisions/0021-overview-dashboards.md): one definition per area names its question, the sources of its attention line, exactly four KPIs and at most two rows of panels.
* [internal/pam](pam.md) - Package pam is Testudo's privileged-access control plane: requests for access, their approval, and grants - the just-in-time, time-boxed permissions a request turns into, which end on time with their live connections cut.
* [internal/pamauth](pamauth.md) - Package pamauth authenticates people through the host's PAM stack, the way login and sshd do.
* [internal/pathmon](pathmon.md) - Package pathmon measures the fabric's tunnels (latency, jitter, loss) and decides, per peer node, which color traffic should prefer.
* [internal/perm](perm.md) - Package perm decides what a list of permissions allows.
* [internal/pki](pki.md) - Package pki is the appliance's internal certificate authority: it issues server certificates for services that are published without a public certificate.
* [internal/policylookup](policylookup.md) - Package policylookup answers which filter rule a new connection meets: the model's rules in their order, with what each one needs.
* [internal/portal](portal.md) - Package portal is the logic of the captive portal that does not depend on the console: voucher codes made from a key, attempt limits against guessing, and the one-time codes of self-registration.
* [internal/posture](posture.md) - Package posture keeps the device posture reports of paired Testudo clients (docs/decisions/0043-access-workflows-and-device-posture.md, decision 2): one entry per device in the node's replicated secret store, written by the API when a signed report comes in and read by the engine, which fills the packet filter's posture sets from them.
* [internal/privsep](privsep.md) - Package privsep implements Testudo's privilege-separation transport: a thin privileged helper process holds CAP_NET_RAW / CAP_NET_ADMIN and performs the narrow set of operations that need them, while the main engine (web server, TUI, collectors, analyzers) runs unprivileged and talks to the helper over a local SOCK_SEQPACKET socket.
* [internal/probes](probes.md) - Package probes implements user-triggered, one-shot diagnostic tests initiated from the TUI's Probes tab or the Web UI.
* [internal/promtext](promtext.md) - Package promtext writes metrics in the Prometheus text exposition format (version 0.0.4).
* [internal/push](push.md) - Package push sends content-free notices to the Testudo app through Apple's push service (APNs), with the operator's own token-based provider key (a .p8 file: ES256 JWT), as marathon's session-broker does (ADR 0042, M2).
* [internal/pushrelay](pushrelay.md) - Package pushrelay is the push relay of ADR 0042: a small service, run by dateo, that holds the app's APNs key so that nodes need none.
* [internal/quality](quality.md) - Package quality holds the pure baseline-quality logic: the persisted per-(target, day-of-week, hour) rollup model, baseline-relative comparison, the bufferbloat letter grade, and ISP-degradation isolation.
* [internal/query](query.md) - Package query filters and sorts lists of JSON objects with the console table's terms (internal/web/assets/table.js, TQ): free text, field:value, -field:value to exclude, a,b for any of, "quoted values", addresses by containment (src:10.1.0.0/16), numbers by comparison (hits:>1000, 100-200).
* [internal/radbuild](radbuild.md) - Package radbuild checks that the FreeRADIUS on this node is the build shipped with Testudo (docs/decisions/0026-nac.md R1): the manifest of that build is embedded here (scripts/freeradius/build.sh writes it), and the installed files must have exactly its hashes.
* [internal/radrender](radrender.md) - Package radrender turns what Testudo decided about network access into FreeRADIUS's configuration (docs/decisions/0026-nac.md R2).
* [internal/radstage](radstage.md) - Package radstage applies network access (docs/decisions/0026-nac.md): it renders FreeRADIUS's configuration from the model through internal/radrender, checks it with "radiusd -XC" of Testudo's own build, swaps it in atomically and restarts the daemon.
* [internal/replay](replay.md) - Package replay reconstructs a historical session by reading its persisted samples back into the metrics aggregator.
* [internal/resolv](resolv.md) - Package resolv is how the node itself resolves names and keeps time (ADR 0015): the upstreams of a setting, a resolver that asks them (over TLS where one names a TLS name), the operating system's own servers and time sources, and a one-shot SNTP query to read a clock's offset.
* [internal/samlauth](samlauth.md) - Package samlauth is the console's side of SAML 2.0 single sign-on: a service provider that sends the browser to an identity provider (Entra ID, AD FS, Keycloak, Okta, Shibboleth...) with a signed or unsigned request and accepts the signed answer it posts back.
* [internal/secrets](secrets.md) - Package secrets is the node-local store for key material: WireGuard private and preshared keys, later certificate keys.
* [internal/services](services.md) - Package services names L4 ports (ADR 0016): a small curated overlay of the protocols that carry most traffic, with friendly names and whether they are encrypted, over the IANA Service Name and Port Number Registry (embedded, rebuilt by go generate).
* [internal/setupconsole](setupconsole.md) - Package setupconsole is the console on an appliance's screen (tty1): which port is which, where the Web UI is, a new password for the administrator and a new address for a port, without a browser.
* [internal/signins](signins.md) - Package signins names the secret-store entries that decide who is signed in to the console (ADR 0055): sessions, and the tickets and grants of published services that hang on them.
* [internal/spiffeauth](spiffeauth.md) - Package spiffeauth is the proof of concept's mTLS listener (ADR 0051 §9, PR 5): Testudo presents its engine's X.509-SVID, which it takes from the SPIRE agent's Workload API, and lets in the one workload identity spiffe_settings.poc_allow names.
* [internal/spiffeids](spiffeids.md) - Package spiffeids builds and checks the SPIFFE IDs of ADR 0054: one trust domain per cluster, and IDs that carry only fixed words and model UUIDs.
* [internal/spirectl](spirectl.md) - Package spirectl keeps a SPIRE server's registration entries in step with the model (docs/decisions/0053-spiffe-registration-from-the-model.md): it derives the entries the model asks for, compares them with what the server holds, and creates, updates and deletes until they agree.
* [internal/spirerender](spirerender.md) - Package spirerender writes the configuration of Testudo's SPIRE server and agent (docs/decisions/0051-spiffe-spire-design.md §8.2) from what the model and the node say.
* [internal/spirestage](spirestage.md) - Package spirestage runs SPIRE on a node (docs/decisions/0052-spire-on-the-appliance.md): while the model's spiffe_settings are enabled, the agent on every node and the server on the cluster's leader, with the configuration internal/spirerender writes.
* [internal/sshca](sshca.md) - Package sshca is a minimal SSH user certificate authority for brokered shell access: instead of handing a user a standing key for a target, Testudo signs the user's own public key with a certificate that is valid exactly for the grant window, for exactly the login the resource allows, and only from the user's tunnel addresses.
* [internal/storage](storage.md) - Package storage persists sessions, metric samples, and operational events to SQLite.
* [internal/svcrender](svcrender.md) - Package svcrender renders the network services a node offers on its interfaces: DHCPv4 and DHCPv6 (Kea), router advertisements (radvd), a caching DNS resolver (Unbound) and NTP (chrony).
* [internal/svcstage](svcstage.md) - Package svcstage applies the node's network services: it writes what internal/svcrender produces, checks it with each daemon's own checker, and keeps Kea, Unbound, chronyd and radvd running through the privileged side.
* [internal/telemetry](telemetry.md) - Package telemetry delivers per-flow TCP quality (RTT, retransmits, cwnd) and drop-reason / frag-needed signals that userspace can't cheaply derive from /proc/net/snmp aggregates.
* [internal/testnet](testnet.md) - Package testnet builds throwaway network topologies for integration tests: network namespaces joined by veth pairs, all inside a private namespace so nothing a test does can reach the host's interfaces, routes or ruleset.
* [internal/testutil](testutil.md) - Package testutil holds what tests of many packages share.
* [internal/topograph](topograph.md) - Package topograph builds the topology's graphs (ADR T4-T6 in docs/decisions/0025-topology.md) from the annotated data model and what is observed: the Logical view (WAN uplinks, the firewalls with their HA pair, zones with their segments, sites and tunnels), the Sites view, and the Physical view (firewalls, core, distribution, access and edge from LLDP, grouped by building and floor).
* [internal/topology](topology.md) - Package topology builds an in-memory graph of devices and the connections observed between them.
* [internal/tsdb](tsdb.md) - Package tsdb keeps the series the overview dashboards draw (ADR O1, docs/decisions/0021-overview-dashboards.md).
* [internal/tui](tui.md) - Package tui renders the operational Testudo console with Bubble Tea + Lip Gloss.
* [internal/units](units.md) - Package units formats traffic the one way Testudo shows it (ADR flow counters C6, QC1): volumes in bytes and rates in bits per second, both with decimal prefixes (kB, MB, GB; kbit/s, Mbit/s, Gbit/s).
* [internal/update](update.md) - Package update checks and stages signed releases of the appliance (docs/decisions/0047-appliance-updates.md): a channel's signed index names releases, a release's signed SHA256SUMS names its files, and nothing is installed that does not match both.
* [internal/uplink](uplink.md) - Package uplink knows what a node's uplink says about the network in front of it: whether the address a router in front handed out by DHCP is in the same network as one of the node's own (then nothing gets through: the node cannot tell the two networks apart), a free network for the LAN instead, and what the router in front is (a FRITZ!Box, by the vendor of its MAC address).
* [internal/web](web.md) - Package web implements the optional HTTP UI.
* [internal/wgrender](wgrender.md) - Package wgrender turns the configuration model into the WireGuard devices of one node, and into the configuration a client needs to connect.
* [internal/wgstage](wgstage.md) - Package wgstage applies the WireGuard devices that internal/wgrender produces.
* [internal/wifiprofile](wifiprofile.md) - Package wifiprofile builds what devices need to join an Enterprise Wi-Fi network of the model (docs/decisions/0037-wifi-access-point.md W13, W14).
* [internal/wifistage](wifistage.md) - Package wifistage runs the node's Wi-Fi access points (docs/decisions/0037-wifi-access-point.md): it renders one hostapd configuration per enabled radio from the model's wifi_radio and wifi_network objects, checks it in Go (hostapd has no dry run of its own), and keeps hostapd running per radio through the privileged side.
* [internal/wireguard](wireguard.md) - Package wireguard treats WireGuard as a first-class Testudo subsystem rather than a generic interface.
* [internal/wlc](wlc.md) - Package wlc reads wireless controllers for the access point views (N9 of docs/decisions/0022-network-devices.md): the access points, their radios (channel, width, power, utilisation, clients), the wireless networks they send and the VLAN each lands in.
* [internal/xdp](xdp.md) - Package xdp drops packets from listed networks in the driver, before the kernel builds a socket buffer: the first line against floods from networks that are known to be hostile.
* [internal/xdpstage](xdpstage.md) - Package xdpstage applies the model's early-drop filter: the networks of its aliases, run-time content included, are dropped in the driver of its interfaces by the privileged side's XDP program.
