# ReAssay backend — test / fuzz / mutation pipeline
#
# This host has no `make`, `just` or `task` (verified: all three MISSING, and no
# gcc either). The canonical entry points are the PowerShell scripts in
# scripts/, which work with the stock Windows toolchain. This Makefile is a thin
# convenience shim for hosts that DO have make (CI, WSL, macOS, Linux) and for
# anyone who reads Makefiles faster than PowerShell.
#
# Every target here is a one-line delegation so the two front ends cannot
# drift. If you change behaviour, change it in scripts/*.ps1.

GO ?= go
PS ?= pwsh -NoProfile -File
PS_FALLBACK ?= powershell -NoProfile -File

.PHONY: help test fuzz mutate tidy clean all

help:
	@echo "test    - go vet + go test ./... (with -race where supported)"
	@echo "fuzz    - run every Fuzz* target for $(or $(FUZZTIME),30s)"
	@echo "mutate  - mutation testing via gremlins, both packages"
	@echo "tidy    - go mod tidy and fail if go.mod/go.sum changed"
	@echo ""
	@echo "On Windows without make, use: pwsh -File scripts/test.ps1"
	@echo "                               pwsh -File scripts/fuzz.ps1"
	@echo "                               pwsh -File scripts/mutate.ps1"

test:
	$(PS) scripts/test.ps1

fuzz:
	$(PS) scripts/fuzz.ps1 -FuzzTime $(or $(FUZZTIME),30s)

mutate:
	$(PS) scripts/mutate.ps1

tidy:
	$(PS) scripts/tidy.ps1

all: test fuzz mutate

clean:
	$(GO) clean -testcache
	Remove-Item -Recurse -Force -ErrorAction SilentlyContinue testdata/fuzz, mutation-report
