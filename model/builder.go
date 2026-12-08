package model

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/flywave/go-ifc/ifc4"
)

// Builder creates a project hierarchy and its elements with the defaults a
// valid IFC4 file needs: owner history, SI units, a geometric representation
// context, placements and relationships.
type Builder struct {
	Model *Model
	// NewGlobalID is the GlobalId source. It defaults to ifc4.NewGlobalID;
	// tests set it to a deterministic sequence.
	NewGlobalID func() ifc4.IfcGloballyUniqueId
	// Now supplies the owner history creation time.
	Now func() time.Time

	owner     *ifc4.IfcOwnerHistory
	units     *ifc4.IfcUnitAssignment
	context   *ifc4.IfcGeometricRepresentationContext
	contained map[uint32]*ifc4.IfcRelContainedInSpatialStructure
}

// NewBuilder returns a builder over m.
func NewBuilder(m *Model) *Builder {
	return &Builder{
		Model:       m,
		NewGlobalID: ifc4.NewGlobalID,
		Now:         time.Now,
		contained:   map[uint32]*ifc4.IfcRelContainedInSpatialStructure{},
	}
}

func (b *Builder) gid() ifc4.IfcGloballyUniqueId {
	if b.NewGlobalID == nil {
		return ifc4.NewGlobalID()
	}
	return b.NewGlobalID()
}

func (b *Builder) ownerHistory() *ifc4.IfcOwnerHistory {
	if b.owner != nil {
		return b.owner
	}
	org := &ifc4.IfcOrganization{Name: "go-ifc"}
	app := &ifc4.IfcApplication{
		ApplicationDeveloper:  org,
		Version:               "1.0",
		ApplicationFullName:   "go-ifc",
		ApplicationIdentifier: "go-ifc",
	}
	person := &ifc4.IfcPerson{}
	pno := &ifc4.IfcPersonAndOrganization{ThePerson: person, TheOrganization: org}
	state := ifc4.IfcStateREADWRITE
	action := ifc4.IfcChangeActionADDED
	now := time.Now
	if b.Now != nil {
		now = b.Now
	}
	owner := &ifc4.IfcOwnerHistory{
		OwningUser:        pno,
		OwningApplication: app,
		State:             &state,
		ChangeAction:      &action,
		CreationDate:      ifc4.IfcTimeStamp(now().Unix()),
	}
	b.Model.Add(org)
	b.Model.Add(person)
	b.Model.Add(app)
	b.Model.Add(pno)
	b.Model.Add(owner)
	b.owner = owner
	return owner
}

func (b *Builder) unitAssignment() *ifc4.IfcUnitAssignment {
	if b.units != nil {
		return b.units
	}
	length := &ifc4.IfcSIUnit{UnitType: ifc4.IfcUnitLENGTHUNIT, Name: ifc4.IfcSIUnitNameMETRE}
	area := &ifc4.IfcSIUnit{UnitType: ifc4.IfcUnitAREAUNIT, Name: ifc4.IfcSIUnitNameSQUARE_METRE}
	volume := &ifc4.IfcSIUnit{UnitType: ifc4.IfcUnitVOLUMEUNIT, Name: ifc4.IfcSIUnitNameCUBIC_METRE}
	angle := &ifc4.IfcSIUnit{UnitType: ifc4.IfcUnitPLANEANGLEUNIT, Name: ifc4.IfcSIUnitNameRADIAN}
	b.Model.Add(length)
	b.Model.Add(area)
	b.Model.Add(volume)
	b.Model.Add(angle)
	units := &ifc4.IfcUnitAssignment{Units: []ifc4.IfcUnit{length, area, volume, angle}}
	b.Model.Add(units)
	b.units = units
	return units
}

func (b *Builder) geometricContext() *ifc4.IfcGeometricRepresentationContext {
	if b.context != nil {
		return b.context
	}
	origin := b.point3(0, 0, 0)
	wcs := &ifc4.IfcAxis2Placement3D{Location: origin}
	b.Model.Add(wcs)
	precision := ifc4.IfcReal(1e-5)
	ctx := &ifc4.IfcGeometricRepresentationContext{
		ContextIdentifier:        labelPtr("Body"),
		ContextType:              labelPtr("Model"),
		CoordinateSpaceDimension: 3,
		Precision:                &precision,
		WorldCoordinateSystem:    wcs,
	}
	b.Model.Add(ctx)
	b.context = ctx
	return ctx
}

