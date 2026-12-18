package main

import (
	"path/filepath"
	"testing"
)

func TestReserveJoinClass(t *testing.T) {
	for _, size := range []int{1, 2} {
		f := fresh(t)
		f.unlock("brin")
		if size == 2 {
			f.addCompanion("mira")
			f.Leader = 1
		}
		var card fieldHero
		for _, h := range f.frame(false).Roster {
			if h.ID == "brin" {
				card = h
			}
		}
		if card.JoinPreview == nil || card.OpenClass == "" || card.JoinPreview.Slots[striker] != "brin" {
			t.Fatal("missing reserve option", card.JoinPreview)
		}
		initial := f.Lineup
		command := fieldCommand{Action: "join-class:brin:" + card.OpenClass}
		f.warp(f.place("roads").point)
		pulse(f, command)
		f.warp(f.rules.Spawn)
		pulse(f, fieldCommand{Action: "join-class:brin:invalid"})
		if f.Lineup != initial || f.hero("brin").ClassID != card.ClassID {
			t.Fatal("invalid request changed party")
		}
		pulse(f, command)
		pulse(f, command)
		f = reloadOrders(t, f)
		if f.Lineup != card.JoinPreview.Slots || f.Lineup[f.Leader] != card.JoinPreview.Leader || f.hero("brin").ClassID != card.OpenClass || !f.allAutomatic() {
			t.Fatal("class and party differ from preview", f.Lineup, f.Leader, f.Profiles)
		}
	}
	f := fresh(t)
	f.unlock("brin")
	path := f.vacancyClass(f.hero("brin")).ID
	f.addCompanion("rook")
	pulse(f, fieldCommand{Action: "join-class:brin:" + path})
	if f.Lineup[striker] != "rook" || f.hero("brin").ClassID == path {
		t.Fatal("stale suggestion changed a filled slot")
	}
}

