package main

import (
	"fmt"
	"strconv"
)

func (t treatment) trinketText() string {
	switch t.Trigger {
	case "dodge":
		return "Leave a ring you started inside"
	case "block":
		return "Take a ring hit while guarded"
	}
	if t.Mend > 0 {
		return fmt.Sprintf("Heal the ally in sight missing the most HP (up to %d)", t.Mend)
	}
	if t.Recharge > 0 {
		return fmt.Sprintf("Cut your primary skill cooldown by %gs", t.Recharge)
	}
	return ""
}

func (t treatment) quoteLabel(g fieldItem) string {
	if g.Slot == "charm" {
		if text := t.trinketText(); text != "" {
			return t.label() + " · " + text
		}
	}
	return t.label()
}

func (f *fieldSession) trinketPair(g fieldItem) (trigger, benefit treatment) {
	r := &f.economy.Artifice
	for _, s := range r.Stations {
		if t := r.Enchant[s]; t.Name == g.Enchant {
			trigger = t
		}
		if t := r.Socket[s]; t.Name == g.Gem {
			benefit = t
		}
	}
	return
}

func (f *fieldSession) charmEffect(g fieldItem) string {
	if g.Slot != "charm" || g.Enchant == "" || g.Gem == "" {
		return ""
	}
	trigger, gem := f.trinketPair(g)
	var when string
	switch trigger.Trigger {
	case "block":
		when = "on guarded hit"
	case "dodge":
		when = "on dodge"
	default:
		return ""
	}
	if gem.Mend > 0 {
		return fmt.Sprintf("Ally heal up to %d HP %s", gem.Mend, when)
	}
	if gem.Recharge > 0 {
		return fmt.Sprintf("%gs primary cooldown reduction %s", gem.Recharge, when)
	}
	return ""
}

func (f *fieldSession) trinketDetail(g fieldItem) string {
	trigger, benefit := f.trinketPair(g)
	switch {
	case trigger.Name == "" && benefit.Name == "":
		return "Combine a socket and enchantment for a combat effect."
	case trigger.Name == "":
		return benefit.trinketText() + " · Enchant to choose when."
	case benefit.Name == "":
		return trigger.trinketText() + " · Add a gem to choose the effect."
	}
	return trigger.trinketText() + "\n" + benefit.trinketText()
}

// Resolve after everyone in the ring has taken damage. A trinket cannot
// save its wearer from a lethal hit, resurrect a friend or pay out twice.
func (f *fieldSession) triggerTrinkets(dodged, blocked uint8) {
	for i := range f.Progress.Size {
		if (dodged|blocked)&(1<<i) == 0 || f.Progress.HP[i] <= 0 {
			continue
		}
		if benefit := f.triggeredTrinket(i, dodged, blocked); f.applyTrinket(i, benefit) {
			member := strconv.Itoa(i)
			f.events = append(f.events, fieldEvent{Actor: member, Target: member, Kind: "technique", Label: benefit.Name})
		}
	}
}

func (f *fieldSession) triggeredTrinket(i int, dodged, blocked uint8) treatment {
	for _, g := range f.Equipment {
		if g.Slot != "charm" || !g.Equipped || g.OwnerID != f.Lineup[i] {
			continue
		}
		trigger, benefit := f.trinketPair(g)
		if trigger.Trigger == "dodge" && dodged&(1<<i) != 0 || trigger.Trigger == "block" && blocked&(1<<i) != 0 {
			return benefit
		}
		break
	}
	return treatment{}
}

func (f *fieldSession) applyTrinket(i int, gem treatment) bool {
	if gem.Mend > 0 {
		target := f.visiblePatient(i, 0)
		return target >= 0 && f.techniqueHeal(i, target, gem.Mend)
	}
	if gem.Recharge > 0 {
		for _, s := range f.rules.Skills {
			if _, primary := f.rules.BasicSkills[s.ID]; primary && f.roleIndex(s.Owner) == i {
				return f.techniqueRecharge(s.ID, gem.Recharge)
			}
		}
	}
	return false
}
