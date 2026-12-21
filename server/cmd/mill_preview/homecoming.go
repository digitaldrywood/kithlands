package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

func (f *fieldSession) sourceTaken(q questDef, s questSource) bool {
	return f.Marks["picked:"+q.ID+":"+s.Site] > 0
}

func (f *fieldSession) sourcePile(q questDef, s questSource) *lootPile {
	for i := range f.Drops {
		if slices.ContainsFunc(f.Drops[i].Items, func(item fieldItem) bool { return item.Delivery == q.ID && item.Source == s.Site }) {
			return &f.Drops[i]
		}
	}
	return nil
}

func (f *fieldSession) harvestSource(site string) {
	f.collectSource("", site)
}

func (f *fieldSession) collectSource(id, site string) {
	for _, q := range f.openBook() {
		if len(q.Sources) == 0 || id != "" && q.ID != id || f.Marks["fresh:"+q.ID] == 0 || f.hostStatus(q) != "active" {
			continue
		}
		for _, s := range q.Sources {
			if s.Site == site && !f.sourceTaken(q, s) {
				f.questItem("picked:"+q.ID+":"+site, 1)
				if id == "" {
					f.retirePickedDrops()
				}
				f.questItem("delivery:"+q.ID, 1)
				if !strings.HasSuffix(f.Progress.Message, " · "+s.Name) {
					f.Progress.Message += " • " + s.Name
				}
				f.Progress.Message += fmt.Sprintf(" · %d / %d", f.progress(q), q.Goal)
				return
			}
		}
	}
}

func (f *fieldSession) retirePickedDrops() {
	keep := f.Drops[:0]
	for _, pile := range f.Drops {
		count := len(pile.Items)
		pile.Items = slices.DeleteFunc(pile.Items, func(item fieldItem) bool {
			return item.Delivery != "" && (f.done(item.Delivery) || item.Source != "" && f.Marks["picked:"+item.Delivery+":"+item.Source] > 0)
		})
		if len(pile.Items) != count {
			f.dirty = true
			if len(pile.Items) == 0 && pile.Gold == 0 {
				f.unlinkEmptyLoot(&pile)
				continue
			}
		}
		keep = append(keep, pile)
	}
	clear(f.Drops[len(keep):])
	f.Drops = keep
}

func (f *fieldSession) sourceDirections(q questDef) questDef {
	status := f.hostStatus(q)
	if status == "ready" {
		q.Objective = "Bring " + f.material(q.Item).Name + " to " + f.place(q.NPC).Name
		return q
	}
	if status != "active" {
		return q
	}
	var next questSource
	for _, s := range q.Sources {
		if f.sourceTaken(q, s) {
			continue
		}
		if pile := f.sourcePile(q, s); pile != nil {
			q.pickup = pile
			q.To = s.Site
			q.Objective = "Loot " + f.material(q.Item).Name + " from " + pile.Name + " · " + s.Name
			return q
		}
		if next.Site == "" {
			next = s
		}
	}
	if next.Site != "" {
		q.To = next.Site
		name := strings.ToLower(f.rules.Foes[next.Kind].Name)
		q.Objective = "Hunt the " + name + " · " + next.Name
		trained := f.hasProfession(f.economy.Nodes[next.Site].Profession)
		regrowth := f.Refill[next.Site] - f.Elapsed
		if trained && regrowth <= 0 {
			q.Objective = "Gather " + f.material(q.Item).Name + " · " + next.Name
		} else {
			pos := f.anchor()
			nearby := f.place(next.Site).dist(pos) <= 12
			delta := f.wild.Delta.Sunwash
			for _, p := range f.world.Patrols {
				if p.ID != next.Foe {
					continue
				}
				if delta.inside(pos) && delta.inside(p.point) || !f.wild.Wilderness.inside(pos) && !f.wild.Wilderness.inside(p.point) && f.homelandID() == "" && pos.X <= 150 && pos.X >= -150 && f.Contract == nil {
					nearby = nearby || guideClearance(p.point, point{p.ToX, p.ToZ}, pos) <= 12
					q.huntingGround = &fieldSite{ID: "hunt_" + p.ID, Name: next.Name, Kind: "search", Prop: "quest", point: p.point}
				}
				break
			}
			if !nearby {
				return q
			}
			for i := range f.Foes {
				e := &f.Foes[i]
				if e.ID == next.Foe && e.HP == 0 && e.Respawn > 0 {
					if trained && regrowth <= e.Respawn {
						q.huntingGround = nil
						q.Objective = fmt.Sprintf("%s in %ds · %s", f.material(q.Item).Name, int(math.Ceil(regrowth)), next.Name)
					} else {
						q.Objective = fmt.Sprintf("%s returns in %ds · %s", f.rules.Foes[next.Kind].Name, int(math.Ceil(e.Respawn)), next.Name)
					}
					break
				}
			}
		}
	}
	return q
}

