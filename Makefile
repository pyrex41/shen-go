# The ShenOSKernel to build and test against: `make shen SHEN_KERNEL=43.4`.
# Each has a directory under kernel/. 43.7 is the default.
SHEN_KERNEL ?= 43.7
SUPPORTED_KERNELS := $(shell python3 scripts/kernels.py)
ifneq ($(words $(SHEN_KERNEL))-$(words $(filter $(SUPPORTED_KERNELS),$(SHEN_KERNEL))),1-1)
$(error unknown kernel SHEN_KERNEL=$(SHEN_KERNEL) (supported: $(SUPPORTED_KERNELS)))
endif
export SHEN_KERNEL
# The tag selects the compiled-in kernel; it reaches the go commands tests run.
export GOFLAGS := $(strip $(GOFLAGS) -tags=shen$(SHEN_KERNEL))

.PHONY: upgrade-build generate all kl shen shen-pgo docker test certify test-all precompile yggdrasil-build

all: kl shen

# Regenerate the selected kernel's compiled modules and StLib.
generate:
	python3 scripts/generate-kernel.py
	python3 scripts/generate-stlib.py

upgrade-build: generate
	EQUIV_WRITE=1 go test -count=1 ./kl -run '^TestEquivTable$$'
	$(MAKE) shen

kl:
	go install github.com/pyrex41/shen-go/cmd/kl

shen:
	go build -o shen github.com/pyrex41/shen-go/cmd/shen

# A profile-guided build, from the same source: on the register VM about 5% fewer
# instructions on prolog, 3.5% on the kernel suite, under 2% elsewhere. The profile is a merge of -cpuprofile runs of the
# benchmarks and the kernel suite (go tool pprof -proto a.prof b.prof > pgo/shen.pgo).
# A stale profile only loses speed, so refresh it after large changes to the VM.
# Plugins must be built with the same flag, or plugin.Open rejects them ("built
# with a different version of package runtime") and the program continues on the
# VM without the plugin's definitions:
#   GOFLAGS=-pgo=$(CURDIR)/pgo/shen.pgo make precompile FILE=...
shen-pgo:
	go build -pgo=$(CURDIR)/pgo/shen.pgo -o shen github.com/pyrex41/shen-go/cmd/shen

# Yggdrasil stage-2 static builder: turn a Yggdrasil shaken directory into a
# Go module that builds a single static, cross-compilable binary.
#   make yggdrasil-build
#   ./yggdrasil-build path/to/shaken-out path/to/gen && (cd path/to/gen && go build -o prog .)
yggdrasil-build:
	go build -o yggdrasil-build ./cmd/yggdrasil-build

# AOT-compile a whole Shen (or KL) file to a Go plugin .so, to be loaded at
# startup with `./shen -precompiled OUT`. The .so MUST be built with the same Go
# toolchain + module as the shen binary that loads it (both from this tree).
#   make precompile FILE=bench/hot.shen           # -> bench/hot.so
#   make precompile FILE=bench/hot.shen OUT=x.so  # -> x.so
#
# The emitted OUT.fns manifest is headed with the source path and the sha256 of
# the source bytes. That is what lets `shen` re-engage this plugin automatically
# after a later `(load FILE)` re-defines the same functions onto the VM, while
# refusing to do so once FILE has been edited (see cmd/shen/autonative.go). The
# hash is taken from the copy actually compiled, so it always describes the
# bytes that produced the .so.
FILE ?=
OUT  ?= $(basename $(FILE)).so
precompile:
	@test -n "$(FILE)" || { echo "usage: make precompile FILE=path/to/file.shen [OUT=out.so]"; exit 1; }
	@go build -o klc ./cmd/kl
	@rm -rf compiled/_in* compiled/plugintmp*
	@cp "$(FILE)" compiled/_in.shen
	@cd compiled && sed "s|/kernel/43.7/|/kernel/$(SHEN_KERNEL)/|" precompile.kl | ../klc > /tmp/shen-precompile.log 2>&1 || { cat /tmp/shen-precompile.log; exit 1; }
	@grep -q '\[go-build-plugin\]' /tmp/shen-precompile.log || { echo "precompile failed:"; cat /tmp/shen-precompile.log; exit 1; }
	@mkdir -p "$(dir $(OUT))"
	@mv compiled/_in.so "$(OUT)"
	@{ printf '#source %s\n#sha256 %s\n' "$(abspath $(FILE))" "$$(./klc -sha256 compiled/_in.shen)"; cat compiled/_in.fns; } > "$(OUT).fns"
	@rm -rf compiled/_in* compiled/plugintmp*
	@echo "precompiled $(FILE) -> $(OUT) (+ $(OUT).fns)"

shen-exe:
	go build -o shen.exe github.com/pyrex41/shen-go/cmd/shen



docker:
	docker build --build-arg SHEN_KERNEL=$(SHEN_KERNEL) -t shen-go .
	docker run -i -t --rm -v /tmp:/tmp shen-go \
		/bin/sh -c 'cp -a /usr/local/bin/shen /tmp/'
	cp -a /tmp/shen ./shen

# certify: run ONLY the canonical Shen kernel certification suite (the official
# ShenOSKernel acceptance tests under
# kernel/<version>/tests). This is the external bar
# for "Certified" — distinct from our own tests below.
#
# -count=1 disables Go's test result cache: the cert execs the freshly-built
# binary against those tests (inputs Go's cache can't see), so a cached PASS
# could be stale. Certification must always actually run.
certify:
	go test -v -count=1 ./certification/

# test: run ONLY our own Go unit tests (the kl evaluator/VM and the shen CLI).
# Skips the slow canonical certification (-short).
test:
	go test -short ./kl/ ./cmd/shen/

# test-all: everything — our unit tests (cached) plus the canonical
# certification (always run for real). Composed from the targets above so the
# cert is never served stale from cache.
test-all: test certify

