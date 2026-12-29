package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestShaleRent(t *testing.T) {
	dir := trialBandDir(t)
	for i := range 2 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			f := marchingTrio(t)
			if f.place("shoal_mirel").ID != "" || f.secondToll.shoals.rent != nil || f.place(shoalPrefix+"punt").ID != "" {
				t.Fatal("live case leak")
			}
			f.openSchool()
			f.awardXP(4919 - f.Progress.XP)
			f.rest(&f.Progress)
			f.warpInFormation(f.place("salt_clerk").point)
			f.questItem("done:shoal_shelter", 1)
			f.questItem(shoalEvidence, i+1)
			f.questItem(shoalFreight, 2-i)
			pilotShaleRent(t, f, dir, "", false)
		})
	}
}

func TestEarnedShaleRent(t *testing.T) {
	root := os.Getenv("KITHLANDS_RENT_SAVES")
	if root == "" {
		t.Skip("set KITHLANDS_RENT_SAVES to solo and trio Shale Bank arrivals")
	}
	dir := trialBandDir(t)
	for i, key := range []string{"solo", "trio"} {
		for _, fight := range []bool{false, true} {
			name := fmt.Sprintf("%s-%t", key, fight)
			t.Run(name, func(t *testing.T) {
				g := testGame(t)
				g.chooseFounder = true
				source, err := os.ReadFile(filepath.Join(root, key, "shelter.json"))
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(t.TempDir(), "shale.json")
				if err = os.WriteFile(path, source, 0600); err != nil {
					t.Fatal(err)
				}
				f, err := g.newField(dir, path)
				if err != nil {
					t.Fatal(err)
				}
				if f.Marks[shoalEvidence] != i+1 || f.Marks[shoalFreight] != i+1 || !f.done("shoal_shelter") || f.done(rentCase) || len(f.PaidQuests) < 12 {
					t.Fatal("expected earned shelter")
				}
				pilotShaleRent(t, f, dir, name, fight)
			})
		}
	}
}

