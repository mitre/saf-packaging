# SAF Packaging — Codebase Inventory

*Generated 2026-03-16 from thorough codebase exploration*

## 1. RPM SPEC FILES

**File:** `heimdall-server/heimdall-server.spec`

**Status:** COMPLETE — Production-ready

**What it packages:**
- Heimdall Server 2.12.6 (NestJS backend + Vue frontend, vendored node_modules)
- Node.js runtime (requires >= 22)
- PostgreSQL database (Recommends, not Requires — allows external DB)
- Caddy reverse proxy (Recommends — optional, for TLS)
- Admin CLI tool (heimdall-cli, Go static binary)
- SELinux policy module (heimdall_server domain with port bindings)
- fapolicyd trust registration
- firewalld service definition
- 7 supporting shell scripts for setup, DB, configuration

**Key features:**
- Custom SELinux policy with heimdall_server_t domain
- fapolicyd integration for sandboxing binaries
- firewalld port 443 (HTTPS, Caddy reverse proxy)
- systemd hardening (ProtectSystem=strict, RestrictAddressFamilies, etc.)
- Post-install automation: six-step setup (config, DB, TLS, security, start)
- Supports PostgreSQL 13-18 auto-detection
- Release: 10 (2.12.6-10) with bundled heimdall-cli

## 2. GO CLI (heimdall-cli/)

**Status:** COMPLETE — 16 commands, 126+ tests

**Framework:** Cobra v1.10 + Viper v1.21, Go 1.25.7

**Subcommands:**
1. setup — post-install configuration
2. status — service status check
3. config — environment variable display/validation
4. backup — database backup to tarball
5. restore — restore database from backup
6. reset-password — admin password reset with bcrypt hashing
7. start — systemctl start heimdall-server
8. stop — systemctl stop heimdall-server
9. restart — systemctl restart heimdall-server
10. logs — follow service logs (journalctl)
11. diag — diagnostics (version, DB connection, config validation)
12. set-port — change application port
13. add-cert — install TLS certificate
14. completion — shell completion (bash/zsh)

**Architecture:**
- Constructor-based (`NewXxxCmd(runner)`) for testability
- Runner interfaces injected (ExecRunner, SystemdRunner, EnvManager, FileSystem, PasswordHasher, DBConnector)
- Shared real implementations in `real_impls.go`
- Viper config with HEIMDALL_ env prefix
- Config paths: `/etc/heimdall-server`, `$HOME/.heimdall`, current dir
- Password complexity: MinLength=15, RequireClasses=4, MaxConsecutive=4

**Build configuration:**
- Static binary: `CGO_ENABLED=0` (pure Go, portable)
- FIPS-optional: `GOEXPERIMENT=boringcrypto CGO_ENABLED=1` for BoringSSL
- Cross-compile targets: linux/amd64, linux/arm64
- Build flags: version, commit SHA, date injected at link time

## 3. TEST INFRASTRUCTURE

**Unit Tests:** 126 tests (no build tags, runs by default)

**Functional Tests:** 28 tests (`//go:build functional`)
- Builds binary in temp dir
- Exercises CLI surface (real command execution)
- Pattern: `go test -tags functional -v ./internal/cmd/`

**E2E Tests:** Cross-compile + OrbStack VM testing (`//go:build e2e`)
- Compiles for target arch (e.g., linux/arm64)
- Pushes to VM via `orb push`
- Executes via SSH
- Usage: `E2E_VM=oracle go test -tags e2e -v ./internal/cmd/`

**Makefile targets (`heimdall-cli/Makefile`):**
```
make build               # CGO_ENABLED=0, local arch
make build-fips          # GOEXPERIMENT=boringcrypto
make build-linux-amd64   # Cross-compile x86_64
make build-linux-arm64   # Cross-compile ARM64
make test                # Unit tests
make test-functional     # go test -tags functional
make test-e2e            # E2E on VM (default: oracle)
make test-all            # Unit + functional
make lint                # golangci-lint
make snapshot            # goreleaser snapshot
make clean
```

## 4. NFPM / GORELEASER CONFIG

**File:** `heimdall-cli/.goreleaser.yaml`

**Status:** RPM only, DEB/APK planned

**nFPM Configuration:**
- Package: heimdall-cli
- Vendor: MITRE
- License: Apache-2.0
- Maintainer: SAF Team <saf@groups.mitre.org>
- RPM group: Applications/System
- Binary dir: /usr/local/bin

## 5. CI/CD WORKFLOWS

**Location:** `.github/workflows/`

