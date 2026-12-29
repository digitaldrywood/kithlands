package main

import (
	"encoding/json"
	"os"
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

func TestPilotKeelbird(t *testing.T) {
	source := os.Getenv("KITHLANDS_KEEL_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_KEEL_REPLAY to the kitchen checkpoint from TestPilotWatchMeal")
	}
	path := restSaveCopy(t, source)
	c := restReplay(t, path)
	p := &pilgrimage{campaign: c, path: path}
	proof := func(label string) {
		t.Helper()
		p.checkpoint(label)
		if root := os.Getenv("KITHLANDS_KEEL_PROOF"); root != "" {
			if err := p.f.save(filepath.Join(root, label+".json")); err != nil {
				t.Fatal(err)
			}
		}
	}
	hero := p.f.Lineup[0]
	p.turn("make:watch_pie")
	p.visit("camp")
	start, gold := p.f.Elapsed, p.f.Gold
	pilotLogging(c)
	t.Logf("KEEL skill %d timber %d heartwood %d", p.f.tradeXP("Logging"), p.f.count("deadfall"), p.f.count("heartwood"))
	l, q := pilotDiscovery(t, p, "sawstrip", 0, proof)
	if p.f.hasProfession("Herbalism") || p.f.count("moss") != 0 {
		p.fail("logging gave herb")
	}
	r := l.unlock
	for _, id := range []string{"apple", "redcap", "moss_east"} {
		if p.f.stocked(r) {
			break
		}
		if p.f.Refill[id] <= p.f.Elapsed {
			p.visit(id)
		}
	}
	p.visit(q.To)
	proof("bench")
	before := p.f.gearBonus(hero)
	old := len(p.f.Equipment)
	p.turn("make:" + r.ID)
	if len(p.f.Equipment) != old+1 {
		p.fail("no pendant")
	}
	pendant := p.f.Equipment[old]
	if pendant.Slot != "neck" || !strings.HasPrefix(pendant.Name, r.Name) || p.f.proficiency(p.f.hero(hero), pendant) != "" {
		p.fail("wrong fit")
	}
	t.Logf("KEEL %.1fs %d→%d gold %s %s L%d", p.f.Elapsed-start, gold, p.f.Gold, pendant.Name, pendant.Rarity, pendant.Level)
	proof("carved")
	p.visit("camp")
	pilotEnchant(c, 1)
	p.route("market", "buy:iron", "buy:sage", "bench", "make:guild_ironink")
	seal, order := pilotDiscovery(t, p, "guild_ironink", 0, func(label string) { proof("seal-" + label) })
	p.visit(order.To)
	p.turn("make:" + seal.unlock.ID)
	if p.f.count("watch_pie") != 1 || p.f.count(seal.unlock.Output) != 1 || len(p.f.Studies[hero].Primaries) != 2 {
		p.fail("cross-trade preparation")
	}
	p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
	pierChoice(c, mintLift, ":descend")
	p.visit("mint_camp")
	proof("ready")
	survival := map[string]int{}
	for _, plan := range []string{"plain", "pendant", "meal", "miss", "seal"} {
		run := restReplay(t, restSaveCopy(t, path))
		f := run.f
		start := f.Elapsed
		if plan != "plain" {
			run.tick("equip:" + pendant.ID)
			if f.Equipment[old].OwnerID != hero || f.gearBonus(hero) == before {
				run.fail("missing gear benefit")
			}
		} else {
			run.tick("")
		}
		if plan != "plain" && plan != "pendant" {
			run.tick("consume:watch_pie")
		} else {
			run.tick("")
		}
		for f.Elapsed-start < 8.3 {
			run.tick("")
		}
		restPull(run, "mint_gilt")
		hp := f.Progress.HP[0]
		for range 160 {
			run.tick("")
		}
		recovered := f.Progress.HP[0]
		delayed := plan == "miss" || plan == "seal"
		afflicted := false
		restPullWith(run, mintSeizer, func() {
			key := "curse:" + hero
			if delayed && !afflicted {
				if f.Cooldowns[key] <= 0 || f.channeling(0) {
					run.tick("")
					return
				}
				afflicted = true
				if plan == "seal" {
					run.tick("consume:" + seal.unlock.Output)
					if f.Cooldowns[key] > 0 || f.count(seal.unlock.Output) != 0 {
						run.fail("seal failed after missed guard")
					}
				} else {
					run.tick("")
				}
				return
			}
			run.fight()
		})
		if delayed && !afflicted {
			run.fail("never cursed")
		}
		survival[plan] = f.Progress.HP[0]
		t.Logf("KEEL %s gear %v HP %d→%d→%d, %d kills at L%d %.1fs", plan, f.gearBonus(hero), hp, recovered, f.Progress.HP[0], run.kills, run.v.Level, f.Elapsed-start)
	}
	if survival["plain"] >= survival["pendant"] || survival["pendant"] >= survival["meal"] || survival["miss"] >= survival["seal"] {
		t.Fatal("no benefit", survival)
	}
}

func TestKeelbirdFits(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[12] - f.Progress.XP)
	f.rest(&f.Progress)
	hero := f.Lineup[0]
	l := workshopAssignment(t, f, "sawstrip")
	r := l.unlock
	f.Studies[hero] = heroStudy{Primaries: []string{"Logging"}, Practice: map[string]int{"Logging": 5}}
	if _, ok := f.workshopQuest(l); ok {
		t.Fatal("skipped ramp")
	}
	f.questItem("done:"+l.Discovery.Prior+"_"+hero, 1)
	f.Progress.XP = f.rules.Levels[11] - f.XPCredit
	if _, ok := f.workshopQuest(l); ok {
		t.Fatal("early offer")
	}
	f.Progress.XP = f.rules.Levels[12] - f.XPCredit
	f.Studies[hero].Practice["Logging"] = 4
	if _, ok := f.workshopQuest(l); ok {
		t.Fatal("untrained offer")
	}
	f.Studies[hero].Practice["Logging"] = 5
	q, ok := f.workshopQuest(l)
	if !ok {
		t.Fatal("missing cutting order")
	}
	for id, n := range r.Needs {
		f.setCount(id, n)
	}
	f.warp(f.place(q.To).point)
	f.commerce("make:" + r.ID)
	if len(f.Equipment) > 0 || !f.stocked(r) || f.Progress.Message != r.Source {
		t.Fatal("early fitting")
	}
	f.questItem("done:"+q.ID, 1)
	f.setCount("pitch", 0)
	f.commerce("make:" + r.ID)
	if len(f.Equipment) > 0 || f.count("heartwood") != 1 {
		t.Fatal("wasted heartwood")
	}
	f.setCount("pitch", 1)
	f.commerce("make:" + r.ID)
	if len(f.Equipment) != 1 || f.count("heartwood") != 0 || f.count("pitch") != 0 || f.count("deadfall") != 0 {
		t.Fatal("wrong carving cost")
	}
	count := 0
	for _, origin := range f.heroes {
		for _, job := range origin.Paths {
			f.Lineup[0] = origin.ID
			f.ClassChoices = map[string]string{origin.ID: job}
			fitted := r
			f.smithFit(&fitted)
			h := f.hero(origin.ID)
			if fitted.fittedOutput == nil || fitted.fittedOutput.Slot != "neck" || f.proficiency(h, *fitted.fittedOutput) != "" || !strings.Contains(fitted.Description, h.Title) || f.knowsPattern(r) != (origin.ID == hero) {
				t.Fatal("wrong role or owner", origin.ID, job)
			}
			count++
		}
	}
	t.Logf("KEEL %d class fittings", count)
}
