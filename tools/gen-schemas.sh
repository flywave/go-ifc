#!/usr/bin/env bash
# Regenerate the IFC schema packages from the IfcOpenShell registration files
# vendored in a go-topo checkout. The generated files are *_gen.go; base.go and
# guid.go are hand-written templates kept in ifc4/.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TOPO="${GO_TOPO_DIR:-$ROOT/../go-topo}"
SCHEMAS="$TOPO/external/ifc/src/ifcparse"

if [ ! -d "$SCHEMAS" ]; then
  echo "IfcOpenShell schema directory not found at $SCHEMAS" >&2
  exit 1
fi

# package:registration-file
SPECS=(
  "ifc2x3:Ifc2x3-schema.cpp"
  "ifc4:Ifc4-schema.cpp"
  "ifc4x1:Ifc4x1-schema.cpp"
  "ifc4x2:Ifc4x2-schema.cpp"
  "ifc4x3:Ifc4x3-schema.cpp"
  "ifc4x3tc1:Ifc4x3_tc1-schema.cpp"
  "ifc4x3add1:Ifc4x3_add1-schema.cpp"
  "ifc4x3add2:Ifc4x3_add2-schema.cpp"
)

for spec in "${SPECS[@]}"; do
  pkg="${spec%%:*}"
  file="${spec##*:}"
  echo "== $pkg ($file)"
  tmp="$(mktemp -d)"
  go run "$ROOT/cmd/ifcschemagen" -in "$SCHEMAS/$file" -out "$tmp" -pkg "$pkg" -manifest "$ROOT/testdata/schema/$pkg.json"
  mkdir -p "$ROOT/$pkg"
  cp "$tmp"/*.go "$ROOT/$pkg"/
  rm -rf "$tmp"
  if [ "$pkg" != "ifc4" ]; then
    sed "s/^package ifc4$/package $pkg/" "$ROOT/ifc4/base.go" > "$ROOT/$pkg/base.go"
    sed "s/^package ifc4$/package $pkg/" "$ROOT/ifc4/guid.go" > "$ROOT/$pkg/guid.go"
  fi
  gofmt -w "$ROOT/$pkg"
done

cd "$ROOT"
go build ./...
go test ./schema_test ./step ./model
