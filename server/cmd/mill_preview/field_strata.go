package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// A cut holds grade and strain. Flips and transposition preserve the authored
// costs. Both orientations are checked for a viable route before play.
type seamDef struct {
	Name  string
	Grade int
	Cuts  [][2]int
}
type seamBook struct {
	Strain, Rich, Apprentice, Master, Practice int
	Gem, Atlas, Guide                          string
	Deposits                                   map[string]seamDef
	Surface                                    map[string]string
}
type seamRun struct {
	Turn, Pattern int
	Path          []int
}
type seamLedger struct {
	Turn   int
	Open   map[string]seamRun
	Mapped map[string]bool
}
type seamView struct {
	farmPlay
	Cuts []cutView `json:"cuts,omitempty"`
}
type cutView struct {
	Grade  int  `json:"grade"`
	Cost   int  `json:"cost"`
	Chosen bool `json:"chosen,omitempty"`
	Ready  bool `json:"ready,omitempty"`
}

func (f *fieldSession) checkSeams() error {
	b := f.economy.Husbandry.Prospecting
	if b.Rich < 3 || b.Strain <= b.Rich || b.Apprentice < 2 || b.Master <= b.Apprentice || b.Practice <= 0 || f.material(b.Gem).ID == "" || f.material(b.Atlas).ID == "" || b.Guide == "" || len(b.Deposits) == 0 {
		return fmt.Errorf("invalid prospecting rules")
	}
	for id, node := range f.economy.Nodes {
		if node.Profession == "Mining" && b.Deposits[id].Name == "" && b.Surface[id] == "" {
			return fmt.Errorf("missing survey for %s", id)
		}
	}
	for id, source := range b.Surface {
		node, deep := f.economy.Nodes[id], f.economy.Nodes[source]
		if node.Profession != "Mining" || f.place(id).Kind != "mine" || b.Deposits[id].Name != "" || b.Deposits[source].Name == "" || node.Item != deep.Item || node.Delay <= deep.Delay {
			return fmt.Errorf("invalid surface ore at %s", id)
		}
	}
	for id, w := range b.Deposits {
		if f.economy.Nodes[id].Profession != "Mining" || f.place(id).Kind != "mine" || w.Name == "" || len(w.Cuts) != 9 || w.Grade < 1 {
			return fmt.Errorf("invalid deposit %s", id)
		}
		for _, cut := range w.Cuts {
			if cut[0] < 1 || cut[1] < 1 {
				return fmt.Errorf("invalid mineral grading at %s", id)
			}
		}
		for _, pattern := range []int{0, 4} {
			if !w.viable(pattern, b) {
				return fmt.Errorf("no viable survey or ore route at %s", id)
			}
		}
	}
	return nil
}

func (w seamDef) viable(pattern int, b seamBook) bool {
	rich, grade := false, false
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			for k := 0; k < 3; k++ {
				r := seamRun{Pattern: pattern, Path: []int{3 * i, 3*j + 1, 3*k + 2}}
				g, cost, ok := w.score(r)
				if !ok {
					continue
				}
				rich = rich || cost <= b.Rich
				grade = grade || (g >= w.Grade && cost <= b.Strain)
			}
		}
	}
	return rich && grade
}

func (w seamDef) cut(pattern, slot int) [2]int {
	x, y := slot%3, slot/3
	if pattern&1 != 0 {
		x = 2 - x
	}
	if pattern&2 != 0 {
		y = 2 - y
	}
	if pattern&4 != 0 {
		x, y = y, x
	}
	return w.Cuts[y*3+x]
}

func (w seamDef) score(r seamRun) (int, int, bool) {
	if r.Pattern < 0 || r.Pattern >= 8 || len(r.Path) > 3 || len(w.Cuts) != 9 {
		return 0, 0, false
	}
	grade, cost := 0, 0
	for i, slot := range r.Path {
		if slot < 0 || slot > 8 || slot%3 != i {
			return 0, 0, false
		}
		if i > 0 {
			jump := slot/3 - r.Path[i-1]/3
			if jump < -1 || jump > 1 {
				return 0, 0, false
			}
		}
		c := w.cut(r.Pattern, slot)
		grade += c[0]
		cost += c[1]
	}
	return grade, cost, true
}

