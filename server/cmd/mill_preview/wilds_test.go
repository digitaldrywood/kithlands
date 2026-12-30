package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestWildPursuit(t *testing.T) {
	for _, id := range []string{"brine_boss", "rowan_boss", "clinker_boss", "rime_boss"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.awardXP(f.rules.Levels[9])
			i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == id })
			e := &f.Foes[i]
			origin := e.point
			for n, phase := range f.rules.Foes[e.Kind].Phases {
				unguarded := 0
				for _, mode := range []string{"stay", "guard", "dodge"} {
					f.rest(&f.Progress)
					e.disengage()
					e.point = origin
					e.Returning, e.Chasing, e.Timer = false, true, 0
					e.HP = int(float64(e.MaxHP) * phase.Threshold / 100)
					mark := origin.add(point{0, 5})
					f.Members[0] = mark
					f.Shield = 0
					f.events = nil
					before := f.Progress.HP[0]
					f.advanceFoe(i, .1)
					if id == "brine_boss" {
						if liveBlast(e) || e.dist(mark) >= 5 {
							t.Fatal("starter guardian should close to melee")
						}
						mark = e.add(point{Z: 1.28})
						f.Members[0] = mark
						e.Hits = 1
						f.advanceFoe(i, .1)
					}
					if e.Cast != phase.Name || e.Remaining != phase.Windup || e.AOEX != mark.X || e.AOEZ != mark.Z || e.Phase != n+1 {
						t.Fatalf("missing warning %s: %+v", phase.Name, e)
					}
					switch mode {
					case "dodge":
						f.Members[0] = mark.add(point{Z: -5})
					case "guard":
						f.Shield = 5
					}
					f.advanceFoe(i, e.Remaining)
					loss := before - f.Progress.HP[0]
					if mode == "stay" {
						unguarded = loss
					}
					if (loss == 0) != (mode == "dodge") || mode == "guard" && loss >= unguarded {
						t.Fatalf("%s %s lost %d", phase.Name, mode, loss)
					}
					releases := 0
					for _, hit := range f.events {
						if hit.Kind != "rupture" {
							continue
						}
						releases++
						if hit.Actor != id || hit.Label == "" || hit.Label != phase.Release || hit.X != mark.X || hit.Z != mark.Z || hit.Radius != phase.Radius {
							t.Fatalf("%s impact changed: %+v", phase.Name, hit)
						}
					}
					if releases != 1 {
						t.Fatalf("%s released %d times", phase.Name, releases)
					}
				}
			}
		})
	}
}

func wildRoadSites(t *testing.T, f *fieldSession) map[string]string {
	t.Helper()
	var files []string
	for _, pattern := range []string{"field_winter*.json", "field_salt_*.json"} {
		matches, err := filepath.Glob(filepath.Join(fieldShared, pattern))
		if err != nil || len(matches) == 0 {
			t.Fatalf("missing site layers for %s: %v", pattern, err)
		}
		files = append(files, matches...)
	}
	for _, name := range []string{"wilderness", "crossing", "sunwash", "pier_supply", "hind", "reed_crown", "orchard_return", "garden_return", "lodge_return", "pines_return", "tide_return", "gallery_return", "stag", "floe", "undertow", "collar", "rime_bells", "fen_return", "cloister_return", "ballad", "springhead", "glasscase", "seedbed", "shelter", "coal_arrival", "coal_spill", "coal_meadow", "coal_yard", "objection", "relief", "thrush", "rime_line", "oven", "roost_exchange", "gallery_stubs", "beacon", "print", "tide_beacon"} {
		files = append(files, filepath.Join(fieldShared, "field_"+name+".json"))
	}
	expected := map[string]string{}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var layer struct {
			Sites []struct {
				fieldSite
				Wild bool
			}
		}
		if err := json.Unmarshal(data, &layer); err != nil {
			t.Fatal(file, err)
		}
		for _, site := range layer.Sites {
			if !site.Wild && !(site.Kind == "side" && f.wild.Wilderness.inside(site.point)) {
				continue
			}
			if prev, ok := expected[site.ID]; ok {
				t.Fatalf("duplicate Far Roads site %s in %s and %s", site.ID, file, prev)
			}
			expected[site.ID] = file
		}
	}
	return expected
}

