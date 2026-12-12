package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoggingWorkshop(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.Gold = 80
	f.warp(f.place("market").point)
	f.commerce("buy:apple")
	if f.count("apple") == 0 || f.count("deadfall") != 0 || f.Trades["Logging"] != 0 {
		t.Fatal("bought fruit contributed to logging")
	}
	for _, id := range []string{"apple", "moss", "iron"} {
		f.warp(f.place(id).point)
		use(t, f, id)
	}
	if f.count("deadfall") != 2 || f.Trades["Logging"] != 2 || len(f.Samples["Logging"]) != 2 {
		t.Fatal("expected two gathering trades per woodland site", f.Goods, f.Trades)
	}
	f.warp(f.place("bench").point)
	f.commerce("make:sawstrip")
	pulse(f, fieldCommand{Action: "prepare:Logging:pack"})
	if f.count("sawstrip") != 0 || !f.Prepared["Logging"] || f.count("deadfall") != 1 {
		t.Fatal("saw strip not prepared")
	}
	path := filepath.Join(t.TempDir(), "sawmill.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	g.Foes = nil
	g.warp(g.place("redcap").point)
	use(t, g, "redcap")
	if g.count("heartwood") != 1 || g.count("pitch") != 2 || g.count("deadfall") != 2 || g.Prepared["Logging"] || len(g.Samples["Logging"]) != 0 {
		t.Fatal("prepared discovery after reload", g.Goods, g.Samples)
	}
	use(t, g, "redcap")
	if g.count("deadfall") != 2 || g.count("pitch") != 2 {
		t.Fatal("depleted site repeated its reward")
	}
	g.warp(g.place("bench").point)
	g.commerce("make:split_plank")
	g.commerce("make:project_logging")
	if !g.completedProject(g.economy.Projects["Logging"]) || g.count("plank") != 0 || g.count("heartwood") != 0 || len(g.Equipment) != 1 {
		t.Fatal("project failed", g.Progress.Message)
	}
	g.Trades["Logging"] = 10
	for _, id := range []string{"moss", "apple"} {
		g.Elapsed = max(g.Elapsed, g.Refill[id])
		g.warp(g.place(id).point)
		use(t, g, id)
	}
	if g.count("pitch") != 3 || g.count("heartwood") != 1 || g.count("deadfall") != 4 {
		t.Fatal("project or specialty missing", g.Goods)
	}
	g.warp(g.place("bench").point)
	g.commerce("make:coat_plank")
	if g.count("pitch") != 2 || g.Buffs["Resin coat"] <= g.Elapsed {
		t.Fatal("no resin coat")
	}
}

func TestLoggingSharedSites(t *testing.T) {
	f := fresh(t)
	var guide struct {
		Notes map[string]materialNote `json:"material_notes"`
	}
	if err := json.Unmarshal(f.raw, &guide); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.tradeSummary("Logging"), "Fallen timber") {
		t.Fatal(f.tradeSummary("Logging"))
	}
	for _, item := range f.economy.Specialties["Logging"].Sources {
		note := guide.Notes[item]
		if note.Plate == "" || note.Also != "Logging" || note.Trade == "Logging" {
			t.Fatal("missing dual field plate", item, note)
		}
	}
	f.Trades["Logging"] = 1
	f.surveyCommand("all:on")
	f.surveyCommand("Farming:off")
	if f.frame(false).SurveyIcons["apple"] != "timber" {
		t.Fatal("hidden primary trade hid the second trade")
	}
	f.surveyCommand("Logging:off")
	if f.frame(false).SurveyIcons["apple"] != "" {
		t.Fatal("muted trade still visible")
	}
	if f.checkWoodlot() != nil {
		t.Fatal("valid woodlot rejected")
	}
	f.economy.Woodlot.Yield = "unknown"
	if f.checkWoodlot() == nil {
		t.Fatal("accepted unknown woodlot output")
	}
}
