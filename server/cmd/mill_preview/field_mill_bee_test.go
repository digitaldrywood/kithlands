package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestEarnedBeeTide(t *testing.T) {
	source := os.Getenv("KITHLANDS_BEE_TIDE")
	if source == "" {
		t.Skip("requires both endings at level 20")
	}
	dir := trialBandDir(t)
	for i, sequence := range []string{"342", "342", "453"} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			p, save := earnedDrillWithGame(t, trialGame20(t), dir, source, fmt.Sprintf("bee%d", i))
			c := p.campaign
			start := c.f.Elapsed
			recallDrillPilot(c)
			click := func(verb string) {
				t.Helper()
				if card := c.v.Council; card != nil {
					if strings.HasPrefix(verb, "bee:") && card.Reward != "" {
						t.Fatal("unrelated reward on Bee card", card.Reward)
					}
					for _, r := range card.Replies {
						if strings.HasSuffix(r.ID, ":"+verb) {
							c.tick("reply:" + r.ID)
							return
						}
					}
				}
				t.Fatalf("missing %s at %+v %v", verb, c.f.anchor(), c.v.Council)
			}
			visit := func() {
				t.Helper()
				c.visit("toll_crew")
				click("news")
				click("bee:open")
			}
			visit()
			save("offer")
			if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != "toll_crew" {
				t.Fatal("skipper not first interaction", c.v.Nearby)
			}
			iron := c.f.count("iron")
			click(fmt.Sprintf("bee:run:%d", i+1))
			if !c.f.beeActive() {
				t.Fatal("no order")
			}
			c.tick("pin:" + beeTide)
			checkPin := func(ready bool) {
				t.Helper()
				q := mintGuideEntry(t, c.v, beeTide)
				dest := beeDock
				if ready {
					dest = "toll_crew"
				}
				if q.Action != "use:"+dest || q.Ready != ready || c.v.Pinned != beeTide || c.v.Guidance != beeTide {
					t.Fatal("wrong Bee pin", q.Action, c.v.Pinned, c.v.Guidance)
				}
			}
			checkPin(false)
			c.visit(beeDock)
			save("dock")
			if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != beeDock {
				t.Fatal("crates not first interaction", c.v.Nearby)
			}
			deck := 0
			for j, weight := range sequence {
				var part rune
				for _, r := range c.v.Council.Replies {
					if strings.HasSuffix(r.Label, " · "+string(weight)) {
						part = rune(r.ID[len(r.ID)-1])
						break
					}
				}
				click(fmt.Sprintf("bee:load:%d:%c", deck, part))
				deck = deck*10 + int(part-'0')
				if c.f.Marks[beeDeck] != deck {
					t.Fatalf("lost cargo %d, %v", deck, c.v.Message)
				}
				if j == 0 {
					trialCheckpoint(p, dir)
					checkPin(false)
					c.visit(beeDock)
				}
			}
			if !c.f.beeReady() || c.f.count("iron") != iron {
				t.Fatal("bad final trim")
			}
			checkPin(true)
			trialCheckpoint(p, dir)
			checkPin(true)
			save("loaded")
			visit()
			save("ready")
			t.Log("Return prompt", c.v.Nearby)
			click("bee:send")
			c.tick("reply:toll:toll_crew:bee:send")
			if i == 2 {
				iron--
			}
			if c.f.Marks[beePaid] != i+1 || c.f.count("iron") != iron {
				t.Fatal("wrong departure cost")
			}
			trialCheckpoint(p, dir)
			visit()
			save("service")
			d := &c.f.secondToll.mint.Bee
			if len(c.v.Council.Replies) != 2+i/2 {
				t.Fatal("wrong service", c.v.Council)
			}
			for j, s := range d.Stock {
				if (i+1)&(1<<j) == 0 {
					continue
				}
				gold, n := c.f.Gold, c.f.count(s.Item)
				buy := fmt.Sprintf("bee:buy:%d:%d", j, gold)
				click(buy)
				stock := fmt.Sprintf(d.Buy, c.f.material(s.Item).Name, s.Price, n+1)
				if c.v.Council == nil || c.v.Council.Question != fmt.Sprintf(d.Purse, gold-s.Price) || !slices.ContainsFunc(c.v.Council.Replies, func(r answer) bool { return r.Label == stock }) {
					t.Fatal("missing balance or meal count", c.v.Council)
				}
				c.tick("reply:toll:toll_crew:" + buy)
				if c.f.Gold != gold-s.Price || c.f.count(s.Item) != n+1 {
					t.Fatal("wrong purchase", c.v.Message)
				}
			}
			t.Logf("Bee run %d elapsed %.1fs, remaining %dg", i+1, c.f.Elapsed-start, c.f.Gold)
		})
	}
}

