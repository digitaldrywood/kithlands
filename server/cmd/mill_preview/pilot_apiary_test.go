package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func pilotApiary(c *campaign) {
	c.t.Helper()
	if c.f.errandID() != "mira" || c.f.activeLevel() < 3 {
		c.fail("expected a level three or higher visit to Briarwell")
	}
	pilotApiaryRoute(c, false)
}

func pilotApiaryRoute(c *campaign, early bool) {
	c.t.Helper()
	hidden, team := c.v.HideObjective, c.f.Lineup
	job := c.f.hero("mira").ClassID
	start, walked, xp, kills := c.f.Elapsed, c.walked, c.f.Progress.XP, c.kills
	say := func(site string, choice int) {
		c.t.Helper()
		target := "use:apiary_" + site
		c.approachQuest(target)
		c.turn(target)
		if c.f.detourHost != "apiary_"+site || c.v.Council == nil || len(c.v.Council.Replies) <= choice || choice < 0 {
			c.fail("missing apiary choice at " + site + " · " + c.v.Message)
		}
		c.turn("reply:" + c.v.Council.Replies[choice].ID)
		if c.v.HideObjective != hidden || c.f.Lineup != team {
			c.fail("unexpected party or tracking change at " + site)
		}
	}
	row := func(id string) journalEntry {
		c.t.Helper()
		i := slices.IndexFunc(c.v.Quests, func(q journalEntry) bool { return q.ID == id })
		if i < 0 {
			c.fail("missing local journal entry " + id)
		}
		return c.v.Quests[i]
	}
	offer := func(id string, level int) {
		c.t.Helper()
		if early {
			pilotAdvanceOrigin(c, "mira", "apiary_tray", level)
		}
		start, walked, xp, kills = c.f.Elapsed, c.walked, c.f.Progress.XP, c.kills
		q := row(id)
		if !q.Offer || q.Level != level || q.Action != "use:apiary_tray" || c.v.QuestHosts["apiary_tray"] != "offer" {
			c.fail("missing Lyra offer " + id)
		}
		if !hidden {
			c.turn("pin:" + id)
			if c.v.Pinned != id || c.v.Guidance != id || len(c.f.path) > 0 {
				c.fail("pin moved the hero or missed " + id)
			}
		}
		c.t.Logf("unlock %s · %.1fs · level %d · XP %d · chapter %d", id, c.f.Elapsed, c.v.Level, c.f.Progress.XP, c.f.Chapters["mira"])
		say("tray", 0)
		if row(id).Offer || c.v.QuestHosts["apiary_tray"] != "active" {
			c.fail("could not accept " + id)
		}
	}
	finish := func(id string) {
		c.t.Helper()
		if !row(id).Ready || c.v.QuestHosts["apiary_tray"] != "ready" {
			c.fail("missing turn in for " + id)
		}
		say("tray", 0)
		reward := c.f.PaidQuests[id]
		if !c.f.done(id) || reward.Loot == "" || reward.Name == "" {
			c.fail("missing receipt " + id)
		}
		c.t.Logf("B03 %s · %s · %.1fs at %.1fs · %.1fm on foot · XP %d→%d · kills %d · tracking=%t · %s", id, job, c.f.Elapsed-start, c.f.Elapsed, c.walked-walked, xp, c.f.Progress.XP, c.kills-kills, !hidden, reward.Loot)
	}
	offer("apiary_taste", 1)
	say("pip", 0)
	say("nera", 0)
	say("wren", 0)
	if c.v.Apiary == nil || c.v.Apiary.Tasted != 7 {
		c.fail("missing sample results")
	}
	labels := []string{"reed", "bell", "thorn"}
	sweet := -1
	for _, line := range strings.Split(row("apiary_taste").Description, "\n") {
		if strings.Contains(line, "that’s sweet") || strings.Contains(line, "that sweetness") || strings.Contains(line, "A little sweetness") {
			sweet = slices.Index(labels, strings.ToLower(strings.Fields(line)[0]))
		}
	}
	if sweet < 0 {
		c.fail("cannot identify sweet jar in tasting notes")
	}
	say("tray", sweet)
	finish("apiary_taste")
	affected := []string{labels[(sweet+1)%3], labels[(sweet+2)%3]}
	if job == "bloom" || job == "chain" {
		slices.Reverse(affected)
	}
	offer("apiary_pollen", 2)
	for _, label := range affected {
		if job == "chain" || c.f.Lineup[c.f.Leader] != "mira" {
			say(label, 0)
		} else {
			say(label, 1)
		}
	}
	if row("apiary_pollen").Action == "use:apiary_basin" {
		say("basin", 0)
	}
	if c.v.Apiary.Revived != c.v.Apiary.Bland {
		c.fail("missing revived flowers")
	}
	say("wall", 1)
	say("wall", 1)
	finish("apiary_pollen")
	offer("apiary_quiet", 3)
	say("pot", 1)
	if len(c.v.Party) == 1 {
		for _, item := range []string{"ration", "water"} {
			if item == "ration" && c.v.Party[0].HP*5 >= c.v.Party[0].MaxHP*4 || item == "water" && c.f.Mana[0] >= 70 || c.f.count(item) == 0 {
				continue
			}
			c.tick("consume:" + item)
			for range 140 {
				if c.f.supply.Cast == "" || c.v.Combat {
					break
				}
				c.tick("")
			}
		}
	}
	for _, label := range affected {
		choice := 1
		if label == "reed" {
			choice = 0
		}
		say(label, choice)
	}
	if c.v.Apiary.Seconds <= 0 || row("apiary_quiet").Action != "engage:apiary_hunter" {
		c.fail("silk hunter did not arrive")
	}
	started := c.f.Elapsed
	for range 300 {
		if c.v.Apiary == nil {
			c.fail("left the garden during silk hunter encounter")
		}
		if c.v.Combat {
			c.fight()
			continue
		}
		if c.v.Apiary.Seconds <= 0 {
			break
		}
		c.turn("engage:apiary_hunter")
	}
	if row("apiary_quiet").Action != "use:apiary_bed" {
		c.fail("hive doors resealed before hunter defeat")
	}
	c.t.Logf("Silk hunter %.1fs · HP %d/%d", c.f.Elapsed-started, c.v.Party[0].HP, c.v.Party[0].MaxHP)
	say("bed", 0)
	finish("apiary_quiet")
	if !c.v.Apiary.Bees || !c.v.Apiary.Drink || c.v.QuestHosts["apiary_tray"] != "" {
		c.fail("missing garden changes")
	}
}