func (f *fieldSession) validSeams(s seamLedger) bool {
	b := f.economy.Husbandry.Prospecting
	for id, r := range s.Open {
		if _, cost, ok := b.Deposits[id].score(r); !ok || cost > b.Strain+1 || r.Turn <= 0 || r.Turn > s.Turn {
			return false
		}
	}
	for id, done := range s.Mapped {
		if !done || b.Deposits[id].Name == "" {
			return false
		}
	}
	return s.Turn >= 0 && s.Turn < 1<<30
}

func (f *fieldSession) exposeSeam(id string) {
	b := f.economy.Husbandry.Prospecting
	if b.Deposits[id].Name == "" {
		return
	}
	s := &f.Prospecting
	if s.Open == nil {
		s.Open = make(map[string]seamRun)
	}
	s.Turn++
	s.Open[id] = seamRun{Turn: s.Turn, Pattern: int((uint64(f.Seed) + uint64(s.Turn)*5) % 8)}
	f.Progress.Message += " • Trace vein · Garden / Mine"
	f.dirty = true
}

func (f *fieldSession) seamLimit() int {
	b := f.economy.Husbandry.Prospecting
	if f.tradeLevel("Mining") >= b.Apprentice {
		return b.Strain + 1
	}
	return b.Strain
}

// Tapping an earlier column replaces the path from there. A wrong move
// can be revised for free until the player chooses a single reward.
func (w seamDef) trace(r seamRun, slot, limit int) (seamRun, bool) {
	if slot < 0 || slot > 8 || slot%3 > len(r.Path) {
		return r, false
	}
	r.Path = append(slices.Clone(r.Path[:slot%3]), slot)
	_, cost, valid := w.score(r)
	return r, valid && cost <= limit
}

func (f *fieldSession) seamPay(id string, r seamRun) (int, int) {
	b := f.economy.Husbandry.Prospecting
	w := b.Deposits[id]
	grade, strain, valid := w.score(r)
	if !valid || len(r.Path) != 3 || strain > f.seamLimit() {
		return 0, 0
	}
	ore, xp := 1, 0
	if strain <= b.Rich {
		ore++
	}
	if grade >= w.Grade {
		xp = b.Practice
		if f.tradeLevel("Mining") >= b.Master {
			xp++
		}
	}
	return ore, xp
}

func (f *fieldSession) cutSeam(id string, turn int, op string) {
	if !f.hasProfession("Mining") {
		f.Progress.Message = "Learn Mining in Crafting › Trades first."
		return
	}
	s := &f.Prospecting
	r, ok := s.Open[id]
	if !ok || turn != r.Turn {
		f.Progress.Message = "That seam changed. Follow the current cut."
		return
	}
	b := f.economy.Husbandry.Prospecting
	if slot, err := strconv.Atoi(op); err == nil {
		next, valid := b.Deposits[id].trace(r, slot, f.seamLimit())
		if !valid {
			f.Progress.Message = "Choose a lit cut or revise the path."
			return
		}
		s.Turn++
		next.Turn = s.Turn
		s.Open[id] = next
		f.dirty = true
		f.Progress.Message = "Trace the vein • Tap an earlier column to revise."
		return
	}
	ore, xp := f.seamPay(id, r)
	switch {
	case op == "a" && ore > 0:
		item := f.economy.Nodes[id].Item
		f.give(item, ore)
		f.Progress.Message = fmt.Sprintf("Split the vein • +%d %s", ore, f.material(item).Name)
	case op == "b" && xp > 0:
		n := f.practice("Mining", xp)
		f.Progress.Message = fmt.Sprintf("Surveyed %s • Mining +%d", b.Deposits[id].Name, n)
		if !s.Mapped[id] {
			if s.Mapped == nil {
				s.Mapped = map[string]bool{}
			}
			s.Mapped[id] = true
			f.give(b.Gem, 1)
			f.Progress.Message += " • +1 " + f.material(b.Gem).Name
			if len(s.Mapped) == len(b.Deposits) {
				f.give(b.Atlas, 1)
				f.Progress.Message += " • Chart complete • +1 " + f.material(b.Atlas).Name
			}
		}
	default:
		return
	}
	f.filingsCut(id, op, ore)
	delete(s.Open, id)
	f.dirty = true
}

