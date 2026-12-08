// Package minmodel builds a minimal valid IFC project for any generated
// schema package: one site, one building, one storey and one extruded wall.
// It uses reflection over the generated field names, which are the same across
// IFC2X3/IFC4/IFC4X3, so it can exercise the writer and an external reader for
// every version.
package minmodel

import (
	"fmt"
	"reflect"

	"github.com/flywave/go-ifc/step"
)

// Schema is the subset of a generated package the fixture needs.
type Schema struct {
	New func(string) step.Entity
}

type builder struct {
	new      func(string) step.Entity
	entities []step.Entity
	nextID   uint32
	gid      uint32
}

// Build returns a minimal project's entities, in dependency order.
func Build(z Schema) []step.Entity {
	b := &builder{new: z.New}
	org := b.add("IfcOrganization")
	b.setString(org, "Name", "go-ifc")
	person := b.add("IfcPerson")
	app := b.add("IfcApplication")
	b.setEntity(app, "ApplicationDeveloper", org)
	b.setString(app, "Version", "1.0")
	b.setString(app, "ApplicationFullName", "go-ifc")
	b.setString(app, "ApplicationIdentifier", "go-ifc")
	pno := b.add("IfcPersonAndOrganization")
	b.setEntity(pno, "ThePerson", person)
	b.setEntity(pno, "TheOrganization", org)
	owner := b.add("IfcOwnerHistory")
	b.setEntity(owner, "OwningUser", pno)
	b.setEntity(owner, "OwningApplication", app)
	b.setString(owner, "State", "READWRITE")
	b.setString(owner, "ChangeAction", "ADDED")
	b.setInt(owner, "CreationDate", 0)

	length := b.add("IfcSIUnit")
	b.setString(length, "UnitType", "LENGTHUNIT")
	b.setString(length, "Name", "METRE")
	area := b.add("IfcSIUnit")
	b.setString(area, "UnitType", "AREAUNIT")
	b.setString(area, "Name", "SQUARE_METRE")
	volume := b.add("IfcSIUnit")
	b.setString(volume, "UnitType", "VOLUMEUNIT")
	b.setString(volume, "Name", "CUBIC_METRE")
	angle := b.add("IfcSIUnit")
	b.setString(angle, "UnitType", "PLANEANGLEUNIT")
	b.setString(angle, "Name", "RADIAN")
	units := b.add("IfcUnitAssignment")
	b.setSlice(units, "Units", length, area, volume, angle)

	origin := b.point(0, 0, 0)
	wcs := b.axis3(origin, nil)
	ctx := b.add("IfcGeometricRepresentationContext")
	b.setStringPtr(ctx, "ContextIdentifier", "Body")
	b.setStringPtr(ctx, "ContextType", "Model")
	b.setInt(ctx, "CoordinateSpaceDimension", 3)
	b.setFloatPtr(ctx, "Precision", 1e-5)
	b.setEntity(ctx, "WorldCoordinateSystem", wcs)

	sub := b.add("IfcGeometricRepresentationSubContext")
	b.setStringPtr(sub, "ContextIdentifier", "Body")
	b.setStringPtr(sub, "ContextType", "Model")
	b.setEntity(sub, "ParentContext", ctx)
	b.setString(sub, "TargetView", "MODEL_VIEW")

	project := b.add("IfcProject")
	b.setString(project, "GlobalId", b.nextGID())
	b.setEntity(project, "OwnerHistory", owner)
	b.setStringPtr(project, "Name", "go-ifc minimal")
	b.setSlice(project, "RepresentationContexts", ctx, sub)
	b.setEntity(project, "UnitsInContext", units)

	sitePlacement := b.placement(0, 0, 0, 1, 0)
	site := b.add("IfcSite")
	b.initSpatial(site, owner, "Site", sitePlacement)
	b.setStringPtr(site, "LongName", "Site")
	buildingPlacement := b.placementRel(sitePlacement, 0, 0, 0, 1, 0)
	building := b.add("IfcBuilding")
	b.initSpatial(building, owner, "Building", buildingPlacement)
	b.setStringPtr(building, "LongName", "Building")
	storeyPlacement := b.placementRel(buildingPlacement, 0, 0, 0, 1, 0)
	storey := b.add("IfcBuildingStorey")
	b.initSpatial(storey, owner, "Level 1", storeyPlacement)
	b.setStringPtr(storey, "LongName", "Level 1")
	b.setFloatPtr(storey, "Elevation", 0)

	b.aggregate(project, site, owner)
	b.aggregate(site, building, owner)
	b.aggregate(building, storey, owner)

	profile := b.add("IfcRectangleProfileDef")
	b.setString(profile, "ProfileType", "AREA")
	b.setStringPtr(profile, "ProfileName", "Box")
	p2 := b.add("IfcAxis2Placement2D")
	b.setEntity(p2, "Location", b.point(5, 0))
	b.setEntity(profile, "Position", p2)
	b.setFloat(profile, "XDim", 10)
	b.setFloat(profile, "YDim", 0.2)
	dirZ := b.direction(0, 0, 1)
	solid := b.add("IfcExtrudedAreaSolid")
	b.setEntity(solid, "SweptArea", profile)
	b.setEntity(solid, "ExtrudedDirection", dirZ)
	b.setFloat(solid, "Depth", 3)

	rep := b.add("IfcShapeRepresentation")
	b.setEntity(rep, "ContextOfItems", sub)
	b.setStringPtr(rep, "RepresentationIdentifier", "Body")
	b.setStringPtr(rep, "RepresentationType", "SweptSolid")
	b.setSlice(rep, "Items", solid)
	shape := b.add("IfcProductDefinitionShape")
	b.setSlice(shape, "Representations", rep)

	wall := b.add("IfcWall")
	b.setString(wall, "GlobalId", b.nextGID())
	b.setEntity(wall, "OwnerHistory", owner)
	b.setStringPtr(wall, "Name", "Wall 1")
	b.setEntity(wall, "ObjectPlacement", b.placementRel(storeyPlacement, 0, 0, 0, 1, 0))
	b.setEntity(wall, "Representation", shape)
	b.setString(wall, "PredefinedType", "STANDARD")

	material := b.add("IfcMaterial")
	b.setString(material, "Name", "Concrete")
	assoc := b.add("IfcRelAssociatesMaterial")
	b.setString(assoc, "GlobalId", b.nextGID())
	b.setEntity(assoc, "OwnerHistory", owner)
	b.setSlice(assoc, "RelatedObjects", wall)
	b.setEntity(assoc, "RelatingMaterial", material)

	contain := b.add("IfcRelContainedInSpatialStructure")
	b.setString(contain, "GlobalId", b.nextGID())
	b.setEntity(contain, "OwnerHistory", owner)
	b.setSlice(contain, "RelatedElements", wall)
	b.setEntity(contain, "RelatingStructure", storey)
	return b.entities
}

