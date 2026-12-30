package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBasinRounds(t *testing.T) {
	dir := trialBandDir(t)
	for i, skill := range []int{0, 300} {
		t.Run(fmt.Sprint(skill), func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[19])
			f.rest(&f.Progress)
			f.questItem("done:wood_sills", 1)
			f.questItem("done:"+combQuest, 1)
			f.questItem(combCut, i+1)
			if skill > 0 {
				f.saveTraining("First Aid", tradeTraining{Skill: skill, Cap: skill})
			}
			f.warpInFormation(f.place("basin_pella").point)
			pilotBasinRounds(t, f, dir, i+4, skill > 0)
		})
	}
}

func TestEarnedBasinRounds(t *testing.T) {
	src := os.Getenv("KITHLANDS_COMB_SAVES")
	if src == "" {
		t.Skip("set KITHLANDS_COMB_SAVES to fish ladder results")
	}
	dir := trialBandDir(t)
	for i := range 4 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(dir, filepath.Join(src, fmt.Sprintf("comb%dresult.json", i)))
			if err != nil {
				t.Fatal(err)
			}
			if !f.done(combQuest) || f.done(roundsQuest) {
				t.Fatal("expected final fish ladder handoff")
			}
			pilotBasinRounds(t, f, dir, i, true)
		})
	}
}

func pilotBasinRounds(t *testing.T, f *fieldSession, dir string, mode int, learn bool) *campaign {
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "rounds.json"), trialDir: dir}
	j := f.secondToll.basin.Jobs[basinRounds]
	q := j.Quest
	hero := f.Lineup[f.Leader]
	before := f.secondarySkill("First Aid")
	want := before
	primaries := slices.Clone(f.Studies[hero].Primaries)
	start, xp, gold, linen := f.Elapsed, f.Progress.XP, f.Gold, f.count("flax")
	check := func(n int) {
		t.Helper()
		if c.f.progress(q) != n || c.f.secondarySkill("First Aid") != want || !slices.Equal(c.f.Studies[hero].Primaries, primaries) || c.f.count("flax") != linen {
			c.fail(fmt.Sprintf("rounds step %d want skill %d got %d, progress %d", n, want, c.f.secondarySkill("First Aid"), c.f.progress(q)))
		}
	}
	c.acceptQuest(q.ID)
	chest := j.Steps[0].Site
	mintGuide(p, q.ID, chest, true)
	verb := ":advise"
	if learn {
		verb = ":learn:" + hero
		want = max(1, want)
	}
	pierChoice(c, chest, verb)
	trialCheckpoint(p, dir)
	check(1)
	route := c.f.roundsRoute()
	cut := c.f.Marks[combCut] - 1
	if route[2].Correct != cut || route[3].Site != route[cut].Site {
		c.fail("wrong glimmerling host")
	}
	first := mode % 2
	for n := 1; n < q.Goal; n++ {
		index := n - 1
		if n <= 2 {
			index = (index + first) % 2
		}
		s := route[index]
		if n > 1 || first == 0 {
			mintGuide(p, q.ID, s.Site, true)
		}
		at := c.f.place(s.Site).point
		at.Z += 3
		if n >= 3 {
			yardFixture(c, fmt.Sprintf("rounds%dstep%d", mode, n), at)
		}
		token := func(k int) string { return fmt.Sprintf(":%d:%d:%d", basinRounds, n, k) }
		if n >= 3 {
			pierChoice(c, s.Site, token(1-s.Correct))
			check(n)
			if c.v.Council == nil || c.v.Council.Clue != s.Retry {
				c.fail("missing diagnostic retry")
			}
			trialCheckpoint(p, dir)
			check(n)
		}
		if n >= 4 && learn {
			aid := c.f.training("First Aid")
			_, gain := aid.grade(c.f.roundsRecipe().Level)
			want = min(aid.Cap, want+gain)
		}
		pierChoice(c, s.Site, token(s.Correct))
		c.turn("reply:toll:" + s.Site + token(s.Correct))
		check(n + 1)
		trialCheckpoint(p, dir)
		check(n + 1)
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	trialCheckpoint(p, dir)
	if !c.f.done(q.ID) || c.f.Gold-gold != q.Gold || c.f.PaidQuests[q.ID].XP != q.XP || c.f.secondarySkill("First Aid") != want || c.kills != 0 || c.wipes != 0 {
		c.fail("incorrect fieldwork settlement")
	}
	if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" {
		path := filepath.Join(root, fmt.Sprintf("rounds%dresult.json", mode))
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatal("expected unused path", path)
		}
		if err := c.f.save(path); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("rounds %d %.1fs XP %d First Aid %d to %d refuge %d", mode, c.f.Elapsed-start, c.f.Progress.XP-xp, before, want, cut+1)
	return c
}

