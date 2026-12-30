package main

import (
	"fmt"
	"slices"
)

const (
	shelterMate  = "choir_sootwing"
	shelterFlock = "choir:flock"
	shelterQuest = "coal_canvas"
	shelterWing  = "choir_coalwing"
	shelterWatch = "choir:canvas"
	shelterBurns = "choir:burns"
	shelterUse   = 1
	shelterSave  = 2
)

type slateShelter struct {
	WatchLead, WatchCrew, WatchFinish                                        string
	Quest                                                                    questDef
	At                                                                       int
	Joins                                                                    string
	Prep                                                                     float64
	Site, Slot, Lead, Terms, Runner, Stop, Warning, Clear, Reset, Loss, Task string
	Crew, Offer, Spend, Save, Item, Paid, Finish                             [2]string
}

func (f *fieldSession) checkShelter() error {
	if len(f.rules.Levels) < 20 {
		return nil
	}
	d := &f.secondToll.coal.Choir.Shelter
	q := &d.Quest
	if d.Joins == "" || d.At < 1 || d.At > 99 || d.Prep < 1 || q.ID != shelterQuest || q.NPC != "choir_pell" || q.Level != 20 || q.After != "coal_roof" || q.Gold != 0 || q.XP != 0 || slices.Contains([]string{q.Name, q.Description, q.Objective, q.ReadyLine, q.ReturnNote, q.Benefit, d.Lead, d.WatchLead, d.WatchCrew, d.WatchFinish, d.Terms, d.Runner, d.Stop, d.Warning, d.Clear, d.Reset, d.Loss, d.Task}, "") {
		return fmt.Errorf("missing canvas rescue")
	}
	for side := range 2 {
		if f.material(d.Item[side]).ID == "" || slices.Contains([]string{d.Crew[side], d.Offer[side], d.Spend[side], d.Save[side], d.Paid[side], d.Finish[side]}, "") {
			return fmt.Errorf("missing canvas provision %d", side)
		}
	}
	site := f.place(d.Site)
	for _, id := range []string{shelterWing, shelterMate} {
		i := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == id })
		if i < 0 || site.Kind != "toll" || !f.inChoir(site.point) {
			return fmt.Errorf("missing slate wagon")
		}
		p := f.world.Patrols[i]
		if p.Level != q.Level || !p.OwnPace || p.Opener == nil || !f.mesh.clear(site.point, p.point) || p.dist(site.point) >= musterRadius || p.dist(site.point) <= p.Opener.Radius+interactionReach {
			return fmt.Errorf("invalid Coalwing approach")
		}
	}
	q.Event, q.Goal = "choir:"+shelterQuest, 1
	return f.registerSaltFitting(*q, d.Slot, "head")
}

func (f *fieldSession) shelterStory() (string, string, string) {
	d := &f.secondToll.coal.Choir.Shelter
	if f.Marks[awningBridge] == 0 && f.awningEnd() != "" {
		return d.WatchLead, d.WatchCrew, d.WatchFinish
	}
	side := f.shoalIndex(choirRoof)
	return d.Lead, d.Crew[side], d.Finish[side]
}

func (f *fieldSession) shelterBook(book []questDef) []questDef {
	d := &f.secondToll.coal.Choir.Shelter
	q := d.Quest
	if q.Goal == 0 || !f.done(q.After) || f.activeLevel() < q.Level && f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
		return book
	}
	q.To = d.Site
	_, crew, finish := f.shelterStory()
	q.Description += " " + crew
	if f.progress(q) > 0 {
		q.To, q.Objective = q.NPC, q.ReturnNote
		q.Coda = finish
		q.ReadyLine += " " + q.Coda
	} else if f.Marks[shelterWatch] != 0 {
		q.Objective = d.Task
	}
	return append(book, q)
}

func (f *fieldSession) shelterCard(site string, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.coal.Choir.Shelter
	if d.Quest.Goal == 0 || site != d.Site || !f.done(d.Quest.After) || f.Marks["accepted:"+shelterQuest] == 0 || f.done(shelterQuest) || f.progress(d.Quest) > 0 || f.Marks[shelterWatch] != 0 {
		return false
	}
	supply := f.choirSupply()
	c.Quest, c.Question, c.Clue = d.Quest.Name, d.Offer[supply], d.Terms
	if f.Marks[kitchenRoute] != 0 {
		c.Clue += " " + d.Runner
	}
	add("canvas:use", d.Spend[supply])
	add("canvas:save", d.Save[supply])
	add("leave", f.secondToll.coal.Choir.Leave)
	return true
}

