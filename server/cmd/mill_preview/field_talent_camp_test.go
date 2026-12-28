package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestTalentMixedCamp(t *testing.T) {
	source := marchingTrio(t)
	source.unlock("brin")
	source.awardXP(source.rules.Levels[14] + 2301)
	source.Gold = 60
	for _, id := range source.Lineup {
		for n := range 7 {
			takeJourneyPoint(t, source, id, 0, n)
		}
	}
	legacy := filepath.Join(t.TempDir(), "legacy.json")
	path := filepath.Join(t.TempDir(), "band.json")
	if err := source.save(legacy); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(legacy)
	if err != nil {
		t.Fatal(err)
	}
	oldAction := source.talentFrame("alden").Reset
	proposeTwenty(t, source)
	g := testGame(t)
	g.talentBand = &source.rules.Mastery.Trees
	load := func(file string) *fieldSession {
		t.Helper()
		f, err := g.newField(fieldShared, file)
		if err != nil {
			t.Fatal(err)
		}
		if f.TalentPlan == nil || f.level() != 15 || f.Progress.XP != 7321 {
			t.Fatal("lost activation, cap or overflow")
		}
		return f
	}
	f := load(legacy)
	var v fieldFrame
	send := func(action string) { v = pulse(f, fieldCommand{Action: action}) }
	leader := func(i int) {
		v = pulse(f, fieldCommand{Leader: &i})
		if f.Leader != i {
			t.Fatal("failed handoff", i, f.Leader)
		}
	}
	view := func(id string) *talentView {
		t.Helper()
		i := slices.IndexFunc(v.Roster, func(h fieldHero) bool { return h.ID == id })
		if i < 0 {
			t.Fatal("missing roster", id)
		}
		return v.Roster[i].Talents
	}
	fixture := make(map[string]*talentView)
	panel := func(id, mode string) *talentCampView {
		t.Helper()
		if view(id) == nil || view(id).Conversion == nil || view(id).Conversion.Open == "" {
			t.Fatal("no camp action", id, mode)
		}
		fixture[mode+"_open"] = view(id)
		send(view(id).Conversion.Open)
		fixture[mode] = view(id)
		p := view(id).Conversion
		if p == nil || p.Mode != mode || p.Confirm == "" || p.Cancel == "" || p.Before == nil || p.After == nil || p.After.Reset != "" || p.After.Choices[0].Action != "" {
			t.Fatal("invalid preview", id, mode)
		}
		return p
	}
	send("")
	if view("alden").Spent != 7 || view("brin") != nil || view("mira").MaxPoints != 51 {
		t.Fatal("legacy snapshot")
	}
	p := panel("alden", "rebuild")
	if p.Before.Spent != 7 || p.After.Available != 6 || p.After.TechniqueRank != 0 {
		t.Fatal("wrong preview")
	}
	send(p.Cancel)
	send(p.Confirm)
	if view("alden").Spent != 7 {
		t.Fatal("cancel accepted stale confirmation")
	}
	p = panel("alden", "rebuild")
	leader(1)
	leader(0)
	send(p.Confirm)
	if view("alden").Spent != 7 {
		t.Fatal("confirmation survived handoff")
	}
	p = panel("alden", "rebuild")
	send("swap:brin")
	if view("alden") != nil || view("brin") == nil {
		t.Fatal("reserve swap")
	}
	send("swap:alden")
	send(p.Confirm)
	if view("alden").Spent != 7 {
		t.Fatal("confirmation survived reserve swap")
	}
	send(panel("alden", "rebuild").Confirm)
	send(oldAction)
	if view("alden").Available != 6 || view("rook").Spent != 7 || f.Gold != 60 {
		t.Fatal("mixed schedules or stale action")
	}
	checkMixed := func() {
		t.Helper()
		for i, id := range f.Lineup {
			want := 3
			if id == "alden" {
				want = 0
			}
			if _, rank := f.activeTechnique(i); rank != want {
				t.Fatal("wrong technique", id, rank, want)
			}
			v = pulse(f, fieldCommand{Roadmap: id})
			points, techniques := 0, 0
			for _, m := range view(id).Roadmap {
				switch m.Kind {
				case "talent":
					points++
				case "technique":
					techniques++
				}
			}
			if points != view(id).MaxPoints || techniques != want || view(id).TechniqueRank != want {
				t.Fatal("roadmap mismatch", id, points, techniques)
			}
		}
	}
	checkMixed()
	leader(2)
	checkMixed()
	leader(0)
	send(view("alden").Choices[0].Action)
	reset := view("alden").Reset
	if reset == "" {
		t.Fatal("missing normal reset")
	}
	send(reset)
	send(reset)
	if f.Gold != 59 || view("alden").ResetCost != 5 {
		t.Fatal("fee replay")
	}
	send("swap:brin")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	if _, err := testGame(t).newField(fieldShared, path); err == nil {
		t.Fatal("production accepted opt-in save")
	}
	f = load(path)
	send("swap:alden")
	checkMixed()
	send(panel("alden", "restore").Confirm)
	if view("alden").Spent != 7 || view("alden").ResetCost != 5 {
		t.Fatal("rollback lost allocation or fee")
	}
	if err := f.writeSave(path, func(string, string) error { return errors.New("simulated interrupted publish") }); err == nil {
		t.Fatal("write unexpectedly succeeded")
	}
	f = load(path)
	send("swap:alden")
	if view("alden").Spent != 0 || view("alden").ResetCost != 5 {
		t.Fatal("interruption replaced published save")
	}
	send(panel("alden", "restore").Confirm)
	send(panel("alden", "resume").Confirm)
	if view("alden").Conversion != nil || view("alden").Spent != 0 || f.Gold != 59 {
		t.Fatal("closed decision replayable")
	}
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	f = load(path)
	send("")
	if view("alden").Conversion != nil {
		t.Fatal("reopened free reset after reload")
	}
	if dest := os.Getenv("KITHLANDS_CAMP_FIXTURE"); dest != "" {
		fixture["trial"] = view("alden")
		out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			t.Fatal(err)
		}
		defer out.Close()
		if err := json.NewEncoder(out).Encode(fixture); err != nil {
			t.Fatal(err)
		}
	}
	f.rules.Levels = source.rules.Levels
	f.TalentPlan.OpenThrough = 20
	send("")
	for n := range 7 {
		send(view("alden").Choices[journeyTalentNode(0, n)].Action)
	}
	send(view("alden").Techniques[0].Action)
	if view("alden").Spent != 7 || view("alden").TechniqueRank != 1 || view("rook").TechniqueRank != 3 {
		t.Fatal("did not unlock mixed techniques")
	}
	f.warp(point{})
	f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, nil)
	f.Foes = f.Foes[:3]
	for i := range f.Foes {
		e := &f.Foes[i]
		e.point = point{X: 1, Z: float64(i)}
		e.HP, e.MaxHP, e.Chasing, e.Returning = 1000, 2400, true, false
		e.Remaining = 2
		f.Progress.HP[i] = 1
	}
	f.Shield = 4
	f.Mana = [3]float64{33, 45, 60}
	for _, n := range []string{"interrupt", "spark", "mend", "guard"} {
		f.Cooldowns[n] = 5
	}
	for i, skill := range []string{"slash", "spark", "mend"} {
		technique, rank := f.activeTechnique(i)
		if rank != []int{1, 3, 3}[i] || f.startTechnique(skill, &f.Foes[0], false).value != technique.Power[rank-1] {
			t.Fatal("wrong actor values", skill, rank)
		}
		f.events = nil
		f.resolveCast(skill, &f.Foes[0])
		if !slices.ContainsFunc(f.events, func(e fieldEvent) bool { return e.Kind == "technique" && e.Label == technique.Name }) {
			t.Fatal("missing technique", skill, f.events)
		}
	}
	after, err := os.ReadFile(legacy)
	if err != nil || !slices.Equal(before, after) {
		t.Fatal("modified legacy save")
	}
}
