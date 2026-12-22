package main

import "testing"

// The manual bar orders the whole party. The original spell keeps its
// paid channel and target while the tank reacts to a different attacker.
func TestCounterDuringChannel(t *testing.T) {
	for _, spell := range []string{"spark", "mend"} {
		for _, reaction := range []string{"interrupt", "guard"} {
			t.Run(spell+"/"+reaction, func(t *testing.T) {
				f, original := profileParty(t)
				f.Progress.HP[tank] = 8
				attacker := &f.Foes[1]
				attacker.point = original.point
				attacker.Chasing, attacker.HP, attacker.MaxHP = true, 900, 900
				f.markCast(attacker, "Sweep", 2, 3, f.anchor())
				if reaction == "guard" {
					f.Cooldowns["interrupt"] = 3
				}
				wantMana := f.Mana
				channel := f.readiness(f.ability(f.tacticSkill(spell)))
				wantMana[channel.Owner] -= float64(channel.Cost)
				f.cast(spell)
				paid := f.Casting
				if paid.Remaining <= 0 || f.CastTarget != original.ID || f.Mana != wantMana {
					t.Fatalf("failed to start %s: %+v", spell, channel)
				}
				f.selectTarget(attacker.ID)
				frame := f.frame(false)
				if frame.fieldCast != paid || frame.Target != attacker.ID {
					t.Fatal("switching targets lost the manual channel")
				}
				var counter fieldSkill
				for _, s := range frame.Skills {
					if s.Counter {
						if counter.ID != "" {
							t.Fatal("multiple suggested counters")
						}
						counter = s
					}
				}
				if counter.ID != reaction || counter.Owner != tank || counter.Reason != "" {
					t.Fatalf("want ready %s, got %+v", reaction, counter)
				}
				wantMana[tank] -= float64(counter.Cost)
				f.cast(reaction)
				f.cast(reaction) // Pressing again during cooldown cannot pay or resolve twice.
				if f.Mana != wantMana || f.Cooldowns[reaction] != counter.Cooldown {
					t.Fatalf("wrong payment: got %v, want %v, cooldown %v", f.Mana, wantMana, f.Cooldowns[reaction])
				}
				if f.Casting != paid || f.CastID != spell || f.CastTarget != original.ID || f.Target != attacker.ID {
					t.Fatal("counter replaced or redirected the paid spell")
				}
				if reaction == "guard" {
					if f.Shield <= 0 || !liveBlast(attacker) {
						t.Fatal("guard must shield without interrupting")
					}
				} else if liveBlast(attacker) || attacker.Stun <= 0 {
					t.Fatal("did not interrupt the selected attacker")
				}
				if original.HP != 900 || f.Progress.HP[tank] != 8 {
					t.Fatal("counter released the channel early")
				}
				f.finishCast()
				if spell == "spark" && original.HP >= 900 || spell == "mend" && f.Progress.HP[tank] <= 8 {
					t.Fatal("original spell failed to land")
				}
			})
		}
	}
}

func TestStewardParallelMend(t *testing.T) {
	for _, mode := range []string{"wait", "order", "handoff"} {
		t.Run(mode, func(t *testing.T) {
			f := stewardParty(t)
			boss := f.foe("lock_captain")
			f.Target = boss.ID
			f.Members[healer] = f.anchor().add(point{X: -3})
			f.Members[striker] = f.Members[healer]
			f.Attack = [3]float64{10, 10, 10}
			p := f.profilePair(healer).Boss
			p.Moves = []string{}
			setProfile(t, f, healer, "boss", p)
			f.markCast(boss, "Sweep", 1.7, 1, f.anchor())
			f.Progress.HP[tank] = f.incomingDamage(boss, tank, f.announcedPower(boss), true, false)
			command := func(action string) { f.step(fieldCommand{Action: action}, f.last) }
			command("spark")
			pulse(f, fieldCommand{})
			pulse(f, fieldCommand{})
			paid := f.Casting
			if paid.Remaining <= 0 || !f.frame(false).Party[tank].ImpactLethal {
				t.Fatal("missing initial danger", paid, f.Progress.HP)
			}
			if mode != "wait" {
				before := f.Mana
				command("mend:" + f.Lineup[tank])
				if f.Casting != paid || f.CastTarget != boss.ID || f.Mana[striker] != before[striker] || f.Mana[healer] >= before[healer] || f.incomingMend()[tank] == 0 {
					t.Fatal("could not order emergency heal during attack", f.Progress.Message, f.CastTarget, f.Support)
				}
				after := f.Mana
				command("mend")
				if f.Mana != after {
					t.Fatal("paid twice")
				}
			}
			start := boss.HP
			for step := range 19 {
				cmd := fieldCommand{}
				if mode == "handoff" && (step == 2 || step == 6) {
					next := healer
					if step == 6 {
						next = tank
					}
					cmd.Leader = &next
				}
				if mode == "wait" && f.Casting.Remaining <= 0 && f.Progress.HP[tank] > 0 {
					cmd.Action = "mend"
				}
				pulse(f, cmd)
				if cmd.Leader != nil && f.Leader != *cmd.Leader {
					t.Fatal("failed handoff", step, f.Leader)
				}
			}
			t.Log("HP", f.Progress.HP, "boss damage", start-boss.HP)
			if (f.Progress.HP[tank] == 0) != (mode == "wait") || boss.HP >= start {
				t.Fatal("unexpected rescue or lost attack", f.Progress.Message)
			}
		})
	}
}

