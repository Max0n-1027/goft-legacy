#!/usr/bin/env bash
#
# Build goft for 32-bit Windows 7.
#
#   ./build-win7.sh          # build/windows/386/goft.exe
#   ./build-win7.sh --tests  # and build/goft-win7-tests.zip, to run on Windows 7
#
# Go itself stopped supporting Windows 7 with 1.21: what it builds ends as soon
# as it starts there. This uses go-legacy-win7, a fork that keeps the support,
# and leaves the Go installed on this machine alone.
#
# The fork is downloaded once, checked against the SHA-256 below and unpacked
# under .toolchain/.
#
# Environment:
#   GOROOT_WIN7  a go-legacy-win7 that is already unpacked, used instead of
#                downloading one; needed on anything but linux/amd64
#   VERSION, LDFLAGS and SOURCE_DATE_EPOCH mean what they do to build.sh

set -euo pipefail

readonly FORK_VERSION=1.26.12-1
readonly FORK_SHA256=bdcc665766f3a53ab436b415bbdd4e07c968cf5d69235a7abf3618188761e702
readonly FORK_ARCHIVE=go-legacy-win7-$FORK_VERSION.linux_amd64.tar.gz
readonly FORK_URL=https://github.com/thongtech/go-legacy-win7/releases/download/v$FORK_VERSION/$FORK_ARCHIVE

usage() {
    awk 'NR < 3 { next } !/^#/ { exit } { sub(/^# ?/, ""); print }' "$0"
    exit "${1:-0}"
}

die() {
    printf '%s\n' "$*" >&2
    exit 1
}

# fetch_fork unpacks the fork into $1. It is unpacked beside its final place and
# moved there last, so that an interrupted run leaves nothing that looks whole.
fetch_fork() {
    local dest=$1 tmp
    [ "$(uname -s)/$(uname -m)" = Linux/x86_64 ] ||
        die "unpack go-legacy-win7 $FORK_VERSION for this machine and name it in GOROOT_WIN7"

    mkdir -p "$(dirname "$dest")"
    tmp=$(mktemp -d "$(dirname "$dest")/fetch.XXXXXX")
    trap 'rm -rf "$tmp"' EXIT
    printf 'downloading %s\n' "$FORK_URL"
    curl -fsSL -o "$tmp/$FORK_ARCHIVE" "$FORK_URL"
    printf '%s  %s\n' "$FORK_SHA256" "$tmp/$FORK_ARCHIVE" | sha256sum -c --quiet - ||
        die "$FORK_ARCHIVE is not the file this script expects"
    tar -xzf "$tmp/$FORK_ARCHIVE" -C "$tmp"
    mv "$tmp/go-legacy-win7" "$dest"
    rm -rf "$tmp"
    trap - EXIT
}

# package_tests builds the tests of every package into a copy of the repository,
# since some of them read the documentation and the sources, and packs it with a
# batch file that runs them all.
package_tests() {
    local name=goft-win7-tests
    local stage=build/$name
    rm -rf "$stage" "$stage.zip"
    mkdir -p "$stage"
    git ls-files -z --cached --others --exclude-standard | tar --null -T - -cf - | tar -xf - -C "$stage"

    # One build of everything lets the packages share what they have in common.
    mkdir -p "$stage/.bin"
    CGO_ENABLED=0 GOOS=windows GOARCH=386 go test -c -o "$stage/.bin/" ./...

    {
        printf '@echo off\r\n'
        printf 'rem Runs the tests of goft and keeps what they print in results.txt.\r\n'
        printf 'cd /d "%%~dp0"\r\n'
        printf 'ver > results.txt\r\n'
        local pkg exe
        while IFS= read -r pkg; do
            exe=$(basename "$pkg").test.exe
            [ -f "$stage/.bin/$exe" ] || continue
            mv "$stage/.bin/$exe" "$stage/$pkg/$exe"
            printf 'echo %s\r\n' "$pkg"
            printf 'echo == %s >> results.txt\r\n' "$pkg"
            printf 'pushd %s\r\n' "${pkg//\//\\}"
            printf '%s -test.v >> "%%~dp0results.txt" 2>&1\r\n' "$exe"
            printf 'if errorlevel 1 echo    FAILED\r\n'
            printf 'popd\r\n'
        done < <(go list -f '{{.Dir}}' ./... | sed "s|^$PWD/\{0,1\}||" | grep .)
        printf 'echo The details are in results.txt.\r\n'
        printf 'pause\r\n'
    } >"$stage/run-tests.bat"
    rmdir "$stage/.bin" || die "two packages have tests of the same name"

    (cd build && python3 -m zipfile -c "$name.zip" "$name")
    rm -rf "$stage"
    printf '%-22s %8s  %s\n' tests "$(du -h "$stage.zip" | cut -f1)" "$stage.zip"
}

main() {
    local tests=
    case "${1:-}" in
        -h | --help) usage 0 ;;
        --tests) tests=1 ;;
        '') ;;
        *) usage 2 >&2 ;;
    esac

    cd "$(dirname "$0")"

    local goroot=${GOROOT_WIN7:-$PWD/.toolchain/go-legacy-win7-$FORK_VERSION}
    [ -n "${GOROOT_WIN7:-}" ] || [ -d "$goroot" ] || fetch_fork "$goroot"

    # The fork calls itself by the same version as the Go it is made from, so
    # what tells them apart is the fallback Windows 7 needs in order to start.
    grep -qs RtlGenRandom "$goroot/src/runtime/os_windows.go" ||
        die "$goroot is not a go-legacy-win7"

    # GOTOOLCHAIN=local keeps the go command from fetching an official Go to
    # build with, which it otherwise does when go.mod asks for a later one.
    unset GOROOT
    export PATH="$goroot/bin:$PATH" GOTOOLCHAIN=local

    ./build.sh windows/386
    [ -z "$tests" ] || package_tests
}

main "$@"