func TestWildRoads(t *testing.T) {
	f := fresh(t)
	ferry := f.place("roads")
	start := f.place(f.wild.Routes[ferry.ID])
	expected := wildRoadSites(t, f)
	for _, s := range f.world.Sites {
		if !f.wild.Wilderness.inside(s.point) {
			continue
		}
		if _, ok := expected[s.ID]; !ok {
			t.Errorf("unexpected Far Roads site %s", s.ID)
		}
		delete(expected, s.ID)
		if p, _ := f.mesh.project(s.point); p != s.point {
			t.Errorf("blocked site %s at %v => %v", s.ID, s.point, p)
		}
		origin := start
		if f.inCoal(s.point) {
			origin = f.place(coalHome)
		} else if f.inMint(s.point) {
			origin = f.place(mintReturn)
		} else if f.wild.Reach.inside(s.point) {
			origin = f.place("salt_back")
		}
		if s.ID != origin.ID && len(f.mesh.route(origin.point, s.point)) == 0 {
			t.Errorf("no road to %s", s.ID)
		}
	}
	for id, file := range expected {
		t.Errorf("missing Far Roads site %s from %s", id, file)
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

func TestWildHostConversationStaysPut(t *testing.T) {
	f := fresh(t)
	hosts := []string{"sun_home"}
	for _, r := range f.wild.Regions {
		hosts = append(hosts, r.Hunt.Host, r.Steps[0].Site)
	}
	for _, id := range hosts {
		site := f.place(id)
		f.warp(site.add(point{.8, 1.45}))
		start := f.anchor()
		for range 2 {
			v := pulse(f, fieldCommand{Action: "use:" + id})
			if v.Council == nil || f.anchor() != start || len(v.Path) != 0 {
				t.Fatal("talking moved the company or failed to open", id, start, f.anchor())
			}
		}
	}
}

func checkGuardianPrompt(t *testing.T, f *fieldSession, site, title string, enemy *foeState) {
	t.Helper()
	f.warp(f.place(site).point)
	if v := f.frame(false); v.SiteHints[site] != "Defeat "+enemy.Name || slices.ContainsFunc(v.Nearby, func(o fieldOption) bool { return o.ID == site }) {
		t.Error("wrong guardian approach", site, v.SiteHints[site])
	}
	f.Target = enemy.ID
	enemy.Chasing = true
	frame := f.frame(false)
	if !slices.Contains(frame.Available, site) {
		t.Error("missing guardian landmark", site)
	}
	if slices.ContainsFunc(frame.Nearby, func(o fieldOption) bool { return o.ID == site }) {
		t.Error("offered interaction during guardian fight", site)
	}
	if frame.Focus == nil || frame.Focus.Quest == nil || *frame.Focus.Quest != (focusQuest{title, 0, 1}) {
		t.Error("missing guardian credit", title)
	}
	f.HideObjective = true
	if f.focusCredit(enemy) != nil {
		t.Error("hidden objective revealed", title)
	}
	f.HideObjective = false
	f.Progress.Message = "Fighting"
	f.useSite(site)
	if f.pending != "" || len(f.path) != 0 {
		t.Error("queued a guarded interaction", site)
	}
	f.pending = site
	f.interact()
	if f.pending != "" || f.Progress.Message != "Fighting" {
		t.Error("arrival interrupted combat", site, f.Progress.Message)
	}
	f.Target = ""
	enemy.Chasing = false
}

func TestFarRoadsExitFixture(t *testing.T) {
	path := os.Getenv("KITHLANDS_EXIT_FIXTURE")
	if path == "" {
		t.Skip("set KITHLANDS_EXIT_FIXTURE")
	}
	f := marchingTrio(t)
	f.questItem("route:brine", 1)
	f.questItem("brine_watch", 1)
	for _, r := range f.wild.Regions {
		if r.ID == "brine" {
			f.questItem("hunt:"+r.Hunt.Host, r.Hunt.Goal)
		}
	}
	f.Pinned = "brine_watch"
	f.warp(f.place(os.Getenv("KITHLANDS_EXIT_SITE")).point)
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
}

func TestPacketBoatFixture(t *testing.T) {
	path := os.Getenv("KITHLANDS_PACKET_FIXTURE")
	if path == "" {
		t.Skip("set KITHLANDS_PACKET_FIXTURE")
	}
	f := marchingTrio(t)
	f.questItem(deltaStart, 1)
	f.questItem(deltaFlow, 1)
	f.questItem("guardian:"+f.wild.Delta.Tale.Guardian, 1)
	f.questItem(deltaDone, 1)
	f.awardXP(f.rules.Levels[9])
	f.rest(&f.Progress)
	dock := os.Getenv("KITHLANDS_PACKET_DOCK")
	for _, r := range f.wild.Regions {
		if f.wild.Delta.Tale.Ferries[dock] != r.ID+"_home" {
			continue
		}
		f.questItem("route:"+r.ID, len(r.Steps)-1)
		f.Pinned = r.ID
		f.warp(f.place(dock).point)
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Fatal("unknown boat", dock)
}

func TestWildGuardianFixture(t *testing.T) {
	path := os.Getenv("KITHLANDS_GUARDIAN_FIXTURE")
	if path == "" {
		t.Skip("set KITHLANDS_GUARDIAN_FIXTURE")
	}
	f := marchingTrio(t)
	for _, r := range f.wild.Regions {
		for i, step := range r.Steps {
			if step.Guardian != "brine_boss" {
				continue
			}
			f.questItem("route:"+r.ID, i)
			f.Pinned = r.ID
			f.awardXP(f.rules.Levels[r.Level])
			f.rest(&f.Progress)
			f.warp(f.place(step.Site).add(point{Z: 1.5}))
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("missing Candlefen guardian")
}

func TestWildGuardianPrompts(t *testing.T) {
	for _, r := range fresh(t).wild.Regions {
		t.Run(r.ID, func(t *testing.T) {
			f := marchingTrio(t)
			i := slices.IndexFunc(r.Steps, func(s wildStep) bool { return s.Guardian != "" })
			if i < 1 {
				t.Fatal("missing guardian")
			}
			step := r.Steps[i]
			e := f.foe(step.Guardian)
			if f.focusCredit(e) != nil {
				t.Fatal("credit before quest")
			}
			f.questItem("route:"+r.ID, i)
			f.Pinned = r.ID
			checkGuardianPrompt(t, f, step.Site, r.Title, e)
			hp := e.HP
			e.HP, e.Respawn = 0, 12.5
			v := f.frame(false)
			wait := e.Name + " returns in 13s"
			if !slices.Contains(v.Available, step.Site) || v.SiteHints[step.Site] != wait {
				t.Error("missing respawn landmark", step.Site)
			}
			if slices.ContainsFunc(v.Nearby, func(o fieldOption) bool { return o.ID == step.Site }) {
				t.Error("offered interaction before respawn", step.Site)
			}
			if !slices.ContainsFunc(v.Quests, func(q journalEntry) bool { return q.ID == r.ID && q.Objective == wait }) {
				t.Error("wrong respawn guidance", step.Site)
			}
			e.HP, e.Respawn = hp, 0
			f.questKill(e)
			v = f.frame(false)
			if f.focusCredit(e) != nil || v.SiteHints[step.Site] != "" {
				t.Error("stale guardian objective", step.Site)
			}
			if !slices.ContainsFunc(v.Nearby, func(o fieldOption) bool { return o.ID == step.Site && o.Label == step.Cleared }) {
				t.Fatal("missing follow-up after victory", step.Site)
			}
		})
	}
}

func TestWildStories(t *testing.T) {
	f := fresh(t)
	file := filepath.Join(t.TempDir(), "expedition.json")
	for _, r := range f.wild.Regions {
		host := f.place(r.Steps[0].Site)
		gold, xp, serial := f.Gold, f.Progress.XP, f.Serial
		reward := f.questXP(r.Level, r.XP)
		accept, complete := "reply:accept:"+r.ID, "reply:complete:"+r.ID
		check := func(status string) {
			t.Helper()
			c := f.conversation()
			if c == nil || c.Selected != r.ID || c.Name != host.Name || c.Quest != r.Title || c.Errand == nil || c.Errand.Status != status || c.Errand.Level != r.Level || c.Errand.XP != reward || c.Errand.Gold != r.Gold {
				t.Fatalf("%s expected %s, got %+v", r.ID, status, c)
			}
			goal := len(r.Steps) - 2
			if c.Errand.Goal != goal || c.Errand.Count != min(goal, max(0, f.wildStep(r)-1)) {
				t.Fatal("conversation counted as fieldwork", r.ID, c.Errand)
			}
			marker := f.questHosts()[host.ID]
			if status == "done" {
				if f.Recent[0].GearHeroID != f.Lineup[f.Leader] {
					t.Fatal("missing road reward recipient", r.ID, f.Recent[0])
				}
				if marker != "" || !c.Solved || c.Errand.Item == "" || c.Errand.Item != f.Recent[0].Loot {
					t.Fatal("incorrect completion receipt", r.ID, marker, c.Errand)
				}
			} else if marker != status {
				t.Fatal("marker disagrees with dialogue", r.ID, marker, status)
			}
		}
		f.warp(host.point)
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
				f.wildSite(site)
				if f.wildStep(r) != i || f.count(step.Item) != 1 {
					t.Fatal("old stock bypassed local work", r.ID)
				}
				source := f.place(step.Source)
				f.warp(source.point)
				if dest, _ := f.routeObjective(r, step); dest.ID != source.ID {
					t.Fatal("no local gathering lead", r.ID, dest.ID)
				}
				f.useFacility(source, source.ID)
				f.warp(site.point)
			}
			if step.Guardian != "" {
				enemy := f.foe(step.Guardian)
				hp := enemy.HP
				enemy.HP, enemy.Respawn = 0, 12.5
				f.wildSite(site)
				if f.wildStep(r) != i || !strings.HasSuffix(f.Progress.Message, "13s") {
					t.Fatal("early guardian defeat", f.Progress.Message)
				}
				enemy.HP, enemy.Respawn = hp, 0
				f.questKill(enemy)
				o, ok := f.wildOption(site)
				dest, goal := f.routeObjective(r, step)
				if !ok || dest.ID != site.ID || goal != step.Cleared || o.Label != goal {
					t.Fatal("missing guardian follow-up", r.ID, o, goal)
				}
			}
			before := len(f.events)
			f.wildSite(site)
			if i > 0 && i < len(r.Steps)-1 {
				f.wildSite(site)
				if len(f.events) != before+1 || f.events[before].Kind != "chime" || f.events[before].Target != site.ID {
					t.Fatal("expected a single signal", r.ID, f.events[before:])
				}
			}
			switch i {
			case 0:
				check("offer")
				f.reply(complete)
				f.warp(f.place("camp").point)
				f.reply(accept)
				if f.wildStep(r) != 0 || f.Pinned != "" {
					t.Fatal("automatic or remote acceptance", r.ID)
				}
				f.warp(host.point)
				f.wildSite(host)
				f.reply(accept)
				f.reply(accept)
				f.reply(complete)
				check("active")
				if f.Pinned != r.ID {
					t.Fatal("missing pin", r.ID)
				}
			case len(r.Steps) - 1:
				check("ready")
				f.warp(f.place("camp").point)
				f.reply(complete)
				if f.wildStep(r) != i || f.Gold != gold || f.Progress.XP != xp || f.Serial != serial {
					t.Fatal("automatic or remote payment", r.ID)
				}
				f.warp(host.point)
				f.wildSite(host)
				f.reply(complete)
				check("done")
				f.reply(complete)
			}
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
				f.warp(host.point)
				f.wildSite(host)
				check("active")
				f.reply(complete)
				if f.wildStep(r) != i+1 || f.Gold != gold {
					t.Fatal("premature payment after reload", r.ID)
				}
			}
		}
		if f.Gold != gold+r.Gold || f.Progress.XP != xp+reward || f.Serial != serial+1 || f.Pinned != "" {
			t.Fatal("bad reward", r.ID)
		}
		f.wildSite(host)
		f.reply(complete)
		if f.Gold != gold+r.Gold || f.Progress.XP != xp+reward || f.Serial != serial+1 {
			t.Fatal("claimed twice")
		}
	}
}

func TestSmugglerGalleryRoundTrip(t *testing.T) {
	for _, pass := range []struct {
		kind  string
		start point
		level int
	}{
		{"cave", point{66, 209}, 4},
		{"mine", point{-66, 279}, 6},
		{"vault", point{72, 362}, 8},
	} {
		t.Run(pass.kind, func(t *testing.T) {
			f := marchingTrio(t)
			f.warpInFormation(pass.start)
			walk := func(goal point) {
				t.Helper()
				pulse(f, fieldCommand{Go: true, point: goal})
				waitFor(t, f, func() bool { return len(f.path) == 0 })
				if f.anchor().dist(goal) > .01 {
					t.Fatalf("stopped at %v on the way to %v", f.anchor(), goal)
				}
			}
			chest := f.place(pass.kind + "_hoard")
			secret, ok := f.wild.Secrets[chest.ID]
			if !ok || secret.Clue != pass.kind+"_inscription" || secret.Hint == "" {
				t.Fatal("missing chamber or inscription", chest.ID)
			}
			clue := f.place(secret.Clue)
			walk(clue.point)
			if _, open := f.wildOption(chest); open || f.mesh.clear(clue.point, chest.point) {
				t.Fatal("cache exposed before reading the clue or bypassed the gallery bend")
			}
			use(t, f, clue.ID)
			if f.Progress.Message != secret.Hint {
				t.Fatal("missing directions", f.Progress.Message)
			}
			f = reloadOrders(t, f)
			if _, open := f.wildOption(chest); !open || !f.near(clue) {
				t.Fatal("lost the clue or position on reload", f.anchor())
			}
			walk(chest.point)
			gear, material := len(f.Equipment), f.count(secret.Item)
			open := fieldCommand{Action: "use:" + chest.ID}
			claim := pulse(f, open)
			checkChestEvent(t, claim, chest, "0")
			if len(claim.LootReceipt) != 2 || len(f.Equipment) != gear+1 || f.Equipment[gear].Level != pass.level || f.count(secret.Item) != material+2 {
				t.Fatalf("expected level %d gear and two %s, got %v", pass.level, secret.Item, claim.LootReceipt)
			}
			f = reloadOrders(t, f)
			if !f.near(chest) || f.Marks["cache:"+chest.ID] != 1 {
				t.Fatal("lost the opened cache or position on reload", f.anchor())
			}
			repeat := pulse(f, open)
			checkChestEvent(t, repeat, chest, "")
			if len(repeat.LootReceipt) != 0 || len(f.Equipment) != gear+1 || f.count(secret.Item) != material+2 {
				t.Fatal("gallery reward changed on reopening", repeat.LootReceipt)
			}
			walk(pass.start)
		})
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
		f.Foes[0].Chasing = true
		f.pending = key
		f.interact()
		if len(f.lootReceipt) != 0 || f.Marks["cache:"+key] != 0 || f.Progress.Message != "Leave combat to interact." {
			t.Fatal("cache during combat", key, f.lootReceipt, f.Progress.Message)
		}
		for i := range f.Foes {
			e := &f.Foes[i]
			e.HP, e.Respawn, e.Chasing = 0, 30, false
		}
		open := fieldCommand{Action: "use:" + key}
		claimed := pulse(f, open)
		checkChestEvent(t, claimed, site, "0")
		if len(f.Equipment) == 0 || !slices.Equal(claimed.LootReceipt, []string{f.fitted(f.Equipment[len(f.Equipment)-1]).Name, f.material(s.Item).Name + " ×2"}) {
			t.Fatal("cache receipt", key, claimed.LootReceipt, f.Progress.Message)
		}
		gear := f.Equipment[len(f.Equipment)-1]
		if gear.Rarity != f.economy.Rarities[s.Quality] || claimed.LastLootGear != gear.ID {
			t.Fatal("secret reward or receipt mismatch", key, gear.Rarity, claimed.LastLootGear)
		}
		repeat := pulse(f, open)
		checkChestEvent(t, repeat, site, "")
		if len(repeat.LootReceipt) != 0 {
			t.Fatal("repeated cache receipt", key, repeat.LootReceipt)
		}
		if f.Serial != serial+1 || f.count(s.Item) != prior+2 {
			t.Fatal("wrong cache reward", key)
		}
	}
}

// Begin at camp with the first two companions recruited, then rely exclusively
// on player commands, including all cross-region walks, casts and harvesting.
func checkPickupMarker(t *testing.T, f *fieldSession, id string, pile *lootPile, action string) {
	t.Helper()
	for _, row := range f.frame(false).Quests {
		if row.ID != id {
			continue
		}
		if row.Action != action {
			t.Fatalf("%s expected action %q, got %+v", id, action, row)
		}
		if pile == nil {
			if row.TrophySite != nil || row.NextSite != "" {
				t.Fatalf("%s retained a local loot marker %+v", id, row)
			}
			return
		}
		if pile.ID == "" || row.NextSite != pile.ID || row.TrophySite == nil || row.TrophySite.ID != pile.ID || row.TrophySite.point != pile.point || !strings.HasPrefix(row.Objective, "Loot ") {
			t.Fatalf("%s expected loot marker %s at %v, got %+v", id, pile.ID, pile.point, row)
		}
		return
	}
	t.Fatalf("missing journal entry %s", id)
}

func TestWildHuntIronSource(t *testing.T) {
	for _, order := range []string{"accepted", "later", "spent", "forged"} {
		t.Run(order, func(t *testing.T) {
			f := fresh(t)
			r := f.wild.Regions[2]
			h := r.Hunt
			step := r.Steps[3]
			if step.Item != "iron" || h.Supply == nil || h.Supply.Handoff == "" {
				t.Fatal("missing iron handoff")
			}
			f.awardXP(f.rules.Levels[r.Level-1])
			f.warp(f.place(h.Host).point)
			f.give(step.Item, 2)
			if order == "accepted" || order == "forged" {
				if !f.routeReply(r, "accept") || f.hasRouteSupply(step) {
					t.Fatal("stockpile counted")
				}
			}
			if order == "forged" {
				f.recordRouteSupply(step.Item, step.Source)
				for range r.Steps[1:4] {
					f.advanceRoute(r, f.wildStep(r))
				}
			}
			if !f.wildHostReply(h.Host, "accept") {
				t.Fatal("could not take the hunt")
			}
			f.questItem("hunt:"+h.Host, h.Goal)
			before := f.count(step.Item)
			use(t, f, h.Host)
			f.reply("reply:complete:" + h.Host)
			card := f.hostCard()
			if card == nil || !card.Solved || (card.Clue == h.Supply.Handoff) != (order != "forged") || f.count(step.Item) != before+1 || f.wildHostReply(h.Host, "complete") {
				t.Fatal("incorrect hunt handoff", card)
			}
			f = reloadOrders(t, f)
			if order == "forged" {
				if f.Marks[step.supplyKey()] != 0 {
					t.Fatal("reopened a forged pin")
				}
				return
			}
			if order == "spent" {
				f.take(step.Item, f.count(step.Item))
				f.give(step.Item, 1)
			}
			if order != "accepted" && !f.routeReply(r, "accept") {
				t.Fatal("missing furnace offer")
			}
			if order == "spent" {
				if f.hasRouteSupply(step) {
					t.Fatal("replacement iron counted")
				}
				return
			}
			if !f.hasRouteSupply(step) || f.questIngredients()[step.Item] != 1 || f.wildStep(r) != 1 {
				t.Fatal("lost iron or skipped clues")
			}
			for _, s := range r.Steps[1:4] {
				f.warp(f.place(s.Site).point)
				f.wildSite(f.place(s.Site))
			}
			if f.wildStep(r) != 4 || f.count(step.Item) != before || f.Marks[step.supplyKey()] != 0 {
				t.Fatal("unexpected pin cost or repeated credit")
			}
		})
	}
}

func TestWildPatrolFixture(t *testing.T) {
	path := os.Getenv("KITHLANDS_PATROL_WARNING")
	if path == "" {
		t.Skip("set KITHLANDS_PATROL_WARNING")
	}
	f, i := patrolWindup(t, os.Getenv("KITHLANDS_PATROL_ACTOR"))
	f.Progress.XP = f.rules.Levels[f.Foes[i].Level-1]
	f.rest(&f.Progress)
	save := filepath.Join(t.TempDir(), "patrol.json")
	if err := f.save(save); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(save, path); err != nil {
		t.Fatal(err)
	}
}

func TestBurrWolfLunge(t *testing.T) {
	const id = "rowan_pack1"
	checkPatrolDive(t, id, "Burr snap", 1.2)
	t.Run("interrupt", func(t *testing.T) {
		f, i := patrolWindup(t, id)
		e := &f.Foes[i]
		start, hp := e.point, f.Progress.HP[tank]
		f.advanceFoe(i, e.Remaining-.8)
		if !liveBlast(e) || e.point == start || e.Stun > 0 {
			t.Fatal("missing moving counter window", e.Cast, e.Remaining)
		}
		pulse(f, fieldCommand{Action: "interrupt"})
		if liveBlast(e) || e.Stun <= 0 || f.Progress.HP[tank] != hp || f.Cooldowns["interrupt"] <= 0 {
			t.Fatal("Daze did not stop the lunge", e.Cast, e.Stun)
		}
	})
	t.Run("spacing", func(t *testing.T) {
		f := marchingTrio(t)
		i, e := f.liveFoe(id)
		if e == nil {
			t.Fatal("missing wolf")
		}
		f.awardXP(f.rules.Levels[e.Level-1])
		f.rest(&f.Progress)
		f.warp(e.add(point{Z: -4}))
		f.Target = id
		f.advanceFoe(i, .05)
		if !liveBlast(e) || !strings.Contains(f.frame(false).Enemies[i].CastWarning, "Spread") {
			t.Fatal("no spacing cue")
		}
		hp := f.Progress.HP
		f.Members[healer].Z -= e.Radius + .5
		f.advanceFoe(i, e.Remaining+.01)
		after := f.Progress.HP
		if after[tank] >= hp[tank] || after[striker] >= hp[striker] || after[healer] != hp[healer] {
			t.Fatal("only the stacked heroes should be bitten", hp, after)
		}
	})
}

func TestCloudbreakBackstep(t *testing.T) {
	f := fresh(t)
	i, e := f.liveFoe("clinker_pack4")
	if e == nil {
		t.Fatal("missing Cloudbreak patrol")
	}
	f.awardXP(f.rules.Levels[e.Level-1])
	f.rest(&f.Progress)
	f.warp(e.add(point{Z: -4}))
	f.Target = e.ID
	f.advanceFoe(i, .05)
	f.advanceFoe(i, .05)
	if !liveBlast(e) {
		t.Fatal("missing opening cast")
	}
	f = reloadOrders(t, f)
	e = &f.Foes[i]
	hp := f.Progress.HP[0]
	start := f.anchor()
	retreat := start.add(point{Z: -1.5})
	center := point{e.AOEX, e.AOEZ}
	if !f.insideImpact(0, center, e.Radius) || center.dist(retreat) <= e.Radius || e.Radius <= start.dist(retreat) {
		t.Fatal("an inward aim should let a short backstep clear the shot", start, center, e.Radius)
	}
	for range 8 {
		pulse(f, fieldCommand{})
	}
	if !liveBlast(e) {
		t.Fatal("no time to read the warning")
	}
	pulse(f, fieldCommand{Go: true, point: retreat})
	waitFor(t, f, func() bool { return !liveBlast(e) })
	if f.Progress.HP[0] != hp || e.Stun <= 0 || e.Returning {
		t.Fatal("a short retreat should dodge the cinders without leaving combat", f.anchor(), e.Status)
	}
}

func TestHartwoodHiveToss(t *testing.T) {
	for _, response := range []string{"solo", "spread", "guard", "interrupt", "dodge", "escape", "stand"} {
		t.Run(response, func(t *testing.T) {
			f := fresh(t)
			if response != "solo" && response != "dodge" && response != "interrupt" {
				f.unlock("rook")
			}
			i, e := f.liveFoe("rowan_pack4")
			if e == nil {
				t.Fatal("missing road raider")
			}
			f.awardXP(f.rules.Levels[e.Level-1])
			f.rest(&f.Progress)
			f.warp(e.add(point{Z: -4}))
			f.Target = e.ID
			f.advanceFoe(i, .05)
			f.advanceFoe(i, .05)
			p := f.currentPatrol(i)
			if !liveBlast(e) || e.Cast != p.Opener.Name || e.Remaining < 1.5 {
				t.Fatal("missing opening warning", e.Cast, e.Remaining)
			}
			hp := f.Progress.HP[tank]
			mark := point{e.AOEX, e.AOEZ}
			switch response {
			case "guard", "interrupt":
				pulse(f, fieldCommand{Action: response})
				if response == "interrupt" {
					if liveBlast(e) || f.Progress.HP[tank] != hp {
						t.Fatal("interruption left a hive in flight", e.Cast)
					}
					return
				}
				if !f.guarded(tank) {
					t.Fatal("guard unavailable")
				}
			case "spread":
				f.Members[striker].Z -= 1.5
			case "dodge":
				f.Members[tank].Z -= 1.5
			}
			f.advanceFoe(i, e.Remaining+.01)
			if response == "solo" || response == "spread" {
				if liveBlast(e) || f.Progress.HP[tank] >= hp || f.Progress.HP[tank] <= 0 {
					t.Fatal("an isolated hit should not break the hive", e.Cast, f.Progress.HP)
				}
				return
			}
			if response == "dodge" || response == "guard" {
				if liveBlast(e) || response == "dodge" && (f.Progress.HP[tank] != hp || e.Stun <= 0) {
					t.Fatal("defended toss released bees", e.Cast, f.Progress.HP)
				}
				return
			}
			if f.Progress.HP[tank] <= 0 || f.Progress.HP[tank] >= hp || !liveBlast(e) || e.Cast != p.FollowUp.Name {
				t.Fatal("expected a second chance", e.Cast, f.Progress.HP)
			}
			f = reloadOrders(t, f)
			e = &f.Foes[i]
			if !liveBlast(e) || e.Cast != p.FollowUp.Name || e.Radius <= p.Opener.Radius || e.Remaining < 2 || (point{e.AOEX, e.AOEZ}) != mark || f.frame(false).Enemies[i].CastWarning != p.FollowUp.Warning {
				t.Fatal("swarm warning changed on load", e.Cast)
			}
			hp = f.Progress.HP[tank]
			if response == "escape" {
				f.Members[tank].Z -= e.Radius
			}
			f.advanceFoe(i, e.Remaining+.01)
			if liveBlast(e) || f.Progress.HP[tank] <= 0 || (f.Progress.HP[tank] == hp) != (response == "escape") {
				t.Fatal("bad swarm impact", hp, f.Progress.HP)
			}
			t.Logf("L%d after toss %d after swarm %d", e.Level, hp, f.Progress.HP[tank])
		})
	}
}

func TestWildPatrolStrikes(t *testing.T) {
	f := fresh(t)
	for _, r := range f.wild.Regions {
		if r.Level <= 3 {
			continue
		}
		seen := map[string]bool{}
		for _, id := range r.Hunt.Patrols {
			i, _ := f.liveFoe(id)
			strike := f.currentPatrol(i).Opener
			if strike == nil {
				continue
			}
			seen[strike.Name] = true
			t.Run(id, func(t *testing.T) {
				for _, dodge := range []bool{false, true} {
					f, i := patrolWindup(t, id)
					e := &f.Foes[i]
					if e.Cast != strike.Name || f.frame(false).Enemies[i].CastWarning != strike.Warning {
						t.Fatal("lost the patrol warning", e.Cast)
					}
					if dodge {
						if strike.VolleyBeyond > 0 {
							f.Members[0] = e.add(point{X: -f.approachReach()})
						} else {
							f.Members[0] = point{e.AOEX, e.AOEZ - strike.Radius - 1}
						}
					}
					before := f.Progress.HP[0]
					f.advanceFoe(i, e.Remaining+.01)
					if dodge {
						if f.Progress.HP[0] != before || e.Stun <= 0 || liveBlast(e) {
							t.Fatal("leaving the strike did not give a safe opening", e.Cast, e.Stun)
						}
					} else if f.Progress.HP[0] >= before {
						t.Fatal("standing in a strike was harmless", e.Cast)
					}
				}
			})
		}
		if len(seen) < 2 {
			t.Fatal("missing distinct patrol attacks", r.Name)
		}
	}
}

func TestWildSupplyCommission(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	var route wildRegion
	var supply wildStep
	for _, r := range f.wild.Regions {
		for _, s := range r.Steps {
			if s.Item == "iron" {
				route, supply = r, s
			}
		}
	}
	if supply.Item == "" || !f.routeReply(route, "accept") {
		t.Fatal("missing iron route")
	}
	f.Gold = 100
	f.setCount("iron", 2)
	var order questDef
	for _, q := range f.questBook {
		if q.ID == "smith" {
			order = q
		}
	}
	f.warp(f.place(order.NPC).point)
	f.openQuestHost(order.NPC)
	f.reply("reply:topic:smith")
	f.reply("reply:accept:smith")
	card := f.conversation()
	if card == nil || len(card.Replies) == 0 || card.Replies[0].ID != "commission:smith:0" {
		t.Fatal("ordinary stock was reserved before recovering route iron", card)
	}
	f.recordRouteSupply(supply.Item, supply.Source)
	f.reply("reply:" + card.Replies[0].ID)
	if f.Gold != 100 || f.count("iron") != 2 || f.progress(order) != 0 {
		t.Fatal("stale commission spent the split anvil supply", f.count("iron"), f.Gold)
	}
	review := f.conversation()
	if review == nil || len(review.Replies) == 0 || !strings.Contains(review.Question, route.Title) || !strings.Contains(review.Replies[0].ID, ":review:") {
		t.Fatal("missing route warning", review)
	}
	recipe, ok := f.commissionRecipe(order)
	batch := f.batchReview(recipe, order.To, f.ingredientClaims(), false)
	if !ok || batch == nil || !strings.Contains(batch.Detail, route.Title) {
		t.Fatal("missing workshop warning", batch)
	}
	f.give("iron", 1)
	f.reply("reply:" + review.Replies[0].ID)
	if f.Gold != 100 || f.count("iron") != 3 {
		t.Fatal("stale review spent changed stock")
	}
	f.reply("reply:commission:smith:0")
	if f.Gold != 100-order.Commission || f.count("iron") != 1 || !f.hasRouteSupply(supply) || f.progress(order) != 1 {
		t.Fatal("spare ore did not cover the commission", f.Gold, f.count("iron"))
	}
	f = reloadOrders(t, f)
	sale := f.questSale(f.material("iron"), "market", f.ingredientClaims())
	if sale == nil || !strings.Contains(sale.Detail, route.Title) {
		t.Fatal("merchant missed the remaining pin supply after reload", sale)
	}
}

func TestWildSupplyLegacy(t *testing.T) {
	f := fresh(t)
	for _, r := range f.wild.Regions {
		for i, s := range r.Steps {
			if s.Item == "" {
				continue
			}
			f.questItem("route:"+r.ID, i)
			f.give(s.Item, 1)
			f = reloadOrders(t, f)
			dest, _ := f.routeObjective(r, s)
			if dest.ID != s.Site || f.questIngredients()[s.Item] != 1 {
				t.Fatal("legacy route lost its supplies", r.ID)
			}
			f.warp(dest.point)
			f.wildSite(dest)
			if f.wildStep(r) != i+1 || f.count(s.Item) != 0 {
				t.Fatal("legacy turn-in failed", r.ID)
			}
		}
	}
}

func TestWildSupplyBeforeClues(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, founderCamp(t, g, "alden"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Herbalism", "Mining"} {
		pulse(f, fieldCommand{Action: "trade:learn:" + name})
	}
	for _, r := range f.wild.Regions {
		for index, s := range r.Steps {
			if s.Item == "" {
				continue
			}
			source := f.place(s.Source)
			gather := func() {
				t.Helper()
				f.Elapsed = max(f.Elapsed, f.Refill[s.Source])
				f.warp(source.point)
				before := f.count(s.Item)
				f.useFacility(source, source.ID)
				if f.count(s.Item) <= before {
					t.Fatal("harvest failed", r.ID, f.Progress.Message)
				}
			}
			gather()
			if !f.routeReply(r, "accept") || f.hasRouteSupply(s) {
				t.Fatal("pre-acceptance stock counted", r.ID)
			}
			gather()
			if !f.hasRouteSupply(s) || f.wildStep(r) != 1 || f.questIngredients()[s.Item] != 1 {
				t.Fatal("early harvest lost or skipped a clue", r.ID)
			}
			if !f.take(s.Item, f.count(s.Item)) {
				t.Fatal("could not spend supply", r.ID)
			}
			f.give(s.Item, 1)
			if f.hasRouteSupply(s) {
				t.Fatal("replacement counted", r.ID)
			}
			gather()
			f = reloadOrders(t, f)
			for _, clue := range r.Steps[1:index] {
				site := f.place(clue.Site)
				f.warp(site.point)
				f.wildSite(site)
			}
			dest, _ := f.routeObjective(r, s)
			if f.wildStep(r) != index || dest.ID != s.Site || f.missingSupply(r) != nil {
				t.Fatal("route requested another harvest", r.ID, dest.ID)
			}
			q, _, _ := f.routeOffer(r)
			if q.Description != s.Supplied || f.Progress.Message != s.Supplied || s.Supplied == "" {
				t.Fatal("guide or clue requested another harvest", r.ID)
			}
			journal := f.frame(false).Quests
			if !slices.ContainsFunc(journal, func(row journalEntry) bool {
				return row.ID == r.ID && strings.Contains(row.Description, s.Supplied)
			}) {
				t.Fatal("journal lost supply directions", r.ID)
			}
			before := f.count(s.Item)
			f.warp(dest.point)
			f.wildSite(dest)
			if f.wildStep(r) != index+1 || f.count(s.Item) != before-1 || f.Marks[s.supplyKey()] != 0 || f.questIngredients()[s.Item] != 0 {
				t.Fatal("early supply hand-in failed", r.ID)
			}
		}
	}
}

func TestWildSupplyRegrowth(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	save := founderCamp(t, g, "alden")
	f, err := g.newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Herbalism", "Mining"} {
		pulse(f, fieldCommand{Action: "trade:learn:" + name})
	}
	f.AutoLoot = false
	for _, r := range f.wild.Regions {
		for i, s := range r.Steps {
			if s.Item == "" {
				continue
			}
			if !f.routeReply(r, "accept") {
				t.Fatal("could not accept route")
			}
			f.Marks["route:"+r.ID] = i
			source := f.place(s.Source)
			spendHarvest := func() {
				t.Helper()
				f.warp(source.point)
				checkPickupMarker(t, f, r.ID, nil, "use:"+source.ID)
				f.useFacility(source, source.ID)
				if n := f.count(s.Item); n == 0 || !f.take(s.Item, n) {
					t.Fatal("could not spend gathered supply", r.ID)
				}
				if _, ok := f.siteAction(source); ok {
					t.Fatal("source still harvestable", r.ID)
				}
			}
			spendHarvest()
			f.give(s.Item, 1)
			if f.missingSupply(r) == nil {
				t.Fatal("purchased replacement bypassed recovery", r.ID)
			}
			for j, id := range r.Hunt.Patrols[:s.Recovery] {
				e := f.foe(id)
				f.warp(e.point)
				checkPickupMarker(t, f, r.ID, nil, "use:"+id+"_ground")
				f.hit(e, 0, e.HP+100, "attack")
				if j == 0 {
					f.Elapsed = f.Refill[s.Source]
					spendHarvest()
				}
			}
			pile := f.lostSupply(r, s)
			if pile == nil {
				t.Fatal("missing patrol supply", r.ID)
			}
			f.Elapsed = f.Refill[s.Source]
			checkPickupMarker(t, f, r.ID, pile, "")
			f.takeLoot(pile.ID + ":" + s.Item)
			checkPickupMarker(t, f, r.ID, nil, "use:"+s.Site)
		}
	}
}

func TestWildSupplyRecovery(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	save := founderCamp(t, g, "alden")
	base, err := g.newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range base.wild.Regions {
		t.Run(r.ID, func(t *testing.T) {
			f, err := g.newField(fieldShared, save)
			if err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(t.TempDir(), "supply.json")
			reload := func() {
				t.Helper()
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
				f, err = g.newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
			}
			for i, s := range r.Steps {
				if s.Item == "" {
					continue
				}
				if f.hasProfession(f.economy.Nodes[s.Source].Profession) || f.count(s.Item) != 0 {
					t.Fatal("expected untrained founder without supplies")
				}
				f.AutoLoot = false
				f.warp(f.place(s.Site).point)
				e := f.foe(r.Hunt.Patrols[0])
				var pile lootPile
				f.recoverSupply(e, &pile)
				key := "recovery:" + s.Site
				if f.Marks[key] != 0 || len(pile.Items) != 0 {
					t.Fatal("pre-credited recovery")
				}
				if !f.routeReply(r, "accept") {
					t.Fatal("could not accept route")
				}
				f.Marks["route:"+r.ID] = i
				f.give(s.Item, 1)
				reload()
				e = f.foe(r.Hunt.Patrols[0])
				ordinary := f.lootMaterial(s.Item, 1)
				f.Drops = append(f.Drops, lootPile{point: e.point, Items: []fieldItem{ordinary}})
				if f.lostSupply(r, s) != nil || f.neededLoot([]fieldItem{ordinary}, f.openBook())[s.Item] != "" {
					t.Fatal("ordinary drop bypassed patrol", r.ID)
				}
				f.Drops = f.Drops[:len(f.Drops)-1]
				reserved := f.lootMaterial(s.Item, 1)
				reserved.Delivery = "other"
				f.Drops = append(f.Drops, lootPile{point: e.point, Items: []fieldItem{reserved}})
				if f.lostSupply(r, s) != nil || f.neededLoot([]fieldItem{reserved}, f.openBook())[s.Item] != "" {
					t.Fatal("reserved item counted toward district supply")
				}
				f.Drops = f.Drops[:len(f.Drops)-1]
				away := *e
				away.point = f.place("camp").point
				f.recoverSupply(&away, &pile)
				if f.Marks[key] != 0 {
					t.Fatal("credited a distant kill")
				}
				for j := 0; j < s.Recovery; j++ {
					e = f.foe(r.Hunt.Patrols[j])
					f.warp(e.point)
					got := f.focusCredit(e)
					if got == nil || got.Count != j || got.Goal != s.Recovery || got.Name != "Recover · "+f.material(s.Item).Name {
						t.Fatal("missing recovery preview", got)
					}
					dest, text := f.routeObjective(r, s)
					if dest.ID != e.ID+"_ground" || !strings.Contains(text, r.Hunt.Objective) || f.Marks[key] != j {
						t.Fatal("missing patrol guidance", text, j)
					}
					if !f.hasProfession(f.economy.Nodes[s.Source].Profession) {
						clue := f.routeClue(r, f.wildStep(r))
						if !strings.Contains(clue, "loot the last body") || !strings.Contains(clue, f.material(s.Item).Name) {
							t.Fatal("missing supply instructions", clue)
						}
					}
					f.hit(e, 0, e.HP+100, "attack")
					if j+1 < s.Recovery && f.lostSupply(r, s) != nil {
						t.Fatal("early supply")
					}
					if j == 0 {
						reload()
					}
				}
				reload()
				p := f.lostSupply(r, s)
				if p == nil || f.count(s.Item) != 1 {
					t.Fatal("missing manual drop")
				}
				f.warp(p.point)
				if f.focusCredit(e) != nil || f.neededLoot(p.Items, f.openBook())[s.Item] != r.Title {
					t.Fatal("recovery did not switch to pickup")
				}
				_, text := f.routeObjective(r, s)
				if !strings.HasPrefix(text, "Loot ") {
					t.Fatal(text)
				}
				f.recoverSupply(e, &pile)
				if len(pile.Items) > 0 || f.Marks[key] != 0 {
					t.Fatal("duplicate while unlooted")
				}
				checkPickupMarker(t, f, r.ID, p, "")
				f.warp(f.place("camp").point)
				checkPickupMarker(t, f, r.ID, nil, "use:roads")
				f.warp(f.place("sun_peak").point)
				checkPickupMarker(t, f, r.ID, nil, "use:sun_peak")
				f.warp(p.point)
				checkPickupMarker(t, f, r.ID, p, "")
				if dir := os.Getenv("KITHLANDS_SUPPLY_FIXTURES"); dir != "" {
					if err := f.save(filepath.Join(dir, r.ID+".json")); err != nil {
						t.Fatal(err)
					}
				}
				f.takeLoot(p.ID + ":" + s.Item)
				reload()
				checkPickupMarker(t, f, r.ID, nil, "use:"+s.Site)
				dest, _ := f.routeObjective(r, s)
				if f.count(s.Item) != 2 || dest.ID != s.Site {
					t.Fatal("pickup did not redirect to handoff")
				}
				f.warp(dest.point)
				f.wildSite(dest)
				if f.wildStep(r) != i+1 || f.count(s.Item) != 1 {
					t.Fatal("handoff failed")
				}
			}
		})
	}
}

type districtPressure struct {
	engages, ticks, low, damage, warnings, impacts, level int
}

type districtTrial struct {
	guard        string
	patrol, boss districtPressure
	active       map[string]float64
}

func (d *districtTrial) observe(f *fieldSession, v fieldFrame, wiped bool) {
	if len(d.active) == 0 && !v.Combat {
		return
	}
	if d.active == nil {
		d.active = make(map[string]float64)
	}
	for i := range f.Foes {
		e := &f.Foes[i]
		if !e.Chasing {
			continue
		}
		p := &d.patrol
		if e.ID == d.guard {
			p = &d.boss
		}
		last, ok := d.active[e.ID]
		if !ok {
			if p.engages == 0 {
				p.low, p.level = 100, v.Level
			}
			p.engages++
		}
		if e.Remaining > last {
			p.warnings++
		}
		d.active[e.ID] = last
	}
	for id, remaining := range d.active {
		p := &d.patrol
		if id == d.guard {
			p = &d.boss
		}
		for _, hit := range v.Events {
			if hit.Actor == id && hit.Kind == "hit" && hit.Amount > 0 {
				p.damage += hit.Amount
				if remaining > 0 {
					p.impacts++
				}
			}
		}
		for _, member := range v.Party {
			p.low = min(p.low, 100*member.HP/member.MaxHP)
		}
		if wiped {
			p.low = 0
		}
		if e := f.foe(id); e == nil || !e.Chasing {
			delete(d.active, id)
		} else {
			d.active[id] = e.Remaining
			p.ticks++
		}
	}
}

func TestWildJourney(t *testing.T) {
	if testing.Short() {
		t.Skip("full field journey")
	}
	f, path := pilgrimWorld(t, 2048, "alden")
	p := pilgrimage{path: path, prepared: true, campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true}}
	p.turn("guide:seen")
	p.turn("loot-auto:on")
	p.collectNearby = true
	p.recruit("alden")
	p.study("Herbalism", "Mining")
	p.visit("roads")
	for index, r := range p.f.wild.Regions {
		if index == 1 {
			p.visit("brine_back")
			for _, id := range []string{"rook", "mira"} {
				p.visit("camp")
				p.recruit(id)
			}
			p.orders()
			p.visit("roads")
		}
		if index > 0 {
			p.visit(p.f.wild.Regions[index-1].ID + "_down")
		}
		p.report("Arrive " + r.Name)
		questGear := p.questGear
		p.companionsOnly = os.Getenv("KITHLANDS_WILD_BASIC") == "1"
		p.district = &districtTrial{}
		for _, step := range r.Steps {
			if step.Guardian != "" {
				p.district.guard = step.Guardian
			}
		}
		p.visit(r.Hunt.Host)
		if folder := os.Getenv("KITHLANDS_DISTRICT_SAVES"); folder != "" {
			snapshot := filepath.Join(t.TempDir(), "arrival.json")
			if err := p.f.save(snapshot); err != nil {
				t.Fatal(err)
			}
			if err := os.Link(snapshot, filepath.Join(folder, r.ID+".json")); err != nil {
				t.Fatal(err)
			}
		}
		p.turn("reply:accept:" + r.Hunt.Host)
		if p.f.huntStatus(r.Hunt) != "active" {
			p.fail("unaccepted hunt " + r.ID)
		}
		for i, step := range r.Steps {
			if step.Item != "" && !p.f.hasRouteSupply(step) {
				p.visit(step.Source)
			}
			p.visit(step.Site)
			p.answerWildStory(r, i)
			if p.f.wildStep(r) != i+1 {
				p.fail("stage did not advance " + step.Site)
			}
			if i == 2 {
				p.checkpoint(r.Name + " midpoint")
			}
		}
		p.completeDistrictHunt(r)
		expectedGear := 1
		if r.Hunt.Quality > 0 {
			expectedGear++
		}
		if p.questGear-questGear != expectedGear {
			p.fail("incorrect district equipment count for " + r.Name)
		}
		p.visit(r.ID + "_hint")
		p.visit(r.ID + "_cache")
		if p.f.Marks["cache:"+r.ID+"_cache"] != 1 {
			p.fail("no treasure in " + r.ID)
		}
		p.visit(r.ID + "_camp")
		p.refit()
		for i, sample := range []districtPressure{p.district.patrol, p.district.boss} {
			if r.Level > 3 && i == 0 && sample.warnings < 2 {
				p.fail("patrol attacks ended before the warnings in " + r.Name)
			}
			if sample.engages == 0 {
				p.fail("unobserved encounter in " + r.Name)
			}
			t.Logf("DISTRICT %s guardian=%t party=%d level=%d enemies=%d seconds=%.1f low=%d damage=%d warnings=%d impacts=%d", r.Name, i == 1, p.f.Progress.Size, sample.level, sample.engages, float64(sample.ticks)/10, sample.low, sample.damage, sample.warnings, sample.impacts)
		}
		p.district = nil
		p.checkpoint(r.Name)
	}
	p.companionsOnly = false
	p.route("sun_road", "sun_home")
	p.report("Arrive Sunwash")
	p.finishSunwash()
	p.checkpoint("Sunwash ferry")
	p.route("rowan_down", "clinker_down", "rime_back")
	if !p.f.near(p.f.place("roads")) {
		p.fail("return failed")
	}
}