func (b *builder) add(name string) step.Entity {
	e := b.new(name)
	if e == nil {
		panic("minmodel: unknown entity " + name)
	}
	b.nextID++
	e.SetEntityID(b.nextID)
	b.entities = append(b.entities, e)
	return e
}

func (b *builder) nextGID() string {
	b.gid++
	return fmt.Sprintf("%022d", b.gid)
}

func (b *builder) initSpatial(e step.Entity, owner step.Entity, name string, placement step.Entity) {
	b.setString(e, "GlobalId", b.nextGID())
	b.setEntity(e, "OwnerHistory", owner)
	b.setStringPtr(e, "Name", name)
	b.setEntity(e, "ObjectPlacement", placement)
	b.setString(e, "CompositionType", "ELEMENT")
}

func (b *builder) aggregate(parent, child, owner step.Entity) {
	rel := b.add("IfcRelAggregates")
	b.setString(rel, "GlobalId", b.nextGID())
	b.setEntity(rel, "OwnerHistory", owner)
	b.setEntity(rel, "RelatingObject", parent)
	b.setSlice(rel, "RelatedObjects", child)
}

func (b *builder) point(coords ...float64) step.Entity {
	e := b.add("IfcCartesianPoint")
	b.setFloats(e, "Coordinates", coords)
	return e
}

