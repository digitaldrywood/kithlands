package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"
)

func trainNode(t *testing.T, f *fieldSession, id string, node int) {
	t.Helper()
	c := f.talentFrame(id).Choices[node]
	if c.Action == "" {
		t.Fatalf("%s cannot learn %s (%s)", id, c.Name, c.Reason)
	}
	pulse(f, fieldCommand{Action: c.Action})
	if !f.talentFrame(id).Choices[node].Learned {
		t.Fatal(f.Progress.Message)
	}
}

func TestTalentBranches(t *testing.T) {
	f := fresh(t)
	if f.talentFrame("alden").Available != 0 {
		t.Fatal("points before training")
	}
	f.awardXP(65)
	f.unlock("rook")
	if f.talentFrame("rook").Available != 0 {
		t.Fatal("reserve was trained")
	}
	before := f.talentFrame("alden")
	if before.Available != 2 || before.Choices[1].Action != "" {
		t.Fatal("invalid prerequisite")
	}
	pulse(f, fieldCommand{Action: "mastery:alden:talent:cleave:0:1"})
	if f.talentFrame("alden").Spent != 0 {
		t.Fatal("bypassed prerequisite")
	}
	trainNode(t, f, "alden", 0)
	pulse(f, fieldCommand{Action: before.Choices[2].Action})
	if f.talentFrame("alden").Spent != 1 {
		t.Fatal("stale purchase")
	}
	trainNode(t, f, "alden", 1)
	if f.talentFrame("alden").Choices[2].Action != "" || f.mitigate(0, 10, true, f.guarded(0)) != 7 {
		t.Fatal("overspent or no mitigation")
	}
	f.cast("guard")
	if f.Shield != 5 {
		t.Fatal("missing extra guard second")
	}
	path := filepath.Join(t.TempDir(), "talents.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if g.talentFrame("alden").Spent != 2 {
		t.Fatal("lost build")
	}
	g.changeClass("alden:chain")
	if g.talentFrame("alden").Spent != 0 || g.talentFrame("alden").Available != 2 {
		t.Fatal("class build leak")
	}
	trainNode(t, g, "alden", 4)
	g.changeClass("alden:cleave")
	reset := g.talentFrame("alden").Reset
	g.warp(g.place("farm").point)
	pulse(g, fieldCommand{Action: reset})
	if g.talentFrame("alden").Spent != 2 {
		t.Fatal("remote refund")
	}
	g.warp(g.rules.Spawn)
	pulse(g, fieldCommand{Action: reset})
	if g.talentFrame("alden").Spent != 0 {
		t.Fatal("refund failed")
	}
	g.changeClass("alden:chain")
	if g.talentFrame("alden").Spent != 1 {
		t.Fatal("refund erased other build")
	}
}

func TestTalentRoles(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(350)
	for _, pair := range []struct {
		id    string
		nodes []int
	}{{"rook", []int{0, 1, 4, 5}}, {"mira", []int{0, 1, 2, 3}}} {
		for _, n := range pair.nodes {
			trainNode(t, f, pair.id, n)
		}
	}
	e := &f.Foes[0]
	e.Chasing = true
	for _, offset := range []point{{5, 0}, {-5, 0}, {0, 5}, {0, -5}} {
		e.point = f.Members[striker].add(offset)
		if f.mesh.clear(f.Members[striker], e.point) {
			break
		}
	}
	if !f.mesh.clear(f.Members[striker], e.point) {
		t.Fatal("no clear five-metre shot for Rook")
	}
	if damage := f.attackImpact(e, striker, 40, "spark"); damage != 42 {
		t.Fatal("ranged damage", damage)
	}
	if f.threatTarget(e, 0) != striker {
		t.Fatal("earned threat", e.Threat)
	}
	f.challenge()
	if f.threatTarget(e, 0) != 0 {
		t.Fatal("challenge failed to pull attention")
	}
	f.Progress.HP[0] = 1
	if f.healingImpact(2, 0, 10) != 20 {
		t.Fatal("rescue bonus")
	}
	for _, s := range f.frame(false).Skills {
		switch s.ID {
		case "mend":
			if s.Cost != 19 || s.Cooldown != 6.5 {
				t.Fatal("wrong trained heal", s)
			}
		case "spark":
			if s.Cooldown != 4 || s.Duration > .41 {
				t.Fatal("wrong trained spell", s)
			}
		}
	}
}

