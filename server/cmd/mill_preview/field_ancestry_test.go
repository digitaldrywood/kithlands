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
