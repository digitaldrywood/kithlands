package main

import (
	"fmt"
	"os"
	"slices"
	"testing"
)

func TestDrydockDirections(t *testing.T) {
	p := choirPilot(t, trialBandDir(t), true)
	f := p.f
	for _, leg := range [][2]string{{"steps", "bed"}, {"steps", "sack"}, {"bed", "porthead"}, {"sack", "starhead"}, {"bed", "steps"}, {"sack", "steps"}} {
		start, goal := f.place(shoalPrefix+leg[0]), f.place(shoalPrefix+leg[1])
		f.warpInFormation(start.point)
		v := fieldFrame{Guidance: "shoal_hold"}
		v.Quests = []journalEntry{{ID: "shoal_hold", Action: "use:" + goal.ID}}
		for i := 0; i < 340 && !f.near(goal); i++ {
			at := f.anchor()
			next := goal.point
			if turn := f.nextTurn(&v); turn != nil {
				next = turn.point
			}
			if i == 0 && (leg[0] == "steps" && next.X != f.place(lightReturn).X || leg[0] != "steps" && next.Z != f.place(shoalPrefix+"porthead").Z) {
				t.Fatal(leg, "missed the central passage", at, next)
			}
			if !f.mesh.clear(at, next) || at.dist(next) < .01 {
				t.Fatal(leg, "unwalkable", at, next)
			}
			f.direction = at.toward(next, 1).sub(at)
			f.walkLeader(.1)
			if f.anchor() == at {
				t.Fatal(leg, "stalled at", at, next)
			}
		}
		if !f.near(goal) || f.nextTurn(&v) != nil || len(f.path) > 0 {
			t.Fatal(leg, "didn't reach pier", f.anchor())
		}
	}
}

func TestEarnedLightshipHome(t *testing.T) {
	source := os.Getenv("KITHLANDS_LIGHT_HOME")
	if source == "" {
		t.Skip("requires a saved crew with both sights ready")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillFrom(t, dir, source, "dock")
	q := p.f.secondToll.shoals.Jobs[15].Quest
	if p.f.Marks[lightPending] != 0 {
		pilotSight(p, dir, 0)
	}
	if p.f.progress(q) == 3 {
		s := p.f.shoalStep(15, 3)
		pierChoice(p.campaign, s.Site, fmt.Sprintf(":3:%d:%d", s.Correct, p.f.shoalToken()))
	}
	p.visit(q.NPC)
	save("aster")
	p.turn("reply:" + dockHomeGuide)
	if p.f.Marks[millTrail] != 0 {
		t.Fatal("tracked before lighting both lamps")
	}
	p.claim(q.ID)
	if !slices.ContainsFunc(p.v.Council.Batch, func(a answer) bool { return a.ID == dockHomeGuide }) {
		t.Fatal("missing home guide on receipt")
	}
	pin := p.f.Pinned
	p.turn("reply:" + dockHomeGuide)
	check := func(stop string) {
		t.Helper()
		f := p.f
		goal := f.place(stop)
		leg := goal.point
		if p.v.GuideTurn != nil {
			leg = p.v.GuideTurn.point
		}
		if !f.mesh.clear(f.anchor(), leg) || f.anchor().dist(goal.point) > 32 || f.directions.site != stop {
			t.Fatal("no walking directions", stop, leg, f.anchor(), f.directions)
		}
		t.Log("home", stop, f.anchor(), leg, goal.point)
		if p.v.MillGuide == nil || p.v.MillGuide.Action != "use:"+stop || p.v.Guidance != "@mill" || p.f.Pinned != pin || len(p.f.path) > 0 || p.v.Council != nil {
			t.Fatal("misdirected", stop, p.v.Guidance, p.f.Pinned, p.v.MillGuide)
		}
	}
	check(lightReturn)
	save("pilot")
	trialCheckpoint(p, dir)
	check(lightReturn)
	pierChoice(p.campaign, lightReturn, ":cross")
	check("sun_back")
	save("skiff")
	p.visit("sun_back")
	trialCheckpoint(p, dir)
	if !p.f.near(p.f.place("roads")) || p.f.Marks[millTrail] != 0 || !p.f.done(q.ID) {
		t.Fatal("did not arrive home")
	}
}

func TestEarnedPellHome(t *testing.T) {
	source := os.Getenv("KITHLANDS_PELL_HOME")
	if source == "" {
		t.Skip("requires an earned shipping stub before the roof hand-in")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillFrom(t, dir, source, "roof")
	p.visit("choir_pell")
	p.turn("reply:" + dockHomeGuide)
	if p.f.Marks[millTrail] != 0 {
		t.Fatal("early home guide")
	}
	if p.v.ChoirRoof != 0 {
		t.Fatal("roof was built before the hand-in")
	}
	p.claim("coal_roof")
	if p.v.Council == nil || !slices.ContainsFunc(p.v.Council.Batch, func(a answer) bool { return a.ID == dockHomeGuide }) {
		t.Fatal("missing Pell return directions")
	}
	pin := p.f.Pinned
	p.turn("reply:" + dockHomeGuide)
	check := func(stop string) {
		t.Helper()
		if p.v.ChoirRoof == 0 || p.v.ChoirRoof != p.f.Marks[choirRoof] {
			t.Fatal("lost slate destination", p.v.ChoirRoof)
		}
		if p.v.MillGuide == nil || p.v.MillGuide.Action != "use:"+stop || p.v.Guidance != "@mill" || p.f.Pinned != pin || len(p.f.path) != 0 {
			t.Fatal("lost home directions", stop, p.v.Guidance, p.f.Pinned, p.v.MillGuide)
		}
	}
	check(choirReturn)
	save("cage")
	trialCheckpoint(p, dir)
	check(choirReturn)
	pierChoice(p.campaign, choirReturn, ":home")
	check(coalHome)
	save("wagon")
	pierChoice(p.campaign, coalHome, ":back")
	check("salt_back")
	trialCheckpoint(p, dir)
	check("salt_back")
	p.visit("salt_back")
	check("sun_back")
	p.visit("sun_back")
	trialCheckpoint(p, dir)
	if !p.f.near(p.f.place("roads")) || p.f.Marks[millTrail] != 0 || !p.f.done("coal_roof") || p.f.Pinned != pin {
		t.Fatal("wrong homecoming", p.f.anchor(), p.f.Pinned)
	}
}
