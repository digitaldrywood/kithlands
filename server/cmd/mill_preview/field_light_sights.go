package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	lightWedge   = "tidal:wedge"
	wedgeSpent   = "tidal:wedge-spent"
	lightPending = "tidal:sights"
	lightGuards  = "tidal:sentries"
	westMastiff  = "shoal_mastiff"
	eastSlinger  = "shoal_slinger"
)

func lightGuardBit(id string) int {
	switch id {
	case westMastiff:
		return 1
	case eastSlinger:
		return 2
	}
	return 0
}

type sightWedge struct {
	Offer, Cost        string
	Fit, Order, Caught [2]string
}

func (f *fieldSession) catchSightWedge(e *foeState, opener *storyStrike) bool {
	side := lightGuardBit(e.ID)
	if side == 0 || f.Marks[lightPending] != 3 || f.Marks[lightWedge] != side || f.Marks[lightGuards] != 3 || f.Marks[wedgeSpent] != 0 || f.Marks[flashStage] != 0 {
		return false
	}
	f.questItem(wedgeSpent, 1)
	e.Stun = opener.Windup + opener.Recovery
	e.Status = "Stunned"
	f.Progress.Message = f.secondToll.shoals.Lightship.Sights.wedge.Caught[side-1]
	f.events = append(f.events, fieldEvent{Kind: "technique", Actor: e.ID, Target: e.ID, Label: f.Progress.Message, StoppedCast: opener.Name})
	return true
}

type lightSights struct {
	wedge  sightWedge
	Shield struct {
		Block                 int
		Brace, Broken, Reload string
		hail                  string
	}
	Flash                        lanternFlash
	Pegs                         [4]string
	Watch, Glare                 [2]string
	First                        string
	Lens, Miss, Readings, Adjust [2]string
	Remaining                    [3]string
	Pin, Retry, Clear, Finish    string
}

type sightView struct {
	Lens    int      `json:"lens"`
	Checked int      `json:"checked"`
	Points  [4]point `json:"points"`
}

func (d *lightSights) check(f *fieldSession) error {
	if slices.Contains(slices.Concat(d.Watch[:], d.Glare[:], d.Lens[:], d.Miss[:], d.Readings[:], d.Adjust[:], d.Remaining[:], []string{d.First, d.Pin, d.Retry, d.Clear, d.Finish}), "") {
		return fmt.Errorf("missing drydock sight instructions")
	}
	for i, id := range d.Pegs {
		site := f.place(id)
		if site.Kind != "toll" || !strings.HasPrefix(id, shoalPrefix) || f.shoalIsland(site.point) != 4 || slices.Contains(d.Pegs[:i], id) {
			return fmt.Errorf("bad drydock sight %q", id)
		}
		if i%2 == 1 {
			inner := f.place(d.Pegs[i-1])
			if inner.dist(site.point) < 5 || !f.mesh.clear(site.point, inner.point) {
				return fmt.Errorf("obstructed sights at %s", id)
			}
		}
	}
	if s := d.Shield; s.Block < 1 || s.Block >= 100 || strings.Count(s.Brace, "%") != 3 || !strings.Contains(s.Brace, "%d%%") || s.Broken == "" || s.Reload == "" {
		return fmt.Errorf("invalid glass shield")
	}
	if len(f.rules.Levels) >= 19 {
		w := d.wedge
		if slices.Contains(slices.Concat(w.Fit[:], w.Order[:], w.Caught[:], []string{w.Offer, w.Cost}), "") {
			return fmt.Errorf("missing copper wedge directions")
		}
		if err := d.Flash.check(f); err != nil {
			return err
		}
		found := 0
		for _, p := range f.world.Patrols {
			bit := lightGuardBit(p.ID)
			if bit == 0 {
				continue
			}
			side := (bit - 1) * 2
			inner, outer := f.place(d.Pegs[side]).point, f.place(d.Pegs[side+1]).point
			if p.Level != 19 || p.Opener == nil || p.FollowUp == nil || !f.mesh.clear(p.point, inner) || !f.mesh.clear(p.point, outer) || p.dist(inner) > f.rules.Foes[p.Kind].Aggro || p.ID == westMastiff && !p.Opener.FollowOnBlock || p.ID == eastSlinger && p.Opener.VolleyBeyond != 2 {
				return fmt.Errorf("bad glass guard %s", p.ID)
			}
			if p.ID == eastSlinger {
				d.Shield.hail = p.FollowUp.Name
			}
			found |= bit
		}
		if found != 3 {
			return fmt.Errorf("missing glass guards")
		}
	}
	return nil
}

func (f *fieldSession) eastWatch(e *foeState) bool {
	return e.ID == eastSlinger && f.Marks[lightPending] == 3 && f.Marks[lightGuards]&2 != 0 && f.Marks[flashStage] == 0
}

func (f *fieldSession) glassShield(e *foeState) bool {
	return f.eastWatch(e) && !e.BraceSpent && liveBlast(e) && e.Cast == f.secondToll.shoals.Lightship.Sights.Shield.hail
}

