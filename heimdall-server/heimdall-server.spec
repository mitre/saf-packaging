Name:           heimdall-server
Version:        2.12.6
Release:        9%{?dist}
Summary:        Heimdall server for security result persistence and review

License:        Apache-2.0
URL:            https://github.com/mitre/heimdall2
Source0:        heimdall2-%{version}.tar.gz
Source1:        heimdall-server.service
Source2:        heimdall-backend.env
Source3:        heimdall-server.sh
Source4:        heimdall-db-setup.sh
Source5:        heimdall-configure.sh
Source6:        heimdall-postgres-setup.sh
Source7:        heimdall-setup.sh
Source8:        heimdall-server-tmpfiles.conf
Source9:        heimdall_server.te
Source10:       heimdall_server.fc
Source11:       heimdall_server.if
Source12:       heimdall-fapolicyd-trust.sh
Source13:       heimdall-server.xml
Source14:       heimdall-server.repo
Source15:       heimdall-cli.tar.gz
Source16:       heimdall-Caddyfile

# JS application with native addons: disable debug/debuginfo subpackages.
%global debug_package %{nil}
%global _debugsource_packages 0

ExclusiveArch:  aarch64 x86_64

# Vendored node_modules are shipped with the application and must not drive
# automatic RPM dependency/provide generation.
%global __requires_exclude_from ^%{_datadir}/%{name}/(apps/backend/node_modules|libs)/.*$
%global __provides_exclude_from ^%{_datadir}/%{name}/(apps/backend/node_modules|libs)/.*$

# Note: node_modules are vendored at build time via `yarn install --frozen-lockfile`.
# A full Provides: bundled(npm(...)) manifest is not generated; the lockfile in
# the source archive is the authoritative dependency record.

BuildRequires:  gcc-c++
BuildRequires:  make
BuildRequires:  nodejs >= 22
BuildRequires:  python3
BuildRequires:  selinux-policy-devel
BuildRequires:  systemd-rpm-macros
BuildRequires:  yarn

%{?systemd_requires}

Requires:       nodejs >= 22
Requires:       openssl
Requires:       policycoreutils-python-utils
Requires:       selinux-policy-targeted
Requires:       util-linux
Requires(pre):  shadow-utils

# PostgreSQL is needed for local deployments but users may provide a remote
# database.  Recommends pulls it in by default while allowing opt-out.
Recommends:     postgresql-server >= 13
Recommends:     postgresql >= 13
Recommends:     caddy
Recommends:     firewalld-filesystem

%description
Heimdall Server provides data persistence, authentication, RBAC, and API
access for Heimdall evaluations.

After installation, run:
  sudo heimdall-server-setup

%prep
%autosetup -n heimdall2-%{version}

%build
export NODE_ENV=production
export YARN_CACHE_FOLDER="$(mktemp -d)"
# Use system CA bundle so yarn/node trust corporate TLS inspection proxies.
if [ -f /etc/pki/tls/certs/ca-bundle.crt ]; then
  export NODE_EXTRA_CA_CERTS=/etc/pki/tls/certs/ca-bundle.crt
fi
yarn install --frozen-lockfile --production --network-timeout 600000
yarn frontend build
yarn backend build
rm -rf "${YARN_CACHE_FOLDER}"

# Build SELinux policy module
mkdir -p selinux
cp %{SOURCE9} %{SOURCE10} %{SOURCE11} selinux/
make -f /usr/share/selinux/devel/Makefile -C selinux heimdall_server.pp

%install
rm -rf %{buildroot}

install -d %{buildroot}%{_datadir}/%{name}
install -d %{buildroot}%{_datadir}/%{name}/apps/backend
install -d %{buildroot}%{_datadir}/%{name}/libs
install -d %{buildroot}%{_sysconfdir}/%{name}
install -d %{buildroot}%{_unitdir}
install -d %{buildroot}%{_tmpfilesdir}
install -d %{buildroot}%{_bindir}
install -d %{buildroot}%{_libexecdir}/%{name}

