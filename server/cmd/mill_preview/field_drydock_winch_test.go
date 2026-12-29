package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestHandlineQuote(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	d := f.secondToll.shoals.Lightship.fishing
	y := f.economy.Exchange.Works.Yards[d.Winch.yard]
	q := d.Quest
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, 2)
	f.gainTrade(d.Trade, 2*d.Practice)
	f.warpInFormation(f.place(d.Line).point)
	f.Gold = y.Tool.Price - 1
	if c := f.pierCard(f.place(d.Line)); c == nil || len(c.Replies) != 2 || !strings.Contains(c.Clue, fmt.Sprintf("%dg", y.Tool.Price)) {
		t.Fatal("free routes with a short wallet", c)
	}
	f.Gold++
	f.drydockReply(d.Line, "winch")
	offer := f.pierCard(f.place(d.Line))
	if offer == nil || len(offer.Replies) != 2 || !strings.Contains(offer.Replies[0].ID, "confirm:") {
		t.Fatal("no quote", offer)
	}
	confirm := "confirm:" + d.Winch.quote
	f.Gold--
	f.drydockReply(d.Line, confirm)
	if f.Gold != y.Tool.Price-1 || f.Marks[y.toolMark()] != 0 {
		t.Fatal("stale purchase")
	}
	f.Gold++
	f.drydockReply(d.Line, "cast:back")
	f.drydockReply(d.Line, confirm)
	if f.Gold != y.Tool.Price || f.Marks[y.toolMark()] != 0 {
		t.Fatal("cancelled purchase")
	}
	f.warpInFormation(f.place("market").point)
	lot := f.toolFrame(y, "market", false).Lot
	if lot == nil {
		t.Fatal("no competing guild tool")
	}
	f.commerce(lot.Command)
	if f.Gold != 0 || f.Marks[y.toolMark()] != 1 {
		t.Fatal("could not install through Tools")
	}
	f.warpInFormation(f.place(d.Line).point)
	c := f.pierCard(f.place(d.Line))
	if c == nil || len(c.Replies) != 2 || !strings.Contains(c.Clue, y.Tool.Name) {
		t.Fatal("owner not recognized", c)
	}
	for i, b := range d.Banks {
		if !strings.Contains(c.Replies[i].Label, f.material(b.Net).Name) {
			t.Fatal(c.Replies)
		}
	}
	f.drydockReply(d.Line, "cast:1")
	b := d.Banks[1]
	for n := range 3 {
		f.drydockReply(b.Site, fmt.Sprintf("pull:%d:%d", n, f.drydockTension()))
	}
	n := f.count(b.Net)
	f.drydockReply(b.Drop, "deliver")
	f.drydockReply(b.Drop, "deliver")
	if f.count(b.Net) != n+y.Tool.Quantity {
		t.Fatal("existing owner net")
	}
}

