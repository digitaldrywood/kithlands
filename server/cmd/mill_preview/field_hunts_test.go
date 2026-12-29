package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestHuntCueFixtures(t *testing.T) {
	dir := os.Getenv("KITHLANDS_HUNT_CUES")
	if dir == "" {
		t.Skip("requires a disposable hunt directory")
	}
	for _, id := range []string{"rare_fenn", "brine_pack2", "clinker_pack2", "rime_pack2"} {
		for i := range 2 {
			f := marchingTrio(t)
			f.awardXP(f.rules.Levels[5])
			f.rest(&f.Progress)
			if id == "rare_fenn" {
				f = contractParty(t, "fenn")
				f.Visiting = "fenn"
			}
			f.callQuarry(id)
			phase := f.economy.Hunts.bySite[id].Phases[i]
			e := f.foe(id)
			f.warp(e.add(point{-.3, 1.3}))
			f.Members[1] = e.add(point{-1.15, .8})
			f.Members[2] = e.add(point{1.4, 1.3})
			f.Target = id
			e.HP = int(float64(e.MaxHP) * phase.Threshold / 100)
			e.Hits, e.Timer, e.Chasing, e.Threat[tank] = 1, 0, true, 400
			for j := range f.Foes {
				other := &f.Foes[j]
				if other != e && other.dist(e.point) < 10 {
					other.HP, other.Respawn = 0, 60
				}
			}
			if err := f.save(filepath.Join(dir, id+"-"+strconv.Itoa(i+1)+".json")); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestHuntFromBoss(t *testing.T) {
	f := marchingTrio(t)
	f.AutoLoot = true
	f.Trades["Alchemy"] = 5
	f.warp(f.place("distillery").point)
	f.give("sage", 2)
	f.commerce("make:call_mine")
	if f.Hunting["mine"] > 0 || f.count("sage") != 2 {
		t.Fatal("free call")
	}
	for _, id := range []string{"vault_belfry", "vault_hound"} {
		e := f.foe(id)
		f.warp(e.point)
		f.hit(e, tank, e.HP, "link")
		f.hit(e, tank, e.MaxHP, "link")
		f.takeLoot(e.LootID + ":all")
	}
	if f.count("bell_ash") != 2 {
		t.Fatal("guardian trophy award")
	}
	f.warp(f.place("distillery").point)
	v := f.frame(false)
	if v.Recipes[0].ID != "call_mine" || !v.Recipes[0].CanMake {
		t.Fatal("call not surfaced at distillery")
	}
	f.commerce("make:call_mine")
	f.commerce("make:call_mine")
	if f.Hunting["mine"] == 0 || f.count("bell_ash") != 1 || f.count("sage") != 1 || f.frame(false).Recipes[0].CanMake {
		t.Fatal("duplicate call")
	}
	e := f.foe("mine")
	f.hit(e, tank, 16, "link")
	path := filepath.Join(t.TempDir(), "hunt.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	rare := g.foe("mine")
	if g.Hunting["mine"] == 0 || rare.HP != e.HP || rare.MaxHP != 470 || rare.Livery != e.Livery || rare.Name != e.Name {
		t.Fatal("quarry lost", rare)
	}
	g.warp(rare.point)
	g.hit(rare, tank, rare.MaxHP, "link")
	lootID := rare.LootID
	g.warp(g.place("distillery").point)
	g.commerce("make:call_mine")
	pending := g.frame(false).Recipes[0]
	if pending.ID != "call_mine" || pending.CanMake || !strings.Contains(pending.Description, "Collect") || g.Hunting["mine"] != 0 || g.count("bell_ash") != 1 || g.count("sage") != 1 || !g.canPinQuarry("hunt_mine") {
		t.Fatal("repeat call before pickup", pending, g.Progress.Message)
	}
	if dir := os.Getenv("KITHLANDS_TROPHY_FIXTURES"); dir != "" {
		if err := g.save(filepath.Join(dir, "trophy.json")); err != nil {
			t.Fatal(err)
		}
	}
	g.warp(rare.point)
	g.takeLoot(lootID + ":all")
	if g.count("suncoin") != 1 || g.Hunting["mine"] > 0 || rare.Livery != "" || rare.Name != "Hoist Rigger" {
		t.Fatal("trophy or ordinary spawn not restored")
	}
	g.warp(g.place("distillery").point)
	g.commerce("make:call_mine")
	if g.Hunting["mine"] == 0 || rare.HP != 470 {
		t.Fatal("could not repeat hunt", g.Progress.Message)
	}
}

func TestNamedHuntWatchCredit(t *testing.T) {
	catalogue := fresh(t)
	checked := 0
	for _, region := range catalogue.wild.Regions {
		for _, patrol := range region.Hunt.Patrols {
			if catalogue.economy.Hunts.bySite[patrol] == nil {
				continue
			}
			checked++
			t.Run(patrol, func(t *testing.T) {
				f := marchingTrio(t)
				host := f.place(region.Hunt.Host)
				f.warp(host.point)
				f.wildSite(host)
				f.reply("reply:accept:" + host.ID)
				f.Trades["Alchemy"] = 5
				f.warp(f.place("distillery").point)
				f.give("bell_ash", 1)
				f.give("sage", 1)
				f.commerce("make:call_" + patrol)
				if f.Hunting[patrol] == 0 || f.huntStatus(region.Hunt) != "active" {
					t.Fatal("missing call or patrol assignment")
				}
				e := f.foe(patrol)
				f.warp(e.point)
				f.hit(e, tank, e.HP, "link")
				f.takeLoot(e.LootID + ":all")
				if f.Marks["sweep:"+patrol] != 1 || f.Marks["hunt:"+host.ID] != 1 || f.done(host.ID) {
					t.Fatal("a named kill and trophy pickup must satisfy exactly one patrol slot")
				}
			})
		}
	}
	if checked == 0 {
		t.Fatal("no shared patrols")
	}
}

func TestHuntCatalogue(t *testing.T) {
	f := marchingTrio(t)
	f.AutoLoot = true
	f.Trades["Alchemy"] = 5
	for _, h := range f.economy.Hunts.Targets {
		f.warp(f.place("distillery").point)
		f.give("bell_ash", 1)
		f.give("sage", 1)
		ground := f.place(h.Ground).Name
		if ground == "" || !strings.Contains(f.quarryHint(h.ID), ground) || !strings.Contains(f.material(h.Trophy.ID).Description, ground) {
			t.Fatalf("%s recipe and trophy must name %q", h.ID, ground)
		}
		originalHealth := f.foe(h.ID).MaxHP
		f.commerce("make:call_" + h.ID)
		if !strings.Contains(f.Progress.Message, ground) {
			t.Fatalf("%s call should name %q, got %q", h.ID, ground, f.Progress.Message)
		}
		e := f.foe(h.ID)
		if e == nil || f.Hunting[h.ID] == 0 || e.Name != h.Name || e.MaxHP != h.Health || e.Livery != h.Livery {
			t.Fatal("quarry missing", h.ID)
		}
		f.warp(e.point)
		gold := f.Gold
		f.hit(e, tank, e.HP, "link")
		if e.MaxHP != originalHealth {
			t.Fatal(h.ID, "patrol health changed after the hunt", originalHealth, e.MaxHP)
		}
		pile := f.trophyPile(&h)
		if pile == nil || pile.Gold != h.Gold || f.Gold != gold {
			t.Fatal(h.ID, "expected the hunt purse on the corpse")
		}
		f.takeLoot(e.LootID + ":all")
		if f.Gold != gold+h.Gold {
			t.Fatal(h.ID, "wrong hunt payout", f.Gold-gold)
		}
		if f.count(h.Trophy.ID) != 1 {
			t.Fatal(h.ID, "no trophy")
		}
	}
	for _, r := range f.economy.Hunts.Relics {
		recipe := r.Recipe
		f.Trades[recipe.Profession] = 25
		f.warp(f.place(map[string]string{"craft": "bench", "forge": "smith"}[recipe.Station]).point)
		for m, n := range recipe.Needs {
			f.setCount(m, n)
		}
		f.commerce("make:" + recipe.ID)
		g := f.Equipment[len(f.Equipment)-1]
		if g.Relic != recipe.ID || !g.Locked || !strings.Contains(g.Description, r.perk()) || g.Slot != "charm" || g.TemplateID != recipe.Output {
			t.Fatalf("bad relic %s %#v", recipe.ID, g)
		}
		f.commerce("lock:" + g.ID + ":0")
		if !f.Equipment[len(f.Equipment)-1].protected() || slices.Contains(f.surplus(), g.ID) {
			t.Fatal("relic included in bulk sale")
		}
		f.commerce("equip:" + g.ID)
		actor := f.roleOrder(g.Role)
		foe := f.foe("vault_belfry")
		foe.HP = foe.MaxHP / 2
		foe.Remaining = 0
		if f.huntImpact(foe, actor) != 0 {
			t.Fatal("unconditional bonus", r)
		}
		switch r.Effect {
		case "cast":
			foe.Remaining = 1
		case "opening":
			foe.HP = foe.MaxHP
		case "finish":
			foe.HP = foe.MaxHP / 4
		}
		if f.huntImpact(foe, actor) != r.Power {
			t.Fatal("missing bonus", recipe.ID, g.Role, f.Progress.Message)
		}
		f.commerce("equip:" + g.ID)
		if f.huntImpact(foe, actor) != 0 {
			t.Fatal("unworn bonus")
		}
	}
	path := filepath.Join(t.TempDir(), "charms.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil || g.Marks["relics"] != 6 {
		t.Fatal("reload", err)
	}
	g.Hunting = map[string]int{"unknown": 4}
	if err := g.checkExpedition(&g.expedition); err == nil {
		t.Fatal("unknown quarry accepted")
	}
}

func TestReedBendOpening(t *testing.T) {
	for _, evade := range []bool{false, true} {
		f := fresh(t)
		f.Progress.XP = f.rules.Levels[1]
		f.rest(&f.Progress)
		e := f.foe("reedling")
		f.warp(e.add(point{Z: -3.9}))
		hp := f.Progress.HP[tank]
		v := pulse(f, fieldCommand{Action: "engage:" + e.ID})
		exit := v.Party[tank].DodgeExit
		mark := point{e.AOEX, e.AOEZ}
		if e.Cast != "Reed splash" || !liveBlast(e) || exit == nil || mark.dist(f.anchor()) >= e.Radius {
			t.Fatal("missing warning", e.Cast, f.anchor(), mark, exit)
		}
		if evade {
			pulse(f, fieldCommand{Go: true, point: *exit})
		}
		for range 30 {
			if e.Cast == "" {
				break
			}
			pulse(f, fieldCommand{})
		}
		remaining := f.Progress.HP[tank]
		t.Logf("dodge=%t HP=%d/%d stun=%.1f", evade, remaining, hp, e.Stun)
		if liveBlast(e) || remaining < hp*2/3 || (remaining == hp) != evade || (e.Stun > 0) != evade {
			t.Fatal("expected a survivable hit or a clean dodge and stun")
		}
	}
}

func TestCoalTrackCinders(t *testing.T) {
	checkBracedBurst(t, fieldShared, "clinker_pack2", 6)
}

func TestQuarryApproach(t *testing.T) {
	for _, test := range []struct {
		id, cast string
		side     float64
	}{
		{"slate", "Slate sling", -1},
		{"mine", "Drop ore cart", 1},
	} {
		for _, evade := range []bool{false, true} {
			f := fresh(t)
			f.Progress.XP = f.rules.Levels[3]
			f.rest(&f.Progress)
			e := f.foe(test.id)
			start := e.add(point{X: test.side * 4.95})
			f.warp(start)
			hp := f.Progress.HP[tank]
			v := pulse(f, fieldCommand{Action: "engage:" + test.id})
			exit := v.Party[tank].DodgeExit
			mark := point{e.AOEX, e.AOEZ}
			if e.Cast != test.cast || !liveBlast(e) || exit == nil || mark.dist(e.point) >= start.dist(e.point) || mark.dist(start) >= e.Radius {
				t.Fatal(test.id, "missing approach warning", start, mark, e.Cast, exit)
			}
			if evade {
				pulse(f, fieldCommand{Go: true, point: *exit})
			}
			for range 35 {
				if e.Cast != test.cast {
					break
				}
				if (point{e.AOEX, e.AOEZ}) != mark {
					t.Fatal(test.id, "warning moved after cast began")
				}
				pulse(f, fieldCommand{})
			}
			hit := f.Progress.HP[tank] < hp
			t.Logf("%s dodge=%t hp=%d/%d next=%s", test.id, evade, f.Progress.HP[tank], hp, e.Cast)
			if hit == evade || evade && liveBlast(e) || !evade && test.id == "mine" && (e.Cast != "Rockslide" || (point{e.AOEX, e.AOEZ}) != mark) {
				t.Fatal(test.id, "unexpected result while closing", evade, e.Cast, f.anchor(), mark)
			}
		}
	}
}

func TestQuarryBrace(t *testing.T) {
	f := fresh(t)
	f.awardXP(f.rules.Levels[3])
	f.rest(&f.Progress)
	index, e := f.liveFoe("mine")
	f.warp(e.add(point{X: 1.5}))
	f.Target = e.ID
	f.advanceFoe(index, combatStep)
	normal := f.strikeAmount(e, tank, 40, "attack", false)
	f.advanceFoe(index, e.Remaining+.01)
	e.HP = e.MaxHP/4 + 1
	if f.strikeAmount(e, tank, 40, "attack", false) != normal || strings.Contains(f.frame(false).Enemies[index].CastWarning, "Braced") {
		t.Fatal("braced above the last quarter")
	}
	e.HP--
	f = reloadOrders(t, f)
	e = &f.Foes[index]
	if e.Cast != "Rockslide" || !strings.Contains(f.frame(false).Enemies[index].CastWarning, "80%") {
		t.Fatal("missing brace after reload", e.Cast)
	}
	braced := f.strikeAmount(e, tank, 40, "attack", false)
	balance := f.talentBalance(tank)
	late := f.strikeWithBalance(e, tank, 40, "attack", &balance, e.Remaining+combatStep)
	if braced != (normal+2)/5 || late != normal {
		t.Fatal("unexpected brace forecast", normal, braced, late)
	}
	before := e.HP
	f.resolveHit(e, tank, 40, "link", "", false)
	if before-e.HP != braced || f.stopCast(e) != "Rockslide" {
		t.Fatal("brace failed to reduce damage during the slide", before, e.HP)
	}
	if f.strikeAmount(e, tank, 40, "attack", false) != normal {
		t.Fatal("interrupt left the brace active")
	}
}

func TestQuarryHoistSave(t *testing.T) {
	f := fresh(t)
	shaft := point{X: 40.8, Z: -39.8}
	f.Members[tank] = shaft
	f.Drops = []lootPile{{ID: "drop-7", point: shaft, Gold: 4}}
	g := reloadOrders(t, f)
	at := g.Members[tank]
	if at.dist(shaft) < 1.1 || at.dist(shaft) > 2.5 {
		t.Fatal("expected the hero beside the hoist", at)
	}
	if len(g.Drops) != 1 || g.Drops[0].point != at || g.Drops[0].Gold != 4 || g.Drops[0].ID != "drop-7" {
		t.Fatal("stranded loot at the hoist", g.Drops)
	}
}

func TestQuarryHoist(t *testing.T) {
	for _, action := range []string{"interrupt", "guard", "dodge", "ignore", "stay", "mended", "hunt", "slate"} {
		t.Run(action, func(t *testing.T) {
			f := fresh(t)
			f.awardXP(f.rules.Levels[3])
			f.rest(&f.Progress)
			id := "mine"
			if action == "slate" {
				id = "slate"
			}
			i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == id })
			e := &f.Foes[i]
			f.warp(e.add(point{X: 1.5}))
			f.Target = id
			if action == "hunt" {
				f.Hunting = map[string]int{id: 1}
			}
			f.advanceFoe(i, .05)
			if action == "hunt" || action == "slate" {
				if e.Cast == "Drop ore cart" {
					t.Fatal("unexpected trap")
				}
				return
			}
			enemy := f.frame(false).Enemies
			if !liveBlast(e) || e.Cast != "Drop ore cart" || !slices.ContainsFunc(enemy, func(a fieldEnemy) bool {
				return a.ID == id && a.WindupCue == "hoist" && a.Exposed == f.Company[tank].Name && strings.Contains(a.CastWarning, "rockslide")
			}) {
				t.Fatalf("missing telegraph %+v", e)
			}
			hp := f.Progress.HP[tank]
			switch action {
			case "interrupt":
				pulse(f, fieldCommand{Action: "interrupt"})
				if e.Stun <= 0 || liveBlast(e) {
					t.Fatalf("failed to interrupt %s", f.Progress.Message)
				}
				f.advanceFoe(i, 3)
			case "guard":
				pulse(f, fieldCommand{Action: "guard"})
				if f.Shield <= 0 {
					t.Fatal("guard unavailable")
				}
			case "dodge":
				f.Members[tank].X = e.AOEX + e.Radius + 1
			}
			firstPower := f.announcedPower(e)
			missed := action == "ignore" || action == "stay" || action == "mended"
			if !missed && f.frame(false).Enemies[i].Exposed != "" {
				t.Fatal("danger remained after a successful response")
			}
			if liveBlast(e) {
				f.advanceFoe(i, e.Remaining+.01)
			}
			if !missed {
				if liveBlast(e) || action != "guard" && hp != f.Progress.HP[tank] {
					t.Fatal("failed to prevent rockslide")
				}
				return
			}
			if !slices.ContainsFunc(f.frame(false).Enemies, func(a fieldEnemy) bool { return a.ID == id && a.WindupCue == "rockfall" }) {
				t.Fatal("missing rockslide sound")
			}
			if !liveBlast(e) || e.Cast != "Rockslide" || e.Radius <= 2.8 || f.Progress.HP[tank] >= hp {
				t.Fatalf("failed to trigger rockslide %+v", e)
			}
			f = reloadOrders(t, f)
			e = &f.Foes[i]
			if power := f.announcedPower(e); power != firstPower+5 {
				t.Fatal("rockslide power after reload", firstPower, power)
			}
			if action == "mended" {
				f.Progress.HP[tank] = hp
			}
			hp = f.Progress.HP[tank]
			if action == "stay" || action == "mended" {
				f.graveyards = true
				preview := f.frame(false).Party[tank]
				expected := f.incomingDamage(e, tank, f.announcedPower(e), true, false)
				if preview.ImpactDamage != expected || preview.ImpactLethal != (action == "stay") {
					t.Fatal("rockslide warning", hp, preview.ImpactDamage, expected)
				}
				f.advanceFoe(i, e.Remaining+.01)
				if liveBlast(e) {
					t.Fatal("unresolved rockslide")
				}
				if action == "stay" {
					if f.Afterlife == nil || len(f.Afterlife.Hits) != 1 || f.Afterlife.Hits[0].Cast != "Rockslide" || f.Afterlife.Hits[0].Damage != hp {
						t.Fatal("lethal rockslide", hp, f.Afterlife)
					}
				} else if loss := hp - f.Progress.HP[tank]; loss != preview.ImpactDamage || f.Afterlife != nil {
					t.Fatal("rockslide forecast", hp, preview.ImpactDamage, loss)
				}
				return
			}
			f.Members[tank].X = e.AOEX + e.Radius + 1
			f.advanceFoe(i, e.Remaining+.01)
			if hp != f.Progress.HP[tank] || liveBlast(e) {
				t.Fatal("rockslide followed a moving player or repeated")
			}
		})
	}
}

func TestQuarryCrossings(t *testing.T) {
	f := marchingTrio(t)
	f.Trades["Alchemy"] = 5
	f.awardXP(f.rules.Levels[9])
	f.warp(f.place("distillery").point)
	f.give("bell_ash", 2)
	f.give("sage", 2)
	c := campaign{t: t, f: f, low: 100, walkQuests: true}
	c.turn("make:call_mine")
	c.turn("make:call_rime_pack2")
	c.turn("pin:hunt_rime_pack2")
	check := func(id, action, ground string) {
		t.Helper()
		for _, q := range c.v.Quests {
			if q.ID == id {
				if q.Action != action || q.NextSite != ground || q.Local != (action == "") || q.TrophySite != nil {
					t.Fatalf("wrong route at %v: %+v", f.anchor(), q)
				}
				return
			}
		}
		t.Fatalf("missing %s at %v", id, f.anchor())
	}
	check("hunt_mine", "", "quarry_road")
	for _, crossing := range []string{"roads", "brine_down", "rowan_down", "clinker_down"} {
		check("hunt_rime_pack2", "use:"+crossing, "")
		at := f.anchor()
		c.tick("pin:hunt_rime_pack2")
		if c.v.Pinned != "hunt_rime_pack2" || f.anchor() != at || len(c.v.Path) != 0 {
			t.Fatal("pin moved party", crossing)
		}
		c.visit(crossing)
	}
	check("hunt_rime_pack2", "", "rime_pack2_ground")
	check("hunt_mine", "use:rime_back", "")
	c.visit("rime_back")
	check("hunt_mine", "", "quarry_road")
	check("hunt_rime_pack2", "use:roads", "")
}

func TestQuarryJournal(t *testing.T) {
	for _, target := range fresh(t).economy.Hunts.Targets {
		t.Run(target.ID, func(t *testing.T) {
			f := marchingTrio(t)
			f.awardXP(f.rules.Levels[len(f.rules.Levels)-1])
			f.Trades["Alchemy"] = 5
			f.warp(f.place("distillery").point)
			id := "hunt_" + target.ID
			entry := func(v fieldFrame, want bool) journalEntry {
				t.Helper()
				var row journalEntry
				for _, q := range v.Quests {
					if q.ID != id {
						continue
					}
					if row.ID != "" || q.Level != target.baseLevel || q.Done || q.Offer {
						t.Fatalf("unexpected quarry entry %+v", q)
					}
					row = q
				}
				if (row.ID != "") != want {
					t.Fatalf("expected %s visible=%t", id, want)
				}
				return row
			}
			entry(f.frame(false), false)
			f.give("bell_ash", 1)
			f.give("sage", 1)
			f.commerce("make:call_" + target.ID)
			row := entry(f.frame(false), true)
			if row.TrophySite != nil || f.foe(target.ID).Level != target.baseLevel {
				t.Fatal("wrong quarry at summon", row)
			}
			at := f.anchor()
			checkPin := func(v fieldFrame) {
				t.Helper()
				entry(v, true)
				if v.Pinned != id || f.anchor() != at || len(v.Path) > 0 || f.pending != "" {
					t.Fatal("missing pin or automatic travel", v.Pinned, f.anchor(), v.Path, f.pending)
				}
			}
			checkPin(pulse(f, fieldCommand{Action: "pin:" + id}))
			path := filepath.Join(t.TempDir(), "quarry.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			var err error
			f, err = testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			reloaded := f.frame(false)
			checkPin(reloaded)
			for _, recipe := range reloaded.Recipes {
				if recipe.Quarry == target.ID && (!recipe.Hunting || strings.Contains(recipe.Description, "Learn Alchemy")) {
					t.Fatal("tracking a paid call must not require learning Alchemy", recipe.Description)
				}
			}
			e := f.foe(target.ID)
			f.warp(e.point)
			f.hit(e, tank, e.HP, "link")
			if len(f.Drops) == 0 || f.count(target.Trophy.ID) != 0 || f.Hunting[target.ID] != 0 {
				t.Fatal("expected unclaimed trophy")
			}
			pile := f.Drops[len(f.Drops)-1]
			v := f.frame(false)
			row = entry(v, true)
			for _, recipe := range v.Recipes {
				if recipe.Quarry == target.ID && !strings.HasPrefix(recipe.Description, "Collect ") {
					t.Fatal("trophy pickup must not require Alchemy", recipe.Description)
				}
			}
			if v.Pinned != id || row.TrophySite == nil || row.TrophySite.point != pile.point || row.NextSite != pile.ID || !strings.Contains(strings.ToLower(row.Objective), "loot") {
				t.Fatal("lost trophy location", row, v.Pinned)
			}
			f.takeLoot(pile.ID + ":" + target.Trophy.ID)
			v = f.frame(false)
			entry(v, false)
			if v.Pinned == id || f.Pinned == id || f.count(target.Trophy.ID) != 1 {
				t.Fatal("quest did not clear on trophy pickup", v.Pinned, f.Pinned)
			}
		})
	}
}

func TestHuntContractChampion(t *testing.T) {
	f := contractParty(t, "alden")
	f.AutoLoot = true
	f.contractAction("alden")
	for i, stage := range f.contract("alden").Stages {
		if stage.Elite == "" {
			continue
		}
		f.Contract.Index = i
		f.spawnWave()
		for _, foe := range f.contractEnemies() {
			if foe != nil && foe.HP > 0 {
				f.warp(foe.point)
				f.hit(foe, tank, foe.HP, "link")
				if foe.LootID != "" {
					f.takeLoot(foe.LootID + ":all")
				}
			}
		}
		if f.count("bell_ash") != 1 {
			t.Fatal("missing champion reward")
		}
		return
	}
	t.Fatal("no champion")
}

func TestHuntFixedLevelAndTiming(t *testing.T) {
	f := marchingTrio(t)
	f.AutoLoot = true
	// Train the active heroes as well as the company so the crafted
	// charm is wearable at the level used for the quarry check.
	f.awardXP(f.rules.Levels[len(f.rules.Levels)-1])
	f.Trades["Alchemy"] = 5
	f.warp(f.place("distillery").point)
	f.give("sage", 1)
	f.give("bell_ash", 1)
	f.commerce("make:call_mine")
	e := f.foe("mine")
	if e.Level != 4 || e.HP != 470 {
		t.Fatal("quarry scaled to veteran", e)
	}
	f.warp(e.point)
	f.hit(e, tank, e.HP, "link")
	f.takeLoot(e.LootID + ":all")
	if e.Level != 4 || e.MaxHP != 122 {
		t.Fatal("original patrol not restored")
	}
	f.Trades["Enchanting"] = 10
	f.warp(f.place("bench").point)
	f.give("ironink", 1)
	f.commerce("make:mint_bell")
	g := f.Equipment[len(f.Equipment)-1]
	f.commerce("equip:" + g.ID)
	if g.Relic != "mint_bell" || !f.Equipment[len(f.Equipment)-1].Equipped {
		t.Fatal("expected equipped charm:", f.Progress.Message)
	}
	boss := f.foe("vault_belfry")
	ordinary := boss.HP
	f.hit(boss, tank, 10, "slash")
	base := ordinary - boss.HP
	boss.Remaining = 1.5
	f.events = nil
	hp := boss.HP
	f.hit(boss, tank, 10, "slash")
	if hp-boss.HP != base+6 || len(f.events) < 2 || f.events[0].Label != "The Counterweight" {
		t.Fatal("missing timely hit bonus", base, f.events)
	}
	hp = boss.HP
	f.hit(boss, tank, 10, "link")
	if hp-boss.HP != 10 {
		t.Fatal("bonus repeated on relayed hit")
	}
}

func TestLegacyScaledHunts(t *testing.T) {
	f := marchingTrio(t)
	book := &f.economy.Hunts
	for id, target := range book.bySite {
		f.callQuarry(id)
		e := f.foe(id)
		e.Level = target.baseLevel + book.MaxExtraLevels
		f.Hunting[id] = e.Level
		e.MaxHP += book.MaxExtraLevels * book.HealthPerLevel
		e.HP = e.MaxHP / 2
	}
	f.foe("mine").HP = 1
	gold, xp := f.Gold, f.Progress.XP
	path := filepath.Join(t.TempDir(), "scaled.json")
	for range 2 {
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		next, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		for id, target := range book.bySite {
			e := next.foe(id)
			want := target.Health / 2
			if id == "mine" {
				want = 1
			}
			if e == nil || e.Level != target.baseLevel || e.MaxHP != target.Health || e.HP != want || next.Hunting[id] != target.baseLevel {
				t.Fatalf("%s expected level %d at %d/%d HP, got %+v", id, target.baseLevel, want, target.Health, e)
			}
		}
		if next.Gold != gold || next.Progress.XP != xp {
			t.Fatal("migrating a paid hunt changed progression")
		}
		f = next
	}
	target := book.bySite["mine"]
	delete(f.Hunting, target.ID)
	f.AutoLoot = false
	f.drop(lootPile{Name: target.Name, HuntLevel: 12, Items: []fieldItem{target.Trophy}})
	if row := f.huntEntry(target, "", target.Ground); row.Level != target.baseLevel || row.TrophySite == nil {
		t.Fatal("legacy trophy changed the quest level or disappeared", row)
	}
}

func TestOldHuntLevel(t *testing.T) {
	f := marchingTrio(t)
	f.callQuarry("mine")
	path := filepath.Join(t.TempDir(), "hunt.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err = json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	raw["hunting"] = json.RawMessage(`{"mine":true}`)
	data, err = json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	g := testGame(t)
	for range 2 {
		state, err := g.newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		if state.Hunting["mine"] != 4 || state.foe("mine").MaxHP != 470 {
			t.Fatal("early hunt rescaled")
		}
		if err = state.save(path); err != nil {
			t.Fatal(err)
		}
	}
}
