package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRoadSupplyChoice(t *testing.T) {
	f := fresh(t)
	f.setCount("ration", 1)
	f.setCount("midsummer_pike", 1)
	f.memories = append(f.memories, questDef{ID: "waiting_crew", Name: "Waiting crew", Item: "ration", Goal: 1})
	f.questItem("accepted:waiting_crew", 1)
	for _, held := range []int{1, 2, 1} {
		f.setCount("ration", held)
		v := f.frame(false)
		for _, id := range []string{"ration", "midsummer_pike"} {
			i := slices.IndexFunc(v.Inventory, func(m fieldItem) bool { return m.ID == id })
			if i < 0 {
				t.Fatal("missing supply", id)
			}
			item := v.Inventory[i]
			if item.ManualSupply != (id == "midsummer_pike" || held == 1) || item.UseBlock != "" || f.count(id) != item.Quantity {
				t.Fatal("incorrect recovery choice", held, item)
			}
			if id == "ration" && !strings.Contains(item.Description, "Quests need 1") {
				t.Fatal("missing promised count", item)
			}
		}
	}
	f.Progress.HP[0] = 1
	f.startSupply("ration")
	if f.supply.Cast == "" || f.count("ration") != 0 {
		t.Fatal("manual use should remain available")
	}
}

func TestTravelProvisions(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("hearth").point)
	f.Trades["Cooking"] = 50
	if len(f.economy.Provisions) != 3 {
		t.Fatal("missing courses")
	}
	for _, r := range f.economy.Provisions {
		for id, n := range r.Needs {
			f.give(id, 2*n)
		}
	}
	f.Buffs["Well fed"] = f.Elapsed + 999
	p, a, m := f.bonus(0)
	for _, id := range []string{"road_loaf", "road_pike", "road_cordial"} {
		r := f.economy.Provisions[id]
		f.commerce("make:" + id)
		v := f.frame(false)
		if f.PackedMeal != id || v.Inventory[0].Serve != "serve:"+id || f.Buffs[r.Output] > 0 {
			t.Fatal("meal not packed", id, f.Progress.Message)
		}
		for _, entry := range v.Recipes {
			if entry.Provision && (entry.CanMake || !entry.Full || entry.Lot != nil) {
				t.Fatal("overwriting packed meal", entry.ID)
			}
		}
		for _, other := range f.economy.Provisions {
			for key := range other.Needs {
				qty := f.count(key)
				f.commerce("make:" + other.ID)
				if f.PackedMeal != id || f.count(key) != qty {
					t.Fatal("overwrite took ingredients")
				}
			}
		}
		f.warp(f.place("market").point)
		f.commerce("sell:" + id)
		f.commerce("serve:unknown")
		f.Foes[0].Chasing = true
		f.commerce("serve:" + id)
		f.Foes[0].Chasing = false
		if f.PackedMeal != id {
			t.Fatal("lost meal")
		}
		path := filepath.Join(t.TempDir(), "provisions.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		f = g
		if f.PackedMeal != id {
			t.Fatal("lost packed food on reload")
		}
		f.commerce("serve:" + id)
		pow, arm, mana := f.bonus(0)
		effect := f.economy.Effects[r.Output]
		if f.PackedMeal != "" || slices.ContainsFunc(f.frame(false).Inventory, func(g fieldItem) bool { return g.Serve != "" }) || pow != p+effect.Power || arm != a+effect.Armor || mana != m+effect.Mana {
			t.Fatal("serving or replacement", id, pow, arm, mana, p, a, m)
		}
		due := f.Buffs[r.Output]
		if due != f.Elapsed+f.boonDuration(r.Profession, effect) {
			t.Fatal("wrong meal duration")
		}
		f.Elapsed++
		f.commerce("serve:" + id)
		if f.Buffs[r.Output] != due {
			t.Fatal("replayed serving")
		}
		f.warp(f.place("hearth").point)
	}
}

