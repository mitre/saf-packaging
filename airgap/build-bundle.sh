#!/usr/bin/env bash
# build-bundle.sh - Build air-gap installation bundle for SAF tools
#
# Creates a self-contained tarball with all RPMs, yum metadata,
# and repo configuration for disconnected (air-gapped) installations.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
DATE="$(date +%Y%m%d)"

usage() {
    cat <<EOF
Usage: $(basename "$0") --rpm-dir DIR --output-dir DIR --el-version VER --arch ARCH

Options:
  --rpm-dir DIR       Directory containing RPMs to bundle (required)
  --output-dir DIR    Output directory for the tarball (required)
  --el-version VER    Enterprise Linux version: 8 or 9 (required)
  --arch ARCH         Architecture: x86_64 or aarch64 (required)
  -h, --help          Show this help message

Example:
  $(basename "$0") --rpm-dir ./rpms --output-dir ./dist --el-version 9 --arch x86_64
EOF
    exit "${1:-0}"
}

RPM_DIR=""
OUTPUT_DIR=""
EL_VERSION=""
ARCH=""

while [[ $# -gt 0 ]]; do
    case "$1" in
        --rpm-dir)    RPM_DIR="$2"; shift 2 ;;
        --output-dir) OUTPUT_DIR="$2"; shift 2 ;;
        --el-version) EL_VERSION="$2"; shift 2 ;;
        --arch)       ARCH="$2"; shift 2 ;;
        -h|--help)    usage 0 ;;
        *)            echo "Error: Unknown option: $1" >&2; usage 1 ;;
    esac
done

# Validate required arguments
for var in RPM_DIR OUTPUT_DIR EL_VERSION ARCH; do
    if [[ -z "${!var}" ]]; then
        echo "Error: --$(echo "${var}" | tr '[:upper:]' '[:lower:]' | tr '_' '-') is required" >&2
        usage 1
    fi
done

if [[ "${EL_VERSION}" != "8" && "${EL_VERSION}" != "9" ]]; then
    echo "Error: --el-version must be 8 or 9" >&2
    exit 1
fi

if [[ "${ARCH}" != "x86_64" && "${ARCH}" != "aarch64" ]]; then
    echo "Error: --arch must be x86_64 or aarch64" >&2
    exit 1
fi

if [[ ! -d "${RPM_DIR}" ]]; then
    echo "Error: RPM directory does not exist: ${RPM_DIR}" >&2
    exit 1
fi

RPM_COUNT="$(find "${RPM_DIR}" -name '*.rpm' | wc -l)"
if [[ "${RPM_COUNT}" -eq 0 ]]; then
    echo "Error: No RPM files found in ${RPM_DIR}" >&2
    exit 1
fi

GPG_KEY="${REPO_ROOT}/keys/RPM-GPG-KEY-SAF-MITRE"
if [[ ! -f "${GPG_KEY}" ]]; then
    echo "Error: GPG key not found: ${GPG_KEY}" >&2
    exit 1
fi

# Check for createrepo_c
if ! command -v createrepo_c &>/dev/null; then
    echo "Error: createrepo_c is not installed. Install with: dnf install createrepo_c" >&2
    exit 1
fi

BUNDLE_NAME="saf-airgap-el${EL_VERSION}-${ARCH}-${DATE}"
TMPDIR="$(mktemp -d)"
trap 'rm -rf "${TMPDIR}"' EXIT

STAGE="${TMPDIR}/${BUNDLE_NAME}"
mkdir -p "${STAGE}/packages"

echo "Copying RPMs from ${RPM_DIR}..."
cp "${RPM_DIR}"/*.rpm "${STAGE}/packages/"

echo "Copying GPG public key..."
cp "${GPG_KEY}" "${STAGE}/RPM-GPG-KEY-SAF-MITRE"

echo "Generating yum repository metadata..."
createrepo_c "${STAGE}/packages/"

echo "Generating local repo configuration..."
cat > "${STAGE}/saf-local.repo" <<'REPO'
[saf-mitre-local]
name=MITRE SAF Tools (local air-gap repo)
baseurl=file:///opt/saf-repo/packages
type=rpm-md
gpgcheck=1
gpgkey=file:///opt/saf-repo/RPM-GPG-KEY-SAF-MITRE
enabled=1
REPO

mkdir -p "${OUTPUT_DIR}"
TARBALL="${OUTPUT_DIR}/${BUNDLE_NAME}.tar.gz"

echo "Creating tarball: ${TARBALL}"
tar -czf "${TARBALL}" -C "${TMPDIR}" "${BUNDLE_NAME}"

echo ""
echo "Bundle created: ${TARBALL}"
echo "  RPMs included: ${RPM_COUNT}"
echo "  Target: EL${EL_VERSION} ${ARCH}"
echo ""
echo "To install on disconnected system:"
echo "  1. Copy tarball to target host"
echo "  2. tar -xzf ${BUNDLE_NAME}.tar.gz -C /opt/saf-repo --strip-components=1"
echo "  3. cp /opt/saf-repo/saf-local.repo /etc/yum.repos.d/"
echo "  4. rpm --import /opt/saf-repo/RPM-GPG-KEY-SAF-MITRE"
echo "  5. dnf install heimdall-server"
