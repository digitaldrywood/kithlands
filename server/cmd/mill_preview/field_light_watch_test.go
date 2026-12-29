package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEarnedSignal(t *testing.T) {
	root := os.Getenv("KITHLANDS_SIGNAL_REPLAY")
	if root == "" {
		t.Skip("requires earned solo and trio wick spool arrivals")
	}
	dir := trialBandDir(t)
	for lens, n := range []string{"1", "3"} {
		t.Run(n, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(root, n+"-shoal_rat.json"), n)
			c, f := p.campaign, p.f
			if c.v.Level != 19 || f.Marks["accepted:shoal_optic"] == 0 || f.done("shoal_optic") || f.foe(westMastiff) != nil || f.foe(eastSlinger) != nil {
				c.fail("wrong arrival")
			}
			for i := 14; i <= 15; i++ {
				j := f.secondToll.shoals.Jobs[i]
				if i == 15 {
					c.acceptQuest(j.Quest.ID)
				}
				for step := 0; step <= 2; step++ {
					s := f.shoalStep(i, step)
					if guard := f.rigGuard(i, step); guard != nil {
						pilotRigGuard(p, i, step, s.Site, guard)
					}
					k := s.Correct
					if i == 14 && step == 2 {
						k = lens
					}
					if i == 15 && step == 2 {
						c.visit(s.Site)
						save("offer")
						if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, "mastiff") || !strings.Contains(c.v.Council.Clue, "slinger") {
							c.fail("missing threat warning")
						}
					}
					pierChoice(c, s.Site, ":"+f.shoalAnswer(i, step, k, s))
				}
				if i == 14 {
					c.visit(j.Quest.NPC)
					c.claim(j.Quest.ID)
				}
			}
			if c.wipes != 0 || c.downs != 0 || f.Marks[lightGuards] != 3 || f.Marks[lightPending] != 3 {
				c.fail("unprepared crosswalk")
			}
			save("armed")
			if err := f.save(p.path); err != nil {
				t.Fatal(err)
			}
			for first, guard := range []string{westMastiff, eastSlinger} {
				for _, mode := range []string{"active", "passive"} {
					label := n + "-" + guard + "-" + mode
					t.Run(label, func(t *testing.T) {
						r, save := earnedDrillFrom(t, dir, p.path, label)
						signalCombat(r, dir, first, mode, save)
					})
				}
			}
		})
	}
}

func signalCombat(p *pilgrimage, dir string, first int, mode string, save func(string)) {
	c := p.campaign
	c.pressure = &partyPressure{}
	c.patrolCasts = map[string]int{}
	c.patrolImpacts = map[string]int{}
	c.patrolStops = map[string]int{}
	c.soloBasics = mode == "passive"
	c.companionsOnly = mode == "passive"
	ids := []string{westMastiff, eastSlinger}
	d := c.f.secondToll.shoals.Lightship.Sights
	q := c.f.secondToll.shoals.Jobs[15].Quest
	defer func() {
		c.t.Logf("Glasses %d first=%s mode=%s combat=%.1fs kills=%d low=%d downs=%d wipes=%d hp=%v mana=%.1f casts=%v stopped=%v hits=%v", c.f.Progress.Size, ids[first], mode, float64(c.combat)/10, c.kills, c.low, c.downs, c.wipes, c.f.Progress.HP, c.f.Mana[2], c.patrolCasts, c.patrolStops, c.patrolImpacts)
	}()
	for leg, side := range []int{first, 1 - first} {
		f := c.f
		id := ids[side]
		i, e := f.liveFoe(id)
		if e == nil || (f.currentPatrol(i).Opener == nil) != (leg == 1) || (e.Stun > 0) != (leg == 1) {
			c.fail("wrong opening threat")
		}
		site := d.Pegs[2*side+1-f.shoalIndex(lightLens)]
		pending := f.Marks[lightPending]
		clue := d.Watch[side]
		if leg == 1 {
			clue = d.Glare[side]
		}
		if card := f.pierCard(f.place(site)); card == nil || card.Clue != clue || len(card.Replies) != 1 {
			c.fail("unguarded glass")
		}
		cmd := fmt.Sprintf("sight:%d:%d", pending, 1-side)
		f.sightReply(site, cmd)
		if f.Marks[lightPending] != pending {
			c.fail("bypassed sentry")
		}
		c.input(fieldCommand{Go: true, point: f.place(site).point})
		shown := false
		for k := 0; k < 750 && c.wipes == 0 && f.Marks[lightGuards]&(1<<side) != 0; k++ {
			if c.v.Combat {
				if !shown && liveBlast(e) {
					save(fmt.Sprintf("strike%d", leg))
					shown = true
				}
				c.fight()
			} else {
				c.tick("")
			}
		}
		if c.wipes != 0 {
			if mode == "passive" {
				return
			}
			c.fail("signal lost")
		}
		if c.kills != leg+1 || f.Marks[lightGuards]&(1<<side) != 0 {
			c.fail("guard survived")
		}
		if c.downs != 0 && mode == "passive" {
			return
		}
		if c.downs != 0 {
			c.fail("lost crew member")
		}
		save(fmt.Sprintf("cleared%d", leg))
		trialCheckpoint(p, dir)
		if c.f.foe(id) != nil {
			c.fail("guard returned on reload")
		}
		pierChoice(c, site, ":"+cmd)
		trialCheckpoint(p, dir)
		if c.f.Marks[lightPending] != pending&^(1<<side) {
			c.fail("lost sight")
		}
		if leg == 0 {
			save("glare")
		}
	}
	f := c.f
	s := f.shoalStep(15, 3)
	pierChoice(c, s.Site, ":"+f.shoalAnswer(15, 3, s.Correct, s))
	c.visit(q.NPC)
	c.claim(q.ID)
	pierChoice(c, lightReturn, ":cross")
	trialCheckpoint(p, dir)
	if !c.f.done(q.ID) || c.v.Level != 20 || !c.f.near(c.f.place(lightFerry)) || c.f.foe(lightCaptain) != nil || c.f.Marks[lightGuards] != 0 || c.kills != 2 {
		c.fail("wrong return")
	}
	save("home")
}

func TestLegacySignal(t *testing.T) {
	root := os.Getenv("KITHLANDS_OLD_SIGHTS")
	if root == "" {
		t.Skip("requires pre-watch pins from KITHLANDS_SIGHT_PROOF")
	}
	dir := trialBandDir(t)
	for first, n := range []string{"1", "3"} {
		t.Run(n, func(t *testing.T) {
			p, _ := earnedDrillFrom(t, dir, filepath.Join(root, n+"-pins.json"), "old")
			if p.f.Marks[lightPending] != 3 || p.f.Marks[lightGuards] != 0 || p.f.foe(westMastiff) != nil || p.f.foe(eastSlinger) != nil {
				p.fail("old pins activated guards")
			}
			pilotSight(p, dir, first)
			if p.kills != 0 || p.combat != 0 || p.f.Marks[lightPending] != 0 {
				p.fail("legacy guard")
			}
		})
	}
}
