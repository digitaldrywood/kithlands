package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestEarnedWinterFrame(t *testing.T) {
	root := os.Getenv("KITHLANDS_GRAFT_DIR")
	replay := os.Getenv("KITHLANDS_FRAME_REPLAY")
	if root == "" && replay == "" {
		t.Skip("requires earned tongs or Beryl saves")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"preset", "solo", "auto"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(replay, mode+"-beryl.json")
			if replay == "" {
				p, save := earnedDrillWithGame(t, trialGame20(t), dir, filepath.Join(root, mode+"-tongs.json"), mode)
				p.continuous = true
				p.provisioned = true
				p.pressure = &partyPressure{}
				if mode != "solo" {
					p.roles = &roadRoles{}
				}
				pilotSounding(p, dir, false)
				p.visit("sow_camp")
				p.visit("coal_beryl")
				save("beryl")
				trialCheckpoint(p, dir)
				path = p.path
			}
			stances := []string{"active", "idle", "split"}
			if mode == "preset" {
				stances = append(stances, "spread")
			}
			for _, stance := range stances {
				if mode == "solo" && stance == "idle" || mode == "auto" && stance == "split" {
					continue
				}
				t.Run(stance, func(t *testing.T) {
					p, save := earnedDrillWithGame(t, trialGame20(t), dir, path, mode+"-"+stance)
					c := p.campaign
					c.pressure = &partyPressure{}
					start, xp := c.f.Elapsed, c.f.Progress.XP
					if mode != "solo" {
						c.roles = &roadRoles{}
					}
					c.companionsOnly = stance == "idle"
					split := stance == "split" || stance == "spread"
					c.provisioned = mode == "solo"
					crew := 0
					if mode == "auto" {
						crew = 1
					}
					d := &c.f.secondToll.coal.Sounding.Frame
					c.acceptQuest(graftQuest)
					c.visit(d.Board.Site)
					save("board")
					replyPier(c, d.Board.Site, fmt.Sprintf(":frame:0:%d", crew))
					part := d.Parts[crew]
					pierChoice(c, part.Site, fmt.Sprintf(":frame:1:%d", part.Correct))
					for round := 0; round < 3; round++ {
						if round == 2 && stance == "spread" {
							c.input(fieldCommand{Formation: "spread"})
							for k := 0; k < 120 && c.v.Skills[1].Remaining > 0; k++ {
								c.tick("")
							}
						}
						s := c.f.graftStep()
						c.visit(s.Site)
						pick := 0
						if round == 1 {
							save("wagon")
							if !split {
								pick = 1
							}
						}
						replyPier(c, s.Site, fmt.Sprintf(":frame:%d:%d", c.f.progress(d.Quest), pick))
						if c.f.Marks[graftPack] == 0 {
							c.fail("missing patrol")
						}
						for tick := 0; tick < 480 && c.f.Marks[graftPack] != 0 && c.wipes == 0; tick++ {
							if tick == 4 && round == 1 {
								save("pair")
							}
							c.fight()
						}
						t.Logf("Frame %s/%s wave %d time=%.1fs low=%d%% mana=%.1f hp=%v encounters=%d downs=%d wipes=%d", mode, stance, round, c.f.Elapsed-start, c.low, c.f.Mana[2], c.f.Progress.HP, c.encounters, c.downs, c.wipes)
						if c.wipes > 0 {
							if stance == "idle" {
								return
							}
							c.fail("lost frame")
						}
						if c.f.progress(d.Quest) == 4 {
							break
						}
					}
					pierChoice(c, d.Finish.Site, ":frame:4:0")
					c.visit(d.Quest.NPC)
					p.turnInFitting(d.Quest, crew)
					matched := false
					for _, gear := range c.f.Equipment {
						if gear.ID == c.f.PaidQuests[graftQuest].GearID {
							matched = gear.Slot == "body" && gear.Rarity == "rare"
						}
					}
					if !matched {
						c.fail("missing fitted rare coat")
					}
					wanted := 2
					if split {
						wanted = 3
					}
					if !c.f.done(graftQuest) || c.f.Progress.XP != xp || c.kills != 0 || c.encounters != wanted || c.f.Marks[graftPack] != 0 {
						c.fail("frame accounting")
					}
					t.Logf("Finished %s/%s extra %.1fs, combat %.1fs, downs %d, HP low %d%%", mode, stance, c.f.Elapsed-start, float64(c.combat)*fieldPulse.Seconds(), c.downs, c.low)
					p.continuous = true
					trialCheckpoint(p, dir)
					p, save = earnedDrillWithGame(t, trialGame20(t), dir, p.path, mode+"-"+stance)
					c = p.campaign
					item, left := c.f.frameDelivery()
					if item != d.Stock[crew] || left != 1+c.f.Marks[graftDouble] || split != (left == 1) {
						c.fail("wrong supply")
					}
					if !c.f.choirAccess() {
						c.acceptQuest("coal_breath")
					}
					pierChoice(c, choirHoist, ":sink")
					c.visit(choirReturn)
					save("parcel")
					have := c.f.count(item)
					replyPier(c, choirReturn, ":frame")
					if c.f.count(item) != have+1 {
						c.fail("missing parcel")
					}
				})
			}
		})
	}
}

