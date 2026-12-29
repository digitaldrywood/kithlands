package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func contractParty(t *testing.T, id string) *fieldSession {
	t.Helper()
	f := fresh(t)
	f.Seed = 100
	f.Foes = nil
	start := f.last
	f = reloadOrders(t, f)
	f.step(fieldCommand{}, start)
	f.unlock("rook")
	f.unlock("mira")
	f.unlock(id)
	f.swap(id)
	f.Chapters = map[string]int{id: len(f.story(id).Steps)}
	f.Progress.XP = f.rules.Levels[5]
	f.Progress.Weave = 2
	f.rest(&f.Progress)
	f.rollGear("stonecut", 1)
	f.Equipment[0].Equipped = true
	return f
}

func TestContractRepeatedUse(t *testing.T) {
	f := contractParty(t, "alden")
	f.contractAction("alden")
	checkRepeatedUse(t, f, f.contractGoal())
	if f.Contract.Index != 1 || f.Contract.Channel != 0 || f.Contract.Wave != 0 {
		t.Fatal("repeated input should complete exactly one inspection", f.Contract)
	}
}

func checkRepeatedUse(t *testing.T, f *fieldSession, goal fieldSite) {
	t.Helper()
	f.warp(goal.point)
	action := pulse(f, fieldCommand{}).Story.Action
	start := pulse(f, fieldCommand{Action: action})
	if start.Remaining <= 0 || start.Gathering != goal.ID {
		t.Fatal("timed objective did not start", action)
	}
	pulse(f, fieldCommand{DX: 1})
	if v := pulse(f, fieldCommand{}); v.Gathering != "" || v.Story.Action != action {
		t.Fatal("walking away must interrupt the objective")
	}
	f.warp(goal.point)
	start = pulse(f, fieldCommand{Action: action})
	if start.Remaining != start.Duration || start.Gathering == "" {
		t.Fatal("interrupted objective should restart at full duration")
	}
	for i := 0; i <= int(start.Duration/fieldPulse.Seconds()); i++ {
		repeat := pulse(f, fieldCommand{Action: action})
		if repeat.Gathering == "" {
			return
		}
		if repeat.Remaining >= start.Remaining || repeat.Gathering != goal.ID {
			t.Fatal("a second interaction restarted the objective", start.Remaining, repeat.Remaining)
		}
		start = repeat
	}
	t.Fatal("repeated input delayed completion")
}

func TestContractPatrolLayout(t *testing.T) {
	f := contractParty(t, "alden")
	before := f.Elapsed
	pulse(f, fieldCommand{})
	if diff := f.Elapsed - before; diff != fieldPulse.Seconds() {
		t.Fatal("first contract pulse advanced by", diff)
	}
	reloaded := reloadOrders(t, f)
	if len(f.world.Patrols) != len(reloaded.world.Patrols) || len(f.Foes) != len(f.world.Patrols) {
		t.Fatal("contract patrol count changed on reload")
	}
	for i, p := range f.world.Patrols {
		next := reloaded.world.Patrols[i]
		if p.ID != next.ID || p.point != next.point || p.ToX != next.ToX || p.ToZ != next.ToZ {
			t.Fatalf("contract reload moved %s from %v to %v", p.ID, p.point, next.point)
		}
	}
}

