package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func pilotEnchant(c *campaign, choice int) {
	c.t.Helper()
	f := c.f
	l := &f.inkLesson
	if choice < 1 || choice > len(l.Choices) {
		c.fail("unknown ferry rune")
	}
	start, gold := f.Elapsed, f.Gold
	if !f.hasProfession("Enchanting") {
		c.turn("trade:learn:Enchanting")
	}
	q, ok := f.inkQuest()
	if !ok || !f.hasProfession("Mining") {
		c.fail("missing level 7 enchanter")
	}
	skill := f.tradeXP("Enchanting")
	c.acceptQuest(q.ID)
	for range 2 {
		var row journalEntry
		for _, entry := range c.v.Quests {
			if entry.ID == q.ID {
				row = entry
				break
			}
		}
		if row.Recipe != "" {
			break
		}
		site, ok := strings.CutPrefix(row.Action, "use:")
		if !ok || site == "" {
			c.fail("no ink ingredient directions")
		}
		c.visit(site)
		if row.Supply != "" {
			c.turn("buy:" + row.Supply)
		}
		for range 60 {
			if f.gathering == "" {
				break
			}
			c.tick("")
		}
	}
	c.visit(q.To)
	for _, r := range c.v.Recipes {
		if r.ID != l.Recipe || !r.CanMake {
			continue
		}
		cmd, review := "make:"+r.ID, r.BatchReview
		if r.Reserved {
			cmd, review = "make:keep:"+r.ID, r.KeepReview
		}
		if review != nil {
			cmd = review.Command
		}
		c.turn(cmd)
		break
	}
	ink := f.count(l.ink.Output)
	if f.progress(q) != 1 || ink == 0 {
		c.fail("ink not made")
	}
	reply := func(site, verb string) {
		c.approachQuest("use:" + site)
		c.turn("use:" + site)
		card := c.v.Council
		if card == nil {
			c.fail("missing mooring " + site)
		}
		i := slices.IndexFunc(card.Replies, func(a answer) bool { return strings.Contains(a.ID, ":"+verb) })
		if i < 0 {
			c.fail("missing mooring action " + verb)
		}
		c.turn("reply:" + card.Replies[i].ID)
	}
	reply(l.Start, "restore")
	if f.count(l.ink.Output) != ink-1 || f.progress(q) != 2 {
		c.fail("missing restoration")
	}
	reply(l.Start, "sail")
	if !f.near(f.place(l.End)) {
		c.fail("ferry did not cross")
	}
	power, _, mana := f.bonus(f.Leader)
	effect := l.Choices[choice-1].Effect
	reply(l.End, effect)
	after, _, regen := f.bonus(f.Leader)
	if f.progress(q) != 3 || f.Buffs[effect] <= f.Elapsed || f.Marks["ward:"+q.ID] != choice {
		c.fail("missing ward effect")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	reply(l.End, "sail")
	if !f.near(f.place(l.Start)) {
		c.fail("lost ferry ride after handoff")
	}
	paid := f.PaidQuests[q.ID]
	c.t.Logf("Ink %s · %.1fs, Enchanting %d → %d, %s +%d power +%d mana, earned %d XP and %d gold, net %d gold, free round-trip %.1fm", f.Lineup[f.Leader], f.Elapsed-start, skill, f.tradeXP("Enchanting"), effect, after-power, regen-mana, paid.XP, paid.Gold, f.Gold-gold, 2*f.place(l.Start).dist(f.place(l.End).point))
	c.visit("camp")
}

func TestPilotSeal(t *testing.T) {
	source := os.Getenv("KITHLANDS_CHARM_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_CHARM_REPLAY to an earned solo post-Mint save with unselected trades")
	}
	for i, name := range []string{"oar", "channel"} {
		t.Run(name, func(t *testing.T) {
			path := restSaveCopy(t, source)
			c := restReplay(t, path)
			p := &pilgrimage{campaign: c, path: path}
			proof := func(label string) {
				p.checkpoint(label)
				if dir := os.Getenv("KITHLANDS_CHARM_PROOF"); dir != "" {
					if err := p.f.save(filepath.Join(dir, name+"-"+label+".json")); err != nil {
						t.Fatal(err)
					}
				}
			}
			p.visit("camp")
			pilotEnchant(c, i+1)
			start, gold := p.f.Elapsed, p.f.Gold
			p.route("market", "buy:iron", "buy:sage", "bench", "make:guild_ironink")
			t.Logf("Enchanting %d practice %d, ink %d", p.f.tradeLevel("Enchanting"), p.f.tradeXP("Enchanting"), p.f.count("ironink"))
			l, q := pilotDiscovery(t, p, "guild_ironink", i, proof)
			p.visit(q.To)
			proof("bench")
			r := l.unlock
			before := p.f.count(r.Output)
			p.turn("make:" + r.ID)
			if p.f.count(r.Output) != before+1 {
				p.fail("seal failed")
			}
			p.turn("consume:" + r.Output)
			if p.f.count(r.Output) != before+1 {
				p.fail("seal wasted")
			}
			proof("seal")
			t.Logf("Seal %.1fs L%d gold %d→%d, %d kills", p.f.Elapsed-start, p.v.Level, gold, p.f.Gold, p.kills)
			if i != 0 {
				return
			}
			p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
			target := p.f.foe("dive_notary")
			key := "curse:" + p.f.Lineup[0]
			spent := false
			for range 340 {
				if target == nil || p.downs > 0 {
					p.fail("unsafe")
				}
				switch {
				case p.v.Combat:
					if left := p.f.Cooldowns[key]; !spent && left > 0 && !p.f.channeling(0) {
						p.tick("consume:" + r.Output)
						if p.f.Cooldowns[key] > 0 || p.f.count(r.Output) != before {
							p.fail("seal did not break curse")
						}
						t.Logf("Seal lifted %.1fs curse at %d HP against %s", left, p.f.Progress.HP[0], p.v.Target)
						spent = true
					} else if spent {
						p.fight()
					} else {
						p.tick("")
					}
				case target.HP <= 0:
					if !spent {
						p.fail("no curse")
					}
					proof("spent")
					return
				case len(p.f.path) > 0 || p.f.engaging != "":
					p.turn("")
				case target.dist(p.f.anchor()) <= engageRange:
					p.turn("engage:" + target.ID)
				default:
					p.input(fieldCommand{Go: true, point: target.point})
				}
			}
			p.fail("fight stalled")
		})
	}
}

