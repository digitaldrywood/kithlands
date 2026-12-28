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
		p.observe(time.Unix(int64(sec), 0), c, &f, "oath")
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