func TestFieldContracts(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) { runContract(t, d, 1) })
	}
}
func TestFieldSecondContracts(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) { runContract(t, d, 2) })
	}
}
func TestFieldVeteranContracts(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) { runContract(t, d, 3) })
	}
}
func TestFieldReliefContracts(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		for _, route := range []int{1, 2} {
			t.Run(fmt.Sprintf("%s/%d", d.ID, route), func(t *testing.T) {
				f := contractParty(t, d.ID)
				f.questItem("relic:"+d.ID, route)
				f.questItem("contract:"+d.ID, reliefTier-1)
				f.Progress.XP = f.rules.Levels[contractLevel(reliefTier)-1]
				f.Progress.Weave = 4
				f.Equipment = nil
				for _, member := range f.Lineup {
					previous := f.contract(member)
					base := previous.Relic
					if member == d.ID && route == 2 {
						base = previous.Alternative
					}
					f.heroRewardAt(member, base, 4, contractLevel(3))
					g := &f.Equipment[len(f.Equipment)-1]
					g.PackID, g.OwnerID, g.Equipped = "", member, true
					if reason := f.wearLevel(f.hero(member), *g); reason != "" {
						t.Fatal(reason)
					}
				}
				f.rest(&f.Progress)
				c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{}), low: 100, dodgeWarnings: true}
				p := &pilgrimage{campaign: c}
				c.roadAid = &roadRecovery{rally: true, name: fmt.Sprintf("relief-%s-%d", d.ID, route)}
				p.roadOrders("auto")
				c.input(fieldCommand{Formation: "spread"})
				c.mission("contract", d.ID)
				if f.Marks["relief:"+d.ID] != 1 || c.wipes != 0 {
					t.Fatal("no relief hand-in", d.ID)
				}
				t.Logf("Relief %.1fs low %d%% downs %d", f.Elapsed, c.low, c.downs)
			})
		}
	}
}
func runContract(t *testing.T, d contractDef, tier int) {
	t.Helper()
	playContract(t, contractParty(t, d.ID), d, tier)
}

func contractTurnIn(t *testing.T, f *fieldSession, v fieldFrame) fieldCommand {
	t.Helper()
	host := f.place(f.story(f.Contract.ID).stepID(-2))
	if f.contractGoal().ID != host.ID || v.Story.Action != "use:"+host.ID {
		t.Fatalf("expected return to %s, got %s", host.ID, v.Story.Action)
	}
	if !f.near(host) {
		return fieldCommand{Go: len(f.path) == 0, point: host.point}
	}
	if v.Council == nil {
		return fieldCommand{Action: v.Story.Action}
	}
	for _, reply := range v.Council.Replies {
		if reply.ID == "contract:claim" {
			return fieldCommand{Action: "reply:" + reply.ID}
		}
	}
	t.Fatal("missing contract turn-in")
	return fieldCommand{}
}

func claimGuardianVictory(t *testing.T, f *fieldSession) {
	t.Helper()
	if f.Contract == nil || !f.Contract.Ready || f.Marks["contract:alden"] != 2 {
		t.Fatal("guardian defeat should leave a pending third reward", f.Progress.Message)
	}
	v := f.frame(false)
	for tick := 0; f.Contract != nil && tick < 900; tick++ {
		v = pulse(f, contractTurnIn(t, f, v))
	}
	if f.Contract != nil {
		t.Fatal("guardian turn-in stalled", f.Progress.Message)
	}
}