func (p *pilgrimage) completeDistrictHunt(r wildRegion) {
	h := r.Hunt
	for range 400 {
		if p.v.Combat {
			p.fight()
			continue
		}
		row := p.f.huntNotice(r)
		if row.Ready {
			p.visit(h.Host)
			p.turn("reply:complete:" + h.Host)
			if p.f.done(h.Host) {
				return
			}
			continue
		}
		id := strings.TrimPrefix(row.Action, "use:")
		foe := strings.TrimSuffix(id, "_ground")
		if foe == id {
			p.fail("missing hunting ground " + row.Action)
		}
		switch {
		case p.f.engaging != "", len(p.f.path) > 0:
			p.turn("")
		case !p.f.near(p.f.place(id)):
			p.input(fieldCommand{Go: true, point: p.f.place(id).point})
		case p.f.foe(foe) != nil:
			p.turn("engage:" + foe)
		default:
			p.turn("")
		}
	}
	p.fail("hunt timeout " + h.Host)
}

func (c *campaign) answerWildStory(r wildRegion, stage int) {
	c.t.Helper()
	if stage != 0 && stage != len(r.Steps)-1 {
		return
	}
	if c.f.wildStep(r) != stage {
		c.fail("advanced without a reply " + r.ID)
	}
	if c.v.Council == nil || c.v.Council.Selected != r.ID {
		return
	}
	if stage == 0 {
		c.turn("reply:accept:" + r.ID)
	} else {
		c.turn("reply:complete:" + r.ID)
	}
}

