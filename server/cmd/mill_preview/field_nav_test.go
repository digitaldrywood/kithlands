package main

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"
)

func TestSpiritDetour(t *testing.T) {
	f := fresh(t)
	f.mesh = makeMesh([]fieldRect{{W: 24, D: 24}}, []fieldRect{{W: 4, D: 12}})
	start, body := point{-9, 0}, point{9, 0}
	f.warp(start)
	f.Afterlife = &fieldRecovery{Stage: "spirit", point: body}
	var frame fieldFrame
	f.recoveryFrame(&frame)
	r := frame.Afterlife
	if r.Next == nil || !f.mesh.clear(start, *r.Next) || r.Distance <= start.dist(body) || len(f.path) > 0 {
		t.Fatal("unreachable turn, straight-line distance or unsolicited walk", r)
	}
	f.recoverStep(fieldCommand{Action: "recovery:walk"}, 0)
	if len(f.path) < 2 || *r.Next != f.path[0] {
		t.Fatal("arrow disagrees with first turn", r.Next, f.path)
	}
	for range 100 {
		f.recoverStep(fieldCommand{}, .1)
		if len(f.path) == 0 {
			break
		}
	}
	if !f.canReclaim() || f.anchor().dist(body) < 2.5 {
		t.Fatal("wrong reclaim position", f.anchor())
	}
	f.recoverStep(fieldCommand{Go: true, point: body}, 1)
	if f.anchor() != body {
		t.Fatal("manual movement inside reclaim range was blocked", f.anchor())
	}
}

func (m navMesh) nearest(p point) (point, int) {
	best := math.Inf(1)
	var q point
	index := -1
	for i, c := range m {
		h := point{max(c.lo.X, min(p.X, c.hi.X)), max(c.lo.Z, min(p.Z, c.hi.Z))}
		if d := p.dist(h); d < best {
			best, q, index = d, h, i
			if best == 0 {
				break
			}
		}
	}
	return q, index
}

func TestProjectionMatchesNearest(t *testing.T) {
	mesh := makeMesh([]fieldRect{{W: 24, D: 24}, {point: point{18, 0}, W: 8, D: 6}}, []fieldRect{{W: 4, D: 12}, {point: point{-7, -3}, W: 2, D: 4}})
	for x := -14.0; x <= 24; x += .5 {
		for z := -14.0; z <= 14; z += .5 {
			p := point{x, z}
			want, cell := mesh.nearest(p)
			if got, i := mesh.project(p); got != want || i != cell {
				t.Fatalf("%v projected to %v cell %d, want %v cell %d", p, got, i, want, cell)
			}
		}
	}
}

func TestExpeditionProjection(t *testing.T) {
	f := fresh(t)
	for _, mesh := range []navMesh{nil, f.mesh, f.rideMesh} {
		check := func(p point) {
			t.Helper()
			want, cell := mesh.nearest(p)
			if got, i := mesh.project(p); got != want || i != cell {
				t.Fatalf("projected %v to %v/%d, want %v/%d", p, got, i, want, cell)
			}
		}
		for _, p := range []point{{-2000, -2000}, {2000, 2000}, {0, 0}, {-1.25, 2.3}} {
			check(p)
		}
		for i := 0; i < len(mesh); i += 43 {
			for _, p := range []point{mesh[i].lo, mesh[i].hi, mesh[i].lo.add(point{-.04, .08})} {
				check(p)
			}
		}
	}
}

func TestSiteIndex(t *testing.T) {
	f := fresh(t)
	f.world.Sites = slices.Clone(f.world.Sites)
	s := f.world.Sites[0]
	if i, ok := f.siteIndex[s.ID]; !ok || i != 0 {
		t.Fatal("missing first site")
	}
	f.world.Sites[0].Name = "Renamed"
	if f.place(s.ID).Name != "Renamed" {
		t.Fatal("stale site")
	}
	f.world.Sites[0], f.world.Sites[1] = f.world.Sites[1], f.world.Sites[0]
	if f.place(s.ID).ID != s.ID {
		t.Fatal("lost moved site")
	}
	f.world.Sites = append(f.world.Sites, fieldSite{ID: "appended"})
	if f.place("appended").ID != "appended" {
		t.Fatal("lost new site")
	}
}

func TestFieldRoutes(t *testing.T) {
	b, err := os.ReadFile("../../../shared/field_world.json")
	if err != nil {
		t.Fatal(err)
	}
	var w fieldWorld
	if err = json.Unmarshal(b, &w); err != nil {
		t.Fatal(err)
	}
	mesh := makeMesh(w.Areas, w.Blocks)
	spawn := point{-5, 0}
	check := func(id string, a, b point) {
		if q, _ := mesh.project(b); q.dist(b) > .001 {
			t.Errorf("%s placed outside navigation at %v, nearest %v", id, b, q)
		}
		path := mesh.route(a, b)
		if len(path) == 0 {
			t.Errorf("%s unreachable at %v", id, b)
		}
		for _, p := range path {
			if !mesh.clear(a, p) {
				t.Errorf("%s obstructed segment %v -> %v", id, a, p)
			}
			a = p
		}
	}
	for _, s := range w.Sites {
		check(s.ID, spawn, s.point)
	}
	for _, p := range w.Patrols {
		check(p.ID, spawn, p.point)
		check(p.ID, p.point, point{p.ToX, p.ToZ})
	}
}

