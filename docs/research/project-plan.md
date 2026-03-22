# SAF Packaging — Project Plan

*Generated 2026-03-16. Tracked in beads (`bd list`, `bd ready`).*

## Overview

**8 epics, 39 task cards, dependency-ordered.**

The saf-packaging project produces Linux packages (RPM, DEB, APK) for the MITRE SAF ecosystem: Heimdall Server, Heimdall CLI, SAF CLI, 101 InSpec profiles, Vulcan, and air-gap bundles for disconnected networks.

## Epic Summary

| Epic | ID | Priority | Status | Cards |
|------|----|----------|--------|-------|
| E1: Heimdall Server RPM | `bfu` | P0 | ~80% done | 6 |
| E2: Heimdall CLI Packaging | `5c2` | P1 | ~70% done | 5 |
| E3: Distribution & Hosting | `06s` | P2 | Not started | 5 |
| E4: SAF CLI Packaging | `kyo` | P2 | Not started | 3 |
| E5: InSpec Profile Packaging | `ycu` | P2 | Templates ready | 5 |
| E6: Air-Gap Delivery Bundles | `o5y` | P3 | Script ready | 5 |
| E7: Vulcan RPM | `v2m` | P3 | Not started | 5 |
| E8: Release Automation & CI/CD | `ho9` | P2 | Partial | 5 |

## Dependency Graph (Epics)

```
E1 (Heimdall RPM) ──→ E3 (Distribution)
                  ──→ E7 (Vulcan RPM)
E2 (CLI Packaging)    [independent]
E4 (SAF CLI)          [independent]
E5 (Profiles)     ──→ E6 (Air-Gap)
E8 (Automation)       [independent, but E8.ur6 depends on E4+E7 CI workflows]
```

## Critical Path

```
rpmlint (3hm) → mock build (0aj) → VM tests (9q9, unr, 8t2) → push (fgy) → unlocks E3+E7
```

## E1: Heimdall Server RPM — Platform Test & Publish (P0)

**Goal:** Validate the RPM installs and runs on all target platforms, then push to GitHub.

| Card | ID | P | Blocked By | Description |
|------|----|---|------------|-------------|
| rpmlint validation | `3hm` | P1 | — | Run rpmlint on source+binary RPMs, add `make lint-rpm` |
| Mock build EL8+EL9 | `0aj` | P1 | `3hm` | Clean-room SRPM build in Mock chroot |
| VM test: OL8 arm64 | `9q9` | P0 | `0aj` | OrbStack oracle VM install+setup test |
| VM test: OL9 x86_64 | `unr` | P0 | `0aj` | Container or EC2 install test |
| VM test: RHEL 9 EC2 | `8t2` | P1 | `0aj` | EC2 instance (i-092650a237d966551) |
| Push to GitHub | `fgy` | P1 | `9q9`,`unr`,`8t2` | Phase 1 gate — all tests must pass |

## E2: Heimdall CLI Multi-Format Packaging (P1)

**Goal:** Extend GoReleaser to produce RPM+DEB+APK, add Docker images, signing, Homebrew.

| Card | ID | P | Blocked By | Description |
|------|----|---|------------|-------------|
| Extend nFPM to DEB+APK | `50b` | P1 | — | Add deb/apk to .goreleaser.yaml |
| Integration test | `6o4` | P1 | `50b` | Verify install on Rocky 9, Ubuntu, Alpine |
| Docker images | `5ie` | P2 | `50b` | ghcr.io/mitre/heimdall-cli multi-arch |
| Cosign signing | `a1f` | P2 | `50b` | Sign checksums+images per zarf pattern |
| Homebrew tap | `xsp` | P3 | `50b` | mitre/homebrew-saf tap |

## E3: Distribution & Hosting (P2)

**Goal:** Set up package repositories for end users. Blocked by E1 completion.

| Card | ID | P | Blocked By | Description |
|------|----|---|------------|-------------|
| GPG signing infra | `v5r` | P1 | — | Generate key, store in GitHub secrets |
| COPR @mitre/saf | `7gt` | P1 | `v5r` | Create project, test manual submission |
| COPR CI automation | `oin` | P2 | `7gt` | Wire publish-copr.yml |
| APT repo (GitHub Pages) | `vbo` | P3 | `v5r` | apt-ftparchive + gh-pages |
| APK repo (GitHub Pages) | `r9j` | P3 | `v5r` | apk index + gh-pages |

