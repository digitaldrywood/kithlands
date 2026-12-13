#!/bin/bash
# Compress a staged browser asset. The engine rarely changes, so pay for
# high compression once per engine binary. Never trust a cached encoding
# until decoding reproduces the uncompressed file.
set -euo pipefail
asset=$1
if [[ "$asset" != *.wasm ]]; then
  exec brotli -q 9 -c "$asset"
fi
cache=$(dirname "$asset")/../../expedition-engine
mkdir -p "$cache"
digest=$(shasum -a 256 "$asset" | cut -d ' ' -f 1)
encoded="$cache/$digest.q11.br"
if [[ ! -f "$encoded" ]] || ! brotli -d -c "$encoded" | cmp -s - "$asset"; then
  tmp=$(mktemp "$cache/engine.XXXXXXXX")
  trap 'rm -f "$tmp"' EXIT
  brotli -q 11 -c "$asset" > "$tmp"
  brotli -d -c "$tmp" | cmp -s - "$asset"
  mv "$tmp" "$encoded"
fi
cat "$encoded"
