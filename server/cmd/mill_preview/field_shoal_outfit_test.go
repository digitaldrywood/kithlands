package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestFerryOrder(t *testing.T) {
	dir := trialBandDir(t)
	for i, site := range []string{shoalPrefix + "cod", lightFerry} {
		t.Run(site, func(t *testing.T) {
			base := marchingTrio(t)
			base.openSchool()
			base.awardXP(base.rules.Levels[14] - base.Progress.XP)
			p := &pilgrimage{campaign: &campaign{t: t, f: base}, path: filepath.Join(t.TempDir(), "crew.json")}
			trialCheckpoint(p, dir)
			f := p.f
			f.awardXP(f.rules.Levels[17] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warpInFormation(f.place(site).point)
			f.Gold = 500
			if _, fits := f.ferryFittings(site); len(fits) != 0 {
				t.Fatal("early cloth")
			}
			for _, j := range f.secondToll.shoals.Jobs[:10] {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			d := &f.secondToll.shoals.Outfit
			cut := d.Cuts[i]
			_, fits := f.ferryFittings(site)
			if len(fits) < 2 {
				t.Fatalf("crew choices %v", fits)
			}
			pick := fits[1]
			worn := f.rollLimitedItem(pick.gear.TemplateID, 0, 0, 1)
			f.storeGear(worn)
			f.commerce("equip:" + worn.ID)
			_, fits = f.ferryFittings(site)
			selected := slices.IndexFunc(fits, func(offer ferryFitting) bool { return offer.hero == pick.hero })
			if selected < 0 || fits[selected].worn != worn.Name || fits[selected].ticket == pick.ticket || fits[selected].delta == pick.delta {
				t.Fatal("replacement quote did not reflect actual gear", fits)
			}
			pick = fits[selected]
			review := func() { f.shoalReply(site, pick.ticket) }
			buy := func() { f.shoalReply(site, pick.ticket+":buy") }
			qty, gold := len(f.Equipment), f.Gold
			buy()
			review()
			card := f.pierCard(f.place(site))
			if !strings.Contains(card.Clue, worn.Name) || !strings.Contains(card.Clue, pick.delta) || !strings.Contains(card.Clue, cut.Other) || !strings.Contains(card.Question, f.hero(pick.hero).Name) {
				t.Fatal("missing comparison", card)
			}
			f.shoalReply(site, "cut:back")
			buy()
			review()
			f.Gold = cut.Price - 1
			if !strings.Contains(f.pierCard(f.place(site)).Clue, "g of ") {
				t.Fatal("missing cost")
			}
			buy()
			if f.Gold != cut.Price-1 {
				t.Fatal("charged without funds")
			}
			f.Gold = gold
			for _, pack := range []string{companyBag, pick.hero} {
				for !f.bagFull(pack) {
					g := fieldItem{ID: "filler"}
					if pack != companyBag {
						g.PackID = pack
					}
					f.Equipment = append(f.Equipment, g)
				}
			}
			review()
			if !strings.Contains(f.pierCard(f.place(site)).Clue, d.Full) {
				t.Fatal("no bag warning")
			}
			buy()
			f.Equipment = f.Equipment[:qty]
			if f.Gold != gold || f.Marks[secondCut] != 0 {
				t.Fatal("charged without consent or space")
			}
			review()
			buy()
			buy()
			if len(f.Equipment) != qty+1 || f.Equipment[qty].OwnerID != pick.hero || !f.Equipment[qty].Equipped || f.Gold != gold-cut.Price || f.Marks[secondCut] != i+1 {
				t.Fatal("bad commission", f.Progress.Message)
			}
			trialCheckpoint(p, dir)
			for _, dock := range []string{shoalPrefix + "cod", lightFerry} {
				if _, next := p.f.ferryFittings(dock); len(next) != 0 {
					t.Fatal("spent cloth twice")
				}
			}
		})
	}
}

func TestEarnedFerryOrder(t *testing.T) {
	root := os.Getenv("KITHLANDS_FERRY_REPLAY")
	if root == "" {
		t.Skip("requires earned Cod and Lightship dock saves")
	}
	dir := trialBandDir(t)
	for i, site := range []string{shoalPrefix + "cod", lightFerry} {
		t.Run(site, func(t *testing.T) {
			path := restSaveCopy(t, filepath.Join(root, []string{"cod.json", "light.json"}[i]))
			g := trialGame20(t)
			f, err := g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, low: 100}
			c.visit(site)
			_, fits := f.ferryFittings(site)
			if len(fits) != 2 {
				t.Fatalf("missing fit %v", fits)
			}
			fit := fits[0]
			if !slices.ContainsFunc(c.v.Council.Replies, func(a answer) bool { return strings.HasSuffix(a.ID, ":cross") }) {
				t.Fatal("free ferry missing")
			}
			gold, xp := f.Gold, f.Progress.XP
			replyPier(c, site, fit.ticket)
			t.Log(c.v.Council.Question, c.v.Council.Clue)
			replyPier(c, site, ":buy")
			if f.Gold != gold-f.secondToll.shoals.Outfit.Cuts[i].Price || f.Progress.XP != xp || f.rewardLoadout(f.hero(fit.hero)).worn[fit.gear.Slot].ID != fit.gear.ID {
				t.Fatal("purchase failed", f.Progress.Message)
			}
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			check, err := g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			if check.Marks[secondCut] != i+1 || check.Gold != f.Gold || check.rewardLoadout(check.hero(fit.hero)).worn[fit.gear.Slot].ID != fit.gear.ID {
				t.Fatal("lost outfit on reload")
			}
			replyPier(c, site, ":cross")
		})
	}
}

func pilotPacketCoat(c *campaign, wearer string) {
	c.t.Helper()
	c.visit(shoalFerry)
	save := func(stage string) {
		if out := os.Getenv("KITHLANDS_DRILL_SAVES"); out != "" {
			if err := c.f.writeSave(filepath.Join(out, "packet-"+wearer+"-"+stage+".json"), os.Link); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	_, fits := c.f.ferryFittings(shoalFerry)
	for _, fit := range fits {
		if fit.hero != wearer {
			continue
		}
		save("offer")
		before := c.f.Gold
		replyPier(c, shoalFerry, ":"+fit.ticket)
		cut := c.f.secondToll.shoals.Outfit.Cuts[packetCoat]
		if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, cut.Other) || !strings.Contains(c.v.Council.Clue, fit.delta) || c.f.Gold != before {
			c.fail("packet coat tradeoff")
		}
		replyPier(c, shoalFerry, ":"+fit.ticket+":buy")
		if c.f.Gold != before-cut.Price || c.f.rewardLoadout(c.f.hero(wearer)).worn[fit.gear.Slot].ID != fit.gear.ID {
			c.fail("packet coat fitting")
		}
		c.t.Logf("Packet coat for %s at %.1fs · %s for %d gold", wearer, c.f.Elapsed, fit.delta, cut.Price)
		save("paid")
		return
	}
	c.fail("no packet coat for " + wearer)
}

func TestEarnedPacketCoat(t *testing.T) {
	src := os.Getenv("KITHLANDS_PACKET_TRIO")
	if src == "" {
		t.Skip("requires earned Mint trio")
	}
	dir := trialBandDir(t)
	for _, who := range []string{"", "rook", "mira"} {
		t.Run("coat-"+who, func(t *testing.T) {
			t.Setenv("KITHLANDS_PACKET_COAT", who)
			p := trialMintRoad(t, src, dir, 3)
			p.continuous, p.skipBunks = true, true
			p.pressure = &partyPressure{}
			start := p.f.Elapsed
			pilotShoalRoute(p, dir, 1, nil, "", "shoal_pitch")
			p.continuous = false
			trialCheckpoint(p, dir)
			if p.wipes != 0 || !p.f.done("shoal_call") {
				t.Fatal("lost party before Cod’s End")
			}
			_, fits := p.f.ferryFittings(shoalPrefix + "cod")
			var worn float64
			if who != "" {
				coat := p.f.rewardLoadout(p.f.hero(who)).worn["body"]
				if !strings.HasPrefix(coat.Name, p.f.secondToll.shoals.Outfit.Cuts[packetCoat].Name) || p.f.Marks[secondCut] != packetCoat+1 || len(fits) != 0 || p.f.clothWearer() != -1 {
					t.Fatal("invalid packet cut or remaining bolt", coat)
				}
				if g := p.wear.items[coat.ID]; g != nil {
					worn = g.worn
				}
				if worn <= 0 {
					t.Fatal("coat never worn")
				}
			} else if len(fits) == 0 || p.f.Marks[secondCut] != 0 {
				t.Fatal("cloth missing")
			}
			t.Logf("Crossing %.1fs · coat %.1fs · combat %.1fs · %d encounters · %d%% low · %d gold · %d XP", p.f.Elapsed-start, worn, float64(p.combat)/10, p.encounters, p.low, p.f.Gold, p.f.Progress.XP)
		})
	}
}

func TestPacketCloth(t *testing.T) {
	dir := trialBandDir(t)
	for _, crew := range []func(*testing.T) *fieldSession{fresh, marchingTrio} {
		f := crew(t)
		f.openSchool()
		f.awardXP(f.rules.Levels[14] - f.Progress.XP)
		p := &pilgrimage{campaign: &campaign{t: t, f: f}, path: filepath.Join(t.TempDir(), "packet.json")}
		trialCheckpoint(p, dir)
		f = p.f
		f.warpInFormation(f.place(shoalFerry).point)
		f.questItem("done:"+diveFinal, 1)
		if _, fits := f.ferryFittings(shoalFerry); len(fits) != 0 {
			t.Fatal("packet tailoring before warrant")
		}
		f.questItem("accepted:"+shoalPass, 1)
		_, fits := f.ferryFittings(shoalFerry)
		if len(fits) != f.Progress.Size-1 {
			t.Fatal("companion count", len(fits))
		}
		if len(fits) == 0 {
			continue
		}
		for _, fit := range fits {
			if fit.hero == f.Lineup[0] || fit.gear.Level != 15 || fit.gear.Slot != "body" || fit.gear.Value >= f.secondToll.shoals.Outfit.Cuts[packetCoat].Price {
				t.Fatal("invalid companion coat", fit)
			}
		}
		f.Gold = 200
		f.shoalReply(shoalFerry, fits[0].ticket)
		f.shoalReply(shoalFerry, fits[1].ticket+":buy")
		f.shoalReply(shoalFerry, fits[0].ticket)
		f.questItem("done:"+shoalPass, 1)
		f.shoalReply(shoalFerry, fits[0].ticket+":buy")
		if _, offers := f.ferryFittings(shoalFerry); len(offers) != 0 || f.Gold != 200 || f.Marks[secondCut] != 0 {
			t.Fatal("stale packet order charged")
		}
	}
}