func TestTalentClassRoster(t *testing.T) {
	f := fresh(t)
	for _, h := range f.heroes {
		f.unlock(h.ID)
		v := f.talentFrame(h.ID)
		if len(v.Choices) != 6 || v.Choices[4].Name == "" {
			t.Fatal("missing career talents", h.Title)
		}
	}
	f.swap("vara")
	if !f.meleeDPS(1) {
		t.Fatal("frostblade needs melee reach")
	}
	e := &f.Foes[0]
	e.point = f.Members[1].add(point{X: 5})
	f.Target = e.ID
	for _, s := range f.frame(false).Skills {
		if s.ID == "spark" && (s.Range > 3 || s.Reason == "") {
			t.Fatal("frostblade cast from range", s)
		}
	}
}

func TestTrainingMigration(t *testing.T) {
	f := fresh(t)
	f.Progress.XP = 500
	f.Masteries["alden"] = masteryTrack{XP: 120}
	if err := f.checkTraining(&f.expedition); err != nil || f.talentFrame("alden").Available != 2 {
		t.Fatal("legacy training", err)
	}
	v := f.Masteries["alden"]
	v.Builds[0] = 2
	f.Masteries["alden"] = v
	if err := f.checkTraining(&f.expedition); err == nil {
		t.Fatal("invalid save accepted")
	}
}

func roadmapEntry(t *testing.T, rows []abilityMilestone, kind string) abilityMilestone {
	t.Helper()
	i := slices.IndexFunc(rows, func(row abilityMilestone) bool { return row.Kind == kind })
	if i < 0 {
		t.Fatalf("missing %s in %v", kind, rows)
	}
	return rows[i]
}

func TestAbilityRoadmapCareers(t *testing.T) {
	for _, hero := range fresh(t).heroes {
		for _, career := range hero.Classes {
			t.Run(hero.ID+"/"+career.ID, func(t *testing.T) {
				f := marchingTrio(t)
				for _, other := range f.heroes {
					f.unlock(other.ID)
				}
				f.changeClass(hero.ID + ":" + career.ID)
				f.swap(hero.ID)
				slot := f.roleOrder(career.Role)
				if f.Lineup[slot] != hero.ID || f.hero(hero.ID).ClassID != career.ID || !f.beginSolo(hero.ID) {
					t.Fatal("could not set up career", f.Lineup)
				}
				checkBar := func(kind string, level int) {
					t.Helper()
					frame := f.frame(false)
					row := roadmapEntry(t, f.abilityRoadmap(hero.ID), kind)
					i := slices.IndexFunc(frame.Skills, func(s fieldSkill) bool { return s.ID == row.ID })
					if i < 0 || !row.Learned || row.Level != level || row.Detail == "" {
						t.Fatalf("missing learned skill at level %d: %+v", level, row)
					}
					s := frame.Skills[i]
					if !s.Learned || s.Name != row.Name || s.Icon != row.Icon || s.Cost != row.Cost || s.Cooldown != row.Cooldown || s.Duration != row.Duration || s.Range != row.Range {
						t.Fatalf("map %+v disagrees with action bar %+v", row, s)
					}
				}
				checkBar("basic", 1)
				rows := f.abilityRoadmap(hero.ID)
				if passive := roadmapEntry(t, rows, "passive"); !passive.Learned || passive.Name != hero.Passive.Name {
					t.Fatal("wrong passive", passive)
				}
				race := f.rules.Ancestry[hero.ID]
				if entry := roadmapEntry(t, rows, "racial"); entry.ID != race.ID || entry.Level != race.Unlock || entry.Party != race.MinParty || entry.Learned {
					t.Fatal("wrong ancestry", entry)
				}
				if rank := roadmapEntry(t, rows, "apprentice"); rank.Name != f.rules.Apprentice[career.ID].Name || rank.Learned {
					t.Fatal("wrong apprentice rank", rank)
				}
				f.awardXP(f.rules.Levels[f.rules.ApprenticeLevel-1])
				checkBar("apprentice", f.rules.ApprenticeLevel)
				f.awardXP(f.rules.Levels[f.rules.SignatureLevel-1] - f.Progress.XP)
				if sig := roadmapEntry(t, f.abilityRoadmap(hero.ID), "signature"); sig.Learned || sig.Party != enemyID || sig.Name != career.Signature {
					t.Fatal("solo signature", sig)
				}
				f.endSolo()
				checkBar("signature", f.rules.SignatureLevel)
				f.awardXP(f.rules.Levels[f.rules.Rhythms.Level-1] - f.Progress.XP)
				if r := roadmapEntry(t, f.abilityRoadmap(hero.ID), "rhythm"); !r.Learned || r.Name != f.rules.Rhythms.Paths[career.ID].Name {
					t.Fatal("wrong follow-through", r)
				}
			})
		}
	}
}

