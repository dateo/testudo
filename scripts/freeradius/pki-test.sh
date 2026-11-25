#!/bin/sh
# The certificate path of network access end to end (pki-e2e.py): a
# console in the netns image with Testudo's FreeRADIUS and eapol_test,
# Samba and winbind for PEAP.
# Needs Docker, the image (scripts/netns-image/build.sh), openssl and
# network for apt inside the container.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
port=${TESTUDO_PKI_PORT:-18491}
name=testudo-nac-pki
tmp=$(mktemp -d)
trap 'docker rm -f "$name" >/dev/null 2>&1; rm -rf "$tmp"' EXIT
(cd "$root" && CGO_ENABLED=0 go build -o "$tmp/testudo" ./cmd/testudo)
chmod -R a+rX "$tmp"
docker rm -f "$name" >/dev/null 2>&1 || true
docker run -d --name "$name" --privileged -p "127.0.0.1:$port:$port" -v "$tmp:/t:ro" testudo-netns:12 \
	/t/testudo web --listen "0.0.0.0:$port" --storage /var/lib/testudo --db /var/lib/testudo/testudo.db --allow-netops-write >/dev/null
docker exec "$name" sh -c 'apt-get update -qq >/dev/null 2>&1 && DEBIAN_FRONTEND=noninteractive apt-get install -y -qq eapoltest scep samba winbind >/dev/null 2>&1'
# PEAP: a standalone Samba (its own domain is the NetBIOS name) with one
# user, smbd for the local logons and winbind for ntlm_auth.
docker exec "$name" sh -c 'printf "[global]\nworkgroup = TESTUDO\nnetbios name = NACTEST\nsecurity = user\npassdb backend = tdbsam\nntlm auth = mschapv2-and-ntlmv2-only\n" >/etc/samba/smb.conf &&
	useradd -M alice && printf "Secret-123\nSecret-123\n" | smbpasswd -a -s alice >/dev/null && smbd -D && winbindd -D'
pw=
for i in $(seq 1 30); do
	pw=$(docker logs "$name" 2>&1 | sed -n 's/.*password: \([^ ]*\).*/\1/p' | head -1)
	[ -n "$pw" ] && break
	sleep 1
done
work=$(mktemp -d)
python3 -I "$here/pki-e2e.py" "http://127.0.0.1:$port" "$pw" "$work" "$name"