func playContract(t *testing.T, f *fieldSession, d contractDef, tier int) {
	t.Helper()
	if tier > 1 {
		f.questItem("contract:"+d.ID, tier-1)
		f.Progress.XP = f.rules.Levels[contractLevel(tier)-1]
		f.Progress.Weave = 4
		f.command(fieldOrder{Mode: "party_profiles", Switch: "auto", Hero: f.Lineup[f.Leader]})
		f.rest(&f.Progress)
		for _, id := range []string{"bracken", "starfall", "linden"} {
			f.rollGear(id, 2)
			f.Equipment[len(f.Equipment)-1].Equipped = true
		}
	}
	count := len(f.Equipment)
	pulse(f, fieldCommand{Action: "contract:" + d.ID})
	v := pulse(f, fieldCommand{Action: "contract:depart:" + d.ID})
	if v.ContractID != d.ID || v.Story.ID != d.ID || v.CanSwap {
		t.Fatal("failed to start", v.Message)
	}
	path := filepath.Join(t.TempDir(), "run.json")
	resumed := false
	for tick := range 3000 {
		if f.Contract == nil {
			break
		}
		var cmd fieldCommand
		if v.Combat {
			if v.Focus != nil && f.Contract.owns(v.Target) && v.Focus.Quest == nil {
				t.Fatal("missing contract target", d.ID, v.Target)
			}
			if !resumed {
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				b, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				if b.Contract == nil || *b.Contract != *f.Contract || *b.contractEnemies()[0] != *f.contractEnemies()[0] {
					t.Fatal("lost active contract")
				}
				f = b
				resumed = true
			}
			if tick%8 == 0 && v.Remaining <= 0 {
				e := f.foe(f.Target)
				ready := func(id string) bool {
					for _, skill := range v.Skills {
						if skill.ID == id {
							return !skill.Locked && skill.Reason == ""
						}
					}
					return false
				}
				injured := false
				for _, member := range v.Party {
					if member.HP > 0 && member.HP*5 < member.MaxHP*3 {
						injured = true
					}
				}
				counter := ""
				if e != nil && !f.shieldCoversImpact(e) {
					for _, skill := range v.Skills {
						if skill.Counter {
							counter = skill.ID
							break
						}
					}
				}
				switch {
				case e == nil:
				case counter != "":
					cmd.Action = counter
				case v.Party[v.Leader].DodgeExit != nil:
					cmd = fieldCommand{Go: true, point: *v.Party[v.Leader].DodgeExit}
				case injured && ready("mend"):
					cmd.Action = "mend"
				case e.dist(f.anchor()) > 2.3:
					cmd.Action = "engage:" + e.ID
				case ready("slash") && f.Mana[tank] >= 20:
					cmd.Action = "slash"
				case ready("spark") && f.Mana[striker] >= 18:
					cmd.Action = "spark"
				}
			}
		} else if f.Contract.Ready {
			cmd = contractTurnIn(t, f, v)
		} else if f.pending == "" && f.Contract.Channel == 0 && f.Contract.Wave == 0 {
			goal := f.contractGoal()
			if !f.near(goal) {
				cmd = fieldCommand{Go: len(f.path) == 0, point: goal.point}
			} else {
				cmd.Action = v.Story.Action
			}
		}
		if f.remoteQuestAction(cmd.Action) {
			t.Fatal("out of reach", cmd.Action)
		}
		v = pulse(f, cmd)
	}
	if f.Contract != nil || f.Marks["contract:"+d.ID] != tier || f.anchor() != f.rules.Spawn || len(f.Equipment) != count+1 {
		t.Fatalf("incomplete contract at %.1fs %v HP %v, %q, %s", f.Elapsed, f.anchor(), f.Progress.HP, v.Message, v.Objective)
	}
	t.Logf("%.1fs %s", f.Elapsed, v.Message)
	if !resumed {
		t.Fatal("no combat")
	}
}
func TestFieldContractExit(t *testing.T) {
	f := fresh(t)
	f.contractAction("alden")
	if f.Contract != nil {
		t.Fatal("started before qualifying")
	}
	f = contractParty(t, "alden")
	f.contractAction("alden")
	backup := f.Contract.Backup
	f.contractAction("leave")
	if f.Contract != nil || f.anchor() != f.rules.Spawn {
		t.Fatal("could not leave")
	}
	for _, old := range backup {
		e := f.foe(old.ID)
		if e == nil || *e != old {
			t.Fatal("patrol was not restored")
		}
	}
}

func TestEliteLivery(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		f := contractParty(t, d.ID)
		pulse(f, fieldCommand{Action: "contract:" + d.ID})
		pulse(f, fieldCommand{Action: "contract:depart:" + d.ID})
		for i, stage := range d.Stages {
			if stage.Kind == "" {
				continue
			}
			f.Contract.Index = i
			f.spawnWave()
			enemy := f.contractEnemies()[0]
			if enemy.Livery != stage.Livery || (enemy.Livery != "") != (stage.Elite != "") {
				t.Fatalf("%s stage %d: %q has livery %q", d.ID, i, enemy.Name, enemy.Livery)
			}
		}
	}
}

