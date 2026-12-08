// Command ifcrvt writes IFC4 building elements from a JSON dump of RVT
// element records: id, BuiltInCategory and world bounding box. With a targets
// file it exports only the ElementIds that appear in a reference IFC export,
// which makes the output directly comparable with Revit's own export.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/flywave/go-ifc/ifc4"
	"github.com/flywave/go-ifc/model"
)

type record struct {
	ID       uint32     `json:"id"`
	Category int64      `json:"category"`
	BBox     [6]float64 `json:"bbox"`
}

type targets struct {
	Walls   []uint32 `json:"walls"`
	Doors   []uint32 `json:"doors"`
	Windows []uint32 `json:"windows"`
	Columns []uint32 `json:"columns"`
	Floors  []uint32 `json:"floors"`
}

func main() {
	recordsPath := flag.String("records", "", "JSON array of RVT records")
	targetsPath := flag.String("targets", "", "optional JSON of reference ElementIds by class")
	out := flag.String("out", "rvt.ifc", "output IFC")
	flag.Parse()
	if *recordsPath == "" {
		fmt.Fprintln(os.Stderr, "-records is required")
		os.Exit(2)
	}
	raw, err := os.ReadFile(*recordsPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var records []record
	if err := json.Unmarshal(raw, &records); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var wanted map[string]map[uint32]bool
	if *targetsPath != "" {
		traw, err := os.ReadFile(*targetsPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var t targets
		if err := json.Unmarshal(traw, &t); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		wanted = map[string]map[uint32]bool{
			"walls":   setOf(t.Walls),
			"doors":   setOf(t.Doors),
			"windows": setOf(t.Windows),
			"columns": setOf(t.Columns),
			"floors":  setOf(t.Floors),
		}
	}

	m := model.New("IFC4")
	b := model.NewBuilder(m)
	project := b.Project("RVT export")
	site := b.Site(project, "Site")
	building := b.Building(site, "Building")
	storey := b.Storey(building, "Level 1", 0)

	counts := map[string]int{}
	for _, r := range records {
		key, class := classOf(r.Category)
		if key == "" {
			continue
		}
		if wanted != nil && !wanted[key][r.ID] {
			continue
		}
		dx := r.BBox[3] - r.BBox[0]
		dy := r.BBox[4] - r.BBox[1]
		dz := r.BBox[5] - r.BBox[2]
		if dx <= 1e-6 || dy <= 1e-6 || dz <= 1e-6 {
			continue
		}
		cx := (r.BBox[0] + r.BBox[3]) / 2
		cy := (r.BBox[1] + r.BBox[4]) / 2
		name := fmt.Sprintf("%s %d", class, r.ID)
		switch key {
		case "walls":
			e := b.Wall(storey, model.WallParams{
				Name: name, Start: [3]float64{r.BBox[0], cy, r.BBox[2]},
				End: [3]float64{r.BBox[3], cy, r.BBox[2]}, Height: dz, Thickness: dy,
			})
			e.Tag = tag(r.ID)
		case "doors":
			e := b.Door(storey, model.DoorParams{
				Name: name, Origin: [3]float64{cx, cy, r.BBox[2]},
				Width: dx, Height: dz, Depth: dy,
			})
			e.Tag = tag(r.ID)
		case "windows":
			e := b.Window(storey, model.WindowParams{
				Name: name, Origin: [3]float64{cx, cy, r.BBox[2]},
				Width: dx, Height: dz, Depth: dy,
			})
			e.Tag = tag(r.ID)
		case "columns":
			e := b.Column(storey, model.ColumnParams{
				Name: name, Origin: [3]float64{cx, cy, r.BBox[2]},
				Width: dx, Depth: dy, Height: dz,
			})
			e.Tag = tag(r.ID)
		case "floors":
			e := b.Slab(storey, model.SlabParams{
				Name: name, Origin: [3]float64{cx, cy, r.BBox[2]},
				Width: dx, Depth: dy, Thickness: dz,
			})
			e.Tag = tag(r.ID)
		}
		counts[key]++
	}
	if err := m.WriteFile(*out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s: %d elements (walls=%d doors=%d windows=%d columns=%d floors=%d)\n",
		*out, m.Len(), counts["walls"], counts["doors"], counts["windows"], counts["columns"], counts["floors"])
}

func classOf(category int64) (string, string) {
	switch category {
	case -2000011:
		return "walls", "IfcWall"
	case -2000023:
		return "doors", "IfcDoor"
	case -2000014:
		return "windows", "IfcWindow"
	case -2000100:
		return "columns", "IfcColumn"
	case -2000032, -2001263:
		return "floors", "IfcSlab"
	}
	return "", ""
}

func setOf(ids []uint32) map[uint32]bool {
	out := make(map[uint32]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out
}

func tag(id uint32) *ifc4.IfcIdentifier {
	v := ifc4.IfcIdentifier(strconv.FormatUint(uint64(id), 10))
	return &v
}
