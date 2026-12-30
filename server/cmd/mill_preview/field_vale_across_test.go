package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestMillCrew(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	count := 0
	for _, hero := range fresh(t).heroes {
		for _, path := range hero.Paths {
			count++
			if hero.ID != "alden" && os.Getenv("KITHLANDS_PUPILS") != "1" {
				continue
			}
			t.Run(hero.ID+"/"+path, func(t *testing.T) {
				f, err := g.newField(fieldShared, filepath.Join(t.TempDir(), "crew.json"))
				if err != nil {
					t.Fatal(err)
				}
				pulse(f, fieldCommand{Action: "create:" + hero.ID + ":" + path})
				f.storyDefeat()
				if len(f.acrossBook(nil)) != 0 {
					t.Fatal("pupil appeared before rescue")
				}
				f.Marks[pupilKey(hero.ID)] = pupilRescued
				f.Marks["completed_origin:"+hero.ID] = 1
				f.Progress.XP = f.rules.Levels[2]
				f.rest(&f.Progress)
				f.warp(f.place("warden").point)
				if !f.questAction("quest:accept:" + acrossID) {
					t.Fatal("no crossing", f.acrossBook(nil), f.homelandID())
				}
				f.questItem(acrossEvent, 1)
				bridge := f.secondToll.tern.Crossing.Bridge
				f.warp(f.place(bridge).point)
				f.events = nil
				f.useSite(bridge)
				f.interact()
				if !slices.ContainsFunc(f.events, func(e fieldEvent) bool { return e.Kind == "council" && e.Target == bridge }) {
					t.Fatal("invisible crossing interaction", f.events)
				}
				if c := f.conversation(); c == nil || len(c.Replies) != 1 {
					t.Fatal("untrained hero lacked footpath", c)
				}
				l := f.currentClassLesson()
				if l == nil {
					t.Fatal("no lesson", f.Lineup)
				}
				f.questItem("done:"+l.Quest.ID, 1)
				p, s, reason := f.millTechnique()
				if reason != "" || s.Cost <= 0 {
					t.Fatal(path, reason, s)
				}
				tag := fmt.Sprintf("reply:across:1:%s:%d", s.ID, p.Correct)
				f.reply(fmt.Sprintf("reply:across:1:%s:%d", s.ID, 1-p.Correct))
				if f.Marks[acrossEvent] != 1 || f.Mana[0] < 100 {
					t.Fatal("misread consumed skill")
				}
				f.Mana[0] = 0
				f.reply(tag)
				f.Mana[0] = 100
				f.Cooldowns[s.ID] = 1
				f.reply(tag)
				if f.Marks[acrossEvent] != 1 {
					t.Fatal("spent unavailable cast")
				}
				delete(f.Cooldowns, s.ID)
				f.reply(tag)
				f.reply(tag)
				if f.Marks[acrossEvent] != 3 || f.Mana[0] != 100-float64(s.Cost) || f.Cooldowns[s.ID] != s.Cooldown {
					t.Fatal("bad technique", f.Marks[acrossEvent], f.Mana[0], f.Cooldowns)
				}
			})
		}
	}
	if count != 38 {
		t.Fatal(count)
	}
}

func TestEarnedAcross(t *testing.T) {
	dir := os.Getenv("KITHLANDS_ACROSS_REPLAY")
	if dir == "" {
		t.Skip("use the output of TestPupilJourneys")
	}
	for _, story := range fresh(t).storyDefs {
		for j := range 2 {
			name := fmt.Sprintf("%s-%d", story.ID, j)
			t.Run(name, func(t *testing.T) {
				p, save := earnedDrillFrom(t, fieldShared, filepath.Join(dir, name+"-home.json"), name)
				pilotAcross(p.campaign, false, j == 1, save)
			})
		}
	}
}

