package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLostCoals(t *testing.T) {
	for i, job := range []string{"flame", "ward"} {
		t.Run(job, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			path := filepath.Join(t.TempDir(), "coal.json")
			f, err := g.newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			save := func(tag string) {
				if out := os.Getenv("KITHLANDS_COAL_SAVES"); out != "" {
					file := filepath.Join(out, job+"-"+tag+".json")
					if _, err := os.Stat(file); !os.IsNotExist(err) {
						t.Fatal("existing capture", file)
					}
					if err := f.save(file); err != nil {
						t.Fatal(err)
					}
				}
			}
			resume := func() {
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				f, err = g.newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				c.f = f
				c.tick("")
			}
			c.tick("create:rook:" + job)
			if f.soloID() != "rook" || c.v.XP != 0 || c.v.Level != 1 {
				t.Fatal("expected fresh Rook")
			}
			for range 500 {
				if v := c.v.Council; v != nil && len(v.Replies) == 2 && v.Replies[1].ID == "lostcoals:begin" {
					break
				}
				switch {
				case c.v.Combat:
					c.fight()
				case c.f.pending != "" || c.v.Remaining > 0:
					c.turn("")
				case c.v.Trial != nil:
					v := c.v.Trial
					route := v.solution(v.Board)
					if len(route) == 0 || v.Guided {
						c.fail("unsolved trial " + v.Kind)
					}
					c.turn(v.Serial + route[:1])
				default:
					c.turn(c.storyCommand())
				}
			}
			if chapterReply("rook", c.v.Council) != "reply:homecoming:rook" {
				c.fail("no return card")
			}
			save("offer")
			start, walk := f.Elapsed, c.walked
			c.turn("reply:lostcoals:begin")
			if f.lostCoalStep() == nil {
				c.fail("missing trail")
			}
			if i == 1 {
				c.visit(f.story("rook").stepID(homecoming))
				c.turn("reply:lostcoals:cancel")
				if f.lostCoalStep() != nil || chapterReply("rook", c.v.Council) == "" {
					c.fail("cancel failed")
				}
				c.turn("reply:lostcoals:begin")
			}
			for j, s := range f.nursery.LostCoals.Steps {
				if c.v.Story.Action != "use:"+s.Site || c.v.Story.Beacon == nil || c.v.Story.Beacon.ID != s.Site {
					t.Fatalf("misdirected at %s, %q", s.Site, c.v.Story.Action)
				}
				c.visit(s.Site)
				card := c.v.Council
				if card == nil || len(card.Replies) != 2 {
					t.Fatalf("no trail at %s %+v", s.Site, card)
				}
				save(s.Site)
				choice := s.Correct
				if j == 2 {
					choice = i
					if !strings.Contains(card.Replies[choice].Preview, "+") {
						t.Fatal("missing preview", card)
					}
				} else if i == 1 {
					c.turn("reply:" + card.Replies[1-choice].ID)
					if c.v.Council == nil || c.v.Council.Question != s.Hint {
						c.fail("missing retry")
					}
				}
				action := "reply:" + card.Replies[choice].ID
				c.turn(action)
				c.turn(action)
				if j == 1 && i == 1 {
					resume()
				}
			}
			e := f.coalEnding()
			if e == nil || e.Station != f.nursery.LostCoals.Ends[i].Station {
				c.fail("missing choice")
			}
			tmt := f.economy.Artifice.Socket[e.Station]
			c.visit(f.story("rook").stepID(homecoming))
			if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, e.Finish) || len(c.v.Council.Replies) != 1 {
				c.fail("missing homecoming")
			}
			save("return")
			preview := c.v.Council.Errand.Bonus
			c.turn("reply:homecoming:rook")
			if !f.completedOrigin("rook") || f.soloID() != "" || c.downs != 0 {
				c.fail("not home")
			}
			save("camp")
			t.Logf("solo %s %.1fs %.1fm before prints, +%.1fs %.1fm trail, %s %s", job, start, walk, f.Elapsed-start, c.walked-walk, tmt.Name, preview)
			resume()
			var charm fieldItem
			for _, item := range f.Equipment {
				if item.Heirloom == "rook" {
					charm = item
				}
			}
			if charm.ID == "" || charm.Gem != tmt.Name || charm.Equipped || charm.Enchant != "" || f.charmEffect(charm) != "" {
				t.Fatalf("unexpected heirloom %+v", charm)
			}
			kit := f.rewardLoadout(f.hero("rook"))
			if !strings.Contains(preview, rewardComparison(f.comparison(charm, &kit))) {
				t.Fatalf("preview %s != awarded %+v", preview, charm)
			}
			c.turn("equip:" + charm.ID)
			if f.rewardLoadout(f.hero("rook")).worn["charm"].ID != charm.ID {
				t.Fatal("unable to equip")
			}
			p := &pilgrimage{campaign: c, path: path, continuous: true}
			p.study("Enchanting", "Alchemy")
			p.route("camp", "story:visit:rook")
			pilotNursery(c)
			nurseryInput(c, f.nursery.Brother.Site, 0)
			if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, e.Echo) {
				c.fail("missing sister visit")
			}
			save("echo")
			c.turn("reply:nursery:bye")
			c.turn("story:leave")
			c.provisioned = true
			c.collectNearby = true
			p.route("market", "sell:amber")
			if i == 0 {
				p.route("well", "blossom", "market")
				if f.count("sage") < 2 {
					p.visit("well")
				}
				p.visit("bench")
			} else {
				p.route("fern", "silver", "blossom", "well")
				if f.count("fern") < 2 {
					p.visit("fern")
				}
				p.visit("smith")
			}
			bench := []string{"craft", "forge"}[i]
			before := f.Gold
			save("bench")
			c.turn("enchant:" + charm.ID + ":" + bench)
			if f.charmEffect(f.rewardLoadout(f.hero("rook")).worn["charm"]) == "" {
				t.Fatalf("no activation %q at %s money %d goods %v", c.v.Message, c.v.Station, f.Gold, f.Goods)
			}
			t.Logf("%s activated at %.1fs for %dg. %s", job, f.Elapsed, before-f.Gold, f.charmEffect(f.rewardLoadout(f.hero("rook")).worn["charm"]))
			save("enchanted")
			testCoalTrigger(t, f, charm, i)
			resume()
			kept := f.rewardLoadout(f.hero("rook")).worn["charm"]
			if kept.Gem != charm.Gem || kept.Enchant == "" || f.chronicleReward(f.story("rook")).ID != "" || f.rewardLoadout(f.hero("rook")).worn["charm"] != kept {
				t.Fatal("lost or replaced treated charm")
			}
			delete(f.Marks, "heirloom:rook")
			resume()
			card := f.homecomingCard(f.story("rook"))
			if card.Errand.Item != "" || len(card.Replies) != 1 || f.chronicleReward(f.story("rook")).ID != "" || f.rewardLoadout(f.hero("rook")).worn["charm"] != kept || f.Marks["heirloom:rook"] != 1 {
				t.Fatal("legacy charm was offered again or modified")
			}
		})
	}
}

func testCoalTrigger(t *testing.T, f *fieldSession, charm fieldItem, i int) {
	t.Helper()
	bench := []string{"craft", "forge"}[i]
	e := f.economy.Artifice.Enchant[bench]
	item := f.rewardLoadout(f.hero("rook")).worn["charm"]
	if item.Enchant != e.Name || item.Gem != charm.Gem || f.charmEffect(item) == "" {
		t.Fatal("activation", item.Enchant, f.Progress.Message)
	}
	f.Progress.HP[0] -= 10
	for _, s := range f.rules.Skills {
		if _, primary := f.rules.BasicSkills[s.ID]; primary && f.roleIndex(s.Owner) == 0 {
			f.Cooldowns[s.ID] = 3
		}
	}
	f.events = nil
	f.triggerTrinkets(uint8(i), uint8(1-i))
	if len(f.events) > 0 {
		t.Fatal("wrong trigger")
	}
	f.triggerTrinkets(uint8(1-i), uint8(i))
	for _, ev := range f.events {
		if ev.Kind == "technique" && ev.Label == charm.Gem {
			return
		}
	}
	t.Fatalf("no effect %q %+v", f.charmEffect(item), f.events)
}
