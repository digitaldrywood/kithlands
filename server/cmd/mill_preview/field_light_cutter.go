package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	loftCollector = "shoal_shears"
	loftRun       = "tidal:loft"
	loftReady     = 1
	loftSafe      = 2
)

type cutterDuel struct {
	Name, Offer, Story, Call, Back, Start, Rest, Reset, Clear, Bolt, Scatter, Pin, Loose, Prize, Won string
	Terms, Bonus, Ending                                                                             [2]string
	Stages                                                                                           [3]int
	Harness                                                                                          float64
	Cover                                                                                            int
	open                                                                                             bool
}

func (d cutterDuel) check(f *fieldSession) error {
	if len(f.rules.Levels) < 20 {
		return nil
	}
	i := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == loftCollector })
	if i < 0 || d.Stages[0] != 100 || d.Stages[0] <= d.Stages[1] || d.Stages[1] <= d.Stages[2] || d.Stages[2] <= 0 || d.Cover <= 0 || slices.Contains([]string{d.Name, d.Offer, d.Story, d.Call, d.Back, d.Start, d.Rest, d.Reset, d.Clear, d.Bolt, d.Scatter, d.Pin, d.Loose, d.Won}, "") || f.material(d.Prize).ID == "" {
		return fmt.Errorf("invalid sail loft duel")
	}
	p := f.world.Patrols[i]
	if p.Level != 20 || p.Opener == nil || p.FollowUp == nil || p.Opener.VolleyBeyond <= 0 || d.Harness <= p.Opener.VolleyBeyond || d.Harness >= p.Opener.Reach || f.place(lightReturn).dist(p.point) > pursuitRange-interactionReach || f.shoalIsland(p.point) != 4 {
		return fmt.Errorf("invalid collector position or attacks")
	}
	for j, id := range d.Bonus {
		if f.material(id).ID == "" || d.Terms[j] == "" || d.Ending[j] == "" {
			return fmt.Errorf("invalid sail loft repayment")
		}
	}
	return nil
}

func (f *fieldSession) clothWearer() int {
	cut := f.Marks[secondCut]
	if cut < 1 || cut > 2 {
		return -1
	}
	d := &f.secondToll.shoals
	q := d.Jobs[ferryCutJobs[cut-1]].Quest
	for _, g := range f.Equipment {
		if !g.Equipped || g.OwnerID == "" || g.Slot != d.Slots[q.ID] || !strings.HasPrefix(g.Name, q.Keepsake.Name+" ") {
			continue
		}
		if f.Marks[sailLining] == cut {
			if g.ID != f.PaidQuests[q.ID].GearID {
				continue
			}
		} else if g.ID == f.PaidQuests[q.ID].GearID || g.Affix != d.Outfit.Cuts[cut-1].Affix {
			continue
		}
		return slices.Index(f.Lineup[:f.Progress.Size], g.OwnerID)
	}
	return -1
}

func (f *fieldSession) loftAvailable() bool {
	return f.activeLevel() >= 20 && f.done("shoal_light") && f.Marks[lightActive] == 0 && f.Marks[loftRun] == 0
}

func (f *fieldSession) loftCard(c *councilCard, add func(string, string)) {
	d := &f.secondToll.shoals.Lightship.Cutter
	if state := f.Marks[loftRun]; state >= loftSafe {
		outcome := d.Won
		if k := state - loftSafe; k > 0 && k <= len(d.Ending) {
			outcome = d.Ending[k-1]
		}
		c.Clue += "\n" + outcome
		return
	}
	if !f.loftAvailable() {
		return
	}
	if !d.open {
		add("loft:ask", d.Offer)
		return
	}
	c.Quest, c.Question, c.Clue = d.Name, d.Story, d.Start
	hp, maximum := f.Progress.HP[f.Leader], f.member(f.Progress, f.Leader).MaxHP
	if hp*3 < maximum*2 {
		c.Clue += "\n" + fmt.Sprintf(d.Rest, f.impactName(f.Leader), hp, maximum)
	}
	if i := f.clothWearer(); i >= 0 {
		c.Clue += "\n" + fmt.Sprintf(d.Terms[f.Marks[secondCut]-1], f.impactName(i))
	}
	c.Replies = nil
	add("loft:back", d.Back)
	add("loft:call", d.Call)
}

func (f *fieldSession) loftReply(site, verb string) {
	d := &f.secondToll.shoals.Lightship.Cutter
	open := d.open
	d.open = false
	if site != lightReturn || !f.loftAvailable() || !f.near(f.place(site)) || f.inBattle() {
		return
	}
	switch verb {
	case "loft:ask", "loft:back":
		d.open = verb == "loft:ask"
		f.detourHost = site
	case "loft:call":
		if !open {
			return
		}
		f.revivePatrol(loftCollector)
		if e := f.foe(loftCollector); e != nil {
			f.Marks[loftRun] = loftReady
			e.Chasing = true
			f.Progress.Message = d.Start
			f.dirty = true
		}
	}
}

func (f *fieldSession) releaseLoft() {
	if f.Marks[loftRun] != loftReady {
		return
	}
	delete(f.Marks, loftRun)
	f.prepareLightship()
	f.Progress.Message = f.secondToll.shoals.Lightship.Cutter.Reset
	f.dirty = true
}

func (f *fieldSession) cutterDrop(p *lootPile) {
	if f.Marks[loftRun] != loftReady {
		return
	}
	d := &f.secondToll.shoals.Lightship.Cutter
	f.Marks[loftRun] = loftSafe
	p.Items = append(p.Items, f.lootMaterial(d.Prize, 1))
	if wearer := f.clothWearer(); wearer >= 0 && f.Progress.HP[wearer] > 0 {
		cut := f.Marks[secondCut]
		f.Marks[loftRun] += cut
		p.Items = append(p.Items, f.lootMaterial(d.Bonus[cut-1], 1))
	}
}

func (f *fieldSession) collectorAim(e *foeState, p patrol) bool {
	d := &f.secondToll.shoals.Lightship.Cutter
	if e.CrewBeat < 0 || e.CrewBeat >= len(d.Stages) || e.HP*100 > d.Stages[e.CrewBeat]*e.MaxHP {
		return false
	}
	s := p.Opener
	target := f.aftershockTarget(e, e.point)
	if !f.insideImpact(target, e.point, s.Reach) {
		return false
	}
	e.CrewBeat++
	e.Hits = 2
	f.markCast(e, s.Name, s.Windup, s.Radius, f.Members[target])
	return true
}

func (f *fieldSession) collectorWarning(e *foeState, i int) {
	p := f.world.Patrols[i]
	if e.Cast != p.Opener.Name && e.Cast != p.FollowUp.Name {
		return
	}
	d := &f.secondToll.shoals.Lightship.Cutter
	e.PriorityWarning = true
	e.CastWarning = d.Clear
	if e.ImpactSlots != 0 {
		names := []string{}
		for j := range f.Progress.Size {
			if e.ImpactSlots&(1<<j) != 0 {
				names = append(names, f.impactName(j))
			}
		}
		cue := d.Bolt
		if e.Cast == p.FollowUp.Name {
			cue = d.Scatter
		}
		e.CastWarning = fmt.Sprintf(cue, strings.Join(names, ", "))
	}
	if e.Cast == p.Opener.Name {
		if f.volleyTarget(e, p.Opener) < 0 {
			e.CastWarning += " " + d.Pin
		} else {
			e.CastWarning += " " + d.Loose
		}
	}
}