func TestFieldCollision(t *testing.T) {
	mesh := makeMesh([]fieldRect{{point{0, 0}, 10, 10}}, []fieldRect{{point{0, 0}, .01, 3}})
	a, b := point{-4, 0}, point{4, 0}
	if mesh.clear(a, b) {
		t.Fatal("thin obstacle is not solid")
	}
	path := mesh.route(a, b)
	if len(path) < 2 || path[len(path)-1] != b {
		t.Fatal(path)
	}
	for _, p := range path {
		if !mesh.clear(a, p) {
			t.Fatal("route crosses solid", a, p)
		}
		a = p
	}
	if len(makeMesh([]fieldRect{{point{-1, -1}, 2, 2}, {point{1, 1}, 2, 2}}, nil).route(point{-1, -1}, point{1, 1})) > 0 {
		t.Fatal("squeezed through touching corners")
	}
}

func TestValePatrolClearance(t *testing.T) {
	f := fresh(t)
	for _, site := range f.world.Sites {
		if !slices.ContainsFunc(f.vale, func(area fieldRect) bool { return area.inside(site.point) }) {
			continue
		}
		switch site.Kind {
		case "npc", "merchant", "rest", "recruit":
		default:
			if f.economy.Stations[site.Kind] == "" {
				continue
			}
		}
		for _, p := range f.world.Patrols {
			line := point{p.ToX, p.ToZ}.sub(p.point)
			near := p.point
			if lengthSquared := line.X*line.X + line.Z*line.Z; lengthSquared > 0 {
				offset := site.sub(p.point)
				toward := (offset.X*line.X + offset.Z*line.Z) / lengthSquared
				near = near.add(line.mul(min(1, max(0, toward))))
			}
			margin := site.dist(near) - f.rules.Foes[p.Kind].Aggro
			if margin <= f.rules.Rested.Radius {
				t.Errorf("%s patrol leaves %.2fm around %s, need more than %.2fm", p.ID, margin, site.Name, f.rules.Rested.Radius)
			}
		}
	}
}

func TestTorTurnInStaysPeaceful(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("hermit").point)
	use(t, f, "hermit")
	f.reply("reply:topic:nettle")
	f.reply("reply:accept:nettle")
	f.harvestSource("moss")
	f.harvestSource("moss_east")
	f.reply("reply:complete:nettle")
	for tick := range 200 {
		if c := f.conversation(); f.inBattle() || c == nil || !c.Solved || c.Selected != "nettle" {
			t.Fatalf("receipt interrupted after %.1fs by %q", float64(tick)/10, f.Target)
		}
		pulse(f, fieldCommand{})
	}
	f.warp(f.foe("stag").point)
	if !pulse(f, fieldCommand{}).Combat {
		t.Fatal("the road to Tor must remain guarded")
	}
}

func TestPortalChoiceAcrossSearches(t *testing.T) {
	split := makeMesh([]fieldRect{{W: 20, D: 20}}, []fieldRect{{W: 4, D: 6}})
	blocked := makeMesh([]fieldRect{{W: 20, D: 20}}, []fieldRect{{W: 4, D: 20}})
	start, end := point{-8, 0}, point{8, 0}
	turn := split.route(start, end)
	if len(turn) < 2 || turn[0].Z >= 0 {
		t.Fatal("expected the lower-index portal at equal cost", turn)
	}
	original := slices.Clone(turn)
	for k, order := range []navMesh{split, blocked, split} {
		for _, z := range []float64{1, -1, 0} {
			a, b := start.add(point{Z: z}), end.add(point{Z: z})
			route := order.route(a, b)
			if k == 1 {
				if len(route) > 0 {
					t.Fatalf("crossed blocked strip %v", route)
				}
			} else if z == 0 {
				if !slices.Equal(original, route) {
					t.Fatalf("unstable tie %v", route)
				}
			} else if len(route) < 2 || route[0].Z*z <= 0 {
				t.Fatalf("wrong portal at %v: %v", z, route)
			}
		}
	}
	if !slices.Equal(turn, original) {
		t.Fatal("later searches altered a live path")
	}
}

func BenchmarkRoadDetour(b *testing.B) {
	game, err := loadGame(fieldShared)
	if err != nil {
		b.Fatal(err)
	}
	f, err := game.newField(fieldShared, "")
	if err != nil {
		b.Fatal(err)
	}
	var detours [][2]point
	sites := f.world.Sites
	for i, start := range sites {
		end := sites[(i+17)%len(sites)]
		if !f.mesh.clear(start.point, end.point) {
			detours = append(detours, [2]point{start.point, end.point})
		}
	}
	if len(detours) == 0 {
		b.Fatal("expected blocked routes between sites")
	}
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		pair := detours[i%len(detours)]
		f.mesh.route(pair[0], pair[1])
		i++
	}
}