func TestContractWaveTracker(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			f.contractAction(d.ID)
			for index, stage := range d.Stages {
				if stage.Waves < 2 {
					continue
				}
				f.Contract.Index = index
				if f.frame(false).Story.Wave != nil {
					t.Fatal("announced wave before engagement")
				}
				f.warp(f.contractGoal().point)
				f.spawnWave()
				f.questItem("settled:"+d.ID, offerAid)
				helped := f.frame(false).Story.Wave
				if stage.Waves == 2 && helped != nil || stage.Waves > 2 && (helped == nil || helped.Total != stage.Waves-1) {
					t.Fatal("tracker ignored local aid", helped)
				}
				delete(f.Marks, "settled:"+d.ID)
				size := 1
				if stage.Partner != "" {
					size++
				}
				for number := 1; number <= stage.Waves; number++ {
					for i, enemy := range f.contractEnemies() {
						if i == size {
							break
						}
						f.Target = ""
						wave := f.frame(false).Story.Wave
						if wave == nil || *wave != (contractWave{Number: number, Total: stage.Waves, Left: size - i}) {
							t.Fatal("incorrect wave without target", wave)
						}
						enemy.HP = 0
						f.contractKill(enemy)
					}
					if number == stage.Waves {
						break
					}
					v := f.frame(false)
					if v.Reinforcements == nil || v.Story.Wave == nil || *v.Story.Wave != (contractWave{Number: number + 1, Total: stage.Waves, Incoming: true}) {
						t.Fatal("wrong incoming wave", v.Story.Wave)
					}
					f.ReturningGrace = 1
					if protected := f.frame(false); protected.Story.Wave != nil || protected.Reinforcements != nil {
						t.Fatal("wave shown during recovery")
					}
					f.ReturningGrace = 0
					f.contractTick(reinforcementDelay)
				}
				if f.frame(false).Story.Wave != nil {
					t.Fatal("wave remained after final kill")
				}
				return
			}
			t.Fatal("no multi-wave stage")
		})
	}
}

func TestVeteranWaveLevels(t *testing.T) {
	book := fresh(t).contractBook
	count := 0
	for _, d := range book {
		for cleared, level := range []int{6, 8, 10} {
			f := contractParty(t, d.ID)
			f.questItem("contract:"+d.ID, cleared)
			f.contractAction(d.ID)
			if f.Contract == nil || f.Contract.Tier != cleared+1 {
				t.Fatal(d.ID, "failed to start tier", cleared+1)
			}
			for index := range d.Stages {
				f.Contract.Index = index
				stage := f.contractStage()
				if stage.Kind == "" {
					continue
				}
				for wave := range max(1, stage.Waves) {
					count += checkContractWave(t, f, wave, level)
				}
			}
		}
	}
	t.Logf("%d spawns in %d contract regions across three tiers", count, len(book))
}

func checkContractWave(t *testing.T, f *fieldSession, wave, level int) int {
	t.Helper()
	type strength struct{ health, power, xp int }
	var baseline [2]strength
	stage := f.contractStage()
	kinds := []string{stage.Kind}
	if stage.Partner != "" {
		kinds = append(kinds, stage.Partner)
	}
	c := f.Contract
	for company := 6; company <= len(f.rules.Levels); company++ {
		f.Progress.XP = f.rules.Levels[company-1]
		c.Wave = wave
		f.spawnWave()
		enemies := f.contractEnemies()
		if company == 6 {
			for i := range kinds {
				credit := f.focusCredit(enemies[i])
				if credit == nil || credit.Goal != len(kinds) || credit.Count != 0 {
					t.Fatal("incorrect wave size", credit)
				}
			}
			if len(kinds) == 2 {
				hp := enemies[0].HP
				enemies[0].HP = 0
				if left := f.focusCredit(enemies[1]); left == nil || left.Count != 1 || f.focusCredit(enemies[0]) != nil {
					t.Fatal("incorrect remaining wave", left)
				}
				enemies[0].HP = hp
			}
		}
		for slot, kind := range kinds {
			e := enemies[slot]
			spec := f.combatSpec(e.fieldEnemy)
			got := strength{e.MaxHP, spec.Power, spec.XP}
			if company == 6 {
				baseline[slot] = got
			}
			if e.Kind != kind || e.Level != level || got != baseline[slot] || got.health <= 0 || got.power <= 0 {
				t.Fatalf("%s tier %d stage %d wave %d company %d got %s level %d %+v, want %s level %d %+v", c.ID, c.Tier, c.Index, wave+1, company, e.Kind, e.Level, got, kind, level, baseline[slot])
			}
		}
	}
	return len(kinds)
}