func TestAbilityRoadmapSelection(t *testing.T) {
	f := fresh(t)
	f.awardXP(f.rules.Levels[f.rules.Rhythms.Level-1])
	f.unlock("rook")
	f.unlock("mira")
	tag := "2"
	for _, id := range []string{"rook", "mira", "", "unknown", "brin"} {
		frame := pulse(f, fieldCommand{Roadmap: id})
		if frame.Leader != 0 {
			t.Fatal("inspecting a companion changed control")
		}
		reply, next := sectionsReply(t, frame, tag, true)
		tag = next
		mapped := bytes.Count(reply["roster"], []byte(`"roadmap":`))
		if id == "rook" || id == "mira" {
			if mapped != 1 {
				t.Fatalf("expected one map for %s, got %d", id, mapped)
			}
		} else if mapped != 0 {
			t.Fatalf("unexpected map for %q", id)
		}
		for _, hero := range frame.Roster {
			if hero.ID != id || !hero.Active {
				if hero.Talents != nil && len(hero.Talents.Roadmap) != 0 {
					t.Fatal("sent unrequested map", id, hero.ID)
				}
				continue
			}
			if hero.Talents == nil {
				t.Fatal("missing training", id)
			}
			rows := hero.Talents.Roadmap
			if !roadmapEntry(t, rows, "signature").Learned || !roadmapEntry(t, rows, "rhythm").Learned || roadmapEntry(t, rows, "talent").Learned {
				t.Fatal("confused personal training with company level", id)
			}
			for _, row := range rows {
				if row.Next && (row.Kind == "duet" || row.ID == "guard" || row.ID == "interrupt" || row.Learned) {
					t.Fatal("unavailable next skill for companion", id, row)
				}
			}
			if row := roadmapEntry(t, rows, "racial"); row.ID != f.rules.Ancestry[id].ID || !row.Learned {
				t.Fatal("wrong companion heritage", row)
			}
		}
	}
}

func TestAbilityRoadmapRecruit(t *testing.T) {
	f := fresh(t)
	f.awardXP(f.rules.Levels[f.rules.Rhythms.Level-1])
	if !f.beginSolo("mira") {
		t.Fatal("could not begin recruitment")
	}
	rows := f.abilityRoadmap("mira")
	next := 0
	for _, row := range rows {
		if row.Next {
			next++
			if row.Level != f.rules.ApprenticeLevel || row.Learned {
				t.Fatal("wrong first unlock", row)
			}
		}
		if row.Level > 1 && row.Learned {
			t.Fatal("company experience leaked into solo story", row)
		}
	}
	if next != 1 {
		t.Fatal("expected one next skill", next)
	}
	for _, threshold := range f.rules.Mastery.Trees.Steps {
		for _, xp := range []int{threshold - 1, threshold} {
			f.awardXP(xp - f.Masteries["mira"].Training)
			rows = f.abilityRoadmap("mira")
			i := slices.IndexFunc(rows, func(row abilityMilestone) bool { return row.Kind == "talent" && row.XP == threshold })
			if i < 0 || rows[i].Learned != (xp == threshold) {
				t.Fatalf("wrong talent milestone %d at %d training XP", threshold, xp)
			}
		}
	}
}

func TestAbilityRoadmapSave(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(f.rules.Mastery.Trees.Techniques.Steps[0])
	trainCore(t, f, "mira")
	if roadmapEntry(t, f.abilityRoadmap("mira"), "technique").Learned {
		t.Fatal("unselected technique marked learned")
	}
	pulse(f, fieldCommand{Action: f.talentFrame("mira").Techniques[0].Action})
	before, err := json.Marshal(f.expedition)
	if err != nil {
		t.Fatal(err)
	}
	rows := f.abilityRoadmap("mira")
	if !roadmapEntry(t, rows, "technique").Learned {
		t.Fatal("missing trained technique")
	}
	after, err := json.Marshal(f.expedition)
	if err != nil || !bytes.Equal(before, after) || bytes.Contains(after, []byte(`"roadmap"`)) {
		t.Fatal("viewing progression changed saved data", err)
	}
	path := filepath.Join(t.TempDir(), "company.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(rows, g.abilityRoadmap("mira")) {
		t.Fatal("progression changed on reload")
	}
}
