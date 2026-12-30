package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRelayRecovery(t *testing.T) {
	root := os.Getenv("KITHLANDS_RELAY_ROOT")
	if root == "" {
		t.Skip("requires injured solo founders at the singing bowl")
	}
	dir := trialBandDir(t)
	for _, name := range []string{"brin", "fenn"} {
		for _, path := range []string{"bunk", "release"} {
			t.Run(name+"/"+path, func(t *testing.T) {
				p := soloMintRoad(t, filepath.Join(root, name, "voyage-1-4.json"), dir)
				f := p.f
				q := f.secondToll.coal.Sounding.Jobs[1].Quest
				d := f.secondToll.coal.Sounding.Relay
				p.visit(d.Vent.Site)
				card := p.v.Council
				if card == nil || !strings.Contains(card.Question, d.Rest.Lead) || !strings.Contains(card.Question, f.relayRoute().Danger) {
					t.Fatalf("missing warning at %v HP", f.Progress.HP)
				}
				t.Logf("before %d/%d HP", f.Progress.HP[0], f.member(f.Progress, 0).MaxHP)
				if path == "bunk" {
					replyPier(p.campaign, d.Vent.Site, ":relay:rest:4")
					trialCheckpoint(p, dir)
					f = p.f
					coalGuide(p, q, d.Rest.Site, true)
					p.bunk(d.Rest.Site)
					coalGuide(p, q, d.Vent.Site, true)
					p.visit(d.Vent.Site)
					if p.v.Council == nil || strings.Contains(p.v.Council.Question, d.Rest.Lead) {
						p.fail("stale rest advice")
					}
				}
				replyPier(p.campaign, d.Vent.Site, ":relay:4:1")
				east := f.relayRoute().East.Site
				if path == "bunk" {
					p.visit(east)
					if p.wipes != 0 || f.Marks[relayGuard] != 0 || f.Marks[relayRest] != 0 {
						p.fail("failed despite recovery")
					}
					t.Logf("finished at %d HP", f.Progress.HP[0])
					return
				}
				f.graveyards = true
				p.turn("use:" + east)
				for i := 0; i < 360 && !f.departed(); i++ {
					if p.v.Combat {
						p.fight()
					} else {
						p.turn("")
					}
				}
				if !f.departed() {
					p.fail("did not reproduce the original wipe")
				}
				pulse(f, fieldCommand{Action: "recovery:release"})
				if f.anchor() != f.place("coal_camp").point {
					t.Fatalf("released at %v", f.anchor())
				}
				pulse(f, fieldCommand{Action: "recovery:walk"})
				steps := 0
				for ; steps < 600 && !f.canReclaim() && len(f.path) > 0; steps++ {
					pulse(f, fieldCommand{})
				}
				if !f.canReclaim() {
					t.Fatalf("spirit stalled at %v, path %v", f.anchor(), f.path)
				}
				t.Logf("spirit walk %.1fs", float64(steps+1)*fieldPulse.Seconds())
				pulse(f, fieldCommand{Action: "recovery:reclaim"})
				if f.departed() || f.ReturningGrace <= 0 || f.Marks[relayGuard] == 0 || f.progress(q) != 2 {
					t.Fatal("lost guard or player control")
				}
			})
		}
	}
}

func TestRelayPay(t *testing.T) {
	root := os.Getenv("KITHLANDS_RELAY_ROOT")
	if root == "" {
		t.Skip("requires solo founders before Mint wages")
	}
	dir := trialBandDir(t)
	for _, name := range []string{"brin", "fenn"} {
		for i, label := range []string{"cash", "weapon", "coat"} {
			t.Run(name+"/"+label, func(t *testing.T) {
				p := soloMintRoad(t, filepath.Join(root, name, "before-pay.json"), dir)
				p.continuous = true
				c, f := p.campaign, p.f
				q := f.secondToll.mint.Jobs[4].Quest
				c.visit(q.NPC)
				c.tick("talk:" + q.ID)
				card := c.v.Council
				if card == nil || len(card.Replies) != 3 {
					p.fail("missing wages")
				}
				c.turn("reply:" + card.Replies[i].ID)
				if i > 0 {
					item := f.PaidQuests[q.ID].GearID
					c.turn("equip:" + item)
					if !slices.ContainsFunc(c.v.Inventory, func(g fieldItem) bool { return g.ID == item && g.Equipped }) {
						p.fail("wage item was not worn")
					}
				}
				pierChoice(c, mintReturn, ":ascend")
				if out := os.Getenv("KITHLANDS_RELAY_PROOF"); out != "" {
					path := filepath.Join(out, name+"-"+label)
					if err := os.Mkdir(path, 0700); err != nil {
						t.Fatal(err)
					}
					t.Setenv("KITHLANDS_RELAY_SAVES", path)
				}
				orchardApproach(p, 0, 2, true)
				pilotYard(p, dir, false, 4)
				pilotSounding(p, dir, false)
				if !f.done(coilQuest) || c.downs != 0 || c.wipes != 0 {
					p.fail("relay run failed")
				}
				t.Logf("%s %s at %.1fs gold %d XP %d", name, label, f.Elapsed, f.Gold, f.Progress.XP)
			})
		}
	}
}
