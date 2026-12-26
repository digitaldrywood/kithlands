package main

import (
	"cmp"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// TestPartyFixture publishes a disposable company for browser QA. Use an
// absolute destination and go test -count=1 to bypass the Go test cache.
// No player saves are opened or replaced.
func TestPartyFixture(t *testing.T) {
	path := os.Getenv("KITHLANDS_PARTY_FIXTURE")
	if path == "" {
		t.Skip("set KITHLANDS_PARTY_FIXTURE to a fresh save path")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	work, err := os.MkdirTemp(dir, ".party-fixture-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(work); err != nil {
			t.Error(err)
		}
	})
	candidate := filepath.Join(work, "party.json")
	if id := os.Getenv("KITHLANDS_TRAINER_FIXTURE"); id != "" {
		f := fresh(t)
		pulse(f, fieldCommand{Action: "story:" + id})
		f.warp(f.almanac.Places[id].center)
		f.skyAction(f.almanac.Watches[1].Name)
		guide := f.skyReport().Instructor
		if guide == nil || guide.Name != f.almanac.rounds.Towns[id].Guide {
			t.Fatalf("missing trainer for %s", id)
		}
		approach := f.almanac.Places[id].center.add(point{X: -4.35, Z: 2.48})
		f.warp(approach)
		if err := f.save(candidate); err != nil {
			t.Fatal(err)
		}
		if err := os.Link(candidate, path); err != nil {
			t.Fatal(err)
		}
		return
	}
	if kind := os.Getenv("KITHLANDS_FALL_FIXTURE"); kind != "" {
		writeFallFixture(t, candidate, kind)
		if err := os.Link(candidate, path); err != nil {
			t.Fatal(err)
		}
		return
	}
	if os.Getenv("KITHLANDS_RECRUIT_FIXTURE") == "brin" {
		f := fresh(t)
		d := f.story("brin")
		pendingHomecoming(t, f, d)
		use(t, f, d.stepID(homecoming))
		v := pulse(f, fieldCommand{Action: "reply:homecoming:brin"})
		if v.NewRecruit != "brin" || !v.CanSwap || len(v.Party) != 1 || v.Party[0].HeroID != "alden" {
			t.Fatal("missing reserve introduction", v.Message)
		}
		if err := f.save(candidate); err != nil {
			t.Fatal(err)
		}
		if err := os.Link(candidate, path); err != nil {
			t.Fatal(err)
		}
		return
	}
	kind := os.Getenv("KITHLANDS_PACK_FIXTURE")
	var crew *fieldSession
	switch kind {
	case "supplies":
		crew = bagSupplyFixture(t)
	case "ledger":
		crew = mixedDiverCrew(t)
	case "joint":
		crew, _ = jointCraftFixture(t)
		crew.Lineup[0] = "alden"
		crew.Unlocked["mira"] = true
	}
	if crew != nil {
		if err := crew.save(candidate); err != nil {
			t.Fatal(err)
		}
		if kind == "joint" {
			game := testGame(t)
			game.chooseFounder = true
			g, err := game.newField(fieldShared, candidate)
			if err != nil {
				t.Fatal(err)
			}
			v := pulse(g, fieldCommand{Init: true})
			if v.Creating || v.Combat || v.Station != "cook" || v.Gold != 500 || g.count("honey") != 3 || !g.memoryStarted(memoryID("mira", 0)) {
				t.Fatal("unexpected joint craft fixture", v.Station, v.Gold, v.Message)
			}
		}
		if err := os.Link(candidate, path); err != nil {
			t.Fatal(err)
		}
		return
	}
	f := marchingTrio(t)
	expected := []string{"alden", "rook", "mira"}
	if os.Getenv("KITHLANDS_TRAINED_GUARD") == "1" {
		f.unlock("brin")
		f.swap("brin")
		expected[tank] = "brin"
		track := f.Masteries["brin"]
		track.Lessons[f.rules.Mastery.Trees.Classes["ward"].Slot] = 2
		f.Masteries["brin"] = track
	}
	if id := os.Getenv("KITHLANDS_VISIT_FIXTURE"); id != "" {
		if !f.unlocked(id) || f.story(id).ID == "" {
			t.Fatal("expected a recruited hero", id)
		}
		f.Chapters = map[string]int{id: len(f.story(id).Steps)}
		if os.Getenv("KITHLANDS_PACK_FIXTURE") == "keepsake" {
			f.questItem("done:"+detourID(id), 1)
			f.Refill[hollowChest(id)] = 1
		}
	}
	level := 6
	if os.Getenv("KITHLANDS_PACK_FIXTURE") == "level-five" {
		level = 5
	}
	f.awardXP(f.rules.Levels[level-1])
	f.rest(&f.Progress)
	f.warp(f.rules.Spawn)
	if os.Getenv("KITHLANDS_ROUND_FIXTURE") == "1" {
		lateSmithLesson(t, f)
		if err := f.save(candidate); err != nil {
			t.Fatal(err)
		}
		if err := os.Link(candidate, path); err != nil {
			t.Fatal(err)
		}
		return
	}
	// Browser QA exercises the transition from Manual. The playable
	// rehearsal starts ready for a handoff without any setup.
	practice := os.Getenv("KITHLANDS_PRACTICE_AUTO") == "1"
	if practice {
		f.command(fieldOrder{Mode: "party_profiles", Hero: f.Lineup[f.Leader], Switch: "auto"})
	}
	switch os.Getenv("KITHLANDS_PACK_FIXTURE") {
	case "watch-lead":
		f.warp(f.place("hermit").point)
		if !f.questAction("quest:accept:cache") {
			t.Fatal("missing watch offer")
		}
		f.warp(f.place("cache").point)
		if !f.useFacility(f.place("cache"), "") {
			t.Fatal("missing first seal")
		}
		f.warp(f.rules.Spawn)
		f.journalAction("pin:cache")
	case "turn-ins":
		readyCraftOrders(f)
	case "guide-supply":
		id := os.Getenv("KITHLANDS_VISIT_FIXTURE")
		d := f.story(id)
		pulse(f, fieldCommand{Action: "story:visit:" + id})
		run, _ := guideSupplyStage(t, d)
		f.Fellows = map[string]*fellowshipRun{id: run}
		if !f.trackProject(id + ":" + d.Project.Tasks[0].At) {
			t.Fatal("failed to track town project")
		}
	case "tight":
		f.unlock("brin")
		f.commerce("bag:filter:brin:armor")
		for i, slot := range []string{"hands", "body", "waist", "feet", "head", "feet"} {
			f.rollGear(f.classPiece(f.hero("alden"), slot).ID, 1)
			if i < 3 {
				f.Equipment[i].PackID = "brin"
			} else if i == 3 {
				f.Equipment[i].PackID = "alden"
			}
		}
		f.Equipment[4].Value, f.Equipment[5].Value = 20, 10
	case "1":
		// Two identical slots for the tank. Auto-pack should move just one.
		for range 2 {
			f.rollGear(f.classPiece(f.hero(f.Lineup[tank]), "head").ID, 1)
		}
	}
	if err := f.save(candidate); err != nil {
		t.Fatal(err)
	}
	game := testGame(t)
	game.chooseFounder = true
	g, err := game.newField(fieldShared, candidate)
	if err != nil {
		t.Fatal(err)
	}
	v := pulse(g, fieldCommand{Init: true})
	validLocation := v.CanSwap
	if os.Getenv("KITHLANDS_PACK_FIXTURE") == "guide-supply" {
		validLocation = v.Guidance == "@work" && v.Visiting == os.Getenv("KITHLANDS_VISIT_FIXTURE")
	}
	if v.Creating || v.Combat || !validLocation || v.Level != level || v.Leader != tank || len(v.Party) != 3 {
		t.Fatal("unexpected QA location", v.Level, v.Leader, v.Message)
	}
	for i, id := range expected {
		m := v.Party[i]
		valid := m.Tactic.Switch == "preset" && m.Tactic.Mode == 0
		if practice {
			valid = m.Tactic.Switch == "auto" && m.Tactic.Active == "normal"
		}
		if m.HeroID != id || g.roleOrder(m.Role) != i || !valid || m.HP != m.MaxHP || m.Mana != 100 {
			t.Fatal("unexpected QA party member", m)
		}
	}
	// Publish the validated file atomically. Link fails if anything already
	// occupies the destination, including a symlink or a concurrent writer.
	if err := os.Link(candidate, path); err != nil {
		t.Fatal(err)
	}
	t.Log("Wrote level-six party fixture", path)
}