func (f *fieldSession) checkHomecoming(known map[string]bool) error {
	after := lockQuest
	if len(f.court.Dock.Homecoming) != len(f.court.Dock.Wards) {
		return fmt.Errorf("missing homecoming chapters")
	}
	known[lockQuest] = true
	wards := make(map[string]bool)
	for _, q := range f.court.Dock.Homecoming {
		if q.Level != f.court.Dock.Level || known[q.ID] || q.After != after || q.Name == "" || q.Description == "" || q.Coda == "" || q.Objective == "" || q.Goal <= 0 || q.Gold < 0 || q.XP < 0 || q.Quality < 0 || q.Quality >= len(f.economy.Rarities) || f.place(q.NPC).Kind != "npc" || !f.validDestination(q) {
			return fmt.Errorf("invalid homecoming chapter %q", q.ID)
		}
		if wards[q.RescueWard] || !slices.ContainsFunc(f.court.Dock.Wards, func(w lockWard) bool { return w.ID == q.RescueWard }) || q.ReadyLine == "" {
			return fmt.Errorf("invalid rescue for %q", q.ID)
		}
		wards[q.RescueWard] = true
		steps := len(q.Witnesses)
		if q.Ceremony != "" {
			if steps == 0 || f.place(q.Ceremony).Kind != "ceremony" || q.LegacyObjective == "" {
				return fmt.Errorf("invalid ceremony for %q", q.ID)
			}
			steps++
		}
		if q.Event != "" || q.Item == "" && (steps != q.Goal || q.To != q.Witnesses[0].NPC) || q.Item != "" && (len(q.Witnesses) > 0 || f.material(q.Item).ID == "") {
			return fmt.Errorf("unreachable homecoming objective %q", q.ID)
		}
		seen := map[string]bool{q.NPC: true}
		for _, w := range q.Witnesses {
			if seen[w.NPC] || f.place(w.NPC).Kind != "npc" || w.Line == "" || w.Reply == "" {
				return fmt.Errorf("invalid witness for %q", q.ID)
			}
			seen[w.NPC] = true
		}
		known[q.ID] = true
		after = q.ID
	}
	return nil
}

func (f *fieldSession) legacySource(q questDef) questDef {
	q.Goal = 1
	q.Objective, q.Description = q.LegacyObjective, q.LegacyDescription
	q.Salvage = q.LegacySalvage
	if len(q.Salvage) == 0 {
		q.Salvage = []string{q.Sources[0].Foe}
		q.SearchArea = q.To
		q.SearchTask = "Loot " + f.material(q.Item).Name + " from the " + strings.ToLower(f.rules.Foes[q.Sources[0].Kind].Name) + " at " + q.Sources[0].Name
	}
	q.Sources = nil
	return q
}

func (f *fieldSession) addHomecoming(book []questDef) []questDef {
	if !f.done(lockQuest) || f.Lock == nil {
		return book
	}
	for _, q := range f.court.Dock.Homecoming {
		if !f.done(q.After) {
			break
		}
		if _, ok := f.Marks["ceremony:"+q.ID]; q.Ceremony != "" && !ok && f.Marks["accepted:"+q.ID] > 0 {
			q.Goal = len(q.Witnesses)
			q.Objective = q.LegacyObjective
			q.Ceremony = ""
		}
		for i, id := range f.Lock.Captains {
			ward := f.wardAt(i)
			if ward.ID != q.RescueWard {
				continue
			}
			crew := f.court.Dock.Allies[id][f.Lock.Choices[i]]
			q.ReadyLine += " " + strings.ReplaceAll(crew[3], "{pilot}", f.hero(id).Name)
			q.Coda += " " + f.hero(id).Name + " • " + crew[1] + " • " + ward.Name
			break
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) nextWitness(q questDef) (questWitness, bool) {
	if len(q.Witnesses) != 0 && f.hostStatus(q) == "active" {
		n := f.progress(q)
		if n >= 0 && n < len(q.Witnesses) {
			return q.Witnesses[n], true
		}
	}
	return questWitness{}, false
}

func (f *fieldSession) readyCeremony(site fieldSite) (questDef, bool) {
	for _, q := range f.court.Dock.Homecoming {
		if q.Ceremony == site.ID && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks["witness:"+q.ID] == len(q.Witnesses) {
			if lit, ok := f.Marks["ceremony:"+q.ID]; ok && lit == 0 {
				return q, true
			}
		}
	}
	return questDef{}, false
}

func (f *fieldSession) paperBoats() int {
	if f.Lock == nil {
		return 0
	}
	n := 1
	for _, q := range f.court.Dock.Homecoming {
		if !f.done(q.ID) && f.Marks["ceremony:"+q.ID] == 0 {
			break
		}
		n += 2
	}
	return n
}
