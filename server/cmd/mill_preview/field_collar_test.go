package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCollarHunt(t *testing.T) {
	for _, route := range []string{"guard", "help", "alarm", "pack", "pack retreat"} {
		t.Run(route, func(t *testing.T) {
			pack := route == "pack" || route == "pack retreat"
			start := fresh
			if route == "help" || pack {
				start = marchingTrio
			}
			f := start(t)
			f.openSchool()
			q := f.secondToll.collar.Quest
			f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warp(f.place(q.NPC).point)
			if f.foe(chainHound) != nil || f.questAction("quest:accept:"+q.ID) {
				t.Fatal("hunt opened before Leora released the hind")
			}
			f.questItem("done:"+q.After, 1)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "chain.json")}
			c.acceptQuest(q.ID)
			pierChoice(c, chainLinks, ":follow")
			if row := c.utilityRow(q.ID); row.Action != "use:rowan_down" {
				t.Fatalf("wrong direction to Sootscar %q", row.Action)
			}
			c.visit("rowan_down")
			if route == "help" {
				next := healer
				c.input(fieldCommand{Leader: &next})
			}
			c.visit(chainGate)
			if c.f.foe(chainHound) != nil {
				t.Fatal("hound before invitation")
			}

			p.checkpoint("Hesta")
			if route == "help" {
				mana := c.f.Mana[c.f.Leader]
				c.visit(chainGate)
				replyPier(c, chainGate, ":help:mira")
				if c.f.Marks[chainHelp] != 1 || c.f.Mana[c.f.Leader] >= mana {
					t.Fatal("no aid cost")
				}
			} else if pack {
				pierChoice(c, chainGate, ":pair")
				if c.f.foe(chainSlinger) != nil || c.f.foe(chainHound) != nil {
					t.Fatal("pack engaged during briefing")
				}
				if route == "pack" {
					savePressure(&pilgrimage{campaign: c, continuous: true}, "pack-brief")
				}
				replyPier(c, chainGate, ":back")
				replyPier(c, chainGate, ":pair")
				replyPier(c, chainGate, ":pack")
			} else {
				pierChoice(c, chainGate, ":open")
			}

			p.checkpoint("Unbarred gate")
			if c.f.foe(chainHound) == nil || c.f.Marks[q.Event] != 2 {
				t.Fatal("missing hound")
			}
			if pack != (c.f.foe(chainSlinger) != nil) {
				t.Fatal("wrong pack after reload")
			}
			choice := "Oak"
			if route == "alarm" || route == "pack retreat" {
				c.input(fieldCommand{Go: true, point: c.f.place(chainPost).point})
				for range 80 {
					if c.v.Combat {
						break
					}
					c.tick("")
				}
				if !c.v.Combat {
					t.Fatal("no pull to escape")
				}
				c.input(fieldCommand{Go: true, point: c.f.place(chainGate).add(point{Z: 4})})
				for range 120 {
					if !c.v.Combat && len(c.f.path) == 0 {
						break
					}
					c.tick("")
				}
				if c.v.Combat || c.wipes != 0 || c.f.Marks[q.Event] != 2 {
					c.fail("could not retreat south")
				}
				pierChoice(c, chainGate, ":alarm")
				choice = ""
			} else {
				if route == "help" {
					choice = "Fox"
				}
				c.input(fieldCommand{Go: true, point: c.f.place(chainPost).point})
				for range 80 {
					if c.v.Combat {
						break
					}
					c.tick("")
				}
				startTime := c.f.Elapsed
				for range 6 {
					if e := c.f.foe(chainHound); e != nil && c.f.chainBraced(e) {
						break
					}
					c.tick("")
				}
				if e := c.f.foe(chainHound); e == nil || !c.f.chainBraced(e) {
					t.Fatal("no chain warning")
				}

				if pack {
					choice = c.f.secondToll.collar.Pack.Affix
					if skiv := c.f.foe(chainSlinger); skiv == nil || !skiv.Chasing {
						t.Fatal("Skiv did not join")
					}
					savePressure(&pilgrimage{campaign: c, continuous: true}, "pack-windup")
				}
				reloaded := false
				for range 230 {
					if !c.v.Combat || c.wipes > 0 {
						break
					}
					c.fight()
					if pack && !reloaded && (c.f.Marks[chainPack] == packHoundLeft || c.f.Marks[chainPack] == packSkivLeft) {
						p.checkpoint("One left")
						reloaded = true
						if c.f.Marks[q.Event] != 2 || (c.f.foe(chainSlinger) == nil) == (c.f.foe(chainHound) == nil) {
							t.Fatal("lost half-clear")
						}
					}
				}
				if pack && !reloaded {
					t.Fatal("no half-clear")
				}
				t.Logf("party %d • %.1fs • %d%% low • %d downs", c.f.Progress.Size, c.f.Elapsed-startTime, c.low, c.downs)
			}
			if c.f.foe(chainSlinger) != nil || c.f.foe(chainHound) != nil || c.f.Marks[q.Event] != q.Goal {
				t.Fatalf("unresolved hunt %s", c.f.Progress.Message)
			}
			p.checkpoint("Road safe")
			c.visit("clinker_up")
			c.visit(q.NPC)

			c.tick("talk:" + q.ID)
			payout := "reply:complete:" + q.ID
			if choice != "" {
				payout += ":" + choice
			}
			count := len(c.f.Equipment)
			c.turn(payout)
			receipt, ok := c.f.PaidQuests[q.ID]
			if !ok || !c.f.done(q.ID) {
				t.Fatal("missing reward", c.f.Progress.Message)
			}
			if choice == "" {
				if len(c.f.Equipment) != count || receipt.GearID != "" || receipt.Gold != c.f.secondToll.collar.SafeGold {
					t.Fatal("alarm paid belt")
				}
			} else {
				if len(c.f.Equipment) != count+1 {
					t.Fatal("missing belt")
				}
				item := c.f.Equipment[count]
				if item.Affix != choice || item.Slot != "waist" || item.ID != receipt.GearID {
					t.Fatal("wrong belt", item)
				}
			}
			p.checkpoint("Leora paid")
			coins, xp := c.f.Gold, c.f.Progress.XP
			c.turn(payout)
			if c.f.Gold != coins || c.f.Progress.XP != xp || c.f.foe(chainHound) != nil {
				t.Fatal("repeat hunt")
			}
		})
	}
}

