package main

import (
	"bytes"
	"encoding/json"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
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
	f.Gold = 1
	if f.talentFrame("alden").Available != 0 {
		t.Fatal("points before training")
	}
	f.awardXP(65)
	f.unlock("rook")
	if f.talentFrame("rook").Available != 0 {
		t.Fatal("reserve was trained")
	}
	before := f.talentFrame("alden")
	if before.Available != 2 || before.Choices[7].Action != "" || before.Choices[1].Action == "" {
		t.Fatal("invalid prerequisite")
	}
	pulse(f, fieldCommand{Action: "mastery:alden:talent:cleave:0:9"})
	if f.talentFrame("alden").Spent != 0 {
		t.Fatal("bypassed prerequisite")
	}
	trainNode(t, f, "alden", 0)
	pulse(f, fieldCommand{Action: before.Choices[2].Action})
	if f.talentFrame("alden").Spent != 1 {
		t.Fatal("stale purchase")
	}
	trainNode(t, f, "alden", 1)
	if f.talentFrame("alden").Choices[2].Action != "" || f.mitigate(0, f.Progress.HP[0], 100, true, f.guarded(0), nil) != 99 {
		t.Fatal("overspent or no mitigation")
	}
	f.cast("guard")
	if f.Shield != 4.2 {
		t.Fatal("missing guard rank")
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

func TestTalentLinkedRanks(t *testing.T) {
	f := fresh(t)
	f.Gold = 10
	f.awardXP(3000)
	id := f.Lineup[0]
	book := f.rules.Mastery.Trees
	slot := book.Classes[f.hero(id).Trait].Slot
	root := talentIndex(0, 12)
	next := talentIndex(0, 13)
	trainNode(t, f, id, root)
	track := f.Masteries[id]
	c := f.talentFrame(id)
	spec := book.Classes[f.hero(id).ClassID].tree[root]
	if track.Builds[slot] != 0 || !book.validBuild(&track, slot) || c.Reset == "" || f.talent(0, spec.Kind) != spec.power(1, book.Ranks[12]) {
		t.Fatal("unmasked talent lost its effect or refund")
	}
	for range 4 {
		trainNode(t, f, id, 0)
	}
	link := f.talentFrame(id).Choices[next]
	if link.Action != "" || link.RequiredRank != 2 || !slices.Equal(link.Requires, []int{root}) || link.RequiredPoints != 5 || !strings.Contains(link.Reason, "rank 2") {
		t.Fatal("missing linked rank condition", link)
	}
	track = f.Masteries[id]
	track.advanceTalent(slot, next)
	if book.validBuild(&track, slot) {
		t.Fatal("accepted a missing second rank")
	}
	trainNode(t, f, id, root)
	trainNode(t, f, id, next)
	v := f.talentFrame(id)
	for tree := range 3 {
		for tier, row := range book.Layouts[tree].Rows {
			for column, local := range row {
				if local < 0 {
					continue
				}
				node := v.Choices[talentIndex(tree, local)]
				if node.Tree != tree || node.Tier != tier || node.Column != column || node.Excludes == nil || node.Requires == nil {
					t.Fatalf("wrong placement or missing links for %s", node.Name)
				}
			}
		}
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
	e.HP = e.MaxHP
	if damage := f.attackImpact(e, striker, 100, "spark"); damage != 101 {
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
	if f.healingImpact(2, 0, 100, nil) != 103 {
		t.Fatal("rescue bonus")
	}
	for _, s := range f.frame(false).Skills {
		switch s.ID {
		case "mend":
			if s.baseCost != 23 || s.Cost != 22 || s.Cooldown != 7.5 {
				t.Fatal("wrong trained heal", s)
			}
		case "spark":
			if s.Cooldown != 4.7 || math.Abs(s.Duration-.85) > .0001 {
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
		if len(v.Choices) != talentCount || v.Choices[4].Name == "" {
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

func TestTalentEveryLevel(t *testing.T) {
	f := fresh(t)
	for i, xp := range f.rules.Levels[1:] {
		f.awardXP(xp - 1 - f.Masteries["alden"].Training)
		before := f.talentFrame("alden")
		f.awardXP(1)
		after := f.talentFrame("alden")
		if before.Next != xp || after.Available != before.Available+1 {
			t.Fatalf("level %d at %d XP, next grant %d, points %d to %d", i+2, xp, before.Next, before.Available, after.Available)
		}
		if !slices.ContainsFunc(f.abilityRoadmap("alden"), func(row abilityMilestone) bool {
			return row.Kind == "talent" && row.XP == xp && row.Learned
		}) {
			t.Fatalf("level %d missing earned talent at %d XP", i+2, xp)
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

func TestTalentSignatureRequirements(t *testing.T) {
	for _, hero := range trainingCareers(fresh(t)) {
		t.Run(hero.ClassID, func(t *testing.T) {
			f := marchingTrio(t)
			for _, h := range f.heroes {
				f.unlock(h.ID)
			}
			f.changeClass(hero.ID + ":" + hero.ClassID)
			f.swap(hero.ID)
			check := func(active bool) {
				t.Helper()
				if f.signatures() != active || f.hero(hero.ID).ClassID != hero.ClassID {
					t.Fatal("unexpected party or class")
				}
				for _, c := range f.talentFrame(hero.ID).Choices {
					want := ""
					if c.Tier == 6 {
						trigger := "On " + hero.Signature + " hit"
						if f.roleOrder(hero.Role) == healer {
							trigger = "On " + hero.Signature + " healing in combat"
						}
						if !strings.Contains(c.Detail, "\n"+trigger+" · ") {
							t.Errorf("%s missing activation condition: %s", c.Name, c.Detail)
						}
						if !active {
							want = hero.Signature + " needs party level 4 and 3 heroes."
						}
					}
					if !active && strings.HasPrefix(c.Detail, hero.Signature+" ") {
						want = "Takes effect at party level 4 with 3 heroes."
					}
					if f.Progress.Size == 1 && c.Kind == "threat" {
						want = "Useful in a party. When you fight alone, enemies have no other target."
					}
					if c.Requirement != want {
						t.Errorf("%s: %q got %q, want %q", c.Name, c.Detail, c.Requirement, want)
					}
				}
			}
			check(false)
			f.awardXP(3000)
			check(true)
			if !f.beginSolo(hero.ID) {
				t.Fatal("could not leave party")
			}
			check(false)
		})
	}
}

func TestTalentTreeCareers(t *testing.T) {
	for _, hero := range trainingCareers(fresh(t)) {
		t.Run(hero.ClassID, func(t *testing.T) {
			f := marchingTrio(t)
			for _, h := range f.heroes {
				f.unlock(h.ID)
			}
			f.changeClass(hero.ID + ":" + hero.ClassID)
			f.swap(hero.ID)
			book := f.rules.Mastery.Trees
			f.awardXP(book.Steps[len(book.Steps)-1])
			if f.hero(hero.ID).ClassID != hero.ClassID {
				t.Fatal("wrong class")
			}
			i := f.roleIndex(f.roleOrder(hero.Role))
			f.Gold = 500
			for route := range 6 {
				tree := route % 3
				locked := []int{15, 9, 17}
				if route >= 3 {
					locked = []int{7, 8, 10}
				}
				v := f.talentFrame(hero.ID)
				if !v.AtCamp || v.MaxPoints != 51 || v.Available != 51 || len(v.Trees) != 3 || v.Trees[tree] == "" {
					t.Fatal("expected three trees at camp")
				}
				for _, local := range []int{0, 1, 2, 12, 3, 4, 13, 5, 6, 14, 7, 15, 8, 16, 9, 10, 17, 11} {
					limit := book.Ranks[local]
					n := talentIndex(tree, local)
					if slices.Contains(locked, local) {
						continue
					}
					if local == 7 || local == 15 {
						if v.Choices[n].Warning == "" || v.Choices[talentIndex(tree, locked[0])].Action == "" {
							t.Fatal("missing fork")
						}
					}
					spec := book.Classes[hero.ClassID].tree[n]
					base := f.talent(i, spec.Kind)
					for rank := 1; rank <= limit; rank++ {
						c := v.Choices[n]
						if c.Tree != tree || c.Action == "" || c.MaxRank != limit || c.Rank != rank-1 || c.NextDetail == "" || strings.Contains(c.NextDetail, "#") {
							t.Fatal("invalid preview", n, c)
						}
						f.chooseMastery(strings.TrimPrefix(c.Action, "mastery:"))
						v = f.talentFrame(hero.ID)
						changed := v.Choices[n]
						if changed.Rank != rank || changed.Detail != c.NextDetail || rank > 1 && changed.Detail == c.Detail || (changed.Action == "") != (rank == limit) {
							t.Fatal("invalid upgrade", n, c, changed)
						}
						if got := f.talent(i, spec.Kind) - base; math.Abs(got-spec.power(rank, limit)) > .00001 {
							t.Fatal("incorrect combat bonus", n, c, got)
						}
					}
				}
				for _, rival := range locked {
					if other := v.Choices[talentIndex(tree, rival)]; other.Action != "" || !strings.Contains(other.Reason, "Locked by") || !v.Choices[talentIndex(tree, 11)].Learned {
						t.Fatal("invalid fork", other)
					}
				}
				if v.TreeSpent[tree] != v.Spent || v.Techniques[0].Action == "" || v.Techniques[0].Learned {
					t.Fatal("wrong specialization")
				}
				if v.Available != 1 && v.Available != 3 {
					t.Fatalf("unexpected remaining points %d", v.Available)
				}
				for range v.Available {
					trainNode(t, f, hero.ID, talentIndex((tree+1)%3, 12))
				}
				if trained := f.talentFrame(hero.ID); trained.Spent != 51 || trained.Available != 0 {
					t.Fatal("unable to spend all points")
				}
				if err := f.checkTraining(&f.expedition); err != nil {
					t.Fatal(err)
				}
				pulse(f, fieldCommand{Action: f.talentFrame(hero.ID).Reset})
			}
		})
	}
}

func TestTalentSaveWithSpecialty(t *testing.T) {
	f := marchingTrio(t)
	f.Gold = 1
	id := f.Lineup[0]
	book := f.rules.Mastery.Trees
	f.awardXP(book.Steps[len(book.Steps)-1])
	slot := book.Classes[f.hero(id).Trait].Slot
	track := f.Masteries[id]
	track.Builds[slot] = 0xb3
	f.Masteries[id] = track
	if err := f.checkTraining(&f.expedition); err != nil {
		t.Fatal(err)
	}
	v := f.talentFrame(id)
	if !v.Techniques[1].Learned || v.Spent != 4 || v.Choices[0].Rank != 1 || v.Choices[7].Action != "" {
		t.Fatal("legacy migration failed")
	}
	trainNode(t, f, id, 0)
	retry := f.talentFrame(id).Choices[0].Action
	pulse(f, fieldCommand{Action: retry})
	pulse(f, fieldCommand{Action: retry})
	if f.talentFrame(id).Choices[0].Rank != 3 {
		t.Fatal("stale rank action replayed")
	}
	for _, tree := range []int{2, 0} {
		for local := range treeSize {
			n := talentIndex(tree, local)
			for {
				v = f.talentFrame(id)
				if v.Available == 0 || v.Choices[n].Action == "" {
					break
				}
				trainNode(t, f, id, n)
			}
		}
	}
	track = f.Masteries[id]
	if !book.validBuild(&track, slot) {
		t.Fatal("invalid completed build")
	}
	track.Training = book.Steps[len(book.Steps)-1] - 1
	if book.validBuild(&track, slot) {
		t.Fatal("accepted overspend")
	}
	for _, bad := range []string{"1", strings.Repeat("9", 36), strings.Repeat("0", 36), "110011" + strings.Repeat("0", 29) + "1"} {
		track = f.Masteries[id]
		track.Ranks[slot] = bad
		if book.validBuild(&track, slot) {
			t.Fatal("accepted invalid ranks", bad)
		}
	}
	file := filepath.Join(t.TempDir(), "talents.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	v = g.talentFrame(id)
	if !v.Choices[35].Learned || v.Spent != 51 || v.Available != 0 || v.Next != 0 || !v.Techniques[1].Learned || v.Choices[2].Action != "" {
		t.Fatal("lost build")
	}
	if k, rank := g.activeTechnique(0); k.Name != v.Techniques[1].Name || rank != 3 {
		t.Fatal("wrong technique after spending points", k, rank)
	}
	last := 0
	for _, row := range g.abilityRoadmap(id) {
		if row.Kind == "talent" || row.Kind == "technique" {
			if row.XP < last || !row.Learned {
				t.Fatal("wrong training order or rank", row)
			}
			last = row.XP
		}
	}
	pulse(g, fieldCommand{Action: v.Reset})
	if g.Masteries[id].Builds[slot] != 0 || g.Masteries[id].Ranks[slot] != "" || g.talentFrame(id).Available != 51 {
		t.Fatal("incomplete refund")
	}
}

func TestTalentGuardedChipDamage(t *testing.T) {
	f := fresh(t)
	f.Shield = 5
	enemy := &f.Foes[0]
	track := f.Masteries["alden"]
	track.Lessons[f.rules.Mastery.Trees.Classes["cleave"].Slot] = 1
	f.Masteries["alden"] = track
	total := 0
	for hit := 1; hit <= 100; hit++ {
		f.Progress.HP[tank] = 10
		before := f.talentBalance(tank)
		var forecast impactSequence
		first := forecast.add(f, tank, enemy, 1, true)
		second := forecast.add(f, tank, enemy, 1, true)
		if before != f.talentBalance(tank) || first+second != forecast.netLoss() || second == 0 && first == 0 {
			t.Fatalf("hit %d invalid forecast %d then %d", hit, first, second)
		}
		key := "intercede:alden"
		f.Cooldowns[key] = 1
		f.applyHit(enemy, tank, 1, true, "", -1)
		lost := 10 - f.Progress.HP[tank]
		if lost != first || (f.Cooldowns[key] > 0) != (lost == 0) {
			t.Fatalf("hit %d expected %d, took %d with Intercede remaining %v", hit, first, lost, f.Cooldowns[key])
		}
		total += lost
	}
	if total != 94 {
		t.Fatalf("Hold the ford took %d damage from 100 guarded hits, want 94", total)
	}
}

func TestTalentHealthAndBossEffects(t *testing.T) {
	f := fresh(t)
	f.awardXP(350)
	class := f.rules.Mastery.Trees.Classes[f.hero("alden").ClassID]
	class.tree = slices.Clone(class.tree)
	f.rules.Mastery.Trees.Classes[f.hero("alden").ClassID] = class
	for n, kind := range []string{"fury", "slayer", "resolve"} {
		class.tree[n].Kind, class.tree[n].Value = kind, float64((n+2)*f.rules.Mastery.Trees.Ranks[f.rules.Mastery.Trees.positions[n].local])/100
		trainNode(t, f, "alden", n)
	}
	foe := &foeState{}
	foe.Kind, foe.HP, foe.MaxHP = "goblin", 20, 20
	hp := f.member(f.Progress, 0).MaxHP
	f.Progress.HP[0] = (hp + 1) / 2
	if f.attackImpact(foe, 0, 100, "attack") != 100 || f.mitigate(0, f.Progress.HP[0], 100, false, false, nil) != 100 {
		t.Fatal("health effects active above threshold")
	}
	f.Progress.HP[0]--
	if f.attackImpact(foe, 0, 100, "attack") != 102 || f.mitigate(0, f.Progress.HP[0], 100, false, false, nil) != 96 || f.mitigate(0, f.Progress.HP[0], 1, false, false, nil) != 1 {
		t.Fatal("low health bonuses")
	}
	foe.Kind = "warden_hound"
	if f.attackImpact(foe, 0, 100, "attack") != 105 {
		t.Fatal("named boss did not trigger slayer")
	}
	f.Progress.HP[0] = hp
	for _, test := range []struct {
		id   string
		want int
	}{{mintWarden, 103}, {soundTax, 103}, {surveyGuardian, 103}, {saltRunner, 100}, {mintSeizer, 100}, {"mint_cutlet", 100}} {
		f.revivePatrol(test.id)
		target := f.foe(test.id)
		if target == nil {
			t.Fatal("missing patrol", test.id)
		}
		forecast := f.strikeAmount(target, 0, 100, "attack", false)
		actual := f.attackImpact(target, 0, 100, "attack")
		if forecast != test.want || actual != test.want {
			t.Fatalf("%s slayer forecast %d, dealt %d, want %d", test.id, forecast, actual, test.want)
		}
	}
}

func TestTalentSignatureBonuses(t *testing.T) {
	for _, tc := range []struct {
		class, action, base, trained string
		lesson                       uint8
	}{
		{"barrier", "mend", "2.8s", "3.4s", 2},
		{"leech", "slash", "one third", "12% more", 1},
	} {
		t.Run(tc.class, func(t *testing.T) {
			f := fresh(t)
			for _, h := range f.heroes {
				if h.Trait != tc.class {
					continue
				}
				f.creating = true
				f.creationStep(fieldCommand{Action: "create:" + h.ID + ":" + tc.class})
				hero := f.hero(h.ID)
				track := f.Masteries[h.ID]
				track.Lessons[f.rules.Mastery.Trees.Classes[h.Trait].Slot] = tc.lesson
				f.Masteries[h.ID] = track
				preview := f.signatureDescription(tc.class, tc.class, "", "", -1)
				if !strings.Contains(preview, tc.base) || strings.Contains(preview, tc.trained) {
					t.Fatal(preview)
				}
				s := f.tacticSkill(tc.action)
				for _, signature := range []bool{false, true} {
					spell := f.rankAbility(s, hero, 0, f.rules.SignatureLevel, signature)
					if !strings.Contains(spell.UpgradeDescription, tc.trained) || signature && spell.Description != spell.UpgradeDescription {
						t.Fatal(spell.Description, spell.UpgradeDescription)
					}
				}
				return
			}
			t.Fatal("missing starter")
		})
	}
}

func TestTalentUptime(t *testing.T) {
	for _, hero := range trainingCareers(fresh(t)) {
		switch hero.ClassID {
		case "ward", "frost", "oath", "barrier":
		default:
			continue
		}
		t.Run(hero.ClassID, func(t *testing.T) {
			f := marchingTrio(t)
			for _, h := range f.heroes {
				f.unlock(h.ID)
			}
			f.changeClass(hero.ID + ":" + hero.ClassID)
			f.swap(hero.ID)
			book := f.rules.Mastery.Trees
			f.awardXP(book.Steps[len(book.Steps)-1])
			slot := book.Classes[hero.ClassID].Slot
			member := f.roleIndex(f.roleOrder(hero.Role))
			track := f.Masteries[hero.ID]
			track.Lessons[slot] = 1
			f.Masteries[hero.ID] = track
			buy := func(tree int, ranks ...int) {
				t.Helper()
				for local, count := range ranks {
					for range count {
						trainNode(t, f, hero.ID, talentIndex(tree, local))
					}
				}
			}
			switch hero.ClassID {
			case "frost":
				buy(0, 5, 3, 2, 2)
				for _, local := range []int{12, 13, 14, 15} {
					for range 2 {
						trainNode(t, f, hero.ID, talentIndex(0, local))
					}
				}
				for range 5 {
					trainNode(t, f, hero.ID, talentIndex(0, 9))
				}
				buy(2, 5, 3, 2, 5, 3, 2, 0, 2, 3)
			case "ward":
				buy(2, 5, 3, 2, 5, 3, 2, 2, 5, 3, 0, 1, 1)
				buy(0, 5, 3, 2, 5, 3, 1)
			default:
				buy(0, 5, 3, 2, 5, 3, 2, 2)
				buy(1, 5)
			}
			if err := f.checkTraining(&f.expedition); err != nil {
				t.Fatal(err)
			}
			if !f.signatures() || f.Lineup[member] != hero.ID {
				t.Fatal("missing trained hero in full party")
			}
			target := &foeState{}
			target.Kind, target.HP, target.MaxHP = "goblin", 1000, 1000
			switch hero.ClassID {
			case "frost":
				spell := f.trainedSkill(f.ability(f.tacticSkill("spark")))
				f.applySparkControl(target, member, f.level())
				normal := target.Stun
				if normal < 2.7 || spell.Cooldown-normal < .9 || !strings.Contains(spell.Description, "2.8 seconds, or 1.12 seconds") {
					t.Fatalf("freeze %.2fs recharge %.2fs", normal, spell.Cooldown)
				}
				target.Kind = "warden_hound"
				for _, phase := range []int{1, 2, 3} {
					target.Phase, target.Stun = phase, 0
					if !f.applySparkControl(target, member, f.level()) || target.Stun <= 0 || spell.Cooldown-target.Stun < 2.5 {
						t.Fatalf("boss phase %d freeze %.2fs recharge %.2fs", phase, target.Stun, spell.Cooldown)
					}
				}
				t.Logf("freeze %.2fs elite %.2fs recharge %.2fs", normal, target.Stun, spell.Cooldown)
				target.Stun = 2
				f.applySparkControl(target, member, f.level())
				if target.Stun != 2 {
					t.Fatal("shortened an existing stun")
				}
			case "ward":
				spell := f.trainedSkill(f.ability(f.tacticSkill("slash")))
				f.castSlash(target)
				if f.Shield <= 1.6 || spell.Cooldown-f.Shield < .5 || !strings.Contains(spell.Description, "1.9 seconds") {
					t.Fatalf("shield %.2fs recharge %.2fs", f.Shield, spell.Cooldown)
				}
				t.Logf("shield %.2fs recharge %.2fs", f.Shield, spell.Cooldown)
			default:
				s := f.rankAbility(f.tacticSkill("mend"), f.hero(hero.ID), member, f.level(), false)
				trained := f.trainedValues(s)
				if trained.Cost < 1 || s.Cost-trained.Cost != int(math.Round(float64(s.Cost)*f.talent(member, "cost"))) {
					t.Fatalf("mana reduction %v clipped to %d", f.talent(member, "cost"), s.Cost-trained.Cost)
				}
				t.Logf("opening heal %d mana after reductions", trained.Cost)
			}
		})
	}
}

func TestTalentResetFees(t *testing.T) {
	f := marchingTrio(t)
	f.last = time.Unix(1800000000, 0)
	f.awardXP(65)
	id := f.Lineup[0]
	f.Gold = 500
	first := ""
	for i, cost := range []int{1, 5, 10, 15, 20, 25, 30, 35, 40, 45, 50, 50} {
		trainNode(t, f, id, 0)
		v := f.talentFrame(id)
		if v.ResetCost != cost || v.Reset == "" || v.Gold != f.Gold {
			t.Fatalf("tier %d price %d balance %d", i, v.ResetCost, v.Gold)
		}
		if i == 0 {
			first = v.Reset
		}
		if i > 0 {
			pulse(f, fieldCommand{Action: first})
		}
		f.Gold = cost - 1
		pulse(f, fieldCommand{Action: v.Reset})
		if f.talentFrame(id).Reset != "" || f.talentFrame(id).Spent != 1 || f.Gold != cost-1 {
			t.Fatal("unaffordable or stale reset")
		}
		f.Gold = v.Gold
		pulse(f, fieldCommand{Action: v.Reset})
		pulse(f, fieldCommand{Action: v.Reset})
		if f.Gold != v.Gold-cost || f.talentFrame(id).Spent != 0 || f.talentFrame(id).ResetCost != v.NextResetCost || f.talentFrame(f.Lineup[1]).ResetCost != 1 {
			t.Fatal("wrong debit or fee carried to another hero")
		}
	}
	trainNode(t, f, id, 0)
	path := filepath.Join(t.TempDir(), "fees.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ days, cost int }{{-1, 50}, {29, 50}, {30, 45}, {60, 40}, {480, 10}} {
		g.last = f.last.Add(time.Duration(test.days) * 24 * time.Hour)
		if v := g.talentFrame(id); v.ResetCost != test.cost || v.Gold != f.Gold {
			t.Fatalf("day %d price %d", test.days, v.ResetCost)
		}
	}
}

func TestTalentPreviousRightPath(t *testing.T) {
	f := marchingTrio(t)
	f.Gold = 1
	id := f.Lineup[0]
	book := f.rules.Mastery.Trees
	f.awardXP(book.Steps[len(book.Steps)-1])
	slot := book.Classes[f.hero(id).Trait].Slot
	track := f.Masteries[id]
	track.Ranks[slot] = "5300002535110500" + strings.Repeat("0", 20)
	track.Forks[slot] = true
	track.Builds[slot] = 0x43
	f.Masteries[id] = track
	if !book.validBuild(&track, slot) {
		t.Fatal("lost a previously legal fork")
	}
	v := f.talentFrame(id)
	if !v.Techniques[0].Learned || v.Choices[talentIndex(0, 8)].Action != "" || v.Choices[talentIndex(0, 15)].Action != "" {
		t.Fatal("changed technique or allowed a rival purchase")
	}
	for _, local := range []int{17, 16, 16, 16, 12, 11} {
		trainNode(t, f, id, talentIndex(0, local))
	}
	path := filepath.Join(t.TempDir(), "expanded.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	v = g.talentFrame(id)
	if v.Spent != 36 || !v.Techniques[0].Learned || !v.Choices[talentIndex(0, 11)].Learned || g.Masteries[id].Builds[slot] != 0x43 {
		t.Fatal("lost legacy ranks, finisher or technique")
	}
	pulse(g, fieldCommand{Action: v.Reset})
	if g.talentFrame(id).Spent != 0 || g.Masteries[id].LegacyRanks[slot] != "" {
		t.Fatal("reset retained a grandfathered path")
	}
}

func TestTalentLegacyFork(t *testing.T) {
	f := marchingTrio(t)
	f.Gold = 1
	id := f.Lineup[0]
	book := f.rules.Mastery.Trees
	f.awardXP(book.Steps[len(book.Steps)-1])
	slot := book.Classes[f.hero(id).Trait].Slot
	track := f.Masteries[id]
	for local, count := range []int{5, 3, 2, 5, 3, 2, 0, 0, 3, 5, 2, 1} {
		for range count {
			track.advanceTalent(slot, talentIndex(0, local))
		}
	}
	track.Ranks[slot] = track.Ranks[slot][:legacyTalentCount]
	f.Masteries[id] = track
	path := filepath.Join(t.TempDir(), "legacy.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	v := g.talentFrame(id)
	if v.Spent != 31 || !v.Choices[15].Learned || !v.Choices[12].Learned || !v.Choices[13].Learned {
		t.Fatal("lost legacy ranks")
	}
	track.Forks[slot] = true
	if book.validBuild(&track, slot) {
		t.Fatal("allowed new build to take both paths")
	}
	trainNode(t, g, id, talentIndex(0, 12))
	if err := g.save(path); err != nil {
		t.Fatal(err)
	}
	g, err = testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	v = g.talentFrame(id)
	if v.Spent != 32 || !v.Choices[15].Learned || !v.Choices[12].Learned || !v.Choices[13].Learned || !v.Choices[36].Learned {
		t.Fatal("lost original fork when investing in expanded tree")
	}
	pulse(g, fieldCommand{Action: v.Reset})
	if g.Masteries[id].LegacyRanks[slot] != "" || !g.Masteries[id].Forks[slot] || g.talentFrame(id).Spent != 0 || g.Gold != 0 {
		t.Fatal("reset did not enforce current paths")
	}
}

func TestTalentScalingWithGear(t *testing.T) {
	f := fresh(t)
	f.awardXP(5020)
	for range 5 {
		trainNode(t, f, "alden", 2)
	}
	node := f.talentFrame("alden").Choices[2]
	if !slices.Equal(node.RankValues, []string{"2%", "4%", "6%", "8%", "10%"}) || !strings.Contains(node.Detail, "10%") {
		t.Fatalf("Vanguard ranks disagree with effect: %+v", node)
	}
	foe := &foeState{}
	foe.HP, foe.MaxHP = 100000, 100000
	for _, base := range []int{10, 100, 500} {
		if damage := f.attackImpact(foe, tank, base, "slash"); damage != base+base/10 {
			t.Fatalf("10%% strike on %d dealt %d", base, damage)
		}
	}
	oldPower, _, _ := f.bonus(tank)
	f.Equipment = append(f.Equipment, fieldItem{OwnerID: "alden", Equipped: true, Power: 50})
	power, _, _ := f.bonus(tank)
	if power <= oldPower {
		t.Fatal("test weapon did not add power")
	}
	before := partyFractions(f)
	damage, threat := f.projectAttack(tank, foe, 10, "slash")
	if partyFractions(f) != before || damage != int(math.Round(float64(10+power)*1.1)) || threat != f.damageThreat(tank, damage) {
		t.Fatal("preview consumed carry or ignored gear", damage, power, threat)
	}
	start := foe.HP
	f.hit(foe, tank, 10, "slash")
	if start-foe.HP != damage {
		t.Fatalf("forecast %d hit %d", damage, start-foe.HP)
	}
}

func TestTalentCombinedBonus(t *testing.T) {
	f := fresh(t)
	f.awardXP(510)
	check := func(index int, want string) {
		t.Helper()
		c := f.talentFrame("alden").Choices[index]
		if c.Combined != want {
			t.Fatalf("%s rank %d combined %q, want %q", c.Name, c.Rank, c.Combined, want)
		}
	}
	vanguard := talentIndex(1, 0)
	check(vanguard, "")
	track := f.Masteries["alden"]
	track.Lessons[f.rules.Mastery.Trees.Classes["cleave"].Slot] = 2
	f.Masteries["alden"] = track
	check(vanguard, "5% → 7%")
	trainNode(t, f, "alden", vanguard)
	check(vanguard, "7% → 9%")
	for range 4 {
		trainNode(t, f, "alden", vanguard)
	}
	check(vanguard, "15%")
	if got := f.talent(tank, "slash"); math.Abs(got-.15) > .000001 {
		t.Fatalf("combined strike rate %g", got)
	}

	watchtower, riposte := talentIndex(0, 12), talentIndex(1, 1)
	trainNode(t, f, "alden", watchtower)
	check(watchtower, "")
	check(riposte, "1% → 2%")
	trainNode(t, f, "alden", riposte)
	check(riposte, "2%")
	check(watchtower, "2%")
	f.awardXP(48)
	check(riposte, "2% → 3%")
	check(watchtower, "2% → 3%")
}

func TestTalentImpactAcrossCareers(t *testing.T) {
	for _, hero := range trainingCareers(fresh(t)) {
		t.Run(hero.ClassID, func(t *testing.T) {
			f := marchingTrio(t)
			for _, h := range f.heroes {
				f.unlock(h.ID)
			}
			f.changeClass(hero.ID + ":" + hero.ClassID)
			f.swap(hero.ID)
			f.awardXP(f.rules.Levels[len(f.rules.Levels)-1])
			role := f.roleOrder(hero.Role)
			i := f.roleIndex(role)
			if i < 0 || f.Lineup[i] != hero.ID || f.hero(hero.ID).ClassID != hero.ClassID {
				t.Fatal("expected active career", hero.ClassID)
			}
			node, perRank := talentIndex(1, 0), 2
			if role == healer {
				node, perRank = talentIndex(0, 0), 1
			}
			foe := &foeState{}
			foe.HP, foe.MaxHP = 10000, 10000
			for rank := 0; rank <= 5; rank++ {
				if rank > 0 {
					trainNode(t, f, hero.ID, node)
				}
				for _, amount := range []int{7, 100, 500} {
					total := 0
					for range 100 {
						switch role {
						case tank:
							total += f.attackImpact(foe, i, amount, "slash")
						case striker:
							total += f.attackImpact(foe, i, amount, "spark")
						case healer:
							total += f.healingImpact(i, i, amount, nil)
						}
					}
					if want := amount * (100 + rank*perRank); total != want {
						t.Fatalf("rank %d on 100 actions of %d gave %d, want %d", rank, amount, total, want)
					}
				}
				if role == striker {
					foe.HP = 7501
					if got := f.attackImpact(foe, i, 500, "spark"); got != 500+rank*10 {
						t.Fatalf("rank %d above 75%% health: %d", rank, got)
					}
					foe.HP = 7500
					if got := f.attackImpact(foe, i, 500, "spark"); got != 500 {
						t.Fatalf("opening bonus at 75%% health: %d", got)
					}
					foe.HP = foe.MaxHP
				}
			}
		})
	}
}

func trainToVeteranLevel(f *fieldSession, level int) {
	f.rules.Levels = slices.Clone(f.rules.Levels)
	for len(f.rules.Levels) < level {
		last := f.rules.Levels[len(f.rules.Levels)-1]
		f.rules.Levels = append(f.rules.Levels, last+1)
	}
	f.awardXP(f.rules.Levels[level-1])
}

func TestTalentClassCasts(t *testing.T) {
	for _, hero := range trainingCareers(fresh(t)) {
		t.Run(hero.ClassID, func(t *testing.T) {
			for _, level := range []int{15, 50, 60} {
				base := 0
				for rank := 0; rank <= 5; rank++ {
					f := marchingTrio(t)
					for _, h := range f.heroes {
						f.unlock(h.ID)
					}
					f.changeClass(hero.ID + ":" + hero.ClassID)
					f.swap(hero.ID)
					trainToVeteranLevel(f, level)
					i := f.roleIndex(f.roleOrder(hero.Role))
					if i < 0 || f.Lineup[i] != hero.ID || f.hero(hero.ID).ClassID != hero.ClassID || f.heroLevel(hero.ID) != level || !f.signatures() {
						t.Fatalf("expected level %d %s with party skill", level, hero.ClassID)
					}
					node, perRank := talentIndex(1, 0), 2
					if i == healer {
						node, perRank = talentIndex(0, 0), 1
					}
					target := &f.Foes[0]
					target.point = f.Members[i]
					target.Level, target.MaxHP = level, 1000000
					for range rank {
						trainNode(t, f, hero.ID, node)
					}
					total := 0
					for range 100 {
						target.HP = target.MaxHP
						switch i {
						case tank:
							f.castSlash(target)
						case striker:
							f.castSpark(target, level, false)
						case healer:
							f.Progress.HP[tank] = 1
							f.castMend(level, false)
							total += f.Progress.HP[tank] - 1
							continue
						}
						total += target.MaxHP - target.HP
					}
					if rank == 0 {
						base = total
					}
					if want := base * (100 + rank*perRank) / 100; total == 0 || total != want {
						t.Fatalf("level %d rank %d on base %d got %d, expected %d", level, rank, base, total, want)
					}
					if rank == 5 {
						t.Logf("level %d over 100 casts: %d to %d", level, base, total)
					}
				}
			}
		})
	}
}

func TestTalentVeteranPartyCasts(t *testing.T) {
	for _, level := range []int{10, 15, 50, 60} {
		var baseDamage, baseHeal int
		for rank := 0; rank <= 5; rank++ {
			f := marchingTrio(t)
			trainToVeteranLevel(f, level)
			for _, id := range f.Lineup {
				if got := f.heroLevel(id); got != level {
					t.Fatalf("%s expected level %d, got %d", id, level, got)
				}
			}
			for range rank {
				trainNode(t, f, f.Lineup[striker], talentIndex(1, 0))
				trainNode(t, f, f.Lineup[healer], talentIndex(0, 0))
			}
			target := &f.Foes[0]
			target.point = f.Members[striker]
			target.Level = level
			target.HP, target.MaxHP = 1000000, 1000000
			damage, healed := 0, 0
			for cast := range 100 {
				initial := target.MaxHP
				if cast%2 == 1 {
					initial = target.MaxHP * 4 / 5
				}
				target.HP = initial
				f.castSpark(target, level, false)
				damage += initial - target.HP
				f.Progress.HP[tank] = 1
				f.castMend(level, false)
				healed += f.Progress.HP[tank] - 1
			}

			if rank == 0 {
				baseDamage, baseHeal = damage, healed
			}
			t.Logf("level %d rank %d: 100 casts dealt %d and restored %d", level, rank, damage, healed)
			if want := baseDamage * (100 + 2*rank) / 100; damage == 0 || damage != want {
				t.Fatalf("expected %d damage, got %d", want, damage)
			}
			if want := baseHeal * (100 + rank) / 100; healed == 0 || healed != want {
				t.Fatalf("expected %d healing, got %d", want, healed)
			}
		}
	}
}

func TestTalentVeteranStrikes(t *testing.T) {
	previous := 0
	for _, level := range []int{10, 15, 50, 60} {
		strikes := func(ranks int) int {
			t.Helper()
			f := fresh(t)
			trainToVeteranLevel(f, level)
			if got := f.heroLevel("alden"); got != level {
				t.Fatalf("expected level %d, got %d", level, got)
			}
			for range ranks {
				trainNode(t, f, "alden", 2)
			}
			target := &f.Foes[0]
			target.point = f.Members[tank]
			target.Level = level
			target.HP, target.MaxHP = 100000, 100000
			for range 10 {
				f.castSlash(target)
			}
			return target.MaxHP - target.HP
		}
		base := strikes(0)
		if base <= previous {
			t.Fatalf("level %d: expected base damage to grow beyond %d, got %d", level, previous, base)
		}
		for rank := 1; rank <= 5; rank++ {
			trained := strikes(rank)
			want := base + (base*rank*2+50)/100
			t.Logf("level %d: ten casts %d, with Vanguard rank %d %d", level, base, rank, trained)
			if trained != want {
				t.Fatalf("level %d rank %d: expected %d damage with %d%% bonus, got %d", level, rank, want, rank*2, trained)
			}
		}
		previous = base
	}
}

func TestTalentFractionalRanks(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(5020)
	trainNode(t, f, "alden", 1)
	trainNode(t, f, "alden", 2)
	trainNode(t, f, "mira", 0)
	trainNode(t, f, "mira", 2)
	foe := &foeState{}
	foe.HP, foe.MaxHP = 10000, 10000
	attack, heal, received, mana := 0, 0, 0, 0
	for range 100 {
		before := partyFractions(f)
		prediction := f.strikeAmount(foe, tank, 7, "slash", false)
		preview := before
		restore := f.healingImpact(healer, tank, 7, &preview[healer])
		reduced := f.mitigate(tank, f.Progress.HP[tank], 7, true, false, &preview[tank])
		s := f.trainedValues(fieldSkill{ID: "mend", Owner: healer, Cost: 7})
		if partyFractions(f) != before {
			t.Fatal("a forecast spent a fractional bonus")
		}
		if prediction != f.attackImpact(foe, tank, 7, "slash") || restore != f.healingImpact(healer, tank, 7, nil) || reduced != f.mitigate(tank, f.Progress.HP[tank], 7, true, false, nil) {
			t.Fatal("impact disagrees with preview")
		}
		f.startCooldown(s)
		mana += s.Cost
		attack += prediction
		heal += restore
		received += reduced
	}
	if attack != 714 || heal != 707 || received != 693 || mana != 679 {
		t.Fatal(attack, heal, received, mana)
	}
}

func TestTalentAlternatePaths(t *testing.T) {
	for _, tree := range []int{1, 2} {
		f := fresh(t)
		f.awardXP(5020)
		train := func(local, count int) {
			for range count {
				trainNode(t, f, "alden", talentIndex(tree, local))
			}
		}
		train(0, 5)
		train(1, 3)
		if tree == 1 {
			train(2, 2)
		} else {
			train(4, 2)
			train(5, 1)
		}
		train(6, 2)
		train(12, 3)
		view := f.talentFrame("alden")
		if view.Choices[talentIndex(tree, 7)].Action == "" || (view.Choices[talentIndex(tree, 15)].Action != "") != (tree == 1) {
			t.Fatal("alternate prerequisites ignored", tree)
		}
		train(7, 1)
		if f.talentFrame("alden").Choices[talentIndex(tree, 15)].Action != "" {
			t.Fatal("exclusive path available after branch purchase")
		}
		if err := f.checkTraining(&f.expedition); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTalentHealingAtFullHealth(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(5020)
	trainNode(t, f, "mira", 0)
	f.Buffs["Ember"] = f.Elapsed + 60
	f.rest(&f.Progress)
	if f.talent(healer, "restore") <= 0 || f.baseHealing(healer, 2) <= 2 {
		t.Fatal("expected a healing bonus")
	}
	before := partyFractions(f)
	f.Recovery = 4
	f.fight(.1)
	if f.Recovery != 3 || partyFractions(f) != before {
		t.Fatalf("full-health recovery changed talent balance: %v -> %v", before, partyFractions(f))
	}
	f.Progress.HP[healer] = 1
	f.Attack[healer] = 20
	f.Recovery = 4
	f.fight(.1)
	if f.Progress.HP[healer] != 3 || partyFractions(f) != before {
		t.Fatalf("recovery should restore 2 HP without spending healing fractions, got %d", f.Progress.HP[healer]-1)
	}
	f.heal(healer, healer, 10)
	if f.Progress.HP[healer] <= 13 || partyFractions(f) == before {
		t.Fatal("direct healing lost its bonuses")
	}
}

func TestTalentGroupForecast(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(5020)
	trainNode(t, f, "mira", 0)
	f.Progress.HP = [enemyID]int{1, 1, 1}
	before := partyFractions(f)
	gain := f.projectMend(healer, false, "")
	if gain != f.projectMend(healer, false, "") || before != partyFractions(f) {
		t.Fatal("preview consumed a healing fraction")
	}
	f.castMend(f.heroLevel(f.Lineup[healer]), false)
	for i, amount := range gain {
		if amount == 0 || f.Progress.HP[i] != 1+amount {
			t.Fatalf("group forecast %v from one HP, landed HP %v", gain, f.Progress.HP)
		}
	}
}

func TestTalentBlastForecast(t *testing.T) {
	f := fresh(t)
	f.awardXP(5020)
	trainNode(t, f, "alden", 1)
	first, second := &f.Foes[1], &f.Foes[0]
	for i, e := range []*foeState{first, second} {
		e.Chasing = true
		f.markCast(e, "Sweep", .5+float64(i), 2, f.anchor())
	}
	base := f.incomingDamage(first, tank, f.announcedPower(first), true, false)
	f.talentDelta(tank, guardReduction, 49-base, .01, true)
	before, hp := partyFractions(f), f.Progress.HP[tank]
	m := f.frame(false).Party[tank]
	hits := f.impactWindow(tank, 0, 2, nil, 0)
	if before != partyFractions(f) {
		t.Fatal("preview consumed a guard fraction")
	}
	f.applyHit(first, tank, f.announcedPower(first), true, first.Cast, 0)
	if m.ImpactDamage != hp-f.Progress.HP[tank] {
		t.Fatal("incorrect initial warning", m.ImpactDamage, hp-f.Progress.HP[tank])
	}
	f.applyHit(second, tank, f.announcedPower(second), true, second.Cast, 0)
	if loss := hp - f.Progress.HP[tank]; loss != m.ImpactTotal || loss != hits.total {
		t.Fatalf("forecast %d, tactics %d, landed %d", m.ImpactTotal, hits.total, loss)
	}
}

func TestTalentResolveForecast(t *testing.T) {
	f := fresh(t)
	f.awardXP(5020)
	class := f.rules.Mastery.Trees.Classes[f.hero("alden").ClassID]
	class.tree = slices.Clone(class.tree)
	f.rules.Mastery.Trees.Classes[f.hero("alden").ClassID] = class
	class.tree[0].Kind = "resolve"
	class.tree[0].Value = float64(f.rules.Mastery.Trees.Ranks[f.rules.Mastery.Trees.positions[0].local]) * .04
	trainNode(t, f, "alden", 0)
	hp := (f.member(f.Progress, tank).MaxHP + 1) / 2
	f.Progress.HP[tank] = hp
	first, second := &f.Foes[1], &f.Foes[0]
	second.Level = 8
	for i, e := range []*foeState{first, second} {
		e.Chasing = true
		f.markCast(e, "Sweep", .5+float64(i), 2, f.anchor())
	}
	m := f.frame(false).Party[tank]
	unreduced := f.incomingDamage(second, tank, f.announcedPower(second), true, false)
	f.applyHit(first, tank, f.announcedPower(first), true, first.Cast, 0)
	f.applyHit(second, tank, f.announcedPower(second), true, second.Cast, 0)
	if f.Progress.HP[tank] <= 0 || m.ImpactTotal-m.ImpactDamage >= unreduced || hp-f.Progress.HP[tank] != m.ImpactTotal {
		t.Fatalf("from %d HP, forecast %d then %d before resolve, total %d, remaining %d", hp, m.ImpactDamage, unreduced, m.ImpactTotal, f.Progress.HP[tank])
	}
}

func TestTalentFractionalReload(t *testing.T) {
	f := fresh(t)
	f.awardXP(65)
	trainNode(t, f, "alden", 2)
	foe := &foeState{}
	foe.HP, foe.MaxHP = 10000, 10000
	path := filepath.Join(t.TempDir(), "fraction.json")
	total := 0
	for range 4 {
		total += f.attackImpact(foe, tank, 7, "slash")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		f = g
	}
	if total != 29 {
		t.Fatalf("four 7-damage hits with 2%% after reload dealt %d, want 29", total)
	}
}

func partyFractions(f *fieldSession) (balances [enemyID]talentFractions) {
	for i := range f.Progress.Size {
		balances[i] = f.talentBalance(i)
	}
	return balances
}

func TestTalentFractionOwnership(t *testing.T) {
	f := mentoringParty(t)
	f.awardXP(65)
	trainNode(t, f, "alden", 2)
	foe := &foeState{}
	foe.HP, foe.MaxHP = 10000, 10000
	for range 3 {
		f.attackImpact(foe, tank, 7, "slash")
	}
	f.swap("brin")
	if f.Lineup[tank] != "brin" || f.talentBalance(tank) != (talentFractions{}) {
		t.Fatal("replacement inherited the previous hero's damage")
	}
	f.swap("alden")
	f.changeClass("alden:chain")
	if f.hero("alden").Trait != "chain" || f.talentBalance(tank) != (talentFractions{}) {
		t.Fatal("bonus crossed careers")
	}
	f.changeClass("alden:cleave")
	if f.attackImpact(foe, tank, 7, "slash") != 8 {
		t.Fatal("returning hero lost the next strike bonus")
	}
	f.Gold = 100
	pulse(f, fieldCommand{Action: f.talentFrame("alden").Reset})
	if f.talentBalance(tank) != (talentFractions{}) || f.talentFrame("alden").Spent != 0 {
		t.Fatal("refund retained fractional progress")
	}
}

func TestTalentFractionValidation(t *testing.T) {
	f := fresh(t)
	track := f.Masteries["alden"]
	slot := f.rules.Mastery.Trees.Classes[f.hero("alden").Trait].Slot
	for _, invalid := range []int16{-5001, 5000} {
		track.Fractions[slot][strikeDamage] = invalid
		f.Masteries["alden"] = track
		if err := f.checkTraining(&f.expedition); err == nil {
			t.Fatal("accepted out of range remainder", invalid)
		}
	}
}

func TestTalentDrainScaling(t *testing.T) {
	for _, bonus := range []int{0, 6, 12, 24, 45} {
		for _, damage := range []int{30, 65, 300, 1500} {
			var balance talentFractions
			total := 0
			for range 300 {
				total += balance.apply(drainHealing, damage, (1+float64(bonus)/100)/3)
			}
			if want := damage * (100 + bonus); total != want {
				t.Fatalf("damage %d with %d%% extra drain restored %d, want %d", damage, bonus, total, want)
			}
		}
	}
}

func TestTalentFractionChannels(t *testing.T) {
	f := mentoringParty(t)
	f.awardXP(65)
	for i := range f.Progress.Size {
		for channel := range talentChannels {
			f.talentDelta(i, channel, 1, float64(1+int(channel)+int(talentChannels)*i)/64, true)
		}
	}
	before := partyFractions(f)
	path := filepath.Join(t.TempDir(), "channels.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if after := partyFractions(g); after != before {
		t.Fatalf("fractional balances changed on reload, got %v want %v", after, before)
	}
	for i := range g.Progress.Size {
		for channel := range talentChannels {
			if before[i][channel] == 0 {
				t.Fatal("missing fractional balance", i, channel)
			}
		}
	}
}

func TestTalentTempoCadence(t *testing.T) {
	for _, mode := range []string{"attack", "heal", "depletion"} {
		t.Run(mode, func(t *testing.T) {
			f := marchingTrio(t)
			f.awardXP(5020)
			trainNode(t, f, "mira", 5)
			_, e := startProfileFight(t, f)
			f.transferLeadership(healer)
			e.Timer, e.HP, e.MaxHP = 300, 100000, 100000
			f.Attack = [3]float64{300, 300, 0}
			_, _, _, haste, _ := f.memberBonuses(healer)
			speed := f.attackSpeed(healer, haste, false)
			if f.talent(healer, "tempo") <= 0 {
				t.Fatal("missing speed rank")
			}
			heals, attacks := 0, 0
			for tick := 0; tick < 1500; tick++ {
				if mode != "attack" {
					f.Progress.HP[tank] = 1
				}
				if mode == "heal" {
					f.Mana[healer] = fieldMaxMana
				}
				before, hp := f.Attack[healer], e.HP
				f.fight(combatStep)
				if f.Attack[healer] <= before {
					continue
				}
				ideal := (float64(heals)*3.2 + float64(attacks)*healerAttackInterval) / speed
				elapsed := float64(tick) * combatStep
				if elapsed < ideal-1e-8 || elapsed > ideal+combatStep+1e-8 {
					t.Fatalf("speed %g, action %d at %.3fs, expected %.3fs", speed, heals+attacks, elapsed, ideal)
				}
				switch {
				case e.HP < hp:
					if mode == "heal" || mode == "depletion" && f.Mana[healer] >= 7 {
						t.Fatalf("unexpected attack with %.2f mana", f.Mana[healer])
					}
					attacks++
				case mode != "attack" && f.Progress.HP[tank] > 1:
					heals++
				default:
					t.Fatal("action did not hit the target or heal the tank")
				}
			}
			if heals+attacks < 20 || mode == "depletion" && (heals == 0 || attacks == 0) {
				t.Fatalf("unexpected cadence sample: %d heals and %d attacks", heals, attacks)
			}
		})
	}
}

func TestDazeOverlap(t *testing.T) {
	for _, tc := range []struct {
		phase        int
		freeze, want float64
	}{{1, 2.8, 2.8}, {1, 0, 2}, {2, 1.12, 1.12}, {2, 0, .8}} {
		f, e := profileParty(t)
		e.Phase, e.Stun = tc.phase, tc.freeze
		f.resolveCast("interrupt", e)
		if e.Stun != tc.want {
			t.Errorf("phase %d, freeze %g: got %g, want %g", tc.phase, tc.freeze, e.Stun, tc.want)
		}
	}
}

func TestBulwarkTraining(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("brin")
	f.swap("brin")
	f.awardXP(5020)
	for _, node := range []int{0, 0, 0, 0, 0, 3, 3, 3, 3, 3, 5, 5, 5} {
		trainNode(t, f, "brin", talentIndex(2, node))
	}
	track := f.Masteries["brin"]
	track.Lessons[f.rules.Mastery.Trees.Classes["ward"].Slot] = 2
	f.Masteries["brin"] = track
	spell := f.trainedSkill(f.ability(f.tacticSkill("guard")))
	f.resolveCast("guard", nil)
	if !strings.Contains(spell.Description, "5.14s") || f.Shield != 5.14 {
		t.Fatalf("shield %gs, description %q", f.Shield, spell.Description)
	}
}

func TestDazeTraining(t *testing.T) {
	f := fresh(t)
	f.awardXP(5020)
	for _, node := range []int{0, 0, 0, 0, 0, 1, 1, 1, 2, 2, 6, 6} {
		trainNode(t, f, "alden", talentIndex(0, node))
	}
	for _, row := range f.abilityRoadmap("alden") {
		if row.ID != "interrupt" {
			continue
		}
		if !strings.Contains(row.Detail, "2.24s, or 0.8s") {
			t.Fatal(row.Detail)
		}
		for phase, want := range map[int]float64{1: 2.24, 2: .8} {
			e := &foeState{}
			e.Phase, e.HP, e.MaxHP = phase, 100, 100
			f.resolveCast("interrupt", e)
			if e.Stun != want {
				t.Fatalf("phase %d got %g, want %g", phase, e.Stun, want)
			}
		}
		return
	}
	t.Fatal("missing Daze")
}

func TestTalentFollowUpScaling(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(5020)
	for range 5 {
		trainNode(t, f, "rook", talentIndex(1, 0))
	}
	e := &f.Foes[0]
	f.warp(e.point)
	e.Chasing = true
	e.MaxHP, e.HP = 5000, 5000
	p := f.profilePair(striker).Normal
	p.Damage, p.Avoid, p.Threat = true, true, 80
	e.Threat[tank] = 100 - tankThreat
	e.Threat[striker] = 68
	before := f.talentBalance(striker)
	if f.allowFollowUp(striker, &p, e, 12) || before != f.talentBalance(striker) {
		t.Fatal("opening hit must exceed the threat budget without spending the bonus")
	}
	e.Threat[striker] = 67
	if !f.allowFollowUp(striker, &p, e, 12) {
		t.Fatal("safe opening hit blocked")
	}
	for _, base := range []int{12, 100, 500} {
		total := 0
		for range 10 {
			startHP := e.MaxHP*3/4 + 1
			e.HP = startHP
			damage, threat := f.projectAttack(striker, e, base, "link")
			initial := e.Threat[striker]
			f.hit(e, striker, base, "link")
			if startHP-e.HP != damage || e.Threat[striker]-initial != threat {
				t.Fatal("follow-up preview diverged from impact", damage, threat)
			}
			total += damage
		}
		if total != 11*base {
			t.Fatalf("ten opening follow-ups at %d gave %d", base, total)
		}
		hp := e.MaxHP * 3 / 4
		e.HP = hp
		f.hit(e, striker, base, "link")
		if hp-e.HP != base {
			t.Fatal("opening bonus persisted at 75% health")
		}
	}
}

func TestTalentOpeningAndExecution(t *testing.T) {
	f := fresh(t)
	f.awardXP(f.rules.Levels[len(f.rules.Levels)-1])
	for _, path := range [][2]int{{2, 12}, {1, 0}, {1, 3}, {1, 5}} {
		for range 5 {
			trainNode(t, f, "alden", talentIndex(path[0], path[1]))
		}
	}
	for _, check := range []struct{ hp, bonus int }{{300, 50}, {299, 50}, {201, 50}, {200, 0}, {101, 0}, {100, 75}, {1, 75}} {
		foe := &foeState{}
		foe.HP, foe.MaxHP = check.hp, 300
		for _, base := range []int{7, 65, 500} {
			total := 0
			for range 40 {
				forecast := f.strikeAmount(foe, 0, base, "attack", false)
				hit := f.attackImpact(foe, 0, base, "attack")
				if forecast != hit {
					t.Fatalf("HP %d: forecast %d, dealt %d", check.hp, forecast, hit)
				}
				total += hit
			}
			if want := base * 40 * (1000 + check.bonus) / 1000; total != want {
				t.Fatalf("HP %d, base %d: got %d, want %d", check.hp, base, total, want)
			}
		}
	}
}

func TestTalentGroupHealingSkipsHealthyAllies(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(5020)
	trainNode(t, f, "mira", 0)
	level := f.heroLevel(f.Lineup[healer])
	f.rest(&f.Progress)
	before := partyFractions(f)
	f.castMend(level, false)
	if after := partyFractions(f); after != before {
		t.Errorf("a group heal with no injuries spent healing fractions: %v -> %v", before, after)
	}
	for _, target := range []int{healer, tank, striker} {
		f.rest(&f.Progress)
		f.Progress.HP[target] = 1
		amounts := f.mendAmounts(healer, level, true, false)
		expected := f.talentBalance(healer)
		direct := f.healValue(healer, target, amounts[target], &expected)
		want := min(direct, f.member(f.Progress, target).MaxHP-1)
		before = partyFractions(f)
		projected := f.projectMend(healer, false, "")
		if projected[target] != want || before != partyFractions(f) {
			t.Errorf("slot %d: expected %d, projected %v", target, want, projected)
		}
		f.castMend(level, false)
		if got := f.Progress.HP[target] - 1; got != want || f.talentBalance(healer) != expected {
			t.Errorf("slot %d: restored %d, want %d, balance %v, want %v", target, got, want, f.talentBalance(healer), expected)
		}
	}
}

func TestTalentRecoveryThreat(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(5020)
	for range 5 {
		trainNode(t, f, "rook", talentIndex(1, 0))
	}
	e := &f.Foes[0]
	f.warp(e.point)
	e.Chasing = true
	e.MaxHP, e.HP = 5000, 5000
	p := f.profilePair(striker).Normal
	p.Damage, p.Avoid, p.Threat = true, true, 80
	e.Threat[tank] = 100 - tankThreat
	e.Threat[striker] = 69
	f.Afterlife = &fieldRecovery{Stage: "weak", Remaining: 30}
	before := f.talentBalance(striker)
	damage, threat := f.projectAttack(striker, e, 12, "link")
	if damage != 11 || threat != 11 || !f.allowFollowUp(striker, &p, e, 12) {
		t.Fatalf("expected safe hit at 80%%, projected %d damage and %g threat", damage, threat)
	}
	e.Threat[striker]++
	if f.allowFollowUp(striker, &p, e, 12) || before != f.talentBalance(striker) {
		t.Fatal("unsafe follow-up or preview spent a fractional bonus")
	}
	e.Threat[striker]--
	f.hit(e, striker, 12, "link")
	if e.MaxHP-e.HP != damage || e.Threat[striker] != 80 {
		t.Fatal("recovery hit diverged from prediction", e.HP, e.Threat)
	}
	f.Afterlife = nil
	e.Threat[striker] = 69
	if f.allowFollowUp(striker, &p, e, 12) {
		t.Fatal("weakness persisted after recovery")
	}
}

func TestTalentWeaknessScaling(t *testing.T) {
	for _, base := range []int{7, 12, 37, 112} {
		f := marchingTrio(t)
		f.awardXP(5020)
		for range 5 {
			trainNode(t, f, "rook", talentIndex(1, 0))
		}
		e := &f.Foes[0]
		e.MaxHP, e.HP = 100000, 100000
		f.Afterlife = &fieldRecovery{Stage: "weak", Remaining: 30}
		rate := f.talent(striker, "ambush")
		if rate <= 0 {
			t.Fatal("missing ambush bonus")
		}
		for range 100 {
			before := f.talentBalance(striker)
			damage, threat := f.projectAttack(striker, e, base, "link")
			if before != f.talentBalance(striker) {
				t.Fatal("projection spent the next bonus")
			}
			hp, aggro := e.HP, e.Threat[striker]
			f.hit(e, striker, base, "link")
			if hp-e.HP != damage || e.Threat[striker] != aggro+threat {
				t.Fatal("weakness forecast diverged from combat")
			}
		}
		untrained := 100 * f.damageAfterWeakness(base, 0)
		want := untrained + int(math.Round(float64(untrained)*rate))
		if got := e.MaxHP - e.HP; got != want {
			t.Errorf("base %d, bonus %g%% on %d damage: got %d, want %d", base, rate*100, untrained, got, want)
		}
	}
}

func TestTalentWoundedHealing(t *testing.T) {
	f := marchingTrio(t)
	trainToVeteranLevel(f, 15)
	for range 5 {
		trainNode(t, f, "mira", 0)
	}
	if rate := f.talent(healer, "restore"); rate != .05 {
		t.Fatalf("Gentle hands gave %g", rate)
	}
	raw := 11 - f.baseHealing(healer, 0)
	id := f.Lineup[tank]
	for _, test := range []struct {
		deep bool
		want int
	}{{false, 840}, {true, 420}} {
		f.Cooldowns["wound:"+id] = 10
		if test.deep {
			f.Cooldowns["deep:"+id] = 10
		}
		total := 0
		for range 100 {
			f.Progress.HP[tank] = 1
			before := partyFractions(f)
			preview := f.projectHealing(healer, [enemyID]int{tank: raw}, 0)
			if before != partyFractions(f) {
				t.Fatal("forecast spent a healing bonus")
			}
			f.heal(healer, tank, raw)
			if f.Progress.HP != preview.HP {
				t.Fatalf("forecast %v, actual %v", preview.HP, f.Progress.HP)
			}
			total += f.Progress.HP[tank] - 1
		}
		if total != test.want {
			t.Errorf("deep wound %t restored %d, want %d", test.deep, total, test.want)
		}
	}
}