func (f *fieldSession) miningFrame(v *fieldFrame) {
	b := f.economy.Husbandry.Prospecting
	s := f.Prospecting
	limit := f.seamLimit()
	for id, r := range s.Open {
		site := f.place(id)
		w := b.Deposits[id]
		g, cost, _ := w.score(r)
		c := seamView{farmPlay: farmPlay{ID: id, Name: w.Name + " · " + site.Name, Icon: f.economy.Icons["Mining"], Status: fmt.Sprintf("Grade %d/%d  ·  Strain %d/%d", g, w.Grade, cost, limit), Board: true}}
		for i := 0; i < 9; i++ {
			cut := w.cut(r.Pattern, i)
			_, ok := w.trace(r, i, limit)
			c.Cuts = append(c.Cuts, cutView{cut[0], cut[1], slices.Contains(r.Path, i), ok})
		}
		c.Detail = fmt.Sprintf("Go left to right, straight or diagonal. Tap again to revise.\n\n+ Grade   − Strain\nSpend ≤%d for double ore. Reach grade %d to survey.", b.Rich, w.Grade)
		ore, xp := f.seamPay(id, r)
		if ore > 0 {
			c.First = fmt.Sprintf("Take %s ×%d", f.material(f.economy.Nodes[id].Item).Name, ore)
			c.Detail = "Tap any earlier column to revise before claiming."
			if xp > 0 {
				c.Second = fmt.Sprintf("Survey  +%d XP", f.practiceXP("Mining", xp))
				if !s.Mapped[id] {
					c.Detail += "\n\nFirst survey also earns " + f.material(b.Gem).Name + "."
				}
			} else {
				c.Detail += fmt.Sprintf("\n\nReach grade %d to survey for Mining XP.", w.Grade)
			}
		}
		if f.hasProfession("Mining") {
			f.filingsGuide(&c)
			f.farmOffer(&c.farmPlay, site, r.Turn, v.Combat)
		} else {
			c.Board = false
			c.First, c.Second = "", ""
			c.Detail = "Learn Mining in Crafting › Trades to continue this vein."
		}
		v.Seams = append(v.Seams, c)
	}
	slices.SortFunc(v.Seams, func(a, c seamView) int { return s.Open[c.ID].Turn - s.Open[a.ID].Turn })
	guide := fmt.Sprintf("%s\n\nFirst surveys earn %s. Map all %d for %s. Mining Lv %d adds one strain capacity. Lv %d adds survey XP.", b.Guide, f.material(b.Gem).Name, len(b.Deposits), f.material(b.Atlas).Name, b.Apprentice, b.Master)
	var names []string
	for id := range s.Mapped {
		names = append(names, f.place(id).Name)
	}
	if len(names) > 0 {
		slices.Sort(names)
		guide += "\n\nMapped   ·   " + strings.Join(names, ", ")
	}
	v.Seams = append(v.Seams, seamView{farmPlay: farmPlay{ID: "how", Name: "Prospector’s chart", Status: fmt.Sprintf("Mapped %d / %d   ·   Mining Lv %d", len(s.Mapped), len(b.Deposits), f.tradeLevel("Mining")), Icon: f.economy.Icons["Mining"], Detail: guide}})
}