func TestRoadJournalCapacity(t *testing.T) {
	f := fresh(t)
	f.warpInFormation(f.place(coalHome).point)
	var frame fieldFrame
	frame.Quests = make([]journalEntry, 2, 2+2*len(f.wild.Regions)+2)
	frame.Quests[0] = journalEntry{ID: "earlier", Done: true}
	frame.Quests[1] = journalEntry{ID: "later", Done: true}
	base := &frame.Quests[0]
	f.wildFrame(&frame)
	first := slices.IndexFunc(frame.Quests, func(q journalEntry) bool { return q.ID == "earlier" })
	if first != len(f.wild.Regions) || first+1 >= len(frame.Quests) || frame.Quests[first+1].ID != "later" {
		t.Fatal("regional entries must precede prior quests without reordering them", first)
	}
	if &frame.Quests[0] != base {
		t.Fatal("discarded spare journal capacity")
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
	check("brine", 0)
	pulse(f, fieldCommand{Action: "reply:accept:brine"})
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

func TestTrackedCrossing(t *testing.T) {
	f := marchingTrio(t)
	f.warp(f.place("warden").point)
	if !f.questAction("quest:accept:letter") {
		t.Fatal("missing patrol")
	}
	f.questKill(f.foe("barley"))
	f.Pinned = "letter"
	available := func(id string) bool {
		return slices.ContainsFunc(f.frame(false).Nearby, func(o fieldOption) bool { return o.ID == id && o.Travel })
	}
	f.warp(f.wild.Regions[0].Arrival)
	if available("brine_back") {
		t.Fatal("remote travel")
	}
	f.warp(f.place("brine_back").point)
	if !available("brine_back") {
		t.Fatal("missing return crossing")
	}
	pulse(f, fieldCommand{Action: "use:brine_back"})
	if !f.near(f.place("roads")) || f.Pinned != "letter" || f.Marks["patrol:letter"] != 1 {
		t.Fatal("lost patrol on crossing", f.anchor(), f.Pinned)
	}
	if !slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool {
		return row.ID == "letter" && row.Action == "use:spring_run"
	}) {
		t.Fatal("missing remaining hunting ground")
	}
	f.warp(f.place("weir_boat").point)
	if available("weir_boat") {
		t.Fatal("locked ferry offered travel")
	}
	f.questItem("done:passage_roosts", 1)
	if !available("weir_boat") {
		t.Fatal("earned ferry unavailable")
	}
	for dock := range f.wild.Delta.Tale.Ferries {
		f.warp(f.place(dock).point)
		if available(dock) {
			t.Fatal("locked packet boat offered travel", dock)
		}
	}
	f.questItem(deltaDone, 1)
	for dock, landing := range f.wild.Delta.Tale.Ferries {
		f.warp(f.place(dock).point)
		if !available(dock) {
			t.Errorf("missing packet boat travel at %s", dock)
		}
		pulse(f, fieldCommand{Action: "use:" + dock})
		checkLanding(t, f, f.place(landing).point)
	}
}

func TestValeReturnWaypoints(t *testing.T) {
	f := marchingTrio(t)
	check := func(id, exit string, ready bool) journalEntry {
		t.Helper()
		at := f.anchor()
		for _, row := range f.frame(false).Quests {
			if row.ID != id {
				continue
			}
			name := f.place(exit).Name
			if row.Action != "use:"+exit || row.Label != name || row.Ready != ready || !ready && !strings.HasPrefix(row.Objective, name+" · ") {
				t.Fatal("wrong return directions", exit, row)
			}
			if row.Beacon != nil || row.OptionalLoot != nil || at != f.anchor() || len(f.path) > 0 || f.pending != "" {
				t.Fatal("remote marker or movement", exit, row)
			}
			return row
		}
		t.Fatal("missing entry", id)
		return journalEntry{}
	}
	stops := []string{"sun_back", "vault_exit", "vault_return", "amber_exit", "amber_return"}
	for _, r := range f.wild.Regions {
		stops = append(stops, r.Exit)
	}
	for _, exit := range stops {
		f.warp(f.place(exit).point)
		if !check("letter", exit, false).Offer {
			t.Fatal("lost offer")
		}
	}
	f.warp(f.place("warden").point)
	if !f.questAction("quest:accept:letter") {
		t.Fatal("missing patrol")
	}
	foe := f.foe("barley")
	f.warp(foe.point)
	f.hit(foe, 0, foe.HP, "link")
	for _, exit := range stops {
		f.warp(f.place(exit).point)
		check("letter", exit, false)
	}
	f.warp(f.place("camp").point)
	if !slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool {
		return row.ID == "letter" && row.OptionalLoot != nil && row.Action == "use:spring_run"
	}) {
		t.Fatal("missing local clue or patrol after return")
	}
	f.questKill(f.foe("bank"))
	for _, exit := range stops {
		f.warp(f.place(exit).point)
		if check("letter", exit, true).TurnIn != f.place("warden").Name {
			t.Fatal("lost handoff")
		}
	}
}