func pilotShaleRent(t *testing.T, f *fieldSession, dir, name string, fight bool) {
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, collectNearby: true}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "case.json"), trialDir: dir}
	trialCheckpoint(p, dir)
	if name == "" {
		c.f.awardXP(c.f.rules.Levels[15] - c.f.Progress.XP)
		c.f.rest(&c.f.Progress)
		c.f.warpInFormation(c.f.place("shoal_mirel").point)
		c.turn("")
	}
	save := func(label string) {
		if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" && name != "" {
			path := filepath.Join(root, name+"-"+label+".json")
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Fatal(path)
			}
			if err := c.f.save(path); err != nil {
				t.Fatal(err)
			}
		}
	}
	d := c.f.secondToll.shoals.rent
	q, r := d.Cases[0], d.Cases[1]
	start, xp := c.f.Elapsed, c.f.Progress.XP
	proof, freight := c.f.shoalIndex(shoalEvidence), c.f.shoalIndex(shoalFreight)
	choose := func(id string, s jobPrompt, k int) {
		mintGuide(p, id, s.Site, true)
		if c.v.Council == nil {
			c.approachQuest("use:" + s.Site)
			if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != s.Site {
				c.fail(fmt.Sprintf("prompt at %s was %+v", s.Site, c.v.Nearby))
			}
		}
		pierChoice(c, s.Site, fmt.Sprintf(":%d", k))
	}
	c.acceptQuest(q.ID)
	save("clerk")
	choose(q.ID, d.Witness[freight], 0)
	save("witness")
	choose(q.ID, d.Roll, 0)
	exhibit := d.Proof[proof]
	choose(q.ID, exhibit, 1-exhibit.Correct)
	if c.f.progress(q) != 2 {
		c.fail("bad claim accepted")
	}
	trialCheckpoint(p, dir)
	choose(q.ID, exhibit, exhibit.Correct)
	c.visit(q.NPC)
	c.claim(q.ID)
	c.acceptQuest(r.ID)
	route := 0
	ending := proof
	if fight {
		route = 1
		ending = 1 - proof
	}
	choose(r.ID, d.Appeal, route)
	if fight {
		mintGuide(p, r.ID, d.Counter.Site, true)
		c.visit(d.Counter.Site)
		if c.f.Marks["cleared:"+d.Guard] == 0 {
			c.turn("engage:" + d.Guard)
			for i := 0; i < 240 && c.f.Marks["cleared:"+d.Guard] == 0; i++ {
				c.fight()
			}
		}
		if c.f.Marks["cleared:"+d.Guard] == 0 || c.wipes > 0 {
			c.fail("guard still on duty")
		}
		save("punt")
		trialCheckpoint(p, dir)
		choose(r.ID, d.Counter, 0)
		choose(r.ID, d.Bind, 0)
	} else {
		pair := d.Pledges
		if proof == 1 {
			pair = d.Forgery
		}
		choose(r.ID, pair[0], pair[0].Correct)
		if name == "" {
			pierChoice(c, d.Change.Site, ":1")
			mintGuide(p, r.ID, d.Counter.Site, true)
			var offers []string
			c.f.rentCard(d.Counter.Site, &councilCard{}, func(_ string, label string) { offers = append(offers, label) })
			if len(offers) != 1 || offers[0] != d.Leave {
				c.fail("unguarded ledger")
			}
			trialCheckpoint(p, dir)
			pierChoice(c, d.Change.Site, ":1")
		}
		trialCheckpoint(p, dir)
		choose(r.ID, pair[1], 1-pair[1].Correct)
		if c.f.progress(r) != 2 {
			c.fail("wrong testimony accepted")
		}
		choose(r.ID, pair[1], pair[1].Correct)
		if c.f.Marks["cleared:"+d.Guard] != 0 {
			c.fail("collector intervened")
		}
	}
	c.visit(d.Decide.Site)
	save("hearing")
	if c.v.Council == nil || len(c.v.Council.Replies) != route+1 {
		c.fail("unsupported settlement")
	}
	choose(r.ID, d.Decide, ending)
	trialCheckpoint(p, dir)
	c.visit(r.NPC)
	c.claim(r.ID)
	trialCheckpoint(p, dir)
	if !c.f.done(r.ID) || c.f.Marks[rentEnding] != ending+1 || c.f.Marks[shoalEvidence] != proof+1 || c.f.Marks[shoalFreight] != freight+1 {
		c.fail("lost settlement")
	}
	t.Logf("Z03.50–51 paper=%t fight=%t ending=%d time %.1fs %.1fm wins %d downs %d low %d%% XP %d to %d", proof == 0, fight, ending+1, c.f.Elapsed-start, c.walked, c.kills, c.downs, c.low, xp, c.f.Progress.XP)
	settled := c.f.Progress.XP
	if ending == 0 {
		c.visit(d.Witness[0].Site)
		save("skiff")
		for i := range 2 {
			pierChoice(c, d.Witness[i].Site, ":ride")
			trialCheckpoint(p, dir)
			if !c.f.near(c.f.place(d.Witness[1-i].Site)) {
				c.fail("skiff off course")
			}
		}
	} else {
		if name == "" {
			c.f.give(d.Iron, 1)
		}
		c.visit(d.Bind.Site)
		save("bench")
		iron, filings := c.f.count(d.Iron), c.f.count(d.Filings)
		if iron > c.f.ingredientClaims().needed(d.Iron) {
			pierChoice(c, d.Bind.Site, ":file")
			trialCheckpoint(p, dir)
			if c.f.count(d.Iron) != iron-1 || c.f.count(d.Filings) != filings+d.Yield {
				c.fail("wrong filing rate")
			}
		} else if c.v.Council == nil || len(c.v.Council.Replies) != 1 {
			c.fail("charged unavailable stock")
		}
	}
	if c.f.Progress.XP != settled {
		c.fail("settlement paid twice")
	}
	c.acceptQuest("shoal_call")
}
