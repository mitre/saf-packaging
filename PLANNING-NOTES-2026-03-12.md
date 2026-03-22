# SAF Packaging — Strategic Planning Notes (2026-03-12)

These notes were produced during a heimdall2 session planning the future direction of saf-packaging. Review and incorporate as appropriate — this is context for the next session, not instructions to follow blindly.

## Key Decisions Made

1. **All 3 formats (RPM, DEB, APK) from day one** — not deferred. nFPM makes this practical for simple packages.
2. **COPR for RPM hosting** — free, hosted, no infra to maintain. Apache-2.0 qualifies.
3. **101 InSpec profiles** exist under mitre/ org — all should be packaged.
4. **Individual profile RPMs** (not one bundle) — each profile has its own version tied to benchmark (e.g., RHEL 8 STIG V2R2). Can't version a bundle with 101 different cadences.
5. **Metapackage groups** for convenience: `saf-profiles-rhel`, `saf-profiles-windows`, `saf-profiles-cloud`, `saf-profiles-database`, `saf-profiles-all`. Just dependency lists, no files.
6. **UBI doesn't need separate packaging** — existing RPMs work with microdnf on UBI8/UBI9.
7. **Upstream release triggers packaging** via `repository_dispatch` from heimdall2, vulcan, saf release workflows.

## Research Findings

### Packaging Frameworks
- **nFPM** (goreleaser/nfpm): Single YAML → RPM + DEB + APK. No spec files needed. Good for saf-cli, profiles, metapackages. Cannot handle SELinux, systemd macros, complex scriptlets.
- **FPM**: Similar to nFPM but Ruby-based, older. nFPM is the modern choice.
- **Real spec files**: Required for heimdall-server and vulcan (SELinux, fapolicyd, systemd macros, build phases).
- **No "define once, build everywhere" tool exists for complex packages.** Two-tier approach is correct.

### COPR
- Free for open-source projects (we qualify: Apache-2.0)
- Hosted RPM builds for EL8/EL9, x86_64 + aarch64
- Auto-hosted yum repo: `dnf copr enable @mitre/saf`
- No review process (unlike EPEL/Fedora proper)
- Air-gap: `dnf reposync` the COPR repo to a tarball
- https://copr.fedorainfracloud.org/

### Industry Patterns
- GitLab Omnibus: Bundles entire runtime. Massive overhead, dedicated team. Overkill for us.
- HashiCorp: Static Go binaries → simple RPM/DEB wrappers. Closest to our saf-cli approach.
- Elastic: Each product is separate RPM/DEB with bundled runtime.
- No government-specific packaging framework exists.

## Products to Package

| Product | Repo | Type | Format Strategy |
|---------|------|------|----------------|
| heimdall-server | mitre/heimdall2 | NestJS+Vue, PG, systemd | RPM spec (done) + nFPM for DEB/APK |
| vulcan | mitre/vulcan | Rails 8+Vue 2, PG, systemd | RPM spec (clone heimdall) + nFPM |
| saf-cli | mitre/saf | oclif Node.js CLI | RPM spec (exists) + nFPM for DEB/APK |
| InSpec profiles | mitre/*-baseline (101 repos) | Files only, noarch | nFPM template for all 3 formats |

## Workflows Needed (beyond what exists)

- `publish-apt.yml` — apt-ftparchive → GitHub Pages for DEB repo
- `publish-apk.yml` — apk index → GitHub Pages for APK repo
- `build-profiles.yml` — loops over profiles.yaml, builds all 101
- `build-saf-cli.yml` — RPM + DEB + APK
- `build-vulcan.yml` — RPM + DEB + APK
- `airgap-bundle.yml` — createrepo_c + apt bundle + apk bundle → tar.gz

## nFPM Configs Needed

- `heimdall-server/nfpm.yaml` — DEB + APK from same file tree as RPM
- `saf-cli/nfpm.yaml` — DEB + APK from oclif tarball
- `profiles/nfpm.yaml.in` — template for all profiles (@@PACKAGE@@, @@VERSION@@ tokens)
- Group metapackage nFPM configs (no contents, just depends)

## Air-Gapped Delivery Model

```
saf-airgap-el9-x86_64-YYYYMMDD.tar.gz
├── repodata/
├── heimdall-server-*.el9.x86_64.rpm
├── vulcan-*.el9.x86_64.rpm
├── saf-cli-*.el9.noarch.rpm
├── saf-profile-rhel9-stig-*.el9.noarch.rpm
├── ... (all profile RPMs)
└── RPM-GPG-KEY-SAF-MITRE

# Customer deploys:
tar xzf saf-airgap-*.tar.gz -C /opt/saf-repo
cp saf-local.repo /etc/yum.repos.d/
rpm --import /opt/saf-repo/RPM-GPG-KEY-SAF-MITRE
dnf install heimdall-server saf-cli saf-profiles-rhel
```

Same pattern for DEB and APK bundles.

## Profile Count (verified 2026-03-12)

101 repos matching `*-baseline` under mitre/ org. Full list available via:
```bash
gh repo list mitre --limit 500 --json name --jq '.[].name' | grep -i '\-baseline' | sort
```

## Phased Approach (suggested)

1. **Finish Phase 1** — heimdall RPM platform tests (zrd.1/2/3), then push
2. **Add nFPM** — DEB + APK configs for heimdall-server
3. **saf-cli** — port saf.spec, add nFPM
4. **Profiles** — template loop for all 101, metapackage groups
5. **Air-gap bundles** — RPM + DEB + APK
6. **Vulcan** — biggest new effort, clone heimdall pattern for Rails
7. **COPR + APT/APK repo hosting** — can happen in parallel with any phase
