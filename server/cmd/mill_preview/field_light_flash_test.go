package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLightFlashRetreat(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[18] - f.Progress.XP)
	f.rest(&f.Progress)
	h := &f.secondToll.shoals
	q := h.Jobs[15].Quest
	d := h.Lightship.Sights.Flash
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(lightLens, 2)
	f.questItem(q.Event, 2)
	f.warpInFormation(f.place(d.Site).point)
	f.setCount(d.Item, 1)
	f.memories = append(f.memories, questDef{ID: "ration_claim", Item: d.Item, Goal: 1})
	f.questItem("accepted:ration_claim", 1)
	f.flashReply(d.Site, "flash:bait")
	if f.progress(q) != 2 || f.count(d.Item) != 1 {
		t.Fatal("spent reserved food")
	}
	f.questItem("done:ration_claim", 1)
	f.flashReply(d.Site, "flash:bait")
	if f.progress(q) != 3 || f.count(d.Item) != 0 || f.foe(eastSlinger) == nil || f.foe(westMastiff) != nil {
		t.Fatal("incorrect lure")
	}
	f.foe(eastSlinger).disengage()
	f.advanceFlash()
	if f.Marks[flashStage] != 0 || f.Marks[lightGuards] != 3 || f.Marks[lightPending] != 3 || f.count(d.Item) != 0 || f.foe(westMastiff) == nil {
		t.Fatal("lost walk after retreat")
	}
	f.flashReply(d.Site, "flash:call")
	f.resolveStrike(f.foe(eastSlinger), 0, 9999, fieldEvent{}, false)
	if f.Marks[flashStage] != flashReleased || f.Marks[lightGuards] != 1 || f.foe(westMastiff) == nil {
		t.Fatal("second wave lost")
	}
	f.foe(westMastiff).disengage()
	f.advanceFlash()
	f.flashReply(d.Site, "flash:call")
	if f.Marks[flashStage] != 0 || f.foe(eastSlinger) != nil || f.Marks[lightGuards] != 1 || f.Marks[lightPending] != 3 {
		t.Fatal("retreat resurrected defeated guard")
	}
}

func earnedLanternCrew(t *testing.T, dir, path, name string) (*pilgrimage, func(string)) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var header struct {
		Plan *talentPlan `json:"talent_plan"`
	}
	if err := json.Unmarshal(raw, &header); err != nil {
		t.Fatal(err)
	}
	rules := testGame
	if header.Plan != nil {
		rules = trialGame20
	}
	return earnedDrillWithGame(t, rules(t), dir, path, name)
}

func TestEarnedLightFlash(t *testing.T) {
	root := os.Getenv("KITHLANDS_FLASH_REPLAY")
	if root == "" {
		t.Skip("requires earned arrivals at the twin lanterns")
	}
	dir := trialBandDir(t)
	paths, err := filepath.Glob(filepath.Join(root, "*-pins.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("missing pins %v", err)
	}
	for _, path := range paths {
		for _, mode := range []string{"walk", "call", "bait"} {
			name := strings.TrimSuffix(filepath.Base(path), "-pins.json") + "-" + mode
			t.Run(name, func(t *testing.T) {
				p, save := earnedLanternCrew(t, dir, path, name)
				c := p.campaign
				d := c.f.secondToll.shoals.Lightship.Sights.Flash
				q := c.f.secondToll.shoals.Jobs[15].Quest
				before := c.f.count(d.Item)
				c.pressure = &partyPressure{}
				c.patrolCasts = map[string]int{}
				c.patrolImpacts = map[string]int{}
				c.patrolStops = map[string]int{}
				c.visit(d.Site)
				save("offer")
				animal := "mastiff"
				if c.f.dockRigAssist() {
					animal = "hound"
				}
				if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, animal) || !strings.Contains(c.v.Council.Clue, "slinger") {
					c.fail("no risk preview")
				}
				if mode == "walk" {
					s := c.f.shoalStep(15, 2)
					replyPier(c, d.Site, ":"+c.f.shoalAnswer(15, 2, s.Correct, s))
					p.continuous = true
					pilotSight(p, dir, c.f.shoalIndex(lightLens))
					if c.kills != 2 || c.wipes != 0 || c.f.count(d.Item) != before || c.f.Marks[lightGuards] != 0 || c.f.Marks[flashStage] != 0 {
						c.fail("ordinary walk changed")
					}
					return
				}
				action := mode
				if mode == "bait" && c.f.dockRigAssist() {
					action = "crew"
					t.Log("Clean cradle rescue replaces bait with Aster's crew")
				}
				replyPier(c, d.Site, ":flash:"+action)
				cost := 0
				if action == "bait" {
					cost = 1
				}
				if c.f.Marks[flashStage] == 0 || c.f.count(d.Item) != before-cost || c.f.progress(q) != 3 {
					c.fail("flash did not start")
				}
				paired := false
				save("start")
				trialCheckpoint(p, dir)
				if c.f.Marks[flashStage] == 0 || !c.v.Combat || c.f.foe(eastSlinger) == nil || c.f.foe(westMastiff) != nil || c.v.ShoalSights != nil {
					c.fail("lost first attack after reload")
				}
				for k := 0; k < 600 && c.wipes == 0 && c.f.Marks[lightGuards] != 0; k++ {
					if !paired && c.f.foe(westMastiff) != nil && c.f.foe(eastSlinger) != nil {
						paired = true
						save("pair")
						trialCheckpoint(p, dir)
						if c.f.Marks[flashStage] != flashReleased || c.f.Marks[lightGuards] != 3 || c.f.foe(eastSlinger) == nil || c.f.foe(westMastiff) == nil {
							c.fail("lost overlap after reload")
						}
					}
					if c.v.Combat {
						c.fight()
					} else {
						c.tick("")
					}
				}
				t.Logf("flash paired=%t combat=%.1fs low=%d kills=%d downs=%d wipes=%d hp=%v mana=%.1f casts=%v stopped=%v hits=%v", paired, float64(c.combat)/10, c.low, c.kills, c.downs, c.wipes, c.f.Progress.HP, c.f.Mana[2], c.patrolCasts, c.patrolStops, c.patrolImpacts)
				if paired != (mode == "call") || c.wipes != 0 || c.kills != 2 || c.f.Marks[lightGuards] != 0 {
					c.fail("incomplete watch")
				}
				trialCheckpoint(p, dir)
				pierChoice(c, d.Site, ":flash:3:0")
				if c.f.Marks[lightPending] != 3 {
					c.fail("bad bearing advanced")
				}
				replyPier(c, d.Site, ":flash:3:1")
				trialCheckpoint(p, dir)
				if c.f.Marks[lightPending] != 2 {
					c.fail("lost first shutter")
				}
				pierChoice(c, d.Site, ":flash:2:0")
				trialCheckpoint(p, dir)
				if c.f.progress(q) != 3 || c.f.Marks[flashStage] != 0 || c.f.Marks[lightPending] != 0 || c.f.Marks[lightGuards] != 0 || c.f.count(d.Item) != before-cost {
					c.fail("failed paired sight")
				}
				save("done")
			})
		}
	}
}
