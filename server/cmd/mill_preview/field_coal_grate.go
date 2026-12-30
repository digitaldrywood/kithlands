package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	grateWave   = "choir:grate"
	grateResult = "choir:fitters"
	grateWon    = 1
	grateCrawl  = 2
	grateWedge  = 16
	grateSlab   = 32
	grateSmoke  = 64
)

type grateTool struct {
	Class, Question, Clue, Retry, Start, Second string
	Choices                                     [2]string
	Correct                                     int
}

type grateRescue struct {
	Lessons                                                                         map[string]string
	Seam, Beacon                                                                    grateTool
	Practice, Handoff, Cancel                                                       string
	reading                                                                         string
	retry                                                                           bool
	Item, Offer, Lift, Wedge, Need, Hold, Second, Return, Clear, Relay, Signal, Low string
	Outcome                                                                         []string
}

var grateCrew = [...]string{"choir_east_hound", "choir_east_mite", "choir_west_hound", "choir_west_mite"}

func grateBit(id string) int {
	if i := slices.Index(grateCrew[:], id); i >= 0 {
		return 1 << i
	}
	return bridgeBit(id)
}

func (d *grateRescue) check(f *fieldSession) error {
	if f.material(d.Item).ID == "" || len(d.Outcome) != 2 || slices.Contains(d.Outcome, "") || slices.Contains([]string{d.Offer, d.Lift, d.Wedge, d.Need, d.Hold, d.Second, d.Return, d.Clear, d.Relay, d.Signal, d.Low}, "") {
		return fmt.Errorf("invalid foot valve rescue")
	}
	if len(d.Lessons) != 2 || d.Cancel == "" || strings.Count(d.Handoff, "%s") != 1 || d.Practice == "" || d.Seam.Class == d.Beacon.Class {
		return fmt.Errorf("invalid foot valve lessons")
	}
	for _, r := range []grateTool{d.Seam, d.Beacon} {
		u := f.classUtilities[r.Class]
		if u.Quest.ID == "" || d.Lessons[u.Quest.ID] == "" || r.Correct < 0 || r.Correct >= len(r.Choices) || r.Choices[0] == r.Choices[1] || slices.Contains([]string{r.Question, r.Clue, r.Retry, r.Start, r.Second, r.Choices[0], r.Choices[1]}, "") {
			return fmt.Errorf("invalid grate tool for %q", r.Class)
		}
	}
	seen := 0
	j := f.secondToll.coal.Choir.Jobs[1]
	if len(j.Steps) < 3 || len(j.Reverse) < 2 {
		return fmt.Errorf("missing foot valve")
	}
	for _, p := range f.world.Patrols {
		if bit := grateBit(p.ID); bit != 0 && bit < grateWedge {
			s := j.Steps[1]
			if bit > 2 {
				s = j.Reverse[1]
			}
			pt := f.place(s.Site).point
			if p.Level != j.Quest.Level || p.Opener == nil || !f.inChoir(p.point) || !f.mesh.clear(pt, p.point) || pt.dist(p.point)+interactionReach > pursuitRange {
				return fmt.Errorf("invalid grate patrol %s", p.ID)
			}
			seen |= bit
		}
	}
	if seen != grateWedge-1 {
		return fmt.Errorf("missing grate patrols")
	}
	return nil
}

func (f *fieldSession) grateStep(s *riverStep) {
	d := &f.secondToll.coal.Choir.Grate
	s.Line += " " + d.Offer
	if f.bridgeThreat() {
		s.Line += " " + f.secondToll.coal.Choir.Bridge.Warning
	}
	if f.Marks[grateWave] != 0 {
		s.Task = d.Hold
		s.Choices = nil
	}
}

func (d *grateRescue) tool(f *fieldSession) (answer, *grateTool, string) {
	a, hint := f.utilityOffer("grate:read:", d.Lessons, "", d.Handoff)
	if a.ID == "" {
		return a, nil, hint
	}
	if f.hero(f.Lineup[f.Leader]).ClassID == d.Beacon.Class {
		return a, &d.Beacon, hint
	}
	return a, &d.Seam, hint
}

