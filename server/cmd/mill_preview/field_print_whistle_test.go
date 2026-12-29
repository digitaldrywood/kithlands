package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestEarnPrintTrail(t *testing.T) {
	path := os.Getenv("KITHLANDS_PRINT_ROAD")
	if path == "" {
		t.Skip("requires a public L13 Rook save before the watch lesson")
	}
	for i, variant := range []string{"solo", "trio"} {
		t.Run(variant, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, path, "trail-"+variant)
			c := p.campaign
			if c.f.heroLevel("rook") < 13 || c.f.done("last_round_rook") || len(c.f.PaidQuests) < 20 {
				c.fail("expected earned Dusk Knight candidate")
			}
			recallDrillPilot(c)
			if i == 0 {
				c.turn("class:mira:cleave")
				c.turn("class:fenn:anchor")
				c.turn("class:rook:leech")
			} else {
				c.turn("class:rook:leech")
				c.turn("class:alden:chain")
				c.turn("swap:alden")
			}
			lead := c.f.roleIndex(tank)
			c.input(fieldCommand{Leader: &lead})
			c.visit("camp")
			if c.f.Lineup[c.f.Leader] != "rook" || c.f.Progress.Size != 1+2*i {
				t.Fatalf("wrong formation %v", c.f.Lineup)
			}
			start := c.f.Elapsed
			pilotPrints(c, i)
			p.checkpoint("Read the glass")
			save("lesson")
			for _, post := range []string{"bridge", "road", "marsh", "bridge"} {
				site := "utility_print_" + post
				c.visit(site)
				card := c.v.Council
				if card == nil {
					c.fail("missing tracks")
				}
				var chest string
				for _, id := range []string{"cache", "altar", "crown", "abbey"} {
					if strings.Contains(card.Clue, c.f.place(id).Name) {
						chest = id
						break
					}
				}
				if chest == "" || c.f.Refill[chest] != 0 {
					c.fail("no new trail " + card.Clue)
				}
				c.tick("reply:" + card.Replies[0].ID)
				c.visit(chest)
				if c.f.Refill[chest] == 0 {
					c.fail("chest unreachable " + chest)
				}
			}
			p.checkpoint("Four hoards opened")
			c.visit("utility_print_bridge")
			save("empty")
			t.Logf("Dusk Knight %s actual trail %.1fs with %d kills", variant, c.f.Elapsed-start, c.kills)
			c.visit("camp")
			p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
			p.checkpoint("At Tally House")
			save("customs")
		})
	}
}

