#!/usr/bin/env bash
# e2e.sh — End-to-end test suite for heimdall-cli
# Cross-compiles for Linux ARM64, pushes to an OrbStack VM, and runs tests via SSH.
#
# Usage: ./tests/e2e.sh [vm-name]
#   vm-name  OrbStack VM name (default: oracle)
#
# Requirements:
#   - orb CLI (OrbStack) installed on macOS host
#   - SSH access to the VM via <vm>@orb
#   - Go toolchain available on the host

set -euo pipefail

# ---------------------------------------------------------------------------
# Config
# ---------------------------------------------------------------------------
VM="${1:-oracle}"
BINARY_NAME="heimdall-cli-linux-arm64"
REMOTE_PATH="/tmp/heimdall-cli"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"

PASS=0
FAIL=0
TOTAL=0

# ---------------------------------------------------------------------------
# Helpers
# ---------------------------------------------------------------------------
pass() {
    local name="$1"
    echo "  PASS  ${name}"
    PASS=$(( PASS + 1 ))
    TOTAL=$(( TOTAL + 1 ))
}

fail() {
    local name="$1"
    local reason="$2"
    echo "  FAIL  ${name}"
    echo "        ${reason}"
    FAIL=$(( FAIL + 1 ))
    TOTAL=$(( TOTAL + 1 ))
}

run_test() {
    local name="$1"
    local cmd="$2"
    local expect_pattern="$3"
    local expect_exit="${4:-0}"  # expected exit code, default 0

    local output
    local actual_exit=0
    output=$(ssh "${VM}@orb" "${cmd}" 2>&1) || actual_exit=$?

    if [[ "${actual_exit}" -ne "${expect_exit}" ]]; then
        fail "${name}" "exit code ${actual_exit} (expected ${expect_exit}). Output: ${output}"
        return
    fi

    if ! echo "${output}" | grep -q "${expect_pattern}"; then
        fail "${name}" "pattern '${expect_pattern}' not found in output: ${output}"
        return
    fi

    pass "${name}"
}

# ---------------------------------------------------------------------------
# Step 1: Cross-compile
# ---------------------------------------------------------------------------
echo "==> Cross-compiling for linux/arm64 ..."
cd "${REPO_ROOT}"
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build \
    -o "${BINARY_NAME}" \
    ./cmd/heimdall-cli
echo "    Built: ${BINARY_NAME}"

# ---------------------------------------------------------------------------
# Step 2: Push binary to VM
# ---------------------------------------------------------------------------
echo "==> Pushing binary to VM '${VM}' ..."
orb push -m "${VM}" "${BINARY_NAME}" "${REMOTE_PATH}"
echo "    Pushed to ${REMOTE_PATH}"

# ---------------------------------------------------------------------------
# Step 3: Make executable on VM
# ---------------------------------------------------------------------------
echo "==> Setting executable bit on VM ..."
ssh "${VM}@orb" "chmod +x ${REMOTE_PATH}"

# ---------------------------------------------------------------------------
# Step 4: Run tests
# ---------------------------------------------------------------------------
echo ""
echo "==> Running e2e tests on VM '${VM}' ..."
echo ""

# Test: --version prints a version string
run_test "--version" \
    "${REMOTE_PATH} --version" \
    "heimdall-cli"

# Test: --help mentions "Admin tool"
run_test "--help" \
    "${REMOTE_PATH} --help" \
    "Admin tool"

# Test: status shows Service and Database headers
run_test "status (as root)" \
    "sudo ${REMOTE_PATH} status" \
    "Service"

run_test "status shows Database" \
    "sudo ${REMOTE_PATH} status" \
    "Database"

# Test: config list shows categories
run_test "config list (as root)" \
    "sudo ${REMOTE_PATH} config list" \
    "."  # any output means categories were listed

# Test: diag shows Diagnostic Report header
run_test "diag (as root)" \
    "sudo ${REMOTE_PATH} diag" \
    "Diagnostic Report"

# Test: backup without sudo exits non-zero with "must be run as root" message
run_test "backup (unprivileged, expects root error)" \
    "${REMOTE_PATH} backup" \
    "must be run as root" \
    1

# ---------------------------------------------------------------------------
# Summary
# ---------------------------------------------------------------------------
echo ""
echo "==> Results: ${PASS}/${TOTAL} passed"

if [[ "${FAIL}" -gt 0 ]]; then
    echo "    ${FAIL} test(s) FAILED"
    exit 1
fi

echo "    All tests passed."
exit 0
