package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

type campLeadDef struct {
	Lookout, Rigger, West, East, Queen            string
	WarnWest, WarnEast, PullWest, PullEast, Party string
	Quest                                         questDef
}

func (f *fieldSession) initCampLead(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_camp_lead.json"))
	if err != nil {
		return err
	}
	l := &f.campLead
	if err = json.Unmarshal(b, l); err != nil {
		return err
	}
	i, _ := f.liveFoe(l.Lookout)
	j, _ := f.liveFoe(l.Rigger)
	if i < 0 || j < 0 || i == j || f.world.Patrols[i].Group == "" || f.world.Patrols[i].Group != f.world.Patrols[j].Group || f.place(l.West).ID == "" || f.place(l.East).ID == "" || f.place(l.West).X >= f.place(l.East).X || l.WarnWest == "" || l.WarnEast == "" || l.PullWest == "" || l.PullEast == "" || l.Party == "" {
		return fmt.Errorf("invalid linked camp %q and %q", l.Lookout, l.Rigger)
	}
	q := &l.Quest
	if q.ID == "" || q.Name == "" || q.Campaign || q.After == "" || q.Goal != 1 || q.XP < 1 || q.Level < 1 || q.Gold < 0 || f.place(q.NPC).Kind != "npc" || f.place(q.To).Kind != "craft" || q.Description == "" || q.Objective == "" || q.ReturnNote == "" || slices.ContainsFunc(f.questBook, func(other questDef) bool { return other.ID == q.ID }) || !slices.ContainsFunc(f.questBook, func(other questDef) bool { return other.ID == l.Queen && other.After == q.After }) {
		return fmt.Errorf("invalid camp lead %q", q.ID)
	}
	q.Event = "fitting:" + q.ID
	return nil
}

func (f *fieldSession) campPartner(e *foeState) *foeState {
	switch e.ID {
	case f.campLead.Lookout:
		return f.foe(f.campLead.Rigger)
	case f.campLead.Rigger:
		return f.foe(f.campLead.Lookout)
	}
	return nil
}

func (f *fieldSession) campExit() point {
	l := &f.campLead
	west, east := f.place(l.West).point, f.place(l.East).point
	if f.anchor().dist(west) <= f.anchor().dist(east) {
		return west
	}
	return east
}

func (f *fieldSession) campCue(e *foeState, v *focusReadout) string {
	if e.ID == "shoal_raider" {
		return f.reefCue(e, v)
	}
	other := f.campPartner(e)
	if other == nil || !v.Clear || v.Distance > scoutRange {
		return ""
	}
	l := &f.campLead
	linked := e.Chasing && other.Chasing
	pair := slices.Contains(v.AssistIDs, other.ID)
	if f.Progress.Size > 1 && (linked || pair) {
		return l.Party
	}
	if linked {
		if f.campExit() == f.place(l.West).point {
			return l.PullWest
		}
		return l.PullEast
	}
	if pair && v.ApproachRisk {
		if f.campExit() == f.place(l.West).point {
			return l.WarnWest
		}
		return l.WarnEast
	}
	return ""
}

func (f *fieldSession) campUpgrade() (fieldItem, *gearChange) {
	var best fieldItem
	var change *gearChange
	score := 0
	kits := make(map[string]gearLoadout)
	for _, item := range f.Equipment {
		if item.Equipped || item.OwnerID != "" || f.requirement(item) != "" {
			continue
		}
		wearer := f.wearer(item)
		kit, ok := kits[wearer]
		if !ok {
			kit = f.rewardLoadout(f.hero(wearer))
			kits[wearer] = kit
		}
		d := f.comparison(item, &kit)
		if d.Loss != "" || min(d.Armor, d.Power, d.Haste, d.Ward, d.Mana) < 0 {
			continue
		}
		if gain := d.Armor + d.Power + d.Haste + d.Ward + d.Mana; gain > score {
			best, change, score = f.fitted(item), d, gain
		}
	}
	return best, change
}

func (f *fieldSession) appendCampLead(book []questDef) []questDef {
	l := &f.campLead
	q := l.Quest
	if q.ID == "" || !f.ExplicitOffers || f.Studies == nil || f.homelandID() != "" || f.Initiate != "" || !f.done(q.After) || f.done(l.Queen) && f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
		return book
	}
	if f.Marks[q.Event] > 0 || f.done(q.ID) {
		q.To, q.Objective = q.NPC, q.ReturnNote
	} else if f.Marks["accepted:"+q.ID] > 0 && f.near(f.place(q.To)) {
		if item, d := f.campUpgrade(); d != nil {
			q.Objective = fmt.Sprintf("Bags · Equip %s for %s (%s).", item.Name, f.hero(f.wearer(item)).Name, rewardComparison(d))
		}
	}
	return append(book, q)
}

func (f *fieldSession) practiceCampLead() {
	q := &f.campLead.Quest
	if f.Marks["accepted:"+q.ID] == 0 || f.Marks[q.Event] > 0 || f.done(q.ID) || !f.near(f.place(q.To)) || f.inBattle() || f.departed() {
		return
	}
	if _, d := f.campUpgrade(); d != nil {
		return
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
}