// root sets the IfcRoot attributes on an entity.
func (b *Builder) root(gid *ifc4.IfcGloballyUniqueId, owner *ifc4.IfcOwnerHistoryRef, name **ifc4.IfcLabel, value string) {
	*gid = b.gid()
	*owner = b.ownerHistory()
	*name = labelPtr(value)
}

func (b *Builder) relRoot(gid *ifc4.IfcGloballyUniqueId, owner *ifc4.IfcOwnerHistoryRef) {
	*gid = b.gid()
	*owner = b.ownerHistory()
}

// Project creates the IfcProject with units and a representation context.
func (b *Builder) Project(name string) *ifc4.IfcProject {
	project := &ifc4.IfcProject{}
	b.root(&project.GlobalId, &project.OwnerHistory, &project.Name, name)
	project.RepresentationContexts = []ifc4.IfcRepresentationContextRef{b.geometricContext()}
	project.UnitsInContext = b.unitAssignment()
	b.Model.Add(project)
	return project
}

// Site creates a site and aggregates it under the project.
func (b *Builder) Site(project *ifc4.IfcProject, name string) *ifc4.IfcSite {
	site := &ifc4.IfcSite{}
	b.root(&site.GlobalId, &site.OwnerHistory, &site.Name, name)
	site.ObjectPlacement = b.placement(0, 0, 0, 1, 0)
	site.LongName = labelPtr(name)
	site.CompositionType = enumPtr(ifc4.IfcElementCompositionELEMENT)
	b.Model.Add(site)
	b.aggregate(project, site)
	return site
}

// Building creates a building and aggregates it under the site.
func (b *Builder) Building(site *ifc4.IfcSite, name string) *ifc4.IfcBuilding {
	building := &ifc4.IfcBuilding{}
	b.root(&building.GlobalId, &building.OwnerHistory, &building.Name, name)
	building.ObjectPlacement = b.placement(0, 0, 0, 1, 0)
	building.LongName = labelPtr(name)
	building.CompositionType = enumPtr(ifc4.IfcElementCompositionELEMENT)
	b.Model.Add(building)
	b.aggregate(site, building)
	return building
}

// Storey creates a storey at an elevation and aggregates it under the
// building.
func (b *Builder) Storey(building *ifc4.IfcBuilding, name string, elevation float64) *ifc4.IfcBuildingStorey {
	storey := &ifc4.IfcBuildingStorey{}
	b.root(&storey.GlobalId, &storey.OwnerHistory, &storey.Name, name)
	storey.ObjectPlacement = b.placement(0, 0, elevation, 1, 0)
	storey.LongName = labelPtr(name)
	storey.CompositionType = enumPtr(ifc4.IfcElementCompositionELEMENT)
	storey.Elevation = measurePtr(elevation)
	b.Model.Add(storey)
	b.aggregate(building, storey)
	return storey
}

// WallParams describes a straight wall.
type WallParams struct {
	Name      string
	Start     [3]float64
	End       [3]float64
	Height    float64
	Thickness float64
}

// Wall creates a straight wall extruded from its rectangular profile and
// contains it in the storey.
func (b *Builder) Wall(storey *ifc4.IfcBuildingStorey, p WallParams) *ifc4.IfcWall {
	if p.Height <= 0 {
		p.Height = 3
	}
	if p.Thickness <= 0 {
		p.Thickness = 0.2
	}
	dx := p.End[0] - p.Start[0]
	dy := p.End[1] - p.Start[1]
	length := math.Hypot(dx, dy)
	if length <= 1e-9 {
		length, dx, dy = 1, 1, 0
	}
	ux, uy := dx/length, dy/length
	placement, solid := b.extrude(length, p.Thickness, p.Height, p.Start, ux, uy, false)
	wall := &ifc4.IfcWall{}
	b.root(&wall.GlobalId, &wall.OwnerHistory, &wall.Name, p.Name)
	wall.ObjectPlacement = placement
	wall.Representation = b.shape(solid, "SweptSolid")
	wall.PredefinedType = enumPtr(ifc4.IfcWallTypeSTANDARD)
	b.Model.Add(wall)
	b.contain(storey, wall)
	return wall
}

