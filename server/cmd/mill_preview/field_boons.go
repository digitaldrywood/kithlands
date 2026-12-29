package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type boonCard struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Icon        string `json:"icon"`
	Source      string `json:"source"`
	Description string `json:"description"`
	Seconds     int    `json:"seconds"`
}

// Keep the old compact Boons list for deployed clients. The Party panel gets
// authoritative durations and descriptions, never client-side simulation.
func (f *fieldSession) boonCards() []boonCard {
	var cards []boonCard
	if p := f.Tide; p != nil {
		skill := f.rules.Ancestry[p.Hero]
		cards = append(cards, boonCard{skill.ID, skill.Name, skill.Icon, f.hero(p.Hero).Name, fmt.Sprintf("Heals living allies each second (%d base HP plus healing talents).", skill.Pulse), p.Ticks})
	}
	if i := f.roleIndex(healer); f.classEffect(i).Prevent > 0 {
		for _, id := range f.Lineup {
			if left := f.Cooldowns["intercede:"+id]; left > 0 {
				name := f.hero(f.Lineup[i]).Signature
				description := f.classEffect(i).protectionDescription()
				if !f.signatures() {
					a := f.rules.Apprentice["oath"]
					name = a.Name
					description = fmt.Sprintf("Reduces the next hit by %d%%.", a.Percent)
				}
				cards = append(cards, boonCard{"intercede:" + id, name, "ward", f.hero(id).Name, description, int(math.Ceil(left))})
			}
		}
	}
	if left, _ := f.roadBeat(); left > 0 {
		d := f.drills["song"]
		cards = append(cards, boonCard{roadSong, d.Name, "song", "Party", d.Description, int(math.Ceil(left))})
	}
	if f.Haste > 0 {
		cards = append(cards, boonCard{"haste", "Rallied", "rally", "Party", "Everyone recovers basic attacks 60% faster than the base rate.", int(math.Ceil(f.Haste))})
	}
	if d := f.drills["bloom"]; d != nil {
		for _, id := range f.Lineup[:f.Progress.Size] {
			if left := f.Cooldowns[greenKey+id]; left > 0 {
				cards = append(cards, boonCard{greenKey + id, d.Name, "bloom", f.hero(id).Name, d.Description, int(math.Ceil(left))})
			}
		}
	}
	if left := min(f.Shield, f.Cooldowns[cutGlass]); left > 0 {
		if d := f.drills["barrier"]; d != nil {
			cards = append(cards, boonCard{cutGlass, d.Name, "barrier", "Party", d.Description, int(math.Ceil(left))})
		}
	}
	if f.Shield > 0 {
		scope := "Front hero"
		if f.signatures() {
			scope = "Party"
		}
		cards = append(cards, boonCard{"shield", "Guarded", "ward", scope, "Incoming hits deal a quarter of their usual damage after armor, with a minimum of 1.", int(math.Ceil(f.Shield))})
	}
	for key, due := range f.Buffs {
		if due <= f.Elapsed {
			continue
		}
		effect, ok := f.economy.Effects[key]
		if !ok {
			continue
		}
		if effect.RecoveryPercent > 0 && f.MealPulses > 0 {
			desc := fmt.Sprintf("The next %d recovery ticks outside combat restore an extra %d%% max health to injured allies.", f.MealPulses, effect.RecoveryPercent)
			cards = append(cards, boonCard{key, key, "food", "Cooking · Bags", desc, int(math.Ceil(due - f.Elapsed))})
			continue
		}
		for _, r := range f.economy.Recipes {
			if r.Output != key {
				continue
			}
			source := r.Profession + " · " + f.economy.Stations[r.Station]
			if r.Provision {
				source = "Travel meal · Bags"
			}
			desc := "Party gains " + (gearStats{effect.Power, effect.Armor, effect.Mana}).label() + "."
			if effect.Mana > 0 {
				desc += " Mana returns each second."
			}
			if r.Provision {
				desc += " Serving another travel meal replaces this one."
			}
			cards = append(cards, boonCard{r.ID, key, r.Icon, source, desc, int(math.Ceil(due - f.Elapsed))})
			break
		}
	}
	for key, left := range f.Cooldowns {
		if left <= 0 {
			continue
		}
		if id, ok := strings.CutPrefix(key, salveKey); ok && slices.Contains(f.Lineup[:f.Progress.Size], id) {
			l := &f.herbLesson.Salve
			m := f.material(l.pattern.Output)
			cards = append(cards, boonCard{key, m.Name, m.Icon, l.pattern.Profession + " · " + f.hero(id).Name, l.Guard, int(math.Ceil(left))})
			continue
		}
		target, class, caster := blessingIDs(key)
		if target == "" || !slices.Contains(f.Lineup[:f.Progress.Size], target) {
			continue
		}
		if b, ok := f.blessings[class]; ok {
			cards = append(cards, boonCard{key, b.Name, b.Icon, f.blessingSource(caster, target), b.gearStats.label(), int(math.Ceil(left))})
		}
	}
	slices.SortFunc(cards, func(a, b boonCard) int { return cmp.Compare(a.Name, b.Name) })
	if g := f.rescue.Reward; f.count(g.ID) > 0 {
		cards = append(cards, boonCard{g.ID, g.Name, g.Icon, "Confluence", fmt.Sprintf("The party recovers %d extra mana each second while carrying %s.", 1, g.Name), 0})
	}
	return cards
}

