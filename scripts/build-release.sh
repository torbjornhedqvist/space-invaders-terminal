#!/usr/bin/env bash
# Build the release archives for one version into dist/.
#
#   scripts/build-release.sh v0.1.0
#
# Produces space-invaders-<version>-linux-<arch>.tar.gz for amd64 and arm64
# (each with the binary, the space-invaders-smooth launcher, config.example.yaml,
# README.md, LICENSE and the README's screenshot) and SHA256SUMS. Used by the release workflow;
# it can be run locally to check the result.
set -euo pipefail

version="${1:?usage: $0 <version, e.g. v0.1.0>}"
case "$version" in
v[0-9]*.[0-9]*.[0-9]*) ;;
*) echo "version must look like v1.2.3, got '$version'" >&2; exit 2 ;;
esac

cd "$(dirname "$0")/.."
rm -rf dist
mkdir -p dist

for arch in amd64 arm64; do
	name="space-invaders-${version}-linux-${arch}"
	stage="dist/${name}"
	mkdir -p "$stage"
	# Static, reproducible, no local paths in the binary; version via -X.
	CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath \
		-ldflags "-s -w -X main.version=${version}" \
		-o "${stage}/space-invaders" ./cmd/space-invaders
	cp README.md LICENSE config.example.yaml scripts/space-invaders-smooth "$stage/"
	mkdir -p "$stage/docs"
	cp docs/screenshot.png "$stage/docs/" # the README embeds it
	tar -C dist -czf "dist/${name}.tar.gz" --owner=0 --group=0 --numeric-owner "$name"
	rm -rf "$stage"
done

(cd dist && sha256sum ./*.tar.gz > SHA256SUMS)
ls -l dist
