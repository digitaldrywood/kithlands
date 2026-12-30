package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestShiftLine(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.questItem("done:coal_water", 1)
	f.questItem(shiftPaid, 1)
	f.warp(f.place(coalScales).point)
	if len(f.shiftStops()) != 0 {
		t.Fatal("public service")
	}
	dir := trialBandDir(t)
	for _, order := range []string{"hire", "supply"} {
		t.Run(order, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[19] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warpInFormation(f.place(coalScales).point)
			d := &f.secondToll.coal.ShiftLine
			f.Gold = d.Price
			f.setCount(d.Item, d.Units)
			press := func(s string) {
				t.Helper()
				f.reply("reply:toll:" + coalScales + ":line:" + s)
			}
			f.visitToll(f.place(coalScales))
			press("open")
			press(order)
			if d.open || f.Marks[shiftPaid] != 0 {
				t.Fatal("opened before Neve")
			}
			f.questItem("done:coal_water", 1)
			f.questItem(coalWater, 1)
			f.visitToll(f.place(coalScales))
			press("open")
			if !d.open || len(f.tollCard().Replies) != 3 {
				t.Fatal("missing choices", f.tollCard())
			}
			f.Gold = d.Packed - 1
			press(order)
			if f.Marks[shiftPaid] != 0 || f.count(d.Item) != d.Units || f.Gold != d.Packed-1 {
				t.Fatal("poor customer charged")
			}
			cost, ore := d.Price, 0
			if order == "supply" {
				cost, ore = d.Packed, d.Units
				f.Gold = cost
				f.memories = append(f.memories, questDef{ID: "reserved_ore", Item: d.Item, Goal: 1})
				f.questItem("accepted:reserved_ore", 1)
				press(order)
				if f.Marks[shiftPaid] != 0 || f.count(d.Item) != ore || f.Gold != cost {
					t.Fatal("spent reserved iron")
				}
				f.questItem("done:reserved_ore", 1)
			}
			f.Gold = d.Price * 2
			press(order)
			f.visitToll(f.place(coalScales))
			press("open")
			press(order)
			if f.Marks[shiftPaid] != 1 || f.Gold != 2*d.Price-cost || f.count(d.Item) != d.Units-ore || len(f.shiftStops()) != 2 {
				t.Fatal("wrong payment", f.Gold, f.count(d.Item), f.shiftStops())
			}
			press("ride:" + sowDoor)
			if !f.near(f.place(coalScales)) {
				t.Fatal("jumped to locked stop")
			}
			f.questItem("done:coal_foldcount", 1)
			f.questItem("done:coal_hoof", 1)
			for _, job := range []questDef{f.secondToll.coal.Yard.Jobs[0].Quest, f.secondToll.coal.Meadow.Jobs[2].Quest} {
				f.questItem("accepted:"+job.ID, 1)
				f.questItem(job.Event, 1)
				press("ride:" + coalHome)
				if !f.near(f.place(coalScales)) || f.tollCard().Clue != d.Busy {
					t.Fatal("left crew or freight", job.ID)
				}
				f.questItem("done:"+job.ID, 1)
			}
			for _, flag := range []string{"toll:walking", cartPhase, pressureRoute} {
				f.Marks[flag] = 1
				if flag == cartPhase {
					f.Marks[flag] = cartRolling
				}
				if flag == pressureRoute {
					f.Marks[flag] = pressureWalk
				}
				press("ride:" + coalHome)
				if !f.near(f.place(coalScales)) || f.tollCard().Clue != d.Busy {
					t.Fatal("abandoned load", flag, f.tollCard())
				}
				delete(f.Marks, flag)
			}
			press("ride:" + coalHome)
			if !f.near(f.place(coalHome)) {
				t.Fatal("did not ride")
			}
		})
	}
}

