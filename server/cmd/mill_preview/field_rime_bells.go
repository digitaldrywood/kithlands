package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	ridgeHunt  = "rime_watch"
	ridgeLamp  = "ridge:lit"
	ridgeGuard = "load_bell_"
)

type ridgeStation struct {
	Site, Line string
	Foes       []string
}

type ridgeRescue struct {
	Stations                                                                                 []ridgeStation
	Hint, Lead, Next, First, Last, Dray, Question, Risk, Single, Pair, Clear, Again, Retreat string
	Delay                                                                                    float64
}

func (f *fieldSession) ridgeHuntDef() wildHunt {
	for _, r := range f.wild.Regions {
		if r.Hunt.Host == ridgeHunt {
			return r.Hunt
		}
	}
	return wildHunt{}
}

func (f *fieldSession) checkRidgeBells() error {
	d := &f.secondToll.cargo.Ridge
	h := f.ridgeHuntDef()
	if len(d.Stations) != 2 || len(h.Targets) != 2 || d.Delay <= 0 || strings.Count(d.Lead, "%s") != 1 || strings.Count(d.Single, "%s") != 1 || slices.Contains([]string{d.Hint, d.First, d.Last, d.Dray, d.Question, d.Risk, d.Pair, d.Clear, d.Again, d.Retreat, d.Next}, "") {
		return fmt.Errorf("invalid ridge bell instructions")
	}
	seen := map[string]bool{}
	for _, s := range d.Stations {
		site := f.place(s.Site)
		if !strings.HasPrefix(s.Site, cargoPrefix) || seen[s.Site] || site.Kind != "toll" || len(s.Foes) != 2 || s.Line == "" {
			return fmt.Errorf("invalid ridge lamp %s", s.Site)
		}
		seen[s.Site] = true
		for i, id := range s.Foes {
			if seen[id] || !strings.HasPrefix(id, ridgeGuard) || len(h.Targets[i].Grounds) != 2 {
				return fmt.Errorf("invalid ridge guard %s", id)
			}
			for _, p := range f.world.Patrols {
				if p.ID == id && p.Level == 8 && p.Kind == h.Targets[i].Kind && site.dist(p.point) < 5 && f.mesh.clear(site.point, p.point) {
					seen[id] = true
					break
				}
			}
			if !seen[id] {
				return fmt.Errorf("missing ridge guard %s", id)
			}
		}
	}
	return nil
}

func (f *fieldSession) ridgeAvailable() bool {
	return f.done("load_wick") && f.Marks[ridgeHunt] > 0 && !f.done(ridgeHunt) && f.Marks[ridgeLamp] != 3
}

func (f *fieldSession) ridgeCleared(h wildHunt, i int) bool {
	for _, t := range h.Targets {
		if f.Marks["sweep:"+t.Grounds[i]] == 0 {
			return false
		}
	}
	return true
}

func (f *fieldSession) ridgeJournal(row *journalEntry, h wildHunt) {
	d := &f.secondToll.cargo.Ridge
	if f.Marks[ridgeLamp] == 3 {
		row.Description = d.Last
		return
	}
	if !f.done("load_wick") || row.Done {
		return
	}
	row.Description += " " + d.Hint
	if row.Offer || row.Ready || f.Marks[cargoDefense] != 0 {
		return
	}
	for i, s := range d.Stations {
		if f.Marks[ridgeLamp]&(1<<i) == 0 && f.ridgeCleared(h, i) {
			site := f.place(s.Site)
			if f.Marks[ridgeLamp] == 0 {
				row.Description = fmt.Sprintf(d.Lead, site.Name) + ". " + row.Description
				return
			}
			row.Objective = fmt.Sprintf(d.Lead, site.Name)
			row.Action, row.Label = "use:"+s.Site, site.Name
			return
		}
	}
	if f.Marks[ridgeLamp] != 0 {
		row.Description = d.Next + " " + row.Description
		i := 0
		if f.Marks[ridgeLamp] == 1 {
			i = 1
		}
		for _, t := range h.Targets {
			id := t.Grounds[i]
			if f.Marks["sweep:"+id] == 0 {
				site := f.place(id + "_ground")
				row.Action, row.Label, row.Objective = "use:"+site.ID, site.Name, t.Creature+" · "+site.Name
				return
			}
		}
	}
}

