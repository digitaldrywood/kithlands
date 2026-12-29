package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCoalRelief(t *testing.T) {
	dir := trialBandDir(t)
	for i, mk := range []func(*testing.T) *fieldSession{fresh, marchingTrio} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			f := mk(t)
			if f.secondToll.coal.relief != nil || f.place(reliefPrefix+"north").ID != "" || f.reliefBook(nil) != nil {
				t.Fatal("private relief leaked into live")
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warpInFormation(f.place("salt_clerk").point)
			f.questItem("done:coal_water", 1)
			f.questItem(coalWater, 1+i)
			f.questItem("done:coal_catch", 1)
			p := newReliefPilot(t, f, dir)
			trialCheckpoint(p, dir)
			if p.f.reliefBook(nil) != nil {
				t.Fatal("early shift")
			}
			p.f.awardXP(p.f.rules.Levels[15] - p.f.Progress.XP)
			p.f.rest(&p.f.Progress)
			p.f.warpInFormation(p.f.place("coal_bunks").point)
			p.turn("")
			pilotCoalRelief(p, dir, "", i)
		})
	}
}

func TestEarnedCoalRelief(t *testing.T) {
	root := os.Getenv("KITHLANDS_CISTERN_SAVES")
	if root == "" {
		t.Skip("requires earned solo and trio roof saves")
	}
	dir := trialBandDir(t)
	for i, key := range []string{"solo", "trio"} {
		t.Run(key, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(dir, restSaveCopy(t, filepath.Join(root, key, "roof.json")))
			if err != nil {
				t.Fatal(err)
			}
			if f.Marks[coalWater] != 2-i || !f.done("coal_lift") || !f.done("coal_roof") || f.done(namesQuest) || f.done(coalCradleQuest) || len(f.PaidQuests) < 20 {
				t.Fatal("expected earned Orchard party")
			}
			p := newReliefPilot(t, f, dir)
			trialCheckpoint(p, dir)
			pierChoice(p.campaign, choirReturn, ":home")
			pilotCoalRelief(p, dir, key, i)
		})
	}
}

func newReliefPilot(t *testing.T, f *fieldSession, dir string) *pilgrimage {
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, collectNearby: true}
	return &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "relief.json"), trialDir: dir}
}

func pilotCoalRelief(p *pilgrimage, dir, key string, plan int) {
	c := p.campaign
	c.t.Helper()
	save := func(label string) {
		if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" && key != "" {
			path := filepath.Join(root, key+"-"+label+".json")
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				c.t.Fatal(path)
			}
			if err := c.f.save(path); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	start, xp, walk := c.f.Elapsed, c.f.Progress.XP, c.walked
	d := c.f.secondToll.coal.relief
	step := func(q questDef, n, k int, label string) string {
		c.t.Helper()
		s := c.f.reliefStep(q, n)
		mintGuide(p, q.ID, s.Site, true)
		c.approachQuest("use:" + s.Site)
		if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != s.Site {
			c.fail(fmt.Sprintf("wrong prompt %s %+v", s.Site, c.v.Nearby))
		}
		c.visit(s.Site)
		if c.v.Council == nil || len(c.v.Council.Replies) <= k {
			c.fail("no choice at " + s.Site)
		}
		if label != "" {
			save(label)
		}
		cmd := "reply:" + c.v.Council.Replies[k].ID
		c.turn(cmd)
		if c.v.CoalCradle != 0 {
			c.fail("cradle visible before turn-in")
		}
		return cmd
	}
	c.acceptQuest(namesQuest)
	crew := c.f.Marks[coalWater] - 1
	step(d.Names, 0, 0, "board")
	missed := step(d.Names, 1, crew, "mark")
	trialCheckpoint(p, dir)
	if c.f.progress(d.Names) != 1 {
		c.fail("wrong mark accepted")
	}
	c.visit(c.f.reliefStep(d.Names, 1).Site)
	c.turn(missed)
	if c.f.Marks["retry:"+d.Crews[crew].Find.Site] != 1 {
		c.fail("retry replay accepted")
	}
	step(d.Names, 1, 1-crew, "")
	step(d.Names, 2, 0, "worker")
	step(d.Names, 3, crew, "rig")
	c.visit(d.Names.NPC)
	c.claim(namesQuest)
	trialCheckpoint(p, dir)
	if key == "" {
		if len(c.f.reliefBook(nil)) != 1 {
			c.fail("early cradle")
		}
		c.f.awardXP(c.f.rules.Levels[16] - c.f.Progress.XP)
		c.f.rest(&c.f.Progress)
		if len(c.f.reliefBook(nil)) != 1 {
			c.fail("missing hoist gate")
		}
		c.f.questItem("done:coal_lift", 1)
		c.turn("")
	}
	c.acceptQuest(coalCradleQuest)
	q := d.Cradle
	step(q, 0, 0, "")
	step(q, 1, 1-plan, "reel")
	old := step(q, 2, 1-c.f.reliefStep(q, 2).Correct, "retry")
	trialCheckpoint(p, dir)
	if c.f.progress(q) != 2 {
		c.fail("kite crossed on wrong lip")
	}
	c.visit(d.Choose.Site)
	if c.v.Council == nil || len(c.v.Council.Replies) != 2 {
		c.fail("lost replanning")
	}
	c.turn("reply:" + c.v.Council.Replies[plan].ID)
	if c.f.Marks[coalCradle] != plan+1 {
		c.fail("lost chosen landing")
	}
	c.turn(old)
	step(q, 2, c.f.reliefStep(q, 2).Correct, "launch")
	trialCheckpoint(p, dir)
	if c.f.reliefDestination(d.Ends[plan].From) != "" {
		c.fail("free ride before winch")
	}
	step(q, 3, 0, "haul")
	step(q, 4, 1-c.f.reliefStep(q, 4).Correct, "")
	step(q, 4, c.f.reliefStep(q, 4).Correct, "test")
	if c.f.progress(q) != 5 || c.v.CoalCradle != 0 {
		c.fail("premature cradle")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	trialCheckpoint(p, dir)
	if c.v.CoalCradle != plan+1 || c.f.reliefDestination(d.Ends[1-plan].From) != "" {
		c.fail("wrong crossing after reload")
	}
	r := d.Ends[plan]
	c.approachQuest("use:" + r.From)
	save("open")
	for i, to := range []string{r.To, r.From} {
		from := []string{r.From, r.To}[i]
		c.visit(from)
		if c.v.Council == nil || len(c.v.Council.Replies) != 1 || !strings.Contains(c.v.Council.Clue, r.After) {
			c.fail("no crew at " + from)
		}
		before, gold := c.f.Progress.XP, c.f.Gold
		cmd := "reply:" + c.v.Council.Replies[0].ID
		c.turn(cmd)
		c.turn(cmd)
		if !c.f.near(c.f.place(to)) || c.f.Progress.XP != before || c.f.Gold != gold {
			c.fail("invalid ride " + to)
		}
		trialCheckpoint(p, dir)
		if i == 0 {
			save("across")
		}
	}
	if c.wipes != 0 {
		c.fail("wiped")
	}
	c.t.Logf("Relief %s route %d %.1fs walked %.1fm XP %d to %d quests %d + %d encounters %d min HP %d%% downs %d", key, plan+1, c.f.Elapsed-start, c.walked-walk, xp, c.f.Progress.XP, c.f.PaidQuests[namesQuest].XP, c.f.PaidQuests[q.ID].XP, c.encounters, c.low, c.downs)
}
