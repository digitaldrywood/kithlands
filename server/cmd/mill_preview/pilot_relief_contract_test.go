package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestEarnedHomelandRelief(t *testing.T) {
	src := os.Getenv("KITHLANDS_RELIEF_MINT")
	if src == "" {
		t.Skip("requires the original level 15 Mint trio with six unopened homelands")
	}
	for _, id := range []string{"brin", "kest", "fenn", "vara", "oren", "sol"} {
		t.Run(id, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, src, id)
			c := p.campaign
			f := c.f
			if c.v.Level != 15 || f.Progress.Size != 3 || f.unlocked(id) || f.Chapters[id] != 0 || f.Marks["contract:"+id] != 0 {
				t.Fatal("expected an unrecruited companion on the original Mint ladder")
			}
			recallDrillPilot(c)
			listing := func() contractCard {
				t.Helper()
				for _, card := range c.v.Contracts {
					if card.ID == id {
						return card
					}
				}
				t.Fatal("missing contract", id)
				return contractCard{}
			}
			if listing().Available {
				t.Fatal("available before recruitment")
			}
			start := f.Elapsed
			p.bonds = 1
			p.recruit(id)
			if !f.unlocked(id) || !f.completedOrigin(id) || !listing().Available {
				c.fail("no contract after homecoming")
			}
			if outgoing := listing().Bring; outgoing != "" {
				c.turn("contract:bring:" + id + ":" + outgoing)
			}
			if !slices.Contains(f.Lineup[:], id) || listing().Bring != "" {
				c.fail("could not bring recruit")
			}
			t.Logf("Recruited %s in %.1fs, party %v, pledge %d", id, f.Elapsed-start, f.Lineup, f.contractPledge(id, 1))
			save("recruit")
			c.pressure = &partyPressure{}
			for tier := 1; tier <= reliefTier; tier++ {
				card := listing()
				d := f.contract(id)
				if card.Tier != tier || card.Level != contractLevel(tier) || card.Clears != tier-1 || !card.Available || !strings.Contains(card.Description, d.visit(tier).Description) {
					t.Fatal("wrong follow-up", tier, card)
				}
				if tier == reliefTier {
					save("ready")
				}
				elapsed, gold, encounters := f.Elapsed, f.Gold, c.encounters
				c.mission("contract", id)
				t.Logf("%s tier %d in %.1fs, %d encounters, low %d%%, %d downs, +%dg, relic %d", id, tier, f.Elapsed-elapsed, c.encounters-encounters, c.low, c.downs, f.Gold-gold, f.Marks["relic:"+id])
				if f.Marks["contract:"+id] != tier || f.Marks["relic:"+id] == 0 || !slices.Contains(f.Lineup[:], id) || c.wipes != 0 {
					c.fail("lost companion or contract turn-in")
				}
			}
			if f.Marks["relief:"+id] != 1 || !listing().Available || listing().Tier != reliefTier {
				c.fail("missing relief completion")
			}
			save("home")
		})
	}
}

func reachReliefCounter(c *campaign, id string) {
	c.t.Helper()
	c.turn("contract:" + id)
	c.turn("contract:depart:" + id)
	for range 720 {
		switch {
		case c.f.Contract == nil || c.v.Story.ID != id:
			c.fail("lost contract before reward")
		case c.v.Combat:
			c.fight()
		case c.f.pending != "" || c.v.Remaining > 0 || c.f.Contract.Delay > 0:
			c.turn("")
		case c.f.Contract.Ready:
			if c.v.Council != nil && c.v.Council.Errand != nil {
				return
			}
			c.input(contractTurnIn(c.t, c.f, c.v))
		default:
			c.turn(c.storyCommand())
		}
	}
	c.fail("unreachable contract reward")
}

