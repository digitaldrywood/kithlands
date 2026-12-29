package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMillNews(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[19])
	for _, q := range f.secondToll.Quests {
		f.questItem("done:"+q.ID, 1)
	}
	f.questItem("toll:claimant", tollCrew)
	f.warp(f.place("toll_crew").point)
	f.Marks[choirRoof], f.Marks[shoalFirst] = 1, 1
	f.visitToll(f.place("toll_crew"))
	c := f.conversation()
	if c == nil || len(c.Replies) != 1 || c.Replies[0].ID != "toll:toll_crew:sail" {
		t.Fatal("expected free ferry only", c)
	}
	f.reply("reply:toll:toll_crew:news")
	if f.conversation().Quest != c.Quest {
		t.Fatal("spoofed early news")
	}
	f.questItem("done:coal_roof", 1)
	f.questItem("done:shoal_light", 1)
	for _, k := range []int{1, 2, 0, 5} {
		f.Marks[choirRoof], f.Marks[shoalFirst] = k, k
		c = f.conversation()
		if len(c.Replies) != 2 || c.Replies[0].ID != "toll:toll_crew:sail" {
			t.Fatal("lost ferry priority")
		}
		f.reply("reply:toll:toll_crew:news")
		d := &f.secondToll.mint.News
		if k > 2 {
			k = 0
		}
		if f.conversation().Clue != d.Light[k]+"\n\n"+d.Slate[k] {
			t.Fatal("wrong choice", k)
		}
		f.reply("reply:toll:toll_crew:back")
	}
	f.reply("reply:toll:toll_crew:sail")
	if !f.near(f.place("toll_skiff")) {
		t.Fatal("free passage blocked")
	}
	f.visitToll(f.place("toll_skiff"))
	if len(f.conversation().Replies) != 1 {
		t.Fatal("news at wrong landing")
	}
	f.reply("reply:toll:toll_skiff:sail")
	if !f.near(f.place("toll_crew")) {
		t.Fatal("free return blocked")
	}
}

func TestEarnedMillNews(t *testing.T) {
	source := os.Getenv("KITHLANDS_MILL_REPLAY")
	if source == "" {
		t.Skip("requires finale saves named orchard.json, islands.json and both.json")
	}
	dir := trialBandDir(t)
	for _, name := range []string{"orchard", "islands", "both"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(source, name+".json"), name)
			if p.f.done("coal_roof") != (name != "islands") || p.f.done("shoal_light") != (name != "orchard") {
				t.Fatal("unexpected endings")
			}
			recallDrillPilot(p.campaign)
			p.input(fieldCommand{Go: true, point: p.f.place("toll_crew").point})
			for i := 0; i < 120 && len(p.f.path) > 0; i++ {
				p.tick("")
			}
			trialCheckpoint(p, dir)
			if len(p.v.Nearby) == 0 || p.v.Nearby[0].ID != "toll_crew" {
				t.Fatal("wrong nearby", p.v.Nearby, p.f.anchor())
			}
			if p.f.Progress.Size == 3 {
				checkLanding(t, p.f, p.f.anchor())
			}
			save("nessa")
			xp, gold, pin := p.f.Progress.XP, p.f.Gold, p.f.Pinned
			p.tick("use:" + p.v.Nearby[0].ID)
			first := p.v.Council
			if first == nil || len(first.Replies) == 0 {
				t.Fatal("no Nessa", first)
			}
			p.tick("reply:" + first.Replies[len(first.Replies)-1].ID)
			d := &p.f.secondToll.mint.News
			c := p.v.Council
			if c == nil || c.Quest != d.Ask || strings.Contains(c.Clue, d.Light[ferryChoice(p.f.Marks[shoalFirst])]) != (name != "orchard") || strings.Contains(c.Clue, d.Slate[ferryChoice(p.f.Marks[choirRoof])]) != (name != "islands") {
				t.Fatal("wrong news", c)
			}
			p.tick("reply:toll:toll_crew:back")
			if p.v.Council == nil || p.v.Council.Quest != first.Quest || p.v.Council.Replies[0] != first.Replies[0] || xp != p.f.Progress.XP || gold != p.f.Gold || pin != p.f.Pinned {
				t.Fatal("changed Old Mill business")
			}
		})
	}
}