func TestContractKillExperience(t *testing.T) {
	type strength struct{ level, hp, power int }
	for tier, wantLevel := range []int{6, 8, 10} {
		for _, champion := range []bool{false, true} {
			var expected strength
			for _, company := range []int{6, 10, 15} {
				f := contractParty(t, "alden")
				f.Progress.XP = f.rules.Levels[company-1]
				f.questItem("contract:alden", tier)
				f.contractAction("alden")
				if f.Contract == nil || f.Contract.Tier != tier+1 {
					t.Fatal("missing contract", tier+1)
				}
				stages := f.contract("alden").Stages
				if champion {
					f.Contract.Index = len(stages) - 1
				} else {
					for f.contractStage().Kind == "" {
						f.Contract.Index++
					}
				}
				if (f.contractStage().Elite != "") != champion {
					t.Fatal("unexpected stage")
				}
				f.warp(f.contractGoal().point)
				f.spawnWave()
				e := f.contractEnemies()[0]
				spec := f.combatSpec(e.fieldEnemy)
				got := strength{e.Level, e.MaxHP, spec.Power}
				if company == 6 {
					expected = got
				}
				if got.level != wantLevel || got != expected || got.hp <= 0 || got.power <= 0 {
					t.Fatalf("tier %d champion %t company %d got %+v, expected %+v", tier+1, champion, company, got, expected)
				}
				id := f.Lineup[0]
				track := f.Masteries[id]
				track.Rested = 3 * restUnit
				f.Masteries[id] = track
				before, gold := f.Progress.XP, f.Gold
				xp := killXP(company, wantLevel, spec.XP)
				gray := company == 15 && wantLevel <= 8
				if (xp == 0) != gray {
					t.Fatal("unexpected kill XP", company, wantLevel, xp)
				}
				personal := killXP(f.heroLevel(id), wantLevel, spec.XP)
				bonus := min(personal, 3)
				f.hit(e, 0, e.HP, "link")
				f.reply("reply:contract:claim")
				if e.HP != 0 || f.Contract == nil || f.Contract.Ready != champion || f.Marks["contract:alden"] != tier || f.Gold != gold {
					t.Fatalf("defeat paid a turn-in or failed to advance, tier %d champion %t", tier+1, champion)
				}
				if got, want := f.Progress.XP-before, xp+min(xp, bonus); got != want {
					t.Errorf("tier %d champion %t company %d earned %d XP, want %d", tier+1, champion, company, got, want)
				}
				after := f.Masteries[id]
				if after.Training != track.Training+personal+bonus || after.Rested != track.Rested-int64(bonus)*restUnit {
					t.Errorf("tier %d champion %t %s earned %d training with %d rest left, want %d and %d", tier+1, champion, id, after.Training-track.Training, after.Rested/restUnit, personal+bonus, 3-bonus)
				}
			}
		}
	}
}

