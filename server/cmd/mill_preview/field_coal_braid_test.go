package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func pilotBraid(p *pilgrimage, id string) {
	c := p.campaign
	d := c.f.secondToll.coal.Meadow
	gold, stock, lead := c.f.Gold, c.f.count(d.Prize), c.f.Leader
	c.visit(d.Jobs[4].Steps[0].Site)
	card := c.v.Council
	if card == nil {
		c.fail("missing keeper’s pack")
	}
	pick := slices.IndexFunc(card.Replies, func(a answer) bool { return strings.HasSuffix(a.ID, ":"+id) })
	if pick < 0 {
		c.fail("missing cuff offer for " + id)
	}
	a := card.Replies[pick]
	c.turn("reply:" + a.ID)
	cost := d.Braid.Price
	if strings.Contains(a.ID, ":stitch:") {
		cost = 0
	}
	if c.f.Gold != gold-cost || c.f.count(d.Prize) != stock || c.f.Leader != lead || c.f.Marks[braidMade] != 1 {
		c.fail("wrong cuff payment")
	}
	gear := c.f.Equipment[len(c.f.Equipment)-1]
	for _, g := range c.v.Inventory {
		if g.ID != gear.ID {
			continue
		}
		if g.GearDetails == nil || g.Change == nil || rewardComparison(g.Change) != a.Preview || g.Requirement != "" || g.Equipped || c.f.wearer(g) != id {
			c.fail("misleading cuff comparison")
		}
		c.t.Logf("Cuffs for %s cost %d gold, %s", id, cost, a.Preview)
		if bandImprovement(g.Change) {
			c.turn("equip:" + g.ID)
			if c.f.rewardLoadout(c.f.hero(id)).worn[g.Slot].ID != g.ID {
				c.fail("cannot wear cuffs")
			}
		}
		p.checkpoint("Drover’s cuffs")
		return
	}
	c.fail("missing cuffs")
}

func TestCoalBraid(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.coal.Meadow
	site := d.Jobs[4].Steps[0].Site
	b := d.Braid
	f.warpInFormation(f.place(site).point)
	if f.pierCard(f.place(site)) != nil {
		t.Fatal("early craft")
	}
	f.questItem("done:coal_stray", 1)
	f.questItem("done:coal_ragtooth", 1)
	f.Gold = 0
	use(t, f, site)
	if len(f.tollCard().Replies) != 1 {
		t.Fatal("unfunded order")
	}
	f.reply("reply:toll:" + site + ":leave")
	f.Gold = b.Price
	use(t, f, site)
	old := f.tollCard().Replies[0]
	f.reply("reply:toll:" + site + ":leave")
	if f.Marks[braidMade] != 0 || f.Gold != b.Price {
		t.Fatal("decline spent braid")
	}
	f.warp(f.place("camp").point)
	pulse(f, fieldCommand{Action: "trade:learn:" + b.Trade})
	f.gainTrade(b.Trade, 5)
	f.warpInFormation(f.place(site).point)
	use(t, f, site)
	count, xp := len(f.Equipment), f.tradeXP(b.Trade)
	f.reply("reply:" + old.ID)
	if len(f.Equipment) != count || f.Gold != b.Price {
		t.Fatal("accepted stale commission")
	}
	cmd := "reply:toll:" + site + ":stitch:rook"
	f.reply(cmd)
	if len(f.Equipment) != count+1 || f.Gold != b.Price || f.tradeXP(b.Trade) <= xp || f.wearer(f.Equipment[count]) != "rook" || f.Equipment[count].Equipped {
		t.Fatal("craft failed", f.Progress.Message)
	}
	f = reloadOrders(t, f)
	f.visitToll(f.place(site))
	f.reply(cmd)
	if len(f.Equipment) != count+1 || f.Marks[braidMade] != 1 || f.pierCard(f.place(site)) != nil {
		t.Fatal("duplicate cuff")
	}
}

func TestCoalBraidFullParty(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.coal.Meadow
	site := d.Jobs[4].Steps[0].Site
	f.questItem("done:coal_stray", 1)
	f.questItem("done:coal_ragtooth", 1)
	f.Gold = d.Braid.Price
	f.warpInFormation(f.place(site).point)
	use(t, f, site)
	c := f.tollCard()
	if c == nil || len(c.Replies) != 3 || c.Replies[2].Preview == "" {
		t.Fatal("missing three fittings")
	}
	claim := "reply:" + c.Replies[2].ID
	for _, owner := range []string{companyBag, "alden", "rook", "mira"} {
		for range f.freeSpaces(owner) {
			g := f.braidPiece("mira")
			if owner != companyBag {
				g.PackID = owner
			}
			f.Equipment = append(f.Equipment, g)
		}
	}
	f.reply(claim)
	if f.tollCard() == nil || f.tollCard().Question != d.Braid.Full || f.Gold != d.Braid.Price || f.Marks[braidMade] != 0 {
		t.Fatal("charged into a full bag")
	}
	f.Equipment = nil
	f.reply(claim)
	if f.Gold != 0 || len(f.Equipment) != 1 || f.wearer(f.Equipment[0]) != "mira" || f.Equipment[0].Value >= d.Braid.Price {
		t.Fatal("bad price or recipient")
	}
}

