package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWake(t *testing.T) {
	for crew := 1; crew <= 2; crew++ {
		for _, signed := range []bool{false, true} {
			t.Run(fmt.Sprintf("crew%d/signed%t", crew, signed), func(t *testing.T) {
				c := eliteFixture(t, "alden", "side_alarm", 9, crew == 1)
				c.f.questItem("done:shift_vote", 1)
				c.f.questItem("shift_crew", crew)
				pilotWake(c, crew, signed, true)
			})
		}
	}
}

func TestWakeFromAlarm(t *testing.T) {
	if os.Getenv("KITHLANDS_WAKE_ALARM") == "" {
		t.Skip("set KITHLANDS_WAKE_ALARM for alarm through investigation")
	}
	for crew := 1; crew <= 2; crew++ {
		t.Run(fmt.Sprint(crew), func(t *testing.T) {
			c := eliteFixture(t, "alden", "shift_vote", 8, false)
			c.f.questItem("shift_crew", crew)
			c.f.awardXP(c.f.rules.Levels[8] - c.f.Progress.XP - 57)
			if c.f.localInvitation("alden", wakeQuest) != nil {
				c.fail("early investigation")
			}
			c.turn("story:visit:alden:side_alarm")
			p := newHomelandPilot(c, "H01", "alden", "side_alarm_", "sella", false)
			p.offer("side_alarm", 8)
			c.turn("story:leave")
			c.turn("pin:side_alarm")
			p.say("wreck", 0)
			p.say("reeds", 1)
			c.visit("camp")
			c.turn("story:visit:alden:side_alarm")
			p.say("jig", 0)
			p.say("crew", 0)
			p.say("mast", 2-crew)
			p.finish("side_alarm")
			c.turn("story:leave")
			if c.v.Level != 9 {
				c.fail("did not earn level nine")
			}
			pilotWake(c, crew, true, false)
		})
	}
}

func pilotWake(c *campaign, crew int, signed, exercise bool) {
	c.t.Helper()
	const prefix = wakeQuest + "_"
	visit := func() {
		row := c.f.localInvitation("alden", wakeQuest)
		if row == nil {
			c.fail("no pending investigation")
		}
		c.turn(row.Action)
	}
	visit()
	p := newHomelandPilot(c, "H01", "alden", prefix, "sid", false)
	v := func() wakeView { return c.v.Side[wakeQuest].(wakeView) }
	save := func(label string) {
		if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" && exercise {
			path := filepath.Join(root, fmt.Sprintf("wake%d%t%s.json", crew, signed, label))
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				c.t.Fatal("expected unused path", path)
			}
			if err := c.f.save(path); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	reload := func() {
		before := v()
		c.f = reloadOrders(c.t, c.f)
		c.tick("")
		if v() != before {
			c.fail("inquiry changed across reload")
		}
	}
	resume := func() {
		before := v()
		c.turn("story:leave")
		c.f = reloadOrders(c.t, c.f)
		c.tick("")
		visit()
		if v() != before {
			c.fail("inquiry changed across travel")
		}
	}
	talk := func(site string, k int) {
		if card := c.v.Council; card != nil && c.f.detourHost == prefix+site {
			c.turn("reply:" + card.Replies[k].ID)
		} else {
			p.say(site, k)
		}
	}
	first, second := "baker", "rigger"
	if signed {
		first, second = second, first
	}
	p.offer(wakeQuest, 9)
	beforeFood, beforeHoney := c.f.count("ration"), c.f.count("honey")
	talk(first, 0)
	heard := v()
	talk(first, 0)
	if v() != heard {
		c.fail("reading the first statement counted twice")
	}
	talk(second, 0)
	if v().Heard != 3 || v().Crew != crew {
		c.fail("wrong witness record")
	}
	save("heard")
	talk("eye", 0)
	if exercise {
		resume()
		before := v()
		for _, s := range []string{"eye", first, second} {
			talk(s, 0)
		}
		if v() != before {
			c.fail("review altered evidence")
		}
		talk("code", crew-1)
		if c.f.Marks[wakeNamed] != 0 || v() != before {
			c.fail("accepted a mistaken challenge")
		}
	}
	talk("code", 2-crew)
	press := []string{"rigger", "baker"}[crew-1]
	if p.row(wakeQuest).Action != "use:"+prefix+press {
		c.fail("wrong challenge target")
	}
	save("press")
	if exercise {
		talk(press, crew-1)
		if v().Confirmed {
			c.fail("accepted weak objection")
		}
		reload()
	}
	talk(press, 2-crew)
	if !v().Confirmed {
		c.fail("lost admission")
	}
	if exercise {
		talk(press, 0)
		talk("code", 2-crew)
		if c.f.Marks[wakeCause] != 0 {
			c.fail("wrong cause accepted")
		}
	}
	talk("code", crew-1)
	talk("code", 0)
	if p.row(wakeQuest).Action != "use:"+prefix+"pilot" {
		c.fail("pilot not available")
	}
	if signed {
		if exercise {
			talk("pilot", 2-crew)
			if v().Cleared {
				c.fail("hearsay counted")
			}
			reload()
		}
		talk("pilot", crew-1)
		beforeHoney++
	} else {
		talk("code", 1)
	}
	if v().Cleared != signed {
		c.fail("missing settlement")
	}
	rule := crew
	if !signed {
		rule = 3 - crew
	}
	talk("code", rule-1)
	if v().Rule != rule || v().Done {
		c.fail("wrong ruling")
	}
	save("ruling")
	reload()
	p.finish(wakeQuest)
	c.turn("story:leave")
	c.f = reloadOrders(c.t, c.f)
	c.tick("")
	if c.f.localInvitation("alden", wakeQuest) != nil {
		c.fail("second offer after ruling")
	}
	c.turn("story:visit:alden")
	if v().Rule != rule || !v().Done || v().Cleared != signed {
		c.fail("lost notice")
	}
	for _, site := range []string{"eye", "code"} {
		action := "use:" + prefix + site
		c.approachQuest(action)
		c.tick(action)
		if c.v.Message == "" {
			c.fail("empty revisit")
		}
		if site == "code" {
			name := []string{"Yaro", "Sanna"}[crew-1]
			if strings.Contains(c.v.Message, name) != signed || !strings.Contains(c.v.Message, []string{"little bell", "far bank"}[rule-1]) {
				c.fail("wrong posting " + c.v.Message)
			}
		}
		save(site)
	}
	if c.f.count("ration") != beforeFood+2 || c.f.count("honey") != beforeHoney || c.f.PaidQuests[wakeQuest].XP != 86 || c.f.PaidQuests[wakeQuest].GearID != "" {
		c.fail("wrong investigation payout")
	}
}
