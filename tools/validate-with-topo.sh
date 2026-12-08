#!/usr/bin/env bash
# Write a demo IFC with go-ifc and read it back with go-topo (IfcOpenShell).
#
# Requires the sibling go-topo checkout with its prebuilt C++ libraries:
#   ../go-topo/libs/darwin_arm (or the platform's directory)
# Set GO_TOPO_DIR to use another checkout.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TOPO="${GO_TOPO_DIR:-$ROOT/../go-topo}"
OUT="${TMPDIR:-/tmp}/go-ifc-topo-demo.ifc"
TEST="$TOPO/zz_goifc_validate_test.go"

if [ ! -d "$TOPO" ]; then
  echo "go-topo checkout not found at $TOPO" >&2
  exit 1
fi

cleanup() { rm -f "$TEST"; }
trap cleanup EXIT

go run "$ROOT/cmd/ifcdemo" "$OUT"

cat > "$TEST" <<EOF
package topo

import (
	"fmt"
	"testing"
)

func TestZZGoIFCDemo(t *testing.T) {
	convert := NewIfcConverter()
	if !convert.Load("$OUT") {
		t.Fatal("IfcOpenShell failed to load the go-ifc demo")
	}
	elements := convert.GetElements()
	tris := convert.GetTriangulations()
	fmt.Println("elements", len(elements), "triangulations", len(tris))
	for _, e := range elements {
		fmt.Printf("  %-12s %-24s id=%d parent=%d\n", e.Name, e.Type, e.Id, e.ParentId)
	}
	if len(elements) == 0 {
		t.Fatal("no elements read")
	}
	if len(tris) == 0 {
		t.Fatal("no triangulations produced")
	}
}
EOF

cd "$TOPO"
CC="${CC:-/usr/bin/clang}" CXX="${CXX:-/usr/bin/clang++}" \
  go test -run '^TestZZGoIFCDemo$' -v .