func TestProvisionSkillGate(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("hearth").point)
	for _, r := range f.economy.Provisions {
		for key, n := range r.Needs {
			f.give(key, n)
		}
		f.Trades[r.Profession] = (r.Level-1)*5 - 1
		f.commerce("make:" + r.ID)
		if f.PackedMeal != "" || !f.stocked(r) {
			t.Fatal("skill bypass")
		}
		f.Trades[r.Profession]++
		if !f.canMake(r, "cook") || f.canMake(r, "craft") {
			t.Fatal("station or skill boundary")
		}
	}
}

func TestSupplyRecovery(t *testing.T) {
	f := fresh(t)
	f.Progress.Size = 1
	f.give("ration", 2)
	f.give("water", 1)
	f.give("bandage", 2)
	f.Trades["First Aid"] = 1
	f.Progress.HP[0] = 1
	maxHP := f.member(f.Progress, 0).MaxHP
	v := pulse(f, fieldCommand{Action: "consume:ration"})
	if v.Duration != 10 || f.count("ration") != 1 {
		t.Fatal("meal failed", v.Message, v.Duration)
	}
	for range 99 {
		pulse(f, fieldCommand{})
	}
	if got := f.Progress.HP[0]; got != 1+(maxHP*60+50)/100 {
		t.Fatal("health", got, maxHP)
	}
	pulse(f, fieldCommand{Action: "consume:ration"})
	pulse(f, fieldCommand{DX: 1})
	if f.supply.Cast != "" {
		t.Fatal("walk did not cancel")
	}
	f.Mana[0] = 0
	pulse(f, fieldCommand{Action: "consume:water"})
	for range 99 {
		pulse(f, fieldCommand{})
	}
	if f.Mana[0] < 99 || f.count("water") != 0 {
		t.Fatal("drink", f.Mana)
	}
	f.Progress.HP[0] = 2
	pulse(f, fieldCommand{Action: "consume:bandage"})
	for range 59 {
		pulse(f, fieldCommand{})
	}
	if f.Progress.HP[0] != 2+(maxHP*40+50)/100 {
		t.Fatal("bandage", f.Progress.HP)
	}
	pulse(f, fieldCommand{Action: "consume:bandage"})
	if f.count("bandage") != 1 {
		t.Fatal("bandage cooldown bypassed")
	}
	f.Cooldowns["bandage:"+f.Lineup[0]] = 0
	f.startSupply("bandage")
	f.applyHit(&f.Foes[0], 0, 4, false, "", 0)
	if f.supply.Cast != "" || f.count("bandage") != 0 {
		t.Fatal("bandage damage interruption")
	}
}

func TestBandageTrainingAndSharedCooldown(t *testing.T) {
	f := fresh(t)
	f.Progress.HP[0] = 1
	f.give("dawn_bandage", 2)
	f.give("bandage", 1)
	f.startSupply("dawn_bandage")
	if f.count("dawn_bandage") != 2 || f.supply.Cast != "" {
		t.Fatal("novice used an advanced bandage")
	}
	f.Trades["First Aid"] = 300
	f.Foes[0].Chasing = true
	f.startSupply("dawn_bandage")
	if f.supply.Cast == "" || f.count("dawn_bandage") != 1 {
		t.Fatal("trained hero could not bandage in combat", f.Progress.Message)
	}
	f.advanceSupply(f.supply.Duration)
	if f.Progress.HP[0] != f.member(f.Progress, 0).MaxHP {
		t.Fatal("advanced bandage did not restore full health")
	}
	f.Progress.HP[0] = 1
	f.startSupply("bandage")
	if f.count("bandage") != 1 || f.supply.Cast != "" {
		t.Fatal("lower-tier bandage bypassed cooldown")
	}
	f = fresh(t)
	f.openSchool()
	f.Progress.HP[0] = 1
	f.give("bandage", 1)
	f.startSupply("bandage")
	if f.count("bandage") != 1 || f.supply.Cast != "" {
		t.Fatal("untrained hero used a bandage")
	}
}

