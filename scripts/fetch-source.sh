#!/usr/bin/env bash
set -euo pipefail

SCRIPT_NAME="$(basename "$0")"

usage() {
    cat <<EOF
Usage: $SCRIPT_NAME --package NAME --version VERSION [--output-dir DIR]

Download upstream source tarball from a GitHub release.

Options:
  --package NAME      Package name (heimdall-server, vulcan, saf-cli)
  --version VERSION   Release version (e.g., 2.12.6)
  --output-dir DIR    Directory to place the tarball (default: current directory)
  -h, --help          Show this help message

Supported packages:
  heimdall-server  ->  mitre/heimdall2
  vulcan           ->  mitre/vulcan
  saf-cli          ->  mitre/saf

Exit codes:
  0  Success
  1  Error
EOF
    exit "${1:-0}"
}

# Map package name to GitHub org/repo
package_to_repo() {
    case "$1" in
        heimdall-server) echo "mitre/heimdall2" ;;
        vulcan)          echo "mitre/vulcan" ;;
        saf-cli)         echo "mitre/saf" ;;
        *)
            echo "Error: unknown package '$1'" >&2
            echo "Supported: heimdall-server, vulcan, saf-cli" >&2
            return 1
            ;;
    esac
}

PACKAGE=""
VERSION=""
OUTPUT_DIR="."

while [[ $# -gt 0 ]]; do
    case "$1" in
        --package)    PACKAGE="$2"; shift 2 ;;
        --version)    VERSION="$2"; shift 2 ;;
        --output-dir) OUTPUT_DIR="$2"; shift 2 ;;
        -h|--help)    usage 0 ;;
        *)            echo "Error: unknown option '$1'" >&2; usage 1 ;;
    esac
done

if [[ -z "$PACKAGE" || -z "$VERSION" ]]; then
    echo "Error: --package and --version are required" >&2
    usage 1
fi

REPO="$(package_to_repo "$PACKAGE")"
TAG="v${VERSION#v}"
TARBALL="${PACKAGE}-${VERSION#v}.tar.gz"

mkdir -p "$OUTPUT_DIR"

echo "Fetching ${REPO} release ${TAG}..."

# Try gh CLI first, fall back to curl
if command -v gh &>/dev/null; then
    echo "Using gh CLI to download source tarball..."
    if gh release download "$TAG" \
        --repo "$REPO" \
        --archive tar.gz \
        --output "${OUTPUT_DIR}/${TARBALL}"; then
        echo "Downloaded: ${OUTPUT_DIR}/${TARBALL}"
        exit 0
    fi
    echo "gh download failed, falling back to curl..." >&2
fi

CURL_URL="https://github.com/${REPO}/archive/refs/tags/${TAG}.tar.gz"
echo "Using curl to download from ${CURL_URL}..."
if curl -fSL -o "${OUTPUT_DIR}/${TARBALL}" "$CURL_URL"; then
    echo "Downloaded: ${OUTPUT_DIR}/${TARBALL}"
    exit 0
fi

echo "Error: failed to download source tarball for ${REPO} ${TAG}" >&2
exit 1
