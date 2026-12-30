package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func pilotSpill(p *pilgrimage, tool, water int) {
	c := p.campaign
	d := c.f.secondToll.coal
	start, xp, kills, wipes := c.f.Elapsed, c.f.Progress.XP, c.kills, c.wipes
	coalGuide(p, d.Jobs[3].Quest, coalTram, false)
	pierChoice(c, coalTram, ":out")
	p.bunk("coal_camp")
	for i := 3; i < 8; i++ {
		q := d.Jobs[i].Quest
		c.acceptQuest(q.ID)
		for n := 0; n < 2; n++ {
			if n == 1 && q.ID == leatBurn && c.f.Marks[leatStep] == leatFind {
				pilotLeni(p, q)
			}
			s := c.f.coalStep(i, n)
			coalGuide(p, q, s.Site, true)
			choice := s.Correct
			switch {
			case q.ID == "coal_short" && n == 0:
				if (c.f.Marks[coalFirst] == 2) != (s.Site == coalPrefix+"leat_grow") {
					c.fail("missing first brake consequence")
				}
			case q.ID == "coal_prime" && n == 0:
				for k := 1; k <= 4; k++ {
					pierChoice(c, s.Site, ":0:0")
					if c.f.Marks[coalLevel] != 2*k || c.f.progress(q) != 0 {
						c.fail("wrong gauge")
					}
					if k == 2 {
						p.checkpoint("Half a drum")
					}
				}
				choice = 1
			case q.ID == "coal_prime" && n == 1 && len(c.f.rules.Levels) >= 20:
				if os.Getenv("KITHLANDS_PUMP") == "cage" {
					choice = 1
				}
			case q.ID == "coal_lining" && n == 0:
				choice = tool - 1
			case q.ID == "coal_backburn" && n == 0 && !p.continuous:
				pierChoice(c, s.Site, fmt.Sprintf(":0:%d", 1-s.Correct))
				if c.f.progress(q) != 0 {
					c.fail("unsafe burn accepted")
				}
			case q.ID == "coal_water" && n == 0:
				if p.wantAwning() {
					water = 1
					if strings.HasPrefix(os.Getenv("KITHLANDS_AWNING"), "glass") {
						water = 2
					}
				}
				choice = water - 1
			}
			c.visit(s.Site)
			if q.ID == "coal_water" && n == 0 && p.wantAwning() {
				p.saveMintGuide("water")
			}
			if q.ID == "coal_prime" && n == 1 && len(c.f.rules.Levels) >= 20 {
				if path := os.Getenv("KITHLANDS_PUMP_SAVE"); path != "" {
					if err := c.f.save(filepath.Join(path, fmt.Sprintf("pump%d.json", c.f.Progress.Size))); err != nil {
						c.t.Fatal(err)
					}
				}
			}
			replyPier(c, s.Site, fmt.Sprintf(":%d:%d", n, choice))
			if c.f.progress(q) != n+1 || c.wipes != wipes {
				c.fail("lost " + q.ID)
			}
			if n == 0 && (i == 7 || i == 5) {
				p.checkpoint(q.Name)
			}
		}
		coalGuide(p, q, q.NPC, true)
		c.visit(q.NPC)
		c.claim(q.ID)
	}
	p.checkpoint("Water order")
	if c.f.Marks[coalWater] != water || c.f.Marks[coalTool] != tool {
		c.fail("lost decision")
	}
	pilotKitchenHire(c)
	w := d.Spill.Wares[water-1]
	old, gold := c.f.count(w.Item), c.f.Gold
	pierChoice(c, coalStall, ":buy")
	c.turn("reply:toll:" + coalStall + ":buy")
	if c.f.count(w.Item) != old+1 || c.f.Gold != gold-w.Price {
		c.fail("wrong shift price")
	}
	if p.shopAtShift {
		bought := map[string]bool{}
		for _, b := range c.f.provisionBundles(coalStall) {
			if bought[b.Item] {
				continue
			}
			bought[b.Item] = true
			held, purse := c.f.count(b.Item), c.f.Gold
			action := ":" + b.action(purse)
			pierChoice(c, coalStall, action)
			c.turn("reply:toll:" + coalStall + action)
			if c.f.count(b.Item) != held+b.Count || c.f.Gold != purse-b.Price {
				c.fail("shift provision receipt mismatch")
			}
		}
	}
	pierChoice(c, coalHome, ":back")
	if !c.f.near(c.f.place(coalTram)) {
		c.fail("lost wage wagon")
	}
	c.t.Logf("Orchard water %d tool %d %.1fs XP %d to %d kills %d min HP %d%% downs %d", water, tool, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.low, c.downs)
}

