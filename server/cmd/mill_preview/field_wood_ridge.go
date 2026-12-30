package main

import (
	"fmt"
	"slices"
)

const (
	westSpan        = woodPrefix + "west_span"
	eastSpan        = woodPrefix + "east_span"
	woodWater       = "wood:outlet"
	legacyWoodWater = "wood:water"
	woodAwake       = "wood:awake"
)

type wrenhook struct {
	Report, Wet, Gifts                               []string
	Magic, Career, Wake, Measure, Open, Ride, Closed string
	Cost                                             int
}

type woodRidgeView struct {
	Water      int  `json:"water"`
	Awake      bool `json:"awake"`
	Footbridge bool `json:"footbridge"`
}

func (f *fieldSession) checkWrenhook() error {
	r := &f.secondToll.wood.Ridge
	if r.Cost <= 0 || r.Cost > 100 || slices.Contains([]string{r.Magic, r.Career, r.Wake, r.Measure, r.Open, r.Ride, r.Closed}, "") ||
		!slices.ContainsFunc(f.heroes, func(h fieldHero) bool { return slices.Contains(h.Paths, r.Career) }) {
		return fmt.Errorf("invalid bud lesson")
	}
	for _, pair := range [][]string{r.Report, r.Wet, r.Gifts} {
		if len(pair) != 2 || slices.Contains(pair, "") {
			return fmt.Errorf("missing Wrenhook alternative")
		}
	}
	for _, gift := range r.Gifts {
		if f.material(gift).ID == "" {
			return fmt.Errorf("unknown Wrenhook supply %s", gift)
		}
	}
	j := f.secondToll.wood.Jobs[9]
	if len(j.Steps[0].Choices) != 1 || len(j.Steps[3].Choices) != 2 {
		return fmt.Errorf("invalid listening choices")
	}
	return nil
}

func (f *fieldSession) ridgeWater() int {
	if outlet := f.Marks[woodWater]; outlet > 0 {
		return outlet
	}
	if f.Marks["walk:spout"] < 2 && !f.done("wood_spout") {
		return 0
	}
	if f.Marks[legacyWoodWater] == 2 {
		return 2
	}
	return 1
}

func (f *fieldSession) ridgeState() woodRidgeView {
	return woodRidgeView{Water: f.ridgeWater(), Awake: f.Marks[woodAwake] > 0, Footbridge: f.done("wood_span")}
}

func (f *fieldSession) ridgeOutlet() int {
	if f.ridgeWater() == 2 {
		return 1
	}
	return 0
}

func (f *fieldSession) canWakeBud() bool {
	d := f.secondToll.wood.Ridge
	return f.Progress.Size > 0 && f.Progress.HP[f.Leader] > 0 && f.hero(f.Lineup[f.Leader]).ClassID == d.Career && f.Mana[f.Leader] >= float64(d.Cost)
}

func (f *fieldSession) wakeBud() bool {
	if !f.canWakeBud() {
		return false
	}
	f.spendMana(f.Leader, float64(f.secondToll.wood.Ridge.Cost))
	f.questItem(woodAwake, 1)
	return true
}

func (f *fieldSession) ridgeText(i int, q *questDef) {
	r := f.secondToll.wood.Ridge
	switch i {
	case 8:
		q.Description += " " + r.Report[woodBank(0, f.Marks[woodRoute])]
	case 10:
		if f.ridgeWater() > 0 {
			q.Coda = r.Wet[f.ridgeOutlet()]
		}
	case 11:
		q.Description += " " + r.Wet[f.ridgeOutlet()]
	case 12:
		q.Coda = r.Open
	}
	if q.Coda != "" {
		q.ReadyLine += " " + q.Coda
	}
}

func (f *fieldSession) ridgeStep(i, n int) riverStep {
	d := &f.secondToll.wood
	j, r := d.Jobs[i], d.Ridge
	s := j.Steps[n]
	switch i {
	case 8:
		if f.Marks[woodRoute] == 2 {
			return j.Reverse[n]
		}
	case 9:
		if n == 0 && f.canWakeBud() {
			s.Choices = append(slices.Clip(s.Choices), fmt.Sprintf(r.Magic, r.Cost))
		}
		if n == 3 {
			if f.Marks[woodAwake] > 0 {
				s.Line += " " + r.Wake
			} else {
				s.Line += " " + r.Measure
			}
		}
	case 10:
		if n == 2 && f.ridgeOutlet() == 1 {
			return j.Reverse[0]
		}
	case 11:
		if f.ridgeOutlet() == 1 {
			return j.Reverse[n]
		}
	case 12:
		if n == 0 {
			s.Correct = f.ridgeOutlet()
			s.Line += " " + r.Wet[s.Correct]
		} else if f.ridgeOutlet() == 1 {
			return j.Reverse[n-1]
		}
	}
	return s
}

func (f *fieldSession) ridgeSpan(id string) (string, string) {
	d := &f.secondToll.wood.Ridge
	if !f.done("wood_span") {
		return "", d.Closed
	}
	to := westSpan
	if id == westSpan {
		to = eastSpan
	}
	return to, fmt.Sprintf(d.Ride, f.place(to).Name)
}
