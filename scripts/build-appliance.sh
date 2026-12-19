#!/bin/sh
# Builds the appliance image for the Protectli Vault FW6D
# (packaging/appliance/README.md):
#
#   dist/appliance/testudo-fw6d_<version>.raw.zst
#   dist/appliance/testudo-fw6d-installer_<version>.raw   the installer stick
#
# Debian 13 with the Testudo package of this tree, Testudo's FreeRADIUS
# and guacd for Debian 13, Testudo's Traefik and the daemons Testudo
# drives. Needs docker (all but Traefik's package) and mkosi 25 or newer; mkosi builds in its default tools tree,
# so the host's distribution does not matter. Arguments go to mkosi for
# the image, such as --extra-tree=DIR or --workspace-directory=DIR.
#
# Environment:
#   VERSION        image and package version (default: as scripts/build-deb.sh)
#   ROOT_PASSWORD  root's password in this image instead of the default
#                  testudo, which root has to change at the first login;
#                  one given here is kept (a test box)
#   ROOT_SSH_KEY   a public key file root accepts over SSH (a test box)
#   UPDATE_KEYS    a directory of release keys (*.pub, testudo update
#                  keygen) the image trusts for updates, in
#                  /usr/share/testudo/update-keys
#   INSTALLER      0: no installer stick (default 1: build it as well)
#   PACKAGES       a directory with the testudo, testudo-freeradius,
#                  testudo-guacd, testudo-traefik and testudo-spire
#                  packages to take
#                  instead of building them
#                  (no docker needed); VERSION then defaults to testudo's
#   RELEASE        1: also write the release of this image for updates
#                  (scripts/release-appliance.sh: dist/appliance/release)
#   MKOSI          how to run mkosi (default: mkosi, or sudo mkosi where
#                  the kernel keeps capabilities from unprivileged user
#                  namespaces, as Ubuntu's does)
set -eu

cd "$(git rev-parse --show-toplevel)"
root=$PWD
command -v mkosi >/dev/null || { echo "build-appliance: mkosi is not installed (25 or newer; packaging/appliance/BOX-TEST.md says how)" >&2; exit 1; }
mv=$(mkosi --version 2>/dev/null | grep -o '[0-9][0-9]*' | head -1)
[ "${mv:-0}" -ge 25 ] || { echo "build-appliance: mkosi ${mv:-?} is too old; 25 or newer (packaging/appliance/BOX-TEST.md)" >&2; exit 1; }
# mkosi builds its tools tree from Debian (on a Debian or Ubuntu host) and
# checks Debian's archive with the host's keyring, which Ubuntu installs
# only on request.
[ -e /usr/share/keyrings/debian-archive-keyring.gpg ] || {
	echo "build-appliance: /usr/share/keyrings/debian-archive-keyring.gpg is missing: mkosi needs it for its Debian tools tree (sudo apt install debian-archive-keyring)" >&2
	exit 1
}

debs="$root/dist/appliance/debs"
rm -rf "$debs" && mkdir -p "$debs"

if [ -n "${PACKAGES:-}" ]; then
	cp "$PACKAGES"/testudo_*.deb "$PACKAGES"/testudo-freeradius_*.deb "$PACKAGES"/testudo-guacd_*.deb "$PACKAGES"/testudo-traefik_*.deb "$PACKAGES"/testudo-spire_*.deb "$debs/"
	deb=$(ls "$debs"/testudo_*.deb | tail -1)
else
	deb=$(sh scripts/build-deb.sh | tail -1)
	cp "$deb" "$debs/"
	sh scripts/freeradius/build.sh --target debian-13 >/dev/null
	cp "$(ls dist/freeradius/debian-13/testudo-freeradius_*~debian13_*.deb | tail -1)" "$debs/"
	sh scripts/guacd/build.sh --target debian-13 >/dev/null
	cp "$(ls dist/guacd/debian-13/testudo-guacd_*~debian13_*.deb | tail -1)" "$debs/"
	cp "$(sh scripts/traefik/build.sh --arch amd64)" "$debs/"
	cp "$(sh scripts/spire/build.sh --arch amd64)" "$debs/"
fi
version=${VERSION:-$(dpkg-deb -f "$deb" Version 2>/dev/null || basename "$deb" | sed 's/^testudo_//; s/_[^_]*\.deb$//')}

