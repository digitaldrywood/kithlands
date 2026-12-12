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