func TestFarRoadsDungeonWaypoints(t *testing.T) {
	f := marchingTrio(t)
	f.warp(f.place("warden").point)
	if !f.questAction("quest:accept:letter") {
		t.Fatal("missing patrol")
	}
	for _, r := range f.wild.Regions {
		f.questItem("route:"+r.ID, 1)
		f.questItem(r.Hunt.Host, 1)
		f.questItem("hunt:"+r.Hunt.Host, r.Hunt.Goal)
	}
	f.questItem(deltaGrate, 1)
	for _, id := range []string{"brine", "brine_watch", f.wild.Delta.Tale.ID} {
		f.journalAction("pin:" + id)
		for _, exit := range []string{"vault_exit", "vault_return", "amber_exit", "amber_return", "roads"} {
			if exit == "roads" {
				f.warp(f.place("camp").point)
			} else {
				f.warp(f.place(exit).point)
			}
			at := f.anchor()
			v := f.frame(false)
			if v.Guidance != id || at != f.anchor() || len(f.path) > 0 || f.pending != "" {
				t.Fatalf("tracking %s at %s gave %s", id, exit, v.Guidance)
			}
			for _, want := range []string{"brine", "brine_watch", f.wild.Delta.Tale.ID} {
				i := slices.IndexFunc(v.Quests, func(q journalEntry) bool { return q.ID == want })
				if i < 0 {
					t.Fatalf("missing %s at %s", want, exit)
				}
				row := v.Quests[i]
				if row.Action != "use:"+exit || row.Local || row.Ready != (want != "brine") || row.Ready && row.TurnIn == "" {
					t.Fatal(exit, row)
				}
			}
		}
	}
}