func TestBandageStatus(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	f.openSchool()
	f.saveTraining("First Aid", tradeTraining{Skill: 1, Cap: 75})
	f.give("bandage", 2)
	f.give("honey_wrap", 1)
	f.Progress.HP[0] = 1
	f.startSupply("bandage")
	f.advanceSupply(6)
	f.Cooldowns["bandage:"+f.Lineup[0]] = 7.01
	v := f.frame(false)
	for slot, member := range v.Party {
		shown := slices.ContainsFunc(member.Effects, func(effect memberEffect) bool {
			return effect.Name == "Recently bandaged" && effect.Icon != "" && effect.Harmful && effect.Seconds == 8
		})
		if shown != (slot == 0) {
			t.Fatal("wrong bandage timer", member.Effects)
		}
	}
	for id, want := range map[string]string{"bandage": "Recently bandaged · 8s left", "honey_wrap": "First Aid skill 1/25"} {
		if !slices.ContainsFunc(v.Inventory, func(item fieldItem) bool {
			return item.ID == id && item.UseBlock == want && strings.Contains(item.Description, want)
		}) {
			t.Fatal("missing bag requirement", id, want)
		}
	}
	f.startSupply("bandage")
	if f.Progress.Message != "Recently bandaged · 8s left" {
		t.Fatal("cooldown disagrees with bags", f.Progress.Message)
	}
	delete(f.Cooldowns, "bandage:"+f.Lineup[0])
	v = f.frame(false)
	if slices.ContainsFunc(v.Party[0].Effects, func(e memberEffect) bool { return e.Name == "Recently bandaged" }) || f.bandageHint("bandage") != "" {
		t.Fatal("stale bandage timer")
	}
	if !slices.ContainsFunc(v.Inventory, func(item fieldItem) bool { return item.ID == "bandage" && item.UseBlock == "" }) {
		t.Fatal("bandage still blocked in bags after timer expired")
	}
}

func TestMixedMealRecovery(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.give("midsummer_pike", 2)
	f.Buffs["Well fed"] = f.Elapsed + 120
	f.Buffs["Ember"] = f.Elapsed + 120
	f.Buffs["Hearth loaf"] = f.Elapsed + 120
	f.Mana[0] = 0
	f.startSupply("midsummer_pike")
	if f.supply.Cast == "" {
		t.Fatal("untrained hero at full health could not eat for mana", f.Progress.Message)
	}
	f.advanceSupply(1)
	f.Foes[0].Chasing = true
	f.advanceSupply(1)
	if f.Mana[0] <= 0 || f.Mana[0] >= 60 || f.supply.Cast != "" || f.Buffs["Festival"] > 0 || f.Buffs["Well fed"] <= f.Elapsed {
		t.Fatal("interrupted meal replaced an active buff or failed to restore partial mana")
	}
	f.startSupply("midsummer_pike")
	if f.count("midsummer_pike") != 1 {
		t.Fatal("consumed food in combat")
	}
	f.Foes[0].Chasing = false
	f.Mana[0], f.Progress.HP[0] = 0, 1
	f.startSupply("midsummer_pike")
	f.advanceSupply(f.supply.Duration)
	if f.Mana[0] != 60 || f.Progress.HP[0] != f.member(f.Progress, 0).MaxHP || f.count("midsummer_pike") != 0 {
		t.Fatal("mixed meal recovery", f.Mana, f.Progress.HP)
	}
	if f.Buffs["Festival"] != f.Elapsed+f.boonDuration("Cooking", f.economy.Effects["Festival"]) || f.Buffs["Well fed"] > 0 || f.Buffs["Ember"] <= f.Elapsed || f.Buffs["Hearth loaf"] <= f.Elapsed {
		t.Fatal("mixed meal should replace only other food buffs", f.Buffs)
	}
}

