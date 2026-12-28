package main

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestLoanBrocade(t *testing.T) {
	for route := 0; route <= 1; route++ {
		f := fresh(t)
		l := &f.studiesB.braid
		q := orderTrial(t, f, "loan_brocade", l, &l.tradeOrder)
		previous := f.inkLesson.forHero(f.Lineup[f.Leader])
		f.questItem("mooring:"+l.Prior, 1)
		f.questItem("ward:"+previous.ID, 1)
		post := f.place(l.Post)
		f.warp(post.point)
		f.visitWorkshop(post)
		f.kilnReply(trialReply(t, f, 1-route))
		if f.Marks[q.Event] != 1 || f.Marks["loan:"+q.ID] != 2-route {
			t.Fatal("loan not issued")
		}
		f.setCount("ironink", 1)
		f.setCount("weircloth", 1)
		f.visitWorkshop(post)
		f.kilnReply(trialReply(t, f, route))
		if f.Progress.Message != l.Mismatch || f.Marks["preview:"+q.ID] != 0 {
			t.Fatal("incompatible pairing accepted")
		}
		f.kilnReply(trialReply(t, f, 2))
		f.kilnReply(trialReply(t, f, route))
		obsolete := trialReply(t, f, 1)
		f.kilnReply(trialReply(t, f, 0))
		if f.Marks["ward:"+previous.ID] != 1 || f.Marks["preview:"+q.ID] != 0 || f.count("ironink") != 1 || f.count("weircloth") != 1 {
			t.Fatal("cancel replaced the original or spent materials")
		}
		f.kilnReply(trialReply(t, f, route))
		f.kilnReply(obsolete)
		if f.Marks[q.Event] != 1 {
			t.Fatal("stale confirmation")
		}
		seal := trialReply(t, f, 1)
		f.setCount("ironink", 0)
		f.kilnReply(seal)
		if f.count("weircloth") != 1 || f.Marks[q.Event] != 1 {
			t.Fatal("spent brocade without ink")
		}
		f.setCount("ironink", 1)
		f.kilnReply(seal)
		f.kilnReply(seal)
		if f.Marks[q.Event] != 2 || f.count("ironink") != 0 || f.count("weircloth") != 0 || f.crossingBraid(false) != "" {
			t.Fatal("incorrect seal or early buff")
		}
		f.warp(f.place(q.NPC).point)
		if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
			t.Fatal("payout failed")
		}
		sail := func(id string) {
			t.Helper()
			f.warp(f.place(id).point)
			use(t, f, id)
			card := f.conversation()
			if card == nil || len(card.Replies) == 0 || !strings.HasSuffix(card.Replies[0].ID, ":sail") {
				t.Fatal("missing ferry")
			}
			f.reply("reply:" + card.Replies[0].ID)
		}
		sail(f.inkLesson.Start)
		effect := l.Choices[route].Effect
		expiry := f.Buffs[effect]
		if expiry <= f.Elapsed || f.crossingBraid(false) != "" {
			t.Fatal("missing ferry blessing")
		}
		f.Elapsed += 5
		sail(f.inkLesson.End)
		if f.Buffs[effect] != expiry {
			t.Fatal("crossing renewed twice")
		}
		f.RestMinutes += 1440
		sail(f.inkLesson.Start)
		if f.Buffs[effect] <= expiry {
			t.Fatal("stale blessing after dawn")
		}
	}
}

func TestBrocadeSupplier(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Progress.XP = f.rules.Levels[6]
	f.rest(&f.Progress)
	pulse(f, fieldCommand{Action: "trade:learn:Enchanting"})
	l := &f.studiesB.braid
	q, ok := f.inkQuest()
	if !ok {
		t.Fatal("missing ferry lesson")
	}
	f.questItem("mooring:"+l.Prior, 1)
	f.questItem("done:"+q.ID, 1)
	f.Gold = l.Price
	end := f.inkLesson.End
	f.warp(f.place(end).point)
	use(t, f, end)
	if c := f.conversation(); c == nil || len(c.Replies) != 1 {
		t.Fatal("early supply")
	}
	f.gainTrade("Enchanting", 5)
	c := f.conversation()
	if c == nil || len(c.Replies) != 2 {
		t.Fatal("missing brocade")
	}
	quote := "reply:" + c.Replies[1].ID
	f.Gold--
	f.reply(quote)
	if f.Gold != l.Price-1 || f.count(l.Cloth) != 0 {
		t.Fatal("short payment accepted")
	}
	f.Gold++
	f.reply(quote)
	if f.Gold != 0 || !f.take(l.Cloth, 1) {
		t.Fatal("wrong payment")
	}
	f.Gold = l.Price
	use(t, f, end)
	f.reply(quote)
	if f.Gold != l.Price || f.count(l.Cloth) != 0 {
		t.Fatal("replayed purchase")
	}
}

