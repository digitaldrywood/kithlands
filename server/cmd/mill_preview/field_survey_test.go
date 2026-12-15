package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSurveyPerCompany(t *testing.T) {
	f := fresh(t)
	first := f.frame(false)
	if first.Survey || len(first.SurveyFilters) != 5 || len(first.SurveyIcons) > 0 {
		t.Fatal("nonempty legacy preferences", first.surveyView)
	}
	for _, cmd := range []string{"survey:Mining:off", "survey:Craft:off", "survey:all:maybe", "survey:Farming:unknown"} {
		pulse(f, fieldCommand{Action: cmd})
	}
	if f.Survey || len(f.MutedTrades) != 0 {
		t.Fatal("accepted unknown or unlearned switches")
	}
	use(t, f, "mint")
	pulse(f, fieldCommand{Action: "survey:all:on"})
	before := f.frame(false)
	if before.SurveyIcons["well"] != "herb" || before.SurveyIcons["apple"] != "crop" || before.SurveyIcons["iron"] != "" {
		t.Fatal(before.SurveyIcons)
	}
	pulse(f, fieldCommand{Action: "survey:Farming:off"})
	if slices.Contains(f.frame(false).Trackable, "apple") || len(before.MutedTrades) != 0 {
		t.Fatal("filter ignored or prior frame mutated")
	}
	f.warp(f.place("well").point)
	pulse(f, fieldCommand{Action: "use:well"})
	pulse(f, fieldCommand{Action: "survey:all:off"})
	if f.gathering != "well" {
		t.Fatal("preference change stopped gathering")
	}
	waitFor(t, f, func() bool { return f.gathering == "" })
	if f.Survey || len(f.MutedTrades) != 1 {
		t.Fatal("overlay switch lost filters")
	}
	pulse(f, fieldCommand{Action: "survey:all:on"})
	save := filepath.Join(t.TempDir(), "company.json")
	if err := f.save(save); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	v := loaded.frame(false)
	if !v.Survey || v.SurveyIcons["apple"] != "" || v.SurveyIcons["well"] != "" || v.SurveyIcons["moss"] != "herb" {
		t.Fatal("lost settings or depleted node visible", v.surveyView)
	}
	other := fresh(t)
	if other.Survey || len(other.MutedTrades) > 0 || !slices.Contains(other.frame(false).Trackable, "apple") {
		t.Fatal("settings leaked into new company")
	}
	pulse(loaded, fieldCommand{Action: "survey:Farming:on"})
	if loaded.frame(false).SurveyIcons["apple"] != "crop" {
		t.Fatal("did not restore farming")
	}
}

func TestTrackingFollowsControlledHero(t *testing.T) {
	f := fresh(t)
	f.unlock("kest")
	f.openSchool()
	f.schoolAction("learn:Alchemy")
	f.Survey = true
	leader := f.frame(false)
	if leader.CanTrackEnemies || leader.SurveyIcons["mint"] != "herb" || len(leader.AnimalTracks) != 0 {
		t.Fatal("expected only the leader's gathering and ancestry", leader.surveyView)
	}
	hunter := slices.Index(f.Lineup[:f.Progress.Size], "kest")
	v := pulse(f, fieldCommand{Leader: &hunter})
	if !v.CanTrackEnemies || len(v.AnimalTracks) == 0 || v.SurveyIcons["mint"] != "" {
		t.Fatal("hunter borrowed another hero's herbalism", v.surveyView)
	}
	for _, foe := range v.Enemies {
		model := foe.Model
		if model == "" {
			model = foe.Kind
		}
		want := foe.HP > 0 && slices.Contains(f.rules.Tracking.Animals, model)
		if slices.Contains(v.AnimalTracks, foe.ID) != want {
			t.Fatalf("wrong animal marker for %s (%s)", foe.ID, model)
		}
	}
	f.surveyCommand("Herbalism:off")
	if slices.Contains(f.MutedTrades, "Herbalism") {
		t.Fatal("unqualified filter order")
	}
	first := 0
	v = pulse(f, fieldCommand{Leader: &first})
	if v.SurveyIcons["mint"] != "herb" || v.CanTrackEnemies || len(v.AnimalTracks) > 0 {
		t.Fatal("stale filters after returning to the herbalist")
	}
}