func TestSkewerRecoveryAcrossSaves(t *testing.T) {
	for _, tc := range []struct {
		name           string
		seconds, eaten int
	}{
		{"new", 8, 2},
		{"old-first-bite", 10, 1},
		{"old-half-eaten", 10, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const id = "brook_skewer"
			f := fresh(t)
			total := (f.member(f.Progress, 0).MaxHP*63 + 50) / 100
			f.Progress.HP[0] = 1
			if tc.name == "new" {
				f.give(id, 1)
				f.startSupply(id)
				f.advanceSupply(float64(tc.eaten) + .5)
			} else {
				f.Progress.HP[0] += total * tc.eaten / tc.seconds
				f.RecoveryUse = &savedSupply{ID: id, Hero: f.Lineup[0], Origin: f.anchor(), Remaining: float64(tc.seconds-tc.eaten) - .5}
			}
			path := filepath.Join(t.TempDir(), "meal.json")
			for n := tc.eaten; n < tc.eaten+2; n++ {
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				var err error
				f, err = testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				if f.supply.Duration != float64(tc.seconds) || f.supply.Remaining != float64(tc.seconds-n)-.5 || f.supply.ticks != n || f.count(id) != 0 || f.Progress.HP[0] != 1+total*n/tc.seconds {
					t.Fatalf("after %d ticks, resumed %+v with HP %d and %d skewers", n, f.supply, f.Progress.HP[0], f.count(id))
				}
				f.advanceSupply(1)
			}
			f.advanceSupply(f.supply.Remaining)
			if f.supply.id != "" || f.Progress.HP[0] != 1+total || f.count(id) != 0 {
				t.Fatalf("meal did not finish exactly once, HP %d, stock %d", f.Progress.HP[0], f.count(id))
			}
		})
	}
}

func TestPlainSupplyEndsAtFull(t *testing.T) {
	for _, tc := range []struct {
		id       string
		mana     float64
		finished bool
	}{
		{"ration", 40, true},
		{"water", 99, true},
		{"mill_soup", 40, false},
		{"mill_soup", 99, true},
		{"midsummer_pike", 99, false},
		{"bandage", 99, false},
	} {
		t.Run(tc.id, func(t *testing.T) {
			f := fresh(t)
			f.Trades["First Aid"] = 1
			maxHP := f.member(f.Progress, 0).MaxHP
			f.give(tc.id, 1)
			f.Progress.HP[0], f.Mana[0] = maxHP-1, tc.mana
			f.startSupply(tc.id)
			if f.supply.id != tc.id {
				t.Fatal("could not start", f.Progress.Message)
			}
			f.advanceSupply(1)
			if (f.supply.Cast == "") != tc.finished || f.Buffs["Festival"] > f.Elapsed {
				t.Fatal("wrong completion", tc.id, f.supply)
			}
			if !tc.finished {
				f.advanceSupply(f.supply.Remaining)
				if f.supply.Cast != "" {
					t.Fatal("still consuming", tc.id)
				}
			}
		})
	}
}

func TestShareDrink(t *testing.T) {
	f := marchingTrio(t)
	f.give("water", 3)
	f.give("ration", 1)
	f.Mana[healer] = 1
	f.Mana[striker] = 100
	leader, target := f.Lineup[f.Leader], f.Lineup[healer]
	pair := ":" + leader + ":" + target
	for _, action := range []string{"consume:water:" + leader + ":gone", "consume:water:gone:" + target, "consume:water:" + leader + ":" + f.Lineup[striker], "consume:ration" + pair} {
		pulse(f, fieldCommand{Action: action})
		if f.supply.Cast != "" || f.count("water") != 3 || f.count("ration") != 1 {
			t.Fatal(action, f.supply)
		}
	}
	cmd := fieldCommand{Action: "consume:water" + pair}
	v := pulse(f, cmd)
	if v.Caster != target || f.count("water") != 2 || f.Leader != tank {
		t.Fatal(v.Caster, f.supply, f.Lineup, f.Progress.Size, v.Message)
	}
	pulse(f, cmd)
	if f.count("water") != 2 || f.supply.Cast == "" {
		t.Fatal("repeated drink", f.supply)
	}
	f.advanceSupply(2)
	path := filepath.Join(t.TempDir(), "drink.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.supply.recipient != target || loaded.supply.Remaining != f.supply.Remaining {
		t.Fatal("lost drink", loaded.supply, f.supply)
	}
	before := loaded.Mana
	loaded.advanceSupply(loaded.supply.Remaining)
	if loaded.Mana[healer] <= before[healer] || loaded.Mana[tank] != before[tank] || loaded.Mana[striker] != before[striker] || loaded.supply.Cast != "" || loaded.count("water") != 2 {
		t.Fatal(before, loaded.Mana, loaded.supply)
	}
	pulse(f, fieldCommand{DX: 1})
	if f.supply.Cast != "" {
		t.Fatal("could drink while walking")
	}
}

