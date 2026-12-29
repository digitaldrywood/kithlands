package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRivetTrail(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[5] - f.Progress.XP)
	pulse(f, fieldCommand{Action: "trade:learn:Mining"})
	if _, ok := f.rivetQuest(); ok {
		t.Fatal("no hinge survey")
	}
	base, _ := f.miningQuest()
	f.questItem("done:"+base.ID, 1)
	q, ok := f.rivetQuest()
	if !ok {
		t.Fatal("missing trail")
	}
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("no offer")
	}
	d := f.miningLesson.Trail
	open := func(site string) *councilCard {
		t.Helper()
		f.warp(f.place(site).point)
		f.wildSite(f.place(site))
		return f.conversation()
	}
	if card := open(d.Stops[1].Site); card != nil || f.progress(q) != 0 {
		t.Fatal("skipped first mark")
	}
	for i, s := range d.Stops {
		card := open(s.Site)
		if card == nil || card.Clue != s.Line || len(card.Replies) != 2 {
			t.Fatal("missing stamp", i, card)
		}
		if i < 2 {
			f.reply("reply:" + card.Replies[1-s.Correct].ID)
			if f.progress(q) != i || f.conversation().Question != s.Retry {
				t.Fatal("wrong mark advanced")
			}
		}
		action := "reply:" + card.Replies[s.Correct].ID
		f.reply(action)
		f.reply(action)
		if f.progress(q) != i+1 {
			t.Fatal("lost stamp", i)
		}
	}
	if f.Marks["clue:brine_cache"] == 0 || f.Marks["clue:rowan_cache"] == 0 || f.Marks["clue:clinker_cache"] == 0 {
		t.Fatal("lost cache clues")
	}
	f = reloadOrders(t, f)
	card := open(d.Stops[2].Site)
	if card == nil {
		t.Fatal("cannot change choice")
	}
	f.reply("reply:" + card.Replies[1].ID)
	f.rivetHarvest(d.Cuts[0].Site)
	if f.progress(q) != 3 {
		t.Fatal("wrong ore delivered")
	}
	f.rivetHarvest(d.Cuts[1].Site)
	f.rivetHarvest(d.Cuts[1].Site)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:" + q.ID) {
		t.Fatal("no handoff")
	}
	knows := func(i int) bool { return f.done(d.Cuts[i].forHero("alden").ID) }
	if knows(0) || !knows(1) {
		t.Fatal("wrong lesson")
	}
	xp, gold := f.Progress.XP, f.Gold
	f.rivetHarvest(d.Cuts[0].Site)
	if !knows(0) || f.Progress.XP != xp || f.Gold != gold {
		t.Fatal("second stamp or duplicate payment")
	}
}