// SlabParams describes a horizontal slab.
type SlabParams struct {
	Name      string
	Origin    [3]float64
	Width     float64
	Depth     float64
	Thickness float64
}

// Slab creates a horizontal slab and contains it in the storey.
func (b *Builder) Slab(storey *ifc4.IfcBuildingStorey, p SlabParams) *ifc4.IfcSlab {
	if p.Width <= 0 {
		p.Width = 1
	}
	if p.Depth <= 0 {
		p.Depth = 1
	}
	if p.Thickness <= 0 {
		p.Thickness = 0.2
	}
	placement, solid := b.extrude(p.Width, p.Depth, p.Thickness, p.Origin, 1, 0, true)
	slab := &ifc4.IfcSlab{}
	b.root(&slab.GlobalId, &slab.OwnerHistory, &slab.Name, p.Name)
	slab.ObjectPlacement = placement
	slab.Representation = b.shape(solid, "SweptSolid")
	slab.PredefinedType = enumPtr(ifc4.IfcSlabTypeFLOOR)
	b.Model.Add(slab)
	b.contain(storey, slab)
	return slab
}

// ColumnParams describes a vertical column.
type ColumnParams struct {
	Name   string
	Origin [3]float64
	Width  float64
	Depth  float64
	Height float64
}

// Column creates a vertical column and contains it in the storey.
func (b *Builder) Column(storey *ifc4.IfcBuildingStorey, p ColumnParams) *ifc4.IfcColumn {
	if p.Width <= 0 {
		p.Width = 0.4
	}
	if p.Depth <= 0 {
		p.Depth = 0.4
	}
	if p.Height <= 0 {
		p.Height = 3
	}
	placement, solid := b.extrude(p.Width, p.Depth, p.Height, p.Origin, 1, 0, true)
	column := &ifc4.IfcColumn{}
	b.root(&column.GlobalId, &column.OwnerHistory, &column.Name, p.Name)
	column.ObjectPlacement = placement
	column.Representation = b.shape(solid, "SweptSolid")
	column.PredefinedType = enumPtr(ifc4.IfcColumnTypeCOLUMN)
	b.Model.Add(column)
	b.contain(storey, column)
	return column
}

// DoorParams describes a door as a thin box in its host wall.
type DoorParams struct {
	Name   string
	Origin [3]float64
	Width  float64
	Height float64
	Depth  float64
}

// Door creates a door and contains it in the storey.
func (b *Builder) Door(storey *ifc4.IfcBuildingStorey, p DoorParams) *ifc4.IfcDoor {
	if p.Width <= 0 {
		p.Width = 0.9
	}
	if p.Height <= 0 {
		p.Height = 2.1
	}
	if p.Depth <= 0 {
		p.Depth = 0.05
	}
	placement, solid := b.extrude(p.Width, p.Depth, p.Height, p.Origin, 1, 0, true)
	door := &ifc4.IfcDoor{}
	b.root(&door.GlobalId, &door.OwnerHistory, &door.Name, p.Name)
	door.ObjectPlacement = placement
	door.Representation = b.shape(solid, "SweptSolid")
	door.OverallHeight = positiveMeasurePtr(p.Height)
	door.OverallWidth = positiveMeasurePtr(p.Width)
	door.PredefinedType = enumPtr(ifc4.IfcDoorTypeDOOR)
	b.Model.Add(door)
	b.contain(storey, door)
	return door
}

// WindowParams describes a window as a thin box in its host wall.
type WindowParams struct {
	Name   string
	Origin [3]float64
	Width  float64
	Height float64
	Depth  float64
}