func TestSurveyMoonfen(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, "")
	if err != nil {
		t.Fatal(err)
	}
	pulse(f, fieldCommand{Action: "create:oren:bloom"})
	pulse(f, fieldCommand{Action: "trade:learn:Alchemy"})
	branch := branchNode("oren")
	survey := pulse(f, fieldCommand{Action: "survey:all:on"})
	if !f.hasProfession("Herbalism") || survey.SurveyIcons[branch] != "herb" {
		t.Fatal(survey.Message, survey.surveyView)
	}
	for _, site := range survey.Trackable {
		if site != branch && site != hollowNode("oren") {
			t.Fatal("foreign survey", site)
		}
	}
	hint := func() string {
		for _, filter := range f.frame(false).SurveyFilters {
			if filter.Name == "Herbalism" {
				return filter.Hint
			}
		}
		return ""
	}
	if !strings.Contains(hint(), "Fallen Bough") {
		t.Fatal(hint())
	}
	pulse(f, fieldCommand{Action: "survey:Herbalism:off"})
	if hint() != "" || slices.Contains(f.frame(false).Trackable, branch) {
		t.Fatal("muted lane still visible")
	}
	pulse(f, fieldCommand{Action: "survey:Herbalism:on"})
	hp := f.Progress.HP[0]
	use(t, f, branch)
	if !f.near(f.place(branch)) || f.Progress.HP[0] != hp {
		t.Fatal("unsafe approach", f.anchor(), f.Progress.HP)
	}
	if f.count("blossom") == 0 || !strings.Contains(hint(), "Regrowing") || slices.Contains(f.frame(false).Trackable, branch) {
		t.Fatal(f.anchor(), f.Progress.Message, hint())
	}

	frame := pulse(f, fieldCommand{Action: "trade:learn:Blacksmithing"})
	for _, filter := range frame.SurveyFilters {
		if filter.Name == "Mining" && strings.Contains(filter.Hint, "No local sites") {
			return
		}
	}
	t.Fatal(frame.SurveyFilters)
}

func TestSurveyTrack(t *testing.T) {
	f := fresh(t)
	use(t, f, "mint")
	pulse(f, fieldCommand{Action: "survey:Herbalism:off"})
	before := pulse(f, fieldCommand{Action: "survey:Farming:off"})
	for _, action := range []string{"all:track", "Mining:track", "Unknown:track", "Herbalism:track:off"} {
		v := pulse(f, fieldCommand{Action: "survey:" + action})
		if v.Survey || !slices.Equal(v.MutedTrades, []string{"Herbalism", "Farming"}) {
			t.Fatal("invalid tracking request changed preferences", action, v.surveyPrefs)
		}
	}
	f.dirty = false
	v := pulse(f, fieldCommand{Action: "survey:Herbalism:track"})
	if !v.Survey || !f.dirty || v.SurveyIcons["well"] != "herb" || v.SurveyIcons["apple"] != "" || !slices.Equal(v.MutedTrades, []string{"Farming"}) {
		t.Fatal("expected immediate herb tracking only", v.surveyPrefs, v.SurveyIcons)
	}
	if before.Survey || !slices.Equal(before.MutedTrades, []string{"Herbalism", "Farming"}) {
		t.Fatal("tracking rewrote an earlier frame")
	}
	save := filepath.Join(t.TempDir(), "company.json")
	if err := f.save(save); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	v = loaded.frame(false)
	if !v.Survey || v.SurveyIcons["well"] != "herb" || !slices.Equal(v.MutedTrades, []string{"Farming"}) {
		t.Fatal("tracking lost on reload", v.surveyPrefs)
	}
	loaded.dirty = false
	loaded.surveyCommand("Herbalism:track")
	if loaded.dirty {
		t.Fatal("repeated request triggered a save")
	}
	loaded.surveyCommand("all:off")
	loaded.dirty = false
	loaded.surveyCommand("Herbalism:track")
	if !loaded.Survey || !loaded.dirty || !slices.Equal(loaded.MutedTrades, []string{"Farming"}) {
		t.Fatal("already unmuted trade did not restore the overlay")
	}
}
