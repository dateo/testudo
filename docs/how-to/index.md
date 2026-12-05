# How-to

* [Configure interfaces](configure-interfaces.md) - Addresses, DHCP clients, MTU and link state of the node's devices, and bonds, bridges, VLANs, PPPoE and DHCPv6, as model objects.
* [Connect a site with IPsec](connect-a-site-with-ipsec.md) - An IKEv2 tunnel to another site or a cloud VPN gateway, with a pre-shared key, a zone for the tunnel and the rules both ways.
* [Enable network access control in Monitor mode](enable-nac-in-monitor-mode.md) - Switches and access points ask Testudo who may join; start every switch in Monitor, read what Enforce would do, then enforce.
* [Give a zone internet access](give-a-zone-internet-access.md) - Let a zone such as the guest network reach the internet through the uplink: source NAT and the rules, for all traffic or only the web and DNS.
* [Grant just-in-time access](grant-just-in-time-access.md) - An operator requests access to a resource, an approver approves it, the grant opens firewall rules for the requester's devices and closes on expiry.
* [Load-balance a service](load-balance-a-service.md) - Spread connections to a TCP, UDP or HTTP port over several servers with health checks, in the kernel or through the proxy.
* [Publish a server](publish-a-server.md) - Forward a port from outside to a server inside: the NAT rule and the filter rule, with the Port forward wizard.
* [Publish a web service over HTTPS](publish-a-web-service.md) - A site on HTTPS through the proxy: a certificate from Let's Encrypt or the local authority, the servers behind it, the host name and the rule.
* [Publish services from a home line](publish-services-from-a-home-line.md) - NetBox from a home line by name, with a valid certificate, behind the firewall and its policies: dynamic DNS, the proxy, the certificate and the rules, end to end.
* [Set up a remote access VPN](remote-access-vpn.md) - A WireGuard tunnel for people on the road, the zones they may reach, and a peer per device with its configuration shown once.
* [Renew SSH host certificates](renew-ssh-host-certificates.md) - Give an ssh target a host certificate so people connect by name without a prompt, see when it needs renewing, and renew it from the target with an API token and a timer.
* [Serve DHCP, DNS and NTP](serve-dhcp-dns-ntp.md) - Turn the node into the DHCP server, resolver and time server of its networks, and run them as a pair.
* [Turn on threat protection](turn-on-threat-protection.md) - The IPS inspecting chosen zones, threat lists from well-known sources, and early drop of listed sources on the uplinks.
