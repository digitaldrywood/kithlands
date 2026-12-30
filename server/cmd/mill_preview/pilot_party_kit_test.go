package main

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type partyKitPilot struct {
	suggest bool
	proofs  string
	choices int
	members map[string]*kitPressure
}

type kitPressure struct {
	low, hits, taken, dealt, mended, downs int
}

func (p *partyKitPilot) observe(c *campaign, v fieldFrame) {
	if !v.Combat && !c.v.Combat || p.choices == 0 {
		return
	}
	for i, h := range v.Party {
		s := p.members[h.HeroID]
		if s == nil {
			s = &kitPressure{low: 100}
			p.members[h.HeroID] = s
		}
		s.low = min(s.low, 100*h.HP/h.MaxHP)
		if h.HP == 0 && i < len(c.v.Party) && c.v.Party[i].HP > 0 {
			s.downs++
		}
		for _, e := range v.Events {
			if e.Kind == "hit" && e.Target == strconv.Itoa(i) {
				s.hits++
				s.taken += e.Amount
			}
			if e.Actor != strconv.Itoa(i) {
				continue
			}
			if e.Kind == "mend" && !e.Passive {
				s.mended -= e.Amount
			}
			if e.Amount > 0 && e.Kind != "hit" {
				s.dealt += e.Amount
			}
		}
	}
}

func (p *partyKitPilot) save(c *campaign, name string) {
	if p.proofs == "" {
		return
	}
	if err := c.f.writeSave(filepath.Join(p.proofs, name+".json"), os.Link); err != nil {
		c.t.Fatal(err)
	}
}

func (c *campaign) choosePartyKit() bool {
	p := c.partyKit
	if p == nil {
		return false
	}
	card := c.v.Council
	id := card.Selected
	leader := c.f.Leader
	p.save(c, id+"-ready")
	if p.suggest {
		for _, a := range card.Batch {
			if strings.HasPrefix(a.ID, "fit:") && a.Task != "" && !a.Active {
				c.tick("reply:" + a.ID)
				card = c.v.Council
				break
			}
		}
	}
	if card == nil || card.Selected != id || len(card.Errand.Choices) != 2 {
		c.fail("lost selection " + id)
	}
	option := card.Errand.Choices[0]
	reply := slices.IndexFunc(card.Replies, func(a answer) bool { return a.ID == "complete:"+id+":"+option.ID })
	if reply < 0 {
		c.fail("missing fitting " + id)
	}
	c.t.Logf("FIT %s %s %s", id, option.Summary, option.Comparison)
	c.tick("reply:" + card.Replies[reply].ID)
	receipt := c.v.Council
	if receipt == nil || receipt.Selected != id || !receipt.Solved {
		c.fail("missing receipt " + id)
	}
	i := slices.IndexFunc(receipt.Batch, func(a answer) bool { return strings.HasPrefix(a.ID, "wear_reward:") })
	if i < 0 {
		c.fail("missing equip " + id)
	}
	c.tick("reply:" + receipt.Batch[i].ID)
	if c.v.Council == nil || !strings.HasPrefix(c.v.Council.Errand.GearBag, "Worn by ") || c.f.Leader != leader {
		c.fail("missing fitted piece " + id)
	}
	p.choices++
	return true
}

func TestFreshPartyKit(t *testing.T) {
	if os.Getenv("KITHLANDS_PARTY_KIT") != "1" {
		t.Skip("set KITHLANDS_PARTY_KIT=1 to compare founder and suggested fits")
	}
	for _, k := range []string{"REED", "FREIGHT", "SALT", "DIVE", "NIGHT", "MINT"} {
		t.Setenv("KITHLANDS_"+k, "1")
	}
	for _, k := range []string{"COAL", "HOUSE", "CROWN_BAIT", "HANDLINE", "PRESS"} {
		t.Setenv("KITHLANDS_"+k, "")
	}
	dir := trialBandDir(t)
	if os.Getenv("KITHLANDS_FOUNDER_SEED") == "" {
		t.Setenv("KITHLANDS_FOUNDER_SEED", "1195367992725496")
	}
	for _, mode := range []string{"leader", "suggested"} {
		t.Run(mode, func(t *testing.T) {
			c := freshFounderPilot(t, dir, "alden", "cleave")
			c.collectNearby, c.provisioned, c.fullStories = false, false, true
			log := &partyKitPilot{suggest: mode == "suggested", members: map[string]*kitPressure{}}
			if root := os.Getenv("KITHLANDS_PARTY_KIT_SAVES"); root != "" {
				log.proofs = filepath.Join(root, mode)
				if err := os.Mkdir(log.proofs, 0700); err != nil {
					t.Fatal(err)
				}
			}
			c.partyKit = log
			pilotFirstWatch(c)
			p := pilotWinterRules(c, "trio", false, dir)
			if p.f != c.f || !p.continuous || !p.f.done("salt_wages") || p.v.Level != 15 || log.choices < 5 {
				c.fail("lost route or equipment")
			}
			log.save(c, "mint")
			t.Logf("KIT %s L%d xp=%d simulated=%.1fs combat=%.1fs kills=%d wipes=%d choices=%d", mode, p.v.Level, p.f.Progress.XP, p.f.Elapsed, float64(c.combat)*fieldPulse.Seconds(), c.kills, c.wipes, log.choices)
			for _, h := range p.v.Party {
				n := len(p.f.rewardLoadout(p.f.hero(h.HeroID)).worn)
				t.Logf("KIT %s %s worn=%d after first choice %+v", mode, h.HeroID, n, log.members[h.HeroID])
				if log.suggest && n < 2 {
					t.Errorf("no upgrades for %s", h.HeroID)
				}
			}
		})
	}
}
