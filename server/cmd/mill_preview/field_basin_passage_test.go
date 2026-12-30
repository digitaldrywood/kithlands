package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEarnedBasinPassage(t *testing.T) {
	dir := trialBandDir(t)
	for side, name := range []string{"ORCHARD", "LIGHT"} {
		t.Run(name, func(t *testing.T) {
			src := os.Getenv("KITHLANDS_PUNT_" + name)
			if src == "" {
				t.Skip("requires a native trial party after the finale")
			}
			p := trialMintRoad(t, src, dir, 3)
			p.continuous = true
			c := p.campaign
			d := &c.f.secondToll.basin
			save := func(tag string) {
				if root := os.Getenv("KITHLANDS_DRILL_SAVES"); root != "" {
					if err := c.f.writeSave(filepath.Join(root, name+"-"+tag+".json"), os.Link); err != nil {
						t.Fatal(err)
					}
				}
			}
			stop, lead, verb, final := coalHome, d.Passage.Orchard, ":back", "coal_roof"
			if side == 1 {
				stop, lead, verb, final = lightReturn, d.Passage.Light, ":cross", "shoal_light"
			}
			if !c.f.done(final) || c.f.basinAccess() || c.v.Level != 20 {
				t.Fatal("need a fresh finale handoff")
			}
			c.visit(stop)
			save("ride")
			if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, lead) {
				t.Fatalf("missing lead at %s %+v", stop, c.v.Council)
			}
			replyPier(c, stop, verb)
			if side == 1 {
				c.visit("salt_out")
			}
			save("reach")
			if side == 0 {
				pilotWood(p, dir, 0, c.f.woodIndex())
			} else {
				pilotShelf(p, dir, 0)
			}
			reportPassage(t, "Approach", c)
			save("open")
			carts := [2]string{woodCart, shelfSail}
			stops := [2]string{woodHome, shelfBack}
			c.turn("pin:basin_fry")
			mintGuide(p, "basin_fry", carts[side], false)
			pierChoice(c, carts[1-side], ":cross")
			mintGuide(p, "basin_fry", stops[1-side], false)
			if c.v.Pinned != "basin_fry" || mintGuideEntry(t, c.v, "basin_fry").Label == d.Punt || c.f.basinPass(stops[1-side], "punt") != "" {
				c.fail("directed to a closed punt")
			}
			save("blocked")
			pierChoice(c, stops[1-side], ":cross")
			mintGuide(p, "basin_fry", carts[side], false)
			pierChoice(c, carts[side], ":cross")
			mintGuide(p, "basin_fry", stops[side], false)
			if mintGuideEntry(t, c.v, "basin_fry").Label != d.Punt {
				c.fail("wrong boat label")
			}
			c.visit(stops[side])
			save("punt")
			if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, d.Passage.Board) {
				c.fail("missing punt directions")
			}
			replyPier(c, stops[side], ":punt")
			c.turn("tracking:off")
			p.continuous = false
			trialCheckpoint(p, dir)
			if !c.v.HideObjective || c.v.Pinned != "basin_fry" || c.f.Marks[basinFrom] != side+1 {
				c.fail("lost hidden pin on arrival")
			}
			c.turn("tracking:on")
			mintGuide(p, "basin_fry", "basin_lute", true)
			save("arrival")
			c.turn("pin:auto")
			if c.f.Marks["accepted:basin_fry"] != 0 {
				c.fail("auto accepted Basin")
			}
			p.continuous = true
			reportPassage(t, "Approach and transport check", c)
			pilotBasin(p, dir, name, side, 0, true)
			reportPassage(t, "Through relief, cumulative", c)
			save("relief")
			tow := pilotTow(t, c.f, dir, 1)
			reportPassage(t, "Tow", tow)
			comb := pilotComb(t, tow.f, dir, 3)
			reportPassage(t, "Fish ladder", comb)
			c = pilotBasinRounds(t, comb.f, dir, side, true)
			reportPassage(t, "Rounds", c)
			save("rounds")
			if c.f.TrialReserveID != "" || !c.f.done(roundsQuest) {
				t.Fatal("native founder lost")
			}
			path := filepath.Join(t.TempDir(), "rounds.json")
			if err := c.f.save(path); err != nil {
				t.Fatal(err)
			}
			pilotShortOar(t, trialGame20(t), dir, path, name+"-", []string{"barge", "ring"}[side])
		})
	}
}

func reportPassage(t *testing.T, leg string, c *campaign) {
	tick := fieldPulse.Seconds()
	t.Logf("%s %.1fs travel %.1fs combat %.1fs other %.1fs fights %d kills %d low %d%% downs %d wipes %d XP %d", leg, float64(c.ticks)*tick, float64(c.travel)*tick, float64(c.combat)*tick, float64(c.ticks-c.travel-c.combat)*tick, c.encounters, c.kills, c.low, c.downs, c.wipes, c.f.Progress.XP)
}

func TestBasinConnections(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[19])
	w := f.secondToll.wood.Jobs[1].Quest
	f.questItem("done:"+w.ID, 1)
	f.questItem(w.Event, w.Goal)
	f.questItem(woodRoute, 1)
	f.questReceipt(w.ID, w.Name, 0, 0, "", "", "")
	f.warpInFormation(f.place(woodHome).point)
	d := &f.secondToll.basin
	for from, want := range map[string]string{lowerCage: lowerCage, f.woodCradle(true): f.woodCradle(true), woodHome: woodHome, shelfBack: shelfBack} {
		row := journalEntry{ID: d.Jobs[0].Quest.ID}
		if !f.basinDirection(&row, f.place(from).point) || row.Action != "use:"+want || row.Local || (row.Label == d.Punt) != (from == woodHome) {
			t.Fatalf("wrong direction from %s: %s %s", from, row.Action, row.Label)
		}
	}
	for _, guard := range []string{"free", "hidden", "active", "pinned"} {
		v := fieldFrame{Level: 20, Guidance: "other"}
		v.Quests = []journalEntry{{ID: "other", Offer: guard != "active"}, {ID: "basin_fry", Offer: true}}
		if guard == "hidden" {
			v.HideObjective = true
		}
		if guard == "pinned" {
			v.Pinned = "other"
		}
		f.basinHandoff(&v)
		if (v.Guidance == "basin_fry") != (guard == "free") {
			t.Fatalf("wrong handoff for %s: %s", guard, v.Guidance)
		}
	}
}
