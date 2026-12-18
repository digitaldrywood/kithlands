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

func TestWoodlandGatherPrompts(t *testing.T) {
	for _, tc := range []struct {
		trade, site, preview string
		crop, wood           int
	}{
		{"Logging", "moss", "Fallen timber ×2", 0, 2},
		{"Herbalism", "redcap", "Coppercap ×1", 1, 0},
		{"Leatherworking", "redcap", "Coppercap ×1\nFallen timber ×2", 1, 2},
		{"Logging", "apple", "Russet apple ×1\nFallen timber ×2", 1, 2},
	} {
		t.Run(tc.trade+"/"+tc.site, func(t *testing.T) {
			f := fresh(t)
			f.Foes = nil
			f.unlock("rook")
			f.openSchool()
			f.Studies["rook"] = heroStudy{Primaries: []string{tc.trade}, Practice: map[string]int{"Logging": 10}}
			f.warp(f.place(tc.site).point)
			prompt := func() fieldOption {
				t.Helper()
				for _, o := range f.frame(false).Nearby {
					if o.ID == tc.site {
						return o
					}
				}
				t.Fatal("missing harvest action")
				return fieldOption{}
			}
			if tc.site != "apple" {
				o := prompt()
				if o.Helper == nil || o.Helper.Hero != "rook" || o.Helper.Harvest != tc.preview || o.MissingTrade != o.Helper.Trade {
					t.Fatal("incorrect handoff", o, o.Helper)
				}
				f.Progress.HP[1] = 0
				if prompt().Helper != nil {
					t.Fatal("offered fallen specialist")
				}
				f.rest(&f.Progress)
			}
			f.Leader = 1
			if got := prompt(); got.Label != tc.preview || got.MissingTrade != "" {
				t.Fatal("wrong harvest preview", got)
			}
			before := f.count(tc.site)
			v := pulse(f, fieldCommand{Action: "use:" + tc.site})
			if v.Cast != strings.ReplaceAll(tc.preview, "\n", " + ") {
				t.Fatal("wrong progress label", v.Cast)
			}
			for range 30 {
				if f.gathering == "" {
					break
				}
				pulse(f, fieldCommand{})
			}
			if f.count(tc.site)-before != tc.crop || f.count("deadfall") != tc.wood {
				t.Fatal("harvest disagrees with prompt", f.Goods)
			}
		})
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

func TestLoggingRecipeTracking(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.openSchool()
	pulse(f, fieldCommand{Action: "trade:learn:Logging"})
	pulse(f, fieldCommand{Action: "trade:learn:Blacksmithing"})
	var guide struct {
		Notes map[string]materialNote `json:"material_notes"`
	}
	if err := json.Unmarshal(f.raw, &guide); err != nil {
		t.Fatal(err)
	}
	timber := guide.Notes["deadfall"]
	if timber.Trade != "Logging" || timber.Plate != "" || !strings.Contains(timber.Hint, timber.Trade) || !strings.Contains(timber.Hint, f.material("deadfall").Description) {
		t.Fatal("missing timber trade or gathering instructions", timber)
	}
	v := pulse(f, fieldCommand{Action: "survey:" + timber.Trade + ":track"})
	for _, item := range []string{"moss", "redcap"} {
		note := guide.Notes[item]
		if note.Trade != "Herbalism" || note.Also != timber.Trade || v.SurveyIcons[note.Plate] != "timber" {
			t.Fatal("missing shared logging site", note, v.SurveyIcons)
		}
		f.warp(f.place(note.Plate).point)
		use(t, f, note.Plate)
		if f.count(item) != 0 || f.Refill[note.Plate] <= f.Elapsed {
			t.Fatal("expected a timber-only harvest", item, f.Goods)
		}
	}
	f.warp(f.place("bench").point)
	f.commerce("make:split_plank")
	if f.count("plank") != 1 || f.count("deadfall") != 0 {
		t.Fatal("tracked timber did not produce a plank", f.Goods)
	}
}
