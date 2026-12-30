package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRoadSupper(t *testing.T) {
	if f := fresh(t); f.upperKitchen() {
		t.Fatal("starter kitchen")
	}
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	pulse(f, fieldCommand{Init: true})
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.rest(&f.Progress)
	f.openSchool()
	f.warp(f.place(courtLarder).point)
	s := f.secondToll.dive.Supper
	f.Gold = s.Cost
	f.setCount(s.Food, s.Portions)
	f.setCount(s.Drink, 1)
	action, _, _ := f.supperOrder()
	f.buyProvisions(courtLarder, action)
	if f.Marks[roadSupper] != 0 {
		t.Fatal("packed before Mint")
	}
	f.questItem("done:salt_wages", 1)
	f.Gold = 0
	action, _, _ = f.supperOrder()
	f.buyProvisions(courtLarder, action)
	if f.Marks[roadSupper] != 0 || f.count(s.Drink) != 1 {
		t.Fatal("unpaid")
	}
	f.saveTraining(s.Trade, tradeTraining{Skill: s.Skill, Cap: 75})
	f.buyProvisions(courtLarder, action)
	if f.Marks[roadSupper] != 0 {
		t.Fatal("stale terms")
	}
	action, _, cost := f.supperOrder()
	if cost != 0 {
		t.Fatal("cook charged")
	}
	for i := range f.supplyLessons {
		l := &f.supplyLessons[i]
		if l.recipe.Output == s.Food {
			q := l.forHero(f.Lineup[f.Leader])
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(q.Event, 1)
			f.buyProvisions(courtLarder, action)
			if f.Marks[roadSupper] != 0 || f.count(s.Food) != s.Portions || f.count(s.Drink) != 1 {
				t.Fatal("promised food spent")
			}
			delete(f.Marks, "accepted:"+q.ID)
			delete(f.Marks, q.Event)
			break
		}
	}
	f.buyProvisions(courtLarder, action)
	f.buyProvisions(courtLarder, action)
	if f.Marks[roadSupper] != 1 || f.count(s.Drink) != 0 || f.count(s.Food) != 0 || f.Gold != 0 {
		t.Fatal("cook failed", f.Progress.Message)
	}
	ticket := f.supperTicket()
	f.Mana[0] = 20
	f.serveMeal(ticket)
	if f.Marks[roadSupper] != 1 {
		t.Fatal("outside region")
	}
	rail := f.reins.Stops[0]
	f.warp(f.place(rail).point)
	f.Mana[0] = 66
	f.serveMeal(ticket)
	if f.Marks[roadSupper] != 1 || f.Mana[0] != 66 {
		t.Fatal("needless meal")
	}
	f.Mana[0] = 35
	old := f.Lineup[0]
	f.Lineup[0] = "mira"
	f.serveMeal(ticket)
	f.Lineup[0] = old
	if f.Marks[roadSupper] != 1 || f.Mana[0] != 35 {
		t.Fatal("stale party command")
	}
	f.Foes[0].Chasing = true
	f.serveMeal(ticket)
	f.Foes[0].Chasing = false
	if f.Marks[roadSupper] != 1 {
		t.Fatal("ate in combat")
	}
	f.serveMeal(ticket)
	f.serveMeal(ticket)
	if f.Marks[roadSupper] != 0 || f.Mana[0] != 55 {
		t.Fatal("wrong recovery", f.Mana, f.Progress.Message)
	}
	f.warp(f.place(courtLarder).point)
	f.give(s.Food, s.Portions)
	f.give(s.Drink, 1)
	f.buyProvisions(courtLarder, action)
	if f.Marks[roadSupper] != 0 {
		t.Fatal("replayed purchase")
	}
	freshOrder, _, _ := f.supperOrder()
	f.buyProvisions(courtLarder, freshOrder)
	f.warp(f.place(rail).point)
	f.serveMeal(ticket)
	if f.Marks[roadSupper] != 1 || f.Mana[0] != 55 {
		t.Fatal("stale ticket spent new food")
	}
}

func TestEarnedRoadSupper(t *testing.T) {
	root := os.Getenv("KITHLANDS_SUPPER_REPLAY")
	if root == "" {
		t.Skip("point KITHLANDS_SUPPER_REPLAY at TestEarnedLongRein rail saves")
	}
	dir := trialBandDir(t)
	for k, name := range []string{"orchard", "islands"} {
		t.Run(name, func(t *testing.T) {
			g := testGame(t)
			if k == 0 {
				g = trialGame20(t)
			}
			p, save := earnedDrillWithGame(t, g, dir, filepath.Join(root, name+"-rail.json"), name)
			c := p.campaign
			c.budget = &journeyBudget{}
			f := c.f
			p.previous = f.Elapsed
			s := f.secondToll.dive.Supper
			rail := f.reins.Stops[k]
			gold, food, water := f.Gold, f.count(s.Food), f.count(s.Drink)
			if f.Marks[roadSupper] != 0 || f.Marks[supperLot] != 0 {
				t.Fatal("expected old save")
			}
			c.visit(rail)
			save("order")
			action, _, cost := f.supperOrder()
			replyPier(c, rail, ":"+f.Lineup[f.Leader]+":"+action)
			if c.wear.supplies != cost || f.Gold != gold-cost || f.count(s.Food) != food-s.Portions || f.count(s.Drink) != water-1 || f.Marks[roadSupper] != 1 {
				t.Fatal("pack", f.Progress.Message)
			}
			p.checkpoint("Packed supper")
			f = c.f
			if f.Marks[roadSupper] != 1 {
				t.Fatal("lost pack on reload")
			}
			save("packed")
			targets := [][]string{{"leat_mite"}, {"shoal_slug", "shoal_hound"}}[k]
			for i, id := range targets {
				kills := c.kills
				e := f.foe(id)
				c.input(fieldCommand{Go: true, point: e.point})
				for range 200 {
					if c.v.Combat || f.anchor().dist(e.point) < 10 {
						break
					}
					c.tick("")
				}
				c.tick("engage:" + id)
				for range 500 {
					if c.wipes > 0 || !c.v.Combat && c.kills > kills {
						break
					}
					c.fight()
				}
				if c.wipes > 0 || c.v.Combat || c.kills == kills {
					c.fail("supper encounter " + id)
				}
				save(id)
				hp, mp := f.Progress.HP, f.Mana
				action = ""
				for _, item := range c.v.Inventory {
					if item.ID == roadSupper && strings.HasPrefix(item.Serve, "serve:") {
						action = item.Serve
					}
				}
				if action == "" {
					t.Fatal("missing Serve in Bags")
				}
				c.tick(action)
				t.Logf("after %s %d kills %.1fs gold %d→%d food %d→%d water %d→%d HP %v→%v mana %.1f→%.1f: %s", id, c.kills, f.Elapsed-p.previous, gold, f.Gold, food, f.count(s.Food), water, f.count(s.Drink), hp, f.Progress.HP, mp, f.Mana, f.Progress.Message)
				if f.Marks[roadSupper] == 0 {
					break
				}
				if c.budget.supplies.pulses != 0 || i+1 == len(targets) {
					t.Fatal("meal held", f.Progress.Message)
				}
				save("held")
			}
			if c.budget.supplies.pulses != 1 || c.budget.supplies.hp+c.budget.supplies.mana < s.Recover-1 {
				t.Fatal("missing supply effect", c.budget.supplies)
			}
			save("shared")
			p.checkpoint("After supper")
			if c.f.Marks[roadSupper] != 0 || c.f.Marks[supperLot] != 1 {
				t.Fatal("spent supper returned")
			}
		})
	}
}
