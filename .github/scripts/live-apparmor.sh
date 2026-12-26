#!/usr/bin/env bash
# Checks oku setup --sandbox on an Ubuntu host with sudo. OKU is the oku binary.
set -euo pipefail

check() {
  if "${@:2}"; then echo "ok: B643: $1"; else echo "FAIL: B643: $1"; exit 1; fi
}

home=$(mktemp -d)
export HOME=$home XDG_CONFIG_HOME=$home/config XDG_DATA_HOME=$home/data XDG_CACHE_HOME=$home/cache
mkdir -p "$home/bin"
cp "$OKU" "$home/bin/oku"
cp "$OKU" "$home/bin/other"
oku=$home/bin/oku

sudo sysctl -q -w kernel.apparmor_restrict_unprivileged_userns=1
check "AppArmor blocks the sandbox first" bash -c "! '$oku' sandbox-init check 2>/dev/null"

sudo tee /etc/apparmor.d/oku >/dev/null <<<'# a profile of someone else'
check "a profile that oku did not write stays" bash -c "! '$oku' setup --sandbox --yes 2>/dev/null && grep -q someone /etc/apparmor.d/oku"
sudo rm /etc/apparmor.d/oku

"$oku" setup --sandbox --yes
check "oku can sandbox" "$oku" sandbox-init check
check "another program still cannot" bash -c "! '$home/bin/other' sandbox-init check 2>/dev/null"
check "a second setup changes nothing" bash -c "'$oku' setup --sandbox --yes | grep -q already"

"$oku" self uninstall --yes --system
check "uninstall removes the profile" bash -c "! test -e /etc/apparmor.d/oku && ! sudo grep -q '^oku ' /sys/kernel/security/apparmor/profiles"
rm -rf "$home"
