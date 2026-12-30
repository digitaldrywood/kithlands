package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLightshipRest(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.unlock("rook")
	f.unlock("mira")
	f.rest(&f.Progress)
	aster := f.place("shoal_carpenter")
	if f.lightshipRest(aster) != nil {
		t.Fatal("healthy crew redirected")
	}
	f.Progress.HP[tank] = 1
	lead := f.lightshipRest(aster)
	if lead == nil || lead.Site.ID != "shoal_bunk" || lead.Notice != fmt.Sprintf(f.secondToll.shoals.Lightship.Recovery.Hurt, f.hero("alden").Name) {
		t.Fatal("missing wounded warning", lead)
	}
	f.Progress.HP[healer] = 0
	lead = f.lightshipRest(aster)
	if lead == nil || lead.Notice != fmt.Sprintf(f.secondToll.shoals.Lightship.Recovery.Down, f.hero("mira").Name) || f.lightshipRest(f.place("camp")) != nil {
		t.Fatal("downed crew must come first, at Aster only", lead)
	}
}

func TestEarnedLightshipRest(t *testing.T) {
	path := os.Getenv("KITHLANDS_LIGHTSHIP_DOWN")
	if path == "" {
		t.Skip("earned crew at Aster with fallen companion")
	}
	p := trialMintRoad(t, path, trialBandDir(t), 3)
	f := p.f
	start, pin, hp := f.anchor(), f.Pinned, f.Progress.HP
	card := f.questPage(questMeeting{host: "shoal_carpenter"})
	if card == nil || card.Errand == nil || card.Errand.Regroup == nil || card.Errand.Regroup.Site.ID != "shoal_bunk" {
		t.Fatal("Aster gave no directions")
	}
	if f.anchor() != start || pin != f.Pinned || f.Progress.HP != hp || len(f.path) != 0 || f.pending != "" {
		t.Fatal("directions took control of the party")
	}
	p.visit(card.Errand.Regroup.Site.ID)
	for i := range f.Progress.Size {
		if f.Progress.HP[i] != f.member(f.Progress, i).MaxHP || f.Mana[i] != 100 {
			t.Fatal("crew did not recover", f.Progress.HP, f.Mana)
		}
	}
	p.visit("shoal_carpenter")
	if f.Pinned != pin || f.lightshipRest(f.place("shoal_carpenter")) != nil {
		t.Fatal("stale advice or lost pin")
	}
	t.Logf("Regrouped %v to %v at %s", hp, f.Progress.HP, card.Errand.Regroup.Site.Name)
}

func TestLightship(t *testing.T) {
	dir := trialBandDir(t)
	for i, mk := range []func(*testing.T) *fieldSession{fresh, marchingTrio} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			f := mk(t)
			f.openSchool()
			f.awardXP(10287 - f.Progress.XP)
			f.rest(&f.Progress)
			if i == 1 {
				pulse(f, fieldCommand{Action: "trade:learn:Weaving"})
				f.give("flax", 1)
			}
			f.warpInFormation(f.place("salt_out").point)
			f.questItem(shoalFirst, i+1)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "haul.json")}
			trialCheckpoint(p, dir)
			pierChoice(c, lightFerry, ":leave")
			if c.f.inShoals(c.f.anchor()) {
				t.Fatal("early crossing")
			}
			c.f.questItem("done:shoal_post", 1)
			c.turn("")
			if i == 1 && !c.f.lightSpliceReady() {
				c.fail("no flax")
			}
			pilotLightship(p, dir, i)
		})
	}
}
func pilotLightship(p *pilgrimage, dir string, side int) {
	pilotLightshipEnd(p, dir, side, nil)
}
func pilotLightshipEnd(p *pilgrimage, dir string, side int, challenge func()) {
	pilotLightshipTrip(p, dir, side, challenge, nil)
}

