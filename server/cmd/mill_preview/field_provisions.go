package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// Packed food is a single company slot. Its satchel row is a projection, so
// it cannot be counted twice, sold as a commodity or consumed by a recipe.
func (f *fieldSession) packedMealCard(v *fieldFrame) {
	f.roadSupperCard(v)
	r, ok := f.economy.Provisions[f.PackedMeal]
	if !ok {
		return
	}
	effect := f.economy.Effects[r.Output]
	stats := gearStats{effect.Power, effect.Armor, effect.Mana}
	desc := fmt.Sprintf("Travel meal · Serve once between fights. Party gains %s for %.0f seconds. Frees the meal slot.", stats.label(), f.boonDuration(r.Profession, effect))
	for _, old := range f.economy.Provisions {
		if due := f.Buffs[old.Output]; due > f.Elapsed {
			desc += fmt.Sprintf(" Replaces %s (%.0fs left).", old.Name, due-f.Elapsed)
		}
	}
	v.Inventory = append(v.Inventory, fieldItem{ID: r.ID, Serve: "serve:" + r.ID, Name: r.Name, Description: desc, Icon: f.economy.Icons[r.Profession], Rarity: "rare", Quantity: 1})
}

func (f *fieldSession) serveMeal(id string) {
	if f.Marks[roadSupper] == 1 && id == f.supperTicket() {
		f.shareSupper(id)
		return
	}
	r, ok := f.economy.Provisions[id]
	if !ok || id != f.PackedMeal {
		f.Progress.Message = "Check your packed meal."
		return
	}
	for _, other := range f.economy.Provisions {
		delete(f.Buffs, other.Output)
	}
	duration := f.boonDuration(r.Profession, f.economy.Effects[r.Output])
	f.Buffs[r.Output] = f.Elapsed + duration
	f.PackedMeal = ""
	f.Progress.Message = fmt.Sprintf("Served %s · Party fed for %.0fs", r.Name, duration)
	f.dirty = true
	f.tradeEvent("craft")
}

type supplyTarget struct {
	Hero  string `json:"hero"`
	Block string `json:"block,omitempty"`
}
type supplyTargets []supplyTarget

func (f *fieldSession) shareableSupply(m fieldItem) bool {
	return (m.Use == "Eat" || m.Use == "Drink" || m.Use == "Bandage") && m.RestoreMana == 0 && m.Dispel == "" && f.rules.Supplies[m.ID].Seconds > 0
}

func (f *fieldSession) supplyTargets(m fieldItem) *supplyTargets {
	if f.Progress.Size < 2 || !f.shareableSupply(m) || m.Use != "Bandage" && f.inBattle() {
		return nil
	}
	var targets supplyTargets
	for i, hero := range f.Lineup[:f.Progress.Size] {
		if i == f.Leader || f.Progress.HP[i] <= 0 {
			continue
		}
		if m.Use == "Drink" {
			if f.Mana[i] >= fieldMaxMana {
				continue
			}
		} else if f.Progress.HP[i] >= f.member(f.Progress, i).MaxHP {
			continue
		}
		target := supplyTarget{Hero: hero, Block: f.shareBlock(m, i)}
		targets = append(targets, target)
	}
	if len(targets) == 0 {
		return nil
	}
	return &targets
}

func (f *fieldSession) supplyNear(i int) bool {
	return f.anchor().dist(f.Members[i]) <= f.rules.SupplyReach && f.mesh.clear(f.anchor(), f.Members[i])
}

func (f *fieldSession) shareBlock(m fieldItem, i int) string {
	if !f.supplyNear(i) {
		return fmt.Sprintf("Within %.0f m · clear path", f.rules.SupplyReach)
	}
	if m.Use == "Bandage" {
		return f.bandageBlock(m.ID, f.Lineup[i])
	}
	return ""
}

func (a *supplyUse) beneficiary() string {
	if a.recipient != "" {
		return a.recipient
	}
	return a.hero
}

type savedSupply struct {
	Recipient string `json:"recipient,omitempty"`
	Patient   bool   `json:"patient,omitempty"`
	ID, Hero  string
	Origin    point
	Remaining float64
	Duration  float64 `json:"duration,omitempty"`
}

