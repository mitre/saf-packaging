#!/usr/bin/env bash
set -euo pipefail

SCRIPT_NAME="$(basename "$0")"

usage() {
    cat <<EOF
Usage: $SCRIPT_NAME --key-id FINGERPRINT --rpm-dir DIR

Sign all RPM files in a directory with a GPG key.

Options:
  --key-id FINGERPRINT   GPG key fingerprint to sign with
  --rpm-dir DIR          Directory containing .rpm files to sign
  -h, --help             Show this help message

Exit codes:
  0  All RPMs signed and verified successfully
  1  Error
EOF
    exit "${1:-0}"
}

KEY_ID=""
RPM_DIR=""

while [[ $# -gt 0 ]]; do
    case "$1" in
        --key-id)  KEY_ID="$2"; shift 2 ;;
        --rpm-dir) RPM_DIR="$2"; shift 2 ;;
        -h|--help) usage 0 ;;
        *)         echo "Error: unknown option '$1'" >&2; usage 1 ;;
    esac
done

if [[ -z "$KEY_ID" || -z "$RPM_DIR" ]]; then
    echo "Error: --key-id and --rpm-dir are required" >&2
    usage 1
fi

if [[ ! -d "$RPM_DIR" ]]; then
    echo "Error: directory '$RPM_DIR' does not exist" >&2
    exit 1
fi

# Collect RPM files
mapfile -t RPM_FILES < <(find "$RPM_DIR" -maxdepth 1 -name '*.rpm' -type f)

if [[ ${#RPM_FILES[@]} -eq 0 ]]; then
    echo "Error: no .rpm files found in '$RPM_DIR'" >&2
    exit 1
fi

echo "Found ${#RPM_FILES[@]} RPM(s) to sign with key ${KEY_ID}"

# Configure RPM macros for signing
export GPG_TTY
GPG_TTY="$(tty 2>/dev/null || true)"

# Sign all RPMs
echo "Signing RPMs..."
rpm --addsign \
    --define "%_gpg_name ${KEY_ID}" \
    "${RPM_FILES[@]}"

echo ""
echo "Verifying signatures..."
FAILED=0
for rpm_file in "${RPM_FILES[@]}"; do
    basename_rpm="$(basename "$rpm_file")"
    if rpm -K "$rpm_file" | grep -q "pgp.*OK"; then
        echo "  OK: ${basename_rpm}"
    else
        echo "  FAIL: ${basename_rpm}" >&2
        FAILED=1
    fi
done

if [[ $FAILED -ne 0 ]]; then
    echo "Error: one or more RPMs failed signature verification" >&2
    exit 1
fi

echo "All RPMs signed and verified successfully."
