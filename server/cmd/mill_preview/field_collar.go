package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	chainPrefix = "toll_pier_chain_"
	chainLinks  = chainPrefix + "links"
	chainGate   = chainPrefix + "gate"
	chainPost   = chainPrefix + "post"
	chainHound  = "chain_hound"
	chainAlarm  = "collar:alarm"
	chainHelp   = "collar:nell"
)

type collarHunt struct {
	Brace                                                                             int
	cast                                                                              string
	Quest                                                                             questDef
	Slot, Links, Trail, Follow, Gate, Open, Heal, Assist, Saved, Armed, Hunt, Retreat string
	Alarm, Back, Safe, Relief, Safer, Guarded, Snared, Caught, Won                    string
	SafeXP, SafeGold                                                                  int
	PostRadius, Stun                                                                  float64
}

func (f *fieldSession) initCollar(dir string) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_collar.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.collar
	if err = json.Unmarshal(raw, d); err != nil {
		return err
	}
	q := &d.Quest
	if q.ID != "hind_collar" || q.After != "hind_pact" || q.NPC != "hind_counter" || q.Level != 8 || q.Quality != 2 || d.SafeXP <= 0 || d.SafeXP >= q.XP || d.SafeGold < 0 || d.SafeGold >= q.Gold || d.Brace <= 0 || d.Brace >= 100 || d.Stun <= 0 || d.PostRadius <= 0 || strings.Count(d.Heal, "%s") != 1 || strings.Count(d.Heal, "%d") != 1 || slices.Contains([]string{q.Name, q.Description, q.Objective, q.ReturnNote, q.ReadyLine, q.Coda, q.Benefit, d.Links, d.Trail, d.Follow, d.Gate, d.Open, d.Assist, d.Saved, d.Armed, d.Hunt, d.Retreat, d.Alarm, d.Back, d.Safe, d.Relief, d.Safer, d.Guarded, d.Snared, d.Caught, d.Won}, "") {
		return fmt.Errorf("invalid Hartwood collar hunt")
	}
	q.Goal, q.Event, q.To = 3, "trail:"+q.ID, chainLinks
	return f.mergeRealms(realmLayer{"chainyard", raw})
}

func (f *fieldSession) checkCollar() error {
	d := &f.secondToll.collar
	for _, id := range []string{chainLinks, chainGate, chainPost} {
		if f.place(id).Kind != "toll" {
			return fmt.Errorf("missing collar hunt site %q", id)
		}
	}
	i := slices.IndexFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == chainHound && p.Level == d.Quest.Level && p.Opener != nil && p.FollowUp != nil && p.dist(f.place(chainGate).point) > 14 && p.dist(f.place(chainPost).point) <= p.Opener.Reach
	})
	if i < 0 {
		return fmt.Errorf("invalid collar hound")
	}
	d.cast = f.world.Patrols[i].Opener.Name
	return f.registerSaltFitting(d.Quest, d.Slot, "waist")
}

func (d *collarHunt) validateMarks(m map[string]int) error {
	n, a, h := m[d.Quest.Event], m[chainAlarm], m[chainHelp]
	if n < 0 || n > d.Quest.Goal || a < 0 || a > 1 || h < 0 || h > 1 || a > 0 && n != d.Quest.Goal || h > 0 && n < 2 || n > 0 && m["accepted:"+d.Quest.ID] == 0 && m["done:"+d.Quest.ID] == 0 {
		return fmt.Errorf("invalid collar hunt progress")
	}
	return nil
}

func (f *fieldSession) collarBook(book []questDef) []questDef {
	d := &f.secondToll.collar
	q := d.Quest
	if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	switch f.Marks[q.Event] {
	case 1:
		q.To, q.Objective = chainGate, d.Trail
	case 2:
		q.To, q.Objective = chainPost, d.Hunt
		q.Description = d.Armed
	case q.Goal:
		if f.Marks[chainAlarm] != 0 {
			q.Quality, q.Keepsake, q.XP, q.Gold = 0, nil, d.SafeXP, d.SafeGold
			q.Benefit, q.ReturnNote, q.ReadyLine, q.Coda = d.Safer, d.Back, d.Safe, d.Relief
		}
		q.To, q.Objective = q.NPC, q.ReturnNote
	}
	return append(book, q)
}

func (f *fieldSession) collarCard(site string, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.collar
	q := d.Quest
	if f.done(q.ID) || f.Marks["accepted:"+q.ID] == 0 {
		return nil
	}
	n := f.Marks[q.Event]
	c.Quest = q.Name
	switch {
	case site == chainLinks && n == 0:
		c.Clue, c.Question = d.Links, q.Objective
		add("follow", d.Follow)
	case site == chainGate && (n == 1 || n == 2):
		c.Clue, c.Question = d.Gate, d.Hunt
		if n == 1 {
			add("open", d.Open)
			s := f.readiness(f.ability(f.tacticSkill("mend")))
			if s.Learned && s.Owner == f.Leader && !s.Locked && s.Remaining <= 0 && !f.channeling(s.Owner) {
				c.Clue += " " + d.Assist
				add("help:"+f.Lineup[s.Owner], fmt.Sprintf(d.Heal, s.Name, s.Cost))
			}
		} else {
			c.Clue = d.Armed
		}
		add("alarm", d.Retreat)
	default:
		return nil
	}
	return c
}

func (f *fieldSession) collarReply(verb string) {
	d := &f.secondToll.collar
	q := d.Quest
	f.detourHost = ""
	switch verb {
	case "follow":
		f.questItem(q.Event, 1)
		f.Progress.Message = d.Trail
	case "alarm":
		f.questItem(chainAlarm, 1)
		f.questItem(q.Event, q.Goal-f.Marks[q.Event])
		f.hideCollarHound()
		f.Progress.Message = d.Alarm
	default:
		f.questItem(q.Event, 1)
		f.revivePatrol(chainHound)
		f.Progress.Message = d.Armed
		if strings.HasPrefix(verb, "help:") {
			s := f.readiness(f.ability(f.tacticSkill("mend")))
			f.spendMana(s.Owner, float64(s.Cost))
			f.startCooldown(s)
			f.questItem(chainHelp, 1)
			f.Progress.Message = d.Saved
		}
	}
}

func (f *fieldSession) collarDormant(id string) bool {
	return id == chainHound && f.Marks[f.secondToll.collar.Quest.Event] != 2
}

func (f *fieldSession) hideCollarHound() {
	if !f.collarDormant(chainHound) {
		return
	}
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.ID == chainHound {
			if e.HP > 0 {
				e.disengage()
			}
			e.HP, e.Chasing, e.Returning = 0, false, false
			if f.Target == e.ID {
				f.Target = ""
			}
			return
		}
	}
}

func (f *fieldSession) chainBraced(e *foeState) bool {
	return e.ID == chainHound && e.Remaining > 0 && e.Cast == f.secondToll.collar.cast
}

func (f *fieldSession) catchChain(e *foeState, center point, caught int, blocked, dodged uint8) bool {
	d := &f.secondToll.collar
	var line string
	switch {
	case blocked != 0:
		line = d.Guarded
	case caught == 0 && dodged != 0 && center.dist(f.place(chainPost).point) <= d.PostRadius:
		line = d.Snared
	case f.Marks[chainHelp] != 0:
		line = d.Caught
	default:
		return false
	}
	e.Stun, e.Status = d.Stun, "Stunned"
	f.Progress.Message = line
	return true
}
