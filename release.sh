#!/bin/sh
# Builds the files of a release into dist/, from any commit. It publishes nothing.
# Steps for a release: add the version to CHANGELOG.md, commit, tag (git tag v0.1.0), run this, push the tag, upload dist/*.
set -eu
cd "$(dirname "$0")"

fail() { echo "release: $1" >&2; exit 1; }

[ -z "$(git status --porcelain)" ] || fail "there are uncommitted changes"
if version=$(git describe --exact-match --tags --match 'v*' 2>/dev/null); then
	grep -q "^## $version " CHANGELOG.md || fail "CHANGELOG.md has no section for $version"
else
	version=$(git rev-parse --short=12 HEAD)
fi
if [ -e dist ]; then
	printf 'dist/ is already there. Overwrite its files? [y/N] '
	read -r answer || answer=
	case $answer in [yY] | [yY][eE][sS]) ;; *) fail "stopped; dist/ is unchanged" ;; esac
fi

go vet ./...
go test ./...

mkdir -p dist
# Removed first, so that a failed build can't leave old and new files side by side.
rm -f dist/orv-linux-*.tar.gz dist/SHA256SUMS
for arch in amd64 arm64; do
	work=$(mktemp -d)
	CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -ldflags='-s -w' -o "$work/orv" ./cmd/orv
	# Go takes the version from the tag, or without one makes a version that ends in the commit.
	# A mismatch means the build can't be trusted.
	go version -m "$work/orv" | grep -q "github.com/pyubero/orv	.*$version	*$" || fail "the $arch build doesn't say it is $version"
	cp LICENSE README.md "$work"
	# Fixed names and times, so that the same commit gives the same file.
	tar -C "$work" --sort=name --owner=0 --group=0 --numeric-owner --mode=u=rwX,go=rX \
		--mtime="@$(git log -1 --format=%ct)" --use-compress-program='gzip -n' \
		-cf "$PWD/dist/orv-linux-$arch.tar.gz" LICENSE README.md orv
	rm -r "$work"
done
(cd dist && sha256sum orv-linux-*.tar.gz >SHA256SUMS)
echo "Built $version:"
cat dist/SHA256SUMS
