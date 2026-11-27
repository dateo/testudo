# Architecture

* [Firewall](firewall.md) - The packet filter is the configuration model, rendered into one nftables table, loaded in one transaction and loaded again whenever the kernel drifts from it.
* [Identity, roles and audit](identity-and-permissions.md) - Every privileged action in Testudo is attributable to a human: the Web UI session user, the OS user at the TUI, or the CLI caller.
* [Architecture](overview.md) - Testudo is organised as a set of loosely-coupled subsystems that communicate through an in-process event bus.
* [Privileged access (PAM)](privileged-access.md) - Testudo's access layer turns the WireGuard concentrator into a remote privileged access system: a human requests time-boxed access to a named resource, a different human approves it (or a policy auto-approves), the grant is compiled…
* [Storage Layers](storage-and-retention.md) - Testudo deliberately avoids permanently storing every packet.
* [WireGuard](wireguard.md) - WireGuard has two halves in Testudo: monitoring (this page) and the tunnels and peers themselves, which are objects of the configuration model configured by the WireGuard stage (phase-4-vpn.md).
