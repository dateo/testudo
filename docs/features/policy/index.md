# Feature

* [Firewall rules](firewall-rules.md) - The packet filter: zones, rules in sections, policy sets and the default policy, rendered into one nftables table.
* [Guest access](guest-access.md) - Guest access: a captive portal and voucher batches for visitors.
* [NAT & port forwarding](nat.md) - Address translation: masquerade and source NAT for traffic out, destination NAT and port forwards for traffic in.
* [Network access](network-access.md) - Network access control: switches and access points ask Testudo, through FreeRADIUS, who may join and in which role.
* [Threat intel: import, export and credentials](threat-intel-import-export.md) - Audit of how lists come into Testudo and how integrations hold their secrets (commit f1c12bd), and the source and credential model that replaces it.
* [Threat prevention](threat-prevention.md) - The IPS (Suricata) with its rule sources and policies, application rules, and early drop (XDP) of listed sources.
* [Zero-trust access](zero-trust-access.md) - Zero-trust access: resources, policies and just-in-time grants for people on the VPN, with brokered SSH and RDP sessions.