func prepareFall(t *testing.T, f *fieldSession, kind string) string {
	t.Helper()
	var id string
	switch kind {
	case "reef_mantis", "kiln_newt":
		hero := "fenn"
		if kind == "kiln_newt" {
			hero = "rook"
		}
		d := f.story(hero)
		id = d.stepID(d.Habitat.Encounters[0].Step)
	case "boss":
		id = "vault_belfry"
	case "lockjaw":
		f.questItem(deltaStart, 1)
		f.questItem(deltaFlow, 1)
		id = f.wild.Delta.Tale.Guardian
	case "tollkeeper":
		f.questItem(readings, len(f.wild.Crossing.Shrines))
		for _, bell := range f.song() {
			f.visitCrossing(bell.Note)
		}
		id = f.wild.Crossing.Guardian
	case "archivist":
		id = "cf_boss"
		f.Rescue = rescueState{Index: slices.IndexFunc(f.rescue.Stages, func(s frontierStep) bool { return s.Patrol == id }), Active: true, Secured: map[string]bool{}}
		for _, ward := range f.frontierStage().Wardens {
			f.Rescue.Secured[ward] = true
		}
		f.deployFrontier()
	default:
		t.Fatal("unknown fall model", kind)
	}
	e := f.foe(id)
	if e == nil {
		t.Fatal("missing live enemy", id)
	}
	e.Pause = 60
	e.HP = 1
	for i := range 16 {
		theta := float64(i) * math.Pi / 8
		start := e.add(point{math.Cos(theta), math.Sin(theta)}.mul(max(9, e.Aggro+2)))
		if !f.mesh.clear(e.point, start) {
			continue
		}
		f.warp(start)
		for j := range f.Foes {
			other := &f.Foes[j]
			if other.ID != id && other.dist(e.point) < 32 && other.HP > 0 {
				other.HP = 0
				other.Respawn = 120
			}
		}
		return id
	}
	t.Fatal("no clear approach", id, e.point, e.Aggro)
	return ""
}

