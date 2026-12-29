package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInletWaves(t *testing.T) {
	dir := trialBandDir(t)
	for _, first := range []string{inletRunner, inletHound} {
		t.Run(first, func(t *testing.T) {
			p := choirPilot(t, dir, true)
			c := p.campaign
			j := c.f.secondToll.coal.Choir.Jobs[0]
			c.f.questItem("accepted:"+j.Quest.ID, 1)
			c.f.warpInFormation(c.f.place(j.Steps[0].Site).point)
			c.tick("")
			pierChoice(c, j.Steps[0].Site, ":0:0")
			gauge := j.Steps[1].Site
			c.f.setCount("water", 0)
			c.f.lampReply("air:prime")
			if c.f.Marks[lampPhase] != lampChoice {
				t.Fatal("empty flask started the fight")
			}
			c.f.setCount("water", 2)
			pierChoice(c, gauge, ":air:prime")
			c.f.lampReply("air:prime")
			if c.f.count("water") != 1 || !c.f.holdingInlet() {
				t.Fatal("bad whistle")
			}
			kill := func(id string) {
				e := c.f.foe(id)
				if e == nil || !e.Chasing {
					t.Fatal("missing", id)
				}
				c.f.resolveHit(e, 0, 10*e.HP, "attack", "", false)
				if e.HP > 0 || e.LootID != "" {
					t.Fatal("unexpected loot or surviving wave", id)
				}
			}
			xp := c.f.Progress.XP
			kill(inletCaller)
			kill(first)
			trialCheckpoint(p, dir)
			f := c.f
			last := inletRunner
			if first == last {
				last = inletHound
			}
			if f.foe(first) != nil || f.foe(lampLeech) != nil || !f.holdingInlet() {
				t.Fatal("wrong flank after reload")
			}
			f.Progress.HP = [3]int{1, 0, 1}
			f.Mana = [3]float64{1, 0, 99}
			kill(last)
			pct := f.secondToll.coal.Choir.Lamps.Inlet.Percent
			before := f.Progress.HP
			f.clearInlet(last)
			if before[0] != 1+(pct*f.member(f.Progress, 0).MaxHP+50)/100 || before[1] != 0 || before != f.Progress.HP || f.Mana != [3]float64{1 + float64(pct), 0, 100} || f.Progress.XP != xp || f.count("water") != 1 || f.Marks[inletPrimed] != 0 || f.foe(lampLeech) == nil {
				t.Fatalf("bad rinse hp=%v mana=%v", f.Progress.HP, f.Mana)
			}
		})
	}
}

func TestEarnedInletWaves(t *testing.T) {
	root := os.Getenv("KITHLANDS_INLET_DIR")
	if root == "" {
		t.Skip("requires pre-whistle Orchard saves")
	}
	dir := trialBandDir(t)
	for _, team := range []string{"preset", "auto", "solo"} {
		plans := []string{"dry", "prime", "idle", "legacy"}
		if team == "solo" {
			plans = []string{"bellows", "dry"}
		}
		for _, plan := range plans {
			t.Run(team+"-"+plan, func(t *testing.T) {
				stage := "choice"
				if plan == "legacy" {
					stage = "leech"
				}
				path := filepath.Join(root, team+"-"+stage+".json")
				var p *pilgrimage
				save := func(string) {}
				if team == "solo" {
					p = soloMintRoad(t, path, dir)
					p.continuous = true
					p.f.graveyards = true
				} else {
					p, save = earnedDrillFrom(t, dir, path, team+"-"+plan)
				}
				c := p.campaign
				if plan == "bellows" {
					pilotLamps(p, dir, false, save)
					return
				}
				j := c.f.secondToll.coal.Choir.Jobs[0]
				gauge := j.Steps[1].Site
				water, kills, xp := c.f.count("water"), c.kills, c.f.Progress.XP
				c.pressure = &partyPressure{}
				start := c.f.Elapsed
				wave := 3
				if plan != "legacy" {
					c.visit(gauge)
					save("choice")
					verb := ":air:1"
					if plan == "prime" {
						water--
						verb = ":air:prime"
					}
					replyPier(c, gauge, verb)
					if c.f.Marks[inletWatch] != 1 {
						c.fail("no raker")
					}
					wave = 1
					save("raker")
				}
				for k := 0; k < 950 && c.wipes == 0 && c.f.Marks[lampPhase] == lampDefend; k++ {
					if wave == 1 && c.f.Marks[inletWatch] == 6 {
						wave = 2
						save("flank")
						if plan == "prime" {
							trialCheckpoint(p, dir)
						}
					}
					if wave == 2 && c.f.Marks[inletWatch] == 0 {
						wave = 3
						if c.f.Progress.XP != xp || c.kills != kills {
							c.fail("extra payout")
						}
						save("leech")
					}
					if plan == "idle" {
						c.tick("")
					} else {
						c.haulTurn()
					}
				}
				t.Logf("%.1fs waves=%d downs=%d damage=%d low=%d mana=%.1f hp=%v end=%v wins=%d", c.f.Elapsed-start, wave, c.downs, c.pressure.damage, c.low, c.pressure.mana, c.f.Progress.HP, c.f.Mana, c.kills-kills)
				if c.f.count("water") != water {
					t.Fatal("wrong water cost")
				}
				if plan == "idle" {
					if c.kills > 0 && c.downs == 0 {
						c.fail("unattended defense had no cost")
					}
					return
				}
				if team == "solo" {
					if c.wipes != 1 || !c.f.departed() {
						c.fail("expected an unprepared defeat")
					}
					c.tick("recovery:release")
					if c.f.anchor() != c.f.place(choirReturn).point {
						c.fail("wrong graveyard")
					}
					c.tick("recovery:walk")
					for k := 0; k < 150 && !c.f.canReclaim(); k++ {
						c.tick("")
					}
					c.tick("recovery:reclaim")
					c.tick("")
					if c.f.departed() || c.f.ReturningGrace <= 0 || c.kills != kills || c.f.Progress.XP != xp || c.f.Marks[lampPhase] != lampChoice || c.f.Marks[inletWatch] != 0 || c.f.Marks[inletPrimed] != 0 || c.f.Marks[lampCrew] != 0 || c.f.progress(j.Quest) != 1 {
						c.fail("unclean solo loss")
					}
					pilotLamps(p, dir, false, save)
					pierChoice(c, gauge, ":1:1")
					pierChoice(c, choirReturn, ":rise")
					c.visit(j.Quest.NPC)
					c.claim(j.Quest.ID)
					if !c.f.done(j.Quest.ID) || c.f.Marks[lampCrew] != crewAbove || c.wipes != 1 {
						c.fail("solo return failed")
					}
					t.Logf("Solo retry complete in %.1fs", c.f.Elapsed-start)
					return
				}
				if wave != 3 || c.f.Marks[lampCrew] != crewBelow || c.kills != kills+1 || c.wipes > 0 {
					c.fail("crew lost")
				}
				trialCheckpoint(p, dir)
				pierChoice(c, gauge, ":1:1")
				if c.f.progress(j.Quest) != 2 {
					c.fail("missing retest")
				}
			})
		}
	}
}
