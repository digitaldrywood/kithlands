package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func pilotSlate(p *pilgrimage, dir string, q questDef, retry bool) {
	c := p.campaign
	save := func(stage string) {
		if root := os.Getenv("KITHLANDS_SLATE_PROOF"); root != "" && p.continuous {
			name := filepath.Join(root, fmt.Sprintf("%d-%s.json", c.f.Progress.Size, stage))
			if _, err := os.Lstat(name); !os.IsNotExist(err) {
				c.t.Fatal(name)
			}
			if err := c.f.save(name); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	if c.f.Marks[cartSignal] != 0 {
		save("decision")
		if p.continuous && os.Getenv("KITHLANDS_FERRA") == "1" {
			pilotCatch(p, dir)
		} else {
			pilotSignal(c)
		}
	}
	mintGuide(p, q.ID, cartStart, true)
	c.visit(cartStart)
	save("launch")
	prior := c.f.Leader
	boots := p.continuous && os.Getenv("KITHLANDS_CLEATS") != "" && c.f.done("coal_tread")
	if boots {
		p.saveMintGuide("brakes")
		hero := c.f.cleatWearer()
		if hero == "" {
			c.fail("no boots")
		}
		for i, id := range c.f.Lineup[:c.f.Progress.Size] {
			if id == hero && i != prior {
				c.input(fieldCommand{Leader: &i})
				c.visit(cartStart)
			}
		}
		if c.f.Lineup[c.f.Leader] != hero {
			c.fail("missing booted leader")
		}
	}
	start := c.f.Elapsed
	d := c.f.secondToll.coal.Choir.Trolley
	k := c.f.shoalIndex(choirRoof)
	sign := float64(2*k - 1)
	before := c.f.count(d.Shoe)
	choice := 0
	if retry && k == 1 && !c.f.wideShoe() && before > 0 {
		choice = 1
	}
	pierChoice(c, cartStart, fmt.Sprintf(":1:%d", choice))
	if c.v.ChoirCart == nil || c.v.ChoirCart.Phase != cartRolling || c.f.count(d.Shoe) != before-choice || c.f.progress(q) != 1 {
		c.fail("unready trolley")
	}
	cart := c.v.ChoirCart
	beacon := func(x float64) {
		for _, r := range c.v.Quests {
			if r.ID == q.ID && r.Beacon != nil && r.Beacon.X == x && r.Beacon.Z == cart.Z {
				return
			}
		}
		c.fail(fmt.Sprintf("missing trolley beacon at %.1f", x))
	}
	beacon(cart.Stop)
	save("rolling")
	click := func(x float64) {
		at := point{X: x, Z: cart.Z}
		c.input(fieldCommand{Go: true, point: at})
		for i := 0; i < 110 && len(c.f.path) > 0; i++ {
			c.tick("")
		}
		if at.dist(c.f.anchor()) > .8 {
			c.fail("blocked track")
		}
	}
	if retry {
		click(cart.Dock)
		if c.f.Marks[cartPhase] != cartMissed {
			c.fail("overrun")
		}
		trialCheckpoint(p, dir)
		beacon(cart.Reset)
		click(cart.Reset - sign)
		if c.f.Marks[cartPhase] != cartRolling {
			c.fail("reel back")
		}
	}
	if boots {
		click(cart.Dock)
		if c.f.Marks[treadSpent] != 1 || c.f.Marks[cartPhase] != cartCoasting {
			c.fail("missed cleat catch")
		}
		c.input(fieldCommand{Leader: &prior})
	} else if k == 1 {
		for n := 0; n < 100 && sign*c.f.anchor().X < d.Stripe; n++ {
			c.input(fieldCommand{DX: sign})
		}
	} else {
		click(cart.Stop)
	}
	c.tick("")
	if c.v.ChoirCart == nil || c.v.ChoirCart.Phase != cartCoasting {
		c.fail("missing coast")
	}
	save("coast")
	trialCheckpoint(p, dir)
	for i := 0; i < 35 && c.f.Marks[cartPhase] == cartCoasting; i++ {
		c.tick("")
	}
	if c.v.ChoirCart == nil || c.v.ChoirCart.Phase != cartDocked || math.Abs(c.v.ChoirCart.X-cart.Dock) > .001 || c.f.progress(q) != 1 || c.f.count(d.Shoe) != before-choice {
		c.fail("lost test load")
	}
	save("docked")
	c.t.Logf("Slate side=%d brake=%.1f in %.1fs", k+1, cart.Band, c.f.Elapsed-start)
}

func TestSlateEdges(t *testing.T) {
	dir := trialBandDir(t)
	for i := range 2 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			p := choirPilot(t, dir, false)
			f := p.f
			f.awardXP(f.rules.Levels[18] - f.Progress.XP)
			f.rest(&f.Progress)
			d := f.secondToll.coal.Choir
			j := d.Jobs[4]
			q := j.Quest
			f.questItem("done:"+q.After, 1)
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(coalTool, 1)
			f.give(d.Trolley.Shoe, 1)
			f.warpInFormation(f.place(j.Steps[0].Site).point)
			p.tick("")
			pierChoice(p.campaign, j.Steps[0].Site, fmt.Sprintf(":0:%d", i))
			pilotSlate(p, dir, q, true)
			if !p.f.wideShoe() || p.f.count(d.Trolley.Shoe) != 1-i {
				t.Fatal("shoe payment")
			}
			pierChoice(p.campaign, j.Steps[1].Site, ":1:0")
			if p.f.progress(q) != 2 || p.v.ChoirCart != nil {
				t.Fatal("missing shipment")
			}
		})
	}
}

