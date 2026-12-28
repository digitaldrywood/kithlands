package main

import "strings"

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
	for _, id := range f.Lineup[:f.Progress.Size] {
		if id != current && f.canFitKeepsake(q, id) {
			c.Batch = append(c.Batch, answer{ID: "fit:" + q.ID + ":" + id, Label: "Fit " + f.hero(id).Name})
		}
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
