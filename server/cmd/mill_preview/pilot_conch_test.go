package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func pilotConch(c *campaign) {
	c.t.Helper()
	if c.f.errandID() != "fenn" || c.f.activeLevel() < 3 {
		c.fail("expected a level three or higher visit to Tideglass")
	}
	pilotConchRoute(c, false)
}

func pilotConchRoute(c *campaign, early bool) {
	c.t.Helper()

	p := newHomelandPilot(c, "B06", "fenn", "conch_", "board", early)
	job := c.f.hero("fenn").ClassID
	p.offer("conch_whistle", 1)
	doors := []string{"pearl", "fan", "spiral"}
	order := []int{0, 1, 2}
	if job == "song" || job == "spring" {
		slices.Reverse(order)
	}
	for _, i := range order {
		p.say(doors[i], 0)
		if c.v.Conch == nil || c.v.Conch.Holding != "conch_"+doors[i] {
			c.fail("missing reed hold")
		}
		for range 30 {
			if c.v.Conch.Holding == "" {
				break
			}
			c.tick("")
		}
		if c.v.Conch.Tested&(1<<i) == 0 {
			c.fail("missing reed reading")
		}
	}
	if strings.Count(p.row("conch_whistle").Description, "tip bends inward") != 2 {
		c.fail("journal missing readings")
	}
	sample := ""
	for _, i := range order {
		if c.v.Conch.Inward&(1<<i) == 0 {
			continue
		}
		p.say(doors[i], 0)
		sample = doors[i]
	}
	p.finish("conch_whistle")
	p.offer("conch_bubbles", 2)
	p.say(sample, 0)
	idx := slices.Index([]string{"ring", "triangle", "square"}, c.v.Conch.Shape)
	if idx < 0 || c.v.Conch.Sample != "conch_"+sample {
		c.fail("missing gauge")
	}
	if job == "anchor" || c.f.Lineup[c.f.Leader] != "fenn" {
		p.say("tank", idx)
	} else {
		p.say(sample, idx)
	}
	p.say("plume", 1)
	p.say("eddy", 0)
	p.say("shell", idx)
	if c.v.Conch.Note != []string{"low", "middle", "high"}[idx] {
		c.fail("wrong tuning note")
	}
	p.finish("conch_bubbles")
	p.offer("conch_crabs", 3)
	for i, enemy := range []string{"conch_crab_1", "conch_crab_2"} {
		p.recover()
		p.say("shell", idx)
		action := "engage:" + enemy
		if !c.v.Conch.Sounded || p.row("conch_crabs").Action != action {
			c.fail("wrong snapclaw")
		}
		for range 300 {
			if c.v.Conch == nil {
				c.fail("left Tideglass during snapclaw fight")
			}
			if c.v.Combat {
				c.fight()
				continue
			}
			if c.v.Conch.Cleared == i+1 {
				break
			}
			c.turn(action)
		}
		if c.v.Conch.Cleared != i+1 {
			c.fail("could not clear " + enemy)
		}
	}
	p.say("grate", 1)
	p.finish("conch_crabs")
	if !c.v.Conch.Sealed || !c.v.Conch.Singing || c.v.QuestHosts["conch_board"] != "" {
		c.fail("missing concert or stale offer")
	}
}

func TestConchEarly(t *testing.T) {
	for _, job := range []string{"barrier", "spring", "frost", "anchor", "song"} {
		t.Run(job, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			path := filepath.Join(t.TempDir(), "tideglass.json")
			f, err := g.newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
			if !c.v.Creating {
				t.Fatal("expected a new founder")
			}
			c.tick("create:fenn:" + job + ":Dara")
			checkFounderInventory(t, c.v)
			if f.hero("fenn").ClassID != job || c.v.Level != 1 || f.soloID() != "fenn" {
				c.fail("wrong Fenn starting state")
			}
			pilotConchRoute(c, true)
			if c.v.Visiting == "fenn" {
				c.turn("story:leave")
			}
			if !c.f.completedOrigin("fenn") {
				p := pilgrimage{campaign: c, path: path}
				p.recruit("fenn")
			}
			c.visit("camp")
			if !c.f.completedOrigin("fenn") || c.wipes != 0 || c.downs != 0 {
				c.fail("failed early shell and origin run")
			}
			c.report("Tideglass shell · " + job)
			p := &pilgrimage{campaign: c, path: path}
			p.checkpoint("Shell concert")
			if job == "barrier" {
				pilotAlchemist(c)
			}
			pilotFishing(c)
			p.visit("camp")
			p.checkpoint("Second bite")
			c.report("Fishing · " + job)
		})
	}
}