func TestEarnedHandline(t *testing.T) {
	src := os.Getenv("KITHLANDS_HANDLINE")
	if src == "" {
		t.Skip("requires trio riverpearl-choice.json from TestDrydockFishing with 2 flax, 1 iron and trained Weaving")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"pike", "pearl"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, src, "winch-"+name)
			p.prepared = true
			c := p.campaign
			d := p.f.secondToll.shoals.Lightship.fishing
			b := d.Banks[side]
			y := p.f.economy.Exchange.Works.Yards[d.Winch.yard]
			tool := y.Tool
			price := tool.Price
			gold, goods, stock := p.f.Gold, p.f.count(b.Item), p.f.count(b.Net)
			if p.f.progress(d.Quest) != 2 || gold < price || p.f.Marks[y.toolMark()] != 0 {
				t.Fatal("need the first handline choice")
			}
			c.visit(d.Line)
			save("line")
			card := c.v.Council
			if card == nil || len(card.Replies) != 3 || !strings.Contains(card.Replies[2].Label, fmt.Sprint(price)) {
				t.Fatal("free alternatives or price missing", card)
			}
			review := "reply:" + card.Replies[2].ID
			c.tick(review)
			c.tick(review)
			card = c.v.Council
			if card == nil || len(card.Replies) != 2 || !strings.Contains(card.Clue, fmt.Sprint(gold-price)) || p.f.Gold != gold {
				t.Fatal("quote", card)
			}
			save("review")
			confirm := "reply:" + card.Replies[0].ID
			c.tick("reply:" + card.Replies[1].ID)
			c.tick(confirm)
			if p.f.Gold != gold {
				t.Fatal("stale confirmation")
			}
			c.tick(review)
			c.tick(confirm)
			c.tick(confirm)
			if p.f.Gold != gold-price || p.f.Marks[y.toolMark()] != 1 || c.wear.tools != price {
				t.Fatal("winch receipt", p.v.Message)
			}
			trialCheckpoint(p, dir)
			save("owned")
			pierChoice(c, d.Line, fmt.Sprintf(":cast:%d", side))
			if side == 1 {
				pierChoice(c, b.Site, fmt.Sprintf(":pull:0:%d", 1-p.f.drydockTension()))
				if p.f.count(b.Net) != stock || p.f.Marks[drydockSnag] == 0 {
					t.Fatal("premature bonus")
				}
				pierChoice(c, d.Line, ":retie")
			}
			c.visit(b.Site)
			for n := range 3 {
				c.tick(fmt.Sprintf("reply:toll:%s:pull:%d:%d", b.Site, n, p.f.drydockTension()))
			}
			pierChoice(c, b.Drop, ":deliver")
			c.tick("reply:toll:" + b.Drop + ":deliver")
			trialCheckpoint(p, dir)
			gain := 1
			if b.Item == b.Net {
				gain += tool.Quantity
			}
			if p.f.count(b.Item) != goods+gain || b.Item != b.Net && p.f.count(b.Net) != stock+tool.Quantity {
				t.Fatal("wrong catch", p.f.Goods)
			}
			p.claim(d.Quest.ID)
			save("caught")
			t.Logf("%s and %d extra %s, gold %d to %d", b.Item, tool.Quantity, b.Net, gold, p.f.Gold)
			pierChoice(c, lightReturn, ":cross")
			if side == 1 {
				pilotReedLining(p, dir)
				save("lining")
				return
			}
			p.route("sun_back", "camp")
			premium := 0
			for _, site := range []string{"jetty", "marsh"} {
				node := p.f.economy.Nodes[site]
				before := p.f.count(node.Item)
				expected := p.f.nodeYield(node.Profession, node.Item)
				p.visit(site)
				if p.f.count(node.Item)-before != expected || p.f.toolYield(node.Item) != tool.Quantity {
					p.fail("winch at " + site)
				}
				bid := p.f.localBid(p.f.material(node.Item), "clinker_trade")
				premium += bid * tool.Quantity
				t.Logf("Home %s %d including %d from winch at %dg each in Sootscar", site, expected, tool.Quantity, bid)
			}
			t.Logf("Extra bid per pair %dg, %d pairs before travel and using the materials", premium, (price+premium-1)/premium)
			save("jetty")
		})
	}
}

func pilotReedLining(p *pilgrimage, dir string) {
	c, f := p.campaign, p.f
	d := f.secondToll.shoals.bolts
	p.visit("salt_out")
	pierChoice(c, shoalFerry, ":cross")
	pierChoice(c, shoalPrefix+"shale", ":cross")
	pierChoice(c, shoalPrefix+"cod", ":cross")
	c.acceptQuest(d.Quest.ID)
	pick := func(site, action string) {
		c.visit(site)
		if c.v.Council != nil {
			for _, a := range c.v.Council.Replies {
				if strings.HasSuffix(a.ID, ":"+action) {
					c.turn("reply:" + a.ID)
					return
				}
			}
		}
		c.fail("missing " + action)
	}
	pick(d.Board, "plan:0")
	pick(d.Board, "cut:0")
	site := d.Orders[0].Site
	id := f.Lineup[f.Leader]
	pick(site, "unpick:"+id)
	pick(site, "pull:"+id+":2")
	p.claim(d.Quest.ID)
	c.visit(site)
	r := f.economy.Storage.Tiers
	before := f.Gold
	c.tick("bag:buy:company:" + r[0].ID)
	c.approachQuest("use:" + d.Board)
	station, _ := f.facilities()
	offer := f.nextBag(companyBag, station.Kind, false, false)
	if offer == nil || !offer.CanMake || offer.ID != r[1].ID || f.Gold != before-r[0].Price {
		c.fail(fmt.Sprintf("loom %+v", offer))
	}
	c.tick("bag:craft:company:" + offer.ID + offer.Review)
	trialCheckpoint(p, dir)
	if c.f.BagTiers[companyBag] != 2 || c.f.count("reed") != 0 || c.f.Gold != before-r[0].Price {
		c.fail("reed lining")
	}
	c.t.Logf("Lining tier 2 capacity %d from %d, avoided %dg purchase", offer.Capacity, c.f.bagLimit(companyBag, 1), offer.Price)
}
