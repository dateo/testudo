# MIB modules

The standard MIB modules the infrastructure discovery reads from
(ADR 0018, docs/design/network-devices/adr-network-devices.md N4). They
are part of the project for two uses, both outside the binary (this
folder holds no Go code and nothing embeds it):

- `mib_test.go` reads the OID assignments and checks every table and
  column the poller walks against its definition;
- fixtures written from documentation (where no device could be
  recorded) are written against these definitions.

Taken from a curated collection of the published modules; each file is
named after the module it holds and is unchanged.

| Module | Published in | Notice |
| --- | --- | --- |
| SNMPv2-SMI, SNMPv2-TC, SNMPv2-CONF, SNMPv2-MIB | RFC 2578, 2579, 2580, 3418 | The Internet Society; IETF Trust Legal Provisions (code components under the Simplified BSD License) |
| IF-MIB | RFC 2863 | same |
| IP-MIB, INET-ADDRESS-MIB | RFC 4293, 4001 | same |
| ENTITY-MIB | RFC 4133 | same |
| BRIDGE-MIB, Q-BRIDGE-MIB, P-BRIDGE-MIB, RSTP-MIB | RFC 4188, 4363, 4318 | same |
| EtherLike-MIB | RFC 3635 | same |
| POWER-ETHERNET-MIB | RFC 3621 | same |
| SNMP-FRAMEWORK-MIB, HCNUM-TC | RFC 3411, 2856 | same |
| IANAifType-MIB, IANA-ADDRESS-FAMILY-NUMBERS-MIB | IANA registries | IANA, public registries |
| LLDP-MIB | IEEE Std 802.1AB-2005, 12.1 | Copyright IEEE (2005); IEEE 802.1 publishes its MIB modules for implementation |
| IEEE8023-LAG-MIB | IEEE Std 802.3ad / 802.1AX | IEEE, as above |

**Not shipped**: vendor modules (Cisco, HPE/Aruba and others). Their
licences do not clearly allow redistribution. The poller names the few
vendor objects it reads by module and OID in its source (an OID is a
number, not a copy of the module), and their tests use recorded walks.