func (f *fieldSession) breakGlassShield(e *foeState, p patrol) bool {
	if !f.glassShield(e) || p.Opener == nil || f.impactCount(e.point, p.Opener.VolleyBeyond) == 0 {
		return false
	}
	f.stopCast(e)
	e.Stun = p.Opener.Recovery
	e.Status = "Stunned"
	f.Progress.Message = f.secondToll.shoals.Lightship.Sights.Shield.Broken
	f.catchCraneLine(e)
	return true
}

func (f *fieldSession) sightView() *sightView {
	pending := f.Marks[lightPending]
	if pending <= 0 || pending > 3 || f.Marks[flashStage] > 0 || f.shoalIsland(f.anchor()) != 4 {
		return nil
	}
	v := &sightView{Lens: 1 + f.shoalIndex(lightLens), Checked: 3 &^ pending}
	for i, id := range f.secondToll.shoals.Lightship.Sights.Pegs {
		v.Points[i] = f.place(id).point
	}
	return v
}

func (f *fieldSession) sightStep() riverStep {
	d := &f.secondToll.shoals.Lightship.Sights
	if stage := f.Marks[flashStage]; stage > 0 {
		return f.flashStep(stage)
	}
	pending := f.Marks[lightPending] & 3
	side := 0
	if pending == 2 {
		side = 1
	}
	lens := f.shoalIndex(lightLens)
	task := d.Remaining[pending-1]
	guards := f.Marks[lightGuards]
	if guards == 3 {
		task = d.First
		if plan := f.cranePlan(); plan != "" {
			task = plan
			if f.craneHands() == 2 {
				side = 1
			}
		}
		if jam := f.Marks[lightWedge]; (jam == 1 || jam == 2) && f.Marks[wedgeSpent] == 0 {
			side = jam - 1
			task = d.wedge.Order[side]
		}
	} else if guards == pending {
		task = d.Glare[side]
	} else if pending == 3 && guards == 1 {
		side = 1
	}
	return riverStep{Site: d.Pegs[2*side+1-lens], Task: task + " " + d.Lens[lens]}
}

func (f *fieldSession) sightCard(site string, c *councilCard, add func(string, string)) bool {
	pending := f.Marks[lightPending]
	if pending <= 0 || pending > 3 {
		return false
	}
	if f.Marks[flashStage] > 0 || site == f.secondToll.shoals.Lightship.Sights.Flash.Site {
		return f.flashCard(site, c, add)
	}
	h := &f.secondToll.shoals
	d := &h.Lightship.Sights
	i := slices.Index(d.Pegs[:], site)
	if i < 0 {
		return false
	}
	q := h.Jobs[15].Quest
	if f.done(q.ID) || f.progress(q) != 3 {
		return false
	}
	side, lens := i/2, f.shoalIndex(lightLens)
	c.Quest, c.Question = q.Name, d.Remaining[pending-1]
	switch {
	case f.Marks[lightGuards]&(1<<side) != 0:
		c.Clue = d.Watch[side]
		if pending != 3 {
			c.Clue = d.Glare[side]
		}
	case pending&(1<<side) == 0:
		c.Clue = d.Clear
	case i%2 == lens:
		c.Clue = d.Miss[lens]
	default:
		c.Clue = d.Readings[side]
		if f.Marks["retry:"+site] != 0 {
			c.Question = d.Retry
		}
		for k, label := range d.Adjust {
			add(fmt.Sprintf("sight:%d:%d", pending, k), label)
		}
		return true
	}
	add("leave", h.Leave)
	return true
}

func (f *fieldSession) sightReply(site, verb string) {
	d := &f.secondToll.shoals.Lightship.Sights
	i := slices.Index(d.Pegs[:], site)
	pending := f.Marks[lightPending]
	if f.Marks[flashStage] > 0 || i < 0 || pending > 3 || pending <= 0 || i%2 == f.shoalIndex(lightLens) {
		return
	}
	side := i / 2
	if pending&(1<<side) == 0 || f.Marks[lightGuards]&(1<<side) != 0 {
		return
	}
	f.dirty = true
	if verb != fmt.Sprintf("sight:%d:%d", pending, 1-side) {
		f.Marks["retry:"+site] = 1
		f.Progress.Message = d.Retry
		return
	}
	delete(f.Marks, "retry:"+site)
	pending &^= 1 << side
	if pending == 0 {
		delete(f.Marks, lightPending)
		f.Progress.Message = d.Finish
		return
	}
	other := []string{eastSlinger, westMastiff}[side]
	if f.Marks[lightGuards]&pending != 0 {
		if j, e := f.liveFoe(other); e != nil {
			e.Stun = max(e.Stun, f.world.Patrols[j].Opener.Windup)
		}
	}
	f.Marks[lightPending] = pending
	f.Progress.Message = f.sightStep().Task
}