func TestCompanionFirstAid(t *testing.T) {
	f := marchingTrio(t)
	f.give("bandage", 3)
	f.give("dawn_bandage", 1)
	f.Progress.HP[striker] = 3
	f.Members[striker] = f.anchor()
	target := f.Lineup[striker]
	pair := ":" + f.Lineup[f.Leader] + ":" + target
	f.startSupply("dawn_bandage" + pair)
	if f.count("dawn_bandage") != 1 || f.supply.Cast != "" {
		t.Fatal("untrained helper")
	}
	f.Trades["First Aid"] = 300
	f.Cooldowns["bandage:"+f.Lineup[tank]] = 30
	f.Members[striker].X += 10
	f.startSupply("bandage" + pair)
	if f.count("bandage") != 3 || f.supply.Cast != "" {
		t.Fatal("out of range")
	}
	f.Members[striker] = f.anchor()
	f.Members[striker].X += 3.25
	f.Foes[0].Chasing = true
	f.startSupply("bandage" + pair)
	if f.count("bandage") != 2 || f.bandageSeconds(target) != 60 || f.bandageSeconds(f.Lineup[tank]) != 30 {
		t.Fatal(f.Progress.Message, f.supply)
	}
	f.advanceSupply(2)
	if f.Progress.HP[striker] <= 3 {
		t.Fatal("no first aid tick")
	}
	f.applyHit(&f.Foes[0], striker, 3, false, "", 0)
	if f.supply.Cast != "" {
		t.Fatal("damage did not interrupt")
	}
	f.startSupply("dawn_bandage" + pair)
	if f.count("dawn_bandage") != 1 {
		t.Fatal("bypassed patient cooldown")
	}
	delete(f.Cooldowns, "bandage:"+target)
	f.startSupply("bandage" + pair)
	f.Members[striker].X += 10
	f.advanceSupply(1)
	if f.supply.Cast != "" || f.count("bandage") != 1 {
		t.Fatal("leaving range must interrupt")
	}
}

func TestCompanionMeal(t *testing.T) {
	f := marchingTrio(t)
	f.give("ration", 2)
	f.Progress.HP[striker] = 2
	f.Progress.HP[tank] = 5
	f.Members[striker], f.Members[healer] = f.anchor(), f.anchor()
	pair := ":" + f.Lineup[tank] + ":" + f.Lineup[striker]
	f.Foes[0].Chasing = true
	f.startSupply("ration" + pair)
	if f.supply.Cast != "" || f.count("ration") != 2 {
		t.Fatal("combat meal")
	}
	f.Foes[0].Chasing = false
	f.startSupply("ration" + pair)
	if f.supply.Cast == "" || f.count("ration") != 1 {
		t.Fatal("missing shared meal", f.Progress.Message)
	}
	if i := f.basicHealPatient(healer, 1, 100); i != tank {
		t.Fatal("healer should cover the tank", i)
	}
	f.advanceSupply(f.supply.Duration)
	if f.Progress.HP[striker] <= 2 || f.Progress.HP[tank] != 5 {
		t.Fatal(f.Progress.HP)
	}
}