func TestFieldClassChoices(t *testing.T) {
	for _, h := range fresh(t).heroes {
		for _, option := range h.Classes {
			t.Run(h.ID+"-"+option.ID, func(t *testing.T) {
				f := fresh(t)
				pulse(f, fieldCommand{Action: "class:" + h.ID + ":" + option.ID})
				selected := f.hero(h.ID)
				if selected.ClassID != option.ID || selected.Role != option.Role || selected.Passive != h.Passive || selected.Signature != option.Signature {
					t.Fatal("wrong specialization", selected)
				}
				if !f.beginSolo(h.ID) {
					t.Fatal("could not start")
				}
				v := f.frame(false)
				if v.Level != 1 || v.Party[0].StarterArmor != option.StarterArmor || option.StarterProp == "" || v.Party[0].StarterProp != option.StarterProp || v.Party[0].ArmorType != option.ArmorType {
					t.Fatal("level or starter appearance differs from class card", v.Level, option, v.Party[0])
				}
				if v.Party[0].Role != option.Role || v.Party[0].ClassName != option.Title || v.Party[0].HeroID != h.ID {
					t.Fatal(v.Party)
				}
				path := filepath.Join(t.TempDir(), "save.json")
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				restored, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				if restored.hero(h.ID).ClassID != option.ID || restored.Company[0].Role != option.Role {
					t.Fatal("lost class")
				}
				restored.endSolo()
				if err = restored.save(path); err != nil {
					t.Fatal(err)
				}
				if _, err = testGame(t).newField(fieldShared, path); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestReserveGearReview(t *testing.T) {
	f := fresh(t)
	f.unlock("brin")
	g := f.rollItem(f.classPiece(f.hero("brin"), "charm").ID, 0)
	g.OwnerID = "brin"
	f.Equipment = append(f.Equipment, g)
	for _, card := range f.frame(false).Roster {
		if card.ID != "brin" {
			continue
		}
		for _, plan := range []classLineup{*card.JoinPreview, card.ClassPreviews[card.OpenClass]} {
			if plan.Stow == nil || len(plan.Stow.Names) != 1 || plan.Stow.Names[0] != g.Name {
				t.Fatal("missing reserve gear warning", plan)
			}
		}
		pulse(f, fieldCommand{Action: "join-class:brin:" + card.OpenClass})
		if bagOwner(f.Equipment[0]) != companyBag || f.Equipment[0].OwnerID != "" {
			t.Fatal("reserve equipment did not reach company bag")
		}
		return
	}
	t.Fatal("reserve hero missing")
}

func TestClassGearReview(t *testing.T) {
	f := fresh(t)
	g := f.rollItem(f.classPiece(f.hero("alden"), "charm").ID, 0)
	g.OwnerID, g.Equipped = "alden", true
	f.Equipment = append(f.Equipment, g)
	for f.freeSpaces(companyBag) > 0 {
		f.Equipment = append(f.Equipment, f.rollItem(g.TemplateID, 0))
	}
	plan := f.frame(false).Roster[0].ClassPreviews["chain"]
	if plan.Stow == nil || plan.Stow.Overflow != 1 || len(plan.Stow.Names) != 1 || plan.Stow.Names[0] != g.Name || f.Equipment[0] != g {
		t.Fatal("missing solo gear warning or modified item", plan.Stow)
	}
	f.changeClass("alden:chain")
	if f.Equipment[0].ID != g.ID || bagOwner(f.Equipment[0]) != companyBag || f.freeSpaces(companyBag) != -1 {
		t.Fatal("actual stow differs from preview")
	}
}

func TestClassPreview(t *testing.T) {
	for _, tc := range []struct {
		name    string
		members []string
		leader  int
		want    classLineup
	}{
		{"open", []string{"rook"}, 1, classLineup{Slots: [3]string{"", "alden", ""}, Leader: "alden"}},
		{"replacement", []string{"rook", "mira", "brin"}, 1, classLineup{Slots: [3]string{"brin", "alden", "mira"}, Leader: "brin"}},
		{"keep_lead", []string{"rook", "mira", "brin"}, 2, classLineup{Slots: [3]string{"brin", "alden", "mira"}, Leader: "mira"}},
		{"new_member", []string{"brin"}, 0, classLineup{Slots: [3]string{"brin", "alden", ""}, Leader: "alden"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fresh(t)
			for _, id := range tc.members {
				f.unlock(id)
			}
			f.Leader = tc.leader
			before := f.Lineup
			var preview classLineup
			for _, row := range f.frame(false).Roster {
				if row.ID == "alden" {
					preview = row.ClassPreviews["chain"]
				} else if !row.Active && len(row.ClassPreviews) > 0 {
					t.Fatal("inactive hero would change the party", row.ID)
				}
			}
			if preview != tc.want || before != f.Lineup || f.Leader != tc.leader {
				t.Fatal(preview, f.Lineup, f.Leader)
			}
			f.changeClass("alden:chain")
			var actual [3]string
			for _, id := range f.Lineup[:f.Progress.Size] {
				actual[f.roleOrder(f.hero(id).Role)] = id
			}
			if actual != preview.Slots || f.Lineup[f.Leader] != preview.Leader {
				t.Fatal("preview differed from actual lineup", actual, f.Leader)
			}
		})
	}
}

func TestFieldClassReassignment(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.unlock("brin")
	f.Leader = 2
	f.changeClass("alden:flame")
	if f.hero("alden").ClassID == "flame" {
		t.Fatal("illegal class")
	}
	f.changeClass("alden:chain")
	if f.Lineup != [3]string{"brin", "alden", "mira"} || f.Leader != 2 || !f.unlocked("rook") {
		t.Fatal("unexpected lineup", f.Lineup)
	}
	f.warp(f.place("farm").point)
	f.changeClass("alden:spring")
	if f.hero("alden").ClassID != "chain" {
		t.Fatal("changed away from camp")
	}
	if f.practice("Farming", 2) != 3 || f.practice("Fishing", 2) != 2 {
		t.Fatal("ancestry changed with class")
	}
	f.Lineup[0] = "sol"
	_, armor, _ := f.bonus(0)
	if armor != 1 {
		t.Fatal("missing armor")
	}
	f.Lineup[1] = "rook"
	power, _, _ := f.bonus(1)
	if power != 1 {
		t.Fatal("missing power")
	}
	f.Progress.HP[0] = 1
	f.heal(2, 0, 3)
	if f.Progress.HP[0] != 5 {
		t.Fatal("missing healing", f.Progress.HP)
	}
}

// The first three choices are in existing saves, keyboard flows and tours.
// New paths must extend those choices without becoming new roster members.
func TestCareerCatalog(t *testing.T) {
	f := fresh(t)
	original := map[string][3]string{
		"alden": {"cleave", "chain", "spring"},
		"rook":  {"flame", "ward", "leech"},
		"mira":  {"spring", "chain", "bloom"},
		"brin":  {"ward", "cleave", "flame"},
		"kest":  {"chain", "frost", "bloom"},
		"fenn":  {"barrier", "spring", "frost"},
		"vara":  {"frost", "leech", "barrier"},
		"oren":  {"bloom", "cleave", "ward"},
		"sol":   {"leech", "ward", "flame"},
	}
	if len(f.heroes) != len(original) {
		t.Fatal("changed roster size", len(f.heroes))
	}
	careers := map[string]bool{}
	for _, h := range f.heroes {
		if len(h.Paths) < 4 || len(h.Paths) > 5 || len(h.Classes) != len(h.Paths) || [3]string(h.Paths) != original[h.ID] || h.ClassID != h.Paths[0] {
			t.Fatal("unexpected choices", h.ID, h.Paths)
		}
		roles := map[string]bool{}
		for index, card := range h.Classes {
			if h.Paths[index] != card.ID || f.specialize(h, card.ID).Trait != card.Trait {
				t.Fatal("card differs from selected class", h.ID, card)
			}
			roles[card.Role] = true
			careers[card.ID] = true
		}
		if !roles["Tank"] || !roles["DPS"] || !roles["Healer"] {
			t.Fatal("missing role", h.ID, roles)
		}
	}
	if len(careers) != 12 {
		t.Fatal("missing career", careers)
	}
}

func TestHybridClassIdentity(t *testing.T) {
	for _, tc := range []struct{ id, path, base, title, signature, armor string }{
		{"alden", "oath", "barrier", "Oathkeeper", "Intercede", "Plate"},
		{"brin", "song", "chain", "Skald", "Quickstep", "Mail"},
		{"kest", "anchor", "ward", "Ironbound", "Lockdown", "Plate"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			f := fresh(t)
			f.changeClass(tc.id + ":" + tc.path)
			h := f.hero(tc.id)
			if h.ClassID != tc.path || h.Trait != tc.base || h.Title != tc.title || h.Signature != tc.signature || h.ArmorType != tc.armor || h.StarterArmor != tc.armor {
				t.Fatal("lost career identity", h)
			}
			if f.specialize(h, tc.base).ID != "" || f.validateChoices(map[string]string{tc.id: tc.base}) == nil {
				t.Fatal("base trait granted an unavailable career")
			}
			if !f.beginSolo(tc.id) {
				t.Fatal("could not start")
			}
			effect := f.classEffect(0)
			if effect.Seconds <= 0 || tc.path == "anchor" && effect.Radius <= 0 || tc.path == "oath" && (effect.HealBase <= 0 || effect.Prevent <= 0) {
				t.Fatal("missing signature values", effect)
			}
			if f.frame(false).CanTrackEnemies {
				t.Fatal("only hunters can track animals")
			}
		})
	}
}

func TestHybridClassTraining(t *testing.T) {
	for _, tc := range []struct{ hero, path string }{{"alden", "oath"}, {"brin", "song"}, {"fenn", "anchor"}} {
		t.Run(tc.path, func(t *testing.T) {
			f := marchingTrio(t)
			f.unlock(tc.hero)
			f.changeClass(tc.hero + ":" + tc.path)
			f.swap(tc.hero)
			f.awardXP(510)
			trainCore(t, f, tc.hero)
			file := filepath.Join(t.TempDir(), "trained.json")
			if err := f.save(file); err != nil {
				t.Fatal(err)
			}
			reloaded, err := testGame(t).newField(fieldShared, file)
			if err != nil {
				t.Fatal(err)
			}
			if reloaded.hero(tc.hero).ClassID != tc.path || reloaded.talentFrame(tc.hero).Spent != 4 {
				t.Fatal("lost trained career")
			}
		})
	}
}
