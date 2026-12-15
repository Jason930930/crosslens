#!/usr/bin/env bash
# Deploys the CrossLens realm under your own address namespace:
#   gno.land/r/<your address>/crosslens
#
# Usage: scripts/deploy.sh <onyx|mainnet|local> <gnokey key name> [--broadcast]
#
# Without --broadcast it only simulates, which is free. gnokey asks for your
# key password itself; this script never sees it.
set -euo pipefail

network=${1:-} key=${2:-} mode=${3:-}
case "$network" in
  onyx)    remote=https://rpc.onyx.testnets.gno.land:443 chain=onyx-1    web=https://onyx.testnets.gno.land ;;
  mainnet) remote=https://rpc.gno.land:443               chain=gnoland-1 web=https://gno.land ;;
  local)   remote=tcp://127.0.0.1:26657                  chain=dev       web=http://127.0.0.1:8888 ;;
  *) sed -n '2,9p' "$0" | sed 's/^# \{0,1\}//'; exit 2 ;;
esac
[ -n "$key" ] || { echo "missing gnokey key name" >&2; exit 2; }
case "$mode" in
  "")          simulate=only ;;
  --broadcast) simulate=test ;;
  *) echo "unknown option $mode" >&2; exit 2 ;;
esac

addr=$(gnokey list | awk -v k="$key" '$2 == k { if (match($0, /addr: g1[a-z0-9]+/)) print substr($0, RSTART+6, RLENGTH-6) }')
[ -n "$addr" ] || { echo "no key named '$key' in gnokey; run: gnokey add $key" >&2; exit 1; }
path=gno.land/r/$addr/crosslens

src=$(cd "$(dirname "$0")/../gno/r/crosslens" && pwd)
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
cp "$src"/*.gno "$src"/gnomod.toml "$stage"
sed -i.bak "s#/r/crosslens/crosslens#/r/$addr/crosslens#g" "$stage"/*.gno "$stage"/gnomod.toml
rm -f "$stage"/*.bak

echo "Testing $path"
(cd "$stage" && gno test .)

[ "$mode" = --broadcast ] && verb=Deploying || verb=Simulating
echo "$verb $path on $chain"
gnokey maketx addpkg \
  -pkgpath "$path" -pkgdir "$stage" \
  -gas-fee "${GAS_FEE:-100000ugnot}" -gas-wanted "${GAS_WANTED:-60000000}" \
  -max-deposit "${MAX_DEPOSIT:-10000000ugnot}" \
  -remote "$remote" -chainid "$chain" -simulate "$simulate" \
  ${GNOKEY_ARGS:-} "$key"

if [ "$mode" = --broadcast ]; then
  echo
  echo "gnoweb link:  $web/r/$addr/crosslens"
  echo "Realm path:   $path"
else
  echo
  echo "Simulation only, nothing was sent. Add --broadcast to deploy."
fi
