package main

import (
	"fmt"
	"slices"
	"strconv"
)

const (
	bellEvent = "tern:winter_clasp"
	bellClasp = "tern:clasp"
	bellWound = "tern:bitten"
	bellWest  = "bell_west"
	bellEast  = "bell_east"
	bellSpare = 4
)

type bellCoat struct {
	Quest                                                         questDef
	Slot, SpareSite, Mark                                         string
	Window                                                        int
	Scrape, Inspect, Tracks, Bait, Danger, Fight                  string
	Roles, Rescued                                                [3]string
	Replace, Venn, Borrow, Fit, Original, Patched, Stitch, Result string
}

func bellThief(id string) bool { return id == bellEast || id == bellWest }

func (f *fieldSession) bellPatrol() string {
	if f.ternLanding() == ternWest {
		return bellWest
	}
	return bellEast
}

func (f *fieldSession) checkBellCoat() error {
	d := &f.secondToll.tern.Bell
	q := d.Quest
	if q.ID != "winter_clasp" || q.Level != 5 || q.XP != 0 || q.Gold != 0 || q.NPC != f.secondToll.tern.Jobs[2].Quest.NPC || q.After != "winter_light" || f.place(d.SpareSite).Kind != "toll" || d.Window <= 0 || slices.Contains(d.Roles[:], "") || slices.Contains(d.Rescued[:], "") || slices.Contains([]string{q.Name, q.Description, q.Objective, q.ReadyLine, q.ReturnNote, q.Benefit, d.Scrape, d.Inspect, d.Tracks, d.Bait, d.Danger, d.Fight, d.Replace, d.Venn, d.Borrow, d.Fit, d.Original, d.Patched, d.Stitch, d.Result}, "") {
		return fmt.Errorf("invalid bell coat")
	}
	for id, bank := range map[string]string{bellWest: ternWest, bellEast: ternEast} {
		n := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == id })
		if n < 0 {
			return fmt.Errorf("missing clasp patrol %s", id)
		}
		p := f.world.Patrols[n]
		if p.Level != q.Level || p.Opener == nil || p.Opener.Name != d.Mark || p.dist(f.place(bank).point) > f.rules.Foes[p.Kind].Aggro || !f.mesh.clear(p.point, f.place(bank).point) {
			return fmt.Errorf("unreachable clasp patrol %s", id)
		}
	}
	return f.registerSaltFitting(q, d.Slot, "cloak")
}

func (f *fieldSession) bellTactic() string {
	d := &f.secondToll.tern.Bell
	role := f.roleOrder(f.Company[f.Leader].Role)
	skill := f.ability(f.tacticSkill([3]string{"guard", "spark", "mend"}[role]))
	if role == healer {
		return fmt.Sprintf(d.Roles[role], skill.Name, d.Window)
	}
	return fmt.Sprintf(d.Roles[role], skill.Name)
}

func (f *fieldSession) appendBellCoat(book []questDef) []questDef {
	d := &f.secondToll.tern.Bell
	q := d.Quest
	if !f.done(q.After) || f.activeLevel() < q.Level && f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
		return book
	}
	q.To = f.ternLanding()
	landing := f.place(q.To).Name
	switch f.Marks[bellEvent] {
	case 0:
		q.Objective = fmt.Sprintf(q.Objective, landing)
	case 1:
		q.Objective = fmt.Sprintf(d.Danger, landing) + " " + f.bellTactic()
	case 2:
		q.Objective = fmt.Sprintf(d.Fight, landing)
		if role := f.Marks[bellClasp] - 1; role >= 0 && role < len(d.Rescued) {
			q.Objective += " " + d.Rescued[role]
		} else {
			q.Objective += " " + f.bellTactic()
		}
	case 3:
		if f.Marks[bellClasp] == 0 {
			q.To, q.Objective = d.SpareSite, d.Replace
		} else {
			q.Objective = fmt.Sprintf(d.Fit, landing)
		}
	default:
		q.To, q.Objective = q.NPC, q.ReturnNote
		if f.Marks[bellClasp] == bellSpare {
			q.ReadyLine = d.Patched + "\n\n" + q.ReadyLine
		} else if role := f.Marks[bellClasp] - 1; role >= 0 && role < len(d.Rescued) {
			q.ReadyLine = d.Rescued[role] + "\n\n" + q.ReadyLine
		}
	}
	return append(book, q)
}

