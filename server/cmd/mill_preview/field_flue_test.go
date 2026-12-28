package main

import (
	"strings"
	"testing"
)

func TestFluePaths(t *testing.T) {
	f := fresh(t)
	f.flueJobs().checkLocalPaths(t)
	if f.pendingFlue("rook") != nil {
		t.Fatal("invitation before nursery")
	}
}
func TestFlueFullBag(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "rook"))
	pulse(f, fieldCommand{Action: "story:visit:rook"})
	if _, ok := f.flueOption(f.place("flue_board")); ok {
		t.Fatal("offered before first knock")
	}
	f.questItem("done:nursery_wall", 1)
	f.questItem("accepted:flue_mortar", 1)
	f.questItem("flue_asked", 1)
	f.questItem("flue_pried", 7)
	f.RouteLoot = false
	for range f.freeSpaces(companyBag) {
		f.rollGear("", 1)
	}
	serial, xp, n := f.Serial, f.Progress.XP, len(f.Equipment)
	answer := localResponder(t, &f, "flue_")
	old := answer("board", 0)
	f.reply(old)
	if f.done("flue_mortar") || f.Serial != serial || f.Progress.XP != xp || f.frame(false).QuestHosts["flue_board"] != "ready" {
		t.Fatal("full bag consumed turn-in")
	}
	f.Equipment = f.Equipment[:n-1]
	old = answer("board", 0)
	f.reply(old)
	if !f.done("flue_mortar") || f.Serial != serial+1 || len(f.Equipment) != n || f.PaidQuests["flue_mortar"].GearID != f.Equipment[n-1].ID {
		t.Fatal("lost or repeated kiln gloves")
	}
}
func TestFlueReturn(t *testing.T) {
	for route, name := range []string{"bath", "market"} {
		t.Run(name, func(t *testing.T) {
			f := reloadOrders(t, contractParty(t, "rook"))
			f.questItem("done:nursery_wall", 1)
			row := f.pendingWatch("rook")
			if row == nil || !row.Offer || row.ID != "flue_mortar" {
				t.Fatal("missing return invitation", row)
			}
			pulse(f, fieldCommand{Action: row.Action})
			answer := localResponder(t, &f, "flue_")
			answer("board", 0)
			answer("mason", 0)
			answer("mason", 0)
			answer("north", 1)
			if f.flueState().Bricks != 0 {
				t.Fatal("wrong pry direction accepted")
			}
			old := answer("north", 0)
			if _, ok := f.flueOption(f.place("flue_arch")); ok {
				t.Fatal("arch came loose early")
			}
			f.Elapsed += f.flue.Pulse
			if v := f.flueState(); v.Bricks != 0 || v.Pulse > 0 {
				t.Fatal("cooled mortar survived pulse", v)
			}
			answer("mason", 0)
			f.reply(old)
			if f.flueState().Bricks != 0 {
				t.Fatal("stale brick command accepted")
			}
			answer("south", 1)
			answer("north", 0)
			answer("arch", 0)
			answer("board", 0)
			answer("board", 0)
			f.journalAction("tracking:off")
			for i := range 6 {
				answer("rack", 0)
				v := f.flueState()
				if i == 2 {
					pulse(f, fieldCommand{Action: "story:leave"})
					f = reloadOrders(t, f)
					row = f.pendingWatch("rook")
					if row == nil || row.Progress != "2 / 6 baskets" {
						t.Fatal("lost basket return", row)
					}
					pulse(f, fieldCommand{Action: row.Action})
					if f.flueState() != v {
						t.Fatal("lost sling on return", v, f.flueState())
					}
					f.journalAction("tracking:off")
				}
				for k, g := range v.Gauges {
					if g >= 6 && g <= 7 {
						continue
					}
					answer([]string{"ash", "sand", "coal"}[k], 0)
					if f.flueState() != v {
						t.Fatal("unsafe bench consumed basket")
					}
					break
				}
				for k, g := range v.Gauges {
					if g >= 6 && g <= 7 {
						answer([]string{"ash", "sand", "coal"}[k], 0)
						break
					}
				}
			}
			answer("rack", 0)
			answer("board", 0)
			answer("board", 0)
			answer("valve", 1-route)
			answer("valve", 1)
			if f.flueState().Route != 0 || f.Marks["flue_proposal"] != 0 {
				t.Fatal("reconsider did not reset proposal")
			}
			answer("valve", route)
			f = reloadOrders(t, f)
			old = answer("valve", 0)
			f.reply(old)
			other := f.place("flue_" + []string{"market", "bath"}[route])
			if _, ok := f.flueOption(other); ok {
				t.Fatal("both branches available")
			}
			answer(name, route)
			if f.flueState().Open {
				t.Fatal("unsafe opening worked")
			}
			answer(name, 1-route)
			answer("check", 0)
			if f.flueBench().ID != "" {
				t.Fatal("rested before turn-in")
			}
			answer("board", 0)
			f = reloadOrders(t, f)
			s := f.place("flue_" + name)
			f.warp(s.point)
			if f.restArea() != s.Name || !f.HideObjective || !strings.Contains(f.PaidQuests["flue_choice"].Loot, s.Name) {
				t.Fatal("missing rest area or receipt", s.Name, f.restArea())
			}
			f.Mana[0] = 0
			f.visitFlue(s)
			if f.Mana[0] != 100 {
				t.Fatal("bench failed to restore mana")
			}
			f.warp(other.point)
			if f.flueRest() != "" || f.pendingFlue("rook") != nil {
				t.Fatal("unselected bench available")
			}
		})
	}
}
