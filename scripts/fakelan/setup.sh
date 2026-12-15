#!/usr/bin/env bash
# Builds the fake LAN (Linux, root). See README.md.
#   bridge br0 lives in namespace fl-gw (router, 10.77.0.1)
#   fl-scan 10.77.0.10  the scanner (MAC is whatever the kernel picks)
#   fl-cam  10.77.0.20  camera, Hikvision OUI 00:BC:99
#   fl-prn  10.77.0.30  printer, Hewlett Packard OUI 00:01:E6
#   fl-phn  10.77.0.40  phone, randomized (locally administered) MAC
set -euo pipefail
[ "$(id -u)" = 0 ] || { echo "run as root (sudo $0)"; exit 1; }
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
state=/run/fakelan
bin=${FAKEDEV_BIN:-$state/fakedev}
mkdir -p "$state"

if [ ! -x "$bin" ]; then
  # sudo often drops go from PATH; build beforehand and set FAKEDEV_BIN if this fails.
  (cd "$root" && go build -o "$bin" ./scripts/fakelan/fakedev)
fi

for ns in gw scan cam prn phn; do ip netns add "fl-$ns"; ip -n "fl-$ns" link set lo up; done

ip -n fl-gw link add br0 type bridge
ip -n fl-gw link set br0 type bridge mcast_snooping 0
ip -n fl-gw addr add 10.77.0.1/24 dev br0
ip -n fl-gw link set br0 up

# attach <ns> <ifname> <ip or -> <mac or ->
attach() {
  local ns=$1 ifn=$2 addr=$3 mac=$4
  ip link add "b-$ns" type veth peer name "$ifn" netns "fl-$ns"
  ip link set "b-$ns" netns fl-gw
  ip -n fl-gw link set "b-$ns" master br0 up
  [ "$mac" = - ] || ip -n "fl-$ns" link set "$ifn" address "$mac"
  ip -n "fl-$ns" addr add "$addr/24" dev "$ifn"
  ip -n "fl-$ns" link set "$ifn" up
  ip -n "fl-$ns" route add default via 10.77.0.1
}
attach scan sc0  10.77.0.10 -
attach cam  cam0 10.77.0.20 00:bc:99:11:22:33
attach prn  prn0 10.77.0.30 00:01:e6:44:55:66
attach phn  phn0 10.77.0.40 da:a1:19:77:88:99   # first octet 0xda has the local bit (0x02) set

start() { # <ns> <pidname> args...
  local ns=$1 name=$2; shift 2
  ip netns exec "fl-$ns" "$bin" "$@" >"$state/$name.log" 2>&1 &
  echo $! >"$state/$name.pid"
}
start gw  router -role router  -ip 10.77.0.1
start cam camera -role camera  -ip 10.77.0.20 -iface cam0
start prn printer -role printer -ip 10.77.0.30 -iface prn0
# The phone runs nothing: a real phone has no open ports, it only answers ARP.
sleep 1
echo "fake LAN up: 10.77.0.0/24, scan from namespace fl-scan (interface sc0)"
