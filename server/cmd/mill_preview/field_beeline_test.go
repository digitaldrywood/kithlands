package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBeeLine(t *testing.T) {
	f := fresh(t)
	d := &f.wild.BeeLine
	h := f.wild.Regions[1].Hunt
	if h.Host != beeHunt {
		t.Fatal("missing Hartwood")
	}
	f.questItem(h.Host, 1)
	for i, run := range d.Runs {
		if f.combAt(run.Foe+"_ground") != 0 {
			t.Fatal("uncleared trail")
		}
		f.wildHuntKill(f.foe(run.Foe))
		if f.combAt(run.Foe+"_ground") != i+1 {
			t.Fatal("no comb")
		}
		f.tipComb(i + 1)
		for _, p := range run.Path {
			f.warp(p)
			f.walkBees()
		}
		if f.Marks[beeCarry] != 0 || f.Marks["hunt:"+beeHunt] != i+1 || f.combAt(run.Foe+"_ground") != 0 {
			t.Fatal("invented kill or duplicate")
		}
	}
	if f.huntStatus(h) != "ready" {
		t.Fatal("missing hand-in")
	}
	intake := f.wild.Delta.Tale.Sections[1]
	if f.beeSeal(intake) {
		t.Fatal("wax before hand-in")
	}
	f.warp(f.place(h.Host).point)
	if !f.wildHostReply(h.Host, "complete") || f.wildHostReply(h.Host, "complete") || !f.beeSeal(intake) {
		t.Fatal("wax reward")
	}
	f.questItem(deltaStart, 1)
	f.warp(f.place(intake.Site).point)
	f.visitDelta(intake.Site)
	if f.Marks[intake.Site] != 1 || f.Marks[intake.Source] != 0 || f.deltaOption(intake.Site) {
		t.Fatal("bad seal")
	}
}

func TestEarnedBeeLine(t *testing.T) {
	for _, mode := range []string{"TRIO", "SOLO"} {
		t.Run(mode, func(t *testing.T) {
			src := os.Getenv("KITHLANDS_BEE_" + mode)
			if src == "" {
				t.Skip("requires an earned Moon Hollow inscription save")
			}
			g := testGame(t)
			g.chooseFounder = true
			path := restSaveCopy(t, src)
			c := &campaign{t: t, low: 100, walkQuests: true, dodgeWarnings: true}
			load := func() {
				f, err := g.newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				c.f = f
				c.v = f.step(fieldCommand{Init: true}, time.Unix(1, 0))
			}
			save := func(stage string) {
				if out := os.Getenv("KITHLANDS_BEE_OUT"); out != "" {
					dest := filepath.Join(out, mode+"-"+stage+".json")
					if _, err := os.Stat(dest); !os.IsNotExist(err) {
						t.Fatal(dest)
					}
					if err := c.f.save(dest); err != nil {
						t.Fatal(err)
					}
				}
			}
			load()
			c.visit(beeHunt)
			save("perrin")
			c.turn("reply:accept:" + beeHunt)
			if c.f.Marks[beeHunt] == 0 || c.f.Marks[beeCleared]&1 == 0 {
				t.Fatal("missing older trail", c.f.Marks[beeCleared], c.v.Message)
			}
			pilotBeeLine(c, save, func() {
				if err := c.f.save(path); err != nil {
					t.Fatal(err)
				}
				load()
			})
		})
	}
}

func pilotBeeLine(c *campaign, save func(string), reload func()) {
	t := c.t
	t.Helper()
	if save == nil {
		save = func(string) {}
	}
	start, xp := c.f.Elapsed, c.f.Progress.XP
	for side, run := range c.f.wild.BeeLine.Runs {
		site := run.Foe + "_ground"
		walkShore(c, []point{c.f.place(site).point})
		save(run.Foe + "-stand")
		c.visit(site)
		if c.f.Marks[beeCarry] != side+1 {
			t.Fatal("no tip", c.v.Message, c.f.Marks[beeCleared])
		}
		save(run.Foe + "-tip")
		for i := range run.Path {
			if i <= 1 && reload != nil {
				reload()
				verifyBeeBeacon(t, c.v, run.Path[i])
				if i == 1 {
					save(run.Foe + "-walk")
				}
			}
			beacon := c.utilityRow(beeHunt).Beacon
			if beacon == nil || beacon.ID != beeMarker {
				t.Fatal("missing petals", i, c.utilityRow(beeHunt))
			}
			walkShore(c, []point{beacon.point})
		}
	}
	c.visit(beeHunt)
	c.turn("reply:complete:" + beeHunt)
	save("paid")
	if !c.f.done(beeHunt) || c.f.Marks[beeHome] != 3 || c.wipes != 0 {
		t.Fatal("did not settle both hives")
	}
	t.Logf("Bee line %.1fs XP %d to %d level=%d patrol credit=%d", c.f.Elapsed-start, xp, c.f.Progress.XP, c.v.Level, c.f.Marks["hunt:"+beeHunt])
}

func verifyBeeBeacon(t *testing.T, v fieldFrame, want point) {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var frame struct {
		Quests []journalEntry `json:"quests"`
	}
	if err = json.Unmarshal(raw, &frame); err != nil {
		t.Fatal(err)
	}
	for _, q := range frame.Quests {
		if q.ID == beeHunt && q.Beacon != nil && q.Beacon.ID == beeMarker && q.Beacon.point == want {
			return
		}
	}
	t.Fatal("missing petal marker after reload", want)
}