func TestEarlyBraid(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.coal.Meadow
	site := d.Jobs[4].Steps[0].Site
	f.questItem("done:coal_foldcount", 1)
	f.warpInFormation(f.place(site).point)
	f.Gold = d.Braid.Price
	use(t, f, site)
	card := f.tollCard()
	if card == nil || card.Clue != d.Braid.Early || len(card.Replies) != 3 {
		t.Fatal("missing early fittings")
	}
	f.reply("reply:" + card.Replies[1].ID)
	if f.Gold != 0 || f.Marks[braidMade] != 1 || f.braidGuards(flockWolf, "rook") {
		t.Fatal("charged wrong fee or equipped on purchase")
	}
	f.commerce("equip:" + f.Equipment[len(f.Equipment)-1].ID)
	f = reloadOrders(t, f)
	if !f.braidGuards(flockWolf, "rook") || f.braidGuards(flockWolf, "mira") || f.braidGuards("flock_ash", "rook") {
		t.Fatal("wrong bite protection after reload")
	}
	f.questItem("done:coal_stray", 1)
	f.questItem("done:coal_ragtooth", 1)
	f.Gold = d.Braid.Price
	if f.canBraid(site) {
		t.Fatal("second pair from collar")
	}
}

func TestEarnedBraidBite(t *testing.T) {
	source := os.Getenv("KITHLANDS_BRAID_BITE")
	if source == "" {
		t.Skip("requires the trio at the Keeper’s pack after choosing to hunt with Rook’s cuffs")
	}
	dir := trialBandDir(t)
	for _, wear := range []bool{false, true} {
		t.Run(fmt.Sprint(wear), func(t *testing.T) {
			p := wireCrewPilot(t, dir, source, 1)
			c := p.campaign
			f := p.f
			if !f.braidGuards(flockWolf, "rook") {
				t.Fatal("expected equipped cuffs")
			}
			if !wear {
				c.turn(fmt.Sprintf("equip:gear-%d", f.Marks[braidSerial]))
			}
			slot, manual := 1, 0
			c.input(fieldCommand{Leader: &slot})
			for i, id := range f.Lineup[:f.Progress.Size] {
				if i != slot {
					c.input(fieldCommand{Order: &fieldOrder{Hero: id, Mode: "plan", Plan: &manual}})
				}
			}
			if f.Leader != slot || f.braidGuards(flockWolf, "rook") != wear {
				t.Fatal("wrong leader or cuffs")
			}
			i, e := f.liveFoe(flockWolf)
			if e == nil {
				c.fail("Ragtooth missing")
			}
			c.input(fieldCommand{Go: true, point: f.place(f.secondToll.coal.Meadow.Jobs[4].Alternate.Site).point})
			for range 200 {
				if liveBlast(e) {
					break
				}
				c.tick("")
			}
			if !liveBlast(e) {
				c.fail("no Latch on")
			}
			c.input(fieldCommand{Go: true, point: point{X: e.AOEX, Z: e.AOEZ}})
			for tick := 0; tick < 40 && e.Remaining > .2 && liveBlast(e); tick++ {
				c.tick("")
			}
			if !liveBlast(e) || f.guarded(slot) || !f.insideImpact(slot, point{X: e.AOEX, Z: e.AOEZ}, e.Radius) {
				c.fail("not exposed to bite")
			}
			hp := f.Progress.HP[slot]
			var forecast impactParty
			forecast.blast(f, e, f.Shield)
			if (forecast[slot].woundUntil > 0) == wear {
				t.Fatal("wrong first bite forecast")
			}
			repeat := copyCareer(t, f)
			for range 5 {
				if !liveBlast(e) {
					break
				}
				c.tick("")
			}
			t.Logf("Rook HP %d to %d, wound %.1fs, cue %s", hp, f.Progress.HP[slot], f.Cooldowns["wound:rook"], f.Progress.Message)
			if hp <= f.Progress.HP[slot] || (f.Cooldowns["wound:rook"] > 0) == wear || (f.Marks[braidCaught] > 0) != wear {
				t.Fatal("wrong bite consequence")
			}
			if wear {
				if f.Progress.Message != fmt.Sprintf(f.secondToll.coal.Meadow.Braid.Caught, f.hero("rook").Name) {
					t.Fatal("no protection cue")
				}
				repeat.Marks[braidCaught] = f.Marks[braidCaught]
				next := &repeat.Foes[i]
				var second impactParty
				second.blast(repeat, next, repeat.Shield)
				repeat.advanceFoe(i, next.Remaining)
				if second[slot].woundUntil <= 0 || repeat.Cooldowns["wound:rook"] <= 0 {
					t.Fatal("second bite protected")
				}
			}
		})
	}
}
