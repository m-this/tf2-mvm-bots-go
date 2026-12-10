GO ?= go
GOLANGCI_VERSION ?= v2.16.0
GOLANGCI := github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION)
PLUGIN ?= plugin

# The standalone SourcePawn build tools/spshell.sh caches. Present means the
# differential tests run; absent means they skip and say so.
SPWORK ?= $(CURDIR)/toolchain
SPROOT := $(SPWORK)/sourcepawn
SPENV := SPCOMP=$(SPROOT)/objdir/spcomp/linux-x86_64/spcomp \
	SPSHELL=$(SPROOT)/objdir/spshell/linux-x86_64/spshell \
	SPINCLUDE=$(SPROOT)/include/core

.PHONY: help gen adopt check test lint vet deadcode toolchain clean

help:
	@grep -E '^[a-z-]+:' Makefile | cut -d: -f1 | grep -v help

gen:
	$(GO) run ./cmd/gen -plugin $(PLUGIN) -out gen

# The generated files the plugin tree commits, refreshed from the generator.
# The drift test fails until this has run.
adopt:
	$(GO) run ./cmd/gen -plugin $(PLUGIN) -out gen -adopt

# The target-specific variable reaches test through the prerequisite, which is
# the whole point: the gate runs the same tests and refuses to skip the ones
# that need spcomp.
check: REQUIRE := MVMBOTS_REQUIRE_SPSHELL=1 MVMBOTS_REQUIRE_PLUGIN=1
check: toolchain gen vet lint deadcode test
	$(GO) run ./cmd/gen -plugin $(PLUGIN) -out gen
	@cp -r gen .gen.first && $(GO) run ./cmd/gen -plugin $(PLUGIN) -out gen \
		&& diff -r .gen.first gen >/dev/null \
		|| { rm -rf .gen.first; echo "generated output is not reproducible"; exit 1; }
	@rm -rf .gen.first

# gen first, and not only in check: report imports the generated wave record, so
# a clone that has never generated does not build at all. It is cheap and
# reproducible, so there is no reason to make anybody remember it.
test: gen
	MVMBOTS_PLUGIN=$(PLUGIN) $(SPENV) $(REQUIRE) $(GO) test -race ./...

# Builds SourcePawn's own compiler and VM at the pinned commit. Idempotent: a
# second run finds the binaries and exits.
toolchain:
	SPWORK=$(SPWORK) tools/spshell.sh

# Generated code is proved by compiling, not by vet and the linter. Its shape is
# SourcePawn's: bitbuffer.inc really does have ReadByte and WriteByte, and vet
# reads those as broken io interfaces. Renaming them would make the binding
# wrong to be tidy.
vet: gen
	$(GO) vet ./cmd/... ./internal/... ./report/... ./spshell/... ./sweepreport/...
	$(GO) build ./gen/...

lint: gen
	$(GO) run $(GOLANGCI) run ./cmd/... ./internal/... ./report/... ./spshell/... ./sweepreport/...

# Functions nothing reaches, minus the packages that become SourcePawn and are
# therefore called from no Go main. It refuses a new one rather than printing a
# list, because a check with two thousand known findings is a check nobody runs.
deadcode: gen
	$(GO) run ./cmd/deadsweep

clean:
	rm -rf gen bin toolchain
