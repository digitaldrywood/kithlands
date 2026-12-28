package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func scaleTrial(t *testing.T, dir string, side int) *fieldSession {
	t.Helper()
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.step(fieldCommand{}, time.Unix(1, 0))
	f.unlock("rook")
	f.unlock("mira")
	f.openSchool()
	f.awardXP(f.rules.Levels[len(f.rules.Levels)-1] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warp(f.place("camp").point)
	pulse(f, fieldCommand{Action: "trade:learn:Blacksmithing"})
	f.gainTrade("Blacksmithing", 10)
	f.questItem(mintWages, side)
	f.questItem(choirRoof, side)
	for _, id := range []string{f.smithLesson.forHero("alden").ID, f.kiln.forHero("alden").ID, "salt_coiner", "salt_wages", "coal_roof", "coal_orr"} {
		if len(f.appendMeasure(nil)) != 0 {
			t.Fatal("early offer before", id)
		}
		f.questItem("done:"+id, 1)
	}
	return f
}

func TestKilnMeasure(t *testing.T) {
	if live := scaleTrial(t, fieldShared, 1); len(live.rules.Levels) < 20 && len(live.appendMeasure(nil)) != 0 {
		t.Fatal("trial offer on live cap")
	}
	dir := trialBandDir(t)
	for _, side := range []int{1, 2} {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			f := scaleTrial(t, dir, side)
			m := f.kiln.Measure
			q := m.Quest
			path := filepath.Join(t.TempDir(), "forge.json")
			reload := func() {
				t.Helper()
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				var err error
				f, err = testGame(t).newField(dir, path)
				if err != nil {
					t.Fatal(err)
				}
				f.step(fieldCommand{}, time.Unix(1, 0))
			}
			visit := func(id string) { t.Helper(); f.warpInFormation(f.place(id).point); use(t, f, id) }
			act := func(action string) fieldFrame { return pulse(f, fieldCommand{Action: action}) }
			expect := func(id string) {
				t.Helper()
				for _, r := range f.frame(false).Quests {
					if r.ID == q.ID {
						if r.Action != "use:"+id && !(id == q.NPC && r.Action == "talk:"+q.ID) {
							t.Fatal("wrong directions", id, r.Action, r.Objective)
						}
						return
					}
				}
				t.Fatal("missing journal", id)
			}
			f.warpInFormation(f.place(q.NPC).point)
			act("talk:" + q.ID)
			act("reply:accept:" + q.ID)
			if f.Marks["accepted:"+q.ID] == 0 {
				t.Fatal("no scale offer", f.Progress.Message, f.measureGate(), f.measureSmith())
			}
			expect(f.kiln.Post)
			visit(f.kiln.Post)
			c := f.conversation()
			if c == nil || len(c.Replies) != 2 || c.Question != m.Stamps[side-1] {
				t.Fatal("missing punch", c)
			}
			lead := 1
			pulse(f, fieldCommand{Leader: &lead})
			act("reply:" + c.Replies[side-1].ID)
			if f.progress(q) != 0 || f.measureSmith() || f.appendMeasure(nil)[0].To != "camp" {
				t.Fatal("stale maker")
			}
			lead = 0
			pulse(f, fieldCommand{Leader: &lead})
			visit(f.kiln.Post)
			act("reply:" + c.Replies[2-side].ID)
			if f.progress(q) != 0 || f.conversation().Clue != m.Retry {
				t.Fatal("bad assay")
			}
			act("reply:" + c.Replies[side-1].ID)
			if f.progress(q) != 1 {
				t.Fatal("missing first packet")
			}
			reload()
			f.setCount("blackglass", 0)
			f.setCount("crystal", 0)
			expect("crystal")
			if claims := f.ingredientClaims(); claims.needed("crystal") != 2 || claims.needed("starslate") != 1 || claims.needed("iron") != 2 {
				t.Fatal("missing material warning")
			}
			f.give("crystal", 2)
			f.setCount("iron", 2)
			f.setCount("starslate", 1)
			expect("smith")
			f.warp(f.place("smith").point)
			act("make:guild_blackglass")
			if f.count("blackglass") != 1 {
				t.Fatal("no nightsteel", f.Progress.Message)
			}
			expect(f.kiln.Post)
			if claims := f.ingredientClaims(); claims.needed("blackglass") != 1 || claims.needed("starslate") != 0 {
				t.Fatal("missing nightsteel warning")
			}
			visit(f.kiln.Post)
			old := "reply:" + f.conversation().Replies[0].ID
			f.give("crystal", 1)
			act(old)
			if f.progress(q) != 1 || f.count("crystal") != 3 || f.count("blackglass") != 1 {
				t.Fatal("stale payment")
			}
			act("reply:" + f.conversation().Replies[0].ID)
			if f.progress(q) != 2 || f.count("crystal") != 1 || f.count("blackglass") != 0 {
				t.Fatal("wrong payment")
			}
			reload()
			expect(q.NPC)
			f.warpInFormation(f.place(q.NPC).point)
			act("talk:" + q.ID)
			id := []string{"rook", "mira"}[side-1]
			card := act("reply:fit:" + q.ID + ":" + id).Council
			if card == nil || len(card.Replies) != 2 || !strings.HasPrefix(card.Errand.Choices[0].Summary, f.hero(id).Name+" · ") {
				t.Fatal("missing wearer", card)
			}
			claim := "reply:" + card.Replies[side-1].ID
			gear := f.Equipment
			for _, owner := range []string{companyBag, "alden", "rook", "mira"} {
				for range f.freeSpaces(owner) {
					g := fieldItem{}
					if owner != companyBag {
						g.PackID = owner
					}
					f.Equipment = append(f.Equipment, g)
				}
			}
			act(claim)
			if f.done(q.ID) {
				t.Fatal("overflow")
			}
			f.Equipment = gear
			count := len(gear)
			frame := act(claim)
			paid := f.PaidQuests[q.ID]
			i := slices.IndexFunc(frame.Inventory, func(g fieldItem) bool { return g.ID == paid.GearID })
			if !f.done(q.ID) || paid.GearHeroID != id || i < 0 || len(f.Equipment) != count+1 || frame.Inventory[i].Name != card.Errand.Choices[side-1].Name || frame.Inventory[i].Rarity != "epic" || frame.Inventory[i].Requirement != "" {
				t.Fatal("wrong prize", paid, f.Progress.Message)
			}
			item := frame.Inventory[i]
			if !strings.HasPrefix(item.Name, m.Mark+" ") {
				t.Fatal("missing work mark", item.Name)
			}
			act("equip:" + paid.GearID)
			reload()
			act(claim)
			worn := f.fitted(f.rewardLoadout(f.hero(id)).worn[m.Slot])
			if len(f.Equipment) != count+1 || worn.Name != item.Name || worn.Value != item.Value || worn.ID != paid.GearID || f.PaidQuests[q.ID].GearHeroID != id {
				t.Fatal("lost or duplicated prize")
			}
		})
	}
}

