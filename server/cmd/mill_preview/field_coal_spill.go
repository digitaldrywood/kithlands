package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	coalHeader = "coal:header"
	coalLevel  = "coal:level"
	coalTool   = "coal:tool"
	coalWater  = "coal:water"
	coalStall  = coalPrefix + "leat_stall"
	coalScales = coalPrefix + "leat_scale"
	coalForge  = coalPrefix + "leat_pick"
	coalAssay  = "coal:assay"
)

type coolingTank struct {
	Mana                               int
	Task, Line, Warning, Spent, Broken string
	Choices, Ready                     []string
}

func (h coolingTank) valid() bool {
	if h.Mana <= 0 || h.Mana > fieldMaxMana || h.Task == "" || h.Broken == "" || len(h.Choices) != 2 || len(h.Ready) != 2 {
		return false
	}
	for _, line := range []string{h.Line, h.Warning, h.Spent} {
		if strings.Count(line, "%d") != 1 {
			return false
		}
	}
	for i, choice := range h.Choices {
		if choice == "" || h.Ready[i] == "" {
			return false
		}
	}
	return true
}

func (f *fieldSession) coolingLine(id string) bool {
	return id == leatMatron && f.Marks[coalHeader] == 1 || id == yardClinker && f.Marks[coalHeader] == 2
}

func (f *fieldSession) dischargeTank(clear bool) {
	h := &f.secondToll.coal.Spill.HeaderTank
	f.Marks[coalHeader] = 3
	f.dirty = true
	if !clear {
		f.Progress.Message = h.Broken
		return
	}
	for i := range f.Progress.Size {
		if f.Progress.HP[i] > 0 {
			f.Mana[i] = min(fieldMaxMana, f.Mana[i]+float64(h.Mana))
		}
	}
	f.Progress.Message = fmt.Sprintf(h.Spent, h.Mana)
}

type coalSpill struct {
	HeaderTank coolingTank
	Rescue     leatRescue
	Runner     kitchenRunner
	Assay      struct {
		forgeStock
		Trade, Learn, Retry, Sold, Weigh string
		Orders, Pans                     []string
	}

	Skill, Short, Stash, Next                   string
	Jobs                                        []coalJob
	Wind, Posted                                []string
	Target, Raise, Bleed, Maximum               int
	Meter, High, Low, Offer, Leave, Empty, Poor string
	Wares                                       []struct {
		Item  string
		Price int
	}
}

func (f *fieldSession) initCoalSpill(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_coal_spill.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.coal
	r := &d.Spill
	if err = json.Unmarshal(b, r); err != nil {
		return err
	}
	if !r.HeaderTank.valid() || r.Next == "" || r.Skill == "" || r.Short == "" || r.Stash == "" || len(r.Jobs) != 5 || len(r.Wind) != 2 || len(r.Posted) != 2 || len(r.Wares) != 2 || r.Target < 1 || r.Bleed < 1 || r.Raise < 1 || r.Target+r.Bleed != r.Maximum || r.Maximum%r.Raise != 0 || r.Meter == "" || r.High == "" || r.Low == "" || r.Offer == "" || r.Leave == "" || r.Empty == "" || r.Poor == "" {
		return fmt.Errorf("invalid beam engine")
	}
	for i, id := range []string{"coal_short", "coal_prime", "coal_lining", "coal_backburn", "coal_water"} {
		j := r.Jobs[i]
		q := &j.Quest
		if q.ID != id || q.Level != 15 || q.Name == "" || q.Description == "" || q.ReadyLine == "" || q.ReturnNote == "" || q.Benefit == "" || q.XP <= 0 || q.Gold < 1 || len(j.Steps) != 2 || ((i == 0 || i == 2) != (j.Alternate.Site != "")) || (i == 3 && len(j.Reverse) != 2) || (i == 4 && j.Steps[1].Site != coalStall) {
			return fmt.Errorf("invalid pump order %s", id)
		}
		q.After = d.Jobs[len(d.Jobs)-1].Quest.ID
		q.Event, q.Goal, q.To, q.Objective = "coal:"+q.ID, 2, j.Steps[0].Site, j.Steps[0].Task
		d.Jobs = append(d.Jobs, j)
	}
	r.Jobs = nil
	return f.mergeCoalBand("coal_spill", b)
}