func (f *fieldSession) bridaCard(site string, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.tern.Bell
	q := d.Quest
	if !f.tollAvailable() || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
		return false
	}
	n := f.Marks[bellEvent]
	if site == d.SpareSite && n == 3 && f.Marks[bellClasp] == 0 {
		c.Quest, c.Clue, c.Question = q.Name, d.Venn, d.Replace
		add("clasp:spare", d.Borrow)
		return true
	}
	if site != f.ternLanding() {
		return false
	}
	switch n {
	case 0:
		c.Question = d.Scrape
		add("clasp:inspect", d.Inspect)
	case 1:
		c.Clue, c.Question = d.Tracks, f.bellTactic()
		add("clasp:ring", d.Bait)
	case 3:
		if f.Marks[bellClasp] == 0 {
			c.Clue = d.Replace
			return true
		}
		c.Clue = d.Original
		if f.Marks[bellClasp] == bellSpare {
			c.Clue = d.Patched
		}
		c.Question = fmt.Sprintf(d.Fit, f.place(site).Name)
		add("clasp:stitch", d.Stitch)
	default:
		return false
	}
	c.Quest = q.Name
	return true
}

func (f *fieldSession) bridaReply(site, verb string) bool {
	d := &f.secondToll.tern.Bell
	switch verb {
	case "clasp:inspect":
		f.questItem(bellEvent, 1)
		f.detourHost = site
	case "clasp:ring":
		f.questItem(bellEvent, 1)
		f.revivePatrol(f.bellPatrol())
		f.Progress.Message = f.bellTactic()
	case "clasp:spare":
		f.Marks[bellClasp] = bellSpare
		f.Progress.Message = fmt.Sprintf(d.Fit, f.place(f.ternLanding()).Name)
	case "clasp:stitch":
		f.questItem(bellEvent, 1)
		f.Progress.Message = d.Result
	default:
		return false
	}
	f.dirty = true
	return true
}

func (f *fieldSession) saveClasp(role int) {
	if f.Marks[bellClasp] != 0 {
		return
	}
	f.Marks[bellClasp] = role + 1
	f.Progress.Message = f.secondToll.tern.Bell.Rescued[role]
	delete(f.Marks, bellWound)
	f.dirty = true
}

func (f *fieldSession) bellCatch(victim int, blocked, hurt bool) {
	if blocked && victim == f.Leader && victim == f.roleIndex(tank) {
		f.saveClasp(tank)
		return
	}
	if hurt && !blocked && f.Marks[bellClasp] == 0 {
		f.Marks[bellWound] |= 1 << victim
		f.Cooldowns[bellWound] = float64(f.secondToll.tern.Bell.Window)
	}
}

func (f *fieldSession) bellMend(events []fieldEvent) {
	if f.Marks[bellEvent] != 2 || f.Cooldowns[bellWound] <= 0 || f.foe(f.bellPatrol()) == nil {
		return
	}
	for _, e := range events {
		if e.Kind != "mend" || e.Passive || e.Amount >= 0 {
			continue
		}
		if i, err := strconv.Atoi(e.Target); err == nil && i >= 0 && i < f.Progress.Size && f.Marks[bellWound]&(1<<i) != 0 {
			f.saveClasp(healer)
			return
		}
	}
}

func (f *fieldSession) bellStrike(target *foeState) {
	if target.Remaining > 0 {
		f.stopCast(target)
	}
	f.saveClasp(striker)
}