func writeFallFixture(t *testing.T, path, kind string) {
	t.Helper()
	crew := marchingTrio(t)
	crew.awardXP(crew.rules.Levels[5])
	crew.rest(&crew.Progress)
	id := prepareFall(t, crew, kind)
	crew.Seed = 13
	victim := crew.foe(id)
	starter := kind == "reef_mantis" || kind == "kiln_newt"
	if starter {
		for ; crew.Seed <= 1024; crew.Seed++ {
			probe := *crew
			probe.Progress.Wins++
			var pile lootPile
			probe.rollCorpse(victim, &pile)
			if len(pile.Items) > 0 {
				break
			}
		}
		if crew.Seed > 1024 {
			t.Fatal("no item drop for fall fixture", kind)
		}
	}
	if err := crew.save(path); err != nil {
		t.Fatal(err)
	}
	game := testGame(t)
	game.chooseFounder = true
	f, err := game.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	v := pulse(f, fieldCommand{Init: true})
	if v.Creating || v.Level != 6 || len(v.Party) != 3 || v.Leader != tank {
		t.Fatal("invalid fall party", kind, v.Message)
	}
	for range 25 {
		pulse(f, fieldCommand{})
	}
	v = pulse(f, fieldCommand{Action: "loot-auto:on"})
	if e := f.foe(id); v.Combat || len(f.Drops) != 0 || e == nil || e.HP != 1 {
		t.Fatal("premature pull", id, v.Message)
	}
	pulse(f, fieldCommand{Action: "engage:" + id})
	waitFor(t, f, func() bool { return len(f.Drops) > 0 })
	for range 15 {
		v = pulse(f, fieldCommand{})
	}
	i := slices.IndexFunc(v.Enemies, func(e fieldEnemy) bool { return e.ID == id })
	if i < 0 {
		t.Fatal("missing corpse", id)
	}
	enemy := v.Enemies[i]
	if model := cmp.Or(enemy.Model, enemy.Kind); model != kind || enemy.HP != 0 {
		t.Fatal("wrong fall model or state", id, model, enemy.HP)
	}
	if enemy.LootID == "" || len(f.Drops) != 1 || f.Drops[0].ID != enemy.LootID {
		t.Fatal("missing loot", id, v.Message)
	}
	pile := f.Drops[0]
	if starter && (len(pile.Items) == 0 || pile.Gold != 0) || !starter && pile.Gold <= 0 {
		t.Fatal("unexpected fall rewards", kind, pile.Gold, len(pile.Items))
	}
	pulse(f, fieldCommand{Action: "approach-loot:" + pile.ID})
	waitFor(t, f, func() bool { return f.canLootFrom(f.anchor(), pile.point) })
	v = pulse(f, fieldCommand{Action: "loot:" + pile.ID + ":all"})
	if len(f.Drops) != 0 || slices.ContainsFunc(v.Enemies, func(e fieldEnemy) bool { return e.LootID == pile.ID }) {
		t.Fatal("failed to collect", id, v.Message)
	}
}

func TestPartyFallEncounters(t *testing.T) {
	for _, kind := range []string{"reef_mantis", "kiln_newt", "boss", "tollkeeper", "archivist", "lockjaw"} {
		t.Run(kind, func(t *testing.T) {
			writeFallFixture(t, filepath.Join(t.TempDir(), "company.json"), kind)
		})
	}
}
