# Test strategy and current status

The goal is to prove that every stable IFC schema IfcOpenShell supports is
represented exactly, and that the STEP writer/reader handles the format's
values and syntax. The layers below are ordered from schema source to real
models.

## L0 — Schema source audit

- `cmd/ifcschemagen` parses the IfcOpenShell `src/ifcparse/Ifc*-schema.cpp`
  registration: entities, supertypes, attributes, optionality, derived flags,
  defined types, enums and select members.
- Each package commits a manifest in `testdata/schema/<package>.json` with the
  source SHA-256 and every entity/attribute/select/enum/typedef.
- `TestSchemaAudit` in `schema_test/audit_test.go` compares the generated
  package metadata (`Entities`, `Selects`, `Enums`, `TypeDecls`,
  `SourceSHA256`) with the manifest. Any drift fails with a path to the first
  differing field.
- `tools/gen-schemas.sh` regenerates both code and manifests; CI should run it
  and require `git diff --exit-code`.

This catches a lost entity, a changed attribute order/type/optional flag, a
missing select member, a missing enum value or a changed defined type.

## L1 — Generated code self-check

- `SelfCheck()` in each package instantiates every entity and checks:
  - `EntityType()` matches the name;
  - `Attrs()` length matches the flattened metadata;
  - the number of `step.Derived{}` values matches the metadata's derived count;
  - attribute metadata is non-empty.
- `asserts_gen.go` contains compile-time assertions:
  - every entity implements `step.Entity`;
  - every select member (including subtypes) implements the select interface;
  - every entity implements its `IfcXRef` interface.
- `TestSelfCheck` runs `SelfCheck` for all eight packages.
- `TestModelSchemaConformance` checks the IFC4 builder's output against the
  same metadata: every record's argument count, derived slots and required
  attributes.

## L2 — STEP format

- Golden tests in `step/write_test.go` cover strings (`''`, `\\`, `\X\`,
  `\X2\`, `\X4\`), reals, enums, logicals, typed values, lists, references,
  `$`, `*`, headers and deterministic output.
- `TestParseRejectsMalformed` covers unterminated strings, duplicate ids,
  missing semicolons and bad numbers.
- `FuzzParse` asserts the parser never panics and never yields an empty
  instance on arbitrary input.
- `FuzzEscapeRoundTrip` asserts `Unescape(Escape(s)) == s` for valid UTF-8.
- `TestWriterRejectsNonFinite` and the unsupported-value test assert the
  writer fails closed.
- CRLF input, `/* */` comments and the full 32-bit instance-id range are
  covered.

## L3 — Entity zoo

- `internal/zoo` builds one dummy instance of every entity, filling every
  exported field by reflection (enums use their first value, defined types use
  zero/one, aggregates get one element, references stay absent).
- `TestEntityZoo` writes all entities of a package with `step.Writer`, parses
  the output and checks every instance's type and argument count. It runs for
  all eight schema packages.
- This executes every generated `Attrs()` method and every field encoder at
  least once.

## L4 — Interoperability

- `tools/validate-with-topo.sh` writes the IFC4 builder demo and asks
  IfcOpenShell (go-topo) to load and triangulate it; the expected result is
  5 elements and 5 triangulations.
- `tools/validate-zoo-with-topo.sh` writes the entity zoo for every schema and
  asserts IfcOpenShell loads each file. The zoo is not a complete building
  model, so zero elements are expected; the check is schema framing and record
  syntax for all eight versions.
- `tools/validate-version-models.sh` writes a minimal one-wall project for
  every schema through the version-independent reflection fixture. The
  IFC4-family files yield one element and one triangulation in IfcOpenShell;
  IFC2X3 is checked for successful load (its wall geometry path differs and is
  covered by the real IFC2X3 sample).
- `goifc/step` is a candidate second pure-Go parser for a future CI job; the
  current package-level parser already round-trips the zoo.

## L5 — Real corpus

- `TestRealIFC4Reference` parses Revit's IFC4 ReferenceView export of Core
  Interior (19,879 records, pinned SHA-256). It checks:
  - every record type exists in `ifc4.Entities`;
  - every record's argument count equals the generated metadata;
  - every derived slot is `*` and required slots are present;
  - every `#ref` resolves;
  - a full write→parse round-trip preserves the record and per-type counts.
  Key counts: 360 walls, 132 doors, 6 windows, 80 slabs, 256 columns,
  15 storeys.
- `TestRealIFC2X3Reference` does the same for an IFC2X3 sample
  (1,577 records). That sample omits `IfcOrganization.Name` and
  `IfcProject.GlobalId`; the test tolerates up to 1% absent required slots and
  logs them, because real exports are not always schema-valid. Attribute
  counts, derived slots, references and round-trip remain hard checks.
- Both tests skip when their files are absent:
  `RVT_DEMO_DIR` for the IFC4 export, `GO_TOPO_DIR` or `RVT_IFC2X3` for the
  IFC2X3 sample.
- `tools/compare-rvt-ifc.sh` compares the RVT decoder with Revit's IFC4
  export by ElementId. Every `IfcWall`/`IfcDoor`/`IfcWindow`/`IfcColumn`/
  `IfcSlab` Tag in the export must be a placed RVT record of the matching
  BuiltInCategory (floors include `OST_BuildingPad`). Observed:
  walls 360/360, doors 132/132, windows 6/6, columns 256/256, slabs 80/80.
  RVT extras (historical copies, curtain panels, types) are reported, not
  failed.
- `tools/compare-rvt-ifc-export.sh` is the actual export comparison. It dumps
  the RVT records for the 834 ElementIds in Revit's IFC4 export, writes them
  through go-ifc as IFC4 boxes with the ElementId as `Tag`, and compares:
  walls 360/360, doors 132/132, windows 6/6, columns 256/256, slabs 80/80;
  IfcOpenShell loads 834 elements and produces triangulations. Geometry is a
  bounding box, so this validates the RVT→IFC element mapping and the writer,
  not exact shape.
- Next: an IFC4X3 real sample; exact RVT geometry (profiles/walls/joins)
  instead of bounding boxes.

## Commands

```sh
cd /Users/xuning/Work/go-ifc
./tools/gen-schemas.sh             # regenerate all packages + manifests
go test ./...                      # L0/L1/L2/L3
./tools/validate-with-topo.sh      # L4 IFC4 demo
./tools/validate-zoo-with-topo.sh  # L4 zoo for all versions
./tools/validate-version-models.sh # L4 one-wall model for all versions
./tools/compare-rvt-ifc.sh        # L5 ElementId coverage against Revit IFC4
./tools/compare-rvt-ifc-export.sh # L5 write 834 RVT elements through go-ifc
RVT_DEMO_DIR=/tmp/rvt-demos go test ./schema_test -run TestRealIFC4Reference
GO_TOPO_DIR=../go-topo go test ./schema_test -run TestRealIFC2X3Reference
go test -fuzz=FuzzParse -fuzztime=30s ./step
```
