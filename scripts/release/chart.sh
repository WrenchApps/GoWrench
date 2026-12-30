#!/usr/bin/env bash
set -euo pipefail

image=${1:?Expected Docker tag X.Y or X.Y-rc.N}
destination=${2:?Expected output directory}
if [[ ! $image =~ ^([0-9]+\.[0-9]+)(-rc\.[0-9]+)?$ ]]; then
  echo "Invalid Docker tag: $image" >&2
  exit 1
fi
version="${BASH_REMATCH[1]}.0${BASH_REMATCH[2]}"
mkdir -p "$destination"
helm package charts/gowrench --version "$version" --app-version "$image" --destination "$destination"
archive="$destination/gowrench-$version.tgz"
rendered=$(helm template gateway "$archive")
grep -Fq "image: \"wrenchapps/wrench:$image\"" <<< "$rendered"

if [[ ${3:-} == --publish ]]; then
  registry=oci://ghcr.io/wrenchapps/charts
  tmp=$(mktemp -d)
  trap 'rm -f "$tmp/registry.json" "$tmp/gowrench-$version.tgz"; rmdir "$tmp"' EXIT
  export HELM_REGISTRY_CONFIG="$tmp/registry.json"
  printf '%s' "${GH_TOKEN:?}" | helm registry login ghcr.io -u "${GITHUB_ACTOR:?}" --password-stdin
  helm push "$archive" "$registry"
  helm pull "$registry/gowrench" --version "$version" --destination "$tmp"
  cmp "$archive" "$tmp/gowrench-$version.tgz"
  printf 'Helm · `helm pull %s/gowrench --version %s`\n' "$registry" "$version" >> "$GITHUB_STEP_SUMMARY"
fi
