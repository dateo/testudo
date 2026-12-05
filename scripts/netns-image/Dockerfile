# Image for the namespace integration tests on hosts that forbid
# unprivileged user namespaces. It carries the tools the stages drive (nft
# and FRR from the target distribution, a pinned Traefik) and nothing else;
# the statically linked test binary is mounted in at run time.
#
#   scripts/netns-image/build.sh        (builds FreeRADIUS for Debian 12 first)
#   git config testudo.netnsImage testudo-netns:12
#
# Testudo's own FreeRADIUS (network access) comes from its package,
# scripts/freeradius/build.sh --target debian-12; build.sh puts it in the
# context as testudo-freeradius.deb.
#
# The stage "runtime" is the test image; the stage "testudo" adds the
# binary for the published image of API clients' tests
# (scripts/container-image/build.sh, issue #38). One list of packages for
# both, so the published image carries what the tested stages drive.
FROM debian:12-slim AS runtime
ARG TRAEFIK_VERSION=v3.3.4
# Suricata is in bookworm-backports only.
RUN echo "deb http://deb.debian.org/debian bookworm-backports main" > /etc/apt/sources.list.d/backports.list \
 && apt-get update \
 && apt-get install -y --no-install-recommends -t bookworm-backports suricata \
 && apt-get install -y --no-install-recommends nftables iproute2 frr frr-pythontools procps ca-certificates curl keepalived conntrackd conntrack \
    kea-dhcp4-server kea-dhcp6-server unbound dns-root-data chrony radvd isc-dhcp-client bind9-dnsutils util-linux ppp pppoe dnsmasq-base dhcpcd-base snmpd snmp strongswan-charon strongswan-swanctl libstrongswan-standard-plugins iputils-ping \
 && curl -fsSL "https://github.com/traefik/traefik/releases/download/${TRAEFIK_VERSION}/traefik_${TRAEFIK_VERSION}_linux_amd64.tar.gz" \
    | tar -xz -C /usr/local/bin traefik \
 && apt-get purge -y curl && apt-get autoremove -y \
 && rm -rf /var/lib/apt/lists/*
# Testudo's FreeRADIUS build: the network access and accounting tests.
COPY testudo-freeradius.deb /tmp/
RUN apt-get update && apt-get install -y --no-install-recommends /tmp/testudo-freeradius.deb \
 && rm -rf /var/lib/apt/lists/* /tmp/testudo-freeradius.deb

# The published image: testudo on the runtime above, as API clients'
# acceptance tests start it (no host network: --cap-add NET_ADMIN and
# the container's own namespace, so nftables loads only in there).
FROM runtime AS testudo
ARG TESTUDO_VERSION=dev
ARG TESTUDO_REVISION=unknown
LABEL org.opencontainers.image.title="testudo" \
      org.opencontainers.image.source="https://github.com/dateo/testudo" \
      org.opencontainers.image.version="${TESTUDO_VERSION}" \
      org.opencontainers.image.revision="${TESTUDO_REVISION}"
COPY testudo /usr/bin/testudo
VOLUME /var/lib/testudo
EXPOSE 8443
ENTRYPOINT ["/usr/bin/testudo"]
CMD ["web", "--listen", "0.0.0.0:8443", "--tls-auto", "--storage", "/var/lib/testudo", "--db", "/var/lib/testudo/testudo.db", "--allow-netops-write", "--default-data", "none"]
