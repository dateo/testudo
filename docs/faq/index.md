# FAQ

* [A change to DHCP or DNS is refused with a check error. Why?](a-change-to-dhcp-or-dns-is-refused-with-a-check-error-why.md) - Usually an AppArmor profile that was not reloaded; dmesg | grep DENIED shows it.
* [Can I approve my own access request?](can-i-approve-my-own-access-request.md) - No: nobody approves their own request; an administrator can use break-glass for at most four hours.
* [Can I edit the nftables rules by hand?](can-i-edit-the-nftables-rules-by-hand.md) - No: the table inet testudo is rendered from the model, and hand edits are removed by the drift check.
* [Can I have access to two resources at once?](can-i-have-two-access-grants-at-once.md) - Yes: your grants are all in force at once, unless a policy makes their resources one at a time; then a later one waits, and its time starts when it comes into force.
* [Do connections survive a failover of an HA pair?](do-connections-survive-a-failover-of-an-ha-pair.md) - Yes: conntrackd keeps the session table of the standby in sync, and the virtual addresses move.
* [Do I need a cluster?](do-i-need-a-cluster.md) - No: a single Testudo node runs on its own without a cluster; a cluster adds replication of the model across sites.
* [Does Testudo keep the passwords of target servers?](does-testudo-keep-the-passwords-of-target-servers.md) - No: brokers such as Guacamole hold them; Testudo never vaults or rotates target passwords.
* [Does Testudo store every packet?](does-testudo-store-every-packet.md) - No: it stores flows and captures packets only on purpose, around an incident.
* [Does Testudo support IPv6?](does-testudo-support-ipv6.md) - Yes: rules, NAT, routing, DHCPv6, router advertisements and prefix delegation.
* [Does Testudo use iptables or firewalld?](does-testudo-use-iptables-or-firewalld.md) - It uses nftables; iptables is shown read-only, firewalld is not supported yet.
* [Does the console load anything from the internet?](does-the-console-load-anything-from-the-internet.md) - No: every library, icon and font is embedded into the binary.
* [Does the IPS see inside encrypted traffic?](does-the-ips-see-inside-encrypted-traffic.md) - No: it sees the handshake, such as the TLS server name, not the content.
* [How do I reset the password of the user testudo?](how-do-i-reset-the-password-of-the-user-testudo.md) - As root on the host: testudo user passwd testudo.
* [How do I restore a node from a backup?](how-do-i-restore-a-node-from-a-backup.md) - Stop the service, run testudo backup restore with the passphrase, start it again.
* [How do I run the tests before pushing?](how-do-i-run-the-tests-before-pushing.md) - make ci: vet, the documentation check, the real-kernel suite with coverage and the browser tests.
* [How do I scrape Testudo with Prometheus?](how-do-i-scrape-testudo-with-prometheus.md) - Create a read-only API token and scrape /metrics with it as a bearer token.
* [How do I send logs to my SIEM?](how-do-i-send-logs-to-my-siem.md) - Add a log export: syslog, CEF or JSON over UDP, TCP or TLS.
* [How many voters does a cluster need?](how-many-voters-does-a-cluster-need.md) - An odd number: one per site, and a witness at a third place when there are two main sites.
* [I locked myself out with a confirmed change. How do I get back in?](i-locked-myself-out-with-a-confirmed-change-how-do-i-get-back-in.md) - SSH and the console port stay open under any policy; log in and revert the change.
* [Is Testudo written in pure Go?](is-testudo-written-in-pure-go.md) - Yes, except host authentication through PAM, which is an opt-in cgo build.
* [Is the documentation available in German?](is-the-documentation-available-in-german.md) - Not yet: English first, German later under docs/de.
* [My name points at the old address](my-name-points-at-the-old-address.md) - The entry's sheet says why: stopped by the provider, failing with back-off, no address on the interface, the HA partner updates, or the DNS answer is still cached.
* [My WireGuard interface is UP. Why is the tunnel dead?](my-wireguard-interface-is-up-why-is-the-tunnel-dead.md) - Link state says nothing about WireGuard; the age of each peer's last handshake does.
* [Under which licence is Testudo, and may I fork it?](under-which-licence-is-testudo-and-may-i-fork-it.md) - Apache-2.0; forks are welcome under a name of their own.
* [What does Monitor mode do in network access?](what-does-monitor-mode-do-in-network-access.md) - It lets every device in and records what Enforce would have done.
* [What happens to traffic when the cluster loses its majority?](what-happens-to-traffic-when-the-cluster-loses-its-majority.md) - Traffic keeps flowing with the configuration each node has; only changes stop.
* [What happens to traffic when the IPS stops?](what-happens-to-traffic-when-the-ips-stops.md) - By default it passes (bypass); a fail-closed policy drops it instead.
* [Where are private keys and passwords stored?](where-are-private-keys-and-passwords-stored.md) - In the node's secret store; never in the model, the logs, snapshots or the database.
* [Where are the logs of the managed daemons?](where-are-the-logs-of-the-managed-daemons.md) - journalctl -u testudo for Testudo; the services under /var/lib/testudo/services, HA under /var/lib/testudo/ha.
* [Which operating systems does Testudo run on?](which-operating-systems-does-testudo-run-on.md) - Debian and Ubuntu with systemd and nftables; the package is built and tested on Debian 12 amd64.
* [Why did my change undo itself after a minute?](why-did-my-change-undo-itself-after-a-minute.md) - Every change rolls back after 60 seconds unless it is confirmed.
* [Why does a rule between two hosts in one subnet not hold?](why-does-a-rule-between-two-hosts-in-one-subnet-not-hold.md) - Their traffic never reaches the firewall unless they are on a bridge of the firewall marked Filter between ports; otherwise give them separate VLANs or Wi-Fi client isolation.
* [Why does an old flow show a host name that no longer exists?](why-does-an-old-flow-show-a-host-name-that-no-longer-exists.md) - Flows keep a snapshot of the names as of their time.
* [Why does my forward not work from inside?](why-does-my-forward-not-work-from-inside.md) - Turn on NAT reflection on the forward: inside clients then reach it by the public address, including after the line's address changes.
* [Why does one device show up twice in the inventory?](why-does-one-device-show-up-twice-in-the-inventory.md) - It used two MAC addresses (Wi-Fi and cable, or a randomised MAC); merge the records.
* [Why does Testudo use Traefik and not HAProxy?](why-does-testudo-use-traefik-and-not-haproxy.md) - The load balancer's proxy mode is Traefik, because its file provider reloads without dropping connections; kernel mode needs no proxy at all.
* [Why is PEAP off for network access?](why-is-peap-off-for-network-access.md) - MSCHAPv2 inside PEAP can be cracked offline when a device trusts the wrong server; EAP-TLS cannot.
* [Why should a DNS record or a port forward name a host instead of an address?](why-should-a-dns-record-or-a-port-forward-name-a-host-instead-of-an-ad.md) - So it follows the host when the address changes.
