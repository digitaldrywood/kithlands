package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParcelStrike(t *testing.T) {
	for k := 1; k <= 2; k++ {
		f := marchingTrio(t)
		f.awardXP(f.rules.Levels[13] - f.Progress.XP)
		f.questItem(parcelChoice, k)
		if f.parcelReady() != 0 {
			t.Fatal("used before report")
		}
		f.questItem("done:"+parcelQuest, 1)
		hit := func(center point, guard bool) {
			t.Helper()
			i, e := f.liveFoe(soundTax)
			f.warp(e.point)
			f.rest(&f.Progress)
			f.Mana = [3]float64{70, 70, 70}
			if guard {
				f.Shield = 1
				for j := 1; j < 3; j++ {
					f.Members[j].X += 7
				}
			}
			e.Chasing = true
			e.Aftershock = false
			if k == 2 {
				e.HP = e.MaxHP / 2
			}
			f.markCast(e, f.secondToll.sound.Phases[k-1].Name, .01, 3, e.add(center))
			f.advanceFoe(i, .05)
			f.Shield = 0
		}
		hit(point{X: 8}, false)
		hit(point{}, true)
		if f.parcelReady() != k {
			t.Fatal("spent on miss or block", k)
		}
		if k == 2 {
			k = 1
			hit(point{}, false)
			k = 2
			if f.parcelReady() != 2 || f.Mana[0] != 60 {
				t.Fatal("anchor used the dressing")
			}
			for _, id := range f.Lineup {
				f.clearWound(id)
			}
		}
		hit(point{}, false)
		if f.parcelReady() != 0 || f.Marks[parcelSpent] != 1 {
			t.Fatal("no interception", k, f.Progress.Message)
		}
		for i, id := range f.Lineup {
			if f.Mana[i] != 70 || k == 2 && f.Cooldowns["wound:"+id] > 0 || f.Progress.HP[i] >= f.member(f.Progress, i).MaxHP {
				t.Fatal("wrong protection", k, i, f.Mana, f.Progress.HP)
			}
		}
		f = reloadOrders(t, f)
		hit(point{}, false)
		if f.Marks[parcelSpent] != 1 || k == 1 && f.Mana[0] != 60 || k == 2 && f.Cooldowns["wound:"+f.Lineup[0]] <= 0 {
			t.Fatal("protection repeated", k, f.Mana, f.Progress.Message)
		}
	}
}

func TestParcelLessons(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[11] - f.Progress.XP)
	d := &f.secondToll.works.Parcel
	q := d.Quest
	if len(f.parcelBook(nil)) != 0 {
		t.Fatal("offered before pans")
	}
	f.questItem("done:"+q.After, 1)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("no offer", f.Progress.Message)
	}
	f.give(d.Fish, 1)
	f.parcelCatch("jetty")
	if f.progress(q) > 0 {
		t.Fatal("unearned catch")
	}
	f.parcelCatch(d.Source)
	for i, name := range d.Trades {
		site, lead := f.parcelTask()
		if site != d.Cot || !strings.Contains(lead, name) {
			t.Fatal(site, lead)
		}
		f.warp(f.place(site).point)
		f.schoolAction("train:" + name + ":75:" + f.Lineup[f.Leader])
		if !f.hasProfession(name) {
			t.Fatal("training failed", f.Progress.Message)
		}
		s := d.Steps[i]
		if i == 0 {
			f.take(d.Fish, 1)
			if a, _ := f.parcelTask(); a != d.Source {
				t.Fatal("no missing fish lead")
			}
			f.give(d.Fish, 1)
		}
		f.warp(f.place(s.Site).point)
		f.visitToll(f.place(s.Site))
		c := f.conversation()
		if c == nil {
			t.Fatal("no step", i)
		}
		f.reply("reply:" + c.Replies[1-s.Correct].ID)
		if f.progress(q) != i+1 || f.secondarySkill(name) != 1 || f.conversation().Question != s.Retry {
			t.Fatal("paid on error")
		}
		action := "reply:" + c.Replies[s.Correct].ID
		f.reply(action)
		f.reply(action)
		if f.progress(q) != i+2 || f.secondarySkill(name) != 6 || f.count(d.Fish) != 0 {
			t.Fatal("repeated or missing lesson", f.progress(q), f.secondarySkill(name), f.count(d.Fish))
		}
	}
}

