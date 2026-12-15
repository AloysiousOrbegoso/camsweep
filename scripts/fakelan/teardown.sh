#!/usr/bin/env bash
# Removes everything setup.sh made. Safe to run twice.
[ "$(id -u)" = 0 ] || { echo "run as root (sudo $0)"; exit 1; }
state=/run/fakelan
for f in "$state"/*.pid; do [ -e "$f" ] && kill "$(cat "$f")" 2>/dev/null; done
rm -rf "$state"/*.pid "$state"/*.log
for ns in scan cam prn phn gw; do ip netns del "fl-$ns" 2>/dev/null; done
echo "fake LAN removed"