func pilotAcross(c *campaign, trained, hold bool, save func(string)) {
	f := c.f
	k, j := f.millPupil()
	if k == nil {
		c.fail("pupil missing " + f.Founder + " " + f.homelandID())
	}
	d := &f.secondToll.tern.Crossing
	start, kills, walk := f.Elapsed, c.kills, c.walked
	c.acceptQuest(acrossID)
	choose := func(id string) {
		c.t.Helper()
		id = acrossPrefix + id
		if c.v.Council == nil || !slices.ContainsFunc(c.v.Council.Replies, func(a answer) bool { return a.ID == id }) {
			c.fail(fmt.Sprintf("missing %s at %v %v", id, f.anchor(), c.v.Council))
		}
		c.tick("reply:" + id)
	}
	c.visit(d.Banks[j])
	if !trained && f.Founder == "alden" {
		verifyAcrossResume(c.t, f, d.Banks[j])
	}
	save("bank")
	choose(fmt.Sprintf("0:%d", 1-k.Tools[j].Correct))
	choose(fmt.Sprintf("0:%d", k.Tools[j].Correct))
	c.visit(d.Bridge)
	if trained {
		if _, _, why := f.millTechnique(); why != "" {
			c.tick("reply:" + c.v.Council.Dismiss)
			for range 150 {
				if _, _, why := f.millTechnique(); why == "" {
					break
				}
				c.tick("")
			}
			c.visit(d.Bridge)
		}
	}
	save("span")
	if trained {
		p, s, why := f.millTechnique()
		if why != "" {
			c.fail(why)
		}
		choose(fmt.Sprintf("1:%s:%d", p.Skill, p.Correct))
		if f.Marks[acrossCast] < 1 || f.Cooldowns[s.ID] <= 0 {
			c.fail("class route missed")
		}
	} else {
		choose("1:walk")
		c.visit(d.Bend)
		choose("2:tie")
		choose("2:carry")
	}
	c.visit(d.Bridge)
	if !trained && f.Founder == "alden" {
		verifyAcrossResume(c.t, f, d.Bridge)
	}
	save("safe")
	if hold {
		choose("3:hold")
	} else {
		choose("3:meal")
	}
	c.visit(d.Quest.NPC)
	meal, xp := f.count(d.Meal), f.Progress.XP
	if !hold {
		meal++
	}
	c.claim(acrossID)
	if !f.done(acrossID) || f.count(d.Meal) != meal || f.Progress.XP != xp || f.questAction("quest:"+acrossID) || f.count(d.Meal) != meal || c.downs > 0 {
		c.fail("wrong handoff")
	}
	if (f.brakeWindow() > f.secondToll.tern.Seconds) != hold {
		c.fail("lost brake")
	}
	save("paid")
	c.t.Logf("Last across %s %.1fs %.1fm %d kills, hold %t, lesson %t", k.Pupil.Name, f.Elapsed-start, c.walked-walk, c.kills-kills, hold, trained)
}

func TestTrainedAcross(t *testing.T) {
	dir := os.Getenv("KITHLANDS_ACROSS_REPLAY")
	if dir == "" {
		t.Skip("use the output of TestPupilJourneys")
	}
	for _, hero := range []string{"kest", "mira", "alden"} {
		t.Run(hero, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, filepath.Join(dir, hero+"-0-home.json"), hero+"-lesson")
			p.continuous = true
			p.bonds = 1
			p.provisioned = true
			p.patrolQuests("letter")
			p.patrolQuests("watch")
			pilotLesson(p.campaign)
			if hero == "alden" {
				for _, id := range []string{"rook", "mira"} {
					p.visit("camp")
					p.recruit(id)
				}
				p.orders()
			}
			pilotAcross(p.campaign, true, true, save)
			if hero == "alden" {
				p.visit("roads")
				pilotTern(p.campaign, ternWest, false)
				if p.v.Level < 3 || p.wipes+p.downs != 0 || len(p.v.Party) != 3 || !p.f.done("winter_light") {
					p.fail("failed to cross with the night crew")
				}
			}
		})
	}
}

func verifyAcrossResume(t *testing.T, f *fieldSession, site string) {
	t.Helper()
	r := reloadOrders(t, f)
	pulse(r, fieldCommand{Init: true})
	v := pulse(r, fieldCommand{Action: "use:" + site})
	if v.Council == nil || v.Council.Quest != r.secondToll.tern.Crossing.Quest.Name || !slices.ContainsFunc(v.Events, func(e fieldEvent) bool { return e.Kind == "council" && e.Target == site }) {
		t.Fatal("single use failed after reload", site, v.Message, v.Events)
	}
	after := pulse(r, fieldCommand{})
	if after.Council == nil || after.Council.Name != v.Council.Name || slices.ContainsFunc(after.Events, func(e fieldEvent) bool { return e.Kind == "council" }) {
		t.Fatal("lost or repeated pupil dialogue", site)
	}
}