func TestBeeFreight(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[19])
	f.questItem("done:coal_roof", 1)
	f.questItem("done:shoal_light", 1)
	f.Marks[choirRoof], f.Marks[shoalFirst] = 1, 1
	f.Marks["done:toll_receipts"] = 1
	f.Marks["accepted:toll_dock"] = 1
	f.Marks["work:toll_dock"] = 1
	d := &f.secondToll.mint.Bee
	visit := func(site string) {
		f.warp(f.place(site).point)
		f.visitToll(f.place(site))
	}
	click := func(verb string) {
		t.Helper()
		f.reply("reply:toll:" + f.detourHost + ":" + verb)
	}
	open := func() {
		visit("toll_crew")
		click("news")
		click("bee:open")
	}
	f.setCount(d.Iron, 0)
	open()
	click("bee:run:3")
	if f.beeActive() {
		t.Fatal("free brace")
	}
	f.give(d.Iron, 1)
	click("bee:run:3")
	if !f.canPinToll(beeTide) {
		t.Fatal("order not trackable")
	}
	visit(beeDock)
	if c := f.conversation(); c == nil || len(c.Replies) < 2 || c.Replies[0].ID != "toll:"+beeDock+":hide" {
		t.Fatal("lost hide prompt", c)
	}
	click("bee:open")
	if card := f.conversation(); card == nil || card.Reward != "" || card.Quest != d.Name {
		t.Fatal("stale dry dock quest", card)
	}
	click("bee:load:0:1")
	click("bee:load:1:3")
	if f.Marks[beeDeck] != 0 || f.Progress.Message != d.Unsafe {
		t.Fatal("unsafe trim accepted")
	}
	for _, verb := range []string{"bee:load:0:2", "bee:load:2:3", "bee:load:23:1"} {
		click(verb)
	}
	if !f.beeReady() || f.Marks["work:toll_dock"] != 1 {
		t.Fatal("could not stow cargo beside active dock quest")
	}
	f.take(d.Iron, 1)
	open()
	click("bee:send")
	if f.Marks[beePaid] != 0 {
		t.Fatal("brace lost before departure")
	}
	click("bee:change")
	click("bee:run:1")
	if f.beeReady() || f.Marks[beeRun] != 1 {
		t.Fatal("did not unload on change")
	}
	visit(beeDock)
	click("bee:open")
	for _, verb := range []string{"bee:load:0:1", "bee:load:1:3", "bee:load:13:2"} {
		click(verb)
	}
	open()
	click("bee:send")
	if f.Marks[beePaid] != 1 || f.canPinToll(beeTide) {
		t.Fatal("bad single run")
	}
	item := d.Stock[0].Item
	f.Gold = 0
	n := f.count(item)
	click("bee:buy:0:0")
	if f.count(item) != n || f.Gold != 0 {
		t.Fatal("free food")
	}
	f.Gold = d.Stock[0].Price
	click(fmt.Sprintf("bee:buy:0:%d", f.Gold))
	if f.Gold != 0 || f.count(item) != n+1 {
		t.Fatal("purchase failed")
	}
	f.Progress.HP[0] = 1
	f.Mana[0] = 0
	f.startSupply(item)
	for range 9 {
		f.advanceSupply(1)
	}
	if f.Progress.HP[0] <= 1 || f.Mana[0] <= 0 || f.count(item) != n {
		t.Fatal("purchased meal did not recover health and mana")
	}
}