func TestEarnedShiftLine(t *testing.T) {
	source, root := os.Getenv("KITHLANDS_MATCHED_SOLO"), os.Getenv("KITHLANDS_RESERVE_DIR")
	if source == "" || root == "" {
		t.Skip("requires matched Mint founders")
	}
	dir := trialBandDir(t)
	for side, mode := range []string{"solo", "trio"} {
		t.Run(mode, func(t *testing.T) {
			var p *pilgrimage
			if side == 0 {
				p = soloMintRoad(t, source, dir)
			} else {
				p, _ = reservePilot(t, filepath.Join(root, "trio183.json"), dir)
			}
			p.continuous = true
			f := p.f
			start := f.Elapsed
			orchardApproach(p, side, 2-side, true)
			pierChoice(p.campaign, coalTram, ":out")
			p.visit(coalScales)
			p.saveMintGuide(mode + "-quote")
			replyPier(p.campaign, coalScales, ":line:open")
			d := &f.secondToll.coal.ShiftLine
			gold, stock := f.Gold, f.count(d.Item)
			buy, cost, units := "hire", d.Price, 0
			if slices.ContainsFunc(p.v.Council.Replies, func(a answer) bool { return strings.HasSuffix(a.ID, ":line:supply") }) && (side == 1 || gold < cost) {
				buy, cost, units = "supply", d.Packed, d.Units
			}
			replyPier(p.campaign, coalScales, ":line:"+buy)
			if f.Gold != gold-cost || f.count(d.Item) != stock-units || len(p.v.ShiftLine) != 2 {
				p.fail("missing funded line")
			}
			p.saveMintGuide(mode + "-scales")
			pilotYard(p, dir, false, 4)
			pierChoice(p.campaign, coalTram, ":out")
			if len(p.v.ShiftLine) != 3 {
				p.fail("yard stop")
			}
			pierChoice(p.campaign, coalHome, ":line:open")
			replyPier(p.campaign, coalHome, ":line:ride:"+coalScales)
			pilotSounding(p, dir, side == 1)
			if len(p.v.ShiftLine) != 5 {
				p.fail("south stops")
			}
			pilotKilnChoir(p, dir, side+1, side == 1)
			if p.f != f || p.wipes != 0 || !f.done("coal_roof") {
				p.fail("lost the uninterrupted return")
			}
			t.Logf("%s %.1fs from Mint, paid %d of %d gold and %d of %d ore", mode, f.Elapsed-start, cost, gold, units, stock)
			p.saveMintGuide(mode + "-wagon")
			p.continuous = false
			if side == 1 {
				trialCheckpoint(p, dir)
			} else {
				if err := f.save(p.path); err != nil {
					t.Fatal(err)
				}
				reloaded, err := trialGame20(t).newField(dir, p.path)
				if err != nil {
					t.Fatal(err)
				}
				p.f = reloaded
				p.v = p.f.step(fieldCommand{Init: true}, time.Unix(1, 0))
			}
			if len(p.v.ShiftLine) != 5 || p.f.Gold != f.Gold || p.f.Progress.XP != f.Progress.XP {
				p.fail("lost passenger line after reload")
			}
			f = p.f
			from := coalHome
			gold, xp := f.Gold, f.Progress.XP
			for _, to := range []string{sowDoor, d.Stops[3].Site, d.Stops[2].Site, coalScales, coalHome} {
				before := f.Elapsed
				p.visit(from)
				if slices.ContainsFunc(p.v.Council.Replies, func(a answer) bool { return strings.HasSuffix(a.ID, ":line:open") }) {
					replyPier(p.campaign, from, ":line:open")
				}
				replyPier(p.campaign, from, ":line:ride:"+to)
				if !f.near(f.place(to)) || f.Gold != gold || f.Progress.XP != xp || p.v.Combat {
					p.fail("failed ride to " + to)
				}
				for _, member := range f.Members[:f.Progress.Size] {
					if !f.mesh.clear(f.anchor(), member) {
						p.fail("blocked party after landing")
					}
				}
				t.Logf("%s to %s %.1fm in %.1fs", from, to, f.place(from).point.dist(f.place(to).point), f.Elapsed-before)
				if to == sowDoor {
					p.saveMintGuide(mode + "-threshold")
				}
				from = to
			}
			walk := f.Elapsed
			p.visit(sowDoor)
			if !f.near(f.place(sowDoor)) {
				p.fail("lost the walk to the threshold")
			}
			t.Logf("Return wagon to threshold on foot %.1fs", f.Elapsed-walk)
			replyPier(p.campaign, sowDoor, ":line:open")
			replyPier(p.campaign, sowDoor, ":line:ride:"+coalHome)
			pierChoice(p.campaign, coalHome, ":back")
			if len(p.v.ShiftLine) != 0 || !f.wild.Reach.inside(f.anchor()) {
				p.fail("lost ordinary exit")
			}
		})
	}
}
