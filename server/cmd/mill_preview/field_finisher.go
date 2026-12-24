package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type finisher struct {
	Effect, Detail string
	Value          float64
}

func (b *talentBook) loadFinishers(dir string) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_finisher.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(raw, &b.Finishers); err != nil {
		return err
	}
	if len(b.Finishers) != len(b.Classes) {
		return fmt.Errorf("invalid final talent class count")
	}
	for id, class := range b.Classes {
		list := b.Finishers[id]
		if len(list) != len(class.Branches) {
			return fmt.Errorf("invalid final talents for %s", id)
		}
		seen := map[string]bool{}
		for i, skill := range list {
			percentage := false
			switch skill.Effect {
			case "recover", "shelter", "chorus", "echo", "well":
				percentage = true
			case "retort", "breach", "bulwark":
			default:
				return fmt.Errorf("unknown final talent effect %s", skill.Effect)
			}
			if seen[skill.Effect] || skill.Value <= 0 || skill.Value > 100 || strings.Count(skill.Detail, "#") != 1 ||
				percentage != strings.Contains(skill.Detail, "#%") || percentage && skill.Value > 1 {
				return fmt.Errorf("invalid final talent in %s tree %d", id, i)
			}
			seen[skill.Effect] = true
			list[i].Detail = strings.ReplaceAll(skill.Detail, "#", specialtyNumber(skill.Value, percentage))
		}
	}
	return nil
}

func (f *fieldSession) triggerFinisher(id string, impacts []fieldEvent, target *foeState, profile *tacticProfile) {
	if !f.signatures() {
		return
	}
	var i int
	switch id {
	case "slash":
		i = tank
	case "spark":
		i = striker
	case "mend":
		i = healer
	default:
		return
	}
	hero := f.Lineup[i]
	track := f.Masteries[hero]
	if track.Training == 0 || f.Progress.HP[i] <= 0 || i == healer && !f.inBattle() {
		return
	}
	b := f.rules.Mastery.Trees
	h := f.hero(hero)
	slot := b.Classes[h.Trait].Slot
	actor := strconv.Itoa(i)
	for tree, skill := range b.Finishers[h.ClassID] {
		node := talentIndex(tree, finisherLocal)
		if track.talentRank(slot, node) == 0 {
			continue
		}
		for _, ev := range impacts {
			if ev.Actor != actor || ev.Kind != id || ev.Amount == 0 || ev.Passive {
				continue
			}
			if recipients, applied := skill.applyWithRecipients(f, i, target, profile); applied {
				name := b.Classes[h.ClassID].tree[node].Name
				f.events = append(f.events, fieldEvent{
					Actor: actor, Target: actor, Kind: "technique", Label: name,
					Finisher: skill.Effect, Recipients: recipients,
				})
			}
			return
		}
	}
}

func (k finisher) applyWithRecipients(f *fieldSession, actor int, target *foeState, profile *tacticProfile) (uint8, bool) {
	hp, mana, attack := f.Progress.HP, f.Mana, f.Attack
	if !k.apply(f, actor, target, profile) {
		return 0, false
	}
	var recipients uint8
	for i := range f.Progress.Size {
		var benefited bool
		switch k.Effect {
		case "recover", "shelter":
			benefited = f.Progress.HP[i] > hp[i]
		case "chorus", "well":
			benefited = f.Mana[i] > mana[i]
		case "breach":
			benefited = f.Attack[i] < attack[i]
		}
		if benefited {
			recipients |= 1 << i
		}
	}
	return recipients, true
}

func (k finisher) apply(f *fieldSession, actor int, target *foeState, profile *tacticProfile) bool {
	v := k.Value
	switch k.Effect {
	case "recover":
		return f.giftHealth(actor, actor, finisherHealing, v)
	case "retort":
		return f.techniqueRecharge("interrupt", v)
	case "shelter":
		return f.giftHealth(actor, f.woundedCompanion(actor), finisherHealing, v)
	case "chorus":
		return f.refillLowest(actor, fieldMaxMana*v)
	case "bulwark":
		return f.techniqueRecharge("guard", v)
	case "echo":
		if target == nil || target.HP <= 0 {
			return false
		}
		base := f.signatureBase(actor)
		return f.specialtyStrike(actor, target, profile, finisherDamage, base, v, "") > 0
	case "well", "breach":
		changed := false
		for i := range f.Progress.Size {
			if f.Progress.HP[i] <= 0 {
				continue
			}
			if k.Effect == "well" {
				if i != actor && f.Mana[i] < fieldMaxMana {
					f.Mana[i] = min(fieldMaxMana, f.Mana[i]+fieldMaxMana*v)
					changed = true
				}
			} else if f.Attack[i] > 0 {
				f.Attack[i] = max(0, f.Attack[i]-v)
				changed = true
			}
		}
		return changed
	}
	return false
}
