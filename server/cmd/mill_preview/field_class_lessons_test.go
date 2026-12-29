package main

import (
	"slices"
	"testing"
)

func TestClassLessons(t *testing.T) {
	for _, tc := range []struct{ class, id, slot, armor, skill string }{
		{"cleave", "courier_gap_alden", "wrists", "Mail", "slash"},
		{"chain", "one_set_of_tracks_alden", "feet", "Mail", "spark"},
		{"spring", "first_at_the_spring_alden", "waist", "Cloth", "mend"},
	} {
		t.Run(tc.class, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.changeClass("alden:" + tc.class)
			f.Progress.XP = f.rules.Levels[1]
			lesson := func(row journalEntry) bool { return row.ID == tc.id }
			if f.currentClassLesson() != nil || slices.ContainsFunc(f.frame(false).Quests, lesson) {
				t.Fatal("early offer")
			}
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			l := f.currentClassLesson()
			if l == nil || l.Quest.ID != tc.id {
				t.Fatal("wrong lesson", l, f.Lineup, f.Progress.Message)
			}
			q := l.Quest
			if !slices.ContainsFunc(f.frame(false).Quests, lesson) {
				t.Fatal("new lesson missing from journal after leveling")
			}
			if f.hostStatus(q) != "offer" || q.Campaign || slices.ContainsFunc(f.regionalBook(), func(r questDef) bool { return r.ID == q.ID }) {
				t.Fatal("expected optional offer")
			}
			row := journalEntry{ID: q.ID, Level: q.Level}
			f.previewJournalReward(&row, q, q.XP)
			if row.Prize == nil || row.Prize.Slot != tc.slot || row.Prize.ArmorType != tc.armor {
				t.Fatal("incorrect prize preview", row.Prize)
			}
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:accept:"+q.ID) || f.questAction("quest:"+q.ID) {
				t.Fatal("manual acceptance failed", f.Progress.Message)
			}
			f = reloadOrders(t, f)
			if f.hostStatus(q) != "active" {
				t.Fatal("lost active lesson")
			}
			if tc.class == "spring" {
				f.Progress.HP[0] /= 2
				f.heal(0, 0, 1)
				f.warp(f.place(q.To).point)
				f.restoreHealth(0, 0, 1, true, "")
				if f.progress(q) != 0 {
					t.Fatal("off-site or passive credit")
				}
			} else {
				e := f.foe(l.Target)
				if e == nil {
					t.Fatal("missing lesson patrol")
				}
				f.Members[0] = e.point.sub(point{X: 1})
				f.hit(e, 0, 1, "attack")
				if f.progress(q) != 0 {
					t.Fatal("wrong position counted")
				}
				if tc.class == "chain" {
					f.Members[0] = e.point.add(point{Z: -l.Distance - 1})
					other := f.foe("bank")
					other.Chasing = true
					f.hit(e, 0, 1, "attack")
					other.Chasing = false
					if f.progress(q) != 0 {
						t.Fatal("linked pull counted")
					}
				} else {
					f.Members[0] = e.point.add(point{X: 1})
				}
				f.Target = e.ID
			}
			mana := f.Mana[0]
			f.cast(tc.skill)
			f.advanceManualCasts(2)
			if e := f.foe(l.Target); e != nil {
				e.Chasing = false
			}
			if f.Mana[0] >= mana || f.hostStatus(q) != "ready" || f.questAction("quest:"+q.ID) {
				t.Fatal("expected local turn-in after cast", f.hostStatus(q), f.Progress.Message)
			}
			f.warp(f.place(q.NPC).point)
			gold := f.Gold
			if !f.openQuestTopic(q.ID) {
				t.Fatal("quest giver missing lesson")
			}
			f.reply("reply:complete:" + q.ID)
			f = reloadOrders(t, f)
			paid := f.PaidQuests[q.ID]
			if !f.done(q.ID) || paid.GearHeroID != "alden" || f.Gold != gold+q.Gold || f.questAction("quest:"+q.ID) {
				t.Fatal("expected one persisted payout", paid, f.Progress.Message)
			}
			i := slices.IndexFunc(f.Equipment, func(item fieldItem) bool { return item.ID == paid.GearID })
			if i < 0 {
				t.Fatal("missing prize", paid)
			}
			item := f.Equipment[i]
			if item.Slot != row.Prize.Slot || item.ArmorType != row.Prize.ArmorType || item.Rarity != row.Prize.Rarity || f.proficiency(f.hero("alden"), item) != "" {
				t.Fatal("unwearable or mismatched prize", item, row.Prize)
			}
		})
	}
}

func TestClassLessonTriage(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.Progress.XP = f.rules.Levels[2]
	f.rest(&f.Progress)
	f.Leader = healer
	l := f.currentClassLesson()
	if l == nil || l.hero != "mira" {
		t.Fatal("missing healer lesson")
	}
	q := l.Quest
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("missing offer")
	}
	f.warp(f.place(q.To).point)
	f.Progress.HP[tank] = 1
	f.Progress.HP[healer] /= 2
	f.heal(healer, healer, 1)
	f.Leader = tank
	f.heal(healer, tank, 1)
	if f.progress(q) != 0 || slices.ContainsFunc(f.openBook(), func(other questDef) bool { return other.ID == q.ID }) {
		t.Fatal("wrong patient or automatic companion counted")
	}
	f.Leader = healer
	f.heal(healer, tank, 1)
	if f.hostStatus(q) != "ready" {
		t.Fatal("missing triage credit")
	}
}
