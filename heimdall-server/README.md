# Heimdall Server RPM Package

RPM packaging for Heimdall Server on RHEL/Oracle Linux 8 and 9.

## Quick Start

```bash
# 1. Build the RPM (installs build deps, stages sources, runs rpmbuild)
./packaging/rpm/setup-rpm-build-env.sh --build

# 2. Install
RPM_PATH="$(ls -1t ~/rpmbuild/RPMS/$(uname -m)/heimdall-server-*.rpm | head -1)"
sudo dnf install -y "${RPM_PATH}"

# 3. Setup (interactive prompts for DB, hostname, etc.)
sudo heimdall-server-setup

# 4. Verify
sudo systemctl status heimdall-server
```

The RPM installs files only. All configuration, database setup, and service
start happen when you run `heimdall-server-setup`.

## Files

| File | Purpose |
|------|---------|
| `heimdall-server.spec` | RPM spec |
| `heimdall-server.service` | systemd unit (hardened) |
| `heimdall-server-tmpfiles.conf` | tmpfiles.d for /run directory |
| `heimdall-backend.env` | Environment template → `/etc/heimdall-server/backend.env` |
| `heimdall-server.sh` | Service entrypoint (`/usr/bin/heimdall-server`) |
| `heimdall-db-setup.sh` | Database create/migrate/seed |
| `heimdall-configure.sh` | Generate backend.env with secrets |
| `heimdall-postgres-setup.sh` | Local PostgreSQL init/start/role setup (PG 13–18) |
| `heimdall-setup.sh` | Main post-install command (`/usr/bin/heimdall-server-setup`) |
| `heimdall-server.repo` | COPR yum/DNF repo file (disabled by default) |
| `heimdall-Caddyfile` | Caddy TLS reverse proxy template |
| `setup-rpm-build-env.sh` | Build environment setup + rpmbuild helper |
| `selinux/` | SELinux policy module (`.te`, `.fc`, `.if`) |
| `fapolicyd/` | fapolicyd trust registration script |
| `firewalld/` | firewalld service definition XML |
| `cli/` | heimdall-cli admin tool (Python, 12 commands, config schema) |

## Source RPM

Each build produces a source RPM (`.src.rpm`) alongside the binary RPM.
Users can rebuild from the SRPM without needing the full git repo:

```bash
rpmbuild --rebuild ./heimdall-server-*.src.rpm
```

SRPMs are uploaded to GitHub Releases alongside binary RPMs.

## Build Requirements

- EL8 or EL9 (RHEL, Oracle Linux, Rocky, Alma)
- Node.js 22 (from NodeSource)
- Yarn
- `rpmbuild` and standard build tools

The `setup-rpm-build-env.sh` script installs everything automatically.

## Build Options

```bash
# Full setup + build
./packaging/rpm/setup-rpm-build-env.sh --build

# Skip dependency installation (already installed)
./packaging/rpm/setup-rpm-build-env.sh --skip-deps --build

# Disable GPG checks (air-gapped or mirror environments)
./packaging/rpm/setup-rpm-build-env.sh --no-gpg-check --build

# Stage only (don't run rpmbuild)
./packaging/rpm/setup-rpm-build-env.sh
rpmbuild --define "_topdir ${HOME}/rpmbuild" -ba ~/rpmbuild/SPECS/heimdall-server.spec
```

## Host Prerequisites

### EL8

```bash
sudo dnf install -y https://download.postgresql.org/pub/repos/yum/reporpms/EL-8-x86_64/pgdg-redhat-repo-latest.noarch.rpm
sudo dnf -qy module disable postgresql
```

### EL9

```bash
sudo dnf install -y https://download.postgresql.org/pub/repos/yum/reporpms/EL-9-x86_64/pgdg-redhat-repo-latest.noarch.rpm
```

## Setup Command

After `dnf install`, run:

```bash
sudo heimdall-server-setup
```

This runs six steps:

1. **Configure** — generates `/etc/heimdall-server/backend.env` with secrets
2. **PostgreSQL bootstrap** — init, start, create role (skipped for remote DB)
3. **Database migrations** — create DB, run migrations and seeds
4. **TLS reverse proxy** — configures Caddy on port 443 (Let's Encrypt or self-signed)
5. **Security policies** — SELinux, fapolicyd, firewalld (opens HTTPS 443)
6. **Start service** — `systemctl enable --now heimdall-server`, cloud detection hints

### Options

```bash
sudo heimdall-server-setup --interactive       # Prompt for all values (default with TTY)
sudo heimdall-server-setup --non-interactive   # Accept defaults, auto-generate secrets
sudo heimdall-server-setup --reconfigure       # Re-run configuration only
sudo heimdall-server-setup --skip-db           # Skip PostgreSQL and migrations
sudo heimdall-server-setup --skip-tls          # Skip Caddy TLS proxy setup
```

### Remote Database

Set `DATABASE_HOST` to a non-localhost value during interactive setup or edit
`/etc/heimdall-server/backend.env` directly. The PostgreSQL bootstrap step is
automatically skipped for remote hosts.

## PostgreSQL Compatibility

The setup scripts auto-detect PGDG installations of PostgreSQL 13 through 18.
System-packaged PostgreSQL is also supported as a fallback.

## Installed Paths

| Path | Contents |
|------|----------|
| `/usr/share/heimdall-server/` | Application files |
| `/etc/heimdall-server/backend.env` | Configuration (secrets) |
| `/usr/bin/heimdall-server` | Service entrypoint |
| `/usr/bin/heimdall-server-setup` | Post-install setup command |
| `/usr/bin/heimdall-server-db-setup` | Database migration command |
| `/usr/bin/heimdall-cli` | Admin CLI tool |
| `/usr/lib/systemd/system/heimdall-server.service` | systemd unit |
| `/usr/share/selinux/packages/heimdall-server.pp` | SELinux policy module |
| `/usr/lib/firewalld/services/heimdall-server.xml` | firewalld service definition |
| `/usr/libexec/heimdall-server/fapolicyd-trust.sh` | fapolicyd trust registration |
| `/usr/libexec/heimdall-server/heimdall-Caddyfile` | Caddy reverse proxy template |
| `/etc/pki/heimdall-server/` | TLS certificates (generated at setup) |
| `/usr/lib/heimdall-cli/` | CLI application and config schema |
| `/var/lib/heimdall-server/` | State directory |
| `/var/log/heimdall-server/` | Log directory |

For the complete environment variable reference, see
[`ENVIRONMENT_VARIABLES.md`](../../ENVIRONMENT_VARIABLES.md) in the project root.

For the full installation guide, see [`INSTALL.md`](INSTALL.md).
