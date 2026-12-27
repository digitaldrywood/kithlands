package main

import (
	"slices"
	"strings"
	"testing"
)

func TestBoonCards(t *testing.T) {
	f := fresh(t)
	if len(f.boonCards()) != 0 {
		t.Fatal("unexpected starter boon")
	}
	f.Haste = 1.7
	f.Shield = .02
	f.Buffs["Ember"] = f.Elapsed + 6.2
	f.Buffs["Hearth loaf"] = f.Elapsed + 64
	f.Buffs["Moonlight"] = f.Elapsed
	f.give(f.rescue.Reward.ID, 1)
	v := f.frame(false)
	if len(v.Benefits) != 5 {
		t.Fatalf("unexpected boon list %+v", v.Benefits)
	}
	for _, want := range []struct {
		name    string
		seconds int
		effect  string
	}{
		{"Rallied", 2, "60%"},
		{"Guarded", 1, "quarter"},
		{"Ember", 7, "+4 power"},
		{"Hearth loaf", 64, "+8 armor"},
		{f.rescue.Reward.Name, 0, "1 extra mana"},
	} {
		i := slices.IndexFunc(v.Benefits, func(b boonCard) bool { return b.Name == want.name })
		if i < 0 || v.Benefits[i].Seconds != want.seconds || !strings.Contains(v.Benefits[i].Description, want.effect) {
			t.Fatalf("incorrect %s %+v", want.name, v.Benefits)
		}
	}
	f.Elapsed += 64
	f.Haste = 0
	f.Shield = 0
	if list := f.boonCards(); len(list) != 1 || list[0].ID != f.rescue.Reward.ID {
		t.Fatal("expired benefits remain", list)
	}
}

func TestBlessingProgression(t *testing.T) {
	f := fresh(t)
	if len(f.blessings) != 12 {
		t.Fatal("one blessing per class", len(f.blessings))
	}
	actions := f.blessingActions()
	if len(actions) != 1 || actions[0].Seconds != -1 || !strings.Contains(actions[0].Reason, "level 4") {
		t.Fatal("missing starter preview", actions)
	}
	before := f.Mana
	f.castBlessing("alden:alden")
	if f.Mana != before || len(f.boonCards()) != 0 {
		t.Fatal("unearned blessing")
	}
	f.Progress.XP = f.rules.Levels[3]
	f.rest(&f.Progress)
	f.castBlessing("alden:rook")
	if f.Mana != before || len(f.boonCards()) != 0 {
		t.Fatal("cast on an absent hero")
	}
	f.Mana[0] = 1
	f.castBlessing("alden:alden")
	if f.Mana[0] != 1 || len(f.boonCards()) != 0 {
		t.Fatal("ignored mana cost")
	}
	f.Mana[0] = 100
	pulse(f, fieldCommand{Action: actions[0].Command})
	if a := f.blessingActions()[0]; a.Seconds != 300 || !strings.Contains(a.Source, "Self") || a.Reason == "" {
		t.Fatal("missing active timer and shared recovery", a)
	}
	f.tickCooldowns(300)
	if len(f.boonCards()) != 0 || f.blessingActions()[0].Seconds != -1 {
		t.Fatal("expired blessing still active")
	}
}

func TestPartyBlessings(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.XP = f.rules.Levels[3]
	f.rest(&f.Progress)
	f.Mana = [3]float64{100, 100, 100}
	if actions := f.blessingActions(); len(actions) != 9 {
		t.Fatal("all caster and target pairs", len(actions))
	}
	p, a, m := f.bonus(1)
	f.Cooldowns["blessing:rook:ward:brin"] = 40
	f.castBlessing("alden:rook")
	if f.Cooldowns["blessing:rook:ward:brin"] != 0 || f.Mana[0] != 88 {
		t.Fatal("did not replace the old guard blessing", f.Progress.Message)
	}
	f.castBlessing("alden:alden")
	if f.Mana[0] != 88 || len(f.boonCards()) != 1 {
		t.Fatal("shared recovery bypass")
	}
	f.castBlessing("rook:rook")
	f.castBlessing("mira:rook")
	if pow, arm, mana := f.bonus(1); pow != p+2 || arm != a+3 || mana != m+1 {
		t.Fatal("missing party bonuses", pow, arm, mana, f.boonCards())
	}
	if pow, arm, mana := f.blessingBonus("alden"); pow != 0 || arm != 0 || mana != 0 {
		t.Fatal("benefits leaked to another hero")
	}
	f.Leader = 1
	f = reloadOrders(t, f)
	if cards := f.boonCards(); len(cards) != 3 {
		t.Fatal("blessings lost on reload", cards)
	}
	f.tickCooldowns(4)
	f.Progress.HP[2] = 0
	f.castBlessing("rook:mira")
	f.castBlessing("mira:alden")
	if len(f.boonCards()) != 3 {
		t.Fatal("downed hero cast or received a blessing")
	}
	f.tickCooldowns(296)
	if pow, arm, mana := f.bonus(1); pow != p || arm != a || mana != m {
		t.Fatal("expired bonus still affecting gear")
	}
}