func (b *builder) direction(coords ...float64) step.Entity {
	e := b.add("IfcDirection")
	b.setFloats(e, "DirectionRatios", coords)
	return e
}

func (b *builder) axis3(location, ref step.Entity) step.Entity {
	e := b.add("IfcAxis2Placement3D")
	b.setEntity(e, "Location", location)
	if ref != nil {
		b.setEntity(e, "RefDirection", ref)
	}
	return e
}

func (b *builder) placement(x, y, z, ux, uy float64) step.Entity {
	return b.placementRel(nil, x, y, z, ux, uy)
}

func (b *builder) placementRel(parent step.Entity, x, y, z, ux, uy float64) step.Entity {
	pt := b.point(x, y, z)
	var ref step.Entity
	if ux != 0 || uy != 0 {
		ref = b.direction(ux, uy, 0)
	}
	local := b.add("IfcLocalPlacement")
	if parent != nil {
		b.setEntity(local, "PlacementRelTo", parent)
	}
	b.setEntity(local, "RelativePlacement", b.axis3(pt, ref))
	return local
}

// ---- reflection helpers -------------------------------------------------

func field(e step.Entity, name string) reflect.Value {
	v := reflect.ValueOf(e).Elem().FieldByName(name)
	if !v.IsValid() || !v.CanSet() {
		return reflect.Value{}
	}
	return v
}

func (b *builder) setString(e step.Entity, name, value string) {
	v := field(e, name)
	if !v.IsValid() {
		return
	}
	switch v.Kind() {
	case reflect.String:
		v.SetString(value)
	case reflect.Ptr:
		if v.Type().Elem().Kind() == reflect.String {
			p := reflect.New(v.Type().Elem())
			p.Elem().SetString(value)
			v.Set(p)
		}
	}
}

func (b *builder) setStringPtr(e step.Entity, name, value string) {
	b.setString(e, name, value)
}

func (b *builder) setFloat(e step.Entity, name string, value float64) {
	v := field(e, name)
	if !v.IsValid() {
		return
	}
	switch v.Kind() {
	case reflect.Float32, reflect.Float64:
		v.SetFloat(value)
	case reflect.Ptr:
		if k := v.Type().Elem().Kind(); k == reflect.Float32 || k == reflect.Float64 {
			p := reflect.New(v.Type().Elem())
			p.Elem().SetFloat(value)
			v.Set(p)
		}
	}
}

func (b *builder) setFloatPtr(e step.Entity, name string, value float64) {
	b.setFloat(e, name, value)
}

func (b *builder) setInt(e step.Entity, name string, value int64) {
	v := field(e, name)
	if !v.IsValid() {
		return
	}
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(value)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(uint64(value))
	case reflect.Ptr:
		if k := v.Type().Elem().Kind(); k >= reflect.Int && k <= reflect.Int64 {
			p := reflect.New(v.Type().Elem())
			p.Elem().SetInt(value)
			v.Set(p)
		}
	}
}

func (b *builder) setEntity(e step.Entity, name string, value step.Entity) {
	v := field(e, name)
	if !v.IsValid() || value == nil {
		return
	}
	rv := reflect.ValueOf(value)
	if rv.Type().AssignableTo(v.Type()) {
		v.Set(rv)
	}
}

func (b *builder) setFloats(e step.Entity, name string, values []float64) {
	v := field(e, name)
	if !v.IsValid() || v.Kind() != reflect.Slice {
		return
	}
	out := reflect.MakeSlice(v.Type(), len(values), len(values))
	for i, value := range values {
		el := out.Index(i)
		switch el.Kind() {
		case reflect.Float32, reflect.Float64:
			el.SetFloat(value)
		}
	}
	v.Set(out)
}

func (b *builder) setSlice(e step.Entity, name string, values ...step.Entity) {
	v := field(e, name)
	if !v.IsValid() || v.Kind() != reflect.Slice {
		return
	}
	out := reflect.MakeSlice(v.Type(), 0, len(values))
	for _, value := range values {
		rv := reflect.ValueOf(value)
		if rv.Type().AssignableTo(v.Type().Elem()) {
			out = reflect.Append(out, rv)
		}
	}
	v.Set(out)
}
