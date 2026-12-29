package main

import (
	"strings"
	"testing"
	"time"
)

func TestPlayClock(t *testing.T) {
	var dst strings.Builder
	for _, mode := range []string{"", "1", "yes"} {
		if newPlayClock(&dst, mode) != nil {
			t.Fatal("clock must require an explicit source")
		}
	}
	p := newPlayClock(&dst, "scripted")
	f := fieldFrame{Party: []fieldMember{{}}, Level: 2, XP: 5, Gold: 21}
	tick := func(sec int, c fieldCommand) {
		p.observe(time.Unix(int64(sec), 0), c, &f, "oath", playTotals{})
	}
	goEast := fieldCommand{DX: 1}
	noInput := fieldCommand{}
	tick(0, noInput)
	tick(1, goEast)
	f.Party[0].X = 4
	f.Combat = true
	tick(2, noInput)
	f.XP += 14
	f.Gold -= 2
	f.Level++
	tick(3, fieldCommand{Action: "never log this"})
	if !strings.Contains(dst.String(), "level=2 party=1 active_ms=2000 combat_ms=1000 travel_ms=1000 xp_delta=14 gold_delta=-2") || strings.Contains(dst.String(), "never log") {
		t.Fatal(dst.String())
	}
	dst.Reset()
	for i := 4; i <= 65; i++ {
		tick(i, noInput)
	}
	if strings.Count(dst.String(), "active_ms=") != 1 || !strings.Contains(dst.String(), "level=3 party=1 active_ms=30000 combat_ms=30000 travel_ms=0") {
		t.Fatal(dst.String())
	}
	dst.Reset()
	f.Combat = false
	tick(66, goEast)
	for i := 67; i <= 78; i++ {
		tick(i, noInput)
	}
	if !strings.Contains(dst.String(), "active_ms=3000 combat_ms=0 travel_ms=0") {
		t.Fatal(dst.String())
	}
	dst.Reset()
	tick(79, goEast)
	tick(90, noInput)
	tick(91, goEast)
	tick(92, fieldCommand{ResumeMenu: true})
	tick(93, noInput)
	tick(94, fieldCommand{Init: true})
	p.pause()
	if dst.Len() != 0 {
		t.Fatal(dst.String())
	}
}

func TestPlayClockMenuPolling(t *testing.T) {
	for _, menu := range []fieldCommand{{ReadStory: "alden"}, {Fitting: "alden"}, {Roadmap: "alden"}} {
		var dst strings.Builder
		clock := newPlayClock(&dst, "scripted")
		frame := fieldFrame{Party: []fieldMember{{}}, Level: 3}
		for second := 0; second <= 90; second++ {
			cmd := menu
			if second == 50 {
				cmd = fieldCommand{}
			}
			clock.observe(time.Unix(int64(second), 0), cmd, &frame, "cleave", playTotals{})
		}
		clock.pause()
		if strings.Count(dst.String(), "active_ms=3000 ") != 2 || strings.Count(dst.String(), "play mode=") != 2 {
			t.Fatal("menu refresh counted as activity", dst.String())
		}
	}
}

func TestPlayClockOutcomes(t *testing.T) {
	var dst strings.Builder
	p := newPlayClock(&dst, "manual")
	f := fieldFrame{Party: []fieldMember{{HeroID: "alden", unit: unit{Role: "tank", HP: 10}}}, Level: 14, Gold: 51}
	f.Pinned = "salt_press"
	f.Party[0].Tactic.Active = "boss"
	balance := playTotals{wins: 4, paid: 7, gear: 3, items: 10}
	tick := func(sec int, action string) {
		p.observe(time.Unix(int64(sec), 0), fieldCommand{Action: action}, &f, "oath", balance)
	}
	tick(0, "target")
	f.Combat = true
	f.Gold -= 18
	balance.items -= 2
	tick(1, "reply:private-input")
	f.Party[0].HP = 0
	balance.wins++
	tick(2, "")
	balance.gear++
	tick(3, "loot:private-input")
	balance.paid++
	f.Gold += 19
	f.Combat = false
	tick(4, "quest:private-input")
	p.pause()
	for _, want := range []string{`hero="alden" role="tank" quest="salt_press"`, `profiles=["boss"`, "starts=1 kills=1 downs=1 handins=1 spent=18 income=19", "gold_delta=1", "source=loot items_delta=0 gear_delta=1", "source=other items_delta=-2"} {
		if !strings.Contains(dst.String(), want) {
			t.Fatalf("missing %q in %s", want, dst.String())
		}
	}
	if strings.Contains(dst.String(), "private-input") {
		t.Fatal(dst.String())
	}
}

