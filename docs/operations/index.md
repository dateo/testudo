# Directories

* [runbooks](runbooks/) - What to do when something is broken

# How-to

* [Back up and restore](backup-and-restore.md) - Encrypted backups of a node, restoring onto a fresh install, and recovering a whole cluster from one member's archive.
* [Build a cluster of sites](build-a-cluster.md) - Model the sites and nodes, start the cluster on the first node, join the others with tokens and plan the voters.
* [Run Testudo in a container for API tests](container-image.md) - The published image ghcr.io/dateo/testudo for the acceptance tests of API clients (Terraform provider, Ansible collection): tags, the headless start, a token over the control socket.
* [First steps after installing](first-steps.md) - Who logs in, zones and interfaces, the policy and default-deny, then rules and services: the order to set up a new node.
* [Set up an HA pair](ha-pair.md) - Configure two firewalls of a site as active and standby: virtual addresses with VRRP, sessions with conntrackd, and how a failover behaves.
* [Install Testudo](install.md) - Install the package on Debian or Ubuntu, add the daemons you need, and log in for the first time.
* [Send logs to a SIEM](logs-and-siem.md) - Where logged packets go, exporting firewall, alert, access, audit and configuration records as syslog, CEF or JSON, and flow export.
* [Monitor Testudo](monitoring.md) - Health and readiness endpoints, the Prometheus scrape with a read-only token, the metrics worth alerting on, and SNMP.
* [Upgrade from a build before the model](upgrade-from-before-the-model.md) - What the first start of a model-based build does with the files of an older installation, and what to check before upgrading.
* [Upgrade Testudo](upgrades.md) - Install signed releases from System › Updates or testudo update: a backup first, the appliance into its other slot and back by itself when the new version does not come up; other installs by package; one cluster member at a time.

# Overview

* [Operating Testudo](operating-testudo.md) - The tasks of running a Testudo appliance, in the order you meet them: install, first steps, cluster and HA, monitoring, backup, upgrades, and the runbooks for when something is broken.