func TestCollarCounterplay(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	d := &f.secondToll.collar
	if d.validateMarks(nil) != nil || d.validateMarks(map[string]int{d.Quest.Event: 2, chainAlarm: 1}) == nil || d.validateMarks(map[string]int{chainHelp: 1}) == nil {
		t.Fatal("invalid hunt save accepted or old save rejected")
	}
	f.awardXP(f.rules.Levels[d.Quest.Level-1] - f.Progress.XP)
	f.rest(&f.Progress)
	f.questItem("done:"+d.Quest.After, 1)
	f.warp(f.place(d.Quest.NPC).point)
	if !f.questAction("quest:accept:" + d.Quest.ID) {
		t.Fatal("missing hunt")
	}
	f.questItem(d.Quest.Event, 2)
	post := f.place(chainPost).point
	for _, act := range []string{"brace", "dodge", "help", "late", "interrupt"} {
		f.rest(&f.Progress)
		f.warp(post)
		f.revivePatrol(chainHound)
		clear(f.Cooldowns)
		delete(f.Marks, chainHelp)
		if act == "help" {
			f.questItem(chainHelp, 1)
		}
		i, e := f.liveFoe(chainHound)
		f.Target = chainHound
		waitFor(t, f, func() bool { return f.chainBraced(e) })
		v := f.frame(false)
		if !v.Enemies[i].PriorityWarning || v.Enemies[i].CastWarning == "" {
			t.Fatal("no warning")
		}
		shielded := f.strikeAmount(e, tank, 100, "attack", false)
		after := f.talentBalance(tank)
		unshielded := f.strikeWithBalance(e, tank, 100, "attack", &after, e.Remaining+1)
		if shielded >= unshielded/2 {
			t.Fatal("no short brace", shielded, unshielded)
		}
		switch act {
		case "brace":
			pulse(f, fieldCommand{Action: "guard"})
		case "dodge":
			pulse(f, fieldCommand{Go: true, point: post.add(point{X: 4})})
		case "interrupt":
			pulse(f, fieldCommand{Action: "interrupt"})
		}
		waitFor(t, f, func() bool { return !f.chainBraced(e) })
		switch act {
		case "late":
			if e.Cast != f.world.Patrols[i].FollowUp.Name {
				t.Fatal("missed chain had no recoil", e.Cast)
			}
		case "interrupt":
			if e.Cast != "" || e.Stun == 0 {
				t.Fatal("interrupt lost", e.Cast, e.Stun)
			}
		default:
			want := map[string]string{"brace": d.Guarded, "dodge": d.Snared, "help": d.Caught}[act]
			if e.Stun < d.Stun-.2 || f.Progress.Message != want {
				t.Fatalf("%s %.1fs %s", act, e.Stun, f.Progress.Message)
			}
		}
	}
}

