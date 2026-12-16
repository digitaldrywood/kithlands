package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestJournalPreferences(t *testing.T) {
	game := testGame(t)
	game.chooseFounder = true
	save := filepath.Join(t.TempDir(), "adventure.json")
	f, err := game.newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	act := func(action string) fieldFrame { return f.step(fieldCommand{Action: action}, time.Unix(5, 0)) }
	view := act("create:kest:chain")
	if !view.FirstSteps || view.Creating || len(view.Quests) == 0 {
		t.Fatal("missing field orientation")
	}
	id := view.Quests[0].ID
	if act("pin:"+id).Pinned != id || act("pin:unknown").Pinned != id || act("pin:confluence").Pinned != id {
		t.Fatal("accepted invalid pin or rejected an available quest")
	}
	if act("guide:seen").FirstSteps {
		t.Fatal("guide dismissal lost")
	}
	if !act("tracking:off").HideObjective {
		t.Fatal("tracker still visible")
	}
	if err = f.save(save); err != nil {
		t.Fatal(err)
	}
	f, err = game.newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	view = act("")
	if view.FirstSteps || view.Pinned != id || !view.HideObjective {
		t.Fatal("preferences lost on reload")
	}
	view = act("tracking:on")
	if view.HideObjective || view.Pinned != id || act("pin:auto").Pinned != "" {
		t.Fatal("tracking toggle")
	}
	f.questItem("done:"+id, 1)
	if act("pin:"+id).Pinned != "" {
		t.Fatal("pinned completed quest")
	}
}

func TestRecruitmentGuide(t *testing.T) {
	game := testGame(t)
	game.chooseFounder = true
	save := filepath.Join(t.TempDir(), "company.json")
	f, err := game.newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	act := func(action string) fieldFrame { return f.step(fieldCommand{Action: action}, time.Unix(5, 0)) }
	if act("create:kest:chain").RecruitGuide || act("guide:companions").RecruitSeen {
		t.Fatal("prompt before origin")
	}
	f.endSolo()
	f.warp(f.rules.Spawn)
	if act("").RecruitGuide {
		t.Fatal("abandoned origin")
	}
	f.Chapters["kest"] = len(f.story("kest").Steps)
	if !act("").RecruitGuide {
		t.Fatal("missing invitation at camp")
	}
	f.Foes[0].Chasing = true
	if f.frame(false).RecruitGuide {
		t.Fatal("invitation during combat")
	}
	f.Foes[0].Chasing = false
	if v := act("guide:companions"); v.RecruitGuide || v.FirstSteps || !v.RecruitSeen {
		t.Fatal("dismissal failed")
	}
	if err = f.save(save); err != nil {
		t.Fatal(err)
	}
	f, err = game.newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	if v := act(""); v.RecruitGuide || !v.RecruitSeen {
		t.Fatal("dismissal lost on reload")
	}
}

func TestJournalOfferRegions(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.questItem("kill:boss", 1)
	f.questItem("bells", 2)
	check := func(rows []journalEntry, id, region string, offer, ready bool) {
		t.Helper()
		for _, row := range rows {
			if row.Region == "" || row.Offer && (row.Ready || row.Done) {
				t.Fatal("inconsistent journal state", row)
			}
			if row.ID == id {
				if row.Region != region || row.Offer != offer || row.Ready != ready {
					t.Fatal("wrong region or offer state", row)
				}
				return
			}
		}
		t.Fatal("missing quest", id)
	}
	rows := f.frame(false).Quests
	check(rows, "letter", "Kingfisher Vale", true, false)
	check(rows, lockQuest, "The Ninth Lock", true, false)
	check(rows, bellQuest, "The Sunken Vault", true, false)
	check(rows, f.wild.Crossing.ID, "The Far Roads", true, false)
	check(rows, f.wild.Delta.Tale.ID, "Sunwash Delta", true, false)
	for _, r := range f.wild.Regions {
		check(rows, r.ID, r.Name, true, false)
		check([]journalEntry{f.huntNotice(r)}, r.Hunt.Host, r.Name, true, false)
		f.questItem("route:"+r.ID, 1)
		f.questItem(r.Hunt.Host, 1)
	}
	f.questItem(deltaStart, 1)
	f.questItem("accepted:"+f.wild.Crossing.ID, 1)
	f.warp(f.place("warden").point)
	if !f.questAction("quest:accept:letter") {
		t.Fatal("missing offer")
	}
	rows = f.frame(false).Quests
	check(rows, "letter", "Kingfisher Vale", false, false)
	check(rows, f.wild.Crossing.ID, "The Far Roads", false, false)
	check(rows, f.wild.Delta.Tale.ID, "Sunwash Delta", false, false)
	for _, r := range f.wild.Regions {
		check(rows, r.ID, r.Name, false, false)
		check(rows, r.Hunt.Host, r.Name, false, false)
	}
	f.questKill(f.foe("barley"))
	f.questKill(f.foe("bank"))
	check(f.frame(false).Quests, "letter", "Kingfisher Vale", false, true)
	f.questItem("done:watch", 1)
	check(f.frame(false).Quests, "orchard", "Amber Court", true, false)
	for _, d := range f.storyDefs {
		var frame fieldFrame
		f.detourFrame(d, &frame)
		check(frame.Quests, detourID(d.ID), f.almanac.Places[d.ID].Name, true, false)
	}
}