func TestFarRoadsTurnInWaypoints(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	for _, r := range f.wild.Regions {
		f.questItem("route:"+r.ID, len(r.Steps)-1)
		f.questItem(r.Hunt.Host, 1)
		f.questItem("hunt:"+r.Hunt.Host, r.Hunt.Goal)
	}
	cross := f.wild.Crossing
	f.questItem(readings, len(cross.Shrines))
	f.questItem(bells, len(cross.Shrines))
	f.questItem("guardian:"+cross.Guardian, 1)
	f.questItem(deltaGrate, 1)
	check := func(id, target, next string) {
		t.Helper()
		var v fieldFrame
		at := f.anchor()
		f.wildFrame(&v)
		for _, q := range v.Quests {
			if q.ID != id {
				continue
			}
			if !q.Ready || q.TurnIn != f.place(target).Name || q.Action != "use:"+next || !strings.Contains(q.Label, f.place(next).Name) {
				t.Fatal(id, target, next, q)
			}
			if !f.near(f.place(next)) && !f.remoteQuestAction(q.Action) {
				t.Fatal("remote action", q)
			}
			if at != f.anchor() || len(f.path) > 0 || f.pending != "" {
				t.Fatal("reading triggered travel", q)
			}
			return
		}
		t.Fatal("missing quest", id)
	}
	travel := func(id string) {
		t.Helper()
		stop := f.place(id)
		f.warp(stop.point)
		if !f.wildSite(stop) {
			t.Fatal(id)
		}
	}
	for _, stop := range []string{"roads", "brine_down", "rowan_down", "clinker_down", "sun_road"} {
		check(f.wild.Delta.Tale.ID, "sun_home", stop)
		target := stop
		if stop == "sun_road" {
			target = cross.Seal
		}
		check(cross.ID, cross.Seal, target)
		travel(stop)
	}
	check(f.wild.Delta.Tale.ID, "sun_home", "sun_home")
	for _, stop := range []string{"sun_peak", "rime_up", "clinker_up", "rowan_up"} {
		check("brine", "brine_home", stop)
		check("brine_watch", "brine_watch", stop)
		travel(stop)
	}
	check("brine", "brine_home", "brine_home")
	check("brine_watch", "brine_watch", "brine_watch")

	f.warp(f.place("sun_home").point)
	f.questItem(deltaDone, 1)
	check("brine", "brine_home", "sun_coast")
	check("brine_watch", "brine_watch", "sun_coast")
	check("rowan", "rowan_home", "sun_hive")
	check("rime", "rime_home", "sun_peak")
	travel("sun_coast")
	check("brine_watch", "brine_watch", "brine_watch")
}

