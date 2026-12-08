# go-ifc

A pure-Go IFC object model and ISO 10303-21 (STEP) writer, with typed packages
for every stable IFC schema IfcOpenShell supports.

`go-ifc` is the write-side counterpart to a reader such as
[go-topo](https://github.com/flywave/go-topo): define IFC entities as Go
structs, organize them into a project, and write a valid `.ifc` file. Reading,
property queries and triangulation stay with go-topo (IfcOpenShell); go-ifc
has no cgo and no dependency on it.

## Version and type coverage

The typed packages are generated from the schema registration files in
IfcOpenShell (`go-topo/external/ifc/src/ifcparse/*-schema.cpp`), the same
source IfcOpenShell itself uses. Each package contains every entity, defined
type, enumeration and select of that schema.

| Package | Schema | Entities | Selects | Enums | Defined types |
|---|---|---:|---:|---:|---:|
| `ifc2x3` | IFC2X3 | 653 | 46 | 164 | 117 |
| `ifc4` | IFC4 | 776 | 60 | 207 | 130 |
| `ifc4x1` | IFC4X1 | 801 | 60 | 210 | 130 |
| `ifc4x2` | IFC4X2 | 816 | 60 | 217 | 130 |
| `ifc4x3` | IFC4X3 | 872 | 61 | 248 | 130 |
| `ifc4x3tc1` | IFC4X3_TC1 | 872 | 61 | 243 | 131 |
| `ifc4x3add1` | IFC4X3_ADD1 | 876 | 61 | 243 | 132 |
| `ifc4x3add2` | IFC4X3_ADD2 | 876 | 61 | 243 | 132 |

Each package exposes:

- entity structs with every flattened attribute in STEP order, including
  inherited attributes and `*` slots for derived/redeclared-derived ones;
- `EntityType` and `Attrs` (the `step.Entity` contract);
- defined types with `StepType`/`StepValue` for typed select values;
- enumeration types with Go constants;
- select interfaces with marker methods on every member (and subtype);
- an `IfcXRef` interface for every entity, implemented by it and its subtypes;
- `Entities` metadata (name, abstract, supertype, flattened attributes),
  `NewEntity(name)` and `SelfCheck()`.

`model` currently builds IFC4 projects. The other packages can be written with
`step.Writer` directly; a version-specific builder is a wiring layer on top.

## Quick start

```go
m := model.New("IFC4")
b := model.NewBuilder(m)

project := b.Project("Demo")
site := b.Site(project, "Site")
building := b.Building(site, "Building")
storey := b.Storey(building, "Level 1", 0)

wall := b.Wall(storey, model.WallParams{
    Name:      "Wall 1",
    Start:     [3]float64{0, 0, 0},
    End:       [3]float64{10, 0, 0},
    Height:    3,
    Thickness: 0.2,
})
b.PropertySet(wall, "Pset_WallCommon", map[string]any{
    "IsExternal": true,
    "Reference":  "W-1",
})
b.Material(wall, "Concrete")

if err := m.WriteFile("out.ifc"); err != nil {
    log.Fatal(err)
}
```

Run the demo:

```sh
go run ./cmd/ifcdemo out.ifc
```

Writing any generated entity on its own:

```go
point := &ifc2x3.IfcCartesianPoint{
    Coordinates: []ifc2x3.IfcLengthMeasure{1, 2, 3},
}
point.SetEntityID(1)

w := step.NewWriter(os.Stdout)
w.WriteModel(step.Header{
    Name:      "point.ifc",
    TimeStamp: "2026-01-01T00:00:00",
    Schema:    []string{ifc2x3.SchemaName},
}, []step.Entity{point})
```

## Packages

| Package | Responsibility |
|---|---|
| `step` | `Entity` interface, STEP values, header, writer, test parser |
| `ifc2x3` … `ifc4x3add2` | Generated typed schema packages |
| `model` | IFC4 `Model`, ID allocation, builder and relationships |
| `cmd/ifcdemo` | End-to-end example |
| `cmd/ifcschemagen` | Schema generator (IfcOpenShell registration file → Go) |

### `step`

An entity implements:

```go
type Entity interface {
    EntityID() uint32
    SetEntityID(uint32)
    EntityType() string
    Attrs() []any // STEP order, supertype attributes first
}
```

`Attrs` returns `nil` for `$`, `step.Derived{}` for `*`, `step.Enum` for
`.NAME.`, `step.Typed` for `IFCLABEL('x')`, `step.Binary` for `"..."`,
`step.List` for aggregates, and an `Entity` for `#id`.

Strings are escaped per ISO 10303-21: `''`, `\\`, `\X\HH`, `\X2\...\X0\` and
`\X4\...\X0\`.

### Generated schema packages

Entity attributes are flattened in STEP order, so no embedding is visible to
the writer. For example:

```go
type IfcWall struct {
    EntityBase
    GlobalId       IfcGloballyUniqueId
    OwnerHistory   IfcOwnerHistoryRef
    Name           *IfcLabel
    Description    *IfcText
    ObjectType     *IfcLabel
    ObjectPlacement IfcObjectPlacementRef
    Representation IfcProductRepresentationRef
    Tag            *IfcIdentifier
    PredefinedType *IfcWallTypeEnum
}
```

Defined types keep their IFC name (`IfcLengthMeasure`, `IfcLabel`,
`IfcLogical`, `IfcBinary`, aggregates such as
`IfcCompoundPlaneAngleMeasure`), so a select of a defined type is written as a
typed value (`IFCLABEL('x')`, `IFCLENGTHMEASURE(1.)`).

### `model`

`Model` assigns `#id` on `Add`, keeps insertion order, and writes the header
and data section. `Builder` creates the owner history, SI units, geometric
representation context, placements, shape representations and the
`IfcRelAggregates` / `IfcRelContainedInSpatialStructure` /
`IfcRelDefinesByProperties` / `IfcRelAssociatesMaterial` relationships.

Set `Builder.NewGlobalID` and `Builder.Now` for deterministic output.

## Generating the schema packages

The generated files are named `*_gen.go`; do not edit them. `base.go` and
`guid.go` are hand-written templates.

```sh
GO_TOPO_DIR=../go-topo tools/gen-schemas.sh
```

The script reads
`$GO_TOPO_DIR/external/ifc/src/ifcparse/Ifc*-schema.cpp`, regenerates each
package, formats it, builds the module and runs the schema tests.

## Validation

```sh
go test ./...
```

The tests cover:

- **schema audit**: each package's `Entities`, `Selects`, `Enums`, `TypeDecls`
  and `SourceSHA256` are compared field by field with the committed manifest
  in `testdata/schema/<package>.json` (generated from the IfcOpenShell
  registration file);
- every generated schema's version, entity/select/enum/typedef counts;
- `SelfCheck` on every package: each entity's `Attrs` length and derived-slot
  count match its metadata, its `EntityType` matches its name, and attribute
  metadata is populated;
- compile-time assertions that every entity, select member and entity
  reference interface is implemented;
- **entity zoo**: one dummy instance of every entity in every package is
  written and parsed back; every `Attrs()` method is executed and every
  instance's argument count matches the metadata;
- STEP escaping, value encoding, header, entity output, parser round-trip,
  malformed-input rejection, forward references and fuzz seeds;
- serialization from IFC2X3, IFC4 and IFC4X3_ADD2, including typed select
  values and the derived `*` slot of `IfcSIUnit`;
- binary values (`IFCBINARY("0F")` and a direct `IfcBinary` attribute);
- the IFC4 model builder: project → site → building → storey → walls/slab/
  door/window, property set, material, reference resolution, extrusion
  dimensions, Chinese strings and byte-identical deterministic output.

See `docs/testing.md` for the full layered strategy.

End-to-end with go-topo (IfcOpenShell), if the sibling checkout is available:

```sh
tools/validate-with-topo.sh
```

It writes a demo file and runs a temporary go-topo test that loads it and
asserts at least one element and one triangulation. The observed result is:

```
elements 5 triangulations 5
  Wall 1       IfcWall       id=44 parent=31
  Wall 2       IfcWall       id=57 parent=31
  Floor        IfcSlab       id=67 parent=31
  Door 1       IfcDoor       id=77 parent=31
  Window 1     IfcWindow     id=87 parent=31
```

The entity zoo of every schema can also be checked against IfcOpenShell:

```sh
tools/validate-zoo-with-topo.sh      # every schema's entity zoo
tools/validate-version-models.sh     # one-wall model for every schema
tools/compare-rvt-ifc.sh             # RVT ElementIds vs Revit's IFC4 export
tools/compare-rvt-ifc-export.sh      # write those 834 elements through go-ifc
```

## Roadmap

1. **Version builders**: the same builder API over `ifc2x3` and `ifc4x3add2`
   (the generated types already exist).
2. **Openings**: `IfcRelVoidsElement` / `IfcRelFillsElement`, wall cuts.
3. **Richer geometry**: faceted BREP and triangulated face sets from RVT
   meshes, material layer sets, profiles from polylines.
4. **go-rvt exporter**: RVT categories → IFC classes, storeys, property sets,
   GlobalIds, geometry.
5. **Optional reader**: decode STEP into the typed model for round-trip;
   reading and triangulation remain go-topo's job.
