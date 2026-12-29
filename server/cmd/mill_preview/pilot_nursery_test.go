package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func nurseryInput(c *campaign, site string, choice int) string {
	c.t.Helper()
	target := "use:" + site
	if c.v.Council == nil {
		c.approachQuest(target)
		c.turn(target)
	}
	if c.f.detourHost != site || c.v.Council == nil || choice >= len(c.v.Council.Replies) {
		c.fail("missing nursery response at " + site + " · " + c.v.Message)
	}
	action := "reply:" + c.v.Council.Replies[choice].ID
	c.turn(action)
	return action
}

func pilotNursery(c *campaign) {
	c.t.Helper()
	if c.f.errandID() != "rook" || c.f.activeLevel() < 3 || c.f.done("nursery_knock") {
		c.fail("expected a fresh nursery visit at level three or higher")
	}
	pilotNurseryRoute(c, false)
}

func pilotNurseryRoute(c *campaign, early bool) {
	c.t.Helper()
	pilotNurseryJourney(c, early, true)
}

func pilotNurseryJourney(c *campaign, early, pause bool) {
	c.t.Helper()
	hidden, team := c.v.HideObjective, c.f.Lineup
	start, walked, xp, kills := c.f.Elapsed, c.walked, c.f.Progress.XP, c.kills
	say := func(site string, index int) {
		c.t.Helper()
		nurseryInput(c, "nursery_"+site, index)
		if c.v.HideObjective != hidden || c.f.Lineup != team {
			c.fail("unexpected tracking or party change at " + site)
		}
	}
	accept := func(id string, level int) {
		c.t.Helper()
		if early {
			pilotAdvanceOrigin(c, "rook", "nursery_tray", level)
			start, walked, xp, kills = c.f.Elapsed, c.walked, c.f.Progress.XP, c.kills
			i := slices.IndexFunc(c.v.Quests, func(row journalEntry) bool { return row.ID == id })
			if i < 0 || !c.v.Quests[i].Offer || c.v.Quests[i].Level != level || c.v.Quests[i].Action != "use:nursery_tray" {
				c.fail("no local journal offer at unlock for " + id)
			}
			c.turn("pin:" + id)
			if c.v.Pinned != id || c.v.Guidance != id || len(c.f.path) > 0 {
				c.fail("pinning Ash’s tray should only track " + id)
			}
			c.t.Logf("unlock %s at %.1fs · level %d · XP %d · chapter %d", id, c.f.Elapsed, c.v.Level, c.f.Progress.XP, c.f.Chapters["rook"])
		}
		if c.v.QuestHosts["nursery_tray"] != "offer" {
			c.fail("no offer at Ash’s tray for " + id)
		}
		say("tray", 0)
		if c.f.Marks["accepted:"+id] != 1 {
			c.fail("could not accept " + id)
		}
		if !hidden {
			c.turn("pin:" + id)
			if c.v.Guidance != id {
				c.fail("missing pin for " + id)
			}
		}
	}
	turnIn := func(id string) {
		c.t.Helper()
		if c.v.QuestHosts["nursery_tray"] != "ready" {
			c.fail("not ready to return " + id)
		}
		say("tray", 0)
		receipt := c.f.PaidQuests[id]
		if !c.f.done(id) || receipt.Loot == "" || receipt.Name == "" {
			c.fail("missing receipt for " + id)
		}
		c.t.Logf("B02 %s · %s · %.1fs at %.1fs · %.1fm on foot · XP %d→%d · kills %d · tracking=%t · %s", id, c.f.hero("rook").ClassID, c.f.Elapsed-start, c.f.Elapsed, c.walked-walked, xp, c.f.Progress.XP, c.kills-kills, !hidden, receipt.Loot)
		start, walked, xp, kills = c.f.Elapsed, c.walked, c.f.Progress.XP, c.kills
	}
	accept("nursery_knock", 1)
	for _, color := range []string{"ochre", "blue", "red"} {
		say(color, 0)
		if early && color == "ochre" {
			if pause {
				nurseryPause(c)
			}
			c.turn("tracking:off")
			c.approachQuest("use:nursery_ochre")
			c.turn("use:nursery_ochre")
			card := c.v.Council
			if card == nil || len(card.Replies) != 1 || card.Replies[0].Label != "Tap again" || !strings.Contains(card.Question, "blue half") {
				c.fail("expected the next landmark on listening again")
			}
			nurseryInput(c, "nursery_ochre", 0)
			if !c.v.HideObjective || c.v.Nursery.Tapped != 1 || !strings.Contains(c.v.Message, card.Clue) {
				c.fail("tapping twice changed the sound, count or tracking")
			}
			c.turn("tracking:on")
		}
	}
	sample := ""
	for _, q := range c.v.Quests {
		if q.ID != "nursery_knock" {
			continue
		}
		for _, note := range strings.Split(q.Description, "\n") {
			if strings.Contains(note, "rattles in the hollow rim") {
				sample = strings.ToLower(strings.Fields(note)[0])
			}
		}
	}
	if sample == "" {
		c.fail("no record of the hollow sound after tapping all three halves")
	}
	if !slices.ContainsFunc(c.v.Quests, func(row journalEntry) bool {
		return row.ID == "nursery_knock" && row.Action == "use:nursery_"+sample
	}) {
		c.fail("shell tracker disagrees with the recorded sounds")
	}
	say(sample, 0)
	if c.v.Nursery == nil || c.v.Nursery.Sample != "nursery_"+sample {
		c.fail("wrong half in the felt wrap")
	}
	turnIn("nursery_knock")
	accept("nursery_seam", 2)
	i := slices.IndexFunc(c.v.Quests, func(q journalEntry) bool { return q.ID == "nursery_seam" })
	if i < 0 {
		c.fail("missing journal entry for the copper trace")
	}
	if c.v.Quests[i].Action == "use:nursery_tray" && c.f.hero("rook").ClassID != "ward" {
		say("tray", 0)
	} else {
		say("brazier", 1)
	}
	say("cradle", 0)
	say("pipe", 2)
	say("pipe", 0)
	turnIn("nursery_seam")
	accept("nursery_wall", 3)
	say("tiles", 1)
	if c.f.hero("rook").ClassID == "oath" || c.f.hero("rook").ClassID == "leech" {
		say("south", 0)
		say("north", 1)
	} else {
		say("north", 1)
		say("south", 0)
	}
	if c.v.Nursery == nil || c.v.Nursery.Tiles != 0 || c.v.Nursery.Newt != "drain" {
		c.fail("the newt did not follow the cool floor")
	}
	say("drain", 1)
	say("cradle", 2)
	turnIn("nursery_wall")
	if c.v.Nursery == nil || !c.v.Nursery.Quiet || !c.v.Nursery.Knocks || c.v.Nursery.Newt != "gone" || c.v.QuestHosts["nursery_tray"] != "" {
		c.fail("nursery still hissing or missing the first knock")
	}
}

