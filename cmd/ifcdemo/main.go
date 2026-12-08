// Command ifcdemo writes a small IFC4 model with two walls, a slab, a door
// and a window. It is the end-to-end smoke test for the writer; the file can
// be opened by go-topo or any IFC viewer.
package main

import (
	"fmt"
	"os"

	"github.com/flywave/go-ifc/model"
)

func main() {
	out := "demo.ifc"
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	m := model.New("IFC4")
	b := model.NewBuilder(m)
	project := b.Project("go-ifc demo")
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
	b.Wall(storey, model.WallParams{
		Name:      "Wall 2",
		Start:     [3]float64{10, 0, 0},
		End:       [3]float64{10, 6, 0},
		Height:    3,
		Thickness: 0.2,
	})
	b.Slab(storey, model.SlabParams{
		Name:      "Floor",
		Origin:    [3]float64{5, 3, 0},
		Width:     10,
		Depth:     6,
		Thickness: 0.2,
	})
	b.Door(storey, model.DoorParams{
		Name:   "Door 1",
		Origin: [3]float64{2, 0, 0},
		Width:  0.9,
		Height: 2.1,
		Depth:  0.05,
	})
	b.Window(storey, model.WindowParams{
		Name:   "Window 1",
		Origin: [3]float64{6, 0, 1},
		Width:  1.2,
		Height: 1.2,
		Depth:  0.05,
	})
	b.PropertySet(wall, "Pset_WallCommon", map[string]any{
		"IsExternal":  true,
		"LoadBearing": false,
		"Reference":   "W-1",
	})
	b.Material(wall, "Concrete")

	if err := m.WriteFile(out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s (%d entities)\n", out, m.Len())
}