# An image version may not hold "+" or "~" (it ends up in file names and
# the os-release IMAGE_VERSION).
imgver=$(echo "$version" | tr '+~' '..')
# Root A is labelled with the version, and the UKI names it as its root:
# each slot boots its own kernel with its own root
# (docs/decisions/0047-appliance-updates.md). repart takes no specifier
# for the version in a label, so the definitions get it here.
repart="$root/dist/appliance/repart"
rm -rf "$repart" && mkdir -p "$repart"
for f in packaging/appliance/repart/*.conf; do
	sed "s/@VERSION@/$imgver/g" "$f" >"$repart/$(basename "$f")"
done
# root's password: the default testudo is changed at the first login; one
# given here is kept, so a test box does not ask for a new one
# (packaging/appliance/BOX-TEST.md).
# The arguments of this script go to mkosi as they are, before these.
marker="$root/dist/appliance/root-password-set"
rm -rf "$marker"
if [ -n "${ROOT_PASSWORD:-}" ]; then
	install -d "$marker/etc/testudo"
	: >"$marker/etc/testudo/root-password-expired"
	set -- "$@" --root-password="$ROOT_PASSWORD" --extra-tree="$marker"
fi
if [ -n "${ROOT_SSH_KEY:-}" ]; then
	keys="$root/dist/appliance/root-ssh"
	rm -rf "$keys" && install -d -m 0700 "$keys/root/.ssh"
	install -m 0600 "$ROOT_SSH_KEY" "$keys/root/.ssh/authorized_keys"
	set -- "$@" --extra-tree="$keys"
fi
if [ -n "${UPDATE_KEYS:-}" ]; then
	ukeys="$root/dist/appliance/update-keys"
	rm -rf "$ukeys" && install -d -m 0755 "$ukeys/usr/share/testudo/update-keys"
	install -m 0644 "$UPDATE_KEYS"/*.pub "$ukeys/usr/share/testudo/update-keys/"
	set -- "$@" --extra-tree="$ukeys"
fi
# mkosi builds unprivileged in a user namespace, through systemd-nsresourced
# or, without it (systemd before 256), one of its own. A kernel that keeps
# capabilities from unprivileged user namespaces (AppArmor's
# kernel.apparmor_restrict_unprivileged_userns, on by default in Ubuntu's
# kernels) refuses that ("prctl: Operation not permitted"): mkosi runs as
# root then, rather than turning the restriction off for the whole host.
mkosi=${MKOSI:-mkosi}
asroot=0
if [ -z "${MKOSI:-}" ] && [ "$(id -u)" != 0 ] &&
	[ "$(cat /proc/sys/kernel/apparmor_restrict_unprivileged_userns 2>/dev/null)" = 1 ]; then
	echo "build-appliance: this kernel keeps capabilities from unprivileged user namespaces; mkosi runs with sudo" >&2
	mkosi="sudo $(command -v mkosi)"
	asroot=1
fi
if [ "$asroot" = 1 ]; then
	# Whatever happens, dist/appliance is yours again afterwards: a later
	# run removes what this one left there.
	trap 'sudo chown -R "$(id -u):$(id -g)" "$root/dist/appliance"' EXIT
	# Files of the extra trees keep root as their owner in the image.
	for t in "${keys:-}" "${marker:-}"; do
		if [ -n "$t" ] && [ -d "$t" ]; then sudo chown -R 0:0 "$t"; fi
	done
fi
$mkosi -C packaging/appliance \
	--tools-tree=default \
	--package-directory="$debs" \
	--image-version="$imgver" \
	--repart-directory="$repart" \
	--kernel-command-line="root=PARTLABEL=testudo_$imgver" \
	--split-artifacts=yes \
	--output-directory="$root/dist/appliance" \
	"$@" --force build

# The installer stick (packaging/installer): carries this image and
# install-to-disk, and writes them to a box's internal disk.
if [ "${INSTALLER:-1}" = 1 ]; then
	payload="$root/dist/appliance/installer-payload"
	if [ "$asroot" = 1 ]; then sudo rm -rf "$payload"; else rm -rf "$payload"; fi
	mkdir -p "$payload"
	cp "$root/dist/appliance/testudo-fw6d_$imgver.raw.zst" packaging/appliance/install-to-disk "$payload/"
	if [ "$asroot" = 1 ]; then sudo chown -R 0:0 "$payload"; fi
	# The tools tree the image was built in (default: mkosi's, kept in
	# packaging/appliance), not a second one.
	tools=default
	[ -d packaging/appliance/mkosi.tools ] && tools="$root/packaging/appliance/mkosi.tools"
	$mkosi -C packaging/installer \
		--tools-tree="$tools" \
		--image-version="$imgver" \
		--output-directory="$root/dist/appliance" \
		--extra-tree="$payload:/usr/share/testudo-installer" \
		--force build
fi
if [ "$asroot" = 1 ]; then
	sudo chown -R "$(id -u):$(id -g)" "$root/dist/appliance"
fi
if [ "${RELEASE:-0}" = 1 ]; then
	sh scripts/release-appliance.sh "$imgver" "$deb"
fi
ls -l dist/appliance | sed 1d
