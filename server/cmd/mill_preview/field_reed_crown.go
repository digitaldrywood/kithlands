package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

const (
	rushPrefix = "toll_pier_rush_"
	rushThief  = "rush_runner"
	rushCrown  = "rush_crown"
	rushCalled = "rush:called"
	rushNet    = "rush:net"
	rushFlare  = "rush:flare"
	rushUntil  = "rush:until"
)

type reedCrown struct {
	Bait                                           huntBait
	Jobs                                           []riverJob
	Slot, Item, Thread, Rest, Watch, Return, Spare string
	Cooldown                                       int
	Slow                                           float64
	Phases                                         []fieldPhase
	wide, tight                                    []fieldPhase
}

func (f *fieldSession) initReedCrown(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_reed_crown.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.reeds
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != 4 || len(d.Phases) != 2 || d.Cooldown < 1 || d.Slow <= 0 || d.Rest == "" || d.Watch == "" || d.Return == "" || d.Spare == "" || d.Slot == "" {
		return fmt.Errorf("missing Reed Crown hunt")
	}
	d.wide = append([]fieldPhase(nil), d.Phases...)
	d.tight = append([]fieldPhase(nil), d.Phases...)
	for i := range d.Phases {
		d.wide[i].Windup += d.Slow
		d.tight[i].WoundOnHit = false
	}
	prev := ""
	for i, id := range []string{"winter_rush_bell", "winter_rush_thief", "winter_rush_net", "winter_rush_crown"} {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != id || q.Level != min(7+i, 9) || q.Name == "" || q.Description == "" || q.ReadyLine == "" || q.ReturnNote == "" || q.Benefit == "" || q.XP <= 0 || q.Gold < 0 || len(j.Steps) != [4]int{2, 1, 3, 2}[i] {
			return fmt.Errorf("invalid reed job %s", id)
		}
		q.After, q.Event, q.Goal = prev, "reed:"+id, len(j.Steps)
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		prev = id
	}
	return f.mergeRealms(realmLayer{"winterreed", b})
}

func (f *fieldSession) checkReedCrown() error {
	d := &f.secondToll.reeds
	if err := d.Bait.check(f, false); err != nil {
		return err
	}
	if f.material(d.Item).ID == "" || f.material(d.Thread).ID == "" {
		return fmt.Errorf("unknown reed materials")
	}
	for i, j := range d.Jobs {
		if f.place(j.Quest.NPC).Kind != "npc" {
			return fmt.Errorf("missing reed cutter")
		}
		for n, s := range j.Steps {
			choices := 1
			if i == 2 || i == 0 && n == 0 {
				choices = 2
			}
			if !strings.HasPrefix(s.Site, rushPrefix) || f.place(s.Site).Kind != "toll" || s.Task == "" || s.Line == "" || len(s.Choices) != choices || s.Correct < 0 || s.Correct >= choices || (i == 0 && n == 0 || i == 2 && n == 1) && s.Retry == "" {
				return fmt.Errorf("invalid reed station %s", s.Site)
			}
		}
	}
	for id, level := range map[string]int{rushThief: 8, rushCrown: 10} {
		found := false
		for _, p := range f.world.Patrols {
			if p.ID == id && p.Level == level {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("missing reed patrol %s", id)
		}
	}
	q := d.Jobs[3].Quest
	if q.Quality <= 0 || q.Keepsake == nil || q.Keepsake.Name == "" || f.economy.Drops.QuestSlots[q.ID] != "" && f.economy.Drops.QuestSlots[q.ID] != d.Slot {
		return fmt.Errorf("invalid crown reward")
	}
	f.economy.Drops.QuestSlots[q.ID] = d.Slot
	return nil
}

func (f *fieldSession) reedBook(book []questDef) []questDef {
	for _, j := range f.secondToll.reeds.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
		} else {
			s := j.Steps[n]
			q.To, q.Objective = s.Site, s.Task
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) rushStep(site string) (int, int) {
	for i, j := range f.secondToll.reeds.Jobs {
		q := j.Quest
		if n := f.progress(q); f.done(q.After) && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && n < q.Goal && j.Steps[n].Site == site {
			return i, n
		}
	}
	return -1, 0
}

func (f *fieldSession) canWeaveNet() bool {
	item := f.secondToll.reeds.Thread
	return f.hasProfession("Weaving") && f.count(item) > f.ingredientClaims().needed(item)
}

func (f *fieldSession) reedCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.reeds
	i, n := f.rushStep(site.ID)
	if i < 0 {
		final := d.Jobs[3]
		if site.ID != final.Steps[0].Site || !f.done(final.Quest.ID) {
			return nil
		}
		c.Quest, c.Question, c.Clue = final.Quest.Name, d.Return, d.Watch
		if left := f.Marks[rushUntil] - int(f.Elapsed); left > 0 {
			c.Question = fmt.Sprintf(d.Rest, left)
		} else if f.Marks[rushCalled] == 0 {
			c.Hunt = true
			add("again", final.Steps[0].Choices[0])
			d.Bait.options(f, rushCrown, add)
			return c
		}
		add("watch", final.Steps[1].Choices[0])
		return c
	}
	j := d.Jobs[i]
	s := j.Steps[n]
	c.Quest, c.Question, c.Clue = j.Quest.Name, s.Task, s.Line
	if f.Marks["retry:"+j.Quest.ID] != 0 && s.Retry != "" {
		c.Question = s.Retry
	}
	for k, label := range s.Choices {
		if i == 2 && n == 0 && k == 1 && !f.canWeaveNet() {
			c.Clue = d.Spare
			continue
		}
		add(fmt.Sprintf("%d:%d:%d", i, n, k), label)
	}
	if i == 3 && n == 0 {
		c.Hunt = true
		d.Bait.options(f, rushCrown, add)
	}
	return c
}

