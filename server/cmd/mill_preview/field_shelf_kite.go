package main

import (
	"fmt"
	"slices"
)

const (
	kiteFirst  = 17
	kiteMimic  = 18
	kiteHunt   = 20
	kiteBoss   = "shelf_ragged"
	kiteQuest  = "shelf_kite"
	kiteTrail  = "shelf:mirror"
	kiteActive = "shelf:kite"
)

type shelfKite struct {
	Slot, Gift    string
	Delay, Narrow float64
	Phases        []fieldPhase
	short         []fieldPhase
}

func (f *fieldSession) checkKite() error {
	d := &f.secondToll.shelf
	k := &d.Kite
	q := d.Jobs[kiteHunt].Quest
	if len(k.Phases) != 3 || k.Phases[1].Levy.Aim != "leader" || k.Phases[1].Levy.Mana <= 0 || len(d.Jobs[kiteMimic].Reverse) != 1 || k.Delay <= 0 || k.Narrow <= 0 || k.Narrow >= k.Phases[1].Radius || f.material(k.Gift).ID == "" || k.Slot == "" || q.Keepsake == nil || len(q.Keepsake.Affixes) != 2 || q.Quality <= 0 || q.Quality >= len(f.economy.Rarities) {
		return fmt.Errorf("missing kite lines")
	}
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == kiteBoss && p.Level == 20 && p.dist(f.place(d.Jobs[kiteHunt].Steps[1].Site).point) < 4
	}) {
		return fmt.Errorf("missing Ragged Kite")
	}
	t := huntTarget{ID: kiteBoss, Phases: k.Phases}
	if err := t.checkPhases(); err != nil {
		return err
	}
	for _, p := range k.Phases {
		if p.Levy.Warning == "" || p.Levy.Aim == "" || p.Impact <= 0 {
			return fmt.Errorf("missing kite warning")
		}
	}
	k.short = slices.Clone(k.Phases)
	k.short[1].Radius = k.Narrow
	k.Phases[2].Windup += k.Delay
	f.economy.Drops.QuestSlots[q.ID] = k.Slot
	return nil
}

func (f *fieldSession) kiteDormant(id string) bool { return id == kiteBoss && f.Marks[kiteActive] == 0 }
func (f *fieldSession) prepareKite() {
	if !f.kiteDormant(kiteBoss) {
		return
	}
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.ID != kiteBoss {
			continue
		}
		e.HP, e.Chasing, e.Returning = 0, false, false
		if f.Target == e.ID {
			f.Target = ""
		}
	}
}
func (f *fieldSession) kiteSnare(e *foeState) bool {
	phases := f.secondToll.shelf.Kite.Phases
	return e.ID == kiteBoss && len(phases) > 1 && e.Cast == phases[1].Name
}

func (f *fieldSession) kiteSpec(id string, s *foeSpec) {
	if id != kiteBoss {
		return
	}
	k := &f.secondToll.shelf.Kite
	s.Phases = k.Phases
	if f.Marks[kiteActive] == 2 {
		s.Phases = k.short
	}
}
func (f *fieldSession) kiteDrop(e *foeState, p *lootPile) {
	if e.ID != kiteBoss || f.Marks[kiteActive] == 0 {
		return
	}
	delete(f.Marks, kiteActive)
	d := &f.secondToll.shelf
	q := d.Jobs[kiteHunt].Quest
	if !f.done(q.ID) && f.progress(q) == 1 {
		f.questItem(q.Event, 1)
		p.Items = append(p.Items, f.lootMaterial(d.Kite.Gift, 2))
	}
}
