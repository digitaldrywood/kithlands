package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

func (l *workshopLesson) discoverySteps(f *fieldSession) []string {
	q := l.Quest
	var prior questDef
	if l.Discovery.Prior == f.leatherLesson.Quest.ID && l.Recipe == f.leatherLesson.Recipe {
		prior = f.leatherLesson.Quest
	} else if l.Discovery.OtherWard != "" {
		if l.Recipe == f.inkLesson.Recipe {
			prior = f.inkLesson.Quest
		}
	} else {
		for _, prev := range f.workshopLessons.Orders {
			if prev.Quest.ID == l.Discovery.Prior && prev.pattern.Profession == l.pattern.Profession {
				prior = prev.Quest
				break
			}
		}
	}
	if prior.ID == "" || prior.ID != l.Discovery.Prior || prior.Level >= q.Level {
		return nil
	}
	return []string{f.place(q.NPC).Name + " · " + q.PartyGuide, "First, " + prior.Name, fmt.Sprintf("Level %d · %s", q.Level, q.Name)}
}

func (f *fieldSession) bindWorkshopDiscovery(l *workshopLesson) error {
	d := l.Discovery
	steps := l.discoverySteps(f)
	i := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == d.Recipe })
	if len(steps) == 0 || i < 0 || d.Prior == l.Quest.ID || d.Wrong == "" || d.Retry == "" || l.Source == "" || l.Recovery != nil || l.Farm != nil || l.Quest.Benefit == "" {
		return fmt.Errorf("missing field discovery for %s", l.Quest.ID)
	}
	r := &f.economy.Recipes[i]
	m := f.material(r.Output)
	source := f.economy.Nodes[l.Source]
	reagent := f.economy.Specialties[source.Profession].Rare
	validEffect := m.RestoreMana > 0 && m.RestoreMana <= fieldMaxMana && m.Dispel == ""
	if d.OtherWard != "" || m.Dispel != "" {
		reagent = l.pattern.Output
		validEffect = slices.Contains(ailments[:], m.Dispel) && m.RestoreMana == 0
	}
	if r.teacher != nil || r.pattern != nil || r.Level <= l.pattern.Level || r.Profession != l.pattern.Profession || r.Station != l.pattern.Station {
		return fmt.Errorf("invalid discovery teacher for %s", r.ID)
	}
	if r.fittedOutput != nil {
		w := f.economy.Woodlot
		trade := f.economy.Specialties[w.Trade]
		carved := r.Profession == w.Trade && f.woodSource(source.Item) && r.fittedOutput.Slot == "neck" &&
			len(r.Needs) == 3 && r.Needs[trade.Rare] == 1 && r.Needs[trade.Find] == 1 && r.Needs[w.Yield] == 1
		cloth := f.studiesB.braid.Cloth
		woven := r.fittedOutput.Slot == "head" && len(r.Needs) == 2 && r.Needs[source.Item] == 1 && r.Needs[cloth] == 1 &&
			slices.Contains(f.school.Primary[r.Profession], source.Profession) && l.pattern.Output == f.economy.Specialties[source.Profession].Preparation &&
			slices.ContainsFunc(f.economy.Recipes, func(batch fieldRecipe) bool {
				return batch.Output == cloth && batch.Profession == r.Profession && batch.Level <= r.Level
			})
		harness := l.Recipe == f.leatherLesson.Recipe && d.Prior == f.leatherLesson.Quest.ID && l.Spare != "" &&
			f.woodSource(source.Item) && slices.Contains(f.school.Primary[r.Profession], w.Trade) && r.fittedOutput.Slot == "shoulders" &&
			len(r.Needs) == 3 && r.Needs[l.pattern.Output] == 1 && r.Needs[trade.Find] == 1 && r.Needs[w.Yield] == 1
		if !carved && !woven && !harness {
			return fmt.Errorf("invalid workshop fitting %s", r.ID)
		}
		if err := f.checkSmithFits(*r); err != nil {
			return err
		}
		r.Source = strings.Join(steps, " · ")
		r.teacher = l
		l.unlock = *r
		return nil
	}
	if len(r.Needs) != 2 || r.Needs[source.Item] != 1 || r.Needs[reagent] != 1 || !slices.Contains(f.school.Primary[r.Profession], source.Profession) {
		return fmt.Errorf("invalid discovery ingredients for %s", r.ID)
	}
	if m.Use == "" || !validEffect || m.Value <= 0 || m.Value >= f.material(reagent).Value+f.material(source.Item).Value || f.economy.Vendor[m.ID] != 0 {
		return fmt.Errorf("invalid discovery %s", r.ID)
	}
	r.Icon = m.Icon
	r.Source = strings.Join(steps, " · ")
	r.teacher = l
	l.unlock = *r
	return nil
}

func (f *fieldSession) instantSupplyBlock(m fieldItem) string {
	i := f.Leader
	switch {
	case i < 0 || i >= f.Progress.Size || f.departed() || f.Progress.HP[i] <= 0 || f.count(m.ID) < 1:
		return "Unavailable"
	case f.rider != "":
		return "Dismount first"
	case f.channeling(i) || f.gathering != "" || f.helping != "":
		return "Finish action"
	}
	return ""
}

func (f *fieldSession) draughtBlock(m fieldItem, potion fieldSkill) string {
	if blocked := f.instantSupplyBlock(m); blocked != "" {
		return blocked
	}
	switch {
	case potion.Cooldown <= 0:
		return "Unavailable"
	case f.Cooldowns[potion.ID] > 0:
		return fmt.Sprintf("Potion %.0fs", math.Ceil(f.Cooldowns[potion.ID]))
	case m.ID == rootRecipe:
		d := f.secondToll.coal.roots
		if f.cordialMana(m, false) < float64(d.Minimum) {
			return fmt.Sprintf(d.Low, d.Minimum)
		}
	case f.Mana[f.Leader] >= fieldMaxMana:
		return "Mana full"
	}
	return ""
}

func (f *fieldSession) drinkDraught(m fieldItem) {
	i := f.Leader
	potion := f.ability(f.tacticSkill("potion"))
	if blocked := f.draughtBlock(m, potion); blocked != "" {
		f.Progress.Message = blocked
		return
	}
	if !f.take(m.ID, 1) {
		return
	}
	if m.ID == rootRecipe {
		f.Progress.Message = fmt.Sprintf(f.secondToll.coal.roots.Used, f.cordialMana(m, true))
		f.startCooldown(potion)
		return
	}
	before := f.Mana[i]
	f.Mana[i] = min(fieldMaxMana, before+float64(m.RestoreMana))
	f.startCooldown(potion)
	f.Progress.Message = fmt.Sprintf("%s · +%.0f mana", m.Name, f.Mana[i]-before)
	f.events = append(f.events, fieldEvent{Kind: "ward", Actor: strconv.Itoa(i), Target: strconv.Itoa(i)})
	f.dirty = true
}
