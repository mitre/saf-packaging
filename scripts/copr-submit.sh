#!/usr/bin/env bash
set -euo pipefail

SCRIPT_NAME="$(basename "$0")"
DEFAULT_CHROOTS="epel-8-x86_64,epel-8-aarch64,epel-9-x86_64,epel-9-aarch64"

usage() {
    cat <<EOF
Usage: $SCRIPT_NAME --project PROJECT --srpm FILE [--chroots LIST]

Submit an SRPM to Fedora COPR for building.

Options:
  --project PROJECT   COPR project (e.g., @mitre/saf)
  --srpm FILE         Path to the .src.rpm file
  --chroots LIST      Comma-separated chroot list
                      (default: ${DEFAULT_CHROOTS})
  -h, --help          Show this help message

Exit codes:
  0  Build succeeded
  1  Error or build failed
EOF
    exit "${1:-0}"
}

PROJECT=""
SRPM=""
CHROOTS="$DEFAULT_CHROOTS"

while [[ $# -gt 0 ]]; do
    case "$1" in
        --project) PROJECT="$2"; shift 2 ;;
        --srpm)    SRPM="$2"; shift 2 ;;
        --chroots) CHROOTS="$2"; shift 2 ;;
        -h|--help) usage 0 ;;
        *)         echo "Error: unknown option '$1'" >&2; usage 1 ;;
    esac
done

if [[ -z "$PROJECT" || -z "$SRPM" ]]; then
    echo "Error: --project and --srpm are required" >&2
    usage 1
fi

if [[ ! -f "$SRPM" ]]; then
    echo "Error: SRPM file '$SRPM' does not exist" >&2
    exit 1
fi

if ! command -v copr-cli &>/dev/null; then
    echo "Error: copr-cli is not installed" >&2
    echo "Install with: dnf install copr-cli  (or pip install copr-cli)" >&2
    exit 1
fi

# Build chroot arguments
IFS=',' read -ra CHROOT_LIST <<< "$CHROOTS"
CHROOT_ARGS=()
for chroot in "${CHROOT_LIST[@]}"; do
    CHROOT_ARGS+=(-r "$chroot")
done

echo "Submitting to COPR project: ${PROJECT}"
echo "SRPM: ${SRPM}"
echo "Chroots: ${CHROOTS}"
echo ""

# Submit and wait for completion
copr-cli build "$PROJECT" "$SRPM" \
    "${CHROOT_ARGS[@]}" \
    --nowait=off

BUILD_STATUS=$?

if [[ $BUILD_STATUS -eq 0 ]]; then
    echo "Build completed successfully."
else
    echo "Build failed with exit code ${BUILD_STATUS}." >&2
    exit 1
fi
