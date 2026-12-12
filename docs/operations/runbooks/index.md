# Runbook

* [The kernel drifted from the model](firewall-drift.md) - An alert says the firewall table in the kernel differs from the model: what reloads it and how to find who changed it.
* [HA daemons not running](ha-daemons.md) - keepalived or conntrackd down on a pair member: where their configuration, logs and sockets are, and how to read them.
* [Identity provider down](identity-provider-down.md) - The OIDC, SAML or directory sign-in fails: log in with a local user or a host account, or reset a password from the host.
* [Locked out by a change](locked-out.md) - A change cut you off from the console: wait for the rollback, or revert a confirmed change over SSH.
* [Lost quorum](quorum-lost.md) - Most voters of the cluster are destroyed or gone for good: recover the surviving node as a cluster of one and join the others again.
* [A service's configuration check is refused](service-check-refused.md) - Kea, Unbound, chrony or charon refuse a rendered configuration: usually an AppArmor profile that was not reloaded.
* [A site cut off from the cluster](site-cut-off.md) - A site that loses the cluster keeps running read-only; an urgent local change is an emergency override.
* [An update did not come up](update-did-not-come-up.md) - update.rolled_back or update.failed: the appliance went back to the old version by itself, or an install stopped; what Testudo did, what was restored, and how to find out why.
* [A WireGuard peer has no handshake](wireguard-no-handshake.md) - A remote access or site-to-site WireGuard peer shows WARN, ERROR or CRITICAL for its handshake: reachability, keys and allowed IPs, then the rules.
