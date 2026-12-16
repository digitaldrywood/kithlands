package main

import "fmt"

func (f *fieldSession) checkHomecoming(known map[string]bool) error {
	after := lockQuest
	if len(f.court.Dock.Homecoming) != len(f.court.Dock.Wards) {
		return fmt.Errorf("missing homecoming chapters")
	}
	known[lockQuest] = true
	for _, q := range f.court.Dock.Homecoming {
		if q.Level != f.court.Dock.Level || known[q.ID] || q.After != after || q.Name == "" || q.Description == "" || q.Coda == "" || q.Objective == "" || q.Goal <= 0 || q.Gold < 0 || q.XP < 0 || q.Quality < 0 || q.Quality >= len(f.economy.Rarities) || f.place(q.NPC).Kind != "npc" || !f.validDestination(q) {
			return fmt.Errorf("invalid homecoming chapter %q", q.ID)
		}
		if q.Event != "" || q.Item == "" && (len(q.Witnesses) != q.Goal || q.To != q.Witnesses[0].NPC) || q.Item != "" && (len(q.Witnesses) > 0 || f.material(q.Item).ID == "") {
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

func (f *fieldSession) addHomecoming(book []questDef) []questDef {
	if !f.done(lockQuest) || f.Lock == nil {
		return book
	}
	for i, q := range f.court.Dock.Homecoming {
		if !f.done(q.After) {
			break
		}
		id := f.Lock.Captains[i]
		crew := f.court.Dock.Allies[id][f.Lock.Choices[i]]
		q.Coda += " " + f.hero(id).Name + " • " + crew[1] + " • " + f.wardAt(i).Name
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

func (f *fieldSession) paperBoats() int {
	if f.Lock == nil {
		return 0
	}
	n := 1
	for _, q := range f.court.Dock.Homecoming {
		if !f.done(q.ID) {
			break
		}
		n += 2
	}
	return n
}
