#!/usr/bin/env bash
# Write a minimal one-wall project for every schema and load it with
# IfcOpenShell (go-topo). IFC4-family versions must yield one element and one
# triangulation; IFC2X3 only has to load (its wall geometry path differs; the
# real IFC2X3 sample is covered separately).
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TOPO="${GO_TOPO_DIR:-$ROOT/../go-topo}"
TEST="$TOPO/zz_goifc_min_test.go"
SCHEMAS=(ifc2x3 ifc4 ifc4x1 ifc4x2 ifc4x3 ifc4x3tc1 ifc4x3add1 ifc4x3add2)

if [ ! -d "$TOPO" ]; then
  echo "go-topo checkout not found at $TOPO" >&2
  exit 1
fi

cleanup() { rm -f "$TEST"; }
trap cleanup EXIT

FILES=()
for s in "${SCHEMAS[@]}"; do
  out="/tmp/go-ifc-min-$s.ifc"
  go run "$ROOT/cmd/ifczoo" -min -schema "$s" -out "$out" >/dev/null
  FILES+=("$out")
done

cat > "$TEST" <<EOF
package topo

import "testing"

func TestZZGoIFCMin(t *testing.T) {
	cases := []struct {
		name string
		file string
	}{
$(for f in "${FILES[@]}"; do printf '\t\t{"%s", "%s"},\n' "$(basename "$f" .ifc)" "$f"; done)
	}
	for _, c := range cases {
		conv := NewIfcConverter()
		if !conv.Load(c.file) {
			t.Errorf("%s: load failed", c.name)
			continue
		}
		if c.name == "go-ifc-min-ifc2x3" {
			continue
		}
		if len(conv.GetElements()) == 0 {
			t.Errorf("%s: no elements", c.name)
		}
		if len(conv.GetTriangulations()) == 0 {
			t.Errorf("%s: no triangulations", c.name)
		}
	}
}
EOF

cd "$TOPO"
CC="${CC:-/usr/bin/clang}" CXX="${CXX:-/usr/bin/clang++}" \
  go test -run '^TestZZGoIFCMin$' -v .
