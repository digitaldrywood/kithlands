package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestPilotShelfPost(t *testing.T) {
	path := os.Getenv("KITHLANDS_POST_REPLAY")
	if path == "" {
		t.Skip("set KITHLANDS_POST_REPLAY to the earned afterLightship save")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"accounts", "families"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, path, name)
			if !p.f.done(diveFinal) || p.f.done(shelfWatch) || p.v.Level != 20 {
				t.Fatal("expected the earned Lightship return")
			}
			p.route("salt_out")
			pilotShelf(p, dir, side)
			pierChoice(p.campaign, shelfSail, ":cross")
			trialCheckpoint(p, dir)
			pilotShelfBell(p, dir, side)
			save("bell")
			pilotShelfPost(p, dir, side, save)
		})
	}
}

func pilotShelfPost(p *pilgrimage, dir string, side int, save func(string)) {
	c := p.campaign
	start := c.f.Elapsed
	payment := pilotPostLetters(p, dir, side, save, nil)
	office := c.f.postOffice()
	c.visit(office.ID)
	trialCheckpoint(p, dir)
	if c.v.Post == nil || c.v.Post.Office == nil || *c.v.Post.Office != office.point || !c.f.mailboxOpen(false) {
		c.fail("office unavailable")
	}
	save("office")
	c.t.Logf("post %d %.1fs, %dg, %s", side, c.f.Elapsed-start, payment, office.ID)
}

func pilotPostLetters(p *pilgrimage, dir string, side int, save func(string), atRope func()) int {
	c := p.campaign
	q := c.f.secondToll.shelf.Jobs[postIndex].Quest
	if c.f.postState() != nil || c.f.Marks[shelfKey] != side+1 || c.f.postMailbox() {
		c.fail("early office")
	}
	c.acceptQuest(q.ID)
	save("offer")
	for n, l := range c.f.postRun().Legs {
		dest := c.f.postStep(n).Site
		label := fmt.Sprint(n + 1)
		mintGuide(p, q.ID, l.Wax, true)
		c.visit(l.Wax)
		if c.v.Post == nil || !c.v.Post.Active || c.v.Post.Round != n+1 {
			c.fail("missed " + l.Wax)
		}
		save("lure" + label)
		budget := c.f.Marks[postRange]
		trialCheckpoint(p, dir)
		c.turn("")
		if c.f.Marks[postRange] != budget {
			c.fail("lost cover while standing")
		}
		if l.Relay != "" {
			mintGuide(p, q.ID, l.Relay, true)
			c.visit(l.Relay)
			if c.v.Post.Relay != nil || !c.f.postReady(n) {
				c.fail("missed relay")
			}
			save("relay")
			trialCheckpoint(p, dir)
		}
		mintGuide(p, q.ID, dest, true)
		c.visit(dest)
		if !c.f.postReady(n) {
			c.fail("out of cover at " + dest)
		}
		if atRope != nil && dest == shelfPrefix+"rope" && (c.v.Council == nil || !strings.Contains(c.v.Council.Clue, c.f.secondToll.shelf.Errands.Wick)) {
			c.fail("missing Tallow lead")
		}
		save("letter" + label)
		pierChoice(c, dest, ":"+c.f.shelfToken(postIndex, n)+"0")
		if c.f.progress(q) != n+1 || c.f.Marks[postRange] != 0 {
			c.fail("lost letter " + dest)
		}
		if atRope != nil && dest == shelfPrefix+"rope" {
			atRope()
		}
	}
	if c.v.Post != nil {
		c.fail("post still active")
	}
	mintGuide(p, q.ID, q.NPC, true)
	gold := c.f.Gold
	c.visit(q.NPC)
	c.claim(q.ID)
	trialCheckpoint(p, dir)
	c.turn("reply:complete:" + q.ID)
	if c.f.Gold != gold+q.Gold || !c.f.done(shelfPost) {
		c.fail("bad post reward")
	}
	return c.f.Gold - gold
}

func TestShelfPostRecovery(t *testing.T) {
	dir := trialBandDir(t)
	for side := range 2 {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			c := &campaign{t: t, f: f, walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: t.TempDir() + "/post.json", trialDir: dir}
			trialCheckpoint(p, dir)
			f = c.f
			f.awardXP(f.rules.Levels[19] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warpInFormation(f.place("shelf_neris").point)
			f.questItem("done:"+diveFinal, 1)
			for _, j := range f.secondToll.shelf.Jobs[:8] {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			f.questItem(shelfKey, side+1)
			f.unlock("brin")
			f.rewardGear("weirguard_head", 1, 1)
			cmd := "outfit:brin:mail:" + f.Equipment[0].ID
			c.turn("")
			c.acceptQuest(shelfPost)
			q := f.secondToll.shelf.Jobs[postIndex].Quest
			for n, l := range f.postRun().Legs {
				target := c.f.postStep(n).Site
				token := ":" + c.f.shelfToken(postIndex, n) + "0"
				c.visit(l.Wax)
				if !c.v.Post.Active {
					t.Fatal("lure did not arm")
				}
				if n == 1 {
					c.visit(c.f.postOffice().ID)
					c.visit(target)
					c.turn("reply:toll:" + target + token)
					trialCheckpoint(p, dir)
					if c.v.Post.Active || c.f.progress(q) != 1 {
						c.fail("miss changed recovered mail")
					}
					c.visit(l.Wax)
				}
				if l.Relay != "" {
					if c.v.Post.Relay == nil || c.f.postReady(n) {
						c.fail("missed relay requirement")
					}
					c.visit(l.Relay)
				}
				pierChoice(c, target, token)
				if c.f.progress(q) != n+1 {
					c.fail("letter not collected")
				}
			}
			c.turn(cmd)
			if c.f.Equipment[0].PackID == "brin" {
				c.fail("mail before turn-in")
			}
			c.visit(q.NPC)
			c.claim(q.ID)
			c.visit(c.f.postStep(0).Site)
			if c.f.mailboxOpen(false) {
				c.fail("wrong mailbox")
			}
			c.visit(c.f.postOffice().ID)
			if !c.f.mailboxOpen(false) || !c.f.canReceive("brin", c.f.Equipment[0]) {
				t.Fatal("invalid mail service", c.f.postOffice(), c.f.proficiency(c.f.hero("brin"), c.f.Equipment[0]))
			}
			c.turn(cmd)
			trialCheckpoint(p, dir)
			if c.f.Equipment[0].PackID != "brin" {
				c.fail("mail was not delivered")
			}
		})
	}
}
