# Air-Gap Installation

Install SAF tools on disconnected (air-gapped) systems using a pre-built bundle.

## Building the Bundle

On a connected build host with `createrepo_c` installed:

```bash
./airgap/build-bundle.sh \
  --rpm-dir ./rpms \
  --output-dir ./dist \
  --el-version 9 \
  --arch x86_64
```

This produces a tarball like `saf-airgap-el9-x86_64-20260226.tar.gz` containing all RPMs, yum metadata, and a local repo configuration.

## Transfer

Copy the tarball to the disconnected system using whatever method is available (USB, DVD, SCP across an air-gap boundary, etc.).

## Installation

On the disconnected target system:

```bash
# Extract the bundle
sudo mkdir -p /opt/saf-repo
sudo tar -xzf saf-airgap-el9-x86_64-*.tar.gz -C /opt/saf-repo --strip-components=1

# Import the GPG signing key
sudo rpm --import /opt/saf-repo/RPM-GPG-KEY-SAF-MITRE

# Install the repo configuration
sudo cp /opt/saf-repo/saf-local.repo /etc/yum.repos.d/

# Install Heimdall Server
sudo dnf install heimdall-server
```

## Verification

```bash
# Confirm the package is installed
rpm -q heimdall-server

# Verify GPG signature
rpm -K /opt/saf-repo/packages/heimdall-server-*.rpm

# Check the service
sudo systemctl status heimdall-server
```

## Upgrades

To upgrade on a disconnected system, build a new bundle with updated RPMs, transfer it, extract over the existing `/opt/saf-repo`, and run:

```bash
sudo dnf upgrade heimdall-server
```