type blessingDef struct {
	Dispels []string
	gearStats
	Name, Icon, Family   string
	level, cost, seconds int
	recovery             float64
	description          string
}

type blessingAction struct {
	boonCard
	Command string `json:"command"`
	Reason  string `json:"reason,omitempty"`
}

func (f *fieldSession) initBlessings(dir string) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_blessings.json"))
	if err != nil {
		return err
	}
	var table struct {
		Level, Cost, Seconds int
		Recovery             float64
		Afflictions          map[string]string
		Classes              map[string]blessingDef
	}
	if err := json.Unmarshal(raw, &table); err != nil {
		return err
	}
	classes := careerCards(f.heroes)
	if table.Level < 1 || table.Cost < 1 || table.Cost > fieldMaxMana || table.Seconds < 60 || table.Seconds%60 != 0 || table.Recovery <= 0 || len(table.Classes) != len(classes) {
		return fmt.Errorf("invalid blessing rules")
	}
	for kind, status := range table.Afflictions {
		if _, ok := f.rules.Foes[kind]; !ok || !slices.Contains(ailments[:], status) {
			return fmt.Errorf("invalid affliction for %q", kind)
		}
	}
	f.afflictions = table.Afflictions
	for id := range classes {
		for _, status := range table.Classes[id].Dispels {
			if !slices.Contains(ailments[:], status) {
				return fmt.Errorf("invalid dispel for %q", id)
			}
		}
		b := table.Classes[id]
		if b.Name == "" || b.Icon == "" || b.Family == "" || b.Power < 0 || b.Armor < 0 || b.Mana < 0 || b.gearStats == (gearStats{}) {
			return fmt.Errorf("invalid blessing for %q", id)
		}
		b.level, b.cost, b.seconds, b.recovery = table.Level, table.Cost, table.Seconds, table.Recovery
		b.description = fmt.Sprintf("%s for %d min · %d mana · Replaces other %s blessings.", b.gearStats.label(), b.seconds/60, b.cost, b.Family)
		table.Classes[id] = b
	}
	f.blessings = table.Classes
	return nil
}

func blessingIDs(key string) (target, class, caster string) {
	rest, ok := strings.CutPrefix(key, "blessing:")
	if !ok {
		return
	}
	target, rest, _ = strings.Cut(rest, ":")
	class, caster, _ = strings.Cut(rest, ":")
	return
}

func (f *fieldSession) blessingBonus(id string) (power, armor, mana int) {
	if id == "" {
		return
	}
	for key, left := range f.Cooldowns {
		if left <= 0 {
			continue
		}
		target, class, _ := blessingIDs(key)
		if target == id {
			b := f.blessings[class]
			power += b.Power
			armor += b.Armor
			mana += b.Mana
		}
	}
	return
}

func (f *fieldSession) blessingSource(caster, target string) string {
	name := f.hero(caster).Name
	if caster == target {
		return name + " · Self"
	}
	return name + " → " + f.hero(target).Name
}