func pilotLightshipTrip(p *pilgrimage, dir string, side int, challenge func(), loseBloom func(string)) {
	c := p.campaign
	d := c.f.secondToll.shoals
	start, xp, kills, wipes := c.f.Elapsed, c.f.Progress.XP, c.kills, c.wipes
	if !c.f.inShoals(c.f.anchor()) {
		mintGuide(p, "shoal_hold", lightFerry, false)
		pierChoice(c, lightFerry, ":cross")
		trialCheckpoint(p, dir)
	}
	if grave, ok := c.f.graveyard(c.f.anchor()); !ok || grave != c.f.place("shoal_bunk").point {
		c.fail("missing grave")
	}
	for i := 11; i < 17; i++ {
		if i == 16 && challenge != nil {
			challenge()
			continue
		}
		if i == 16 && side == 0 {
			continue
		}
		j := d.Jobs[i]
		q := j.Quest
		if c.f.done(q.ID) {
			continue
		}
		if c.v.Level < q.Level {
			c.fail(fmt.Sprintf("gap %s at %d", q.ID, c.f.Progress.XP))
		}
		relay := i == 15 && c.f.Marks["reported:shoal_optic"] != 0 && c.f.Marks["accepted:"+q.ID] != 0 && c.f.progress(q) == 0
		if !relay {
			p.islandBunk("shoal_bunk")
		}
		if plan := os.Getenv("KITHLANDS_SEAM_CUT"); plan != "" && i < 15 {
			pilotSeamStop(p, dir, i, plan)
		}
		if c.f.Marks["accepted:"+q.ID] == 0 {
			c.acceptQuest(q.ID)
		} else if relay {
			mintGuide(p, q.ID, j.Steps[0].Site, true)
		} else {
			line, job := c.f.activeBelay()
			if i != 14 || c.f.progress(q) != 0 || c.f.Marks[lightLens] != 0 || line == nil || job.ID != q.ID || c.f.Marks[belayPhase] != 1 {
				c.fail("expected the second belay post before the lens inspection")
			}
			mintGuide(p, q.ID, line.Stages[1].Site, true)
		}
		for n := range j.Steps {
			if c.f.progress(q) > n {
				continue
			}
			if i == 15 && n == 3 && c.f.Marks[lightPending] != 0 {
				pilotSight(p, dir, side)
			}
			if l, _ := c.f.activeBelay(); l != nil {
				pilotBelay(p, dir, q, l)
				if c.f.progress(q) != n+1 || c.wipes != wipes {
					c.fail("belay failed")
				}
				continue
			}
			s := c.f.shoalStep(i, n)
			if l := c.f.rigGuard(i, n); l != nil {
				c.beforeRoadFight()
				if loseBloom != nil && l.Guard == "shoal_bloom" {
					loseBloom(s.Site)
					wipes++
				}
				pilotRigGuard(p, i, n, s.Site, l)
			}
			mintGuide(p, q.ID, s.Site, true)
			press := func(k int) { pierChoice(c, s.Site, fmt.Sprintf(":%d:%d:%d", n, k, c.f.shoalToken())) }
			switch {
			case i == 11 && n == 0 && c.f.Marks[tidePilotKey] == pilotLanded:
				c.visit(s.Site)
				saveTiv(c, "crew")
				alternate := 1 - c.f.shoalIndex(shoalFirst)
				replyPier(c, s.Site, ":"+c.f.shoalAnswer(i, n, alternate, s))
				if c.f.Marks[unloadAid] != alternate+1 {
					c.fail("lost Tiv's second boat")
				}
				saveTiv(c, "chosen")
			case i == 11 && n == 2 && (os.Getenv("KITHLANDS_CRANE_SAVES") != "" || os.Getenv("KITHLANDS_CRANE") != "") && c.roles != nil && c.roles.matched != nil:
				c.visit(s.Site)
				saveCrane(c, filepath.Base(c.t.Name())+"-offer")
				k := s.Correct
				switch os.Getenv("KITHLANDS_CRANE") {
				case "":
				case "lift":
					k = 2
				case "feed":
					k = 3
				default:
					c.fail("expected crane lift or feed")
				}
				replyPier(c, s.Site, ":"+c.f.shoalAnswer(i, n, k, s))
				if c.f.Marks[craneOutcome] != min(k+1, 3) {
					c.fail("did not start the requested rescue")
				}
			case i == 12 && n < 2 && os.Getenv("KITHLANDS_ROLY") != "":
				pilotRolyRig(p, dir, q, n, s)
			case i == 12 && n == 0 && c.f.lightSpliceReady():
				before, skill := c.f.count(d.Lightship.Fiber), c.f.tradeXP(d.Lightship.Trade)
				pierChoice(c, s.Site, ":splice")
				if !p.continuous {
					c.turn("reply:toll:" + s.Site + ":splice")
				}
				if c.f.count(d.Lightship.Fiber) != before-1 || c.f.tradeXP(d.Lightship.Trade) != skill+d.Lightship.Practice || c.f.progress(q) != 2 {
					c.fail("bad splice")
				}
				continue
			case i == 12 && n == 2:
				saveRig(p, "winch")
				pilotDockRig(c, s.Site)
				if !p.continuous {
					press(0)
					press(0)
					if c.f.shoalToken() != 0 {
						c.fail("rope held")
					}
				}
				for k := 0; k < d.Lightship.Tension; k++ {
					press(1 - side)
					if k == 0 {
						trialCheckpoint(p, dir)
					}
					press(side)
				}
				if c.f.Marks[belayFirst] != 2-side {
					c.fail("wrong spare line")
				}
			case i == 13 && n == 2 && os.Getenv("KITHLANDS_WEDGE") == "1":
				c.visit(s.Site)
				saveRig(p, "wedge")
				replyPier(c, s.Site, ":"+c.f.shoalAnswer(i, n, side+1, s))
				if c.f.Marks[lightWedge] != side+1 {
					c.fail("wrong drum fitted")
				}
			case i == 14 && n == 2:
				c.visit(s.Site)
				card := c.v.Council
				if card == nil || card.Clue != s.Line || len(card.Replies) < 2 || card.Replies[0].Label != s.Choices[0] || card.Replies[1].Label != s.Choices[1] || c.f.Marks[lightLens] != 0 {
					c.fail("missing lens tradeoff before choice")
				}
				c.turn("reply:" + card.Replies[side].ID)
			case i == 15 && n == 2 && c.f.dockRigAssist():
				pilotFlash(p, s.Site, "crew")
			case i == 15 && n == 2 && c.roles != nil && c.roles.matched != nil && c.f.Progress.Size == 3 && os.Getenv("KITHLANDS_MATCHED_FLASH") != "":
				pilotFlash(p, s.Site, os.Getenv("KITHLANDS_MATCHED_FLASH"))
			case i == 16 && n == 1:
				c.beforeRoadFight()
				pilotCaptain(p, s.Site)
			default:
				press(s.Correct)
			}
			if c.f.progress(q) != n+1 || c.wipes != wipes {
				c.fail("bad drydock step " + s.Site)
			}
			if c.v.Party[0].HP*2 < c.v.Party[0].MaxHP && i != 16 {
				p.islandBunk("shoal_bunk")
			}
		}
		if i == 14 && os.Getenv("KITHLANDS_LANTERN") == "1" {
			site := j.Steps[2].Site
			if c.v.Council == nil || c.v.Council.Question != d.Lightship.Reply.Offer {
				c.fail("missing lantern offer")
			}
			saveRig(p, "lantern")
			replyPier(c, site, ":report")
			if !c.f.done(q.ID) || c.f.Marks["accepted:shoal_light"] != 0 {
				c.fail("early shutter watch")
			}
			saveRig(p, "reply")
			replyPier(c, site, ":lantern")
			if c.f.Marks["accepted:shoal_light"] == 0 {
				c.fail("lost signal")
			}
			trialCheckpoint(p, dir)
			continue
		}
		mintGuide(p, q.ID, q.NPC, true)
		c.visit(q.NPC)
		if i == 15 && os.Getenv("KITHLANDS_ROLY") != "" {
			saveRoly(c, "aster")
		}
		if i == 16 {
			p.turnInFitting(q, 0)
			c.equipFitting(q)
		} else if q.ID == "shoal_tiller" {
			p.turnInFitting(q, 0)
			c.fitBandWeapon(q)
			if p.roadStories {
				plan := []string{"wet", "dry"}[side]
				if !pilotNamesBelow(p, "fresh-"+plan, plan) {
					c.fail("passenger rescue failed")
				}
			}
		} else {
			c.claim(q.ID)
		}
		trialCheckpoint(p, dir)
		c.t.Logf("Drydock %s XP %d L%d at %.1fs", q.ID, c.f.Progress.XP, c.v.Level, c.f.Elapsed)
	}
	if c.fullStories {
		pilotQuarantine(p, side == 0)
		c.equipFitting(c.f.secondToll.shoals.Flag.Quest)
	}
	pierChoice(c, lightReturn, ":cross")
	trialCheckpoint(p, dir)
	if c.v.Level < 20 || !c.f.near(c.f.place(lightFerry)) || c.f.Marks[lightLens] != side+1 || c.f.foe(lightCaptain) != nil {
		c.fail("stranded")
	}
	c.t.Logf("Drydock route %.1fs XP %d to %d, kills %d, min HP %d%% downs %d", c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.low, c.downs)
}
func pilotFlash(p *pilgrimage, site, option string) {
	c := p.campaign
	c.visit(site)
	save := func(stage string) {
		if dest := os.Getenv("KITHLANDS_FLASH_SAVES"); dest != "" {
			file := filepath.Join(dest, filepath.Base(c.t.Name())+"-"+stage+".json")
			if _, err := os.Lstat(file); !os.IsNotExist(err) {
				c.t.Fatal(file)
			}
			if err := c.f.save(file); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	save("pins")
	start, kills, wipes := c.f.Elapsed, c.kills, c.wipes
	item := c.f.secondToll.shoals.Lightship.Sights.Flash.Item
	rations := c.f.count(item)
	if option == "bait" {
		rations--
	} else if option != "call" && (option != "crew" || !c.f.dockRigAssist()) {
		c.fail("unknown flash choice " + option)
	}
	replyPier(c, site, ":flash:"+option)
	if c.f.Marks[lightPending] != 3 || !c.v.Combat || c.f.count(item) != rations {
		c.fail("alarm did not fire")
	}
	save("attack")
	for n := 0; n < 600 && c.v.Combat && c.wipes == wipes; n++ {
		c.fight()
	}
	if c.v.Combat || c.kills != kills+2 || c.wipes != wipes || c.f.foe(westMastiff) != nil || c.f.foe(eastSlinger) != nil {
		c.fail("twin lantern guards still present")
	}
	pierChoice(c, site, ":flash:3:1")
	if c.f.Marks[lightPending] != 2 {
		c.fail("first glass not set")
	}
	pierChoice(c, site, ":flash:2:0")
	if c.f.Marks[lightPending] != 0 || c.f.Marks[flashStage] != 0 || c.f.Marks[lightGuards] != 0 {
		c.fail("second glass not set")
	}
	c.t.Logf("Flash %s %.1fs HP %v mana %.1f rations %d", option, c.f.Elapsed-start, c.f.Progress.HP, c.f.Mana[healer], rations)
	save("clear")
}

func pilotCaptain(p *pilgrimage, site string) {
	c := p.campaign
	d := c.f.secondToll.shoals.Lightship
	e := c.f.foe(lightCaptain)
	if e == nil {
		c.fail("no captain")
	}
	if c.roles == nil {
		leader := c.f.Lineup[c.f.Leader]
		c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: leader, Switch: "auto"}})
	}
	c.input(fieldCommand{Formation: "spread"})
	start, stock, wipes := c.f.Elapsed, c.f.count(d.Prize), c.wipes
	pickup := c.collectNearby
	c.collectNearby = false
	c.input(fieldCommand{Go: true, point: c.f.place(site).point})
	for k := 0; k < 60 && e.dist(c.f.anchor()) > 12 && !c.v.Combat; k++ {
		c.turn("")
	}
	c.turn("engage:" + lightCaptain)
	for k := 0; k < 750 && c.f.Marks[lightActive] != 0 && c.wipes == wipes; k++ {
		if k > 20 && !c.v.Combat && len(c.f.path) == 0 {
			c.fail("lost Haul")
		}
		c.haulTurn()
	}
	c.t.Logf("Captain fight %.1fs HP %v min %d%% downs %d", c.f.Elapsed-start, c.f.Progress.HP, c.low, c.downs)
	if c.f.Marks[lightActive] != 0 || e.LootID == "" || stock != c.f.count(d.Prize) {
		c.fail("Haul survived or automatic loot")
	}
	c.turn("approach-loot:" + e.LootID)
	for k := 0; k < 80 && c.f.lootWalk != nil; k++ {
		c.turn("")
	}
	c.turn("loot:" + e.LootID + ":all")
	if c.f.count(d.Prize) < stock+2 {
		c.fail("missing amber")
	}
	c.collectNearby = pickup
}

