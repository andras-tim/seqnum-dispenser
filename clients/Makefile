# Client component: the Go tray app. Every tool runs through a target here.
# GO runs the local toolchain when it is new enough, otherwise the golang Docker image.
.PHONY: icons icons-check lint format format-check vet staticcheck test build build-linux build-windows build-mac dist-windows dist-mac build-mac-legacy dist-mac-legacy check-legacy smoke smoke-mac smoke-mac-legacy check clean

GO ?= ./scripts/go.sh
STATICCHECK_VERSION := 2026.2.2
GOWINRES_VERSION := v0.3.3
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
# Windows version resources need X.Y.Z: a release tag gives it, anything else is 0.0.0
WINVER := $(or $(shell echo '$(VERSION)' | sed -n 's/^v\{0,1\}\([0-9]*\.[0-9]*\.[0-9]*\).*/\1/p'),0.0.0)
LDFLAGS := -s -w -X main.version=$(VERSION)
DIST := dist
PKG := ./cmd/seqnum-tray

lint: vet staticcheck

format:
	$(GO) fmt ./...

format-check:
	@out=$$($(GO) gofmt -l .); if [ -n "$$out" ]; then echo "not gofmt-formatted:"; echo "$$out"; exit 1; fi

vet:
	$(GO) vet ./...
	GOOS=windows $(GO) vet ./...
	$(GO) -C tools/genicons vet ./...

# The image files rendered from ../assets/logo/*.svg; they are committed, icons-check fails on a stale one.
icons:
	$(GO) -C tools/genicons run . ../../..

icons-check:
	$(GO) -C tools/genicons run . -check ../../..

# built for the host, then run for each target OS
staticcheck:
	$(GO) exec sh -c 'GOBIN="$$PWD/.bin" go install honnef.co/go/tools/cmd/staticcheck@$(STATICCHECK_VERSION) \
		&& .bin/staticcheck ./... && GOOS=windows .bin/staticcheck ./...'

test:
	$(GO) test -count=1 ./...

check: format-check lint test icons-check check-legacy build-linux build-windows

build: build-linux

build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -trimpath -ldflags '$(LDFLAGS)' -o $(DIST)/linux/seqnum-tray $(PKG)

# Windows resources (icon, version info, DPI-aware manifest) are generated into cmd/seqnum-tray/*.syso first.
build-windows:
	cd cmd/seqnum-tray && ../../$(GO) run github.com/tc-hib/go-winres@$(GOWINRES_VERSION) make \
		--in ../../win/winres/winres.json --arch amd64 \
		--product-version $(WINVER) --file-version $(WINVER)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build -trimpath -ldflags '$(LDFLAGS) -H windowsgui' \
		-o $(DIST)/windows/seqnum-tray.exe $(PKG)

dist-windows: build-windows
	cd $(DIST)/windows && rm -f ../seqnum-tray-windows-amd64.zip && \
		python3 -c "import zipfile; z = zipfile.ZipFile('../seqnum-tray-windows-amd64.zip', 'w', zipfile.ZIP_DEFLATED); z.write('seqnum-tray.exe'); z.close()"

# macOS only: cgo per architecture, one universal binary, an ad-hoc signed app bundle.
build-mac:
	./mac/build-app.sh "$(VERSION)" "$(DIST)/mac"

dist-mac: build-mac
	cd $(DIST)/mac && rm -f ../seqnum-tray-macos-universal.zip && \
		ditto -c -k --keepParent "Seqnum Tray.app" ../seqnum-tray-macos-universal.zip
	./mac/build-pkg.sh "$(DIST)/mac/Seqnum Tray.app" "$(DIST)/seqnum-tray-macos-universal.pkg"

# macOS 10.13+ (Intel): Go 1.20 and go.legacy.mod; newer Go needs macOS 13
build-mac-legacy:
	LEGACY=1 ./mac/build-app.sh "$(VERSION)" "$(DIST)/mac-legacy"

dist-mac-legacy: build-mac-legacy
	cd $(DIST)/mac-legacy && rm -f ../seqnum-tray-macos-legacy-x86_64.zip && \
		ditto -c -k --keepParent "Seqnum Tray.app" ../seqnum-tray-macos-legacy-x86_64.zip
	./mac/build-pkg.sh "$(DIST)/mac-legacy/Seqnum Tray.app" "$(DIST)/seqnum-tray-macos-legacy-x86_64.pkg"

# The shared code still builds and passes its tests with Go 1.20 (the darwin cgo part only on a Mac).
check-legacy:
	GO_VERSION=1.20 $(GO) exec sh -c 'go vet -modfile=go.legacy.mod ./... \
		&& GOOS=darwin CGO_ENABLED=0 go vet -modfile=go.legacy.mod ./internal/... \
		&& go test -modfile=go.legacy.mod -count=1 ./...'

# The real server (from ../server) and the CLI mode of the real client binary.
smoke: build-linux
	./scripts/smoke.sh $(DIST)/linux/seqnum-tray

# the universal macOS binary of the app bundle (after build-mac), in its CLI mode
smoke-mac:
	./scripts/smoke.sh "$(DIST)/mac/Seqnum Tray.app/Contents/MacOS/seqnum-tray"

smoke-mac-legacy:
	./scripts/smoke.sh "$(DIST)/mac-legacy/Seqnum Tray.app/Contents/MacOS/seqnum-tray"

clean:
	rm -rf $(DIST) .bin cmd/seqnum-tray/*.syso win/winres/icon*.png
