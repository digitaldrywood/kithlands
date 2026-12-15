package main

import (
	"path/filepath"
	"testing"
)

func TestWildRoads(t *testing.T) {
	f := fresh(t)
	ferry := f.place("roads")
	start := f.place(f.wild.Routes[ferry.ID])
	var count int
	for _, s := range f.world.Sites {
		if !f.wild.Wilderness.inside(s.point) {
			continue
		}
		count++
		if p, _ := f.mesh.project(s.point); p != s.point {
			t.Errorf("blocked site %s at %v => %v", s.ID, s.point, p)
		}
		if s.ID != start.ID && len(f.mesh.route(start.point, s.point)) == 0 {
			t.Errorf("no road to %s", s.ID)
		}
	}
	if count != 54+len(f.wild.Regions)+len(f.wild.Delta.Sites)+2*len(f.wild.Crossing.Shrines)+len(f.wild.Crossing.Gates)+2 {
		t.Fatal(count)
	}
	for _, p := range f.world.Patrols {
		if f.wild.Wilderness.inside(p.point) && !f.mesh.clear(p.point, point{p.ToX, p.ToZ}) {
			t.Errorf("blocked patrol %s", p.ID)
		}
	}
	use(t, f, "roads")
	if f.anchor() != f.wild.Regions[0].Arrival {
		t.Fatal("missed ferry", f.anchor(), f.Progress.Message)
	}
	for i, r := range f.wild.Regions {
		if i > 0 {
			use(t, f, f.wild.Regions[i-1].ID+"_down")
		}
		if f.anchor() != r.Arrival {
			t.Fatal("missed crossing", r.ID, f.anchor(), f.Progress.Message)
		}
	}
	use(t, f, "rime_back")
	if !f.near(ferry) {
		t.Fatal("could not return", f.anchor())
	}
}

func TestWildStories(t *testing.T) {
	f := fresh(t)
	file := filepath.Join(t.TempDir(), "expedition.json")
	for _, r := range f.wild.Regions {
		f.warp(f.place(r.Steps[0].Site).point)
		f.journalAction("pin:" + r.ID)
		if f.Pinned != r.ID {
			t.Fatal("can't pin", r.ID)
		}
		gold := f.Gold
		for i, step := range r.Steps {
			var frame fieldFrame
			f.wildFrame(&frame)
			if frame.Quests[0].ID != r.ID {
				t.Fatal(frame.Quests[0])
			}
			site := f.place(step.Site)
			f.warp(site.point)
			if step.Item != "" {
				if f.count(step.Item) != 0 {
					t.Fatal("unexpected material")
				}
				f.wildSite(site)
				if f.wildStep(r) != i {
					t.Fatal("bypassed delivery")
				}
				f.give(step.Item, 1)
			}
			if step.Guardian != "" {
				f.wildSite(site)
				if f.wildStep(r) != i {
					t.Fatal("bypassed guardian")
				}
				f.questKill(f.foe(step.Guardian))
			}
			f.wildSite(site)
			if f.wildStep(r) != i+1 {
				t.Fatal("blocked", step)
			}
			if i == 2 {
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
				next, err := testGame(t).newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				f = next
				if f.wildStep(r) != i+1 || !f.near(site) || f.Pinned != r.ID {
					t.Fatal("lost route on save")
				}
			}
		}
		if f.Gold != gold+r.Gold || f.Pinned != "" {
			t.Fatal("bad reward", r.ID)
		}
		f.wildSite(f.place(r.Steps[0].Site))
		if f.Gold != gold+r.Gold {
			t.Fatal("claimed twice")
		}
	}
}

func TestWildSecrets(t *testing.T) {
	f := fresh(t)
	for key, s := range f.wild.Secrets {
		site := f.place(key)
		serial := f.Serial
		prior := f.count(s.Item)
		f.warp(site.point)
		f.wildSite(site)
		if f.Serial != serial {
			t.Fatal("secret visible early")
		}
		use(t, f, "roads")
		if !f.near(site) {
			t.Fatal("remote travel exploit")
		}
		f.warp(f.place(s.Clue).point)
		f.wildSite(f.place(s.Clue))
		f.warp(site.point)
		f.wildSite(site)
		f.wildSite(site)
		if f.Serial != serial+1 || f.count(s.Item) != prior+2 {
			t.Fatal("wrong cache reward", key)
		}
	}
}

// Begin at camp with the first two companions recruited, then rely exclusively
// on player commands, including all cross-region walks, casts and harvesting.
func TestWildJourney(t *testing.T) {
	if testing.Short() {
		t.Skip("full field journey")
	}
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(f.rules.Levels[2])
	f.rest(&f.Progress)
	c := campaign{t: t, f: f, low: 100}
	c.visit("roads")
	for _, r := range f.wild.Regions {
		for i, step := range r.Steps {
			if step.Item != "" {
				c.visit(step.Source)
			}
			c.visit(step.Site)
			if f.wildStep(r) != i+1 {
				c.fail("stage did not advance " + step.Site)
			}
		}
		c.visit(r.ID + "_hint")
		c.visit(r.ID + "_cache")
		if f.Marks["cache:"+r.ID+"_cache"] != 1 {
			c.fail("no treasure in " + r.ID)
		}
		c.visit(r.ID + "_camp")
		c.report(r.ID)
	}
	c.visit("rime_back")
	if !f.near(f.place("roads")) {
		c.fail("return failed")
	}
}

func TestJournalDistrict(t *testing.T) {
	f := fresh(t)
	check := func(want string, steps int) {
		t.Helper()
		var frame fieldFrame
		f.wildFrame(&frame)
		found := ""
		for _, q := range frame.Quests {
			if q.Local {
				if found != "" || q.StepsDone != steps {
					t.Fatalf("unexpected local quest %#v", q)
				}
				found = q.ID
			}
		}
		if found != want {
			t.Fatalf("local objective %q, want %q", found, want)
		}
	}
	check("", 0)
	use(t, f, "roads")
	check("brine", 0)
	use(t, f, "brine_home")
	check("brine", 1)
	use(t, f, "brine_down")
	check("rowan", 0)
	use(t, f, "rowan_down")
	check("clinker", 0)
	use(t, f, "clinker_down")
	check("rime", 0)
	use(t, f, "sun_road")
	check("sunwash", 0)
	use(t, f, "sun_back")
	check("", 0)
}