func TestBasinApprenticeSwitch(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.unlock("rook")
	f.unlock("mira")
	f.openSchool()
	id := f.Lineup[f.Leader]
	record := f.Studies[id]
	record.Primaries = []string{"Weaving", "Alchemy"}
	f.Studies[id] = record
	q := f.secondToll.basin.Jobs[basinRounds].Quest
	f.questItem("done:"+combQuest, 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(combCut, 1)
	f.Leader = healer
	f.roundsBegin("learn:" + id)
	if f.progress(q) != 0 || f.secondarySkill("First Aid") != 0 {
		t.Fatal("stale volunteer changed leader training")
	}
	f.Leader = tank
	f.roundsBegin("learn:" + id)
	if f.secondarySkill("First Aid") != 1 || !slices.Equal(record.Primaries, f.Studies[id].Primaries) {
		t.Fatal("apprenticeship disturbed primary professions")
	}
	f.questItem(q.Event, 3)
	f.Leader = healer
	site := f.basinStep(basinRounds, 4)
	f.basinReply(site.Site, fmt.Sprintf("%d:4:%d", basinRounds, site.Correct))
	if f.progress(q) != 5 || f.secondarySkill("First Aid") != 0 {
		t.Fatal("lesson moved to another leader")
	}
	f.Leader = tank
	site = f.basinStep(basinRounds, 5)
	f.basinReply(site.Site, fmt.Sprintf("%d:5:%d", basinRounds, site.Correct))
	if f.secondarySkill("First Aid") != 6 || !slices.Equal(record.Primaries, f.Studies[id].Primaries) {
		t.Fatal("returning apprentice did not receive one lesson")
	}
}

func TestBasinLights(t *testing.T) {
	dir := trialBandDir(t)
	for route, want := range [][3]int{{2, 1, 2}, {1, 2, 1}} {
		t.Run(fmt.Sprint(route), func(t *testing.T) {
			g := testGame(t)
			file := ""
			if src := os.Getenv("KITHLANDS_ROUND_SAVES"); src != "" {
				g.chooseFounder = true
				file = filepath.Join(src, fmt.Sprintf("rounds%dresult.json", route))
			}
			f, err := g.newField(dir, file)
			if err != nil {
				t.Fatal(err)
			}
			if file == "" {
				f.openSchool()
				f.awardXP(f.rules.Levels[19])
				f.rest(&f.Progress)
				f.questItem("done:wood_sills", 1)
				f.questItem("done:"+roundsQuest, 1)
				f.warpInFormation(f.place("basin_pella").point)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "lamps.json"), trialDir: dir}
			q := f.secondToll.basin.Jobs[basinLights].Quest
			start := f.Elapsed
			c.acceptQuest(q.ID)
			for n := 0; n < q.Goal; n++ {
				s := c.f.basinStep(basinLights, n)
				mintGuide(p, q.ID, s.Site, true)
				choice := func(k int) string { return fmt.Sprintf(":%d:%d:%d", basinLights, n, k) }
				k := route
				if n > 0 {
					k = s.Correct
					before := c.f.basinState().Lights
					pierChoice(c, s.Site, choice(1-k))
					if c.f.progress(q) != n || c.f.basinState().Lights != before || c.v.Council == nil || c.v.Council.Clue != s.Retry {
						c.fail("wrong signal lit a lamp")
					}
				}
				pierChoice(c, s.Site, choice(k))
				c.turn("reply:toll:" + s.Site + choice(k))
				trialCheckpoint(p, dir)
				if c.f.progress(q) != n+1 || c.f.Marks[basinNight] != route+1 {
					c.fail("lost landing")
				}
			}
			at := c.f.place(basinPrefix + "split").point
			at.Z += 3
			yardFixture(c, fmt.Sprintf("lights%d", route), at)
			c.visit(q.NPC)
			c.claim(q.ID)
			trialCheckpoint(p, dir)
			if !c.f.done(q.ID) || c.f.basinState().Lights != want || c.f.PaidQuests[q.ID].XP != q.XP {
				c.fail("lost signals or reward")
			}
			t.Logf("Landing %d %.1fs %d fights %d downs", route, c.f.Elapsed-start, c.kills, c.wipes)
		})
	}
}
