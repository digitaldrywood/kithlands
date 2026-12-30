package main

import (
	"fmt"
	"slices"
)

const (
	westTruck   = woodPrefix + "west_tram"
	eastTruck   = woodPrefix + "east_tram"
	woodIron    = "wood:iron"
	woodShaft   = "wood:shaft"
	woodTurns   = "wood:teeth"
	woodRatchet = "wood:pulls"
	yardWolf    = "old_caskjaw"
)

var woodOrders = [...]struct {
	key          string
	steps, other int
}{
	{"rings", 3, 0}, {"sills", 4, 3}, {"grate", 3, 0},
	{"burr", 3, 3}, {"hoop", 4, 2}, {"axle", 3, 0}, {"pawl", 3, 0}, {"line", 4, 3},
	{"stile", 3, 3}, {"bud", 4, 0}, {"spout", 3, 1}, {"round", 3, 3}, {"span", 3, 2},
	{"skep", 4, 1}, {"windfall", 3, 3}, {"batch", 3, 2}, {"basket", 3, 3},
	{"shadow", 3, 0}, {"pip", 2, 1}, {"baffle", 3, 1}, {"peal", 2, 0},
	{"plumb", 3, 0}, {"scions", 3, 0}, {"head", 3, 0}, {"graft", 3, 0}, {"drawroot", 2, 0},
	{"register", 2, 1}, {"thimble", 2, 0}, {"lodging", 2, 1}, {"whale", 3, 1}, {"dew", 4, 4}, {"pull", 6, 2},
	{"tokens", 3, 0}, {"skids", 3, 1}, {"lamp", 3, 1},
}

type southernYard struct {
	Posts, Supply, Stock, Bonus, Axles, Deliver, Proof []string
	Pull, Teeth                                        []int
	Idle, Ride, Adjust, Reset, Haul, Transfer          string
}

type woodYardView struct {
	Shaft   int  `json:"shaft"`
	Tram    bool `json:"tram"`
	Tension int  `json:"tension"`
	Target  int  `json:"target"`
}

