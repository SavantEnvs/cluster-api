#!/usr/bin/env bash
#
# mayhem/test.sh — RUN upstream's unit tests of the fuzzed packages (pre-built by build.sh) and assert
# known answers through a dynamically linked probe (neutering it makes the assertions fail).
set -uo pipefail
[ -n "${SOURCE_DATE_EPOCH:-}" ] || unset SOURCE_DATE_EPOCH
cd "$SRC"

emit_ctrf() {
  local tool="$1" passed="$2" failed="$3" skipped="${4:-0}" pending="${5:-0}" other="${6:-0}"
  local tests=$(( passed + failed + skipped + pending + other ))
  cat > "${CTRF_REPORT:-$SRC/ctrf-report.json}" <<JSON
{
  "results": {
    "tool": { "name": "$tool" },
    "summary": {
      "tests": $tests,
      "passed": $passed,
      "failed": $failed,
      "pending": $pending,
      "skipped": $skipped,
      "other": $other
    }
  }
}
JSON
  printf 'CTRF {"results":{"tool":{"name":"%s"},"summary":{"tests":%d,"passed":%d,"failed":%d,"pending":%d,"skipped":%d,"other":%d}}}\n' \
    "$tool" "$tests" "$passed" "$failed" "$pending" "$skipped" "$other"
  [ "$failed" -eq 0 ]
}

OUT_DIR="$SRC/mayhem/out"
passed=0; failed=0; skipped=0

# --- known-answer probe (dynamically linked; exact expected output) ---
kat_assert() { # <expected line>
  if grep -qxF -- "$1" <<<"$KAT"; then passed=$((passed+1)); else failed=$((failed+1)); echo "KAT FAIL: expected: $1" >&2; fi
}
[ -x "$OUT_DIR/kat" ] || { echo "test.sh: $OUT_DIR/kat missing (build.sh bug)" >&2; emit_ctrf go-kat 0 1; exit 1; }
KAT="$("$OUT_DIR/kat" 2>&1)"
echo "$KAT"
kat_assert 'image_repo=example.com/mirror/coredns:v1.11.1 err=<nil>'
kat_assert 'image_tag=registry.k8s.io/coredns/coredns:v9.9.9 err=<nil>'
kat_assert 'oci_tag=v1.2.3_build.5'
kat_assert 'tolerant=1.28.3+foo err=<nil>'
kat_assert 'vars=[BAR FOO] err=<nil>'
kat_assert 'process="a: hello\nb: baz\n" err=<nil>'
kat_assert 'objs=2 ConfigMap/a;Secret/b; err=<nil>'
kat_assert 'kubeadm=cp.example.com:6443//etc/k'

# --- upstream unit tests ---
for T in util_container:util/container util_yaml:util/yaml util_certs:util/certs util_version:util/version \
         cmd_clusterctl_client_yamlprocessor:cmd/clusterctl/client/yamlprocessor bootstrap_kubeadm_pkg_types:bootstrap/kubeadm/pkg/types; do
  bin="$OUT_DIR/tests/${T%%:*}.test"
  [ -x "$bin" ] || { echo "test.sh: $bin missing (build.sh bug)" >&2; failed=$((failed+1)); continue; }
  out="$(cd "$SRC/${T#*:}" && "$bin" -test.v 2>&1)"; rc=$?
  p=$(grep -c '^--- PASS' <<<"$out"); f=$(grep -c '^--- FAIL' <<<"$out"); s=$(grep -c '^--- SKIP' <<<"$out")
  echo "${T#*:}: pass=$p fail=$f skip=$s rc=$rc"
  [ "$rc" -eq 0 ] || { echo "$out" | tail -30 >&2; [ "$f" -gt 0 ] || f=1; }
  # an empty/neutered run must not count as success
  [ "$p" -gt 0 ] || f=$((f+1))
  passed=$((passed+p)); failed=$((failed+f)); skipped=$((skipped+s))
done
emit_ctrf go-test+kat "$passed" "$failed" "$skipped"
