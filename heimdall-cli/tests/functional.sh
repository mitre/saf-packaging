#!/usr/bin/env bash
# Functional test suite for the heimdall-cli binary.
# Tests CLI surface: flags, subcommands, argument validation, error exits.
# Does NOT require a running database or root privileges.

set -euo pipefail

# ---------------------------------------------------------------------------
# Setup
# ---------------------------------------------------------------------------

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(dirname "$SCRIPT_DIR")"
BIN="$REPO_DIR/heimdall-cli"

PASS=0
FAIL=0
TESTS=()

# Build binary if missing or stale
if [[ ! -x "$BIN" ]]; then
  echo "Building heimdall-cli..."
  (cd "$REPO_DIR" && CGO_ENABLED=0 go build -o heimdall-cli ./cmd/heimdall-cli)
fi

# Create a minimal backend.env for config tests
TMP_ENV="$(mktemp /tmp/test-heimdall-XXXXXX.env)"
cat >"$TMP_ENV" <<'EOF'
PORT=3000
DATABASE_HOST=localhost
DATABASE_NAME=heimdall-server-production
EOF

# Create a minimal YAML config file for --config flag tests
TMP_YAML="$(mktemp /tmp/test-heimdall-XXXXXX.yaml)"
cat >"$TMP_YAML" <<'EOF'
db-host: localhost
db-port: 5432
EOF

cleanup() {
  rm -f "$TMP_ENV" "$TMP_YAML"
}
trap cleanup EXIT

# ---------------------------------------------------------------------------
# Test helpers
# ---------------------------------------------------------------------------

run_test() {
  local name="$1"
  local expected_exit="$2"
  shift 2
  local cmd=("$@")

  local output exit_code
  output="$("${cmd[@]}" 2>&1)" && exit_code=$? || exit_code=$?

  TESTS+=("$name")
  if [[ "$exit_code" -eq "$expected_exit" ]]; then
    echo "PASS  $name"
    ((PASS++)) || true
  else
    echo "FAIL  $name  (expected exit=$expected_exit, got exit=$exit_code)"
    echo "      cmd: ${cmd[*]}"
    echo "      output: $output"
    ((FAIL++)) || true
  fi
}

run_test_with_match() {
  local name="$1"
  local expected_exit="$2"
  local pattern="$3"
  shift 3
  local cmd=("$@")

  local output exit_code
  output="$("${cmd[@]}" 2>&1)" && exit_code=$? || exit_code=$?

  TESTS+=("$name")
  if [[ "$exit_code" -ne "$expected_exit" ]]; then
    echo "FAIL  $name  (expected exit=$expected_exit, got exit=$exit_code)"
    echo "      cmd: ${cmd[*]}"
    echo "      output: $output"
    ((FAIL++)) || true
  elif ! echo "$output" | grep -q "$pattern"; then
    echo "FAIL  $name  (pattern not found: '$pattern')"
    echo "      cmd: ${cmd[*]}"
    echo "      output: $output"
    ((FAIL++)) || true
  else
    echo "PASS  $name"
    ((PASS++)) || true
  fi
}

# ---------------------------------------------------------------------------
# Tests: global flags
# ---------------------------------------------------------------------------

echo ""
echo "=== Global flags ==="

run_test_with_match "--version" 0 "dev" \
  "$BIN" --version

run_test_with_match "--help contains usage description" 0 "Admin tool for Heimdall" \
  "$BIN" --help

run_test_with_match "--help lists subcommands" 0 "backup" \
  "$BIN" --help

# ---------------------------------------------------------------------------
# Tests: all 13 subcommand --help (exit 0, usage output)
# ---------------------------------------------------------------------------

echo ""
echo "=== Subcommand --help ==="

SUBCMDS=(backup restore config setup status start stop restart logs diag reset-password set-port add-cert)

for sub in "${SUBCMDS[@]}"; do
  if [[ "$sub" == "config" ]]; then
    # config is a group — check its own help
    run_test_with_match "config --help" 0 "View or modify" \
      "$BIN" config --help
    run_test_with_match "config list --help" 0 "list" \
      "$BIN" config list --help
    run_test_with_match "config get --help" 0 "get" \
      "$BIN" config get --help
    run_test_with_match "config set --help" 0 "set" \
      "$BIN" config set --help
  else
    run_test "${sub} --help exits 0" 0 \
      "$BIN" "$sub" --help
  fi
done

# ---------------------------------------------------------------------------
# Tests: config list
# ---------------------------------------------------------------------------

echo ""
echo "=== config subcommand ==="

run_test_with_match "config list shows categories" 0 "Core" \
  "$BIN" config list

run_test_with_match "config list shows Database category" 0 "Database" \
  "$BIN" config list

run_test_with_match "config list shows PORT" 0 "PORT" \
  "$BIN" config list

# config get with HEIMDALL_ENV_FILE pointing at our temp file
run_test_with_match "config get PORT from env file" 0 "PORT=3000" \
  env HEIMDALL_ENV_FILE="$TMP_ENV" "$BIN" config get PORT

# config get unknown key exits non-zero
run_test "config get unknown key fails" 1 \
  env HEIMDALL_ENV_FILE="$TMP_ENV" "$BIN" config get NONEXISTENT_KEY_XYZ

# ---------------------------------------------------------------------------
# Tests: bad input / missing args
# ---------------------------------------------------------------------------

echo ""
echo "=== Error handling ==="

run_test "unknown subcommand exits non-zero" 1 \
  "$BIN" nonexistent-command

run_test "restore with no args exits non-zero" 1 \
  "$BIN" restore

run_test "set-port with no args exits non-zero" 1 \
  "$BIN" set-port

run_test "backup with no args exits non-zero" 1 \
  "$BIN" backup

run_test "add-cert with no args exits non-zero" 1 \
  "$BIN" add-cert

run_test "reset-password with no args exits non-zero" 1 \
  "$BIN" reset-password

# config get/set also require exact arg count
run_test "config get with no args exits non-zero" 1 \
  "$BIN" config get

run_test "config set with one arg exits non-zero" 1 \
  "$BIN" config set ONLY_ONE_ARG

# ---------------------------------------------------------------------------
# Tests: --config flag (YAML config file)
# ---------------------------------------------------------------------------

echo ""
echo "=== --config flag ==="

run_test "--config with valid file exits 0 on config list" 0 \
  "$BIN" --config "$TMP_YAML" config list

run_test "--config with missing file still exits 0 (config is optional)" 0 \
  "$BIN" --config /tmp/no-such-heimdall-config-XXXXX.yaml config list

# ---------------------------------------------------------------------------
# Summary
# ---------------------------------------------------------------------------

TOTAL=$(( PASS + FAIL ))
echo ""
echo "Results: $PASS/$TOTAL passed"

if [[ "$FAIL" -gt 0 ]]; then
  echo "$FAIL test(s) FAILED"
  exit 1
fi

exit 0
