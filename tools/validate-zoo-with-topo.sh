#!/usr/bin/env bash
# Write one dummy instance of every entity for every schema and ask IfcOpenShell
# (go-topo) to load each file. This checks schema framing and the generated
# record encodings; the zoo is not a semantically complete building model, so
# zero elements are expected.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TOPO="${GO_TOPO_DIR:-$ROOT/../go-topo}"
TEST="$TOPO/zz_goifc_zoo_test.go"
SCHEMAS=(ifc2x3 ifc4 ifc4x1 ifc4x2 ifc4x3 ifc4x3tc1 ifc4x3add1 ifc4x3add2)

if [ ! -d "$TOPO" ]; then
  echo "go-topo checkout not found at $TOPO" >&2
  exit 1
fi

cleanup() { rm -f "$TEST"; }
trap cleanup EXIT

FILES=()
for s in "${SCHEMAS[@]}"; do
  out="/tmp/go-ifc-zoo-$s.ifc"
  go run "$ROOT/cmd/ifczoo" -schema "$s" -out "$out" >/dev/null
  FILES+=("$out")
done

cat > "$TEST" <<EOF
package topo

import "testing"

func TestZZGoIFCZoo(t *testing.T) {
	files := []string{
$(for f in "${FILES[@]}"; do printf '\t\t"%s",\n' "$f"; done)
	}
	for _, f := range files {
		c := NewIfcConverter()
		if !c.Load(f) {
			t.Errorf("IfcOpenShell failed to load %s", f)
		}
	}
}
EOF

cd "$TOPO"
CC="${CC:-/usr/bin/clang}" CXX="${CXX:-/usr/bin/clang++}" \
  go test -run '^TestZZGoIFCZoo$' -v .
