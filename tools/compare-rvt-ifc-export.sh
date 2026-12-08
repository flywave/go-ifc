#!/usr/bin/env bash
# Export the RVT records that Revit's IFC4 export contains, through go-ifc,
# and compare the two files by class and ElementId Tag. The geometry is a
# bounding box per element, so this checks the RVT->IFC element mapping and the
# writer, not exact shape.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
RVT_DIR="${GO_RVT_DIR:-$ROOT/../go-rvt}"
TOPO="${GO_TOPO_DIR:-$ROOT/../go-topo}"
DEMO_DIR="${RVT_DEMO_DIR:-/tmp/rvt-demos}"
RVT="$DEMO_DIR/2024_Core_Interior.rvt"
IFC="$DEMO_DIR/2024_Core_Interior_slim.ifc"
RECORDS="/tmp/go-ifc-rvt-records.json"
TARGETS="/tmp/go-ifc-rvt-targets.json"
OUT="/tmp/go-ifc-rvt-export.ifc"
DUMP="$RVT_DIR/rvt/zz_ifc_export_test.go"
TOPOTEST="$TOPO/zz_goifc_rvt_export_test.go"

if [ ! -f "$RVT" ] || [ ! -f "$IFC" ]; then
  echo "missing corpus: $RVT or $IFC" >&2
  exit 1
fi

cleanup() { rm -f "$DUMP" "$TOPOTEST"; }
trap cleanup EXIT

cat > "$DUMP" <<'EOF'
package rvt

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

type zzRec struct {
	ID       uint32     `json:"id"`
	Category int64      `json:"category"`
	BBox     [6]float64 `json:"bbox"`
}

func zzVol(r zzRec) float64 {
	dx, dy, dz := r.BBox[3]-r.BBox[0], r.BBox[4]-r.BBox[1], r.BBox[5]-r.BBox[2]
	if dx <= 0 || dy <= 0 || dz <= 0 {
		return 0
	}
	return dx * dy * dz
}

func TestZZDumpIFCRecords(t *testing.T) {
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
	cats := map[int64]bool{
		-2000011: true, -2000023: true, -2000014: true,
		-2000100: true, -2000032: true, -2001263: true,
	}
	out := map[uint32]zzRec{}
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
			if !r.IsPlacedInstance() || !cats[r.Category] {
				continue
			}
			rec := zzRec{ID: r.ElementID, Category: r.Category, BBox: r.BBox}
			if old, seen := out[rec.ID]; !seen || zzVol(rec) > zzVol(old) {
				out[rec.ID] = rec
			}
		}
	}
	list := make([]zzRec, 0, len(out))
	for _, r := range out {
		list = append(list, r)
	}
	raw, err := json.Marshal(list)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("/tmp/go-ifc-rvt-records.json", raw, 0o644); err != nil {
		t.Fatal(err)
	}
}
EOF

(cd "$RVT_DIR" && RVT_DEMO_DIR="$DEMO_DIR" go test ./rvt -run TestZZDumpIFCRecords -count=1)

python3 - "$IFC" "$TARGETS" <<'PY'
import json, re, sys

ifc_path, targets_path = sys.argv[1], sys.argv[2]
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

targets = {
    "walls": sorted(tags("IFCWALL")),
    "doors": sorted(tags("IFCDOOR")),
    "windows": sorted(tags("IFCWINDOW")),
    "columns": sorted(tags("IFCCOLUMN")),
    "floors": sorted(tags("IFCSLAB")),
}
json.dump(targets, open(targets_path, "w"))
print("targets:", {k: len(v) for k, v in targets.items()})
PY

go run "$ROOT/cmd/ifcrvt" -records "$RECORDS" -targets "$TARGETS" -out "$OUT"

python3 - "$OUT" "$TARGETS" <<'PY'
import json, re, sys

out_path, targets_path = sys.argv[1], sys.argv[2]
targets = json.load(open(targets_path))
src = open(out_path, encoding="utf-8", errors="replace").read()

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

failed = False
for cls, key in [("IFCWALL", "walls"), ("IFCDOOR", "doors"), ("IFCWINDOW", "windows"),
                 ("IFCCOLUMN", "columns"), ("IFCSLAB", "floors")]:
    want = set(targets[key])
    got = tags(cls)
    if want != got:
        failed = True
        print(f"{key}: generated {len(got)}, reference {len(want)}, missing {len(want-got)}, extra {len(got-want)}")
        if want - got:
            print("  missing:", sorted(want - got)[:10])
        if got - want:
            print("  extra:", sorted(got - want)[:10])
    else:
        print(f"{key}: {len(got)} ids match")
if failed:
    sys.exit(1)
PY

cat > "$TOPOTEST" <<EOF
package topo

import "testing"

func TestZZGoIFCRVTExport(t *testing.T) {
	c := NewIfcConverter()
	if !c.Load("$OUT") {
		t.Fatal("IfcOpenShell failed to load the RVT export")
	}
	if got := len(c.GetElements()); got != 834 {
		t.Errorf("elements %d, want 834", got)
	}
	if len(c.GetTriangulations()) == 0 {
		t.Error("no triangulations")
	}
}
EOF

(cd "$TOPO" && CC="${CC:-/usr/bin/clang}" CXX="${CXX:-/usr/bin/clang++}" \
  go test -run '^TestZZGoIFCRVTExport$' -v .)
