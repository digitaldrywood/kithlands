package main

import (
	"path/filepath"
	"testing"
)

func contractParty(t *testing.T, id string) *fieldSession {
	t.Helper()
	f := fresh(t)
	f.Seed = 100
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

func TestFieldContracts(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) { runContract(t, d, 1) })
	}
}
func TestFieldVeteranContracts(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) { runContract(t, d, 3) })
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
		f.Progress.XP = f.rules.Levels[9]
		f.Progress.Weave = 4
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
				switch {
				case e == nil:
				case e.Remaining > 0 && f.Cooldowns["interrupt"] == 0 && f.Mana[tank] >= 8:
					cmd.Action = "interrupt"
				case e.Remaining > 0 && f.Cooldowns["guard"] == 0 && f.Mana[tank] >= 12:
					cmd.Action = "guard"
				case f.Progress.HP[tank] < 40 && f.Cooldowns["mend"] == 0 && f.Mana[healer] >= 23:
					cmd.Action = "mend"
				case e.dist(f.anchor()) > 2.3:
					cmd.Action = "engage:" + e.ID
				case f.Cooldowns["slash"] == 0 && f.Mana[tank] >= 20:
					cmd.Action = "slash"
				case f.Cooldowns["spark"] == 0 && f.Mana[striker] >= 18:
					cmd.Action = "spark"
				}
			}
		} else if f.Contract.Ready {
			cmd = contractTurnIn(t, f, v)
		} else if f.pending == "" && f.Contract.Channel == 0 && f.Contract.Wave == 0 {
			cmd.Action = v.Story.Action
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

func TestVeteranWaveLevels(t *testing.T) {
	for _, tc := range []struct{ company, tier, want int }{{6, 1, 6}, {6, 2, 8}, {6, 3, 10}, {10, 3, 10}, {15, 1, 6}, {15, 2, 8}, {15, 3, 10}} {
		f := contractParty(t, "alden")
		f.Progress.XP = f.rules.Levels[tc.company-1]
		f.questItem("contract:alden", tc.tier-1)
		f.contractAction("alden")
		if f.Contract == nil || f.Contract.Tier != tc.tier {
			t.Fatal("failed to start tier", tc.tier)
		}
		for f.contractStage().Kind == "" {
			f.Contract.Index++
		}
		f.spawnWave()
		if got := f.contractEnemies()[0].Level; got != tc.want {
			t.Errorf("company %d tier %d enemy %d, want %d", tc.company, tc.tier, got, tc.want)
		}
	}
}
