package main

import (
	"fmt"
	"slices"
)

type soundRendezvous struct {
	Wait, Ren, Maud, Rest, Return string
	Solo                          []string
}

func (f *fieldSession) pilotDirections(c *councilCard, site fieldSite) bool {
	if c.Selected != "salt_gate" && c.Selected != parcelQuest && c.Selected != "salt_berth" || !f.done("salt_gate") || f.done("salt_moth") || f.Marks["accepted:salt_moth"] > 0 {
		return false
	}
	d := &f.secondToll.sound
	gate, moth := d.Jobs[0].Quest, d.Jobs[1].Quest
	r := d.Rendezvous
	if c.Selected != gate.ID {
		if f.activeLevel() < moth.Level || c.Errand == nil {
			return false
		}
		next := answer{ID: "track:" + moth.ID, Label: moth.Name, Preview: r.Return + f.leadRoute(moth.ID, f.place(moth.NPC))}
		c.Replies = append([]answer{next}, c.Replies...)
		if len(c.Replies) == 1 {
			details := *c.Errand
			details.Work = next.Preview
			c.Errand = &details
		}
		return true
	}
	if f.activeLevel() >= moth.Level || f.Initiate != "" || f.nextLevelXP() <= 0 {
		return false
	}
	cot := f.place(f.secondToll.works.Parcel.Cot)
	c.Question = ""
	if c.Clue != "" {
		c.Clue += " "
	}
	c.Clue += fmt.Sprintf(r.Wait, f.nextLevelXP()-f.Progress.XP) + " " + fmt.Sprintf(r.Rest, cot.Name, site.dist(cot.point), compassDirection(site.point, cot.point))
	c.Replies = nil
	for _, q := range f.openBook() {
		if q.ID != parcelQuest && q.ID != "salt_berth" || f.done(q.ID) || !f.questUnlocked(q) {
			continue
		}
		name := r.Maud
		if q.ID == parcelQuest {
			name = r.Ren
		}
		c.Replies = append(c.Replies, answer{ID: "track:" + q.ID, Label: fmt.Sprintf("%s · %d XP", name, f.questXP(q.Level, q.XP)), Preview: q.Name + f.leadRoute(q.ID, f.place(q.NPC))})
	}
	if len(c.Replies) == 1 && c.Errand != nil {
		details := *c.Errand
		details.Work = c.Replies[0].Preview
		c.Errand = &details
	}
	return true
}

func (f *fieldSession) soundRendezvous(v *fieldFrame) bool {
	if v.Pinned != "" || v.HideObjective || len(f.Recent) == 0 || !f.done("salt_gate") || f.done("salt_moth") || f.Marks["accepted:salt_moth"] > 0 || !f.wild.Reach.inside(f.anchor()) {
		return false
	}
	d := &f.secondToll.sound
	gate, moth := d.Jobs[0].Quest, d.Jobs[1].Quest
	parcel, meal := f.secondToll.works.Parcel.Quest, f.secondToll.house.Jobs[0].Quest
	last := f.Recent[0].Name
	if last != gate.Name && last != parcel.Name && last != meal.Name {
		return false
	}
	if idx := slices.IndexFunc(v.Quests, func(q journalEntry) bool { return q.ID == v.Guidance }); idx >= 0 {
		row := v.Quests[idx]
		if row.Ready || !row.Offer {
			return false
		}
	}
	for _, next := range []questDef{moth, parcel, meal} {
		if v.Level < next.Level {
			continue
		}
		for _, row := range v.Quests {
			if row.ID == next.ID && !row.Done {
				v.Guidance = row.ID
				return true
			}
		}
	}
	return false
}

func (f *fieldSession) soloAppealLead(v *fieldFrame) {
	if v.Guidance != appealQuest || v.Pinned != "" || v.HideObjective || f.Progress.Size != 1 || f.appealActive() {
		return
	}
	route := f.secondToll.sound.Rendezvous.Solo
	best := len(route)
	var active, offer string
	for _, q := range v.Quests {
		if q.ID == appealQuest {
			if q.Ready || !q.Offer && q.Action != "use:"+appealBell {
				return
			}
			continue
		}
		if !q.Local || q.Done || q.Level > v.Level {
			continue
		}
		if q.Ready || !q.Offer && active == "" {
			active = q.ID
			continue
		}
		if i := slices.Index(route, q.ID); i >= 0 && i < best {
			best = i
			offer = q.ID
		}
	}
	if active != "" {
		v.Guidance = active
	} else if offer != "" {
		v.Guidance = offer
	}
}