func pilotAdvanceOrigin(c *campaign, home, host string, level int) {
	c.t.Helper()
	if c.f.activeLevel() < level {
		if c.v.QuestHosts[host] == "offer" {
			c.fail("premature quest at " + host)
		}
		c.turn("pin:story:" + home)
	}
	for range 480 {
		switch {
		case c.v.Combat:
			c.fight()
		case c.f.pending != "" || c.v.Remaining > 0:
			c.turn("")
		case c.v.Trial != nil:
			c.turn(c.v.Trial.Serial + "guide")
		case c.f.activeLevel() > level:
			c.fail("skipped an unlock level at " + host)
		case c.v.Story.ID == "":
			if !c.f.completedOrigin(home) || c.f.activeLevel() < level {
				c.fail("left homeland before the next unlock at " + host)
			}
			c.visit("camp")
			c.turn("story:visit:" + home)
		case c.f.activeLevel() == level && c.v.Council == nil:
			return
		default:
			c.turn(c.storyCommand())
		}
	}
	c.fail("failed to reach next unlock at " + host)
}

func nurseryPause(c *campaign) {
	c.t.Helper()
	c.turn("story:leave")
	if c.f.errandID() != "" || c.v.Nursery != nil {
		c.fail("nursery did not pause at camp")
	}
	c.f = reloadOrders(c.t, c.f)
	c.tick("")
	i := slices.IndexFunc(c.v.Roster, func(h fieldHero) bool { return h.ID == "rook" })
	if i < 0 {
		c.fail("lost Rook after resuming")
	}
	row := c.v.Roster[i].PendingWatch
	if row == nil || row.Action != "story:errand:rook:nursery_knock" || row.Progress != "1 / 3 shells" || !strings.Contains(row.Description, "Ochre shell") {
		c.fail("missing nursery reminder at camp")
	}
	c.turn(row.Action)
	if c.v.Nursery == nil || c.v.Nursery.Tapped != 1 || c.v.Guidance != "nursery_knock" || c.v.Pinned != "nursery_knock" || c.v.QuestHosts["nursery_tray"] != "active" || len(c.f.path) > 0 {
		c.fail("resume lost the shell count or tracker")
	}
}

func TestAshNurseryEarly(t *testing.T) {
	for _, job := range []string{"flame", "ward", "leech", "oath"} {
		t.Run(job, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			path := filepath.Join(t.TempDir(), "orchard.json")
			f, err := g.newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
			if !c.v.Creating {
				t.Fatal("expected a new founder")
			}
			c.tick("create:rook:" + job + ":Nera")
			checkFounderInventory(t, c.v)
			if f.hero("rook").ClassID != job || c.v.Level != 1 || f.soloID() != "rook" || c.v.HideObjective {
				c.fail("wrong Rook starting state")
			}
			pilotNurseryRoute(c, true)
			if c.v.Visiting == "rook" {
				c.turn("story:leave")
			}
			if !c.f.completedOrigin("rook") {
				p := pilgrimage{campaign: c, path: path}
				p.recruit("rook")
			}
			c.visit("camp")
			if !c.f.done("nursery_wall") || !c.f.completedOrigin("rook") || c.wipes != 0 || c.downs != 0 {
				c.fail("failed early nursery and origin run")
			}
			c.report("Ashfall with a pause after one shell · " + job)
		})
	}
}
