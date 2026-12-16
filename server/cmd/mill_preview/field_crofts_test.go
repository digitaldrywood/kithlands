package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRegionalSeedPackets(t *testing.T) {
	sources := map[string]string{
		"alden": "apple", "rook": "apple", "mira": "well", "brin": "redcap",
		"kest": "apiary", "fenn": "moss", "vara": "well", "oren": "blossom", "sol": "marsh",
	}
	packets := map[string]int{}
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			c := campaign{t: t, f: fresh(t), low: 100}
			c.tick("story:" + d.ID)
			f := c.f
			site, lane, seed := d.croft()
			stock := f.seed(seed).Stock
			packets[stock]++
			h := d.Detour.Hollow
			expected := hollowNode(d.ID)
			if sources[d.ID] == h.Branch.Source {
				expected = branchNode(d.ID)
			} else if sources[d.ID] != h.Source {
				t.Fatal("missing farm")
			}
			if site != expected || !strings.Contains(f.seedSource(seed), lane) || f.economy.Nodes[sources[d.ID]].Seed != "" {
				t.Fatal(site, expected, f.seedSource(seed))
			}
			before := f.count(stock)
			produce := f.economy.Nodes[site].Item
			old := f.count(produce)
			c.visit(site)
			if f.count(stock) != before+1 || f.count(produce) <= old || strings.Contains(f.seedSource(seed), lane) || !strings.Contains(c.v.Message, "Garden") {
				t.Fatal(c.v.Message, f.count(stock), f.seedSource(seed))
			}
			saved := filepath.Join(t.TempDir(), "croft.json")
			if err := f.save(saved); err != nil {
				t.Fatal(err)
			}
			g, err := testGame(t).newField(fieldShared, saved)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := g.siteAction(g.place(site)); ok || g.count(stock) != before+1 || strings.Contains(g.seedSource(seed), lane) {
				t.Fatal("cooldown, packet or claim lost on reload")
			}
			g.Elapsed = g.Refill[site] + 1
			old = g.count(produce)
			use(t, g, site)
			if g.count(stock) != before+1 || g.count(produce) <= old {
				t.Fatal("regrowth", g.Progress.Message)
			}
		})
	}
	for _, s := range fresh(t).economy.Seeds {
		if s.Stock != "" && packets[s.Stock] != 3 {
			t.Fatal("farm coverage", packets)
		}
	}
}

func TestCroftInterrupted(t *testing.T) {
	f := fresh(t)
	pulse(f, fieldCommand{Action: "story:rook"})
	site := hollowNode("rook")
	f.warp(f.place(site).point)
	pulse(f, fieldCommand{Action: "use:" + site})
	if f.gathering != site {
		t.Fatal("no harvest started")
	}
	pulse(f, fieldCommand{DX: 1})
	if f.gathering != "" || f.Marks["croft:"+site] != 0 || f.count("pumpkin_seed") != 0 {
		t.Fatal("interrupted reward")
	}
	use(t, f, site)
	if f.count("pumpkin_seed") != 1 {
		t.Fatal("could not retry")
	}
}

func TestGardenLandmarks(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.give("pumpkin_seed", 4)
	f.warp(f.place("market").point)
	seen := map[string]bool{}
	for range f.economy.Plots {
		start := f.anchor()
		v := pulse(f, fieldCommand{Action: "use:open_bed"})
		if v.BedLandmark == "" || v.BedHint == "" || len(f.path) != 0 || start != f.anchor() || f.pending != "" {
			t.Fatal("expected directions only", v.BedHint, f.path, f.pending)
		}
		target := ""
		for plot, guide := range f.economy.PlotGuides {
			if v.BedHint == guide.Hint && v.BedLandmark == guide.Landmark {
				target = plot
			}
		}
		if target == "" {
			t.Fatal("unknown directions", v.BedHint)
		}
		pulse(f, fieldCommand{Go: true, point: f.place(target).point})
		waitFor(t, f, func() bool { return len(f.path) == 0 })
		id := f.freeBed()
		if id != target || seen[id] || f.pending != "" || len(f.Beds) != len(seen) || f.count("pumpkin_seed") != 4-len(seen) {
			t.Fatal("walk should only position", id, f.anchor(), f.Progress.Message)
		}
		seen[id] = true
		pulse(f, fieldCommand{Action: "seed:pumpkin"})
		if f.Beds[id].ID != "pumpkin" {
			t.Fatal("cannot plant selection", id)
		}
	}
	v := pulse(f, fieldCommand{Action: "use:open_bed"})
	if v.BedLandmark != "" || len(f.path) > 0 || f.count("pumpkin_seed") != 0 || len(seen) != 4 {
		t.Fatal(v.BedHint)
	}
	for id, b := range f.Beds {
		if b.ID != "pumpkin" || b.Fed || b.Watered {
			t.Fatal("changed bed", id, b)
		}
	}
}

