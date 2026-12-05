# Testing the image on a Protectli Vault FW6D

The first build and the first box. Each step says what to expect; write
down what differs, and paste the output of `testudo-box-check` (it runs on
the box) into the report at the end.

You need: the FW6D, a monitor and keyboard (HDMI/VGA, USB), a laptop, two
Ethernet cables, a USB stick of 8 GB or more for the installer, and for
the uplink either a router that
hands out addresses by DHCP or a DSL/fibre line with its PPPoE login.

## 1. Build the image (on your machine)

mkosi 25 or newer (the current release is v27.1), and Debian's archive
keyring, which mkosi checks its Debian tools tree with (Ubuntu installs it
only on request: `sudo apt install debian-archive-keyring`). The mkosi
packages of Debian 12 and older Ubuntu releases are too old; take it from
git:

```sh
git clone https://github.com/systemd/mkosi ~/src/mkosi
git -C ~/src/mkosi checkout v27.1
ln -sf ~/src/mkosi/bin/mkosi ~/.local/bin/mkosi
mkosi --version
```

Then, in the repository:

```sh
ROOT_SSH_KEY=~/.ssh/id_ed25519.pub scripts/build-appliance.sh
# dist/appliance/testudo-fw6d_<version>.raw.zst
# dist/appliance/testudo-fw6d-installer_<version>.raw   (the installer stick)
```

root's password is `testudo`; the first login as root asks for a new
one. `ROOT_PASSWORD='…'` sets another password that is kept as it is; a
key in `ROOT_SSH_KEY` lets root in over SSH (SSH takes no root password).

It builds the Testudo package and Testudo's FreeRADIUS for Debian 13 in
docker, then the image in mkosi's tools tree (downloaded on the first run).
It builds as yourself where it can. On a kernel that keeps capabilities
from unprivileged user namespaces (Ubuntu's kernels:
`kernel.apparmor_restrict_unprivileged_userns = 1`), mkosi stops with
"prctl: Operation not permitted"; the script sees the setting and runs
mkosi with `sudo` (it asks for your password) and hands the result back
to you. `MKOSI='…'` chooses yourself how mkosi runs.

**Expect:** the `.raw.zst` file, roughly 1 to 2 GB packed, and the
installer stick's `.raw`, about 1.5 GB.

## 2. Put it on the box

**Secure Boot off first.** The image's boot loader and kernel are not
signed yet, so a FW6D with Secure Boot on stops with "invalid signature".
In the firmware setup (Del at power-on): Security › Secure Boot ›
**Secure Boot: Disabled** (on some firmware versions it is under Boot),
then Save & Exit. Signed boot is a later change.