func (f *fieldSession) resumeSupply() {
	a := f.RecoveryUse
	f.RecoveryUse = nil
	if a == nil || f.creating || f.Progress.Size == 0 || a.Hero != f.Lineup[f.Leader] || f.Progress.HP[f.Leader] <= 0 || f.anchor().dist(a.Origin) > .01 {
		return
	}
	rule, ok := f.rules.Supplies[a.ID]
	duration := float64(rule.Seconds)
	if old := float64(rule.LegacySeconds); old > 0 && (a.Duration == 0 || a.Duration == old) {
		duration = old
	}
	if quick := f.leatherLesson.Sling.timing(a.ID); quick > 0 && a.Duration == quick {
		duration = quick
	}
	if !ok || a.Remaining <= 0 || a.Remaining > duration {
		return
	}
	item := f.material(a.ID)
	if item.Use != "Eat" && item.Use != "Drink" && item.Use != "Bandage" {
		return
	}
	if a.Patient {
		if f.linenPatient(a.ID) {
			item.Name = f.secondToll.shoals.linen.Cast
		} else if f.stitchPatient(a.ID) {
			item.Name = f.secondToll.works.rescue.Cast
		} else if f.reefPatient(a.ID) {
			item.Name = f.secondToll.shoals.Relief.Cast
		} else if _, patient, ok := f.hayloftPatient(); ok && a.ID == patient.Item {
			item.Name = patient.Cast
		} else if a.ID == f.studiesB.aid.pattern.Output {
			item.Name = f.studiesB.aid.Cast
		} else {
			return
		}
	}
	if a.Recipient != "" {
		i := slices.Index(f.Lineup[:f.Progress.Size], a.Recipient)
		if i < 0 || i == f.Leader || f.Progress.HP[i] <= 0 || !f.shareableSupply(item) || a.Patient {
			return
		}
		item.Name = f.hero(a.Recipient).Name + " · " + item.Name
	}
	f.supply = supplyUse{recipient: a.Recipient, patient: a.Patient, fieldCast: fieldCast{Cast: item.Name, Remaining: a.Remaining, Duration: duration}, id: a.ID, hero: a.Hero, use: item.Use, origin: a.Origin, ticks: int(duration - a.Remaining + 1e-7)}
}

type supplyUse struct {
	recipient string
	patient   bool
	fieldCast
	id, hero, use string
	origin        point
	ticks         int
}

func (f *fieldSession) stopSupply() {
	f.Progress.Message = f.supply.Cast + " interrupted."
	f.supply = supplyUse{}
}

func (f *fieldSession) clearFoodBuffs() {
	f.MealPulses = 0
	for _, recipe := range f.economy.Recipes {
		if recipe.Profession == "Cooking" && !recipe.Provision {
			delete(f.Buffs, recipe.Output)
		}
	}
	for _, rule := range f.rules.Supplies {
		if rule.Buff != "" {
			delete(f.Buffs, rule.Buff)
		}
	}
}

func (f *fieldSession) recoverBetweenFights() {
	meal, percent := "", 0
	if f.MealPulses > 0 && !f.inBattle() {
		for key, due := range f.Buffs {
			if e := f.economy.Effects[key]; due > f.Elapsed && e.RecoveryPercent > 0 {
				meal, percent = key, e.RecoveryPercent
				break
			}
		}
		if meal == "" {
			f.MealPulses = 0
		}
	}
	used := false
	upperRoad := f.onUpperRoad()
	for i := range f.Progress.Size {
		if f.supply.Cast != "" && f.Lineup[i] == f.supply.beneficiary() || f.Progress.HP[i] <= 0 {
			continue
		}
		hp := f.member(f.Progress, i).MaxHP
		if f.Progress.HP[i] >= hp {
			continue
		}
		base := 2
		if upperRoad {
			base = min(base, max(0, hp*f.rules.RoadRecovery.Health/100-f.Progress.HP[i]))
		}
		bonus := (hp*percent + 50) / 100
		used = used || bonus > 0 && hp-f.Progress.HP[i] > base
		if base+bonus > 0 {
			f.restoreHealth(i, i, base+bonus, true, "")
		}
	}
	if used {
		f.MealPulses--
		if f.MealPulses == 0 {
			delete(f.Buffs, meal)
		}
		f.dirty = true
	}
}

func (f *fieldSession) bandageRequirement(id string) int {
	for _, recipe := range f.economy.Recipes {
		if recipe.Profession == "First Aid" && recipe.Output == id {
			return secondaryRequirement(recipe.Level)
		}
	}
	return 0
}

func (f *fieldSession) bandageSeconds(hero string) int {
	return int(math.Ceil(f.Cooldowns["bandage:"+hero] - 1e-7))
}

func (f *fieldSession) bandageHint(id string) string {
	return f.bandageBlock(id, f.Lineup[f.Leader])
}

func (f *fieldSession) bandageBlock(id, hero string) string {
	required := f.bandageRequirement(id)
	if required == 0 {
		return ""
	}
	if skill := f.secondarySkill("First Aid"); skill < required {
		return fmt.Sprintf("First Aid skill %d/%d", skill, required)
	}
	if left := f.bandageSeconds(hero); left > 0 {
		return fmt.Sprintf("Recently bandaged · %ds left", left)
	}
	return ""
}

