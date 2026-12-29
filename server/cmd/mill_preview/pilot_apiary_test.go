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
	pilotApiaryRun(c, early, false)
}

func pilotApiaryRun(c *campaign, early, treatKeeper bool) {
	c.t.Helper()
	p := newHomelandPilot(c, "B03", "mira", "apiary_", "tray", early)
	job := c.f.hero("mira").ClassID
	p.offer("apiary_taste", 1)
	p.say("pip", 0)
	p.say("nera", 0)
	p.say("wren", 0)
	if c.v.Apiary == nil || c.v.Apiary.Tasted != 7 {
		c.fail("missing sample results")
	}
	labels := []string{"reed", "bell", "thorn"}
	sweet := -1
	for _, line := range strings.Split(p.row("apiary_taste").Description, "\n") {
		if strings.Contains(line, "that’s sweet") || strings.Contains(line, "that sweetness") || strings.Contains(line, "A little sweetness") {
			sweet = slices.Index(labels, strings.ToLower(strings.Fields(line)[0]))
		}
	}
	if sweet < 0 {
		c.fail("cannot identify sweet jar in tasting notes")
	}
	p.say("tray", sweet)
	p.finish("apiary_taste")
	affected := []string{labels[(sweet+1)%3], labels[(sweet+2)%3]}
	if job == "bloom" || job == "chain" {
		slices.Reverse(affected)
	}
	p.offer("apiary_pollen", 2)
	for _, label := range affected {
		if job == "chain" || c.f.Lineup[c.f.Leader] != "mira" {
			p.say(label, 0)
		} else {
			p.say(label, 1)
		}
	}
	if p.row("apiary_pollen").Action == "use:apiary_basin" {
		p.say("basin", 0)
	}
	if c.v.Apiary.Revived != c.v.Apiary.Bland {
		c.fail("missing revived flowers")
	}
	p.say("wall", 1)
	p.say("wall", 1)
	p.finish("apiary_pollen")
	p.offer("apiary_quiet", 3)
	p.say("pot", 1)
	p.recover()
	for n, label := range affected {
		choice := 1
		if label == "reed" {
			choice = 0
		}
		if n == 1 && treatKeeper {
			pilotTreatKeeper(p, label)
		}
		p.say(label, choice)
	}
	if treatKeeper {
		e := c.f.foe(c.f.apiary.Hunter)
		if e == nil || e.Stun <= 0 || c.f.Marks[apiaryNet] != 0 {
			c.fail("keeper missed the hunter")
		}
	}
	if c.v.Apiary.Seconds <= 0 || p.row("apiary_quiet").Action != "engage:apiary_hunter" {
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
	if p.row("apiary_quiet").Action != "use:apiary_bed" {
		c.fail("hive doors resealed before hunter defeat")
	}
	c.t.Logf("Silk hunter %.1fs · HP %d/%d", c.f.Elapsed-started, c.v.Party[0].HP, c.v.Party[0].MaxHP)
	p.say("bed", 0)
	p.finish("apiary_quiet")
	if !c.v.Apiary.Bees || !c.v.Apiary.Drink || c.v.QuestHosts["apiary_tray"] != "" {
		c.fail("missing garden changes")
	}
}

func pilotTreatKeeper(p *homelandPilot, label string) {
	c := p.c
	f := c.f
	card := p.open(label)
	if len(card.Replies) != 3 || !strings.HasPrefix(card.Replies[2].ID, "apiary:tend:") {
		c.fail("missing keeper choice")
	}
	action := "reply:" + card.Replies[2].ID
	s := f.readiness(f.ability(f.tacticSkill("mend")))
	if !strings.Contains(card.Replies[2].Label, s.Name) || !strings.Contains(card.Replies[2].Label, "mana") {
		c.fail("missing spell cost")
	}
	for _, block := range []string{"mana", "cooldown", "channel"} {
		check := copyCareer(c.t, f)
		switch block {
		case "mana":
			check.Mana[s.Owner] = float64(s.Cost - 1)
		case "cooldown":
			check.Cooldowns[s.ID] = .25
		case "channel":
			check.Support[s.Owner].Remaining = .25
		}
		before := check.Mana
		check.reply(action)
		if check.Marks[apiaryNet] != 0 || before != check.Mana {
			c.fail("keeper ignored " + block)
		}
	}
	mana := f.Mana[s.Owner]
	f.reply(action)
	f.reply(action)
	if f.Marks[apiaryNet] != 1 || f.Mana[s.Owner] != mana-float64(s.Cost) || f.Cooldowns[s.ID] != s.Cooldown || f.apiaryState().Seconds != 0 {
		c.fail("keeper advanced the puzzle or charged the wrong spell cost")
	}
	saved := reloadOrders(c.t, f)
	if saved.Marks[apiaryNet] != 1 || saved.Cooldowns[s.ID] <= 0 || saved.Mana != f.Mana {
		c.fail("keeper payment lost on reload")
	}
}

func TestApiaryEarly(t *testing.T) {
	for _, route := range []string{"spring", "chain", "bloom", "cleave", "spring/keeper", "bloom/keeper"} {
		t.Run(route, func(t *testing.T) {
			job, treatment, _ := strings.Cut(route, "/")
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
			pilotApiaryRun(c, true, treatment == "keeper")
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