func (f *fieldSession) reedReply(site, verb string) {
	d := &f.secondToll.reeds
	f.detourHost = ""
	if verb == baitBuy || verb == baitPack {
		if d.Bait.arm(f, rushCrown, verb) {
			q := d.Jobs[3].Quest
			if !f.done(q.ID) {
				f.questItem(q.Event, 1)
			}
			f.callCrown()
			f.Progress.Message = d.Bait.Ready
		}
		return
	}
	if verb == "again" {
		f.callCrown()
		return
	}
	if verb == "watch" {
		f.Progress.Message = d.Watch
		return
	}
	i, n := f.rushStep(site)
	if i < 0 {
		return
	}
	j := d.Jobs[i]
	q := j.Quest
	s := j.Steps[n]
	k := 0
	if strings.HasSuffix(verb, ":1") {
		k = 1
	}
	amount := 1
	switch {
	case i == 1:
		f.questItem(rushFlare, 1)
		f.prepareReedCrown()
	case i == 2 && n == 0:
		if k == 1 {
			if !f.canWeaveNet() || !f.take(d.Thread, 1) {
				f.Progress.Message = d.Spare
				return
			}
			f.practice("Weaving", 2)
			amount = 2
		}
	case i == 2 && n == 2:
		f.questItem(rushNet, 1+k)
	case i == 3:
		if n == 0 {
			f.questItem(q.Event, 1)
			f.callCrown()
		} else {
			f.Progress.Message = d.Watch
		}
		return
	case k != s.Correct:
		f.questItem("retry:"+q.ID, 1)
		f.Progress.Message = s.Retry
		return
	}
	f.questItem(q.Event, amount)
	f.Progress.Message = q.ReturnNote
	if n+amount < q.Goal {
		f.Progress.Message = j.Steps[n+amount].Task
	}
}

func (f *fieldSession) callCrown() {
	f.questItem(rushCalled, 1)
	f.revivePatrol(rushCrown)
	f.Progress.Message = f.secondToll.reeds.Watch
}

func (f *fieldSession) reedDormant(id string) bool {
	return id == rushCrown && f.Marks[rushCalled] == 0 || id == rushThief && f.Marks[rushFlare] != 0
}

func (f *fieldSession) prepareReedCrown() {
	for i := range f.Foes {
		e := &f.Foes[i]
		if f.reedDormant(e.ID) {
			e.HP, e.Chasing, e.Returning = 0, false, false
			if f.Target == e.ID {
				f.Target = ""
			}
		}
	}
}

func (f *fieldSession) reedDrop(id string, p *lootPile) {
	d := &f.secondToll.reeds
	switch id {
	case rushThief:
		q := d.Jobs[1].Quest
		if f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.progress(q) == 0 {
			f.questItem(q.Event, 1)
			p.Items = append(p.Items, f.lootMaterial(d.Item, 1))
		}
	case rushCrown:
		if f.Marks[rushCalled] == 0 {
			return
		}
		delete(f.Marks, "bait:"+rushCrown)
		delete(f.Marks, rushCalled)
		f.Marks[rushUntil] = int(math.Ceil(f.Elapsed)) + d.Cooldown
		q := d.Jobs[3].Quest
		if !f.done(q.ID) && f.progress(q) == 1 {
			f.questItem(q.Event, 1)
		}
		p.Items = append(p.Items, f.lootMaterial(d.Item, 2))
	}
}