Write the installer stick (`dist/appliance/testudo-fw6d-installer_<version>.raw`,
README.md "Installing on a box") and boot the FW6D from it (F11 or Esc
for the boot menu, depending on the firmware). Nothing to type: the
installer starts on the screen, shows the internal disk (the mSATA or
2.5" SSD, not the stick) with what is on it now, and writes the image
after a 10 s countdown.

**Expect:** the image written and "OK: ... bytes as in the image", a boot
entry "Testudo", then a restart into the box after 10 s. The stick may
stay in or come out; an old system's LVM or swap on the SSD does not stop
it.

**Then:** systemd-boot, then a quiet boot (no kernel or service lines
on the screen), then within about a minute the **setup console** over the
whole screen (no login prompt): "Testudo <version>", the Web UI's address
`https://192.168.1.1:8443`, a **setup code** `XXXX-XXXX-XXXX` and six
ports `port1` to `port6`; a port with a cable shows `up`, one without
`down` (`off` only if it was never brought up). Something written over
the screen is gone after `r` or within 30 s.

**If it says "Testudo is not answering"** for more than a minute, it
names the state of `testudo.service` (starting, failed). Alt+F2, root,
then `journalctl -u testudo -b | tail -50` says why; send that output.

## 3. Which socket is which

On the console, choose each port (up/down) and press **b**: its LEDs
blink for 10 s. Note which socket on the case blinks.

**Expect:** port1 is the leftmost socket (or the one labelled 1/WAN), up
to port6. When the order differs, the `.link` files
(`mkosi.extra/usr/lib/systemd/network/10-fw6d-port*.link`) need the other
PCI paths: `testudo-port-map` (as root, see 4.) prints each name with its
path.

## 4. The box on its own

Alt+F2 gives a login prompt: root with the password `testudo`.

**Expect:** it asks for the current password and a new one right away
(with `ROOT_PASSWORD` from the build: no question). Alt+F1 goes back to
the console. Later, from the laptop on port2: `ssh root@192.168.1.1` with
the key of `ROOT_SSH_KEY`.

```sh
testudo-box-check
```

**Expect:** every line PASS or INFO, except the uplink (no cable yet).

## 5. The first administrator

Laptop on **port2**. It gets an address `192.168.1.1xx` by DHCP. Open
`https://192.168.1.1:8443` (accept the self-signed certificate).

**Expect:** "Set up this Testudo". Type a wrong code once (refused, "It is
on the box's screen"), then the code from the console, your name and a
password of 10 characters or more. You are signed in, and the
**First setup** wizard opens by itself. The console no longer shows a
setup code.

## 6. The uplink

Cable from your router (or modem) to **port1**.

- **Behind a FRITZ!Box** (or another home router; the default): the
  console shows *Uplink port1 192.168.178.x from 192.168.178.1
  (FRITZ!Box)*. In the wizard, "Behind a home router", IPv6 "Yes", and
  the router's settings from the step *In front*, then create and apply
  and **confirm** within 60 s. With the FRITZ!Box's prefix setting on,
  the laptop gets an IPv6 address on the LAN within a minute
  (`ip -6 addr`), and `ping -6 debian.org` answers.
- **A router on 192.168.1.0/24:** the console shows the clash in bold
  under *Uplink* with a free network; the wizard stops at *Details*.
  Change port2 with key a, then run the wizard again.
- **DHCP straight from a cable modem:** "By DHCP straight from the
  provider", Next until the end. Nothing to change when port1 already
  asks by DHCP: close the wizard.
- **PPPoE** (if you have the line): "PPPoE", user name and password from
  the provider; VLAN 7 for Deutsche Telekom when the modem does not tag.
  Create and apply, then **confirm** in the bar at the top within 60 s.

**Expect:** the console shows an address on port1 (or ppp0); from the
laptop `ping 9.9.9.9` and `ping debian.org` answer; a web page loads.

## 7. Management only from the LAN

From a machine on the uplink's side (your router's network), try the
box's uplink address:

```sh
curl -k --max-time 5 https://<uplink address>:8443/login   # must time out
ssh <uplink address>                                        # must time out
```

**Expect:** both time out; from the laptop on port2 both work.

## 8. The console's keys

- **a** on port2, type `192.168.20.1/24`, Enter. **Expect:** the line
  shows the new address; the laptop gets `192.168.20.1xx` after
  reconnecting the cable (or renewing its lease); the Web UI is at
  `https://192.168.20.1:8443`. (Not `192.168.50.0/24`: that is the
  Wi-Fi zone's.) Set it back the same way if you like.
- **h**: a name of your own (say `breakglass`) and a password twice.
  **Expect:** the console lists it under Break-glass; from the laptop,
  `ssh breakglass@192.168.1.1` works, and so does signing in to the Web
  UI with that name and password (as an administrator, through PAM).
  From the uplink's side SSH times out (step 7).
- **p**, then **y**. **Expect:** a new password for `testudo`, shown once.
  (The appliance has no user `testudo` until then: this makes one, as an
  administrator.)

## 9. Wi-Fi (a box with the card)

Skip this on a box without a Wi-Fi card. With it, `testudo-box-check`
has a `== wifi` section and the console lists `wifi0` in the zone wifi.

In first setup (step 6), leave **Set up a Wi-Fi network now** selected,
give a network name you have never used on your phone, a passphrase of
12 characters or more and your country; finish and confirm. Then, with
a phone:

- join the network. **Expect:** it joins and gets `192.168.50.1xx`;
  a web page loads.
- open `https://192.168.50.1:8443` and `https://192.168.1.1:8443`.
  **Expect:** both time out: the console answers from the LAN only.
- ping the laptop on port2. **Expect:** no answer: Wi-Fi does not reach
  the LAN.

As root (4.): `systemctl status testudo-hostapd@wifi0` is active, and
`grep -c passphrase /var/lib/testudo/wifi/wifi0.hostapd.conf` counts 1
in a file only root can read (`ls -l`).

## 10. After a restart

Reboot the box (`systemctl reboot`, or the power button).

**Expect:** the console again, without a setup code; the uplink, the
LAN and the Wi-Fi network (step 9) as you left them; signing in with
your user works; the change history
in the Web UI shows the first administrator, the first setup and your
changes, and **no** second factory network. Then, as root (4.):

```sh
testudo-box-check
```

**Expect:** every line PASS or INFO.

## 11. Factory reset (optional, last)

```sh
systemd-repart --factory-reset=yes && systemctl reboot
```

**Expect:** the state partition is made new: a new setup code on the
console, the factory network again, your users gone.

## Report

Please send back:

1. the output of `testudo-box-check` (steps 4 and 10);
2. which socket blinked for which port (step 3);
3. every step whose result differed from **Expect**, with what you saw
   (a photo of the console is fine).
