#!/usr/bin/env bash
# Cross-check the RVT decoder against Revit's own IFC4 export by ElementId.
# Every IfcWall/IfcDoor/IfcWindow/IfcColumn/IfcSlab Tag in the export must be a
# placed record in the RVT file with the matching BuiltInCategory. The RVT side
# has extra records (types, historical copies, curtain panels); those are
# reported, not failed.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
RVT_DIR="${GO_RVT_DIR:-$ROOT/../go-rvt}"
DEMO_DIR="${RVT_DEMO_DIR:-/tmp/rvt-demos}"
RVT="$DEMO_DIR/2024_Core_Interior.rvt"
IFC="$DEMO_DIR/2024_Core_Interior_slim.ifc"
IDS="/tmp/go-ifc-rvt-ids.json"
TEST="$RVT_DIR/rvt/zz_ifc_ids_test.go"

if [ ! -f "$RVT" ] || [ ! -f "$IFC" ]; then
  echo "missing corpus: $RVT or $IFC" >&2
  echo "run tools/fetch-demo-corpus.sh and tools/fetch-ifc-reference.sh" >&2
  exit 1
fi

cleanup() { rm -f "$TEST"; }
trap cleanup EXIT

cat > "$TEST" <<'EOF'
package rvt

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestZZDumpIFCIds(t *testing.T) {
	path, ok := demoFile(t, "2024_Core_Interior.rvt")
	if !ok {
		t.Skip("demo absent")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f, err := OpenCFB(data)
	if err != nil {
		t.Fatal(err)
	}
	schema, err := SchemaFromStream(f)
	if err != nil {
		t.Fatal(err)
	}
	var declared map[uint32]bool
	for _, sp := range f.StreamPaths() {
		if sp == "Global/ElemTable" {
			b, _ := f.Stream(sp)
			_, d, _ := decompressTable(sp, b)
			et, err := ParseElemTable(d)
			if err != nil {
				t.Fatal(err)
			}
			declared = et.DeclaredIDs()
		}
	}
	cats := map[int64]string{
		-2000011: "walls", -2000023: "doors", -2000014: "windows",
		-2000100: "columns", -2000032: "floors", -2001263: "floors",
	}
	out := map[string]map[uint32]bool{}
	for _, sp := range f.StreamPaths() {
		if !strings.HasPrefix(sp, "Partitions/") {
			continue
		}
		b, err := f.Stream(sp)
		if err != nil {
			continue
		}
		p, err := ReadPartition(sp[len("Partitions/"):], b)
		if err != nil {
			continue
		}
		for _, r := range ScanElementRecordsVersioned(p, p.Info.Name, schema, declared, 2024, nil) {
			if !r.IsPlacedInstance() {
				continue
			}
			if name, ok := cats[r.Category]; ok {
				if out[name] == nil {
					out[name] = map[uint32]bool{}
				}
				out[name][r.ElementID] = true
			}
		}
	}
	ids := map[string][]uint32{}
	for k, set := range out {
		for id := range set {
			ids[k] = append(ids[k], id)
		}
	}
	raw, err := json.Marshal(ids)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("/tmp/go-ifc-rvt-ids.json", raw, 0o644); err != nil {
		t.Fatal(err)
	}
}
EOF

(cd "$RVT_DIR" && RVT_DEMO_DIR="$DEMO_DIR" go test ./rvt -run TestZZDumpIFCIds -count=1)

python3 - "$IFC" "$IDS" <<'PY'
import json, re, sys

ifc_path, ids_path = sys.argv[1], sys.argv[2]
ids = {k: set(v) for k, v in json.load(open(ids_path)).items()}
src = open(ifc_path, encoding="utf-8", errors="replace").read()

def tags(class_name):
    out = set()
    for m in re.finditer(r'(?m)^#\d+\s*=\s*' + class_name + r'\((.*)\);', src):
        body = m.group(1)
        depth = 0
        cur = ""
        args = []
        in_string = False
        for c in body:
            if in_string:
                cur += c
                if c == "'":
                    in_string = False
                continue
            if c == "'":
                in_string = True
                cur += c
                continue
            if c in "([":
                depth += 1
            elif c in ")]":
                depth -= 1
            if c == "," and depth == 0:
                args.append(cur)
                cur = ""
                continue
            cur += c
        args.append(cur)
        if len(args) > 7:
            raw = args[7].strip().strip("'")
            if raw.isdigit():
                out.add(int(raw))
    return out

classes = [
    ("IFCWALL", "walls"),
    ("IFCDOOR", "doors"),
    ("IFCWINDOW", "windows"),
    ("IFCCOLUMN", "columns"),
    ("IFCSLAB", "floors"),
]
failed = False
for cls, key in classes:
    want = tags(cls)
    have = ids.get(key, set())
    missing = want - have
    extra = have - want
    print(f"{key:8s} ifc={len(want):4d} rvt={len(have):4d} missing={len(missing):3d} extra={len(extra):4d}")
    if missing:
        failed = True
        print("  missing:", sorted(missing)[:20])
if failed:
    sys.exit(1)
PY