func TestLeatOrders(t *testing.T) {
	for i, mk := range []func(*testing.T) *fieldSession{fresh, marchingTrio} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			f := mk(t)
			f.openSchool()
			f.awardXP(5230 - f.Progress.XP)
			f.rest(&f.Progress)
			f.warpInFormation(f.place("salt_clerk").point)
			for _, id := range []string{diveFinal, "coal_wind", "coal_flue", "coal_brake"} {
				f.questItem("done:"+id, 1)
			}
			f.questItem(coalFirst, i+1)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "leat.json")}
			pilotSpill(p, i+1, 2-i)
		})
	}
}

func TestLeatPumpAndStall(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(5220 - f.Progress.XP)
	f.rest(&f.Progress)
	for _, id := range []string{diveFinal, "coal_wind", "coal_flue", "coal_brake", "coal_short"} {
		f.questItem("done:"+id, 1)
	}
	j := f.secondToll.coal.Jobs[4]
	f.questItem("accepted:"+j.Quest.ID, 1)
	site := j.Steps[0].Site
	f.warp(f.place(site).point)
	use(t, f, site)
	action := "reply:toll:" + site + ":0:"
	f.reply(action + "1")
	if f.Marks[coalLevel] != 0 || f.Progress.Message != f.secondToll.coal.Spill.Low {
		t.Fatal("empty pump bled")
	}
	for _, want := range []int{2, 4, 6, 8, 0} {
		if got := pulse(f, fieldCommand{Action: action + "0"}).CoalLevel; got != want {
			t.Fatalf("pump read %d, want %d", got, want)
		}
	}
	if f.Marks[coalLevel] != 0 || f.progress(j.Quest) != 0 || f.Progress.Message != f.secondToll.coal.Spill.High || f.tollCard() == nil {
		t.Fatal("overflow jammed pump")
	}
	for _, want := range []int{2, 4, 6, 8, 5} {
		lever := "0"
		if want == 5 {
			lever = "1"
		}
		if got := pulse(f, fieldCommand{Action: action + lever}).CoalLevel; got != want {
			t.Fatalf("pump read %d, want %d", got, want)
		}
	}
	f = reloadOrders(t, f)
	if got := pulse(f, fieldCommand{}).CoalLevel; got != 5 {
		t.Fatal("lost pump level after reload", got)
	}
	f.warp(f.place(coalStall).point)
	buy := "reply:toll:" + coalStall + ":buy"
	f.Marks[coalWater] = 1
	w := f.secondToll.coal.Spill.Wares[0]
	f.Gold = w.Price
	before := f.count(w.Item)
	b := f.provisionBundles(coalStall)[0]
	bundle := "reply:toll:" + coalStall + ":" + b.action(f.Gold)
	base := f.count(b.Item)
	use(t, f, coalStall)
	f.reply(bundle)
	if f.count(b.Item) != base || f.Gold != w.Price {
		t.Fatal("provisions before kitchen opened")
	}
	use(t, f, coalStall)
	f.reply(buy)
	if f.count(w.Item) != before || f.Gold != w.Price {
		t.Fatal("kitchen opened before hand-in")
	}
	f.questItem("done:coal_water", 1)
	f.Gold--
	use(t, f, coalStall)
	f.reply(buy)
	if f.count(w.Item) != before || f.Gold != w.Price-1 {
		t.Fatal("kitchen overdraft")
	}
	f.Gold = b.Price * 2
	bundle = "reply:toll:" + coalStall + ":" + b.action(f.Gold)
	use(t, f, coalStall)
	f.reply(bundle)
	use(t, f, coalStall)
	f.reply(bundle)
	if f.count(b.Item) != base+b.Count || f.Gold != b.Price {
		t.Fatal("missing purchase or stale kitchen order")
	}
}