func (f *fieldSession) ridgeWave(i int) []string {
	h := f.ridgeHuntDef()
	counts := f.huntCounts(h)
	var wave []string
	for j, t := range h.Targets {
		if f.Marks[ridgeLamp] == 0 && (j == 1 || f.Marks["sweep:"+t.Grounds[i]] > 1) {
			break
		}
		if f.needsPatrol(h, t, t.Grounds[i], counts[j]) {
			wave = append(wave, f.secondToll.cargo.Ridge.Stations[i].Foes[j])
		}
	}
	return wave
}

func (f *fieldSession) ridgeCard(i int, c *councilCard, add func(string, string)) *councilCard {
	if !f.ridgeAvailable() || f.Marks[cargoDefense] != 0 || f.Marks[ridgeLamp]&(1<<i) != 0 {
		return nil
	}
	h := f.ridgeHuntDef()
	if !f.ridgeCleared(h, i) {
		return nil
	}
	d := &f.secondToll.cargo.Ridge
	c.Quest, c.Question, c.Clue = h.Title, d.Stations[i].Line, d.Question
	wave := f.ridgeWave(i)
	if len(wave) == 0 {
		add("clear", d.Clear)
		return c
	}
	c.Clue = d.Risk
	for _, p := range f.world.Patrols {
		if p.ID == wave[0] {
			add("shade", fmt.Sprintf(d.Single, p.Name))
			break
		}
	}
	if len(wave) == 2 {
		add("both", d.Pair)
	}
	return c
}

func (f *fieldSession) ridgeReply(i int, verb string) {
	d := &f.secondToll.cargo
	wave := f.ridgeWave(i)
	f.detourHost = ""
	if len(wave) == 0 {
		f.lightRidge(i)
		return
	}
	if verb == "shade" {
		wave = wave[:1]
	}
	f.Marks[cargoDefense] = len(d.Jobs) + 1 + i
	for _, id := range wave {
		f.revivePatrol(id)
		if e := f.foe(id); e != nil {
			e.Chasing, e.Timer = true, 0
		}
	}
	f.Progress.Message = d.Ridge.Risk
	f.dirty = true
}

func (f *fieldSession) lightRidge(i int) {
	d := &f.secondToll.cargo.Ridge
	f.Marks[ridgeLamp] |= 1 << i
	f.Progress.Message = d.First
	if f.Marks[ridgeLamp] == 3 {
		f.Progress.Message = d.Last
	}
	f.dirty = true
}

func (f *fieldSession) ridgeSource(h wildHunt, id string) string {
	if h.Host == ridgeHunt && strings.HasPrefix(id, ridgeGuard) {
		d := &f.secondToll.cargo
		i := f.Marks[cargoDefense] - len(d.Jobs) - 1
		if i >= 0 && i < len(d.Ridge.Stations) {
			if j := slices.Index(d.Ridge.Stations[i].Foes, id); j >= 0 {
				return h.Targets[j].Grounds[i]
			}
		}
	}
	return id
}

func (f *fieldSession) ridgeSafe() {
	d := &f.secondToll.cargo
	i := f.Marks[cargoDefense] - len(d.Jobs) - 1
	f.endCargo("")
	if len(f.ridgeWave(i)) == 0 {
		f.lightRidge(i)
	} else {
		f.Progress.Message = d.Ridge.Again
	}
}

func (f *fieldSession) ridgeDray(j *cargoJob) (float64, string) {
	d := &f.secondToll.cargo.Ridge
	if j.Quest.ID == "load_dose" && f.Marks[ridgeLamp] == 3 {
		return d.Delay, d.Dray
	}
	return 0, ""
}
