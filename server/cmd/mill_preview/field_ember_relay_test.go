package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEarnedEmberRelay(t *testing.T) {
	src := os.Getenv("KITHLANDS_EMBER_REPLAY")
	if src == "" {
		t.Skip("requires the earned Rook signal save at Bellows Deep")
	}
	for i, route := range []string{"west", "east"} {
		t.Run(route, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(fieldShared, restSaveCopy(t, src))
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, collectNearby: true}
			start := f.Elapsed
			lead := 1
			c.input(fieldCommand{Leader: &lead})
			_, q, ok := f.currentUtility()
			if !ok || q.ID != "ridge_signal_rook" || !f.done(q.ID) || f.PaidQuests[q.ID].XP == 0 || f.Marks[q.Event+relayStage] != 0 {
				c.fail("need trained Rook in slot two")
			}
			c.visit("clinker_back")
			c.utilityUse("utility_beacon_descent", 0)
			c.visit("camp")
			for _, r := range c.v.Coaches {
				if r.Region == "clinker" {
					ticket, _ := r.ticket(false)
					c.turn("coach:" + ticket)
					break
				}
			}
			if c.f.anchor().dist(c.f.place("clinker_camp").point) > 25 {
				c.fail("no Sootscar service")
			}
			id := "utility_beacon_" + route
			end := []string{"utility_beacon_flue", "utility_beacon_bellows"}[i]
			snapshot := func(label string) {
				if root := os.Getenv("KITHLANDS_EMBER_SAVES"); root != "" {
					path := filepath.Join(root, route+"-"+label+".json")
					if _, err := os.Lstat(path); !os.IsNotExist(err) {
						t.Fatal(path)
					}
					if err := c.f.save(path); err != nil {
						t.Fatal(err)
					}
				}
			}
			reload := func() {
				c.f = reloadOrders(t, c.f)
				c.v = c.f.step(fieldCommand{Init: true}, time.Unix(1, 0))
			}
			c.visit("utility_beacon_yard")
			snapshot("yard")
			c.utilityUse("utility_beacon_yard", i)
			reload()
			foe := []string{"clinker_pack0", "clinker_pack2"}[i]
			c.approachQuest("use:" + id)
			for range 120 {
				if c.v.Combat {
					c.fight()
					continue
				}
				if !c.f.crewBlocked(foe) {
					break
				}
				target := c.f.foe(foe)
				switch {
				case target == nil || len(c.f.path) > 0 || c.f.engaging != "":
					c.turn("")
				case target.dist(c.f.anchor()) <= engageRange:
					c.turn("engage:" + foe)
				default:
					c.input(fieldCommand{Go: true, point: target.point})
				}
			}
			if c.f.crewBlocked(foe) {
				c.fail("cutting still blocked")
			}
			c.visit(id)
			snapshot("guard")
			guard := c.v.Utility[id] - 1
			if guard < 0 || guard > 2 || c.v.Council == nil || len(c.v.Council.Replies) != 3 {
				c.fail(fmt.Sprintf("no wind %d %+v", guard, c.v.Council))
			}
			xp := c.f.Progress.XP
			stale := "reply:" + c.v.Council.Replies[guard].ID
			c.tick("reply:" + c.v.Council.Replies[(guard+1)%3].ID)
			reload()
			if c.f.Marks[q.Event+relayStage] != coldBox {
				c.fail("lost failed wind")
			}
			c.visit(id)
			mana := c.f.Mana[lead]
			c.tick("reply:" + c.v.Council.Replies[0].ID)
			if spent := mana - c.f.Mana[lead]; spent < 19 || spent > 20.01 {
				c.fail(fmt.Sprintf("wrong mana %v -> %v", mana, c.f.Mana[lead]))
			}
			c.tick(stale)
			if c.f.Marks[q.Event+relayStage] != windGuard {
				c.fail("stale guard answer")
			}
			c.tick("reply:" + c.v.Council.Replies[guard].ID)
			snapshot("signal")
			c.tick("reply:" + c.v.Council.Replies[2-i].ID)
			if c.f.Marks[q.Event+relayStage] != keeper {
				c.fail("wrong warning")
			}
			c.visit(end)
			snapshot("keeper")
			c.utilityUse(end, 0)
			reload()
			snapshot("staffed")
			if c.v.Utility["utility_beacon_yard"] != 0 || c.f.Marks[q.Event+relayStage] != staffed || c.f.Marks[q.Event+relayRoute] != i+1 || c.f.Progress.XP != xp {
				c.fail("unearned reward or lost outcome")
			}
			c.utilityUse(end, 0)
			if i == 1 && c.f.anchor().dist(c.f.place("utility_beacon_yard").point) > 2 {
				c.fail("cart stranded")
			}
			if i == 0 && c.v.Utility[end] != 11 && !strings.Contains(c.v.Message, "rested") {
				c.fail("no fire")
			}
			t.Logf("%s relay %.1fs team L%d · kills %d · minimum HP %d%% · downs %d · %d XP after fight and finish · %s", route, c.f.Elapsed-start, c.v.Level, c.kills, c.low, c.downs, xp, c.v.Message)
		})
	}
}