func TestWinterFrame(t *testing.T) {
	if len(fresh(t).graftBook(nil)) != 0 {
		t.Fatal("leaked early frame")
	}
	dir := trialBandDir(t)
	g := testGame(t)
	f, err := g.newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[17] - f.Progress.XP)
	f.rest(&f.Progress)
	for _, id := range graftFoes {
		if f.foe(id) != nil {
			t.Fatal("guard before acceptance")
		}
	}
	if len(f.graftBook(nil)) != 0 {
		t.Fatal("premature frame")
	}
	f.questItem("done:"+sowFinish, 1)
	f.questItem("accepted:"+graftQuest, 1)
	d := f.secondToll.coal.Sounding.Frame
	press := func(verb string) {
		s := f.graftStep()
		f.warpInFormation(f.place(s.Site).point)
		f.emberSowReply(s.Site, "frame:"+verb)
	}
	press("0:0")
	press("0:1")
	press("1:1")
	if f.Marks[graftCrew] != 1 || f.progress(d.Quest) != 1 || f.Marks["retry:"+d.Parts[0].Site] != 1 {
		t.Fatal("commit or retry failed")
	}
	press("1:0")
	press("2:0")
	if f.Marks[graftPack] != 1 || f.foe(graftFoes[0]) == nil {
		t.Fatal("no rope cutter")
	}
	f.resetGraft()
	press("2:0")
	kill := func(i int) {
		e := f.foe(graftFoes[i])
		if e == nil {
			t.Fatal("absent enemy", i)
		}
		f.resolveHit(e, 0, 10000, "attack", "", false)
	}
	xp := f.Progress.XP
	kill(0)
	press("3:1")
	kill(1)
	f.resetGraft()
	if f.Marks[graftDouble] != 0 || f.progress(d.Quest) != 3 || f.foe(graftFoes[2]) != nil {
		t.Fatal("broken retreat")
	}
	f.Marks[graftSplit] = 1
	if f.graftStep().Line != d.Single {
		t.Fatal("undisclosed single throw")
	}
	for i, p := range f.world.Patrols {
		if p.ID == graftFoes[2] && (f.currentPatrol(i).FollowUp != nil || p.FollowUp == nil) {
			t.Fatal("sack failed to douse spare")
		}
	}
	delete(f.Marks, graftSplit)
	press("3:1")
	path := filepath.Join(t.TempDir(), "frame.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	f, err = g.newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	f.watchGraft()
	if f.Marks[graftPack] != 6 {
		t.Fatal("lost fight on resume")
	}
	kill(2)
	kill(1)
	if f.progress(d.Quest) != 4 || f.Marks[graftDouble] != 1 || f.Progress.XP != xp {
		t.Fatal("wrong wave credit")
	}
	press("4:0")
	press("4:0")
	if f.Marks[d.Quest.Event] != d.Quest.Goal {
		t.Fatal("duplicate installation")
	}
	f.warpInFormation(f.place(choirReturn).point)
	take := func() { f.kilnChoirReply(choirReturn, "frame") }
	take()
	if f.Marks[graftPaid] != 0 {
		t.Fatal("unclaimed commission paid")
	}
	f.questItem("done:"+graftQuest, 1)
	item, left := f.frameDelivery()
	if item != d.Stock[0] || left != 2 {
		t.Fatal("wrong delivery")
	}
	n := f.count(item)
	take()
	take()
	take()
	if f.count(item) != n+2 || f.Marks[graftPaid] != 2 {
		t.Fatal("repeated delivery")
	}
	f.questItem("done:coal_breath", 1)
	take()
	take()
	if f.count(item) != n+3 || f.Marks[graftPaid] != 3 {
		t.Fatal("no choir payment")
	}
}