func (f *fieldSession) shelterReply(site, verb string) {
	if f.inBattle() || !f.near(f.place(site)) || !f.shelterCard(site, &councilCard{}, func(string, string) {}) {
		return
	}
	mode := shelterUse
	if verb == "canvas:save" {
		mode = shelterSave
	} else if verb != "canvas:use" {
		return
	}
	f.Marks[shelterWatch] = mode
	f.Marks[shelterFlock] = 1
	f.revivePatrol(shelterWing)
	e := f.foe(shelterWing)
	if e == nil {
		f.resetShelter(false)
		return
	}
	e.Muster, e.Chasing = site, true
	e.Stun = f.secondToll.coal.Choir.Shelter.Prep
	f.Target = e.ID
	f.Progress.Message = f.secondToll.coal.Choir.Shelter.Task
	f.dirty = true
}

func (f *fieldSession) resetShelter(lost bool) {
	if f.Marks[shelterWatch] == 0 {
		return
	}
	delete(f.Marks, shelterFlock)
	delete(f.Marks, shelterWatch)
	delete(f.Marks, shelterBurns)
	f.prepareSow()
	d := &f.secondToll.coal.Choir.Shelter
	f.Progress.Message = d.Reset
	if lost {
		f.Progress.Message = d.Loss
	}
	f.dirty = true
}

func (f *fieldSession) coalwingImpact(center point, radius float64) bool {
	d := &f.secondToll.coal.Choir.Shelter
	if f.place(d.Site).dist(center) > radius {
		return false
	}
	limit := 0
	if f.Marks[shelterWatch] == shelterUse {
		limit++
	}
	if f.Marks[kitchenRoute] != 0 {
		limit++
	}
	if f.Marks[shelterBurns] >= limit {
		f.resetShelter(true)
		return true
	}
	f.questItem(shelterBurns, 1)
	f.Progress.Message = d.Stop
	return false
}

func shelterBit(id string) int {
	switch id {
	case shelterWing:
		return 1
	case shelterMate:
		return 2
	}
	return 0
}

func (f *fieldSession) callSootwing(e *foeState) {
	d := &f.secondToll.coal.Choir.Shelter
	if f.Marks[shelterWatch] != shelterSave || e.CrewBeat != 0 || e.HP*100 > e.MaxHP*d.At {
		return
	}
	e.CrewBeat = 1
	f.Marks[shelterFlock] |= 2
	f.revivePatrol(shelterMate)
	mate := f.foe(shelterMate)
	if mate == nil {
		f.resetShelter(false)
		return
	}
	mate.Muster, mate.Chasing = d.Site, true
	f.Progress.Message = d.Joins
	f.dirty = true
}

func (f *fieldSession) checkShelterWatch() {
	for _, id := range []string{shelterWing, shelterMate} {
		if f.Marks[shelterFlock]&shelterBit(id) != 0 {
			if e := f.foe(id); e == nil || !e.Chasing {
				f.resetShelter(false)
				return
			}
		}
	}
}

func (f *fieldSession) finishShelter(e *foeState) {
	e.Muster = ""
	f.Marks[shelterFlock] &^= shelterBit(e.ID)
	if f.Marks[shelterFlock] != 0 {
		f.dirty = true
		return
	}
	mode := f.Marks[shelterWatch]
	if mode == 0 {
		return
	}
	delete(f.Marks, shelterFlock)
	delete(f.Marks, shelterWatch)
	delete(f.Marks, shelterBurns)
	d := &f.secondToll.coal.Choir.Shelter

	f.questItem(d.Quest.Event, 1)
	f.Progress.Message = d.Clear
	if mode == shelterSave {
		side := f.choirSupply()
		f.Progress.Message = d.Paid[side]
		e.LootID = f.enemyDrop(lootPile{point: e.point, Name: e.Name, Items: []fieldItem{f.lootMaterial(d.Item[side], 2)}})
	}
}