func TestWildFirstCatch(t *testing.T) {
	f := fresh(t)
	r := f.wild.Regions[0]
	h := r.Hunt
	f.warp(f.place(h.Host).point)
	const gift = "Brown trout ×2"
	if row := f.huntNotice(r); !row.Offer || row.Prize != nil || !strings.Contains(row.Reward, gift) {
		t.Fatal("unexpected first catch offer", row)
	}
	if !f.wildHostReply(h.Host, "accept") {
		t.Fatal("could not accept the hunt")
	}
	for _, target := range h.Targets {
		for _, id := range target.Grounds {
			f.wildHuntKill(f.foe(id))
		}
	}
	f = reloadOrders(t, f)
	f.warp(f.place(h.Host).point)
	before, gold, serial := f.count("trout"), f.Gold, f.Serial
	v := pulse(f, fieldCommand{Action: "use:" + h.Host})
	if v.Council == nil || v.Council.Errand == nil || v.Council.Errand.Status != "ready" || v.Council.Errand.Item != gift || v.Council.Errand.Icon != "fish" {
		t.Fatal("wrong first catch turn-in", v.Council)
	}
	f.reply("reply:complete:" + h.Host)
	f = reloadOrders(t, f)
	paid := f.PaidQuests[h.Host]
	if !f.done(h.Host) || paid.Loot != gift || paid.GearID != "" || f.Serial != serial || f.count("trout") != before+2 || f.Gold != gold+h.Gold || f.wildHostReply(h.Host, "complete") {
		t.Fatal("wrong first catch payout", paid, f.Serial, f.count("trout"), f.Gold)
	}
}