func TestEarnedRivet(t *testing.T) {
	root := os.Getenv("KITHLANDS_RIVET_REPLAY")
	if root == "" {
		t.Skip("requires Brin and Mira rail saves in Hartwood")
	}
	for i, home := range []string{"mira-spring", "brin-cleave", "alden-solo", "alden-trio"} {
		route := i % 2
		t.Run(home, func(t *testing.T) {
			entry, file := "rowan_back", home+"-rail.json"
			if strings.HasPrefix(home, "alden-") {
				entry, file = "clinker_back", home+"-slag.json"
				if _, err := os.Stat(filepath.Join(root, file)); os.IsNotExist(err) {
					t.Skip("requires Alden’s Sootscar save")
				}
			}
			p, save := earnedDrillFrom(t, fieldShared, filepath.Join(root, file), home)
			c := p.campaign
			p.route(entry, "camp")
			pilotMining(c)
			p.visit("ridge_iron")
			q, ok := p.f.rivetQuest()
			if !ok {
				c.fail("no apprentice trail")
			}
			start, xp := p.f.Elapsed, p.f.Progress.XP
			c.acceptQuest(q.ID)
			d := p.f.miningLesson.Trail
			guide := func(id string) {
				t.Helper()
				for _, row := range p.v.Quests {
					if row.ID == q.ID {
						if row.Action != "use:"+id {
							t.Fatal("route expected", id, "got", row.Action, row.Objective)
						}
						return
					}
				}
				t.Fatal("no tracker")
			}
			for i, s := range d.Stops {
				entry := []string{"roads", "brine_down", "rowan_down"}[i]
				guide(entry)
				p.visit(entry)
				guide(s.Site)
				p.visit(s.Site)
				card := p.v.Council
				if card == nil || len(card.Replies) != 2 {
					c.fail("no stamp " + s.Site)
				}
				save(s.Site)
				choice := s.Correct
				if i == 2 {
					choice = route
				}
				p.turn("reply:" + card.Replies[choice].ID)
				if p.f.progress(q) != i+1 {
					c.fail("ignored stamp")
				}
				if i == 1 {
					p.checkpoint("Hartwood wax")
				}
			}
			cut := d.Cuts[route]
			guide(cut.Site)
			p.visit(cut.Site)
			if p.f.progress(q) != q.Goal {
				c.fail("failed survey")
			}
			guide("clinker_back")
			p.route("clinker_back", q.NPC)
			save("report")
			c.claim(q.ID)
			p.checkpoint("Len’s letter")
			p.visit("smith")
			i := slices.IndexFunc(p.v.Recipes, func(r fieldRecipe) bool { return r.ID == cut.Recipe })
			if i < 0 {
				c.fail("missing recipe")
			}
			recipe := p.v.Recipes[i]
			if !recipe.Learned || !recipe.CanMake || !strings.HasPrefix(cut.Finish, recipe.Name+" · ") {
				t.Fatal("unusable pattern", recipe, p.f.Goods, p.f.tradeXP("Mining"))
			}
			save("forge")
			prior := len(p.f.Equipment)
			p.turn("make:" + cut.Recipe)
			if len(p.f.Equipment) != prior+1 {
				c.fail("no equipment")
			}
			g := p.f.Equipment[prior]
			if g.Slot != cut.Slot || !strings.HasPrefix(g.Name, recipe.Name) {
				t.Fatal("wrong craft", g)
			}
			checkName := func(trial *pilgrimage, equipped bool) {
				t.Helper()
				for _, item := range trial.v.Inventory {
					if item.ID == g.ID && item.Name == g.Name && item.Equipped == equipped && item.Form != "" {
						return
					}
				}
				t.Fatal("lost crafted name or fitting", g.Name, equipped)
			}
			p.checkpoint("Forged")
			checkName(p, false)
			control, _ := earnedDrillFrom(t, fieldShared, p.path, home+"-control")
			control.turn("")
			p.turn("equip:" + g.ID)
			if !p.f.Equipment[prior].Equipped || p.wipes != 0 {
				c.fail("unusable craft")
			}
			p.checkpoint("Fit")
			checkName(p, true)
			save("fitted")
			t.Logf("Earned %s %s L%d in %.1fs XP %d → %d, %d kills, %d%% min HP, +%d power +%d armor", home, g.Name, g.Level, p.f.Elapsed-start, xp, p.f.Progress.XP, p.kills, p.low, g.powerRating(), g.armorRating())
			other := d.Cuts[1-route]
			for i, trial := range []*pilgrimage{control, p} {
				start, kills, combat := trial.f.Elapsed, trial.kills, trial.combat
				trial.low = 100
				trial.route("roads", "brine_down", "rowan_down", other.Site)
				trial.checkpoint("Second impression")
				checkName(trial, i == 1)
				if trial.wipes != 0 || trial.kills <= kills || !trial.f.done(other.forHero(trial.f.Lineup[trial.f.Leader]).ID) || trial.f.Equipment[prior].Equipped != (i == 1) {
					trial.fail("lost pattern or equipment")
				}
				t.Logf("Other seam %s worn=%t in %.1fs, %.1fs combat, %d kills, %d%% min HP", home, i == 1, trial.f.Elapsed-start, float64(trial.combat-combat)/10, trial.kills-kills, trial.low)
			}
		})
	}
}
