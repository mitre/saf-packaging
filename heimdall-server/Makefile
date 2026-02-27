SPEC     := heimdall-server.spec
NAME     := $(shell rpmspec -q --qf '%{name}' $(SPEC) 2>/dev/null | head -1)
VERSION  := $(shell rpmspec -q --qf '%{version}' $(SPEC) 2>/dev/null | head -1)
TOPDIR   := $(shell pwd)/rpmbuild

.PHONY: srpm rpm clean lint sources heimdall-cli-tarball

sources:
	@echo "Downloading source tarball for $(NAME)-$(VERSION)..."
	@mkdir -p $(TOPDIR)/SOURCES
	../scripts/fetch-source.sh \
	  --package heimdall-server \
	  --version $(VERSION) \
	  --output-dir $(TOPDIR)/SOURCES
	@# fetch-source.sh produces heimdall-server-VERSION.tar.gz; spec expects heimdall2-VERSION.tar.gz
	mv $(TOPDIR)/SOURCES/heimdall-server-$(VERSION).tar.gz \
	  $(TOPDIR)/SOURCES/heimdall2-$(VERSION).tar.gz

# Bundle cli/ directory into heimdall-cli.tar.gz for the spec's Source15.
heimdall-cli-tarball:
	@mkdir -p $(TOPDIR)/SOURCES
	tar -czf $(TOPDIR)/SOURCES/heimdall-cli.tar.gz \
	  --transform='s|^cli|heimdall-cli|' \
	  cli/heimdall_cli.py cli/config_schema.py cli/heimdall-cli \
	  cli/heimdall-cli.bash cli/vendor/

srpm: sources heimdall-cli-tarball
	@mkdir -p $(TOPDIR)/{SPECS,SRPMS}
	cp $(SPEC) $(TOPDIR)/SPECS/
	cp selinux/* fapolicyd/* firewalld/* $(TOPDIR)/SOURCES/
	cp heimdall-backend.env heimdall-server.service heimdall-server.sh \
	   heimdall-configure.sh heimdall-postgres-setup.sh heimdall-setup.sh \
	   heimdall-db-setup.sh heimdall-server-tmpfiles.conf heimdall-server.repo \
	   heimdall-Caddyfile \
	   $(TOPDIR)/SOURCES/
	rpmbuild -bs --define "_topdir $(TOPDIR)" $(TOPDIR)/SPECS/$(SPEC)
	@echo "SRPM: $$(ls $(TOPDIR)/SRPMS/*.src.rpm)"

rpm: sources heimdall-cli-tarball
	@mkdir -p $(TOPDIR)/{SPECS,BUILD,RPMS,SRPMS}
	cp $(SPEC) $(TOPDIR)/SPECS/
	cp selinux/* fapolicyd/* firewalld/* $(TOPDIR)/SOURCES/
	cp heimdall-backend.env heimdall-server.service heimdall-server.sh \
	   heimdall-configure.sh heimdall-postgres-setup.sh heimdall-setup.sh \
	   heimdall-db-setup.sh heimdall-server-tmpfiles.conf heimdall-server.repo \
	   heimdall-Caddyfile \
	   $(TOPDIR)/SOURCES/
	rpmbuild -ba --define "_topdir $(TOPDIR)" $(TOPDIR)/SPECS/$(SPEC)
	@echo "RPMs: $$(ls $(TOPDIR)/RPMS/*/*.rpm)"

lint:
	rpmlint $(SPEC)

clean:
	rm -rf $(TOPDIR)