func TestCounterBusyOwner(t *testing.T) {
	f, e := profileParty(t)
	f.markCast(e, "Sweep", 2, 3, f.anchor())
	// Simulate a noninstant tank ability to isolate ownership from cooldowns.
	f.CastID, f.CastTarget = "slash", e.ID
	f.Casting = fieldCast{Cast: "Sweep", Duration: 2, Remaining: 1}
	cast, mana := f.Casting, f.Mana
	for _, s := range f.frame(false).Skills {
		if s.ID == "guard" || s.ID == "interrupt" {
			if s.Counter || s.Reason == "" {
				t.Fatalf("busy tank offered %s", s.ID)
			}
			f.cast(s.ID)
		}
	}
	if f.Casting != cast || f.Mana != mana || f.Shield > 0 || !liveBlast(e) {
		t.Fatal("busy tank reacted during own channel")
	}
}

func TestPotionDuringCompanionCast(t *testing.T) {
	for _, spell := range []string{"spark", "mend"} {
		t.Run(spell, func(t *testing.T) {
			f, target := profileParty(t)
			f.Progress.HP[tank] = 1
			f.Progress.Potions = 2
			f.cast(spell)
			paid, mana := f.Casting, f.Mana
			owner := f.manualCaster()
			if owner <= tank || paid.Remaining <= 0 {
				t.Fatalf("missing companion cast %s", spell)
			}
			var potion fieldSkill
			for _, s := range f.frame(false).Skills {
				if s.ID == "potion" {
					potion = s
					break
				}
			}
			if potion.Reason != "" || potion.Potion == nil || potion.Potion.Recipient != tank {
				t.Fatalf("idle leader cannot use potion: %+v", potion)
			}
			first := len(f.events)
			f.cast("potion")
			hp := f.Progress.HP[tank]
			events := f.events[first:]
			if len(events) != 1 || !events[0].Passive || events[0].Kind != "mend" || events[0].Amount != 1-hp {
				t.Fatalf("expected recovery without a casting gesture: %+v", events)
			}
			if hp <= 1 || f.Progress.Potions != 1 || f.Cooldowns["potion"] <= 0 {
				t.Fatal("missing potion recovery", f.Progress.Message)
			}
			f.cast("potion")
			if f.Casting != paid || f.CastTarget != target.ID || f.Mana != mana || f.Progress.Potions != 1 || f.Progress.HP[tank] != hp {
				t.Fatal("potion displaced or double charged the spell or potion")
			}
			f.handoff(owner)
			delete(f.Cooldowns, "potion")
			f.Progress.HP[tank] = 1
			f.cast("potion")
			if f.Progress.Potions != 1 || f.Progress.HP[tank] != 1 || f.Casting != paid {
				t.Fatal("caster used a potion during their own spell")
			}
			f.finishCast()
			if spell == "spark" && target.HP >= 900 || spell == "mend" && f.Progress.HP[tank] <= 1 {
				t.Fatal("paid cast did not land")
			}
		})
	}
}

func TestCounterDoesNotUnlockOtherActions(t *testing.T) {
	f, e := profileParty(t)
	f.Progress.HP[tank] = 8
	f.cast("mend")
	paid, mana := f.Casting, f.Mana
	if paid.Remaining <= 0 {
		t.Fatal("missing Mend channel")
	}
	f.markCast(e, "Sweep", 2, 3, f.anchor())
	for _, id := range []string{"slash", "spark", "rush", "retreat"} {
		s := f.readiness(f.ability(f.tacticSkill(id)))
		if s.Reason != "Finish casting first." {
			t.Fatalf("%s did not respect channel: %+v", id, s)
		}
		f.cast(id)
		if f.Casting != paid || f.CastID != "mend" || f.CastTarget != e.ID || f.Mana != mana || f.Cooldowns[id] > 0 || !liveBlast(e) {
			t.Fatalf("%s executed during Mend", id)
		}
	}
}
