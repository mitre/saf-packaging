#!/usr/bin/env bash
# generate-all.sh — Build RPMs for InSpec profiles listed in profiles.yaml
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROFILES_YAML="${SCRIPT_DIR}/profiles.yaml"
SPEC_TEMPLATE="${SCRIPT_DIR}/saf-profile.spec.in"
OUTPUT_DIR="${SCRIPT_DIR}/output"
BUILD_ONE=""

usage() {
    cat <<EOF
Usage: $(basename "$0") [OPTIONS]

Build RPMs for SAF InSpec profiles.

Options:
  --output-dir DIR   Directory for built RPMs (default: ./output)
  --profile NAME     Build only the named profile package
  --list             List all profiles and exit
  -h, --help         Show this help
EOF
}

# Parse profiles.yaml with python3 (no yq dependency).
# Outputs: repo|package|version|summary  (one line per profile)
parse_profiles() {
    python3 -c "
import yaml, sys
with open('${PROFILES_YAML}') as f:
    data = yaml.safe_load(f)
for p in data['profiles']:
    print('{repo}|{package}|{version}|{summary}'.format(**p))
"
}

list_profiles() {
    printf "%-45s %-10s %s\n" "PACKAGE" "VERSION" "REPO"
    parse_profiles | while IFS='|' read -r repo package version summary; do
        printf "%-45s %-10s %s\n" "$package" "$version" "$repo"
    done
}

build_profile() {
    local repo="$1" package="$2" version="$3" summary="$4"
    local source_url="https://github.com/${repo}/archive/refs/tags/v${version}.tar.gz"
    local workdir
    workdir="$(mktemp -d)"

    echo "==> Building ${package}-${version}"

    # Set up rpmbuild tree
    local rpmbuild="${workdir}/rpmbuild"
    mkdir -p "${rpmbuild}"/{SOURCES,SPECS,BUILD,RPMS,SRPMS}

    # Download source tarball
    local tarball="${rpmbuild}/SOURCES/${package}-${version}.tar.gz"
    echo "    Downloading ${source_url}"
    curl -fsSL -o "${tarball}" "${source_url}"

    # The GitHub tarball extracts to reponame-version/ — we need package-version/.
    # Repack with the correct top-level directory name.
    local repack="${workdir}/repack"
    mkdir -p "${repack}"
    tar xzf "${tarball}" -C "${repack}"
    local extracted
    extracted="$(ls "${repack}")"
    if [ "${extracted}" != "${package}-${version}" ]; then
        mv "${repack}/${extracted}" "${repack}/${package}-${version}"
        tar czf "${tarball}" -C "${repack}" "${package}-${version}"
    fi

    # Generate spec from template
    local spec="${rpmbuild}/SPECS/${package}.spec"
    sed \
        -e "s|@@PACKAGE@@|${package}|g" \
        -e "s|@@VERSION@@|${version}|g" \
        -e "s|@@SUMMARY@@|${summary}|g" \
        -e "s|@@SOURCE_URL@@|${source_url}|g" \
        -e "s|@@REPO@@|${repo}|g" \
        "${SPEC_TEMPLATE}" > "${spec}"

    # Build RPM
    rpmbuild --define "_topdir ${rpmbuild}" -ba "${spec}"

    # Copy results
    mkdir -p "${OUTPUT_DIR}"
    find "${rpmbuild}/RPMS" -name "*.rpm" -exec cp {} "${OUTPUT_DIR}/" \;
    find "${rpmbuild}/SRPMS" -name "*.rpm" -exec cp {} "${OUTPUT_DIR}/" \;

    echo "    Done: ${package}-${version}"
    rm -rf "${workdir}"
}

# --- Main ---

while [[ $# -gt 0 ]]; do
    case "$1" in
        --output-dir) OUTPUT_DIR="$2"; shift 2 ;;
        --profile)    BUILD_ONE="$2"; shift 2 ;;
        --list)       list_profiles; exit 0 ;;
        -h|--help)    usage; exit 0 ;;
        *)            echo "Unknown option: $1" >&2; usage >&2; exit 1 ;;
    esac
done

parse_profiles | while IFS='|' read -r repo package version summary; do
    if [[ -n "${BUILD_ONE}" && "${package}" != "${BUILD_ONE}" ]]; then
        continue
    fi
    build_profile "${repo}" "${package}" "${version}" "${summary}"
done

echo "==> RPMs written to ${OUTPUT_DIR}/"
