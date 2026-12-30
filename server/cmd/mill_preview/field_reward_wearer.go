package main

import (
	"fmt"
	"slices"
	"strings"
)

func (f *fieldSession) canFitKeepsake(q questDef, hero string) bool {
	if hero == "" || q.Companion != "" || q.Refit != nil || q.Keepsake == nil || len(q.Keepsake.Affixes) < 2 || f.questQuality(q) <= 0 {
		return false
	}
	for _, id := range f.Lineup[:f.Progress.Size] {
		if hero == id {
			q.Companion = id
			g := f.keepsakeGear(q, q.Keepsake.Affixes[0])
			return g.TemplateID != "" && f.wearer(g) == id && f.proficiency(f.hero(id), g) == ""
		}
	}
	return false
}

func (f *fieldSession) keepsakeFit(q questDef, m questMeeting) (questDef, string) {
	if m.selected == q.ID && m.host == q.NPC && f.canFitKeepsake(q, m.fitHero) {
		q.Companion = m.fitHero
		return q, "fit:" + m.fitHero + ":"
	}
	return q, ""
}

func (f *fieldSession) fittingImpact(hero fieldHero, kit gearLoadout, change *gearChange) string {
	slot := slices.Index(f.Lineup[:f.Progress.Size], hero.ID)
	if slot < 0 || change.Armor == 0 && change.Power == 0 {
		return ""
	}
	power, armor, _, _, _ := f.heroBonuses(hero.ID, kit)
	if slot == f.roleIndex(healer) && change.Power != 0 {
		return fmt.Sprintf(" · Base heal %+d", (power+change.Power)/2-power/2)
	}
	if change.Armor != 0 {
		armor += f.member(f.Progress, slot).ArmorAbsorb
		return fmt.Sprintf(" · Absorb cap %d→%d", normalAbsorb(armor), normalAbsorb(armor+change.Armor))
	}
	return ""
}

func fittingGain(stats [5]int) string {
	names := [5]string{"power", "armor", "haste", "mana/s", "ward"}
	best := 0
	for i, v := range stats {
		if v > stats[best] {
			best = i
		}
	}
	if stats[best] <= 0 {
		return ""
	}
	return fmt.Sprintf("+%d %s", stats[best], names[best])
}

func (f *fieldSession) fittingBenefit(q questDef, hero string, kit *gearLoadout) (guaranteed, finish string) {
	q.Companion = hero
	var floor [5]int
	gains := 0
	for _, affix := range q.Keepsake.Affixes {
		g := f.keepsakeGear(q, affix)
		if g.TemplateID == "" || f.requirement(g) != "" {
			return "", ""
		}
		change := f.comparison(g, kit)
		if change.hasLoss() {
			continue
		}
		stats := [5]int{change.Power, change.Armor, change.Haste, change.Mana, change.Ward}
		gain := fittingGain(stats)
		if gain == "" {
			continue
		}
		for k, stat := range stats {
			if gains == 0 || stat < floor[k] {
				floor[k] = stat
			}
		}
		gains++
		finish = affix + " " + gain
	}
	if gains == len(q.Keepsake.Affixes) {
		return fittingGain(floor), ""
	}
	if gains == 1 && q.Level >= 15 && q.Level <= 20 {
		return "", finish
	}
	return "", ""
}

func (f *fieldSession) previewFits(q questDef, m questMeeting, c *councilCard) {
	preview, prefix := f.keepsakeFit(q, m)
	current := f.Lineup[f.Leader]
	if prefix != "" {
		current = preview.Companion
		c.Errand.Choices = f.keepsakeChoices(preview)
		for i := range c.Errand.Choices {
			c.Errand.Choices[i].ID = prefix + c.Errand.Choices[i].ID
		}
	}
	if f.Progress.Size < 2 || len(c.Errand.Choices) == 0 {
		return
	}
	var fits []answer
	best, least, level := -1, 0, 0
	hint := ""
	for _, id := range f.Lineup[:f.Progress.Size] {
		if !f.canFitKeepsake(q, id) {
			continue
		}
		h := f.hero(id)
		kit := f.rewardLoadout(h)
		slot := f.rewardSlot(q.ID, h)
		item := kit.worn[slot]
		worn := "empty"
		if item.ID != "" {
			worn = fmt.Sprintf("Lv %d", item.Level)
		}
		count := len(kit.worn)
		detail := f.slotLabel(slot) + " · " + worn
		if gain, finish := f.fittingBenefit(q, id, &kit); gain != "" {
			detail = worn + " · " + gain
			if best < 0 || count < least || count == least && item.Level < level {
				best, least, level = len(fits), count, item.Level
				hint = fmt.Sprintf("Suggested · %s · %d worn · %s or more", h.Name, count, gain)
				if extra := f.alternateFitting(q, h, &kit); extra.ID != "" {
					hint = fmt.Sprintf("Suggested · %s · %s %s or more", h.Name, f.slotLabel(slot), gain)
				}
			}
		} else if finish != "" {
			detail = finish
		}
		fits = append(fits, answer{ID: "fit:" + q.ID + ":" + id, Label: "Fit " + h.Name, Active: id == current, Preview: detail})
	}
	if len(fits) > 1 || len(fits) == 1 && !fits[0].Active {
		if best >= 0 {
			fits[best].Task = hint
		}
		c.Batch = append(c.Batch, fits...)
	}
}

func (f *fieldSession) fittedReceipt(c *councilCard, hero string) {
	if hero == "" || c.Errand == nil || c.Errand.GearID == "" {
		return
	}
	paid := f.PaidQuests[c.Selected]
	if paid.GearHeroID != hero || paid.GearID != c.Errand.GearID {
		return
	}
	for i := range f.Equipment {
		g := &f.Equipment[i]
		if g.ID != paid.GearID {
			continue
		}
		details := *c.Errand
		f.showGearReceipt(&details, *g)
		c.Errand = &details
		if g.OwnerID == "" && !g.Equipped && f.wearer(*g) == hero && f.requirement(*g) == "" {
			h := f.hero(hero)
			info := fmt.Sprintf("Lv %d %s", g.Level, f.slotLabel(g.Slot))
			if g.Level >= 15 && g.Level <= 20 {
				kit := f.rewardLoadout(h)
				if change := f.comparison(*g, &kit); kit.worn[g.Slot].ID != "" && change.noGain() {
					info = "Same stats"
					if change.hasLoss() {
						info = "Downgrade"
					}
				}
			}
			label := fmt.Sprintf("Equip %s · %s", h.Name, info)
			c.Batch = append(c.Batch, answer{ID: "wear_reward:" + c.Selected + ":" + hero + ":" + g.ID, Label: label})
		}
		return
	}
}

func (f *fieldSession) fitKeepsake(q questDef, choice string) (fieldItem, string) {
	preview, prefix := f.keepsakeFit(q, f.meeting)
	affix, ok := strings.CutPrefix(choice, prefix)
	if !ok {
		return fieldItem{}, ""
	}
	if affix == "alternate" && preview.Keepsake.Alternate != nil {
		id := preview.Companion
		if id == "" {
			id = f.Lineup[f.Leader]
		}
		hero := f.hero(id)
		kit := f.rewardLoadout(hero)
		return f.alternateFitting(preview, hero, &kit), id
	}
	g := f.keepsakeGear(preview, affix)
	if q.ID == f.kiln.Measure.Quest.ID && g.ID != "" && (f.requirement(g) != "" || f.bagFull(companyBag) && f.sparePack(g) == "") {
		f.Progress.Message = f.kiln.Measure.Blocked
		return fieldItem{}, ""
	}
	return g, preview.Companion
}