func (f *fieldSession) checkYard() error {
	y := &f.secondToll.wood.Yard
	for _, pair := range [][]string{y.Posts, y.Supply, y.Stock, y.Bonus, y.Axles, y.Deliver, y.Proof} {
		if len(pair) != 2 || slices.Contains(pair, "") {
			return fmt.Errorf("missing orchard alternative")
		}
	}
	for i := range 2 {
		if f.material(y.Supply[i]).ID == "" || f.material(y.Stock[i]).ID == "" {
			return fmt.Errorf("invalid yard stores")
		}
	}
	if slices.Contains([]string{y.Idle, y.Ride, y.Adjust, y.Reset, y.Haul, y.Transfer}, "") || f.place(westTruck).Kind != "toll" || f.place(eastTruck).Kind != "toll" {
		return fmt.Errorf("missing barrel line")
	}
	if len(y.Teeth) != 2 || len(y.Pull) != 2 || y.Pull[0] < 1 || y.Pull[1] <= y.Pull[0] || y.Teeth[0] != 2*y.Pull[0]+y.Pull[1] || y.Teeth[1] != 2*y.Pull[1]+y.Pull[0] {
		return fmt.Errorf("inconsistent pawl settings")
	}
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == yardWolf && p.Level == 20 && p.dist(f.place(woodPrefix+"wolf").point) < 2
	}) {
		return fmt.Errorf("missing cart guard")
	}
	return nil
}
func (f *fieldSession) yardLoad() int {
	return f.secondToll.wood.Yard.Teeth[woodBank(0, f.Marks[woodShaft])]
}
func (f *fieldSession) yardState() woodYardView {
	v := woodYardView{Shaft: f.Marks[woodShaft], Tram: f.done("wood_line")}
	if f.Marks["accepted:wood_pawl"] > 0 && !f.done("wood_pawl") && f.Marks["walk:pawl"] == 1 {
		v.Target, v.Tension = f.yardLoad(), f.Marks[woodTurns]
	}
	return v
}
func (f *fieldSession) yardText(i int, q *questDef) {
	y := f.secondToll.wood.Yard
	pick := woodBank(0, f.Marks[woodShaft])
	switch i {
	case 3:
		q.Description += " " + y.Posts[woodBank(0, f.Marks[woodRoute])]
	case 4:
		if f.progress(*q) >= 2 {
			q.Coda = y.Bonus[woodBank(0, f.Marks[woodIron])]
		}
	case 6:
		f.woodOrderLead(q, 1)
		q.Description += " " + y.Proof[pick]
	case 7:
		q.Description += " " + y.Axles[pick]
		q.Coda = y.Transfer
	}
	if q.Coda != "" {
		q.ReadyLine += " " + q.Coda
	}
}
func (f *fieldSession) yardStep(i, n int) riverStep {
	d := &f.secondToll.wood
	y, j := d.Yard, d.Jobs[i]
	s := j.Steps[n]
	switch i {
	case 3:
		if f.Marks[woodRoute] == 2 {
			return j.Reverse[n]
		}
	case 4:
		if n == 2 && f.Marks[woodIron] == 2 {
			return j.Reverse[1]
		}
	case 6:
		if n <= 1 {
			load := fmt.Sprintf(y.Adjust, f.Marks[woodTurns], f.yardLoad())
			s.Line += " " + load
			if n == 1 {
				s.Task += " " + load
			}
		} else {
			s.Line += " " + y.Proof[woodBank(0, f.Marks[woodShaft])]
			s.Correct = woodBank(0, f.Marks[woodShaft])
		}
	case 7:
		if n == 3 {
			s.Choices = []string{y.Deliver[woodBank(0, f.Marks[woodShaft])]}
		} else if f.Marks[woodShaft] == 2 {
			return j.Reverse[n]
		}
	}
	return s
}
func (f *fieldSession) woodToken(i, n, k int) string {
	if i == 1 && n == 1 && f.Marks[yokeGuard] != 0 {
		return fmt.Sprintf("yoke:%d:%d", f.Marks[yokeGuard], k)
	}
	v := fmt.Sprintf("%d:%d:%d", i, n, k)
	if i == 23 && n == 1 {
		v += fmt.Sprintf(":%d", f.Marks["wood:strokes"])
	}
	if i == 6 && n == 1 {
		v += fmt.Sprintf(":%d", f.Marks[woodRatchet])
	}
	return v
}

func (f *fieldSession) turnYard(k int) bool {
	y := &f.secondToll.wood.Yard
	next := f.Marks[woodTurns] + y.Pull[k]
	f.Marks[woodRatchet]++
	switch {
	case next > f.yardLoad():
		delete(f.Marks, woodTurns)
		f.Progress.Message = y.Reset
	case next == f.yardLoad():
		delete(f.Marks, woodTurns)
		return true
	default:
		f.Marks[woodTurns] = next
		f.Progress.Message = fmt.Sprintf(y.Adjust, next, f.yardLoad())
	}
	return false
}

func (f *fieldSession) fitYard(i, n int, site string) bool {
	y := &f.secondToll.wood.Yard
	switch {
	case i == 4 && n == 1:
		pick := 0
		if site == woodPrefix+"wolf" {
			if !slices.ContainsFunc(f.Foes, func(e foeState) bool { return e.ID == yardWolf && e.HP == 0 }) {
				f.Progress.Message = y.Haul
				return false
			}
			pick = 1
		}
		f.Marks[woodIron] = pick + 1
		f.give(y.Supply[pick], 2)
	case i == 7 && n == 3:
		f.give(y.Stock[woodBank(0, f.Marks[woodShaft])], 2)
	}
	return true
}

func (f *fieldSession) yardRide(id string) (string, string) {
	y := &f.secondToll.wood.Yard
	if !f.done("wood_line") {
		return "", y.Idle
	}
	to := eastTruck
	if id == eastTruck {
		to = westTruck
	}
	return to, fmt.Sprintf(y.Ride, f.place(to).Name)
}