func TestRelayGuards(t *testing.T) {
	for i, home := range []string{"rook", "brin", "sol"} {
		t.Run(home, func(t *testing.T) {
			c := utilityPilot(t, home, "flame", i)
			f := c.f
			_, q, _ := f.currentUtility()
			yard := f.place("utility_beacon_yard")
			if _, ok := f.utilityOption(yard); ok {
				t.Fatal("early fire keeper")
			}
			f.questItem("done:"+q.ID, 1)
			f.questItem(q.Event, q.Goal)
			act := localResponder(t, &f, "utility_beacon_")
			act("descent", 0)
			act("yard", 0)
			act("yard", 1)
			if f.Marks[q.Event+relayRoute] != 2 {
				t.Fatal("failed to switch routes")
			}
			if _, ok := f.utilityOption(f.place("utility_beacon_west")); ok {
				t.Fatal("two routes")
			}
			f.Foes = nil
			guard := (int(uint64(f.Seed)%3) + 2) % 3
			act("east", guard)
			act("east", 0)
			f.Mana[0] = 0
			act("east", 0)
			if f.Mana[0] != 0 || f.Marks[q.Event+relayStage] != coldBox {
				t.Fatal("free magic")
			}
			f.Mana[0] = 30
			f.detourHost = "utility_beacon_east"
			card := f.utilityCard()
			if card == nil || card.Quest == q.Name || card.Quest == "" {
				t.Fatal("expected the current action after finishing the lesson")
			}
			f.reply("reply:" + card.Replies[0].ID)
			if f.Mana[0] != 10 || f.Marks[q.Event+relayStage] != windGuard {
				t.Fatal("wrong rekindle cost")
			}
			act("yard", 1)
			act("east", guard)
			act("east", 1)
			act("bellows", 0)
			landing := yard.point
			f.Foes = []foeState{{fieldEnemy: fieldEnemy{HP: 1, point: landing}}}
			stale := act("bellows", 0)
			if f.anchor() == landing {
				t.Fatal("cart into a hostile landing")
			}
			f.Foes[0].point = f.anchor()
			act("bellows", 0)
			if f.anchor() == landing {
				t.Fatal("cart out of a hostile platform")
			}
			f.Foes[0].Chasing = true
			f.Foes[0].point = point{}
			f.detourHost = "utility_beacon_bellows"
			f.reply(stale)
			if f.anchor() == landing || f.utilityCard() != nil {
				t.Fatal("cart during pursuit")
			}
			f.Foes = nil
			f.warp(f.place("camp").point)
			for _, job := range f.hero(home).Paths {
				if job != "flame" {
					f.changeClass(home + ":" + job)
					break
				}
			}
			if f.hero(home).ClassID == "flame" {
				t.Fatal("failed to change class")
			}
			if _, ok := f.utilityOption(f.place("utility_beacon_bellows")); ok {
				t.Fatal("other class kept the cart")
			}
			f.changeClass(home + ":flame")
			act("bellows", 0)
			if f.anchor() != landing {
				t.Fatal("lost mage cart after switching back")
			}
		})
	}
}