func (f *fieldSession) startSupply(id string) {
	item, pair, shared := strings.Cut(id, ":")
	i := f.Leader
	recipient := ""
	if shared {
		giver, target, ok := strings.Cut(pair, ":")
		i = slices.Index(f.Lineup[:f.Progress.Size], target)
		m := f.material(item)
		if !ok || target == "" || giver != f.Lineup[f.Leader] || i < 0 || i == f.Leader || f.Progress.HP[f.Leader] <= 0 || f.channeling(f.Leader) || f.departed() || !f.shareableSupply(m) {
			return
		}
		if reason := f.shareBlock(m, i); reason != "" {
			f.Progress.Message = reason
			return
		}
		recipient = target
		id = item
	}

	if f.useAntitoxin(id) {
		return
	}
	rule, ok := f.rules.Supplies[id]
	m := f.material(id)
	if id != "" && id == f.herbLesson.Salve.pattern.Output {
		f.rubSalve(m)
		return
	}
	if m.Dispel != "" {
		f.breakSeal(m)
		return
	}
	if m.RestoreMana > 0 {
		f.drinkDraught(m)
		return
	}
	key := "bandage:" + f.Lineup[i]
	required := 0
	if m.Use == "Bandage" {
		required = f.bandageRequirement(id)
	}
	switch {
	case !ok || rule.Seconds <= 0 || f.count(id) < 1 || (m.Use != "Eat" && m.Use != "Drink" && m.Use != "Bandage") || (m.Use == "Bandage" && required == 0):
		f.Progress.Message = "Check your bags."
	case f.rider != "" || f.channeling(i) || f.direction != (point{}) || len(f.path) > 0 || f.Progress.HP[i] <= 0 || f.gathering != "" || f.helping != "":
		f.Progress.Message = "Stand still and dismount first."
	case required > 0 && required > f.secondarySkill("First Aid"):
		f.Progress.Message = fmt.Sprintf("%s requires First Aid %d.", m.Name, required)
	case m.Use != "Bandage" && f.inBattle():
		f.Progress.Message = "Finish the fight first."
	case m.Use == "Bandage" && f.bandageSeconds(f.Lineup[i]) > 0:
		f.Progress.Message = f.bandageBlock(id, f.Lineup[i])
	case m.Use == "Drink" && f.Mana[i] >= fieldMaxMana:
		f.Progress.Message = "Mana is full."
	case m.Use != "Drink" && f.Progress.HP[i] >= f.member(f.Progress, i).MaxHP && rule.Buff == "" && (rule.ManaPercent == 0 || f.Mana[i] >= fieldMaxMana):
		f.Progress.Message = "Health is full."
	default:
		if !f.take(id, 1) {
			return
		}
		if m.Use == "Bandage" {
			f.Cooldowns[key] = float64(rule.Cooldown)
		}
		duration := float64(rule.Seconds)
		if quick := f.leatherLesson.Sling.timing(id); quick > 0 && f.wearingSling() {
			duration = quick
		}
		if shared {
			m.Name = f.hero(recipient).Name + " · " + m.Name
		}
		f.supply = supplyUse{recipient: recipient, fieldCast: fieldCast{m.Name, duration, duration}, hero: f.Lineup[f.Leader], id: id, use: m.Use, origin: f.anchor()}
		f.Progress.Message = m.Name + " · Stay still"
		f.dirty = true
	}
}

func (f *fieldSession) advanceSupply(dt float64) {
	a := &f.supply
	i := f.Leader
	rule := f.rules.Supplies[a.id]
	if f.departed() || a.hero != f.Lineup[i] || f.Progress.HP[i] <= 0 || f.anchor().dist(a.origin) > .01 || f.rider != "" || a.use != "Bandage" && f.inBattle() {
		f.stopSupply()
		return
	}
	if a.recipient != "" {
		i = slices.Index(f.Lineup[:f.Progress.Size], a.recipient)
		if i < 0 || f.Progress.HP[i] <= 0 || a.use == "Bandage" && !f.supplyNear(i) {
			f.stopSupply()
			return
		}
	}
	a.Remaining = max(0, a.Remaining-dt)
	if a.patient {
		if a.Remaining == 0 {
			f.finishDressing()
		}
		return
	}
	seconds := int(a.Duration)
	ticks := min(seconds, int(a.Duration-a.Remaining+1e-7))
	if ticks > a.ticks {
		mana := rule.ManaPercent
		if a.use == "Drink" {
			mana = rule.Percent
		} else {
			total := (f.member(f.Progress, i).MaxHP*rule.Percent + 50) / 100
			f.restoreHealth(f.Leader, i, total*ticks/seconds-total*a.ticks/seconds, true, "")
		}
		if mana > 0 {
			f.Mana[i] = min(fieldMaxMana, f.Mana[i]+float64(ticks-a.ticks)*fieldMaxMana*float64(mana)/(100*a.Duration))
		}
		a.ticks = ticks
		f.dirty = true
	}
	fullMana := f.Mana[i] >= fieldMaxMana
	finishedDrink := a.use == "Drink" && fullMana
	finishedMeal := a.use == "Eat" && rule.Buff == "" && (rule.ManaPercent == 0 || fullMana) && f.Progress.HP[i] >= f.member(f.Progress, i).MaxHP
	if ticks == seconds || finishedDrink || finishedMeal {
		if effect, ok := f.economy.Effects[rule.Buff]; ok && a.use == "Eat" {
			f.clearFoodBuffs()
			f.MealPulses = effect.Pulses
			f.Buffs[rule.Buff] = f.Elapsed + f.boonDuration("Cooking", effect)
		}
		f.Progress.Message = a.Cast + " finished."
		if a.recipient == "" {
			f.supplyLessonUse(a.id)
		}
		f.supply = supplyUse{}
		f.dirty = true
	}
}