func TestPumpLines(t *testing.T) {
	dir := trialBandDir(t)
	g := testGame(t)
	for slot, id := range []string{leatMatron, yardClinker} {
		t.Run(id, func(t *testing.T) {
			f, err := g.newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(5230 - f.Progress.XP)
			f.rest(&f.Progress)
			for _, done := range []string{diveFinal, "coal_wind", "coal_flue", "coal_brake", "coal_short"} {
				f.questItem("done:"+done, 1)
			}
			j := f.secondToll.coal.Jobs[4]
			f.questItem("accepted:"+j.Quest.ID, 1)
			f.warp(f.place(j.Steps[0].Site).point)
			use(t, f, j.Steps[0].Site)
			for _, k := range []int{0, 0, 0, 0, 1} {
				f.reply(fmt.Sprintf("reply:toll:%s:0:%d", j.Steps[0].Site, k))
			}
			lock := j.Steps[1].Site
			f.warp(f.place(lock).point)
			use(t, f, lock)
			f.reply(fmt.Sprintf("reply:toll:%s:1:%d", lock, slot))
			if !f.coolingLine(id) || f.progress(j.Quest) != 2 {
				t.Fatal("wrong line", f.Progress.Message)
			}
			f.coalReply(lock, fmt.Sprintf("1:%d", 1-slot))
			path := filepath.Join(t.TempDir(), "pin.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			f, err = g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			if id == leatMatron {
				f.leatAdvance(leatNest, leatBit(id))
			}
			i, e := f.liveFoe(id)
			if e == nil || !f.coolingLine(id) || f.coolingLine([]string{yardClinker, leatMatron}[slot]) {
				t.Fatal("lost line")
			}
			op := f.currentPatrol(i).Opener
			f.Mana[0] = 12
			f.markCast(e, op.Name, op.Windup, op.Radius, f.anchor())
			h := f.secondToll.coal.Spill.HeaderTank
			if hint, _, _, _ := f.openingWarning(i, e, 1); hint != fmt.Sprintf(h.Warning, h.Mana) {
				t.Fatal("no spray warning", hint)
			}
			f.stopCast(e)
			f.markCast(e, op.Name, op.Windup, op.Radius, f.anchor())
			f.stopCast(e)
			if f.Mana[0] != 12+float64(h.Mana) || f.coolingLine(id) {
				t.Fatal("spray must fire once", f.Mana)
			}
		})
	}
}

func TestPumpDodge(t *testing.T) {
	dir := trialBandDir(t)
	g := testGame(t)
	for _, clear := range []bool{false, true} {
		f, err := g.newField(dir, "")
		if err != nil {
			t.Fatal(err)
		}
		f.unlock("rook")
		f.unlock("mira")
		f.awardXP(f.rules.Levels[16] - f.Progress.XP)
		f.rest(&f.Progress)
		f.questItem(coalHeader, 2)
		i, e := f.liveFoe(yardClinker)
		if e == nil {
			t.Fatal("no cage crab")
		}
		f.warpInFormation(e.point)
		e.Chasing = true
		op := f.currentPatrol(i).Opener
		h := f.secondToll.coal.Spill.HeaderTank
		for j := range f.Progress.Size {
			f.Members[j] = e.point
		}
		f.markCast(e, op.Name, op.Windup, op.Radius, e.point)
		for j := range f.Progress.Size {
			if clear || j != healer {
				f.Members[j].X += op.Radius + 1
			}
			f.Mana[j] = 15
		}
		f.Mana[tank] = 99
		f.advanceFoe(i, op.Windup)
		want := 15.
		if clear {
			want += float64(h.Mana)
		}
		if f.coolingLine(e.ID) || f.Mana[healer] != want || f.Mana[striker] != want || f.Mana[tank] != min(fieldMaxMana, 99+want-15) {
			t.Fatalf("clear=%t mana=%v remaining=%.1f message=%s", clear, f.Mana, e.Remaining, f.Progress.Message)
		}
	}
}
