package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestShelfKite(t *testing.T) {
	dir := trialBandDir(t)
	for side, mk := range []func(*testing.T) *fieldSession{fresh, marchingTrio, marchingTrio} {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			f := mk(t)
			f.openSchool()

			f.Seed = int64(2048 + side)
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "kite.json")}
			trialCheckpoint(p, dir)
			f = c.f
			f.awardXP(f.rules.Levels[19] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warpInFormation(f.place("shelf_keeper").point)
			f.questItem("done:"+diveFinal, 1)
			for _, j := range f.secondToll.shelf.Jobs[:3] {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			f.questItem(shelfNight, 1+side%2)
			f.questItem(shelfRope, 1)
			c.turn("")
			pilotShelfKite(p, dir, side)
		})
	}
}

func pilotShelfKite(p *pilgrimage, dir string, side int) {
	c := p.campaign
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	var out string
	if root := os.Getenv("KITHLANDS_SHELF_DIR"); root != "" {
		var err error
		out, err = os.MkdirTemp(root, fmt.Sprintf("kite-%d-", side))
		if err != nil {
			c.t.Fatal(err)
		}
		c.t.Logf("Kite export %s", out)
	}
	save := func(label string) {
		if out != "" {
			if err := c.f.save(filepath.Join(out, label+".json")); err != nil {
				c.t.Fatal(err)
			}
		}
	}

	if c.f.foe(kiteBoss) != nil {
		c.fail("uninvited Kite")
	}
	for i := kiteFirst; i <= kiteHunt; i++ {
		j := c.f.secondToll.shelf.Jobs[i]
		q := j.Quest
		c.visit("shelf_inn")
		c.acceptQuest(q.ID)
		for n := range j.Steps {
			s := c.f.shelfStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			press := func(k int) { pierChoice(c, s.Site, ":"+c.f.shelfToken(i, n)+fmt.Sprint(k)) }
			switch {
			case i == kiteMimic && n == 0:
				save("blind")
				press(side % 2)
				trialCheckpoint(p, dir)
			case i == kiteHunt && n == 0:
				c.visit(s.Site)
				save("whistle")
				if side == 0 {
					if c.kills != kills || c.f.foe(kiteBoss) != nil || c.f.Marks[kiteActive] != 0 {
						c.fail("hostile safe path")
					}
					return
				}
				press(side - 1)
				trialCheckpoint(p, dir)
				save("call")
			case i == kiteHunt && n == 1:
				pilotKiteFight(c, side)
			default:
				press(s.Correct)
			}
			if c.f.progress(q) != n+1 || c.wipes > 0 {
				c.fail("lost " + s.Site)
			}
		}
		mintGuide(p, q.ID, q.NPC, true)
		c.visit(q.NPC)
		if i == kiteHunt {
			save("mantle")
			c.tick("talk:" + q.ID)
			card := c.v.Council
			if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
				c.fail("no mantle choices")
			}
			c.turn("reply:complete:" + q.ID + ":" + card.Errand.Choices[side-1].ID)
			uid := c.f.PaidQuests[q.ID].GearID
			if uid == "" {
				c.fail("missing wind mantle")
			}
			c.turn("equip:" + uid)
		} else {
			c.claim(q.ID)
		}
		trialCheckpoint(p, dir)
		c.t.Logf("Kite %s %.1fs XP %d kills %d low%d", q.ID, c.f.Elapsed-start, c.f.Progress.XP, c.kills-kills, c.low)
	}
	if c.f.foe(kiteBoss) != nil || c.f.Marks[kiteActive] != 0 || c.kills-kills != 1+side%2 {
		c.fail("Kite returned")
	}
	c.t.Logf("Kite route %d %.1fs XP %d to %d kills %d downs %d min %d%%", side, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.downs, c.low)
}

func pilotKiteFight(c *campaign, side int) {
	d := c.f.secondToll.shelf.Kite
	e := c.f.foe(kiteBoss)
	if e == nil || c.f.Marks[kiteActive] != side {
		c.fail("lost Kite on resume")
	}
	spec := c.f.combatSpec(e.fieldEnemy)
	phases := spec.Phases
	peak := 0
	for _, attack := range phases {
		power := spec.Power + e.Level + attack.Power + attack.Impact
		for slot, m := range c.v.Party {
			hit := c.f.incomingDamage(e, slot, power, true, false)
			guarded := c.f.incomingDamage(e, slot, power, true, true)
			if attack.Windup < 2 || guarded >= hit || hit >= m.MaxHP {
				c.fail(fmt.Sprintf("unsafe kite attack %s HP %d hit %d guarded %d", attack.Name, m.MaxHP, hit, guarded))
			}
			peak = max(peak, 100*hit/m.MaxHP)
		}
	}
	c.t.Logf("Maximum unguarded blow %d%% of full health", peak)
	if len(phases) != 3 || (phases[1].Radius == d.Narrow) != (side == 2) || (phases[2].Windup == d.short[2].Windup) != (side == 2) {
		c.fail("wrong streamers")
	}
	c.input(fieldCommand{Formation: "spread"})
	start, stock, wipes := c.f.Elapsed, c.f.count(d.Gift), c.wipes
	c.turn("engage:" + kiteBoss)
	warnings := map[string]bool{}
	for k := 0; k < 850 && c.f.Marks[kiteActive] != 0 && c.wipes == wipes; k++ {
		if k > 30 && !c.v.Combat && len(c.f.path) == 0 {
			c.fail("Kite broke off")
		}
		if e.Remaining > 0 {
			warnings[e.Cast] = true
		}
		c.haulTurn()
	}
	c.t.Logf("Kite fight %.1fs HP %v min %d%% downs %d boss %d warnings %v", c.f.Elapsed-start, c.f.Progress.HP, c.low, c.downs, e.HP, warnings)
	for _, phase := range phases {
		if !warnings[phase.Name] {
			c.fail("untested warning " + phase.Name)
		}
	}
	if c.f.Marks[kiteActive] != 0 || e.LootID == "" || stock != c.f.count(d.Gift) {
		c.fail("survived Kite or automatic loot")
	}
	c.turn("approach-loot:" + e.LootID)
	for k := 0; k < 80 && c.f.lootWalk != nil; k++ {
		c.turn("")
	}
	c.turn("loot:" + e.LootID + ":all")
	if c.f.count(d.Gift) < stock+2 {
		c.fail("missing sunfibre")
	}
}
