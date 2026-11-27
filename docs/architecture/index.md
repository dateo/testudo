# Architecture

* [Cluster and high availability](cluster-and-ha.md) - Members replicate the control plane with Raft; an HA pair shares a site's virtual addresses with keepalived and its connections with conntrackd; sites are joined by the WireGuard fabric.
* [The configuration pipeline](config-pipeline.md) - How a change to the model becomes the running system: validate, render, dry run, commit, apply by stages, health check, and confirm or roll back.
* [The managed daemons](daemons.md) - Every external daemon Testudo runs: which renderer writes its configuration, which stage checks and applies it, and how Testudo observes it afterwards.
* [Discovery and the device inventory](discovery-and-inventory.md) - A device is what every source said about it, each statement with its source, time and confidence; fields resolve by a fixed precedence, and devices that are one machine merge.
* [The event bus and the observation subsystems](event-bus.md) - Testudo is organised as a set of loosely-coupled subsystems that communicate through an in-process event bus.
* [Firewall](firewall.md) - The packet filter is the configuration model, rendered into one nftables table, loaded in one transaction and loaded again whenever the kernel drifts from it.
* [Identity, roles and audit](identity-and-permissions.md) - Every privileged action in Testudo is attributable to a human: the Web UI session user, the OS user at the TUI, or the CLI caller.
* [The live channel](live-channel.md) - How the console's live views are pushed: one snapshot builder per member, a full snapshot once per viewer and then only the parts that changed, filtered by what the viewer may see.
* [Network access control](nac.md) - Switches and access points ask FreeRADIUS, FreeRADIUS asks Testudo over a Unix socket, and Testudo decides from the model's scopes, policies, roles and endpoints, in Monitor or Enforce mode.
* [Observability: from packets to relations](observability.md) - How collectors, the event bus and the engine turn packets, conntrack, leases, dnstap and exported flows into flows resolved to device, host and user as of their time.
* [Architecture overview](overview.md) - The parts of Testudo and how they connect: one replicated configuration model rendered into the kernel and the daemons, and one engine that resolves what it observes against that model.
* [Privileged access (PAM)](privileged-access.md) - Testudo's access layer turns the WireGuard concentrator into a remote privileged access system: a human requests time-boxed access to a named resource, a different human approves it (or a policy auto-approves), the grant is compiled…
* [Processes and privilege separation](process-model.md) - Testudo is one binary whose engine runs unprivileged and asks a small privileged helper for the few operations that need root or capabilities.
* [The security model](security-model.md) - How Testudo protects itself and what it manages: least privilege, secrets outside the model, commit-confirm, one decision for every permission, and an audit log of everything changed.
* [Storage Layers](storage-and-retention.md) - Testudo deliberately avoids permanently storing every packet.
* [WireGuard](wireguard.md) - WireGuard has two halves in Testudo: monitoring (this page) and the tunnels and peers themselves, which are objects of the configuration model configured by the WireGuard stage (phase-4-vpn.md).
