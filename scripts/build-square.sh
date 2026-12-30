#!/usr/bin/env bash
set -euo pipefail

version=${1:?Usage: make build.square VERSION=v1.1.1-square.1}
shift
if [[ ! $version =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)-square\.(0|[1-9][0-9]*)$ ]]; then
    echo "Expected vMAJOR.MINOR.PATCH-square.N" >&2
    exit 1
fi
if (( $# == 0 )); then
    set -- amd64 arm64
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/context"
cp cluster/images/provider-upjet-bunnynet/{Dockerfile,terraformrc.hcl} "$work/context/"
for arch in "$@"; do
    [[ $arch == amd64 || $arch == arm64 ]] || exit 1
    platform=linux_$arch
    bin="$work/context/bin/$platform"
    mkdir -p "$bin"
    CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath \
        -ldflags "-X github.com/wildbitca/provider-upjet-bunnynet/internal/version.Version=$version -s -w" \
        -o "$bin/" ./cmd/provider/config ./cmd/provider/cdn
    for group in config cdn; do
        docker buildx build --platform "linux/$arch" \
            --build-arg "SUBPACKAGE=$group" \
            --build-arg OPENTOFU_VERSION \
            --build-arg TERRAFORM_PROVIDER_SOURCE \
            --build-arg TERRAFORM_PROVIDER_VERSION \
            --build-arg TERRAFORM_PROVIDER_DOWNLOAD_NAME \
            --build-arg TERRAFORM_PROVIDER_DOWNLOAD_URL_PREFIX \
            --build-arg TERRAFORM_NATIVE_PROVIDER_BINARY \
            --label org.opencontainers.image.source=https://github.com/Square-KR/provider-upjet-bunnynet \
            --output "type=docker,dest=$work/runtime.tar" "$work/context"
        RUNTIME_TARBALL="$work/runtime.tar" ./scripts/build-family.sh \
            "$group" "$version" _output/square crossplane local "$arch" "$platform"
    done
done
