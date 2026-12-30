package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLineRescue(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[4] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warpInFormation(f.place("winter_pilot").point)
	if f.questAction("quest:accept:" + lineQuest) {
		t.Fatal("before Tern")
	}
	f.questItem("done:winter_light", 1)
	f.warp(f.place(lineStation).point)
	if f.surveyLiftCard(f.place(lineStation)) != nil || f.foe(captainMinn) != nil {
		t.Fatal("uninvited captain")
	}
	f.warpInFormation(f.place("winter_pilot").point)
	if !f.questAction("quest:accept:" + lineQuest) {
		t.Fatal("unavailable after Tern")
	}
	f.warp(f.place(lineStation).point)
	f.detourHost = lineStation
	f.surveyLiftReply("reply:toll:" + lineStation + ":pull")
	if f.Marks[lineEvent] != 0 || f.foe(captainMinn) != nil {
		t.Fatal("skipped lookout")
	}
	f.questItem(lineEvent, 2)
	f.surveyLiftReply("reply:toll:" + lineStation + ":pull")
	if !f.minnActive() || f.foe(captainMinn) == nil {
		t.Fatal("no captain")
	}
	f = reloadOrders(t, f)
	e := f.foe(captainMinn)
	if e == nil {
		t.Fatal("lost captain after reload")
	}
	f.graveyards = true
	e.Chasing = true
	for i := range f.Progress.Size {
		f.hurtBy(e, i, 5000, true, e.Name)
	}
	if !f.departed() {
		t.Fatal("missing wipe")
	}
	pulse(f, fieldCommand{Action: "recovery:release"})
	pulse(f, fieldCommand{Action: "recovery:revive"})
	if f.departed() || !f.minnActive() || f.foe(captainMinn) == nil || f.foe(captainMinn).HP != e.MaxHP {
		t.Fatal("wipe did not reset captain")
	}
	f.warp(f.place(lineStation).point)
	f.hit(e, f.Leader, 2*e.HP, "strike")
	f = reloadOrders(t, f)
	if f.Marks[lineEvent] != 4 || f.foe(captainMinn) != nil {
		t.Fatal("defeated captain returned")
	}
}

func TestLineRescueRations(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[4] - f.Progress.XP)
	f.rest(&f.Progress)
	f.questItem("done:winter_light", 1)
	f.questItem("accepted:"+lineQuest, 1)
	f.questItem(lineEvent, 1)
	f.warp(f.place(lineNet).point)
	f.detourHost = lineNet
	item := f.secondToll.survey.Rescue.Food
	f.setCount(item, 1)
	feed := "reply:toll:" + lineNet + ":feed"
	f.surveyLiftReply(feed)
	if f.Marks[lineEvent] != 1 {
		t.Fatal("skipped cistern guards")
	}
	for _, id := range []string{"vault_flood", "vault_flood_sentry"} {
		e := f.foe(id)
		f.hit(e, f.Leader, 2*e.HP, "strike")
	}
	f.memories = append(f.memories, questDef{ID: "pending_ration", Item: item, Goal: 1})
	f.questItem("accepted:pending_ration", 1)
	f.detourHost = lineNet
	f.surveyLiftReply(feed)
	if f.Marks[lineEvent] != 1 || f.count(item) != 1 {
		t.Fatal("spent a promised ration")
	}
	f.setCount(item, 2)
	f.detourHost = lineNet
	f.surveyLiftReply(feed)
	f.surveyLiftReply(feed)
	if f.Marks[lineEvent] != 2 || f.count(item) != 1 || f.Marks[lineHelp] != 1 {
		t.Fatalf("invalid ration payment %d %d", f.Marks[lineEvent], f.count(item))
	}
	g := reloadOrders(t, f)
	if g.lineSwings()[1].Name != g.secondToll.survey.Rescue.Help.Name || g.Marks[lineHelp] != 1 {
		t.Fatal("lost crew after reload")
	}
}

func TestEarnedLineRescue(t *testing.T) {
	root := os.Getenv("KITHLANDS_LINE_SAVES")
	if root == "" {
		t.Skip("set KITHLANDS_LINE_SAVES to an empty directory")
	}
	for _, mode := range []string{"solo", "trio"} {
		t.Run(mode, func(t *testing.T) {
			var c *campaign
			if replay := os.Getenv("KITHLANDS_LINE_REPLAY"); replay != "" {
				c = ferryCheckpoint(t, restSaveCopy(t, filepath.Join(replay, mode+"-start.json")))
				c.dodgeWarnings = true
			} else {
				c = pilotFounder(t, "cleave")
				pilotLesson(c)
				pilotSupply(c)
				p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "line.json"), continuous: true, bonds: 1}
				if mode == "trio" {
					for _, id := range []string{"rook", "mira"} {
						p.visit("camp")
						p.recruit(id)
					}
					p.orders()
				} else {
					p.prepared = true
					p.collectNearby = true
					p.patrolQuests("letter")
					p.patrolQuests("watch")
					p.refit()
					p.route("market", "buy:potion", "buy:potion")
				}
				p.visit("roads")
				pilotTern(c, ternWest, false)
			}
			f := c.f
			c.collectNearby = true
			c.provisioned = true
			save := func(name string) {
				path := filepath.Join(root, mode+"-"+name+".json")
				if _, err := os.Lstat(path); !os.IsNotExist(err) {
					t.Fatal(path)
				}
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
			}
			item := pilotValeLine(c, mode, save)
			if os.Getenv("KITHLANDS_DOOR") == "1" {
				pilotDoor(c, mode == "trio", save)
			}
			c.visit("brine_down")
			c.visit("winter_wright")
			c.acceptQuest("winter_spar")
			gold := f.Gold
			c.visit("toll_pier_ice_account")
			save("bill")
			replyPier(c, "toll_pier_ice_account", ":original")
			if f.Gold != gold || f.Marks["tern:winter_spar"] != 2 {
				c.fail("missing original")
			}
			c.visit("winter_wright")
			c.claim("winter_spar")
			if os.Getenv("KITHLANDS_DOOR") == "1" {
				pilotDoorPayoff(c, mode == "trio", save)
			}
			g := reloadOrders(t, f)
			if !g.done(lineQuest) || g.rewardLoadout(g.hero(g.Lineup[g.Leader])).worn[item.Slot].ID != item.ID || g.foe(captainMinn) != nil {
				t.Fatal("invalid rescue reload")
			}
		})
	}
}