func TestEarnedSaltParcel(t *testing.T) {
	root := os.Getenv("KITHLANDS_PARCEL_REPLAY")
	if root == "" {
		t.Skip("requires earned Ren and Linn saves")
	}
	for i, mode := range []string{"solo", "trio"} {
		t.Run(mode, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, filepath.Join(root, mode+".json"), mode)
			d := &p.f.secondToll.works.Parcel
			q := d.Quest
			p.acceptQuest(q.ID)
			start := p.f.Elapsed
			before := p.f.count(d.Fish)
			p.saltDirection(q.ID, d.Source, true, false)
			p.visit(d.Source)
			if p.f.progress(q) != 1 || p.f.count(d.Fish) <= before {
				p.fail("missed pike")
			}
			for n, s := range d.Steps {
				if n < 2 && !p.f.hasProfession(d.Trades[n]) {
					p.visit(d.Cot)
					p.learnSecondary(d.Trades[n])
				}
				p.saltDirection(q.ID, s.Site, true, false)
				p.visit(s.Site)
				if p.v.Council == nil || p.v.Council.Quest != q.Name {
					p.fail("no parcel step " + s.Site)
				}
				save(fmt.Sprintf("step%d", n))
				choice := s.Correct
				if n == 2 {
					choice = i
				}
				p.turn("reply:" + p.v.Council.Replies[choice].ID)
				if p.f.progress(q) != n+2 {
					p.fail("lost step")
				}
				if n == 1 {
					p.checkpoint("Crew fitted")
				}
			}
			p.visit(q.NPC)
			p.claim(q.ID)
			p.checkpoint("Dry pocket")
			save("armed")
			if p.f.parcelReady() != i+1 {
				p.fail("no pocket")
			}
			t.Logf("Prepared %s %.1fs, Cooking %d, First Aid %d, minimum HP %d%%", mode, p.f.Elapsed-start, p.f.secondarySkill("Cooking"), p.f.secondarySkill("First Aid"), p.low)
			p.visit("salt_camp")
			h := p.f.secondToll.sound.Jobs[3]
			p.acceptQuest(h.Quest.ID)
			pierChoice(p.campaign, h.Steps[0].Site, ":0:0")
			p.checkpoint("Rig")
			save("rig")
			e := p.f.foe(soundTax)
			if e == nil {
				p.fail("no pirate")
			}
			p.input(fieldCommand{Go: true, point: p.f.place(h.Steps[1].Site).point})
			for range 120 {
				if p.v.Combat || e.dist(p.f.anchor()) <= 12 {
					break
				}
				p.tick("")
			}
			p.tick("engage:" + e.ID)
			target := p.f.secondToll.sound.Phases[i].Name
			for n := 0; n < 1300 && p.wipes == 0 && e.HP > 0; n++ {
				if i == 0 && p.f.Marks[parcelSpent] == 1 {
					p.tick("retreat")
					for tick := 0; tick < 45 && p.v.Combat; tick++ {
						p.tick("")
					}
					break
				}
				if p.f.parcelReady() != 0 && e.Cast == target {
					p.tick("")
				} else {
					p.fight()
				}
			}
			t.Logf("Hunt %s spent=%d HP=%v mana=%v pirate=%d wipes=%d", mode, p.f.Marks[parcelSpent], p.f.Progress.HP, p.f.Mana, e.HP, p.wipes)
			if p.f.Marks[parcelSpent] != 1 || p.wipes > 0 || i == 1 && e.HP > 0 || i == 0 && p.v.Combat {
				p.fail("pocket or hunt failed")
			}
		})
	}
}