func (d *grateRescue) card(f *fieldSession, c *councilCard, add func(string, string)) {
	a, r, hint := d.tool(f)
	if r != nil && d.reading == a.ID {
		c.Question, c.Clue = r.Question, r.Clue
		if d.retry {
			c.Question = r.Retry
		}
		for i, label := range r.Choices {
			add(fmt.Sprintf("%s:%d", a.ID, i), label)
		}
		add(a.ID+":back", d.Cancel)
		return
	}
	add("1:0", f.choirStep(1, 1).Choices[0])
	add("grate:lift", d.Lift)
	wedge := d.Wedge
	if f.Marks[mintParcel] == grateParcel {
		wedge = f.secondToll.mint.Board.Use[1]
	} else if f.Marks[rescueBillet] != 0 {
		wedge = f.secondToll.mint.Board.Guild.Wedge
	}
	add("grate:wedge", wedge)
	if r != nil {
		add(a.ID, a.Label)
	} else if hint != "" {
		c.Clue += " " + hint
	}
}

func (d *grateRescue) read(f *fieldSession, verb string) *grateTool {
	a, r, _ := d.tool(f)
	if r == nil {
		return nil
	}
	site := f.choirStep(1, 1).Site
	if !f.near(f.place(site)) {
		return nil
	}
	d.retry = false
	switch {
	case verb == a.ID:
		d.reading = a.ID
		f.detourHost = site
	case d.reading != a.ID:
		return nil
	case verb == a.ID+":back":
		d.reading = ""
		f.detourHost = site
	case verb == fmt.Sprintf("%s:%d", a.ID, r.Correct):
		return r
	default:
		d.retry = true
		f.Progress.Message = r.Retry
		f.detourHost = site
	}
	return nil
}

func (f *fieldSession) openGrate(verb string) {
	d := &f.secondToll.coal.Choir.Grate
	start := 2 * f.choirSupply()
	wave := 3 << start
	message := d.Hold
	switch verb {
	case "grate:wedge":
		if f.Marks[mintParcel] == grateParcel {
			f.Marks[mintParcel] = spentParcel
		} else if f.Marks[rescueBillet] == 0 {
			if _, risk := f.supplyRisk("", map[string]int{d.Item: 1}); risk != "" || !f.take(d.Item, 1) {
				f.Progress.Message = d.Need
				return
			}
		}
		wave = (1 << start) | grateWedge
	case "grate:lift":
	default:
		r := d.read(f, verb)
		if r == nil {
			return
		}
		wave = (1 << start) | grateSlab
		if r == &d.Beacon {
			wave = (2 << start) | grateSmoke
		}
		message = r.Start
	}
	d.reading = ""
	f.Marks[grateWave] = wave
	f.dirty = true
	f.callGrate()
	f.Progress.Message = message
}

func (f *fieldSession) callGrate() {
	site := f.choirStep(1, 1).Site
	for i, id := range grateCrew {
		if f.Marks[grateWave]&(1<<i) == 0 {
			continue
		}
		f.revivePatrol(id)
		if e := f.foe(id); e != nil {
			e.Muster = site
			e.Chasing = true
			f.Target = id
		}
	}
}

func (f *fieldSession) grateDefeat(bit int) {
	wave := f.Marks[grateWave]
	if wave&bit == 0 {
		return
	}
	d := &f.secondToll.coal.Choir
	f.dirty = true
	wave &^= bit
	if bit&bridgeBoth != 0 {
		f.bridgeDefeat(wave)
		return
	}
	if wave == grateWedge || wave == grateSlab || wave == grateSmoke {
		next, warning := bit<<1, d.Grate.Second
		if wave == grateSmoke {
			next, warning = bit>>1, d.Grate.Beacon.Second
		} else if wave == grateSlab {
			warning = d.Grate.Seam.Second
		}
		f.Marks[grateWave] = next
		f.callGrate()
		f.Progress.Message = warning
	} else if wave != 0 {
		f.Marks[grateWave] = wave
	} else {
		delete(f.Marks, grateWave)
		q := d.Jobs[1].Quest
		if f.Marks["accepted:"+q.ID] != 0 && f.progress(q) == 1 {
			f.Marks[grateResult] = grateWon
			f.questItem(q.Event, 1)
			f.Progress.Message = d.Grate.Clear
			f.stampGuildRing(grateParcel)
		}
	}
}

func (f *fieldSession) checkGrate() {
	wave := f.Marks[grateWave]
	crew := grateCrew[:]
	if wave&bridgeBoth != 0 {
		crew = bridgeCrew[:]
	}
	for _, id := range crew {
		if wave&grateBit(id) == 0 {
			continue
		}
		if e := f.foe(id); e == nil || !e.Chasing || f.departed() {
			delete(f.Marks, grateWave)
			f.prepareSow()
			f.dirty = true
			f.Progress.Message = f.secondToll.coal.Choir.Grate.Return
			if wave&bridgeBoth != 0 {
				delete(f.Marks, awningBridge)
				f.Progress.Message = f.secondToll.coal.Choir.Bridge.Failed
			}
			return
		}
	}
}
