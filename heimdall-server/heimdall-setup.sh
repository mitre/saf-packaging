#!/bin/bash
set -euo pipefail

CONFIGURE_BIN="/usr/libexec/heimdall-server/configure.sh"
POSTGRES_SETUP_BIN="/usr/libexec/heimdall-server/postgres-setup.sh"
DB_SETUP_BIN="/usr/bin/heimdall-server-db-setup"
SERVICE_NAME="heimdall-server.service"

usage() {
  cat >&2 <<'EOF'
Usage: heimdall-server-setup [OPTIONS]

Complete Heimdall server post-install setup: generate configuration,
bootstrap PostgreSQL (if local), run database migrations, and start the
service.

Options:
  --interactive       Prompt for configuration values (default when TTY).
  --non-interactive   Accept defaults and auto-generate all secrets.
  --reconfigure       Re-run only the configuration step.
  --skip-db           Skip PostgreSQL bootstrap and database migrations.
  -h, --help          Show this help.
EOF
}

SETUP_MODE="auto"
RECONFIGURE_ONLY=0
SKIP_DB=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --interactive)
      SETUP_MODE="interactive"
      shift
      ;;
    --non-interactive)
      SETUP_MODE="non-interactive"
      shift
      ;;
    --reconfigure)
      RECONFIGURE_ONLY=1
      shift
      ;;
    --skip-db)
      SKIP_DB=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage
      exit 64
      ;;
  esac
done

if [[ "${EUID}" -ne 0 ]]; then
  echo "Please run as root (use sudo)." >&2
  exit 1
fi

# Determine configure mode.
CONFIGURE_FLAG=""
case "${SETUP_MODE}" in
  interactive)
    CONFIGURE_FLAG="--interactive"
    ;;
  non-interactive)
    CONFIGURE_FLAG="--non-interactive"
    ;;
  auto)
    # Default to interactive when a TTY is available.
    if [[ -t 0 || -t 1 ]]; then
      CONFIGURE_FLAG="--interactive"
    else
      CONFIGURE_FLAG="--non-interactive"
    fi
    ;;
esac

echo "=== Step 1/5: Configuration ==="
"${CONFIGURE_BIN}" "${CONFIGURE_FLAG}"

if [[ "${RECONFIGURE_ONLY}" -eq 1 ]]; then
  echo ""
  echo "Reconfiguration complete. Restart the service to apply changes:"
  echo "  sudo systemctl restart ${SERVICE_NAME}"
  exit 0
fi

if [[ "${SKIP_DB}" -eq 0 ]]; then
  echo ""
  echo "=== Step 2/5: PostgreSQL bootstrap ==="
  "${POSTGRES_SETUP_BIN}"

  echo ""
  echo "=== Step 3/5: Database migrations ==="
  "${DB_SETUP_BIN}"
else
  echo ""
  echo "=== Steps 2-3 skipped (--skip-db) ==="
fi

PORT="$(grep -oP '^PORT=\K[0-9]+' /etc/heimdall-server/backend.env 2>/dev/null || echo 3000)"

echo ""
echo "=== Step 4/5: Security policies ==="

# --- SELinux ---
# The policy module is loaded by RPM %post. Here we ensure the port is
# registered and file contexts are applied. Safe to run even when SELinux
# is disabled — semanage/restorecon just no-op.
if command -v semanage >/dev/null 2>&1; then
  # Always register port 3000 (idempotent — ignores "already defined" error)
  semanage port -a -t heimdall_server_port_t -p tcp 3000 2>/dev/null || true
  if [[ "${PORT}" != "3000" ]]; then
    semanage port -a -t heimdall_server_port_t -p tcp "${PORT}" 2>/dev/null || \
      semanage port -m -t heimdall_server_port_t -p tcp "${PORT}" 2>/dev/null || true
    echo "  SELinux: registered port ${PORT}"
  else
    echo "  SELinux: port 3000 registered"
  fi
fi
if command -v restorecon >/dev/null 2>&1; then
  restorecon -R /usr/share/heimdall-server/ \
                /etc/heimdall-server/ \
                /var/lib/heimdall-server/ 2>/dev/null || true
  echo "  SELinux: file contexts applied"
fi

# --- fapolicyd ---
# Register bundled Node.js binary and native addons with fapolicyd trust
# database. Safe when fapolicyd is not installed or not running.
FAPOLICYD_SCRIPT="/usr/libexec/heimdall-server/fapolicyd-trust.sh"
if command -v fapolicyd-cli >/dev/null 2>&1 && [[ -x "${FAPOLICYD_SCRIPT}" ]]; then
  "${FAPOLICYD_SCRIPT}" add 2>/dev/null || true
  echo "  fapolicyd: bundled binaries trusted"
else
  echo "  fapolicyd: not installed (skipped)"
fi

# --- firewalld ---
# Enable the heimdall-server service in the default zone. Safe when
# firewalld is not installed or not running.
if command -v firewall-cmd >/dev/null 2>&1; then
  if systemctl is-active --quiet firewalld 2>/dev/null; then
    firewall-cmd --permanent --add-service=heimdall-server 2>/dev/null || true
    if [[ "${PORT}" != "3000" ]]; then
      firewall-cmd --permanent --add-port="${PORT}/tcp" 2>/dev/null || true
    fi
    firewall-cmd --reload 2>/dev/null || true
    echo "  firewalld: heimdall-server service enabled"
  else
    echo "  firewalld: not running (skipped — run 'firewall-cmd --permanent --add-service=heimdall-server' later)"
  fi
else
  echo "  firewalld: not installed (skipped)"
fi

echo ""
echo "=== Step 5/5: Starting service ==="
if command -v systemctl >/dev/null 2>&1; then
  systemctl enable --now "${SERVICE_NAME}"
  echo "Service enabled and started."
else
  echo "systemctl not found; start the service manually."
fi

echo ""
echo "=========================================="
echo " Heimdall server is running."
echo ""
echo " Open: http://localhost:${PORT}"
echo ""
echo " Useful commands:"
echo "   systemctl status  ${SERVICE_NAME}"
echo "   journalctl -u     ${SERVICE_NAME}"
echo "=========================================="
