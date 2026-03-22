# Linux Packaging Best Practices

*Generated 2026-03-16 from web research — contextualized for saf-packaging*

## 1. RPM Packaging Project Structure

**Our current structure is already well-organized.** `heimdall-server/`, `heimdall-cli/`, `profiles/`, `airgap/` as top-level directories with per-product spec files is consistent with mature projects.

**Key best practices from Fedora/Red Hat:**

- **One spec file per package.** Our `heimdall-server.spec` and `saf-profile.spec.in` follow this correctly.
- **Use RPM macros everywhere.** Our spec uses `%{_datadir}`, `%{_bindir}`, `%{_sysconfdir}`, `%{_unitdir}`, etc.
- **Scriptlets follow Fedora patterns.** `%pre` (user creation), `%post` (systemd_post + SELinux), `%preun`/`%postun` (systemd macros).
- **`Recommends` vs `Requires`.** Our use of `Recommends: postgresql-server`, `Recommends: caddy` is correct for optional dependencies.

**Improvement:** Add a top-level `Makefile` or `justfile` that orchestrates builds across all products (`make heimdall-server`, `make profiles`, `make airgap-bundle`, `make all`).

**References:**
- [Red Hat RPM Packaging Guide](https://rpm-packaging-guide.github.io/)
- [Fedora Packaging Guidelines](https://jfearn.fedorapeople.org/en-US/RPM/4/html/RPM_Guide/ch-packaging-guidelines.html)
- [Red Hat Advanced Topics](https://access.redhat.com/documentation/en-us/red_hat_enterprise_linux/7/html/rpm_packaging_guide/advanced-topics)

## 2. GoReleaser + nFPM Best Practices

**nFPM is right for simple packages** (saf-cli, profiles, metapackages). Traditional RPM specs are required for complex packages (heimdall-server, vulcan) due to SELinux, fapolicyd, and complex build phases.

**nFPM single-file example:**
```yaml
name: saf-profile-rhel9-stig
arch: noarch
version: 1.4.0
maintainer: SAF Team <saf@mitre.org>
description: RHEL 9 STIG InSpec Profile
license: Apache-2.0
contents:
  - src: ./profile-files/
    dst: /usr/share/inspec/profiles/saf-profile-rhel9-stig/
    type: tree
rpm:
  group: Applications/Security
  signature:
    key_file: keys/RPM-GPG-KEY-SAF-MITRE
```

Build all formats: `nfpm pkg --packager rpm`, `nfpm pkg --packager deb`, `nfpm pkg --packager apk`.

**GoReleaser integration:**
```yaml
nfpms:
  - id: heimdall-cli
    formats: [rpm, deb, apk]
    bindir: /usr/bin
    contents:
      - src: packaging/heimdall-cli.service
        dst: /usr/lib/systemd/system/heimdall-cli.service
    scripts:
      preinstall: packaging/preinstall.sh
      postinstall: packaging/postinstall.sh
    rpm:
      signature:
        key_file: "{{ .Env.GPG_KEY_FILE }}"
```

**Key nFPM features:**
- `config|noreplace` maps to `%config(noreplace)` in RPM and proper conffile handling in DEB
- Scriptlet mapping: `preinstall` = `%pre`, `postinstall` = `%post`, `preremove` = `%preun`, `postremove` = `%postun`

**Recommendation:** Use nFPM standalone for profiles and metapackages (no Go build). Use GoReleaser for heimdall-cli. Keep traditional spec for heimdall-server and vulcan.

**References:**
- [nFPM docs](https://nfpm.goreleaser.com/)
- [GoReleaser nFPM docs](https://goreleaser.com/customization/nfpm/)
- [nFPM tips](https://nfpm.goreleaser.com/docs/tips/)

## 3. RPM Testing Strategies

**Four-layer test pipeline:**

### Layer 1: rpmlint (static analysis)
```bash
rpmlint heimdall-server-2.12.6-10.el9.src.rpm
rpmlint heimdall-server-2.12.6-10.el9.x86_64.rpm
```
Catches common spec file errors. Run against both source and binary RPMs.

### Layer 2: Mock builds (clean-room compilation)
```bash
mock -r epel-9-x86_64 --rebuild heimdall-server-2.12.6-10.el9.src.rpm
mock -r epel-9-aarch64 --rebuild heimdall-server-2.12.6-10.el9.src.rpm
```
Builds in isolated chroot, catching missing `BuildRequires`. Caches buildroot for fast rebuilds.

**References:**
- [Fedora Using Mock](https://fedoraproject.org/wiki/Using_Mock_to_test_package_builds)
- [rpmlint on GitHub](https://github.com/rpm-software-management/rpmlint)

### Layer 3: Container install testing
```bash
podman run --rm -v ./rpms:/rpms:ro rockylinux:9 bash -c '
  rpm -ivh /rpms/heimdall-server-*.rpm
  heimdall-cli --version
  rpm -e heimdall-server
'
```
Verify install/upgrade/remove cycles without full VMs.

### Layer 4: VM integration testing
Our OrbStack VM workflow with `orb push` + SSH is the right approach for full system tests (systemd, SELinux, firewalld, PostgreSQL).

**CI pipeline pattern:**
```
Git Push → Build SRPM → rpmlint → Mock build → Install test (container) → Publish
```

**Recommendation:** Add rpmlint as fast-fail CI gate. Container install tests run in GitHub Actions using `container: rockylinux:9`.

## 4. Multi-Package Project Management (101 InSpec Profiles)

**Closest analogy:** [OpenStack rpm-packaging](https://github.com/openstack/rpm-packaging) — 100+ packages using Jinja2 spec templates with [renderspec](https://pypi.org/project/renderspec/).

**Our approach (profiles.yaml + spec.in template) is correct.** Improvements:

### Template expansion
- For RPM specs: Keep `sed` substitution (`@@TOKEN@@`). Simple, no dependencies.
- For nFPM: Create `profiles/nfpm.yaml.in` with same tokens.

### Versioning strategy
Each profile has its own version tied to upstream benchmark (e.g., `saf-profile-rhel9-stig-1.4.0`). `profiles.yaml` is single source of truth.

### Automation for 101 profiles
1. **Auto-discovery:** GitHub Action polls `gh repo list mitre`, compares against `profiles.yaml`, opens PRs for new/updated profiles
2. **Parallel builds:** nFPM builds are <1 second each, 101 profiles build in under a minute
3. **Metapackage groups:** nFPM with empty `contents:` and `depends:` lists
4. **Repo versioning:** Use calver (e.g., `2026.03.1`) independent of upstream versions

## 5. Air-Gapped RPM Delivery

**Our `airgap/build-bundle.sh` implements the correct pattern.** Matches Red Hat recommendations.

**Standard pattern:**
1. Build/collect RPMs on connected system
2. Run `createrepo_c` for yum metadata
3. Sign all RPMs with GPG (`rpm --addsign`)
4. Bundle into tarball with GPG key + `.repo` file
5. Transfer via sneakernet to disconnected network
6. Extract, import GPG key, enable repo

**GPG signing:**
```bash
rpm --define "_gpg_name SAF Team <saf@mitre.org>" --addsign *.rpm
gpg --detach-sign --armor repodata/repomd.xml  # optional but recommended
```

**Improvements needed:**
- **Dependency resolution:** Bundle must include dependency RPMs (nodejs, caddy, postgresql). Use `repotrack` or `dnf download --resolve`
- **Multi-format:** DEB (`apt-ftparchive`) and APK (`apk index`) bundles
- **Checksums:** SHA256SUMS file for integrity verification

**References:**
- [Red Hat air-gap docs](https://access.redhat.com/solutions/3176811)
- [Red Hat disconnected systems](https://access.redhat.com/solutions/29269)
- [NVIDIA DGX air-gap guide](https://docs.nvidia.com/dgx/dgx-el9-user-guide/installing-on-air-gapped-system.html)

## 6. COPR Publishing Workflow

**COPR ([copr.fedorainfracloud.org](https://copr.fedorainfracloud.org/)) is free for open-source (Apache-2.0 qualifies).**

### One-time setup
```bash
# Create project
copr-cli create @mitre/saf \
  --chroot epel-8-x86_64 \
  --chroot epel-8-aarch64 \
  --chroot epel-9-x86_64 \
  --chroot epel-9-aarch64 \
  --description "MITRE SAF security tools"
```

### GitHub Actions automation
```yaml
name: Publish to COPR
on:
  push:
    branches: [main]
jobs:
  build:
    container: fedora:latest
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Install tooling
        run: dnf -y install @rpm-development-tools copr-cli
      - name: Configure COPR
        run: |
          mkdir -p "$HOME/.config"
          echo "${{ secrets.COPR_API_TOKEN }}" > "$HOME/.config/copr"
      - name: Build SRPM
        run: make srpm
      - name: Submit to COPR
        run: copr-cli build @mitre/saf *.src.rpm
```

**Key detail:** COPR builds on Fedora/RHEL infra. BuildRequires must be satisfiable from standard repos. For nodejs >= 22, may need NodeSource or AppStream module as build dependency.

**References:**
- [COPR API](https://copr.fedorainfracloud.org/api)
- [GitHub Actions + COPR guide](https://pavel.raiskup.cz/blog/github-push-actions-and-copr.html)
- [COPR custom source method](https://docs.pagure.org/copr.copr/custom_source_method.html)

## 7. Project Planning Patterns

**Product-centric milestones, not sprint-centric:**

**Release cadence patterns:**
- **Rolling releases:** Each upstream product release triggers packaging build (HashiCorp/Elastic model)
- **Quarterly bundles:** Air-gap bundles quarterly (government customer expectation)
- **Profile updates:** Batch monthly when DISA releases new STIGs (typically quarterly)

**Our phased approach:**
1. Gate Phase 1 on: rpmlint clean, mock build passes, VM install test passes
2. Start Profiles (E5) and COPR (E3) in parallel — they're independent
3. Air-gap bundles depend on all RPMs being built
4. Vulcan starts after heimdall patterns proven