func TestApiaryEarly(t *testing.T) {
	for _, job := range []string{"spring", "chain", "bloom", "cleave"} {
		t.Run(job, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			path := filepath.Join(t.TempDir(), "briarwell.json")
			f, err := g.newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
			if !c.v.Creating {
				t.Fatal("expected a new founder")
			}
			c.tick("create:mira:" + job + ":Vela")
			checkFounderInventory(t, c.v)
			if f.hero("mira").ClassID != job || c.v.Level != 1 || f.soloID() != "mira" {
				c.fail("wrong Mira starting state")
			}
			pilotApiaryRoute(c, true)
			if c.v.Visiting == "mira" {
				c.turn("story:leave")
			}
			if !c.f.completedOrigin("mira") {
				p := pilgrimage{campaign: c, path: path}
				p.recruit("mira")
			}
			c.visit("camp")
			if !c.f.completedOrigin("mira") || c.wipes != 0 || c.downs != 0 {
				c.fail("failed early apiary and origin run")
			}
			p := &pilgrimage{campaign: c, path: path}
			p.checkpoint("Briarwell and its hives · " + job)
			if job == "bloom" {
				pilotDruid(c)
				p.visit("camp")
			}
			pilotHerbs(c)
			p.visit("camp")
			p.checkpoint("Herbalism · " + job)
			if c.downs != 0 || !c.f.apiaryState().Drink {
				c.fail("unsafe return or lost apiary")
			}
		})
	}
}
