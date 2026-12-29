#!/usr/bin/env bash
#
# mayhem/build.sh — build the go-fuzz harnesses as sanitized libFuzzer binaries (go-fuzz-build -libfuzzer + clang
# link), the known-answer probe, and the pre-built upstream unit-test binaries that mayhem/test.sh runs.
# Runs in the commit image as `mayhem` in /mayhem. Air-gapped re-runnable (SPEC §6.5): modules resolve from the
# file proxy over the in-image module cache first, network last.
set -euo pipefail

[ -n "${SOURCE_DATE_EPOCH:-}" ] || unset SOURCE_DATE_EPOCH

: "${CC:=clang}" ; : "${CXX:=clang++}" ; : "${LIB_FUZZING_ENGINE:=-fsanitize=fuzzer}"
# OSS-Fuzz Go path is ASan-only for the libFuzzer link.
: "${SANITIZER_FLAGS=-fsanitize=address}"
: "${MAYHEM_JOBS:=$(nproc)}"
export CC CXX LIB_FUZZING_ENGINE SANITIZER_FLAGS MAYHEM_JOBS
: "${GO_DEBUG_FLAGS:=-g -gdwarf-3}"

export GOFLAGS="${GOFLAGS:--mod=mod}"
export GOPROXY="${GOPROXY:-file://$(go env GOMODCACHE)/cache/download,https://proxy.golang.org,direct}"

cd "$SRC"
go version

go get github.com/dvyukov/go-fuzz/go-fuzz-dep

# Build dir is `out` (gitignored upstream, so `git clean -ffdX` removes it).
OUT_DIR="$SRC/mayhem/out"
mkdir -p "$OUT_DIR/tests"

LSAN_O="$OUT_DIR/lsan_off.o"
$CXX $SANITIZER_FLAGS $GO_DEBUG_FLAGS -c "$SRC/mayhem/lsan_off.cc" -o "$LSAN_O"
# The pinned go-fuzz-build already exports LLVMFuzzerInitialize (waits for Go runtime init) in the archive,
# so the template's go_runtime_ready.c shim would be a duplicate definition and is not used.

TARGETS="fuzz_modify_image_repository fuzz_modify_image_tag fuzz_simple_processor fuzz_yaml_to_unstructured fuzz_kubeadm_types fuzz_certs_pem fuzz_version_tag fuzz_kubeconfig_secret fuzz_goproxy_env fuzz_convert fuzz_repository_components fuzz_repository_template fuzz_goproxy_versions fuzz_webhook_machinedeployment fuzz_cloudinit fuzz_webhook_cluster fuzz_webhook_clusterclass fuzz_webhook_machinehealthcheck fuzz_webhook_extensionconfig fuzz_conversion fuzz_cloudinit_controlplane"
for TARGET in $TARGETS; do
  echo "=== building $TARGET (go-fuzz-build -libfuzzer) ==="
  (
    cd "$SRC/mayhem/$TARGET"
    go-fuzz-build -libfuzzer -o "$OUT_DIR/$TARGET.a"
  )
  $CXX $SANITIZER_FLAGS $LIB_FUZZING_ENGINE $GO_DEBUG_FLAGS "$LSAN_O" \
      "$OUT_DIR/$TARGET.a" -o "/mayhem/$TARGET"
  nm "/mayhem/$TARGET" | grep ' T LLVMFuzzerInitialize$' >/dev/null \
    || { echo "build.sh: LLVMFuzzerInitialize missing from /mayhem/$TARGET" >&2; exit 1; }
  echo "built /mayhem/$TARGET"
done

# Known-answer probe: must be DYNAMICALLY linked (cgo) so the sabotage shim can neuter it.
CGO_ENABLED=1 go build -o "$OUT_DIR/kat" ./mayhem/kat
file "$OUT_DIR/kat" | grep 'dynamically linked' >/dev/null \
  || { echo "build.sh: kat probe is not dynamically linked" >&2; exit 1; }

# Upstream unit tests of the fuzzed packages, built with the project's NORMAL flags.
for PKG in util/container util/yaml util/certs util/version cmd/clusterctl/client/yamlprocessor bootstrap/kubeadm/pkg/types; do
  go test -c -o "$OUT_DIR/tests/$(echo "$PKG" | tr / _).test" "./$PKG"
done
echo "build.sh complete"
