# Similar Projects Research

*Generated 2026-03-16 via GitHub search and analysis*

## Best Comparable Projects

### 1. Wazuh/wazuh-packages (113 stars) — CLOSEST STRUCTURAL ANALOG
- **URL:** https://github.com/wazuh/wazuh-packages
- **What:** Dedicated packaging repo for Wazuh security platform (agent, server, dashboard)
- **Structure:** One directory per format AND per platform:
  - `rpms/SPECS/` — RPM spec files
  - `rpms/CentOS/` — per-distro Docker build containers
  - `debs/` — Debian packaging
  - `alpine/` — APK packaging
  - `tests/` — package validation tests
  - `VERSION` — single version file at root
  - `bump_version.py` — version bumping script
- **Key pattern:** Separate `generate_rpm_package.sh` that builds in Docker containers
- **Takeaway:** Multi-component security platform packaged from single repo. Per-format directory structure with shared build scripts is proven.

### 2. caddyserver/dist (133 stars) — GOLD STANDARD GO SERVER RPM
- **URL:** https://github.com/caddyserver/dist
- **What:** Separate packaging/distribution repo for Caddy server (Go binary + systemd)
- **Structure:**
  - `rpm/caddy.spec` — Full spec with SELinux, systemd macros
  - `config/Caddyfile` — default config
  - `init/caddy.service`, `init/caddy-api.service` — systemd units
  - `init/caddy.sysusers` — sysusers.d integration
  - `scripts/` — build helpers
- **Takeaway:** Gold standard for Go server RPM packaging. sysusers for user creation, shell completions auto-generated at install, SELinux in %post, systemd macros. Our heimdall-server.spec follows this pattern.

### 3. anchore/grype (11,740 stars) — BEST GO CLI PACKAGING
- **URL:** https://github.com/anchore/grype
- **What:** Go vulnerability scanner. GoReleaser + nFPM.
- **GoReleaser config:**
  - Builds: linux (amd64, arm64, ppc64le, s390x), darwin, windows
  - `CGO_ENABLED=0` for static binaries
  - nFPM: RPM + DEB with minimal config (6 lines)
  - Multi-arch Docker images with manifests
  - Cosign signing of checksums
  - Homebrew cask
- **Takeaway:** For static Go binaries, nFPM config is minimal. GoReleaser handles RPM/DEB, Docker, checksums, signing in one YAML.

### 4. anchore/syft (8,507 stars) — Same Pattern
- **URL:** https://github.com/anchore/syft
- Same GoReleaser + nFPM approach. Shows consistency across related tools.

### 5. zarf-dev/zarf (1,838 stars) — DoD AIR-GAP CLI
- **URL:** https://github.com/zarf-dev/zarf
- **Topics:** `airgap`, `cloud-native`, `dod`, `government`, `kubernetes`
- **What:** "Airgap Native Package Manager for Kubernetes" — Go CLI, Cobra-based
- **Release pattern:** GoReleaser + release-please + cosign
- **Notable:** SBOM generation, ADRs, CODEOWNERS, CONTRIBUTING guide
- **Takeaway:** Closest DoD Go CLI project. They distribute standalone binaries via GitHub Releases (no RPMs). Air-gap is for K8s, not traditional RPM repos. But release automation patterns (release-please + GoReleaser + cosign) directly applicable.

### 6. ComplianceAsCode/content (2,672 stars)
- **URL:** https://github.com/ComplianceAsCode/content
- **What:** Canonical open-source SCAP security content. Produces STIG, CIS, PCI-DSS profiles.
- **Structure:** Monorepo with per-product directories (`products/rhel8/`, etc.)
- **Takeaway:** SCAP/STIG content ecosystem our profiles live adjacent to. They don't do Linux packaging themselves.

### 7. OpenSCAP/openscap (1,681 stars)
- **URL:** https://github.com/OpenSCAP/openscap
- **What:** NIST-certified SCAP toolkit (C/XSLT)
- **Packaging:** Lives inside Fedora/RHEL ecosystem. Spec file in Fedora dist-git.
- **Takeaway:** "Traditional" model — packaging by distro maintainers. Not applicable since we ARE the packager.

### 8. rapid7/metasploit-omnibus (317 stars)
- **URL:** https://github.com/rapid7/metasploit-omnibus
- **What:** Packages Metasploit Framework using Chef Omnibus (bundles entire runtime)
- **Takeaway:** Heavyweight approach — bundles runtime + all deps. This is how Chef/InSpec gets packaged. Overkill for us.

### 9. goreleaser/nfpm (2,508 stars)
- **URL:** https://github.com/goreleaser/nfpm
- **What:** Standalone packager. Single YAML → RPM, DEB, APK, IPK, Arch.
- **Key:** Pure Go — no rpmbuild or dpkg-deb needed. Supports `config|noreplace`, scriptlets, systemd services.
- **Takeaway:** For simple packages (CLI tools, profiles, metapackages), nFPM replaces spec files entirely. For complex packages (heimdall-server, vulcan), keep traditional specs.

## COPR Examples

### EmixamPP/synology-drive (162 stars) — BEST COPR AUTOMATION
- **URL:** https://github.com/EmixamPP/synology-drive
- Minimal: 2 spec files + GitHub Actions workflow
- Clean example of automating COPR submissions from GitHub

### ganto/copr-lxd (9 stars) — GO WITH DEPS ON COPR
- **URL:** https://github.com/ganto/copr-lxd
- Packages LXD (Go) with all Go library dependencies as separate RPMs
- Uses `.tito/` for release management
- **Takeaway:** "Fedora way" for Go is painful. Static binary + nFPM is better for us.

### aidandenlinger/autocopr (4 stars)
- **URL:** https://github.com/aidandenlinger/autocopr
- Checks GitHub Releases daily, auto-updates COPR spec files
- Useful automation pattern

## Government/DoD

### DefenseUnicorns ecosystem
- `defenseunicorns/uds-common` — Common framework for UDS Packages (Go Template)
- `defenseunicorns/uds-pk` — Tool for developing/maintaining uds-packages (Go)
- Focus is Kubernetes/Zarf packaging, not traditional RPM/DEB

### vmware/dod-compliance-and-automation
- STIG hardening content for VMware products
- Content repo, not packaging

## Recommended Approach (from research)

| Component | Tool | Reference Project |
|-----------|------|-------------------|
| heimdall-server RPM | Traditional spec file | caddyserver/dist |
| heimdall-cli packages | GoReleaser + nFPM | anchore/grype |
| Multi-product repo structure | Per-product dirs | wazuh/wazuh-packages |
| InSpec profiles | nFPM standalone | goreleaser/nfpm |
| Air-gap bundles | Manifest-driven | zarf-dev/zarf |
| COPR publishing | copr-cli + GitHub Actions | EmixamPP/synology-drive |
| Release automation | release-please + cosign | zarf-dev/zarf |
