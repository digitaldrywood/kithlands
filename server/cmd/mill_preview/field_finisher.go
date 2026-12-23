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
			switch skill.Effect {
			case "recover", "retort", "breach", "shelter", "chorus", "echo", "well", "bulwark":
			default:
				return fmt.Errorf("unknown final talent effect %s", skill.Effect)
			}
			percentage := skill.Effect == "recover" || skill.Effect == "shelter" || skill.Effect == "echo"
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
			if skill.apply(f, i, target, profile) {
				name := b.Classes[h.ClassID].tree[node].Name
				f.events = append(f.events, fieldEvent{Actor: actor, Target: actor, Kind: "technique", Label: name, Finisher: skill.Effect})
			}
			return
		}
	}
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
		return f.refillLowest(actor, v)
	case "bulwark":
		return f.techniqueRecharge("guard", v)
	case "echo":
		if target == nil || target.HP <= 0 {
			return false
		}
		base := f.signatureBase(actor, target)
		return f.specialtyStrike(actor, target, profile, finisherDamage, base, v, "") > 0
	case "well", "breach":
		changed := false
		for i := range f.Progress.Size {
			if f.Progress.HP[i] <= 0 {
				continue
			}
			if k.Effect == "well" {
				if i != actor && f.Mana[i] < 100 {
					f.Mana[i] = min(100, f.Mana[i]+v)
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