func (c *campaign) haulTurn() {
	if c.companionCombat() {
		c.fight()
		return
	}
	for _, skill := range c.v.Skills {
		if skill.Counter && (skill.ID == "interrupt" || c.v.Party[c.f.Leader].DodgeExit == nil) {
			c.turn(skill.ID)
			return
		}
	}
	c.fight()
}

func TestEarnedLanternReport(t *testing.T) {
	root := os.Getenv("KITHLANDS_RIG_REPLAY")
	if root == "" {
		t.Skip("requires the earned crew midway through the western belay")
	}
	dir := trialBandDir(t)
	var elapsed, walked float64
	var gold, xp, kills int
	for _, choice := range []string{"dock", "signal"} {
		t.Run(choice, func(t *testing.T) {
			p, _ := earnedDrillFrom(t, dir, filepath.Join(root, "3-post1.json"), choice)
			p.continuous, p.skipBunks = true, true
			t.Setenv("KITHLANDS_LANTERN", "")
			if choice == "signal" {
				t.Setenv("KITHLANDS_LANTERN", "1")
			}
			start := p.f.Elapsed
			pilotLightshipEnd(p, dir, 1, func() {})
			took := p.f.Elapsed - start
			t.Logf("%s %.1fs %.1fm XP=%d gold=%d kills=%d", choice, took, p.walked, p.f.Progress.XP, p.f.Gold, p.kills)
			if !p.f.done("shoal_light") || p.f.done("shoal_master") || p.f.Marks[lightLens] != 2 || p.wipes != 0 {
				p.fail("incomplete watch")
			}
			if choice == "dock" {
				elapsed, walked, xp, gold, kills = took, p.walked, p.f.Progress.XP, p.f.Gold, p.kills
			} else if elapsed > 0 && (took >= elapsed || p.walked >= walked || xp != p.f.Progress.XP || gold != p.f.Gold || kills != p.kills) {
				p.fail("signal cost or earnings changed")
			}
			p.continuous = false
			trialCheckpoint(p, dir)
		})
	}
}

