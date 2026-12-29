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

func pilotConchStart(c *campaign, early bool) (*homelandPilot, int) {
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
	retry := early && job == "anchor" && !p.hidden
	if retry {
		c.turn("tracking:off")
		p.hidden = true
	}
	directions := p.row("conch_bubbles").Description
	if !strings.Contains(strings.ToLower(directions), sample+" door") || strings.Count(directions, " door (") != 2 {
		c.fail("missing marked seams in Pip's journal")
	}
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
	card := p.open("eddy")
	choice := conchCurrent(c.v.Conch.Shape, card)
	if choice < 0 || !strings.Contains(card.Clue, c.v.Conch.Shape) || strings.Contains(p.row("conch_bubbles").Description, "Head west") {
		c.fail("missing fork evidence or premature route")
	}
	if retry {
		c.turn("reply:" + card.Replies[(choice+1)%3].ID)
		if c.v.Conch.Traced != 1 || c.v.Council == nil || !strings.Contains(c.v.Council.Question, "doubles back") || !c.v.HideObjective {
			c.fail("wrong current should return to the fork")
		}
	}
	c.turn("reply:" + card.Replies[choice].ID)
	if c.v.Conch.Traced != 2 || c.v.HideObjective != p.hidden || !strings.Contains(p.row("conch_bubbles").Description, "Head west") {
		c.fail("missing direction to the concert court")
	}
	p.say("shell", idx)
	if c.v.Conch.Note != []string{"low", "middle", "high"}[idx] {
		c.fail("wrong tuning note")
	}
	p.finish("conch_bubbles")
	if retry {
		c.turn("tracking:on")
		p.hidden = false
	}
	p.offer("conch_crabs", 3)
	return p, idx
}

func conchCurrent(shape string, card *councilCard) int {
	label := map[string]string{"ring": "Follow the scales", "triangle": "Follow the beads", "square": "Follow the kelp"}[shape]
	return slices.IndexFunc(card.Replies, func(a answer) bool { return a.Label == label })
}

func pilotConchRoute(c *campaign, early bool) {
	c.t.Helper()
	p, idx := pilotConchStart(c, early)
	if !pilotSnapclaws(p, idx, true) {
		c.fail("snapclaw wipe")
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
