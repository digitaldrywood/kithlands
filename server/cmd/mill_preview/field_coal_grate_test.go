package main

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestValveGrate(t *testing.T) {
	dir := trialBandDir(t)
	for _, mode := range []string{"crawl", "lift", "wedge", "retreat", "parcel"} {
		t.Run(mode, func(t *testing.T) {
			p := choirPilot(t, dir, true)
			f := p.f
			q := f.secondToll.coal.Choir.Jobs[1].Quest
			f.questItem("done:"+q.After, 1)
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(q.Event, 1)
			site := f.choirStep(1, 1).Site
			item := f.secondToll.coal.Choir.Grate.Item
			f.warpInFormation(f.place(site).point)
			delete(f.Goods, item)
			f.kilnChoirReply(site, "grate:wedge")
			if f.Marks[grateWave] != 0 || f.progress(q) != 1 {
				t.Fatal("free wedge")
			}
			if mode == "parcel" {
				f.Marks[mintParcel] = grateParcel
			} else {
				f.give(item, 1)
			}
			trialCheckpoint(p, dir)
			if mode == "crawl" {
				pierChoice(p.campaign, site, ":1:0")
				trialCheckpoint(p, dir)
				if p.f.Marks[grateResult] != grateCrawl || p.f.progress(q) != 2 || p.f.count(item) != 1 {
					t.Fatal("ordinary route")
				}
				return
			}
			action := mode
			if mode == "parcel" || mode == "retreat" {
				action = "wedge"
			}
			pierChoice(p.campaign, site, ":grate:"+action)
			trialCheckpoint(p, dir)
			f = p.f
			if mode == "parcel" && f.Marks[mintParcel] != spentParcel {
				t.Fatal("unspent delivery")
			}
			if !p.v.Combat || f.progress(q) != 1 || f.Marks[grateResult] != 0 || (f.count(item) == 0) != (action == "wedge") {
				t.Fatal("commitment", f.Marks[grateWave], f.count(item))
			}
			f.kilnChoirReply(site, "1:0")
			if mode == "retreat" {
				p.input(fieldCommand{Go: true, point: f.place(choirPrefix + "pipe").point})
				for range 150 {
					p.tick("")
					if !p.v.Combat {
						break
					}
				}
				if f.Marks[grateWave] != 0 || f.progress(q) != 1 || f.count(item) != 0 || p.wipes != 0 {
					t.Fatal("retreat", f.Marks[grateWave], p.wipes)
				}
				pierChoice(p.campaign, site, ":1:0")
				if f.Marks[grateResult] != grateCrawl {
					t.Fatal("fallback")
				}
				return
			}
			for range 120 {
				if !p.v.Combat {
					break
				}
				p.fight()
			}
			trialCheckpoint(p, dir)
			if p.f.Marks[grateResult] != grateWon || p.f.progress(q) != 2 || p.kills != 0 || p.wipes != 0 {
				t.Fatal("rescue failed", p.wipes, p.kills, p.f.Marks[grateWave])
			}
		})
	}
}

func TestEarnedValveGrate(t *testing.T) {
	root := os.Getenv("KITHLANDS_GRATE_OPEN")
	if root == "" {
		t.Skip("requires earned Oil for water opening fights")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"preset", "auto", "solo"} {
		t.Run(mode, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			file, action := "18.json", "lift"
			if mode == "solo" {
				file, action = "14.json", "wedge"
				g = trialGame20(t)
			}
			path := restSaveCopy(t, filepath.Join(root, mode, file))
			f, err := g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			save := func(name string) {
				if out := os.Getenv("KITHLANDS_GRATE_OUT"); out != "" {
					dest := filepath.Join(out, mode+"-"+name+".json")
					if _, err := os.Lstat(dest); !os.IsNotExist(err) {
						t.Fatal(dest)
					}
					if err := f.save(dest); err != nil {
						t.Fatal(err)
					}
				}
			}
			j := f.secondToll.coal.Choir.Jobs[1]
			q := j.Quest
			if f.Marks["accepted:"+q.ID] == 0 || f.progress(q) != 0 {
				t.Fatal("expected the opening fight")
			}
			s := f.choirStep(1, 0)
			pierChoice(c, s.Site, ":0:"+strconv.Itoa(s.Correct))
			s = f.choirStep(1, 1)
			c.visit(s.Site)
			save("decision")
			pilotGrate(c, s.Site, action, save)
			pierChoice(c, j.Steps[2].Site, ":2:0")
			p := &pilgrimage{campaign: c, path: path, trialDir: dir}
			p.claim(q.ID)
			if err = f.save(path); err != nil {
				t.Fatal(err)
			}
			f, err = g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			c.f = f
			c.v = f.step(fieldCommand{Init: true}, time.Unix(1, 0))
			save("return")
			c.acceptQuest("coal_interval")
			for n := range 4 {
				s = f.choirStep(2, n)
				if n == 1 && s.Site != j.Steps[2].Site {
					t.Fatal("no relay")
				}
				pierChoice(c, s.Site, ":"+strconv.Itoa(n)+":0")
			}
			p.claim("coal_interval")
			if !f.done("coal_interval") || f.Marks[grateResult] != grateWon {
				t.Fatal("lost valve work")
			}
		})
	}
}

func pilotGrate(c *campaign, site, action string, save func(string)) {
	c.t.Helper()
	f := c.f
	q := f.secondToll.coal.Choir.Jobs[1].Quest
	start, xp, coins, wins := f.Elapsed, f.Progress.XP, f.Gold, c.kills
	downs, wipes := c.downs, c.wipes
	item := f.secondToll.coal.Choir.Grate.Item
	left := f.count(item)
	if action == "wedge" && f.Marks[mintParcel] != grateParcel && f.Marks[rescueBillet] == 0 {
		left--
	}
	replyPier(c, site, ":grate:"+action)
	if save != nil {
		save("defend")
	}
	for range 140 {
		if !c.v.Combat {
			break
		}
		c.fight()
	}
	c.t.Logf("grate %s %.1fs downs=%d wipes=%d iron=%d", action, f.Elapsed-start, c.downs-downs, c.wipes-wipes, left)
	if save != nil {
		f.kilnChoirReply(site, "grate:wedge")
	}
	if f.Marks[grateWave] != 0 || f.count(item) != left || f.Marks[grateResult] != grateWon || f.progress(q) != 2 || f.Progress.XP != xp || f.Gold != coins || c.kills != wins || c.wipes != wipes {
		c.fail("extra payout or rescue failed")
	}
}
