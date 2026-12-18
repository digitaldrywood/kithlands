package main

import "testing"

func TestFieldAncestry(t *testing.T) {
	for _, h := range fresh(t).heroes {
		t.Run(h.ID, func(t *testing.T) {
			f := fresh(t)
			f.unlock("rook")
			f.unlock("mira")
			f.unlock(h.ID)
			f.awardXP(f.rules.Levels[5])
			f.swap(h.ID)
			leader := f.roleIndex(f.roleOrder(h.Role))
			v := pulse(f, fieldCommand{Leader: &leader})
			if len(v.Skills) != 9 {
				t.Fatal("missing ancestry action")
			}
			s := v.Skills[8]
			for _, member := range v.Party {
				found := false
				for _, hero := range v.Roster {
					if hero.ID == member.HeroID {
						found = hero.LineageID != "" && hero.LineageID == f.rules.Ancestry[member.HeroID].ID
					}
				}
				if !found {
					t.Fatalf("missing handoff skill for %s", member.HeroID)
				}
			}
			if s.Locked || s.Owner != leader || s.ID != f.rules.Ancestry[h.ID].ID {
				t.Fatal("wrong leader skill", s)
			}
			f.Progress.HP[leader] -= 10
			hp := f.Progress.HP[leader]
			f.Mana[leader] = 48
			for i := range f.Attack {
				f.Attack[i] = 10
			}
			e := &f.Foes[0]
			e.HP = 500
			e.MaxHP = 500
			e.Timer = 10
			e.point = f.anchor().add(point{2, 0})
			before := e.dist(f.anchor())
			v = pulse(f, fieldCommand{Target: e.ID, Action: s.ID})
			if v.Skills[8].Remaining <= 0 || len(v.Events) == 0 || v.Events[0].Kind != s.ID || v.Events[0].Radius <= 0 || v.Events[0].Duration <= 0 {
				t.Fatal("missing cast feedback", v.Message, v.Events)
			}
			switch s.ID {
			case "rally":
				if f.Haste <= 0 {
					t.Fatal("no rally")
				}
			case "caldera":
				after := e.HP
				for range 11 {
					pulse(f, fieldCommand{})
				}
				if e.HP >= after {
					t.Fatal("no second burst")
				}
			case "moonwell":
				if f.Mana[leader] < 80 {
					t.Fatal("no mana")
				}
			case "bedrock":
				if f.Shield <= 0 {
					t.Fatal("no shield")
				}
			case "tide":
				if f.Shield <= 0 || f.Progress.HP[leader] <= hp {
					t.Fatal("no restorative shield")
				}
			case "gale":
				if e.dist(f.anchor()) <= before {
					t.Fatal("no knockback")
				}
			case "rime", "quake":
				if e.Stun <= 0 {
					t.Fatal("no stun")
				}
			case "roots":
				if e.Bind <= 0 || e.Status != "Rooted" {
					t.Fatal("no roots")
				}
			default:
				t.Fatal(s.ID)
			}
			if leader != 0 {
				first := 0
				v = pulse(f, fieldCommand{Leader: &first, Action: s.ID})
				if v.Skills[8].ID == s.ID || v.Skills[8].Remaining != 0 {
					t.Fatal("cooldown followed wrong hero")
				}
				v = pulse(f, fieldCommand{Leader: &leader})
				if v.Skills[8].Remaining == 0 {
					t.Fatal("hero swap reset cooldown")
				}
			}
		})
	}
}

func TestTideCasterSwap(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("fenn")
	f.unlock("brin")
	f.awardXP(f.rules.Levels[5])
	f.swap("fenn")
	f.Leader = healer
	f.rest(&f.Progress)
	f.Progress.HP[0] = 1
	f.useHeritage(f.ancestralAbility())
	if f.Tide == nil {
		t.Fatal("missing surge", f.Progress.Message)
	}
	pulseBefore := *f.Tide
	f.step(fieldCommand{Action: "swap:brin"}, f.last)
	if f.Lineup[tank] != "brin" || f.Tide == nil || *f.Tide != pulseBefore {
		t.Fatal("unrelated swap changed surge", f.Lineup, f.Tide)
	}
	f.step(fieldCommand{Action: "swap:mira"}, f.last)
	if f.Lineup[healer] != "mira" {
		t.Fatal("did not replace Fenn")
	}
	path := t.TempDir() + "/after-swap.json"
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if g.Tide != nil || f.Tide != nil {
		t.Fatal("Mira inherited Fenn’s surge")
	}
	f.Tide = &pulseBefore
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err = testGame(t).newField(fieldShared, path)
	if err != nil || g.Tide != nil || g.Lineup != f.Lineup {
		t.Fatal("stale caster prevented recovery", err)
	}
	f.Tide.Next = -1
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	if _, err := testGame(t).newField(fieldShared, path); err == nil {
		t.Fatal("invalid pulse timer accepted")
	}
}

func TestGlasshouseTideResume(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("fenn")
	f.awardXP(f.rules.Levels[5])
	f.swap("fenn")
	for i, id := range f.Lineup {
		if id == "fenn" {
			f.Leader = i
		}
	}
	f.rest(&f.Progress)
	f.Progress.HP[0] = 1
	f.Progress.HP[1] = 0
	f.useHeritage(f.ancestralAbility())
	if f.Tide == nil || f.Progress.HP[0] <= 1 {
		t.Fatal("missing surge", f.Progress.Message)
	}
	hp := f.Progress.HP[0]
	f.handoff(0)
	f.tideTick(.75)
	path := t.TempDir() + "/tide.json"
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if g.Progress.HP[0] != hp || g.Tide == nil || g.Tide.Next != .25 {
		t.Fatal("lost or repeated surge", g.Tide)
	}
	g.tideTick(.25)
	if g.Progress.HP[0] != hp+2 || g.Tide.Ticks != 2 || g.Progress.HP[1] != 0 {
		t.Fatal("bad first pulse", g.Progress.HP)
	}
	g.tideTick(2)
	if g.Progress.HP[0] != hp+6 || g.Tide != nil || g.Progress.HP[1] != 0 {
		t.Fatal("bad final pulse", g.Progress.HP)
	}
	f.recall()
	if f.Tide != nil {
		t.Fatal("tide survived recall")
	}
}