1. **build-heimdall-server.yml** — ACTIVE
   - Trigger: workflow_dispatch or workflow_call
   - Input: version (e.g., 2.12.6)
   - Matrix: el8/el9 × x86_64/aarch64
   - Steps: Install Node.js 22, yarn, QEMU, fetch source, build SRPM + binary RPM, sign, upload

2. **publish-copr.yml** — ACTIVE (callable)
   - Trigger: workflow_call
   - Steps: Install copr-cli, download SRPM, submit to COPR

3. **dispatch-receiver.yml** — ACTIVE
   - Trigger: repository_dispatch type `upstream-release`
   - Routes to build workflows (heimdall-server only, others commented out)

## 6. SCRIPTS AND SETUP

**Build/packaging scripts (`scripts/`):**
- `fetch-source.sh` — Download upstream source tarballs (gh CLI + curl fallback)
- `sign-rpms.sh` — GPG sign RPMs
- `copr-submit.sh` — COPR submission wrapper

**Heimdall setup scripts (`heimdall-server/`):**
- `heimdall-setup.sh` — Main post-install orchestrator
- `heimdall-configure.sh` — Environment file generation
- `heimdall-postgres-setup.sh` — PostgreSQL bootstrap (auto-detects PG 13-18)
- `heimdall-db-setup.sh` — Database migrations (Sequelize)
- `heimdall-server.sh` — Service entrypoint
- `heimdall-server-tmpfiles.conf` — Create /run/heimdall-server at boot

## 7. AIR-GAP INFRASTRUCTURE

**File:** `airgap/build-bundle.sh`

**Output:** `saf-airgap-el{8,9}-{x86_64,aarch64}-YYYYMMDD.tar.gz`

**Contents:**
- RPMs/
- repodata/ (createrepo_c metadata)
- RPM-GPG-KEY-SAF-MITRE
- saf-local.repo (local repo config)

## 8. SELINUX & SECURITY POLICIES

- `heimdall-server/selinux/heimdall_server.te` — Custom domain, port 3000
- `heimdall-server/selinux/heimdall_server.fc` — File contexts
- `heimdall-server/selinux/heimdall_server.if` — Interface definitions
- `heimdall-server/fapolicyd/heimdall-fapolicyd-trust.sh` — Trust registration
- `heimdall-server/firewalld/heimdall-server.xml` — HTTPS (443) service

## 9. PROFILE PACKAGING

**Location:** `profiles/`

- `profiles.yaml` — Registry of profiles (10+ sampled, 101 total planned)
- `saf-profile.spec.in` — RPM spec template with @@TOKEN@@ placeholders
- `generate-all.sh` — Loop profiles.yaml, generate configs
- `Makefile` — `make all`, `make list`, `make clean`

## 10. COMPLETED VS PLANNED

| Component | Status |
|-----------|--------|
| heimdall-server.spec | DONE |
| heimdall-cli (Go) | DONE |
| heimdall-cli GoReleaser | DONE (RPM only) |
| Unit + functional tests | DONE |
| E2E test harness | DONE |
| CI/CD (heimdall-server) | DONE |
| Air-gap bundle builder | DONE |
| SELinux / fapolicyd / firewalld | DONE |
| Setup automation | DONE |
| Profile registry | DONE |
| vulcan.spec | PLANNED |
| saf-cli.spec | PLANNED |
| nFPM DEB/APK configs | PLANNED |
| Profile nFPM template | PLANNED |
| 101 profile generation | PLANNED |
| COPR hosting | PLANNED |
| APT/APK repos | PLANNED |
| GPG signing | PARTIAL |

## 11. FILE PATHS REFERENCE

```
heimdall-server/
  heimdall-server.spec          # RPM spec
  heimdall-setup.sh             # Post-install orchestrator
  heimdall-configure.sh         # Env generation
  heimdall-postgres-setup.sh    # DB bootstrap
  heimdall-db-setup.sh          # Migrations
  heimdall-server.sh            # Service entrypoint
  selinux/                      # SELinux policy
  fapolicyd/                    # Trust scripts
  firewalld/                    # Service definition

heimdall-cli/
  cmd/heimdall-cli/main.go      # Entry point
  internal/cmd/                  # All commands + tests
  .goreleaser.yaml               # Build + package config
  Makefile                       # Build targets

profiles/
  profiles.yaml                  # Profile registry
  saf-profile.spec.in           # Template
  generate-all.sh                # Generator

airgap/
  build-bundle.sh                # Bundle builder

scripts/
  fetch-source.sh                # Source download
  sign-rpms.sh                   # GPG signing
  copr-submit.sh                 # COPR publishing

.github/workflows/
  build-heimdall-server.yml
  publish-copr.yml
  dispatch-receiver.yml

keys/
  RPM-GPG-KEY-SAF-MITRE          # GPG public key
```