func TestSlateResume(t *testing.T) {
	dir := trialBandDir(t)
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprint(legacy), func(t *testing.T) {
			p := choirPilot(t, dir, false)
			f := p.f
			f.awardXP(f.rules.Levels[18] - f.Progress.XP)
			f.rest(&f.Progress)
			d := f.secondToll.coal.Choir
			j := d.Jobs[4]
			q := j.Quest
			f.questItem("done:"+q.After, 1)
			f.questItem("accepted:"+q.ID, 1)
			f.warpInFormation(f.place(j.Steps[0].Site).point)
			if legacy {
				f.questItem(choirRoof, 1)
				f.questItem(q.Event, 1)
			} else {
				f.give(d.Trolley.Shoe, 1)
				p.tick("")
				pierChoice(p.campaign, j.Steps[0].Site, ":0:0")
				pilotSignal(p.campaign)
				pierChoice(p.campaign, cartStart, ":1:1")
				if f.count(d.Trolley.Shoe) != 0 || !f.wideShoe() {
					t.Fatal("brake not applied")
				}
				for range 25 {
					p.input(fieldCommand{DZ: -1})
				}
				if f.Marks[cartPhase] != cartReady || f.progress(q) != 1 {
					t.Fatal("lost trolley after leaving track")
				}
			}
			trialCheckpoint(p, dir)
			if legacy {
				mintGuide(p, q.ID, j.Steps[1].Site, true)
				if p.v.ChoirCart != nil {
					t.Fatal("legacy trial injected")
				}
			} else {
				mintGuide(p, q.ID, cartStart, true)
				if !p.f.wideShoe() || p.f.count(d.Trolley.Shoe) != 0 {
					t.Fatal("brake lost on reload")
				}
				pilotSlate(p, dir, q, false)
			}
			pierChoice(p.campaign, j.Steps[1].Site, ":1:0")
			if p.f.progress(q) != 2 || p.v.ChoirCart != nil || p.f.Marks[choirRoof] != 1 {
				t.Fatal("lost destination")
			}
			p.claim(q.ID)
			trialCheckpoint(p, dir)
			if !p.f.done(q.ID) || p.f.PaidQuests[q.ID].XP != q.XP || p.f.Marks[cartShoe] != 0 {
				t.Fatal("incomplete roof")
			}
		})
	}
}

func TestEarnedCleatBrake(t *testing.T) {
	source := os.Getenv("KITHLANDS_CLEAT_REPLAY")
	if source == "" {
		t.Skip("requires a crew wearing Myra’s boots at the trolley")
	}
	dir := trialBandDir(t)
	p := wireCrewPilot(t, dir, source, 1)
	wearer := p.f.cleatWearer()
	if wearer == "" || wearer == p.f.Lineup[p.f.Leader] {
		t.Fatal("expected a companion in Railwalk boots")
	}
	pierChoice(p.campaign, cartStart, ":1:0")
	cart := p.v.ChoirCart
	for range 110 {
		if p.f.Marks[cartPhase] == cartMissed {
			break
		}
		p.input(fieldCommand{DX: math.Copysign(1, cart.Dock)})
	}
	if p.f.Marks[cartPhase] != cartMissed || p.f.cleatWearer() != wearer {
		t.Fatal("borrowed a companion’s grip")
	}
	p.continuous = false
	trialCheckpoint(p, dir)
	if p.f.cleatWearer() != wearer {
		t.Fatal("boots lost on reload")
	}
	p = wireCrewPilot(t, dir, source, 1)
	t.Setenv("KITHLANDS_CLEATS", "early")
	t.Setenv("KITHLANDS_MINT_GUIDE_SAVES", "")
	pilotSlate(p, dir, p.f.secondToll.coal.Choir.Jobs[4].Quest, false)
	p.continuous = false
	trialCheckpoint(p, dir)
	if p.f.cleatWearer() != "" || p.f.Marks[treadSpent] != 1 || p.f.Marks[cartPhase] != cartDocked {
		t.Fatal("lost brake outcome or refilled catch")
	}
}