func TestGardenLandmarkRefusals(t *testing.T) {
	f := fresh(t)
	v := pulse(f, fieldCommand{Action: "story:alden"})
	if v.BedLandmark != "" {
		t.Fatal("off-map landmark")
	}
	f = fresh(t)
	f.Foes[0].Chasing = true
	if _, marker := f.bedGuide(true); marker != "" {
		t.Fatal("walk in combat")
	}
	f.Foes = f.Foes[:1]
	f.Foes[0].Chasing = false
	f.Foes[0].point = f.place("plot").point
	for id, seed := range f.economy.Plots {
		if id != "plot" {
			f.Beds[id] = farmBed{ID: seed, Due: 90}
		}
	}
	if _, marker := f.bedGuide(false); marker != "" {
		t.Fatal("walk to defended bed")
	}
	f.Foes = nil
	f.warp(f.place("market").point)
	pulse(f, fieldCommand{Action: "use:open_bed"})
	if len(f.path) != 0 || f.frame(false).BedLandmark != "camp" {
		t.Fatal("expected camp directions", f.Progress.Message)
	}
	f.Beds["plot"] = farmBed{ID: "flax", Due: 55}
	waitFor(t, f, func() bool { return len(f.path) == 0 })
	if b := f.Beds["plot"]; b.ID != "flax" || b.Due != 55 || b.Watered {
		t.Fatal("tended on arrival", b)
	}
}

func TestGardenLandmarksAcrossGap(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.mesh = makeMesh([]fieldRect{{point{0, 0}, 20, 10}, {point{0, 11}, 20, 10}}, nil)
	f.world.Sites = []fieldSite{
		{point: point{0, 7}, ID: "across", Name: "Across", Kind: "plant"},
		{point: point{9, 0}, ID: "same", Name: "Same", Kind: "plant"},
	}
	f.indexServices()
	f.Members[f.Leader] = point{0, 4}
	f.economy.PlotGuides["across"] = f.economy.PlotGuides["plot"]
	f.economy.PlotGuides["same"] = f.economy.PlotGuides["farm"]
	if _, target := f.bedGuide(false); target != "farmer" {
		t.Fatal("must skip closer island", target)
	}
	f.Beds["same"] = farmBed{ID: "flax", Due: 20}
	if _, marker := f.bedGuide(false); marker != "" {
		t.Fatal("walk to other island")
	}
}

func TestGardenManualCare(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	plot := f.place("plot").point
	f.warp(plot)
	f.sow("plot", "apple")
	initial := f.Beds["plot"]
	water := fieldCommand{Action: "water:plot:apple"}
	if f.frame(false).Crops[0].Tend != water.Action {
		t.Fatal("missing water action")
	}
	f.warp(f.place("market").point)
	v := pulse(f, water)
	if c := v.Crops[0]; c.Landmark != "camp" || c.Hint == "" || c.Tend != "" || f.Beds["plot"].Watered || len(f.path) > 0 {
		t.Fatal(c)
	}
	f.warp(plot)
	pulse(f, water)
	b := f.Beds["plot"]
	if !b.Watered || b.Due >= initial.Due {
		t.Fatal(b)
	}
	f.Elapsed = b.Due + 1
	harvest := fieldCommand{Action: "harvest:plot:apple"}
	if c := pulse(f, water).Crops[0]; c.Tend != harvest.Action {
		t.Fatal(c)
	}
	f.warp(f.place("market").point)
	pulse(f, harvest)
	if f.Beds["plot"].ID != "apple" || len(f.path) > 0 {
		t.Fatal("remote harvest")
	}
	f.warp(plot)
	before := f.count("apple")
	pulse(f, harvest)
	after := f.count("apple")
	pulse(f, harvest)
	if after <= before || after != f.count("apple") || len(f.Beds) > 0 {
		t.Fatal("stale harvest", f.Beds, f.Progress.Message)
	}
}

func TestReturningFarmSeed(t *testing.T) {
	f := contractParty(t, "rook")
	f.give("pumpkin_seed", 2)
	f.Refill[hollowNode("rook")] = 1
	f.Elapsed = 91
	save := filepath.Join(t.TempDir(), "veteran.json")
	if err := f.save(save); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	c := campaign{t: t, f: g, low: 100}
	c.tick("story:visit:rook")
	if g.Visiting != "rook" {
		t.Fatal(c.v.Message)
	}
	c.visit(hollowNode("rook"))
	if g.count("pumpkin_seed") != 3 || !g.returnFromVisit() {
		t.Fatal(c.v.Message)
	}
	pulse(g, fieldCommand{Action: "seed:pumpkin"})
	if g.Beds["plot"].ID != "pumpkin" || g.count("pumpkin_seed") != 2 {
		t.Fatal(g.Progress.Message)
	}
}
