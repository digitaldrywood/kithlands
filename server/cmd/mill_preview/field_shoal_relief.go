package main

import (
	"fmt"
	"math"
	"slices"
)

const (
	reefDressed = "reef:dressed"
	reefSignal  = "reef:signal"
)

type reefRelief struct {
	Gap                                                                                    float64
	Approach, Withdraw, Opening                                                            string
	Seconds                                                                                int
	Speed                                                                                  float64
	Offer, Aid, Learn, Short, Cast, Stay, Saved, Signal, Ring, Clear, Away, Window, Passed string
}

func (r reefRelief) check() error {
	if r.Seconds < 1 || r.Speed <= 0 || r.Gap <= 0 || slices.Contains([]string{r.Approach, r.Withdraw, r.Opening, r.Offer, r.Aid, r.Learn, r.Short, r.Cast, r.Stay, r.Saved, r.Signal, r.Ring, r.Clear, r.Away, r.Window, r.Passed}, "") {
		return fmt.Errorf("invalid deckhand relief")
	}
	return nil
}

func (f *fieldSession) reefCue(pilot *foeState, aim *focusReadout) string {
	if pilot.Chasing || !aim.Clear || aim.Distance > scoutRange || f.Marks["tidal:shoal_reef"] != 1 {
		return ""
	}
	guard := f.foe("shoal_crab")
	if guard == nil || guard.Chasing {
		return ""
	}
	d := &f.secondToll.shoals
	r := &d.Relief
	if f.reefTime() == 0 && !guard.Reverse {
		return r.Approach
	}
	if aim.ApproachRisk || len(aim.AssistIDs) > 0 || guard.dist(f.place(d.Jobs[8].Steps[1].Site).point) < r.Gap {
		return r.Withdraw
	}
	return r.Opening
}

func reefStop(i, n int) bool { return i == 7 && n == 4 || i == 8 && n == 0 }

func (f *fieldSession) reefTime() int {
	return max(0, int(math.Ceil(float64(f.Marks[reefSignal])/1000-f.Elapsed)))
}

func (f *fieldSession) reefPatient(id string) bool {
	d := &f.secondToll.shoals
	if d.bolts == nil || id != d.bolts.wrap.Output || f.Marks[reefDressed] != 0 {
		return false
	}
	for _, i := range []int{7, 8} {
		q := d.Jobs[i].Quest
		if !f.done(q.After) || f.done(q.ID) || f.Marks["accepted:"+q.ID] == 0 {
			continue
		}
		if n := f.progress(q); reefStop(i, n) && f.near(f.place(d.Jobs[i].Steps[n].Site)) {
			return true
		}
	}
	return false
}

func (f *fieldSession) reefOptions(i int, c *councilCard, add func(string, string)) {
	d := &f.secondToll.shoals
	r := d.Relief
	c.Question = c.Clue
	if i == 8 && f.foe("shoal_crab") == nil {
		c.Clue = r.Clear
		return
	}
	if f.Marks[reefDressed] > 0 {
		if i == 8 {
			c.Clue = fmt.Sprintf(r.Signal, r.Seconds)
			add("bell", r.Ring)
		} else {
			c.Clue = r.Saved
		}
		return
	}
	w := d.bolts.wrap
	id := w.Output
	c.Clue = r.Offer
	switch {
	case f.secondarySkill(w.Profession) < f.bandageRequirement(id):
		c.Clue += " " + r.Learn
	case f.count(id) == 0:
		c.Clue += " " + r.Short
	case f.bandageHint(id) != "":
		c.Clue += " " + f.bandageHint(id)
	default:
		add("bandage", fmt.Sprintf(r.Aid, f.material(id).Name, f.count(id), f.rules.Supplies[id].Seconds))
	}
}

func (f *fieldSession) reefReply(i int, site, verb string) {
	if !f.near(f.place(site)) || f.inBattle() || f.supply.Cast != "" {
		return
	}
	d := &f.secondToll.shoals
	r := d.Relief
	id := d.bolts.wrap.Output
	if i == 8 && f.foe("shoal_crab") == nil {
		return
	}
	switch verb {
	case "bandage":
		if f.reefPatient(id) && f.count(id) > 0 && f.bandageHint(id) == "" {
			f.startDressing(id, f.Lineup[f.Leader], r.Cast, r.Stay)
		}
	case "bell":
		if i == 8 && f.Marks[reefDressed] > 0 && f.Marks[reefSignal] == 0 {
			f.Marks[reefSignal] = int(f.Elapsed*1000) + r.Seconds*1000
			f.questItem(d.Jobs[8].Quest.Event, 1)
			f.Progress.Message = fmt.Sprintf(r.Window, r.Seconds)
		}
	}
}

func (f *fieldSession) finishReefDressing(id string) {
	d := &f.secondToll.shoals
	if f.inBattle() || f.bandageHint(id) != "" || !f.take(id, 1) {
		return
	}
	f.questItem(reefDressed, 1)
	f.Progress.Message = d.Relief.Saved
	f.practiceSecondary(d.bolts.wrap)
}