func TestWildLegacyHuntGear(t *testing.T) {
	for _, prize := range []struct {
		region, slot string
		quality      int
	}{{"brine", "ring_1", 1}, {"rowan", "hands", 2}, {"clinker", "off_hand", 2}, {"rime", "feet", 3}} {
		t.Run(prize.region, func(t *testing.T) {
			f := fresh(t)
			i := slices.IndexFunc(f.wild.Regions, func(r wildRegion) bool { return r.ID == prize.region })
			r := f.wild.Regions[i]
			h := r.Hunt
			f.economy.Drops.QuestSlots[h.Host] = prize.slot
			f.questItem(h.Host, 1)
			f.questItem("hunt:"+h.Host, h.Goal)
			f.questItem("done:"+h.Host, 1)
			f.payWildQuest(h.Host, h.Title, r.Level, h.XP, h.Gold, prize.quality)
			original := f.PaidQuests[h.Host]
			f = reloadOrders(t, f)
			f.warp(f.place(h.Host).point)
			rows := []journalEntry{f.huntNotice(r)}
			f.paidRewards(rows)
			if original.GearID == "" || rows[0].GearID != original.GearID || !strings.Contains(rows[0].Reward, original.Loot) || f.wildHostReply(h.Host, "complete") {
				t.Fatal("changed a historical hunt reward", original, rows[0])
			}
			if !slices.ContainsFunc(f.Equipment, func(item fieldItem) bool {
				return item.ID == original.GearID && item.Slot == prize.slot
			}) {
				t.Fatal("lost original hunt reward", original)
			}
		})
	}
}

func TestWildHuntSupplyValidation(t *testing.T) {
	f := fresh(t)
	h := &f.wild.Regions[0].Hunt
	for _, supply := range []*huntSupply{nil, {Item: "missing", Amount: 1}, {Item: "trout"}, {Item: "trout", Amount: 1, Handoff: "Wrong delivery"}} {
		h.Supply = supply
		if f.checkWild() == nil {
			t.Fatal("accepted invalid supplies", supply)
		}
	}
	h.Supply = &huntSupply{Item: "trout", Amount: 2}
	h.Quality = 1
	if f.checkWild() == nil {
		t.Fatal("accepted both supplies and gear")
	}
}

func TestWildHuntingGrounds(t *testing.T) {
	for _, r := range fresh(t).wild.Regions {
		t.Run(r.ID, func(t *testing.T) {
			f := fresh(t)
			h := r.Hunt
			host := f.place(h.Host)
			f.warp(host.point)
			f.wildSite(host)
			f.reply("reply:accept:" + h.Host)
			first, second := h.Targets[0], h.Targets[1]
			id := h.Patrols[1]
			e := f.foe(id)
			ground := f.place(id + "_ground")
			f.warp(ground.point)
			check := func(want string) journalEntry {
				t.Helper()
				row := f.huntNotice(r)
				if row.Action != "use:"+want || row.Ready || row.Done || !strings.Contains(row.Objective, first.Name) || !strings.Contains(row.Objective, second.Name) {
					t.Fatalf("want %s with quotas, got %+v", want, row)
				}
				return row
			}
			check(ground.ID)
			e.point = host.point
			check(ground.ID)
			for n := range first.Count {
				f.wildHuntKill(f.foe(first.Grounds[n%len(first.Grounds)]))
			}
			e.HP, e.Respawn = 0, 8.2
			check(h.Patrols[3] + "_ground")
			other := f.foe(h.Patrols[3])
			other.HP, other.Respawn = 0, 17
			if row := check(ground.ID); !strings.Contains(row.Objective, "9s") {
				t.Fatal("missing countdown", row)
			}
			e.Respawn = 3
			if row := check(ground.ID); !strings.Contains(row.Objective, "3s") {
				t.Fatal("countdown did not update", row)
			}
			f.warp(host.point)
			if row := f.huntNotice(r); strings.Contains(row.Objective, "Returns") {
				t.Fatal("remote timer", row)
			}
			f.warp(f.place("camp").point)
			check("roads")
		})
	}
}

func TestWildHuntingGroundValidation(t *testing.T) {
	f := fresh(t)
	r := f.wild.Regions[0]
	target := &r.Hunt.Targets[0]
	original := target.Grounds
	for _, bad := range [][]string{nil, {original[0], original[0]}, {original[0], r.Hunt.Patrols[1]}, {original[0], "missing"}} {
		target.Grounds = bad
		if err := f.checkWild(); err == nil || !strings.Contains(err.Error(), "ground") {
			t.Fatal("accepted invalid hunt grounds", bad, err)
		}
	}
	target.Grounds = original
	e := f.foe(r.Hunt.Patrols[0])
	e.Level++
	if err := f.checkWild(); err == nil || !strings.Contains(err.Error(), "invalid patrol") {
		t.Fatal("accepted mismatched patrol", err)
	}
	e.Level--
	for _, step := range r.Steps {
		if step.Guardian == "" {
			continue
		}
		f.foe(step.Guardian).Level++
		if err := f.checkWild(); err == nil || !strings.Contains(err.Error(), "invalid wilderness stage") {
			t.Fatal("accepted mismatched guardian", err)
		}
		return
	}
	t.Fatal("missing guardian")
}