func TestSealParty(t *testing.T) {
	f := marchingTrio(t)
	const seal = "ferry_seal"
	f.give(seal, 3)
	f.Foes[0].Chasing = true
	other := "poison:" + f.Lineup[0]
	f.Cooldowns[other] = 11
	f.startSupply(seal)
	if f.count(seal) != 3 || f.Progress.Message != "No nearby curse" {
		t.Fatal("healthy use", f.Progress.Message)
	}
	self, ally := "curse:"+f.Lineup[0], "curse:"+f.Lineup[1]
	f.Cooldowns[self], f.Cooldowns[ally] = 7, afflictionDuration
	f.Members[1] = f.Members[0]
	before := f.incomingDamage(&f.Foes[0], 1, 20, false, false)
	bag := f.frame(false).Inventory
	i := slices.IndexFunc(bag, func(m fieldItem) bool { return m.ID == seal })
	if i < 0 || bag[i].UseBlock != "" || !strings.Contains(bag[i].Use, f.hero(f.Lineup[1]).Name) {
		t.Fatal("missing target")
	}
	f.startSupply(seal)
	after := f.incomingDamage(&f.Foes[0], 1, 20, false, false)
	if before <= after || f.count(seal) != 2 || f.Cooldowns[self] != 7 || f.Cooldowns[ally] != 0 || f.Cooldowns[other] != 11 {
		t.Fatal("ally dispel", before, after, f.Cooldowns)
	}
	t.Logf("Seal · damage %d→%d", before, after)
	f.Cooldowns[ally] = afflictionDuration
	f.Members[1].X += formationTether + 1
	f.startSupply(seal)
	f.startSupply(seal)
	if f.count(seal) != 1 || f.Cooldowns[self] != 0 || f.Cooldowns[ally] != afflictionDuration {
		t.Fatal("outside range")
	}
	f.Members[1] = f.Members[0]
	f.Progress.HP[1] = 0
	f.startSupply(seal)
	if f.count(seal) != 1 {
		t.Fatal("downed target")
	}
}
