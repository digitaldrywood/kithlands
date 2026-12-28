package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type preparationCard struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Icon        string `json:"icon"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Caption     string `json:"caption"`
	Command     string `json:"command"`
	Enabled     bool   `json:"enabled"`
}

// Reserve exactly one charge in the company, outside the saleable inventory.
// Unpacking returns it without crediting a new find toward any quest.
func (f *fieldSession) prepareGathering(id string) {
	name, op, _ := strings.Cut(id, ":")
	ready := op == "pack"
	s := f.economy.Specialties[name]
	if (!ready && op != "unpack") || s.Preparation == "" || s.ExtraYield != 0 || f.Prepared[name] == ready {
		return
	}
	m := f.material(s.Preparation)
	if ready {
		if !f.hasProfession(name) {
			f.Progress.Message = "Learn " + name + " in Crafting › Trades first."
			return
		}
		if !f.take(m.ID, 1) {
			f.Progress.Message = "Make " + m.Name + " first."
			return
		}
		if f.Prepared == nil {
			f.Prepared = map[string]bool{}
		}
		f.Prepared[name] = true
		f.Progress.Message = m.Name + " ready for the next " + name + " harvest."
	} else {
		delete(f.Prepared, name)
		f.setCount(m.ID, f.count(m.ID)+1)
		f.Progress.Message = m.Name + " returned to your bags."
	}
}

func (f *fieldSession) finishesSamples(name, source string, goal int) bool {
	return len(f.Samples[name])+1 >= goal && !slices.Contains(f.Samples[name], source) && slices.Contains(f.economy.Specialties[name].Sources, source)
}

func (f *fieldSession) specimenYield(complete bool) int {
	count := 1 + f.kitBonus("specimen")
	if complete {
		return count * 2
	}
	return count
}

// Evaluate before discover records the specimen and clears a complete set.
func (f *fieldSession) findSpecimen(name, source string) {
	s := f.economy.Specialties[name]
	count := f.specimenYield(f.finishesSamples(name, source, f.discoveryGoal(name)))
	f.give(s.Find, count)
	f.Progress.Message += fmt.Sprintf(" • +%d %s", count, f.material(s.Find).Name)
}

func (f *fieldSession) preparationFrame(v *fieldFrame) {
	for _, name := range f.economy.Professions {
		s := f.economy.Specialties[name]
		if s.Preparation == "" {
			continue
		}
		m, r := f.material(s.Preparation), f.material(s.Find)
		n := f.count(m.ID)
		c := preparationCard{ID: name, Name: m.Name, Icon: m.Icon, Status: fmt.Sprintf("%s   ·   %d in bag", name, n), Description: m.Description + "\n" + r.Description}
		c.Description += fmt.Sprintf("\n\n%d / %d samples · Complete a set with this supply for double %s.", len(f.Samples[name]), f.discoveryGoal(name), strings.ToLower(r.Name))
		if s.ExtraYield == 0 {
			c.Caption = "Prepare one"
			c.Command = "prepare:" + name + ":pack"
			c.Enabled = f.hasProfession(name) && n > 0 && !v.Combat
			if f.Prepared[name] {
				c.Status = name + "   ·   Prepared"
				c.Caption = "Return to bag"
				c.Command = "prepare:" + name + ":unpack"
				c.Enabled = !v.Combat
			}
		}
		v.Fieldwork = append(v.Fieldwork, c)
	}
}

func (f *fieldSession) treatment(c *cropView, site fieldSite, combat bool) {
	if c.Watered || c.Ripe {
		return
	}
	s := f.economy.Specialties["Farming"]
	bonus := fmt.Sprintf("%d extra crops, %s", s.ExtraYield, strings.ToLower(f.material(s.Find).Name))
	if f.seed(c.ID).Stock != "" {
		bonus += " and one seed"
	}
	if c.Fed {
		c.Treatment = "Composted · " + bonus
		return
	}
	n := f.count(s.Preparation)
	c.Treatment = fmt.Sprintf("Use %s instead for %s.\n%d in bag · See Fieldwork.", strings.ToLower(f.material(s.Preparation).Name), bonus, n)
	near := f.nearBed(site)
	c.CanFeed = !combat && n > 0 && near
	if !near {
		c.Treatment += " Stand by this plot."
	}
}

func (f *fieldSession) nearBed(site fieldSite) bool {
	return site.Kind == "plant" && f.anchor().dist(site.point) <= bedReach && f.mesh.clear(f.anchor(), site.point)
}

func (f *fieldSession) feedBed(id string) {
	b, ok := f.Beds[id]
	site := f.place(id)
	s := f.economy.Specialties["Farming"]
	if !ok || b.Watered || b.Fed || b.Due <= f.Elapsed || !f.nearBed(site) || !f.take(s.Preparation, 1) {
		f.Progress.Message = "Bring compost to an untreated growing plot."
		return
	}
	b.Fed = true
	b.Order = f.cropOrder(b.ID)
	f.Beds[id] = b
	f.Progress.Message = f.seed(b.ID).Name + " enriched • Harvest when ripe."
	f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(f.Leader), Target: id, Kind: "gather"})
}
