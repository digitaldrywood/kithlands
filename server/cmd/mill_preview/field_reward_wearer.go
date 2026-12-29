package main

import (
	"fmt"
	"strings"
)

func (f *fieldSession) canFitKeepsake(q questDef, hero string) bool {
	if hero == "" || q.Companion != "" || q.Level < 10 || q.Keepsake == nil || len(q.Keepsake.Affixes) < 2 || f.questQuality(q) <= 0 {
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
	slot := c.Errand.Choices[0].Slot
	for _, id := range f.Lineup[:f.Progress.Size] {
		if !f.canFitKeepsake(q, id) {
			continue
		}
		worn := "empty"
		for i := range f.Equipment {
			g := &f.Equipment[i]
			if g.OwnerID == id && g.Slot == slot {
				worn = fmt.Sprintf("Lv %d", g.Level)
				break
			}
		}
		fits = append(fits, answer{ID: "fit:" + q.ID + ":" + id, Label: "Fit " + f.hero(id).Name, Active: id == current, Preview: f.slotLabel(slot) + " · " + worn})
	}
	if len(fits) > 1 || len(fits) == 1 && !fits[0].Active {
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
			label := fmt.Sprintf("Equip %s · Lv %d %s", f.hero(hero).Name, g.Level, f.slotLabel(g.Slot))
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
	g := f.keepsakeGear(preview, affix)
	if q.ID == f.kiln.Measure.Quest.ID && g.ID != "" && (f.requirement(g) != "" || f.bagFull(companyBag) && f.sparePack(g) == "") {
		f.Progress.Message = f.kiln.Measure.Blocked
		return fieldItem{}, ""
	}
	return g, preview.Companion
}
