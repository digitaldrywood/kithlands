package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestEarnedCisternLadder(t *testing.T) {
	src := os.Getenv("KITHLANDS_IRONBOUND_HAVEN")
	if src == "" {
		t.Skip("requires iron-haven.json from TestEarnedIronboundShelf")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillFrom(t, dir, src, "chain")
	c := p.campaign
	if !c.f.done(shelfHaven) || !c.f.completedOrigin("kest") || c.f.heroLevel("kest") != 20 || !c.f.done("coal_roof") || c.f.done(cisternQuest) {
		c.fail("expected earned Kest and a rescued roof wagon")
	}
	if !c.f.done("widow_drum_kest") {
		recallDrillPilot(c)
		c.turn("class:kest:anchor")
		c.turn("class:alden:chain")
		c.turn("swap:alden")
		c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: "kest", Switch: "auto"}})
		c.visit("camp")
		if c.f.Lineup[c.f.Leader] != "kest" || !c.f.signatures() || !c.f.allAutomatic() {
			c.fail("expected Ironbound with Auto companions")
		}
		pilotCapstan(c)
		trialCheckpoint(p, dir)
		save("trained")
	}
	if !c.f.inChoir(c.f.anchor()) {
		p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
		pierChoice(c, coalTram, ":out")
		pierChoice(c, choirHoist, ":sink")
		trialCheckpoint(p, dir)
		save("approach")
	}
	pilotAshCistern(t, dir, c.f, "kest", true)
}

func pilotCisternLadder(p *pilgrimage, dir string, d *ashCistern, save func(string)) {
	c := p.campaign
	sled := d.Steps[3].Site
	side := c.f.shoalIndex(choirRoof)
	q := c.f.cisternBook(nil)[0]
	if q.To != q.NPC || !c.utilityRow(q.ID).Ready || !strings.Contains(q.Description, d.Ladder.Lead) || len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != sled {
		c.fail("lost directions to Pell or the rig")
	}
	xp, gold := c.f.Progress.XP, c.f.Gold
	pierChoice(c, sled, fmt.Sprintf(":cistern:ladder:%d", 1-side))
	trialCheckpoint(p, dir)
	if c.v.Cistern.Ladder || c.f.Marks[choirSlip] != 1 {
		c.fail("wrong ladder length")
	}
	save("rig")
	control, _ := earnedDrillFrom(c.t, dir, p.path, "walk")
	start := c.f.Elapsed
	control.visit(q.NPC)
	walk := control.f.Elapsed - start
	pierChoice(c, sled, fmt.Sprintf(":cistern:ladder:%d", side))
	trialCheckpoint(p, dir)
	if !c.v.Cistern.Ladder || c.f.Marks[choirSlip] != 0 || !strings.Contains(c.f.cisternBook(nil)[0].Coda, d.Ladder.Open) {
		c.fail("lost ladder after reload")
	}
	save("ladder")
	pierChoice(c, sled, ":cistern:ladder:climb")
	if !c.f.near(c.f.place(d.Ladder.Landing)) || c.f.Progress.XP != xp || c.f.Gold != gold {
		c.fail("failed return to roof wagon")
	}
	save("arrived")
	c.visit(q.NPC)
	climb := c.f.Elapsed - start
	c.t.Logf("Ash Cistern return on foot %.1fs, with rig and climb %.1fs", walk, climb)
	if climb >= walk {
		c.fail("ladder slower than walking")
	}
}

func pilotLadderReturn(p *pilgrimage, dir string, d *ashCistern, save func(string)) {
	c := p.campaign
	lead := c.f.roleIndex(striker)
	c.input(fieldCommand{Leader: &lead})
	if c.f.Lineup[c.f.Leader] == "kest" {
		c.fail("lost handoff")
	}
	xp, gold := c.f.Progress.XP, c.f.Gold
	pierChoice(c, d.Ladder.Landing, ":cistern:ladder:climb")
	trialCheckpoint(p, dir)
	sled := d.Steps[3].Site
	if !c.f.near(c.f.place(sled)) || !c.v.Cistern.Ladder {
		c.fail("lost descent")
	}
	save("return")
	pierChoice(c, sled, ":cistern:ladder:climb")
	if !c.f.near(c.f.place(d.Ladder.Landing)) || c.f.Progress.XP != xp || c.f.Gold != gold || c.f.Marks[cisternSupply] != 2 || c.f.Marks[choirLadder] != 1 {
		c.fail("repeat climb changed rescue")
	}
}

func TestCisternLadder(t *testing.T) {
	f, _, _ := trialMaster(t, "fenn", "anchor", tank)
	d := f.secondToll.coal.Choir.cistern
	sled := d.Steps[3].Site
	f.warpInFormation(f.place(sled).point)
	f.questItem("done:coal_roof", 1)
	f.questItem("accepted:"+cisternQuest, 1)
	f.questItem(choirRoof, 1)
	f.questItem(d.Quest.Event, 3)
	if f.canRigCistern(d) {
		t.Fatal("untrained")
	}
	f.questItem("done:widow_drum_fenn", 1)
	if !f.canRigCistern(d) {
		t.Fatal("lost Fenn's lesson")
	}
	f.cisternReply(sled, "cistern:ladder:0")
	if f.Marks[choirLadder] > 0 || f.cisternLadderAccess(d, sled) != "" {
		t.Fatal("early access")
	}
	f.questItem(d.Quest.Event, 1)
	f.questItem("done:"+cisternQuest, 1)
	delete(f.Marks, "accepted:"+cisternQuest)
	if !strings.Contains(f.cisternBook(nil)[0].Coda, d.Ladder.Lead) {
		t.Fatal("missing directions on paid save")
	}
	f.Foes[0].Chasing = true
	f.cisternReply(sled, "cistern:ladder:0")
	f.Foes[0].Chasing = false
	f.cisternReply(sled, "cistern:ladder:climb")
	if f.Marks[choirLadder] > 0 || f.Marks[choirSlip] > 0 || !f.near(f.place(sled)) {
		t.Fatal("bypassed rig")
	}
	f.cisternReply(sled, "cistern:ladder:0")
	if f.Marks[choirLadder] != 1 {
		t.Fatal("lost access on paid save")
	}
	f.cisternReply(sled, "cistern:ladder:0")
	f.Foes[0].Chasing = true
	f.cisternReply(sled, "cistern:ladder:climb")
	f.Foes[0].Chasing = false
	if !f.near(f.place(sled)) || f.Marks[choirLadder] != 1 {
		t.Fatal("escaped combat or repeated rig")
	}
	f.warpInFormation(f.place(d.Quest.NPC).point)
	f.cisternReply(sled, "cistern:ladder:climb")
	if !f.near(f.place(d.Quest.NPC)) {
		t.Fatal("remote climb")
	}
}
