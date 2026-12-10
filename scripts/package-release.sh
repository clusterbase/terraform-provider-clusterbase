#!/usr/bin/env bash
set -euo pipefail
version=${1:?supply a semantic version without the v prefix}
output=${2:?supply a new output directory}
mkdir "$output"
output=$(cd "$output" && pwd)
work=$(mktemp -d)
trap 'rm -r "$work"' EXIT
prefix="terraform-provider-clusterbase_${version}"
for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  os=${target%/*}
  arch=${target#*/}
  binary="terraform-provider-clusterbase_v${version}"
  if [[ $os == windows ]]; then binary+=.exe; fi
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -buildvcs=false \
    -ldflags="-s -w -X github.com/clusterbase/terraform-provider-clusterbase/internal/provider.version=$version" \
    -o "$work/$binary" .
  (cd "$work" && zip -q "$output/${prefix}_${os}_${arch}.zip" "$binary")
done
cp terraform-registry-manifest.json "$output/${prefix}_manifest.json"
(cd "$output" && sha256sum *.zip *_manifest.json > "${prefix}_SHA256SUMS")
