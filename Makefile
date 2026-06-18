GO      ?= go
VERSION ?= 0.1.0
LDFLAGS := -ldflags "-X github.com/amezianechayer/corren-cli/cmd.Version=$(VERSION)"
DIST    := dist

.PHONY: build install test vet fmt clean release

build:
	$(GO) build $(LDFLAGS) -o corren .

install: build
	install -m 0755 corren $(shell go env GOPATH)/bin/corren

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

# Cross-compile the release binaries consumed by the @corren/cli npm package.
# Asset names match npm/install.js: corren_<os>_<arch>[.exe]
release: clean
	@mkdir -p $(DIST)
	GOOS=linux  GOARCH=amd64 $(GO) build $(LDFLAGS) -o $(DIST)/corren_linux_amd64 .
	GOOS=linux  GOARCH=arm64 $(GO) build $(LDFLAGS) -o $(DIST)/corren_linux_arm64 .
	GOOS=darwin GOARCH=amd64 $(GO) build $(LDFLAGS) -o $(DIST)/corren_darwin_amd64 .
	GOOS=darwin GOARCH=arm64 $(GO) build $(LDFLAGS) -o $(DIST)/corren_darwin_arm64 .
	GOOS=windows GOARCH=amd64 $(GO) build $(LDFLAGS) -o $(DIST)/corren_windows_amd64.exe .
	@echo "release binaries in $(DIST)/ — upload them to the GitHub Release v$(VERSION)"

clean:
	rm -rf $(DIST) corren