func TestKilnMeasureClasses(t *testing.T) {
	f := scaleTrial(t, trialBandDir(t), 1)
	q := f.kiln.Measure.Quest
	careers := map[string]bool{}
	paths := 0
	for _, origin := range f.heroes {
		for _, class := range origin.Paths {
			f.ClassChoices = map[string]string{origin.ID: class}
			f.Lineup = [3]string{origin.ID}
			f.Leader = 0
			f.Progress.Size = 1
			track := f.Masteries[origin.ID]
			track.Training = f.Progress.XP
			f.Masteries[origin.ID] = track
			hero := f.hero(origin.ID)
			for _, affix := range q.Keepsake.Affixes {
				g := f.keepsakeGear(q, affix)
				if hero.ClassID != class || g.Name != f.kiln.Measure.Mark+" "+f.regalia(hero).Off+" of the "+affix || f.fitted(g).Name != g.Name || g.Value != gearPrice(3, 20) || g.Regalia != f.regalia(hero).ClassID || g.Form != hero.StarterProp || g.Slot != "off_hand" || g.Minimum != 20 || g.Rarity != "epic" || g.Level != 20 || f.requirement(g) != "" {
					t.Fatal("invalid fit", origin.ID, class, g.Name, g.Regalia, g.Minimum, f.requirement(g))
				}
			}
			careers[class] = true
			paths++
		}
	}
	if len(careers) != 12 {
		t.Fatal("class paths missing")
	}
	t.Logf("Verified %d legal paths over %d classes", paths, len(careers))
}
