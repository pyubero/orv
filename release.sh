#!/bin/sh
# Builds the files of a release into dist/. It publishes nothing.
# Steps: commit, tag (git tag v0.1.0), run this, push the tag, upload dist/*.
set -eu
cd "$(dirname "$0")"

fail() { echo "release: $1" >&2; exit 1; }

[ -z "$(git status --porcelain)" ] || fail "there are uncommitted changes"
tag=$(git describe --exact-match --tags --match 'v*' 2>/dev/null) || fail "this commit has no version tag"
[ ! -e dist ] || fail "dist/ is still there; delete it first"

go vet ./...
go test ./...

mkdir dist
for arch in amd64 arm64; do
	work=$(mktemp -d)
	CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -ldflags='-s -w' -o "$work/orv" ./cmd/orv
	# Go takes the version from the tag. A mismatch means the build can't be trusted.
	go version -m "$work/orv" | grep -q "github.com/pyubero/orv	$tag	*$" || fail "the $arch build doesn't say it is $tag"
	cp LICENSE README.md "$work"
	# Fixed names and times, so that the same commit gives the same file.
	tar -C "$work" --sort=name --owner=0 --group=0 --numeric-owner --mode=u=rwX,go=rX \
		--mtime="@$(git log -1 --format=%ct)" --use-compress-program='gzip -n' \
		-cf "$PWD/dist/orv-linux-$arch.tar.gz" LICENSE README.md orv
	rm -r "$work"
done
(cd dist && sha256sum orv-linux-*.tar.gz >SHA256SUMS)
echo "Built $tag:"
cat dist/SHA256SUMS
