package main

import (
	"os"
	"path/filepath"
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
	f.awardXP(f.rules.Levels[5])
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
	if v.Creating || v.Combat || !validLocation || v.Level != 6 || v.Leader != tank || len(v.Party) != 3 {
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
