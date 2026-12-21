package main

import (
	"path/filepath"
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
