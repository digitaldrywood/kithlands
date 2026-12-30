package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChainWatch(t *testing.T) {
	dir := trialBandDir(t)
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	c := &campaign{t: t, f: f, walkQuests: true, dodgeWarnings: true, low: 100}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "chain.json"), trialDir: dir}
	trialCheckpoint(p, dir)
	f = c.f
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	f.questItem("done:"+diveFinal, 1)
	for i, j := range f.secondToll.shelf.Jobs[:havenRun] {
		if i <= 7 || i >= havenList {
			f.questItem("done:"+j.Quest.ID, 1)
		}
	}
	q := f.secondToll.shelf.Jobs[havenRun].Quest
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(shelfKey, 1)
	f.questItem(havenLoad, 1)
	first := f.havenStep(havenRun, 0).Site
	f.warpInFormation(f.place(first).point)
	f.setCount("ration", 0)
	card := f.pierCard(f.place(first))
	if card == nil || len(card.Replies) != 2 || !strings.Contains(card.Clue, f.secondToll.shelf.Haven.Watch.Short) {
		t.Fatal("missing free routes", card)
	}
	f.shelfReply(first, f.shelfToken(havenRun, 0)+"2")
	if f.progress(q) != 0 || f.Marks[scarfActive] != 0 {
		t.Fatal("free diversion")
	}
	f.setCount("ration", 1)
	trialCheckpoint(p, dir)
	pierChoice(c, first, ":24:0:1")
	trialCheckpoint(p, dir)
	f = c.f
	if f.Marks[scarfActive] != wirePair || f.progress(q) != 2 || f.foe(chainTender) == nil || f.foe(chainDog) == nil {
		t.Fatal("lost paired route")
	}
	f.shelfReply(scarfVane, f.shelfToken(havenRun, 2)+"0")
	if f.progress(q) != 2 {
		t.Fatal("signaled under fire")
	}
	pierChoice(c, first, ":slack")
	if f.Marks[scarfActive] != 0 || f.progress(q) != 1 || f.foe(chainTender) != nil || f.foe(chainDog) != nil {
		t.Fatal("missed retreat")
	}
	second := f.havenStep(havenRun, 1).Site
	f.shelfReply(second, f.shelfToken(havenRun, 1)+"0")
	if f.Marks[scarfActive] != dogBit || f.Marks[scarfRest] != 2 {
		t.Fatal("no separate watch")
	}
	f.chainDrop(chainDog)
	f.prepareSaltCeasefire()
	trialCheckpoint(p, dir)
	f = c.f
	if f.chainHint(havenRun, 2) != f.secondToll.shelf.Haven.Watch.Pause {
		t.Fatal("lost recovery window")
	}
	f.shelfReply(scarfVane, "draw")
	if f.Marks[scarfActive] != tenderBit || f.Marks[scarfRest] != 0 {
		t.Fatal("lost keeper")
	}
	f.chainDrop(chainTender)
	f.prepareSaltCeasefire()
	f.shelfReply(scarfVane, "draw")
	if f.Marks[scarfActive] != 0 {
		t.Fatal("repeat guard")
	}
	f.questItem(q.Event, -2)
	f.shelfReply(first, f.shelfToken(havenRun, 0)+"2")
	f.shelfReply(first, f.shelfToken(havenRun, 0)+"2")
	if f.count("ration") != 0 || f.progress(q) != 2 || f.Marks[scarfActive] != tenderBit || f.foe(chainDog) != nil {
		t.Fatal("incorrect bait")
	}
	f.chainDrop(chainTender)
	f.prepareSaltCeasefire()
	delete(f.Marks, scarfActive)
	trialCheckpoint(p, dir)
	f = c.f
	f.shelfReply(scarfVane, f.shelfToken(havenRun, 2)+"0")
	if f.progress(q) != 3 || f.shelfPass(scarfVane, "skiff") != havenBerth {
		t.Fatal("old crossing blocked")
	}
	f.questItem("done:"+q.ID, 1)
	if f.shelfPass(scarfVane, "skiff") != "" {
		t.Fatal("permanent temporary route")
	}
}

func TestEarnedChainChoices(t *testing.T) {
	root := os.Getenv("KITHLANDS_SHELF_BELL")
	if root == "" {
		t.Skip("requires TestShelfCampaign bell snapshots with a spare ration")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "active"} {
		plans := []int{2}
		if side == 1 {
			plans = append(plans, 0)
		}
		for _, wire := range plans {
			t.Run(fmt.Sprintf("%s-%d", name, wire), func(t *testing.T) {
				p, _ := earnedDrillFrom(t, dir, filepath.Join(root, "shelf-"+name+"-bell.json"), name)
				if !p.f.done(shelfBell) || p.f.done("shelf_manifest") || p.f.Progress.Size != 1+2*side {
					p.fail("expected earned Bell crew")
				}
				p.continuous = true
				p.pressure = &partyPressure{}
				stock := p.f.count("ration")
				pilotHavenRoute(p, dir, side, wire, wire == 2)
				kills := 3
				if wire == 2 {
					stock--
					kills--
				}
				if p.f.count("ration") != stock || p.wipes != 0 || !p.f.done(shelfHaven) || p.kills != kills {
					p.fail("incorrect watch outcome")
				}
				p.continuous = false
				trialCheckpoint(p, dir)
				t.Logf("%s wire %d low %d%%, %.1fs combat, %d downs, %d encounters", name, wire, p.low, float64(p.combat)*fieldPulse.Seconds(), p.downs, p.encounters)
			})
		}
	}
}