func TestFounderBrocade(t *testing.T) {
	if os.Getenv("KITHLANDS_BROCADE") != "1" {
		t.Skip("set KITHLANDS_BROCADE=1 to train a new enchanter")
	}
	t.Setenv("KITHLANDS_SIDE", "1")
	p := sideFounder(t, "vara", "frost", pilotTestimonyRoute)
	c := p.campaign
	pilotFrostblade(c)
	p.visit("camp")
	p.recruit("brin")
	p.visit("camp")
	p.route("market", "buy:mint", "millrace")
	p.vale()
	pilotToll(c, tollCrew)
	p.visit("camp")
	pilotMining(c)
	p.visit("camp")
	if c.v.Level < 7 {
		c.turn("story:visit:vara:hearing_tube_test")
		pilotHearing(c, 1)
		c.turn("story:leave")
		p.visit("camp")
	}
	p.study("Enchanting", "Blacksmithing")
	p.checkpoint("Before the ferry")
	pilotEnchant(c, 1)
	p.route("market", "buy:iron", "buy:sage", "bench", "make:guild_ironink")
	if p.f.tradeLevel("Enchanting") < 2 || p.f.count("ironink") == 0 {
		p.fail("rank two training")
	}
	p.checkpoint("Second ink batch")
	l := &p.f.studiesB.braid
	reply := func(site, verb string) {
		t.Helper()
		c.approachQuest("use:" + site)
		c.turn("use:" + site)
		card := c.v.Council
		if card == nil {
			c.fail("no ferry service")
		}
		idx := slices.IndexFunc(card.Replies, func(a answer) bool { return strings.Contains(a.ID, ":"+verb) })
		if idx < 0 {
			c.fail("missing ferry service " + verb + " · " + card.Question)
		}
		c.turn("reply:" + card.Replies[idx].ID)
	}
	reply(c.f.inkLesson.Start, "sail")
	gold := c.f.Gold
	reply(c.f.inkLesson.End, "cloth")
	if c.f.Gold != gold-l.Price || c.f.count(l.Cloth) != 1 {
		c.fail("wrong cloth charge")
	}
	reply(c.f.inkLesson.End, "sail")
	before := len(c.f.Equipment)
	p.route("bench", "make:brocade_arrow")
	if len(c.f.Equipment) != before+1 || c.f.count(l.Cloth) != 0 {
		c.fail("brocade not bound")
	}
	g := c.f.Equipment[before]
	p.turn("equip:" + g.ID)
	p.checkpoint("Braid on the restored ferry")
	if c.f.Equipment[before].OwnerID != "vara" {
		c.fail("wrong ring recipient")
	}
}

func TestBrocadeResale(t *testing.T) {
	f := fresh(t)
	b := &f.studiesB.braid
	ink := f.economy.Exchange.floors[f.inkLesson.ink.Output]
	if ink <= 0 {
		t.Fatal("missing iron ink cost")
	}
	checked := 0
	for _, r := range f.economy.Recipes {
		if r.Needs[b.Cloth] != 1 || r.Needs[f.inkLesson.ink.Output] != 1 {
			continue
		}
		checked++
		cost := b.Price + ink
		for _, level := range []int{len(f.rules.Levels), 60} {
			for quality := range f.economy.Rarities {
				raw := gearPrice(quality, level)
				g := fieldItem{ID: "gear-42", Value: raw}
				f.craftPrice(r, &g)
				for site := range f.economy.Exchange.Markets {
					if f.localBid(f.material(b.Cloth), site) >= b.Price || f.localBid(g, site) != min(raw, cost-1) {
						t.Fatal("incorrect resale", r.ID, level, quality, site)
					}
				}
			}
			t.Logf("%s L%d highest quality sale %d gold, cheapest inputs %d", r.ID, level, min(gearPrice(len(f.economy.Rarities)-1, level), cost-1), cost)
		}
	}
	if checked < 3 {
		t.Fatal("missing brocade recipes")
	}
}
