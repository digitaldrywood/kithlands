package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

func projectFrontierGear(t *testing.T, dir string) {
	t.Helper()
	path := filepath.Join(dir, "field_economy.json")
	if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
		t.Fatal("expected a private economy copy")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var economy map[string]json.RawMessage
	if err = json.Unmarshal(raw, &economy); err != nil {
		t.Fatal(err)
	}
	var tiers []wearTier
	if err = json.Unmarshal(economy["wear_tiers"], &tiers); err != nil || len(tiers) == 0 || tiers[len(tiers)-1].Level != 20 {
		t.Fatal("expected level 20 wear tiers", err)
	}
	enhanced := slices.Clone(tiers[len(tiers)-1].Enhanced)
	for rank, step := range []struct {
		level int
		slots []string
	}{
		{22, []string{"body"}},
		{24, nil},
		{27, []string{"hands", "neck", "ring_2"}},
		{30, []string{"feet", "off_hand"}},
	} {
		level := step.level
		enhanced = append(enhanced, step.slots...)
		tiers = append(tiers, wearTier{Level: level, Minimum: level, Primary: 9 + 2*rank, Secondary: true, Enhanced: slices.Clone(enhanced)})
	}
	if economy["wear_tiers"], err = json.Marshal(tiers); err != nil {
		t.Fatal(err)
	}
	if raw, err = json.Marshal(economy); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
}

func frontierFighter(t *testing.T, dir, class string, level int) *fieldSession {
	t.Helper()
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.Seed = 2048
	f.changeClass("alden:" + class)
	h := f.hero("alden")
	if h.ClassID != class {
		t.Fatal("wrong class", class)
	}
	f.awardXP(f.rules.Levels[29] - f.Progress.XP)
	for i, s := range f.economy.GearSlots {
		base := f.classPiece(h, s.ID)
		item := f.rollLimitedItem(base.ID, 0, 0, level)
		f.storeGear(item)
		f.commerce("equip:" + item.ID)
		if f.Equipment[i].OwnerID != "alden" {
			t.Fatal("equip", item, f.Progress.Message)
		}
	}
	if len(f.rewardLoadout(h).worn) != len(f.economy.GearSlots) {
		t.Fatal("partial set")
	}
	f.rest(&f.Progress)
	return f
}

func TestFrontierFullKit(t *testing.T) {
	dir := frontierBandDir(t)
	for _, class := range []string{"cleave", "chain", "spring"} {
		t.Run(class, func(t *testing.T) {
			var baseDPS float64
			var baseDamage int
			for _, level := range []int{20, 22, 24, 27, 30} {
				f := frontierFighter(t, dir, class, level)
				e := f.foe(yardWolf)
				if e == nil || e.Level != 21 {
					t.Fatal("missing Old Caskjaw")
				}
				f.warpInFormation(e.add(point{Z: -2}))
				c := &campaign{t: t, f: f, v: f.frame(false), low: 100, pressure: &partyPressure{}}
				hp := e.HP
				c.tick("engage:" + yardWolf)
				start := f.Elapsed
				for range 12 * time.Second / fieldPulse {
					c.tick("")
				}
				if c.wipes > 0 || c.kills > 0 || !c.v.Combat || e.HP >= hp || c.pressure.damage == 0 {
					t.Fatal("invalid opening exchange")
				}
				dps := float64(hp-e.HP) / (f.Elapsed - start)
				taken := c.pressure.damage
				if level == 20 {
					baseDPS, baseDamage = dps, taken
				}
				if dps < baseDPS || taken > baseDamage {
					t.Error("regression", level, dps, taken)
				}
				if level == 30 && (dps < 1.05*baseDPS || 100*taken > 95*baseDamage) {
					t.Error("less than 5% gain", dps, baseDPS, taken, baseDamage)
				}
				finishBy := f.Elapsed + time.Minute.Seconds()
				for f.Elapsed < finishBy {
					if c.kills > 0 || c.wipes > 0 {
						break
					}
					c.fight()
				}
				elapsed := f.Elapsed - start
				if c.kills+c.wipes != 1 || c.kills == 1 && e.HP != 0 || level == 30 && (c.downs != 0 || e.HP != 0) {
					t.Error("unexpected outcome", level, c.downs, c.wipes, e.HP)
				}
				t.Logf("L%d %s kit %d passive first 12s DPS %.2f damage taken %d active finish %.1fs low %d%% total taken %d downs %d kills %d", f.level(), class, level, dps, taken, elapsed-12, c.low, c.pressure.damage, c.downs, c.kills)
			}
		})
	}
}

func TestFrontierUnattendedKit(t *testing.T) {
	dir := frontierBandDir(t)
	for _, class := range []string{"cleave", "chain", "spring"} {
		t.Run(class, func(t *testing.T) {
			var wins, damage int
			var duration float64
			for _, level := range []int{20, 30} {
				f := frontierFighter(t, dir, class, level)
				e := f.foe(yardWolf)
				if e == nil || e.Level != 21 {
					t.Fatal("missing Old Caskjaw")
				}
				f.warpInFormation(e.add(point{Z: -2}))
				c := &campaign{t: t, f: f, v: f.frame(false), low: 100, pressure: &partyPressure{}}
				start := f.Elapsed
				c.tick("engage:" + yardWolf)
				for f.Elapsed-start < 72 && c.kills+c.wipes == 0 {
					c.tick("")
				}
				if c.kills+c.wipes != 1 || c.kills == 1 && e.HP != 0 {
					t.Fatal("incomplete unattended fight")
				}
				t.Logf("Passive L%d gear, %.1fs, %d kills, %d wipes, low %d%%", level, f.Elapsed-start, c.kills, c.wipes, c.low)
				if level == 20 {
					wins, damage, duration = c.kills, c.pressure.damage, f.Elapsed-start
				} else if c.kills < wins || c.kills == wins && (wins == 0 && f.Elapsed-start < duration || wins == 1 && (f.Elapsed-start > duration || c.pressure.damage > damage)) {
					t.Fatal("upgrading gear worsened the unattended result")
				}
			}
		})
	}
}

func TestFrontierEarnedKit(t *testing.T) {
	source := os.Getenv("KITHLANDS_FRONTIER_GEAR_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_FRONTIER_GEAR_REPLAY to TestVintnerSupper's level 20 return save")
	}
	p, _ := tradePassage(t, source, "")
	earned := p.campaign.f
	if earned.level() != 20 {
		t.Fatal("expected level 20")
	}
	for id, owner := range map[string]string{"weirguard_head": "alden", "weirguard_neck": "alden", "ashwing_off_hand": "rook", "linden": "mira"} {
		if !slices.ContainsFunc(earned.Equipment, func(item fieldItem) bool { return item.TemplateID == id && item.OwnerID == owner && item.Equipped }) {
			t.Fatal("missing equipped craft", id, owner)
		}
	}
	g := testGame(t)
	g.chooseFounder = true
	dir := frontierBandDir(t)
	for _, level := range []int{20, 30} {
		f, err := g.newField(dir, p.path)
		if err != nil {
			t.Fatal(err)
		}
		if f.level() != level || !reflect.DeepEqual(f.Equipment, earned.Equipment) {
			t.Fatal("lost equipment in private band", level)
		}
		t.Logf("L%d preserved %d earned pieces and ownership across three heroes", level, len(f.Equipment))
		if level == 20 {
			f.awardXP(f.rules.Levels[29] - f.Progress.XP)
			if err = f.save(p.path); err != nil {
				t.Fatal(err)
			}
		}
	}
}