## E4: SAF CLI Packaging (P2)

**Goal:** Package mitre/saf oclif Node.js CLI.

| Card | ID | P | Blocked By | Description |
|------|----|---|------------|-------------|
| Port saf.spec | `mq0` | P2 | — | oclif tarball extraction, vendored node_modules |
| nFPM DEB+APK | `d34` | P2 | — | Map binary to /usr/bin/saf |
| CI workflow | `on5` | P2 | `mq0`,`d34` | build-saf-cli.yml, dispatch trigger |

## E5: InSpec Profile Packaging (P2)

**Goal:** Package all 101 mitre/*-baseline profiles as RPM/DEB/APK.

| Card | ID | P | Blocked By | Description |
|------|----|---|------------|-------------|
| nFPM template | `0b4` | P2 | — | profiles/nfpm.yaml.in with @@TOKEN@@ |
| Update generate-all.sh | `8gy` | P2 | `0b4` | Loop profiles.yaml → nFPM configs |
| Metapackage groups | `ek4` | P3 | `0b4` | saf-profiles-{rhel,windows,cloud,db,all} |
| Auto-discovery sync | `fjp` | P3 | — | GitHub Action polls for new profiles |
| CI workflow | `0f9` | P2 | `0b4`,`8gy` | build-profiles.yml, batch build 101 |

## E6: Air-Gap Delivery Bundles (P3)

**Goal:** Produce offline bundles for disconnected networks. Blocked by E5.

| Card | ID | P | Blocked By | Description |
|------|----|---|------------|-------------|
| Dependency resolution | `kxz` | P2 | — | dnf download --resolve for full dep tree |
| DEB bundle builder | `5zn` | P3 | — | apt-ftparchive based |
| APK bundle builder | `drx` | P3 | — | apk index based |
| SHA256SUMS manifest | `t1x` | P2 | — | GPG-signed integrity verification |
| CI workflow | `0np` | P3 | `kxz`,`5zn`,`drx`,`t1x` | airgap-bundle.yml |

## E7: Vulcan RPM (P3)

**Goal:** Package mitre/vulcan (Rails 8). Blocked by E1 (patterns must be proven first).

| Card | ID | P | Blocked By | Description |
|------|----|---|------------|-------------|
| vulcan-server.spec | `cvu` | P2 | — | Clone heimdall pattern for Rails+Bundler |
| Setup scripts | `nw2` | P2 | `cvu` | vulcan-setup.sh, configure, db, postgres |
| SELinux policy | `3ko` | P2 | `cvu` | vulcan_server_t domain |
| Vulcan Go CLI | `q7i` | P2 | — | vulcan-cli (clone heimdall-cli pattern) |
| CI workflow | `cfr` | P3 | `cvu`,`nw2`,`3ko`,`q7i` | build-vulcan.yml |

## E8: Release Automation & CI/CD (P2)

**Goal:** Automate the full release pipeline.

| Card | ID | P | Blocked By | Description |
|------|----|---|------------|-------------|
| rpmlint+mock CI gates | `ujh` | P1 | — | Fast-fail on spec errors in CI |
| Container install tests | `3dw` | P2 | — | Rocky 9 + Ubuntu + Alpine containers |
| release-please | `97t` | P2 | — | Automated semver + CHANGELOG |
| Dispatch-receiver all | `ur6` | P3 | `on5`,`cfr` | Wire vulcan, saf-cli, profiles triggers |
| SBOM generation | `p1j` | P3 | — | SPDX/CycloneDX for gov compliance |

## Parallel Work Streams

These can proceed simultaneously:

1. **E1 critical path** (rpmlint → mock → VM tests → push) — highest priority
2. **E2 GoReleaser extension** (DEB+APK for CLI) — independent
3. **E3 GPG signing** — unblocks COPR and repos
4. **E4 SAF CLI spec** — independent
5. **E5 profile template** — independent
6. **E8 CI gates** (rpmlint in CI, container tests) — independent

## Contributor Guide

```bash
# See what's ready to pick up
bd ready

# Claim a task
bd update <id> --claim

# When done
bd close <id> --reason "Completed"

# Check what's blocked
bd blocked
```