func TestEarnedWatchWhistle(t *testing.T) {
	dir := os.Getenv("KITHLANDS_WHISTLE_DIR")
	if dir == "" {
		t.Skip("requires the two earned glass trails")
	}
	for _, variant := range []string{"solo", "trio"} {
		t.Run(variant, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, filepath.Join(dir, "trail-"+variant+"-customs.json"), "whistle-"+variant)
			c := p.campaign
			u, base, ok := c.f.currentUtility()
			w := u.whistle
			if !ok || w == nil || !c.f.done(base.ID) || c.f.heroLevel("rook") < 13 {
				c.fail("not a trained Rook")
			}
			q := w.quest(c.f, base)
			start, xp, gold := c.f.Elapsed, c.f.Progress.XP, c.f.Gold
			c.acceptQuest(q.ID)
			if row := c.utilityRow(q.ID); !row.Local || row.Objective != q.Objective {
				c.fail("incorrect local directions " + row.Objective)
			}
			c.visit(q.To)
			save("rack")
			c.utilityUse(q.To, 1)
			if c.f.progress(q) != 0 {
				c.fail("wrong boot")
			}
			c.utilityUse(q.To, 0)
			p.checkpoint("Stamped heel")
			c.visit(w.Steps[1].Site)
			save("brush")
			c.utilityUse(w.Steps[1].Site, 0)
			fork := w.Steps[2].Site
			c.visit(fork)
			save("fork")
			if c.v.Council == nil {
				c.fail("missing fork")
			}
			clue := c.v.Council.Clue
			east := strings.Contains(clue, "single groove") == strings.Contains(clue, "One groove heads east")
			side := 0
			if east {
				side = 1
			}
			run := func(k int, wrong bool) {
				c.utilityUse(fork, k)
				a := c.v.LessonActor
				if a == nil || a.Name != w.Runner.Name || a.Seconds <= 0 {
					c.fail("missing pursuit")
				}
				if !wrong {
					save("start")
					for range 7 {
						eliteWalk(c, w.End[k])
					}
					p.checkpoint("Cage Walk pursuit")
					save("pursuit")
					if c.v.LessonActor == nil || c.v.LessonActor.Seconds >= a.Seconds {
						c.fail("pursuit reset")
					}
				}
				for range 150 {
					if c.f.Marks[watchRace] == 0 {
						break
					}
					eliteWalk(c, w.End[k])
				}
				if c.f.Marks[watchRace] != 0 || wrong != (c.f.progress(q) == 2) {
					c.fail("wrong interception " + clue)
				}
			}
			if variant == "solo" {
				c.utilityUse(fork, side)
				for range 150 {
					if c.f.Marks[watchRace] == 0 {
						break
					}
					c.tick("")
				}
				if c.f.progress(q) != 2 || c.utilityRow(q.ID).Objective != w.Retry {
					t.Fatalf("timeout progress %d watch %d marked %d objective %q wanted %q", c.f.progress(q), c.f.Marks[watchRace], c.f.Marks[q.Event+":end"], c.utilityRow(q.ID).Objective, w.Retry)
				}
				run(1-side, true)
				p.checkpoint("Honest runner")
				save("retry")
			}
			run(side, false)
			if c.f.progress(q) != 3 || c.f.watchRunner() != nil {
				c.fail("missed whistle")
			}
			save("caught")
			c.visit(q.NPC)
			c.claim(q.ID)
			p.checkpoint("Nell’s whistle")
			if c.f.Progress.XP != xp || c.f.Gold != gold || !c.f.done(q.ID) {
				c.fail("unearned pay")
			}
			t.Logf("Whistle %s %.1fs %.1fm", variant, c.f.Elapsed-start, c.walked)
			c.visit(q.To)
			save("service")
			c.utilityUse(q.To, 0)
			message := c.v.Message
			if !strings.Contains(message, w.Gear) || !strings.Contains(message, "Lamp snuffer") {
				c.fail("wrong target " + message)
			}
			save("bearing")
			c.visit("toll_pier_dive_lamp")
			var id string
			for _, pile := range c.v.Loot {
				if pile.Name == "Lamp snuffer" && slices.ContainsFunc(pile.Items, func(g fieldItem) bool { return g.Slot != "" }) {
					id = pile.ID
				}
			}
			if id == "" {
				c.fail("lost equipment")
			}
			c.turn("approach-loot:" + id)
			for range 40 {
				if c.f.lootWalk == nil {
					break
				}
				c.tick("")
			}
			c.turn("loot:" + id + ":all")
			if slices.ContainsFunc(c.f.Drops, func(d lootPile) bool { return d.ID == id }) {
				c.fail("could not collect marked gear")
			}
			c.utilityUse(w.Steps[1].Site, 0)
			if c.v.Message == message || strings.Contains(c.v.Message, "Lamp snuffer · "+w.Gear) {
				c.fail("stale drop")
			}
			save("updated")
			t.Logf("Recovered %s, now %s", message, c.v.Message)
		})
	}
}

func TestWatchGlassRevival(t *testing.T) {
	for _, hero := range []string{"rook", "vara", "sol"} {
		t.Run(hero, func(t *testing.T) {
			f := utilityPilot(t, hero, "leech", -1).f
			u, base, _ := f.currentUtility()
			w := u.whistle
			q := w.quest(f, base)
			f.questItem("done:"+base.ID, 1)
			if len(f.appendClassUtility(nil)) != 1 {
				t.Fatal("early offer")
			}
			f.awardXP(f.rules.Levels[12] - f.Progress.XP)
			f.rest(&f.Progress)
			if len(f.appendClassUtility(nil)) != 2 {
				t.Fatal("no followup")
			}
			f.questItem("done:"+q.ID, 1)
			post := f.place("utility_print_bridge")
			f.warp(post.point)
			f.Drops = nil
			if w.report(f, post.point) != w.Empty {
				t.Fatal("empty roads")
			}
			f.drop(lootPile{point: f.place("salt_camp").point, Name: "Distant", Gold: 1})
			if w.report(f, post.point) != w.Empty {
				t.Fatal("crossed disconnected map")
			}
			f.drop(lootPile{point: f.place("cache").point, Name: "Cache", Gold: 1})
			f.graveyards = true
			if !f.fall() {
				t.Fatal("no fall")
			}
			v := pulse(f, fieldCommand{Action: "recovery:release"})
			if v.Afterlife == nil || v.Afterlife.Stage != "spirit" || len(v.Loot) != 0 {
				t.Fatal("wrong spirit view")
			}
			pulse(f, fieldCommand{Action: "recovery:walk"})
			waitFor(t, f, f.canReclaim)
			pulse(f, fieldCommand{Action: "recovery:reclaim"})
			f = reloadOrders(t, f)
			use(t, f, post.ID)
			card := f.utilityCard()
			if card == nil || len(card.Replies) != 2 {
				t.Fatal("lost trail or missing search")
			}
			f.reply("reply:" + card.Replies[1].ID)
			if !strings.Contains(f.Progress.Message, "Cache") || len(f.Drops) != 2 {
				t.Fatal("lost reachable drop", f.Progress.Message)
			}
		})
	}
}
