---
type: Component
title: "internal/engine"
description: "Package engine wires collectors, analyzers, storage, correlation, and the metric/flow aggregators behind a single Start/Stop lifecycle."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-21T05:55:58Z"
resource: "testudo:go/internal/engine"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/"
generated: { by: process:docgen, at: 2026-12-21T05:55:58Z }
---

# internal/engine

## Responsibility

Package engine wires collectors, analyzers, storage, correlation, and the metric/flow aggregators behind a single Start/Stop lifecycle.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/engine` |
| Files | 92 |

## Uses

- [docs](../docs.md)
- [internal/a2ui](a2ui.md)
- [internal/aliasfeed](aliasfeed.md)
- [internal/analyzers](analyzers.md)
- [internal/anomaly](anomaly.md)
- [internal/assistant](assistant.md)
- [internal/auth](auth.md)
- [internal/authz](authz.md)
- [internal/bindings](bindings.md)
- [internal/capture](capture.md)
- [internal/cluster](cluster.md)
- [internal/collectors](collectors.md)
- [internal/confapply](confapply.md)
- [internal/config](config.md)
- [internal/confimport](confimport.md)
- [internal/confstore](confstore.md)
- [internal/ddns](ddns.md)
- [internal/diagnose](diagnose.md)
- [internal/dirauth](dirauth.md)
- [internal/discovery](discovery.md)
- [internal/dnstap](dnstap.md)
- [internal/events](events.md)
- [internal/extdata](extdata.md)
- [internal/fence](fence.md)
- [internal/firewall](firewall.md)
- [internal/flowattr](flowattr.md)
- [internal/flowcorr](flowcorr.md)
- [internal/flows](flows.md)
- [internal/frrender](frrender.md)
- [internal/frrstage](frrstage.md)
- [internal/fwrender](fwrender.md)
- [internal/fwstage](fwstage.md)
- [internal/guacproto](guacproto.md)
- [internal/guacsession](guacsession.md)
- [internal/guacstage](guacstage.md)
- [internal/gwmon](gwmon.md)
- [internal/harender](harender.md)
- [internal/hastage](hastage.md)
- [internal/health](health.md)
- [internal/identity](identity.md)
- [internal/ifstage](ifstage.md)
- [internal/incidents](incidents.md)
- [internal/infra](infra.md)
- [internal/integrations/guacamole](integrations/guacamole.md)
- [internal/integrations/sentry](integrations/sentry.md)
- [internal/intel](intel.md)
- [internal/ipfix](ipfix.md)
- [internal/ips](ips.md)
- [internal/ipsecstage](ipsecstage.md)
- [internal/ipsstage](ipsstage.md)
- [internal/jobs](jobs.md)
- [internal/lanid](lanid.md)
- [internal/lbhealth](lbhealth.md)
- [internal/lbrender](lbrender.md)
- [internal/lbstage](lbstage.md)
- [internal/localauth](localauth.md)
- [internal/logexport](logexport.md)
- [internal/logstore](logstore.md)
- [internal/mailer](mailer.md)
- [internal/mdm](mdm.md)
- [internal/mesh](mesh.md)
- [internal/metrics](metrics.md)
- [internal/model](model.md)
- [internal/nac](nac.md)
- [internal/namewatch](namewatch.md)
- [internal/netcheck](netcheck.md)
- [internal/netops](netops.md)
- [internal/nflog](nflog.md)
- [internal/pam](pam.md)
- [internal/pathmon](pathmon.md)
- [internal/pki](pki.md)
- [internal/policylookup](policylookup.md)
- [internal/portal](portal.md)
- [internal/posture](posture.md)
- [internal/probes](probes.md)
- [internal/promtext](promtext.md)
- [internal/push](push.md)
- [internal/quality](quality.md)
- [internal/radbuild](radbuild.md)
- [internal/radstage](radstage.md)
- [internal/resolv](resolv.md)
- [internal/secrets](secrets.md)
- [internal/signins](signins.md)
- [internal/spiffeauth](spiffeauth.md)
- [internal/spirerender](spirerender.md)
- [internal/spirestage](spirestage.md)
- [internal/sshca](sshca.md)
- [internal/storage](storage.md)
- [internal/svcrender](svcrender.md)
- [internal/svcstage](svcstage.md)
- [internal/topograph](topograph.md)
- [internal/topology](topology.md)
- [internal/tsdb](tsdb.md)
- [internal/update](update.md)
- [internal/uplink](uplink.md)
- [internal/wgstage](wgstage.md)
- [internal/wifiprofile](wifiprofile.md)
- [internal/wifistage](wifistage.md)
- [internal/wireguard](wireguard.md)
- [internal/wlc](wlc.md)
- [internal/xdpstage](xdpstage.md)

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/tui](tui.md)
- [internal/web](web.md)

## Technologies

- [go-spiffe](../../technologies/go/go-spiffe.md)
- [golang-x](../../technologies/go/golang-x.md)
- [scep](../../technologies/go/scep.md)
- [uuid](../../technologies/go/uuid.md)
- [wireguard](../../technologies/daemons/wireguard.md)

# Citations

- `package`: [internal/engine/](https://github.com/dateo/testudo/blob/main/internal/engine/)

[^package]: The package in the repository