cp -a apps/backend/package.json %{buildroot}%{_datadir}/%{name}/apps/backend/
cp -a apps/backend/node_modules %{buildroot}%{_datadir}/%{name}/apps/backend/
cp -a apps/backend/.sequelizerc %{buildroot}%{_datadir}/%{name}/apps/backend/
cp -a apps/backend/db %{buildroot}%{_datadir}/%{name}/apps/backend/
cp -a apps/backend/config %{buildroot}%{_datadir}/%{name}/apps/backend/
cp -a apps/backend/migrations %{buildroot}%{_datadir}/%{name}/apps/backend/
cp -a apps/backend/seeders %{buildroot}%{_datadir}/%{name}/apps/backend/
cp -a apps/backend/dist %{buildroot}%{_datadir}/%{name}/apps/backend/

# Strip executable bits from JS files that lack shebangs.
find %{buildroot}%{_datadir}/%{name}/apps/backend/node_modules \
  -type f \( -name '*.js' -o -name '*.cjs' -o -name '*.mjs' \) -perm /111 | \
while IFS= read -r file; do
  case "$(LC_ALL=C sed -n '1p' "${file}" 2>/dev/null || true)" in
    '#!'*) ;;
    *) chmod a-x "${file}" ;;
  esac
done

cp -a libs/common %{buildroot}%{_datadir}/%{name}/libs/
cp -a libs/password-complexity %{buildroot}%{_datadir}/%{name}/libs/
cp -a dist %{buildroot}%{_datadir}/%{name}/

install -m 0644 %{SOURCE1} %{buildroot}%{_unitdir}/%{name}.service
install -m 0640 %{SOURCE2} %{buildroot}%{_sysconfdir}/%{name}/backend.env
install -m 0644 %{SOURCE8} %{buildroot}%{_tmpfilesdir}/%{name}.conf
install -m 0755 %{SOURCE3} %{buildroot}%{_bindir}/%{name}
install -m 0755 %{SOURCE4} %{buildroot}%{_bindir}/%{name}-db-setup
install -m 0755 %{SOURCE7} %{buildroot}%{_bindir}/%{name}-setup
install -m 0755 %{SOURCE5} %{buildroot}%{_libexecdir}/%{name}/configure.sh
install -m 0755 %{SOURCE6} %{buildroot}%{_libexecdir}/%{name}/postgres-setup.sh

# SELinux policy module
install -d %{buildroot}%{_datadir}/selinux/packages
install -m 0644 selinux/heimdall_server.pp %{buildroot}%{_datadir}/selinux/packages/%{name}.pp

# fapolicyd trust script (adds bundled binaries to trust.d at install time)
install -m 0755 %{SOURCE12} %{buildroot}%{_libexecdir}/%{name}/fapolicyd-trust.sh

# firewalld service definition
install -d %{buildroot}%{_prefix}/lib/firewalld/services
install -m 0644 %{SOURCE13} %{buildroot}%{_prefix}/lib/firewalld/services/%{name}.xml

# Yum/DNF repo file
install -d %{buildroot}%{_sysconfdir}/yum.repos.d
install -m 0644 %{SOURCE14} %{buildroot}%{_sysconfdir}/yum.repos.d/%{name}.repo

# Caddy reverse proxy template
install -m 0644 %{SOURCE16} %{buildroot}%{_libexecdir}/%{name}/heimdall-Caddyfile

# heimdall-cli admin tool (extracted from heimdall-cli.tar.gz)
tar -xzf %{SOURCE15} -C %{_builddir}/
install -d %{buildroot}%{_prefix}/lib/heimdall-cli/vendor
install -m 0644 %{_builddir}/heimdall-cli/heimdall_cli.py    %{buildroot}%{_prefix}/lib/heimdall-cli/
install -m 0644 %{_builddir}/heimdall-cli/config_schema.py   %{buildroot}%{_prefix}/lib/heimdall-cli/
install -m 0644 %{_builddir}/heimdall-cli/vendor/__init__.py  %{buildroot}%{_prefix}/lib/heimdall-cli/vendor/
install -m 0644 %{_builddir}/heimdall-cli/vendor/plac_core.py %{buildroot}%{_prefix}/lib/heimdall-cli/vendor/
install -m 0755 %{_builddir}/heimdall-cli/heimdall-cli        %{buildroot}%{_bindir}/heimdall-cli
install -d %{buildroot}%{_sysconfdir}/bash_completion.d
install -m 0644 %{_builddir}/heimdall-cli/heimdall-cli.bash   %{buildroot}%{_sysconfdir}/bash_completion.d/heimdall-cli