func (f *fieldSession) blessingAction(i, j int) blessingAction {
	caster, target := f.Lineup[i], f.Lineup[j]
	h := f.hero(caster)
	b := f.blessings[h.ClassID]
	cmd := "blessing:" + caster + ":" + target
	seconds := -1
	if left := f.Cooldowns["blessing:"+target+":"+h.ClassID+":"+caster]; left > 0 {
		seconds = int(math.Ceil(left))
	}
	action := blessingAction{boonCard: boonCard{cmd, b.Name, b.Icon, f.blessingSource(caster, target), b.description, seconds}, Command: cmd}
	switch {
	case b.Name == "":
		action.Reason = "No blessing available."
	case f.heroLevel(caster) < b.level:
		action.Reason = fmt.Sprintf("%s learns this at level %d.", h.Name, b.level)
	case f.departed() || f.Progress.HP[i] <= 0 || f.Progress.HP[j] <= 0:
		action.Reason = "Both heroes must be alive."
	case f.channeling(i) || i == f.Leader && (f.gathering != "" || f.helping != ""):
		action.Reason = h.Name + " is busy."
	case f.Cooldowns["recovery:"+caster] > 0:
		action.Reason = fmt.Sprintf("Ready in %.1fs", math.Ceil(f.Cooldowns["recovery:"+caster]*10)/10)
	case f.Mana[i] < float64(b.cost):
		action.Reason = h.Name + " needs more mana."
	case !f.aidVisible(i, j):
		action.Reason = h.Name + " needs a clear line to " + f.hero(target).Name + "."
	}
	return action
}

func (f *fieldSession) blessingActions() []blessingAction {
	n := f.Progress.Size
	actions := make([]blessingAction, 0, n*n)
	for i := range n {
		for j := range n {
			actions = append(actions, f.blessingAction(i, j))
		}
	}
	return actions
}

func (f *fieldSession) castBlessing(arg string) {
	caster, target, _ := strings.Cut(arg, ":")
	party := f.Lineup[:f.Progress.Size]
	i, j := slices.Index(party, caster), slices.Index(party, target)
	if i < 0 || j < 0 || caster == "" || target == "" {
		f.Progress.Message = "Choose two active heroes or cast on yourself."
		return
	}
	a := f.blessingAction(i, j)
	if a.Reason != "" {
		f.Progress.Message = a.Reason
		return
	}
	f.applyBlessing(i, j)
	f.Progress.Message = a.Name + " · " + f.hero(target).Name
}

func (f *fieldSession) applyBlessing(i, j int) {
	caster, target := f.Lineup[i], f.Lineup[j]
	class := f.hero(caster).ClassID
	b := f.blessings[class]
	for key := range f.Cooldowns {
		recipient, oldClass, _ := blessingIDs(key)
		if recipient == target && f.blessings[oldClass].Family == b.Family {
			delete(f.Cooldowns, key)
		}
	}
	f.spendMana(i, float64(b.cost))
	f.Cooldowns["recovery:"+caster] = b.recovery
	f.Cooldowns["blessing:"+target+":"+class+":"+caster] = float64(b.seconds)
	f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(i), Target: strconv.Itoa(j), Kind: "ward"})
	f.dirty = true
}

func (f *fieldSession) hasBlessing(target, family string) bool {
	for key, left := range f.Cooldowns {
		if left > 0 {
			recipient, class, _ := blessingIDs(key)
			if recipient == target && f.blessings[class].Family == family {
				return true
			}
		}
	}
	return false
}

func (f *fieldSession) maintainBlessings() {
	if len(f.Profiles) == 0 || f.departed() || f.ReturningGrace > 0 || f.rider != "" || f.drillSeed != nil {
		return
	}
	for i, caster := range f.Lineup[:f.Progress.Size] {
		pair := f.Profiles[caster]
		if !pair.Normal.Rebuff && !pair.Boss.Rebuff || f.Progress.HP[i] <= 0 || f.Cooldowns["recovery:"+caster] > 0 {
			continue
		}
		b, ok := f.blessings[f.hero(caster).ClassID]
		if !ok || f.heroLevel(caster) < b.level {
			continue
		}
		for j, target := range f.Lineup[:f.Progress.Size] {
			if f.Progress.HP[j] <= 0 || f.Members[i].dist(f.Members[j]) > formationTether || f.hasBlessing(target, b.Family) {
				continue
			}
			p, active := f.activeProfile(i)
			if !active || !p.Rebuff || f.Mana[i] < float64(b.cost+p.Mana) || f.holdingCooldowns(p, false) {
				break
			}
			if f.blessingAction(i, j).Reason != "" {
				continue
			}
			if f.roleOrder(f.Company[i].Role) == healer && (f.decisions[i] == "Healing" || f.triageBelow(i, healThreshold(p, f.inBattle())) >= 0) {
				break
			}
			for k := range f.Foes {
				if f.threatensParty(&f.Foes[k]) {
					return
				}
			}
			f.applyBlessing(i, j)
			break
		}
	}
}