func (f *fieldSession) adjustPump(bleed bool) bool {
	r := &f.secondToll.coal.Spill
	current := f.Marks[coalLevel]
	next := current + r.Raise
	if bleed {
		next = current - r.Bleed
	}
	switch {
	case next < 0:
		next = current
		f.Progress.Message = r.Low
	case next > r.Maximum:
		next = 0
		f.Progress.Message = r.High
	default:
		f.Progress.Message = fmt.Sprintf(r.Meter, next, r.Maximum, r.Target)
	}
	f.Marks[coalLevel] = next
	f.dirty = true
	if next == r.Target {
		return true
	}
	f.detourHost = coalPrefix + "leat_feed"
	return false
}

func (f *fieldSession) spillStep(j coalJob, n int) riverStep {
	r := &f.secondToll.coal.Spill
	s := j.Steps[n]
	switch j.Quest.ID {
	case "coal_short":
		if n == 0 && f.Marks[coalFirst] == 2 {
			return j.Alternate
		}
	case "coal_prime":
		if n == 0 {
			s.Task = fmt.Sprintf(r.Meter, f.Marks[coalLevel], r.Maximum, r.Target) + " · " + s.Task
		} else if len(f.rules.Levels) >= 20 {
			h := r.HeaderTank
			s.Task, s.Line, s.Choices = h.Task, fmt.Sprintf(h.Line, h.Mana), h.Choices
		}
	case "coal_lining":
		if n == 1 && f.Marks[coalTool] == 2 {
			return j.Alternate
		}
	case "coal_backburn":
		wind := int(f.Seed & 1)
		if wind != 0 {
			s = j.Reverse[n]
		}
		if n == 1 && f.rescuingLeni() {
			return f.leatStop()
		}
		if n == 0 && len(f.rules.Levels) >= 16 {
			s.Line += " " + r.Rescue.Cover
		}
		if n == 0 {
			s.Line = r.Wind[wind] + " " + s.Line
		}
	case "coal_water":
		if n == 0 && len(f.rules.Levels) >= 20 {
			s.Choices = f.secondToll.coal.Sounding.Awning.Water[:]
		}
		if k := f.Marks[coalWater]; n == 1 && k >= 1 && k <= 2 {
			s.Line = r.Posted[k-1]
		}
		if n == 0 || f.Marks[coalWater] == 2 {
			note, _ := f.shiftTraining()
			s.Line += " " + note
		}
	}
	return s
}

func (f *fieldSession) shiftTraining() (string, bool) {
	r := &f.secondToll.coal.Spill
	need := f.bandageRequirement(r.Wares[1].Item)
	skill := f.secondarySkill("First Aid")
	if skill < need {
		return fmt.Sprintf(r.Short, skill, need), false
	}
	return fmt.Sprintf(r.Skill, skill, need), true
}

func (f *fieldSession) shiftCard(c *councilCard, add func(string, string)) *councilCard {
	r := &f.secondToll.coal.Spill
	c.Clue = r.Empty
	if k := f.Marks[coalWater]; f.done("coal_water") && k >= 1 && k <= 2 {
		w := r.Wares[k-1]
		c.Clue = r.Posted[k-1]
		label := fmt.Sprintf(r.Offer, f.material(w.Item).Name, w.Price)
		if k == 2 {
			note, usable := f.shiftTraining()
			c.Clue += " " + note
			if !usable {
				label = fmt.Sprintf(r.Stash, w.Price)
			}
		}
		if f.Gold >= w.Price {
			add("buy", label)
		} else {
			c.Clue += " " + r.Poor
		}
		if d := f.secondSluice(); d != nil && f.done(sluiceQuest) {
			c.Clue = d.Kitchen
			note, _ := f.shiftTraining()
			c.Clue += " " + note
			second := r.Wares[2-k]
			if f.Gold >= second.Price {
				add(f.secondOrder(), fmt.Sprintf(d.Stock, f.material(second.Item).Name, second.Price))
			}
		}
		f.offerRunner(c, add)
		f.addProvisionOffers(coalStall, c, add)
	}
	add("leave", r.Leave)
	return c
}