ln -s %{_sysconfdir}/%{name}/backend.env \
  %{buildroot}%{_datadir}/%{name}/apps/backend/.env

%pre
getent group heimdall >/dev/null || groupadd -r heimdall
getent passwd heimdall >/dev/null || \
  useradd -r -g heimdall -d %{_datadir}/%{name} -s /sbin/nologin \
  -c "Heimdall service user" heimdall

%post
%systemd_post %{name}.service

# Load SELinux policy module
semodule -n -i %{_datadir}/selinux/packages/%{name}.pp 2>/dev/null || true
if /usr/sbin/selinuxenabled 2>/dev/null; then
  /usr/sbin/load_policy 2>/dev/null || true
  restorecon -R %{_datadir}/%{name}/ \
                %{_sysconfdir}/%{name}/ \
                %{_unitdir}/%{name}.service 2>/dev/null || true
  # Register port 3000 (ignore if already registered)
  semanage port -a -t heimdall_server_port_t -p tcp 3000 2>/dev/null || true
fi

# Register bundled binaries with fapolicyd trust database
if command -v fapolicyd-cli >/dev/null 2>&1; then
  %{_libexecdir}/%{name}/fapolicyd-trust.sh add 2>/dev/null || true
fi

if [ $1 -eq 1 ]; then
  echo ""
  echo "=========================================="
  echo " Heimdall Server installed successfully."
  echo ""
  echo " Complete setup by running:"
  echo "   sudo heimdall-server-setup"
  echo "=========================================="
  echo ""
elif [ $1 -eq 2 ]; then
  echo ""
  echo "=========================================="
  echo " Heimdall Server upgraded."
  echo ""
  echo " Run database migrations:"
  echo "   sudo heimdall-server-db-setup"
  echo ""
  echo " The service will restart automatically."
  echo "=========================================="
  echo ""
fi

%preun
%systemd_preun %{name}.service

%postun
%systemd_postun_with_restart %{name}.service

# Remove SELinux policy on full uninstall
if [ $1 -eq 0 ]; then
  semodule -n -r heimdall_server 2>/dev/null || true
  if /usr/sbin/selinuxenabled 2>/dev/null; then
    /usr/sbin/load_policy 2>/dev/null || true
    semanage port -d -t heimdall_server_port_t -p tcp 3000 2>/dev/null || true
  fi
  # Remove fapolicyd trust entries
  if command -v fapolicyd-cli >/dev/null 2>&1; then
    %{_libexecdir}/%{name}/fapolicyd-trust.sh remove 2>/dev/null || true
  fi
fi

%files
%license LICENSE.md
%doc README.md
%{_unitdir}/%{name}.service
%{_tmpfilesdir}/%{name}.conf
%{_bindir}/%{name}
%{_bindir}/%{name}-db-setup
%{_bindir}/%{name}-setup
%dir %{_libexecdir}/%{name}
%{_libexecdir}/%{name}/configure.sh
%{_libexecdir}/%{name}/postgres-setup.sh
%dir %{_sysconfdir}/%{name}
%attr(0640,root,heimdall) %config(noreplace) %{_sysconfdir}/%{name}/backend.env
%dir %{_datadir}/%{name}
%{_datadir}/%{name}/apps
%{_datadir}/%{name}/dist
%{_datadir}/%{name}/libs
%{_datadir}/selinux/packages/%{name}.pp
%{_libexecdir}/%{name}/fapolicyd-trust.sh
%{_libexecdir}/%{name}/heimdall-Caddyfile
%{_prefix}/lib/firewalld/services/%{name}.xml
%config(noreplace) %{_sysconfdir}/yum.repos.d/%{name}.repo
%{_bindir}/heimdall-cli
%{_prefix}/lib/heimdall-cli
%{_sysconfdir}/bash_completion.d/heimdall-cli