func TestEarnedReliefFitting(t *testing.T) {
	root := os.Getenv("KITHLANDS_RELIEF_READY")
	if root == "" {
		t.Skip("requires the ready and recruit saves from TestEarnedHomelandRelief")
	}
	for _, name := range []string{"brin", "kest", "fenn", "vara", "oren", "sol", "brin-other"} {
		t.Run(name, func(t *testing.T) {
			id, _, other := strings.Cut(name, "-")
			stage := "ready"
			if other {
				stage = "recruit"
			}
			p, save := earnedDrillFrom(t, fieldShared, filepath.Join(root, id+"-"+stage+".json"), name)
			if other {
				for range 2 {
					p.mission("contract", id)
				}
				reachReliefCounter(p.campaign, id)
				p.turn("reply:contract:alternative")
			}
			f := p.f
			previous := f.Marks["relic:"+id]
			if f.Marks["contract:"+id] != 3 || previous != 1 && previous != 2 || (previous == 2) != other {
				t.Fatal("wrong tier three relic")
			}
			old := f.Equipment[len(f.Equipment)-1]
			p.turn("equip:" + old.ID)
			if f.rewardLoadout(f.hero(id)).worn[old.Slot].ID != old.ID {
				t.Fatal("prior relic unusable", old)
			}
			reachReliefCounter(p.campaign, id)
			save("counter")
			if err := f.save(p.path); err != nil {
				t.Fatal(err)
			}
			for i, reply := range []string{"claim", "alternative"} {
				t.Run(reply, func(t *testing.T) {
					r, save := earnedDrillFrom(t, fieldShared, p.path, name+"-"+reply)
					g := r.f
					h := g.hero(id)
					personal := g.heroLevel(id)
					d := g.contract(id)
					r.turn("use:" + g.contractGoal().ID)
					card := r.v.Council
					if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
						r.fail("missing relief choices")
					}
					choice := card.Errand.Choices[i]
					route, level, tag := 3-previous, personal, "Fitted now"
					if i == 1 {
						route, level, tag = previous, contractLevel(reliefTier), "Needs Lv"
					}
					if !strings.Contains(choice.Summary, fmt.Sprintf("%s Lv %d", h.Name, personal)) || !strings.Contains(choice.Summary, tag) || choice.NextHunt != d.route(reliefTier, route).Objective {
						t.Fatal("wrong forecast", choice)
					}
					kit := g.rewardLoadout(h)
					serial, gold := g.Serial, g.Gold
					cmd := "reply:contract:" + reply
					r.turn(cmd)
					r.tick(cmd)
					if g.Contract != nil || g.Serial != serial+1 || g.Marks["relic:"+id] != route || g.Marks["relief:"+id] != 1 || g.Gold-gold != card.Errand.Gold {
						r.fail("wrong payout")
					}
					piece := g.Equipment[len(g.Equipment)-1]
					shown := g.fittedFor(piece, h)
					if piece.Level != level || choice.Name != shown.Name || choice.ID != piece.Slot || choice.Comparison != rewardComparison(g.comparison(piece, &kit)) {
						t.Fatal("claim differs from card", choice, piece)
					}
					change := g.comparison(piece, &kit)
					r.turn("equip:" + piece.ID)
					if i == 0 && (piece.Slot == old.Slot || max(change.Power, change.Armor) <= 0) {
						t.Fatal("no gain over prior relic", piece, change)
					}
					trialCheckpoint(r, fieldShared)
					next := r.f.rewardLoadout(h)
					if next.worn[old.Slot].ID != old.ID || (next.worn[piece.Slot].ID == piece.ID) != (i == 0) || r.f.Marks["relic:"+id] != route || r.f.planContract(d).Route != route {
						r.fail("wrong wear or route after reload")
					}
					if r.f.contractRelics(d, reliefTier)[0].level != contractLevel(reliefTier) {
						t.Fatal("duplicate first fitting")
					}
					save("home")
					t.Logf("%s %s %s, prior %s, route %d", choice.Summary, choice.Name, choice.Comparison, old.Slot, route)
				})
			}
		})
	}
}