func (f *fieldSession) buyShiftSupply(second bool) {
	k := f.Marks[coalWater]
	if k < 1 || k > 2 || !f.done("coal_water") {
		return
	}
	if second {
		if f.secondSluice() == nil || !f.done(sluiceQuest) {
			return
		}
		k = 3 - k
	}
	w := f.secondToll.coal.Spill.Wares[k-1]
	if f.Gold >= w.Price {
		f.Gold -= w.Price
		f.give(w.Item, 1)
		f.Progress.Message = f.material(w.Item).Name
	}
}

func (f *fieldSession) checkCoalAssay() error {
	d := f.secondToll.coal.Spill.Assay
	forge := f.place(coalForge)
	if f.place(coalScales).Kind != "toll" || forge.BenchAfter != "coal_water" || forge.BenchKind != "forge" || !f.knownTrade(d.Trade) || d.Learn == "" || d.Retry == "" || d.Sold == "" || d.Weigh == "" || len(d.Orders) != 2 || len(d.Pans) != 2 || d.Orders[0] == d.Orders[1] || d.Pans[0] == d.Pans[1] {
		return fmt.Errorf("invalid Weigh House assay")
	}
	return f.checkForgeStock(d.forgeStock)
}

func (f *fieldSession) coalAssayCard(c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.coal.Spill.Assay
	clue := f.forgeChoices(d.forgeStock, d.Trade, "shoulders")
	state := f.Marks[coalAssay]
	switch {
	case state == 3:
		c.Clue = d.Sold
	case clue == "" || f.Marks[coalWater] < 1 || f.Marks[coalWater] > len(d.Orders):
		c.Clue = d.Learn
	case state == 2:
		c.Question, c.Clue = d.Ask, clue
		if f.Gold < d.Price {
			c.Clue += " " + f.secondToll.coal.Spill.Poor
		} else {
			add("assay:buy:"+f.Lineup[f.Leader], fmt.Sprintf(d.Buy, f.material(d.Item).Name, d.Price))
		}
	default:
		c.Question, c.Clue = d.Weigh, d.Orders[f.Marks[coalWater]-1]
		if state == 1 {
			c.Question = d.Retry
		}
		for i, label := range d.Pans {
			add(fmt.Sprintf("assay:%d", i), label)
		}
	}
	add("leave", f.secondToll.coal.Leave)
	return c
}

func (f *fieldSession) coalAssayReply(verb string) {
	d := &f.secondToll.coal.Spill.Assay
	if !f.done("coal_water") || !f.near(f.place(coalScales)) || f.forgeChoices(d.forgeStock, d.Trade, "shoulders") == "" {
		return
	}
	switch f.Marks[coalAssay] {
	case 0, 1:
		if verb != "assay:0" && verb != "assay:1" {
			return
		}
		f.Marks[coalAssay] = 1
		if verb == fmt.Sprintf("assay:%d", f.Marks[coalWater]-1) {
			f.Marks[coalAssay] = 2
		}
		f.dirty = true
		f.detourHost = coalScales
	case 2:
		if verb != "assay:buy:"+f.Lineup[f.Leader] || f.Gold < d.Price {
			return
		}
		f.Gold -= d.Price
		f.questItem(coalAssay, 1)
		f.give(d.Item, 1)
		f.Progress.Message = fmt.Sprintf(d.Receipt, f.material(d.Item).Name, d.Price)
		f.chestReceipt(f.place(coalScales), f.Progress.Message)
	}
}