func TestEarnedReliefContracts(t *testing.T) {
	src := os.Getenv("KITHLANDS_RELIEF_MINT")
	if src == "" {
		t.Skip("requires the unconverted level 15 Mint party")
	}
	for _, id := range []string{"alden", "rook", "mira"} {
		t.Run(id, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, src, id)
			c := p.campaign
			recallDrillPilot(c)
			c.pressure = &partyPressure{}
			start := c.f.Elapsed
			for tier := 1; tier <= reliefTier; tier++ {
				if c.f.contractTier(id) != tier {
					t.Fatal("wrong tier", tier, c.f.contractTier(id))
				}
				if tier == reliefTier {
					save("ready")
				}
				c.mission("contract", id)
				t.Logf("Finished %s tier %d in %.1fs total, %d encounters, low %d%%, %d downs", id, tier, c.f.Elapsed-start, c.encounters, c.low, c.downs)
			}
			save("home")
			if c.f.Marks["contract:"+id] != reliefTier || c.wipes != 0 {
				t.Fatal("missed last turn-in")
			}
		})
	}
}

func TestReliefBooking(t *testing.T) {
	f := contractParty(t, "alden")
	f.questItem("contract:alden", 3)
	f.Progress.XP = f.rules.Levels[13]
	f.contractCommand("alden")
	if f.contractTier("alden") != 3 || f.bookedContract() != "alden" {
		t.Fatal("early relief offer")
	}
	f.Progress.XP = f.rules.Levels[14]
	f = reloadOrders(t, f)
	if f.contractTier("alden") != 3 {
		t.Fatal("existing booking changed")
	}
	f.contractCommand("cancel:alden")
	f.contractCommand("alden")
	f = reloadOrders(t, f)
	f.contractCommand("depart:alden")
	f = reloadOrders(t, f)
	if f.Contract == nil || f.Contract.Tier != reliefTier {
		t.Fatal("relief booking lost")
	}
	if gold, quality := f.visitPrize("alden", reliefTier, true); gold != 38 || quality != 3 {
		t.Fatal("first relief", gold, quality)
	}
	f.questItem("relief:alden", 1)
	if gold, quality := f.visitPrize("alden", reliefTier, true); gold != 20 || quality != 2 {
		t.Fatal("repeat relief", gold, quality)
	}
}

func TestReliefCarrier(t *testing.T) {
	for _, route := range []int{1, 2} {
		for _, first := range []int{0, 1} {
			f := contractParty(t, "alden")
			f.questItem("contract:alden", 3)
			f.questItem("relic:alden", route)
			f.Progress.XP = f.rules.Levels[14]
			f.contractAction("alden")
			for i, stage := range f.contract("alden").Stages {
				if stage.pairedPatrol() {
					f.Contract.Index = i
					break
				}
			}
			f.spawnWave()
			foes := f.contractEnemies()
			want := len(f.Drops)
			if first == 2-route {
				want++
			}
			f.hit(foes[first], 0, foes[first].HP, "link")
			f = reloadOrders(t, f)
			if len(f.Drops) != want {
				t.Fatal("wrong carrier drop", route, first, len(f.Drops), want)
			}
			other := f.contractEnemies()[1-first]
			f.hit(other, 0, other.HP, "link")
			if len(f.Drops) != want {
				t.Fatal("unexpected second drop", route, first)
			}
		}
	}
}

func TestVeteranReplayPrice(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		f := contractParty(t, "alden")
		f.questItem("contract:alden", 3)
		if legacy {
			f.questItem("booked:alden", 1)
		}
		pay, rank := 10, 1
		if legacy {
			pay, rank = 110, 5
		}
		check := func() {
			t.Helper()
			_, g, q := f.contractReward(f.contract("alden"), 3)
			if g != pay || q != rank {
				t.Fatal(legacy, g, q)
			}
		}
		check()
		if !legacy {
			f.contractCommand("alden")
		}
		f.Progress.XP = f.rules.Levels[14]
		f = reloadOrders(t, f)
		check()
		f.contractCommand("depart:alden")
		f = reloadOrders(t, f)
		if f.Contract == nil || f.Contract.Tier != 3 || f.Contract.Replay == legacy {
			t.Fatal(f.Contract)
		}
		check()
		gold := f.Gold
		f.finishContract(true, false)
		if f.Gold != gold+pay || f.contractTier("alden") != reliefTier || f.Marks["contract:alden"] != 4 {
			t.Fatal(legacy, f.Gold-gold)
		}
	}
}