func TestLanternReport(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	j := f.secondToll.shoals.Jobs[14]
	q := j.Quest
	site := j.Steps[2].Site
	f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, 2)
	f.payRoadXP("shoal_rat")
	f.warpInFormation(f.place(site).point)
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "lens.json")}
	f.shoalReply(site, "report")
	if f.done(q.ID) || f.roadCredit(q.ID) == 0 {
		t.Fatal("premature lantern report or missing rat credit")
	}
	xp, gold := f.Progress.XP, f.Gold
	pierChoice(c, site, ":"+f.shoalAnswer(14, 2, 0, j.Steps[2]))
	if c.v.Council == nil || c.v.Council.Question != f.secondToll.shoals.Lightship.Reply.Offer {
		c.fail("no lantern offer after setting lens")
	}
	amount := q.XP - f.roadCredit(q.ID)
	if c.v.Council.Replies[0].Label != fmt.Sprintf("Turn in · %d XP · %dg", amount, q.Gold) {
		t.Fatal("wrong lantern wages", c.v.Council.Replies)
	}
	replyPier(c, site, ":walk")
	trialCheckpoint(p, dir)
	if c.f.done(q.ID) || c.f.Marks[lightLens] != 1 {
		t.Fatal("declining changed the lens or paid early")
	}
	pierChoice(c, site, ":report")
	trialCheckpoint(p, dir)
	f = c.f
	if !f.done(q.ID) || f.Gold != gold+q.Gold || f.Progress.XP != xp+amount || f.Marks["accepted:shoal_light"] != 0 {
		t.Fatal("bad lantern payment")
	}
	f.shoalReply(site, "report")
	if f.Gold != gold+q.Gold || f.Progress.XP != xp+amount {
		t.Fatal("duplicate lantern payment")
	}
	f.warpInFormation(f.place(q.NPC).point)
	f.shoalReply(site, "lantern")
	if f.Marks["accepted:shoal_light"] != 0 {
		t.Fatal("accepted shutter watch away from lantern")
	}
	c.acceptQuest("shoal_light")
	if f.Marks["accepted:shoal_light"] != 1 || f.lanternSignal(site).offered(f) != nil {
		t.Fatal("lost ordinary dock acceptance")
	}
}