func TestEarnedCollar(t *testing.T) {
	origin := os.Getenv("KITHLANDS_COLLAR_SAVE")
	if origin == "" {
		t.Skip("set KITHLANDS_COLLAR_SAVE to a level 8 save after the Hartwood pact")
	}
	p, save := earnedDrillFrom(t, fieldShared, origin, "collar")
	c := p.campaign
	q := c.f.secondToll.collar.Quest
	t.Logf("%s begins at level %d with %d XP", c.f.Lineup[c.f.Leader], c.v.Level, c.f.Progress.XP)
	c.visit(q.NPC)
	c.acceptQuest(q.ID)
	save("links")
	pierChoice(c, chainLinks, ":follow")
	c.visit("rowan_down")
	c.visit(chainGate)
	save("gate")
	aid := false
	for _, r := range c.v.Council.Replies {
		if r.ID == "toll:"+chainGate+":help:"+c.f.Lineup[c.f.Leader] {
			c.turn("reply:" + r.ID)
			aid = true
			break
		}
	}
	if !aid {
		replyPier(c, chainGate, ":open")
	}
	save("open")
	c.input(fieldCommand{Go: true, point: c.f.place(chainPost).point})
	for range 100 {
		if e := c.f.foe(chainHound); e != nil && c.f.chainBraced(e) {
			break
		}
		c.tick("")
	}
	if !c.v.Combat {
		c.fail("no pull")
	}
	save("windup")
	entered := c.f.Elapsed
	c.low = 100
	for range 140 {
		if !c.v.Combat || c.wipes > 0 {
			break
		}
		c.fight()
	}
	t.Logf("Rattlejaw • %.1f s • %d%% low • %d downs • helped %t", c.f.Elapsed-entered, c.low, c.downs, aid)
	if c.f.Marks[q.Event] != q.Goal || c.wipes != 0 {
		c.fail("hunt failed")
	}
	c.visit("clinker_up")
	c.visit(q.NPC)
	save("leora")
	c.tick("talk:" + q.ID)
	c.turn("reply:complete:" + q.ID + ":Fox")
	paid := c.f.PaidQuests[q.ID]
	c.turn("equip:" + paid.GearID)
	p.checkpoint("Collar returned")
	g := c.f.rewardLoadout(c.f.hero(c.f.Lineup[c.f.Leader])).worn["waist"]
	if paid.GearID == "" || g.ID != paid.GearID || g.Level != q.Level {
		c.fail("lost the belt")
	}
	save("worn")
}
