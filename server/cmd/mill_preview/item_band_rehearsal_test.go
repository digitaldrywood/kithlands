package main

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestBandEnhancedSlots(t *testing.T) {
	f := fresh(t)
	f.awardXP(f.rules.Levels[14])
	proposeTwenty(t, f)
	tiers := f.economy.WearTiers
	early, late := &tiers[len(tiers)-2], &tiers[len(tiers)-1]
	early.Enhanced = []string{"main_hand", "body", "feet"}
	for _, bad := range [][]string{{"main_hand", "body"}, {"main_hand", "body", "feet", "body"}, {"main_hand", "body", "feet", "third_hand"}} {
		late.Enhanced = bad
		if f.checkWearTiers() == nil {
			t.Fatal("accepted invalid enhancement", bad)
		}
	}
	late.Enhanced = append(slices.Clone(early.Enhanced), "off_hand", "head", "hands")
	if err := f.checkWearTiers(); err != nil {
		t.Fatal(err)
	}
	for _, level := range []int{18, 20} {
		upgraded, flat, items := 0, 0, 0
		for _, origin := range f.heroes {
			for _, class := range origin.Paths {
				hero := f.specialize(origin, class)
				kit := gearLoadout{worn: map[string]fieldItem{}}
				for i, slot := range f.economy.GearSlots {
					base := f.classPiece(hero, slot.ID)
					piece := f.gearAtSerial(base.ID, 0, 0, 15, 112+i)
					kit.add(piece)
					kit.worn[slot.ID] = piece
				}
				var pieces []fieldItem
				gains := 0
				for i, slot := range f.economy.GearSlots {
					base := f.classPiece(hero, slot.ID)
					piece := f.gearAtSerial(base.ID, 0, 0, level, 112+i)
					pieces = append(pieces, piece)
					change := f.comparison(piece, &kit)
					gain := change.Haste + change.Ward
					if gain < 0 || gain > 1 || change.Haste < 0 || change.Ward < 0 || change.Power < 0 || change.Armor < 0 {
						t.Fatal("invalid gear change", class, slot, change)
					}
					if change.Power+change.Armor+gain == 0 {
						flat++
					}
					upgraded += gain
					gains += gain
					items++
				}
				if gains != map[int]int{18: 3, 20: 6}[level] {
					t.Fatal("incorrect secondary budget", class, level, gains)
				}
				raw, err := json.Marshal(pieces)
				if err != nil {
					t.Fatal(err)
				}
				var restored []fieldItem
				if err := json.Unmarshal(raw, &restored); err != nil {
					t.Fatal(err)
				}
				if err := f.restoreItems(restored); err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(pieces, restored) {
					t.Fatal("changed outfit on reload", class)
				}
				restored[0].Ward += 1
				if err := f.restoreItems(restored); err == nil {
					t.Fatal("forged secondary accepted")
				}
			}
		}
		t.Logf("ENHANCED level=%d upgrades=%d flat=%d total=%d", level, upgraded, flat, items)
	}
}