func pilotValeLine(c *campaign, mode string, save func(string)) fieldItem {
	t, f := c.t, c.f
	nearby, provisioned := c.collectNearby, c.provisioned
	c.collectNearby, c.provisioned = true, true
	defer func() { c.collectNearby, c.provisioned = nearby, provisioned }()
	guide := func(want string) {
		t.Helper()
		for _, row := range c.v.Quests {
			if row.ID == lineQuest {
				if row.Action != "use:"+want {
					t.Errorf("route to %s: got %s %s", want, row.Action, row.Objective)
				}
				return
			}
		}
		t.Errorf("missing guidance to %s", want)
	}
	save("start")
	start, enc, kills := f.Elapsed, c.encounters, c.kills
	t.Logf("measure %s level %d at Tern", mode, c.v.Level)
	c.visit("winter_pilot")
	c.acceptQuest(lineQuest)
	guide("brine_back")
	c.visit("brine_back")
	if mode == "solo" {
		c.visit("market")
		c.turn("buy:ration")
	}
	c.visit("gateway")
	save("entry")
	guide(lineStation)
	pierChoice(c, lineStation, ":cut")
	guide(lineNet)
	c.visit(lineNet)
	save("net")
	before := f.count("ration")
	if mode == "solo" {
		replyPier(c, lineNet, ":feed")
		if f.count("ration") != before-1 || f.Marks[lineHelp] != 1 {
			t.Fatal("missed supper")
		}
	} else {
		replyPier(c, lineNet, ":walk")
		if f.count("ration") != before || f.Marks[lineHelp] != 0 {
			t.Fatal("spent supper")
		}
	}
	c.visit(lineStation)
	save("signal")
	replyPier(c, lineStation, ":pull")
	save("captain")
	fightStart := f.Elapsed
	cast := ""

	for range 400 {
		if f.Marks[lineEvent] >= 4 {
			break
		}
		if e := f.foe(captainMinn); e != nil && e.Cast != "" && e.Cast != cast {
			cast = e.Cast
			t.Logf("Captain %.1fs · %s", f.Elapsed-fightStart, cast)
		}
		if c.v.Combat {
			c.fight()
		} else {
			c.turn("engage:" + captainMinn)
		}
	}
	if f.Marks[lineEvent] != 4 {
		c.fail("captain survived")
	}
	t.Logf("Captain %s %.1fs", mode, f.Elapsed-fightStart)
	pierChoice(c, lineStation, ":take")
	guide("vault_exit")
	c.visit("vault_exit")
	guide("roads")
	c.visit("roads")
	c.visit("winter_pilot")
	save("ready")
	c.tick("talk:" + lineQuest)
	if c.v.Council == nil || c.v.Council.Errand == nil || len(c.v.Council.Errand.Choices) != 2 {
		c.fail("missing line reward")
	}
	n := len(f.Equipment)
	if c.choosePartyKit() {
		if !f.done(lineQuest) || len(f.Equipment) != n+1 || f.Equipment[n].Slot != "shoulders" {
			c.fail("unpaid crew fitting")
		}
		save("worn")
		return f.Equipment[n]
	}
	for _, reply := range c.v.Council.Replies {
		if strings.HasPrefix(reply.ID, "complete:"+lineQuest+":Oak") {
			c.tick("reply:" + reply.ID)
			break
		}
	}
	if !f.done(lineQuest) || len(f.Equipment) != n+1 {
		c.fail("unpaid crew")
	}
	item := f.Equipment[n]
	kit := f.rewardLoadout(f.hero(f.Lineup[f.Leader]))
	change := f.comparison(item, &kit)
	if item.Slot != "shoulders" || !bandImprovement(change) {
		t.Errorf("not an upgrade %s", rewardComparison(change))
	}
	c.turn("equip:" + item.ID)
	if f.rewardLoadout(f.hero(f.Lineup[f.Leader])).worn[item.Slot].ID != item.ID {
		c.fail("could not equip")
	}
	save("worn")
	t.Logf("measure %s +%.1fs %d encounters %d kills %d downs %s %s", mode, f.Elapsed-start, c.encounters-enc, c.kills-kills, c.downs, item.Name, rewardComparison(change))
	return item
}