func TestPlayClockRecovery(t *testing.T) {
	var dst strings.Builder
	p := newPlayClock(&dst, "manual")
	f := fieldFrame{Party: []fieldMember{{}}, Level: 8}
	for second := 0; second <= 18; second++ {
		cmd := fieldCommand{}
		if second == 0 {
			cmd.Action = "consume:ration"
		}
		p.observe(time.Unix(int64(second), 0), cmd, &f, "cleave", playTotals{recovering: second < 8})
	}
	p.pause()
	if strings.Count(dst.String(), "play mode=") != 1 || !strings.Contains(dst.String(), "active_ms=8000 combat_ms=0 travel_ms=0") || !strings.Contains(dst.String(), "recovery_ms=8000") {
		t.Fatal(dst.String())
	}
}

func TestPlayClockMilestones(t *testing.T) {
	var dst strings.Builder
	p := newPlayClock(&dst, "scripted")
	frame := fieldFrame{Party: []fieldMember{{}}, Level: 3}
	top := playTotals{wins: 12, paid: 7}
	step := func(second int, action string) {
		p.observe(time.Unix(int64(second), 0), fieldCommand{Action: action}, &frame, "ward", top)
	}
	step(0, "private-input")
	frame.Combat = true
	step(1, "")
	top.wins++
	frame.Combat = false
	step(2, "")
	step(12, "private-input")
	top.recovering = true
	top.items--
	step(13, "consume:private-input")
	top.recovering = false
	top.paid++
	frame.Level++
	step(14, "")
	frame.Afterlife = &fieldRecovery{Stage: "fallen"}
	step(15, "")
	frame.Afterlife = nil
	frame.Combat = true
	step(16, "private-input")
	top.wins++
	top.paid++
	step(17, "")
	for _, event := range []string{"combat elapsed_ms=1000", "kill elapsed_ms=2000", "supply elapsed_ms=3000", "handin elapsed_ms=4000", "wipe elapsed_ms=5000"} {
		if !strings.Contains(dst.String(), "milestone mode=scripted event="+event) {
			t.Fatal(dst.String())
		}
	}
	if !strings.Contains(dst.String(), "source=consume") || strings.Count(dst.String(), "milestone ") != 5 || strings.Contains(dst.String(), "private-input") {
		t.Fatal(dst.String())
	}
	p.resetJourney()
	step(18, "private-input")
	top.paid++
	step(19, "")
	if !strings.Contains(dst.String(), "event=handin elapsed_ms=1000") {
		t.Fatal(dst.String())
	}
}

func TestPlayClockPurchase(t *testing.T) {
	for _, action := range []string{"buy:ration", "reply:roost:buy:ration", "reply:toll:" + coalStall + ":buy", "reply:toll:" + coalStall + ":buy:ration:4:6:51"} {
		t.Run(action, func(t *testing.T) {
			var dst strings.Builder
			p := newPlayClock(&dst, "scripted")
			f := fieldFrame{Party: []fieldMember{{HeroID: "alden"}}, Level: 15, Gold: 51}
			p.observe(time.Unix(0, 0), fieldCommand{Action: "target"}, &f, "oath", playTotals{})
			f.Gold -= 6
			p.observe(time.Unix(1, 0), fieldCommand{Action: action}, &f, "oath", playTotals{items: 4})
			p.pause()
			got := dst.String()
			if !strings.Contains(got, "source=buy items_delta=4") || !strings.Contains(got, "gold_delta=-6") || strings.Count(got, "spent=6") != 1 || strings.Contains(got, action) {
				t.Fatal(got)
			}
		})
	}
}