// Window creates a window and contains it in the storey.
func (b *Builder) Window(storey *ifc4.IfcBuildingStorey, p WindowParams) *ifc4.IfcWindow {
	if p.Width <= 0 {
		p.Width = 1.2
	}
	if p.Height <= 0 {
		p.Height = 1.2
	}
	if p.Depth <= 0 {
		p.Depth = 0.05
	}
	placement, solid := b.extrude(p.Width, p.Depth, p.Height, p.Origin, 1, 0, true)
	window := &ifc4.IfcWindow{}
	b.root(&window.GlobalId, &window.OwnerHistory, &window.Name, p.Name)
	window.ObjectPlacement = placement
	window.Representation = b.shape(solid, "SweptSolid")
	window.OverallHeight = positiveMeasurePtr(p.Height)
	window.OverallWidth = positiveMeasurePtr(p.Width)
	window.PredefinedType = enumPtr(ifc4.IfcWindowTypeWINDOW)
	b.Model.Add(window)
	b.contain(storey, window)
	return window
}

// PropertySet attaches a named property set to an object. Values may be
// string, bool, int/int64, float64, or an ifc4.IfcValue; other values are
// written as labels.
func (b *Builder) PropertySet(obj ifc4.IfcObjectDefinitionRef, name string, props map[string]any) *ifc4.IfcPropertySet {
	keys := make([]string, 0, len(props))
	for k := range props {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	properties := make([]ifc4.IfcPropertyRef, 0, len(keys))
	for _, k := range keys {
		pv := &ifc4.IfcPropertySingleValue{
			Name:         ifc4.IfcIdentifier(k),
			NominalValue: propertyValue(props[k]),
		}
		b.Model.Add(pv)
		properties = append(properties, pv)
	}
	pset := &ifc4.IfcPropertySet{HasProperties: properties}
	b.root(&pset.GlobalId, &pset.OwnerHistory, &pset.Name, name)
	b.Model.Add(pset)
	rel := &ifc4.IfcRelDefinesByProperties{}
	b.relRoot(&rel.GlobalId, &rel.OwnerHistory)
	rel.RelatedObjects = []ifc4.IfcObjectDefinitionRef{obj}
	rel.RelatingPropertyDefinition = pset
	b.Model.Add(rel)
	return pset
}

// Material attaches a named material to an object.
func (b *Builder) Material(obj ifc4.IfcDefinitionSelect, name string) *ifc4.IfcMaterial {
	material := &ifc4.IfcMaterial{Name: ifc4.IfcLabel(name)}
	b.Model.Add(material)
	rel := &ifc4.IfcRelAssociatesMaterial{}
	b.relRoot(&rel.GlobalId, &rel.OwnerHistory)
	rel.RelatedObjects = []ifc4.IfcDefinitionSelect{obj}
	rel.RelatingMaterial = material
	b.Model.Add(rel)
	return material
}

func (b *Builder) aggregate(parent, child ifc4.IfcObjectDefinitionRef) {
	rel := &ifc4.IfcRelAggregates{}
	b.relRoot(&rel.GlobalId, &rel.OwnerHistory)
	rel.RelatingObject = parent
	rel.RelatedObjects = []ifc4.IfcObjectDefinitionRef{child}
	b.Model.Add(rel)
}

func (b *Builder) contain(storey *ifc4.IfcBuildingStorey, e ifc4.IfcProductRef) {
	key := storey.EntityID()
	rel := b.contained[key]
	if rel == nil {
		rel = &ifc4.IfcRelContainedInSpatialStructure{}
		b.relRoot(&rel.GlobalId, &rel.OwnerHistory)
		rel.RelatingStructure = storey
		b.Model.Add(rel)
		b.contained[key] = rel
	}
	rel.RelatedElements = append(rel.RelatedElements, e)
}

// extrude builds a rectangular extrusion and its local placement. With
// centered false the profile starts at the placement origin along X; with
// centered true it is centred on it.
func (b *Builder) extrude(length, width, height float64, origin [3]float64, ux, uy float64, centered bool) (*ifc4.IfcLocalPlacement, *ifc4.IfcExtrudedAreaSolid) {
	placement := b.placement(origin[0], origin[1], origin[2], ux, uy)
	var position *ifc4.IfcAxis2Placement2D
	if !centered {
		position = b.placement2(length/2, 0)
	}
	profile := &ifc4.IfcRectangleProfileDef{
		ProfileType: ifc4.IfcProfileTypeAREA,
		ProfileName: labelPtr("Box"),
		Position:    position,
		XDim:        ifc4.IfcPositiveLengthMeasure(length),
		YDim:        ifc4.IfcPositiveLengthMeasure(width),
	}
	b.Model.Add(profile)
	direction := &ifc4.IfcDirection{DirectionRatios: []ifc4.IfcReal{0, 0, 1}}
	b.Model.Add(direction)
	solid := &ifc4.IfcExtrudedAreaSolid{
		SweptArea:         profile,
		ExtrudedDirection: direction,
		Depth:             ifc4.IfcPositiveLengthMeasure(height),
	}
	b.Model.Add(solid)
	return placement, solid
}

func (b *Builder) shape(item ifc4.IfcRepresentationItemRef, representationType string) *ifc4.IfcProductDefinitionShape {
	rep := &ifc4.IfcShapeRepresentation{
		ContextOfItems:           b.geometricContext(),
		RepresentationIdentifier: labelPtr("Body"),
		RepresentationType:       labelPtr(representationType),
		Items:                    []ifc4.IfcRepresentationItemRef{item},
	}
	b.Model.Add(rep)
	shape := &ifc4.IfcProductDefinitionShape{
		Representations: []ifc4.IfcRepresentationRef{rep},
	}
	b.Model.Add(shape)
	return shape
}

func (b *Builder) point3(x, y, z float64) *ifc4.IfcCartesianPoint {
	point := &ifc4.IfcCartesianPoint{Coordinates: []ifc4.IfcLengthMeasure{
		ifc4.IfcLengthMeasure(x),
		ifc4.IfcLengthMeasure(y),
		ifc4.IfcLengthMeasure(z),
	}}
	b.Model.Add(point)
	return point
}

func (b *Builder) placement2(x, y float64) *ifc4.IfcAxis2Placement2D {
	point := &ifc4.IfcCartesianPoint{Coordinates: []ifc4.IfcLengthMeasure{
		ifc4.IfcLengthMeasure(x),
		ifc4.IfcLengthMeasure(y),
	}}
	b.Model.Add(point)
	placement := &ifc4.IfcAxis2Placement2D{Location: point}
	b.Model.Add(placement)
	return placement
}

func (b *Builder) placement(x, y, z, ux, uy float64) *ifc4.IfcLocalPlacement {
	point := b.point3(x, y, z)
	var ref *ifc4.IfcDirection
	if ux != 0 || uy != 0 {
		length := math.Hypot(ux, uy)
		ref = &ifc4.IfcDirection{DirectionRatios: []ifc4.IfcReal{
			ifc4.IfcReal(ux / length),
			ifc4.IfcReal(uy / length),
			0,
		}}
		b.Model.Add(ref)
	}
	axis := &ifc4.IfcAxis2Placement3D{Location: point, RefDirection: ref}
	b.Model.Add(axis)
	placement := &ifc4.IfcLocalPlacement{RelativePlacement: axis}
	b.Model.Add(placement)
	return placement
}

func labelPtr(s string) *ifc4.IfcLabel {
	v := ifc4.IfcLabel(s)
	return &v
}

func measurePtr(v float64) *ifc4.IfcLengthMeasure {
	m := ifc4.IfcLengthMeasure(v)
	return &m
}

func positiveMeasurePtr(v float64) *ifc4.IfcPositiveLengthMeasure {
	m := ifc4.IfcPositiveLengthMeasure(v)
	return &m
}

func enumPtr[T ~string](v T) *T { return &v }

func propertyValue(v any) ifc4.IfcValue {
	switch x := v.(type) {
	case ifc4.IfcValue:
		return x
	case string:
		return ifc4.IfcLabel(x)
	case bool:
		return ifc4.IfcBoolean(x)
	case int:
		return ifc4.IfcInteger(x)
	case int64:
		return ifc4.IfcInteger(x)
	case float64:
		return ifc4.IfcReal(x)
	case float32:
		return ifc4.IfcReal(x)
	default:
		return ifc4.IfcLabel(fmt.Sprint(v))
	}
}
