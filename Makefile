APP_MODULE := scavium-netgen
BIN_DIR := bin
DIST_DIR := dist

CMDS := \
	scavium-netgen \
	wallet-new \
	wallet-balance \
	tx-send \
	tx-receipt \
	faucet-send \
	scavium-net-inspect \
	scavium-faucet \
	scavium-stress-test

# Operational tooling is built alongside the main services but retains
# distinct binary names; source paths are under cmd/scavium-faucet/maintenance.
MAINTENANCE_CMDS := \
	accounting-reconcile \
	abuse-ip-normalize \
	approver-rollover \
	recovery-inspect \
	sending-quarantine \
	rpc-rehearsal \
	sqlite-upgrade-rehearsal \
	staging-acceptance
MAINTENANCE_BINS := $(addprefix $(BIN_DIR)/,$(MAINTENANCE_CMDS))

GO := go
GOFMT := gofmt
TARGET_OS ?= linux
TARGET_ARCH ?= amd64
TEST_TIMEOUT ?= 1800s
TEST_PACKAGE_PARALLELISM ?= 1
GO_TEST_TIMEOUT ?= 180s

.PHONY: all build clean fmt tidy test check-canonicality release release-linux-amd64 help

all: build

help:
	@echo "Available targets:"
	@echo "  make build              Build service and maintenance binaries into ./bin"
	@echo "  make clean              Remove ./bin and ./dist"
	@echo "  make fmt                Run gofmt on all Go files"
	@echo "  make tidy               Run go mod tidy"
	@echo "  make test               Run the complete uncached suite (TEST_TIMEOUT=1800s per package, TEST_PACKAGE_PARALLELISM=1)"
	@echo "  make check-canonicality Check published block identity architecture (GO_TEST_TIMEOUT=180s)"
	@echo "  make release            Build release binaries into ./dist/<os>-<arch>"
	@echo "  make release-linux-amd64"
	@echo ""
	@echo "Examples:"
	@echo "  make build"
	@echo "  make release TARGET_OS=linux TARGET_ARCH=amd64"

build: $(BIN_DIR) $(addprefix $(BIN_DIR)/,$(CMDS)) $(MAINTENANCE_BINS)

$(BIN_DIR):
	@mkdir -p $(BIN_DIR)

$(BIN_DIR)/%:
	@echo "==> Building $*"
	$(GO) build -o $(BIN_DIR)/$* ./cmd/$*

# Static pattern rule overrides the generic cmd rule for maintenance commands.
$(MAINTENANCE_BINS): $(BIN_DIR)/%: 
	@echo "==> Building maintenance $*"
	$(GO) build -o $@ ./cmd/scavium-faucet/maintenance/$*

fmt:
	@echo "==> Formatting Go files"
	@find . -type f -name '*.go' -not -path './bin/*' -not -path './dist/*' | xargs $(GOFMT) -w

tidy:
	@echo "==> Running go mod tidy"
	$(GO) mod tidy

check-canonicality:
	@echo "==> Checking published canonical block identity"
	$(GO) test -count=1 -timeout $(GO_TEST_TIMEOUT) ./scripts/impl26/canonicalguard
	$(GO) run ./scripts/impl26/canonicalguard --root . --go "$(GO)" --timeout $(GO_TEST_TIMEOUT)

test: check-canonicality
	@echo "==> Running tests"
	$(GO) test ./... -count=1 -p=$(TEST_PACKAGE_PARALLELISM) -timeout=$(TEST_TIMEOUT)

clean:
	@echo "==> Cleaning build artifacts"
	rm -rf $(BIN_DIR) $(DIST_DIR)

release: tidy test
	@echo "==> Building release for $(TARGET_OS)/$(TARGET_ARCH)"
	@mkdir -p $(DIST_DIR)/$(TARGET_OS)-$(TARGET_ARCH)
	@for cmd in $(CMDS); do \
		echo "==> Releasing $$cmd"; \
		GOOS=$(TARGET_OS) GOARCH=$(TARGET_ARCH) $(GO) build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/$(TARGET_OS)-$(TARGET_ARCH)/$$cmd ./cmd/$$cmd ; \
	done
	@for cmd in $(MAINTENANCE_CMDS); do \
		echo "==> Releasing maintenance $$cmd"; \
		GOOS=$(TARGET_OS) GOARCH=$(TARGET_ARCH) $(GO) build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/$(TARGET_OS)-$(TARGET_ARCH)/$$cmd ./cmd/scavium-faucet/maintenance/$$cmd ; \
	done

release-linux-amd64:
	$(MAKE) release TARGET_OS=linux TARGET_ARCH=amd64