%changelog
* Thu Feb 27 2026 Heimdall Maintainers <saf@mitre.org> - 2.12.6-9
- Fix Caddy TLS for private hostnames: add "tls internal" explicitly.
  Caddy does NOT auto-detect private hostnames (.internal, .local, .lan,
  .corp, .localdomain, .home.arpa, .private, .test, single-label) — it
  tries Let's Encrypt ACME and fails. Setup script now detects these
  patterns and configures Caddy's internal CA automatically.
- Add --external-url, --tls-cert, --tls-key, --skip-tls flags to setup
  script for enterprise deployments (load balancer, corporate PKI, existing
  reverse proxy).
- Fix code review findings: remove local keyword outside functions, fix
  duplicate EXTERNAL_URL appends, add semanage -m fallback for reruns,
  skip --tls-cert validation when --skip-tls is set.

* Thu Feb 27 2026 Heimdall Maintainers <saf@mitre.org> - 2.12.6-8
- Add Caddy TLS reverse proxy support (Recommends: caddy, Caddyfile template).
- Setup script adds TLS/proxy step: Caddy config, EXTERNAL_URL, internal CA.
- Add cloud environment detection (EC2/Azure/GCP) with firewall hints.
- SELinux: enable httpd_can_network_connect for reverse proxy.
- Firewalld: open HTTPS (443) instead of app port (3000).
- Ship COPR repo file (enabled=0) instead of non-existent saf.mitre.org.

* Wed Feb 26 2026 Heimdall Maintainers <saf@mitre.org> - 2.12.6-7
- Fix heimdall-cli reset_password: hash via app bcryptjs, validate complexity,
  update DB directly. Passwords verified via API login.
- Add configurable password rules via env vars (PASSWORD_MIN_LENGTH,
  PASSWORD_REQUIRE_CLASSES, PASSWORD_MAX_CONSECUTIVE) with current defaults.
- Move packaging to saf-packaging mono-repo.
- Bundle heimdall-cli files into single Source15 tarball (replaces 6 flat Sources).
- Standalone build: fetch source from GitHub releases instead of requiring
  local heimdall2 git checkout.

* Thu Feb 26 2026 Heimdall Maintainers <saf@mitre.org> - 2.12.6-5
- Add heimdall-cli admin tool (status, config, backup/restore, diagnostics).
- Add config schema data file for CLI validation and tab completion.
- Add yum repo file for saf.mitre.org/rpms/.
- Add upgrade message in %%post for $1 -eq 2.
- Add ENVIRONMENT_VARIABLES.md as authoritative config reference.
- Update .env-example with 14 previously undocumented variables.

* Thu Feb 26 2026 Heimdall Maintainers <saf@mitre.org> - 2.12.6-4
- Add SELinux policy module with custom heimdall_server_t domain.
- Add fapolicyd rules for bundled Node.js binary execution.
- Add firewalld service definition for port 3000.
- SELinux policy auto-loaded on install, removed on uninstall.

* Thu Feb 26 2026 Heimdall Maintainers <saf@mitre.org> - 2.12.6-3
- Remove all automation from %%post per Fedora packaging guidelines.
- Move PostgreSQL to Recommends for flexible local/remote deployments.
- Add systemd hardening (ProtectSystem=strict, RestrictAddressFamilies, etc).
- Add tmpfiles.d for /run/heimdall-server.
- Support PostgreSQL 13-18 auto-detection in setup scripts.

* Thu Feb 26 2026 Heimdall Maintainers <saf@mitre.org> - 2.12.6-2
- Run post-install setup in auto mode (interactive when TTY is available).
- Avoid RPM post scriptlet hard-fail for recoverable setup/startup issues.
- Treat existing database as idempotent during db:create.
- Validate DATABASE_PASSWORD at service startup with clear remediation guidance.

* Wed Feb 25 2026 Heimdall Maintainers <saf@mitre.org> - 2.12.6-1
- Initial Oracle/RHEL style RPM packaging scaffold with interactive install
