package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func walkShore(c *campaign, route []point) {
	c.t.Helper()
	for _, dest := range route {
		c.input(fieldCommand{Go: true, point: dest})
		for range 500 {
			if c.v.Combat {
				c.fight()
			} else if c.f.anchor().dist(dest) < .2 {
				break
			} else if len(c.f.path) == 0 {
				c.input(fieldCommand{Go: true, point: dest})
			} else {
				c.tick("")
			}
		}
		if c.f.anchor().dist(dest) >= .2 {
			c.fail("unreachable solo approach")
		}
	}
}

func checkSoloShore(t *testing.T, path string) {
	t.Helper()
	c := ferryCheckpoint(t, path)
	lead := c.v.FerryLeads["passage_roosts"]
	if lead.BankRoute == nil || len(lead.BankRoute.Via) < 3 || lead.ID != "ferry_roost" {
		c.fail("missing solo approach at Wheelhouse Landing")
	}
	c.dodgeWarnings = true
	via := lead.BankRoute.Via
	if dir := os.Getenv("KITHLANDS_FERRY_FIXTURES"); dir != "" {
		scout := ferryCheckpoint(t, path)
		start := scout.f.anchor()
		walkShore(scout, via[:3])
		walkShore(scout, []point{via[1], via[0], start})
		if scout.downs > 0 || scout.v.FerryLeads["passage_roosts"].BankRoute == nil || !scout.f.near(scout.f.place("weir_boat")) {
			scout.fail("lost ferry lead while exploring the river")
		}
		if err := scout.f.save(filepath.Join(dir, "shore.json")); err != nil {
			t.Fatal(err)
		}
	}
	walkShore(c, via)
	for range 460 {
		if c.v.Combat {
			c.fight()
		} else {
			c.tick("")
		}
	}
	lead = c.v.FerryLeads["passage_roosts"]
	if lead.ID != "briar_roost" || lead.BankRoute != nil || c.downs > 0 || c.kills != 2 {
		c.fail("shore should isolate both bats and retire the approach")
	}
	for _, q := range c.f.questBook {
		if q.ID == "passage_roosts" {
			c.followPatrol(q)
		}
	}
	t.Logf("Shore hunt low=%d downs=%d encounters=%d", c.low, c.downs, c.encounters)
	if c.downs > 0 {
		c.fail("solo shore route failed")
	}
}

func TestSoloFerryJourney(t *testing.T) {
	f, path := pilgrimWorld(t, 2048, "alden")
	p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true}, path: path}
	p.turn("guide:seen")
	p.recruit("alden")
	const id = "passage_roosts"
	checkpoint := func(stage, title string) {
		t.Helper()
		p.checkpoint(stage)
		if dir := os.Getenv("KITHLANDS_FERRY_FIXTURES"); dir != "" {
			if err := os.Link(path, filepath.Join(dir, stage+".json")); err != nil {
				t.Fatal(err)
			}
		}
		lead, locked := p.v.FerryLeads[id]
		if title == "" {
			if locked || len(p.v.OpenFerries) != 2 {
				p.fail("missing ferry after turn-in")
			}
		} else if stage == "hunt" {
			if !locked || lead.ID != "ferry_roost" && lead.ID != "briar_roost" || len(p.v.OpenFerries) != 0 {
				p.fail("missing active ferry hunt")
			}
		} else if !locked || lead.ID != "farmer" || lead.Preview != title || len(p.v.OpenFerries) != 0 {
			t.Fatalf("wrong ferry lead at %s: %+v", stage, lead)
		}
	}
	p.approachQuest("use:weir_boat")
	p.turn("use:weir_boat")
	checkpoint("closed", "Cloth for the ferryman")
	p.patrolQuests("letter")
	p.acceptQuest("cloth")
	p.route("market", "buy:flax", "buy:flax", "bench", "make:quest_cloth", "quest:cloth")
	checkpoint("patched", "A roof for the crossing")
	p.approachQuest("use:weir_boat")
	checkpoint("stitched", "A roof for the crossing")
	p.patrolQuests("watch")
	p.acceptQuest(id)
	p.approachQuest("use:weir_boat")
	checkpoint("hunt", "A roof for the crossing")
	checkSoloShore(t, path)
	p.prepared = true
	p.refit()
	for _, q := range p.f.questBook {
		if q.ID == id {
			p.followPatrol(q)
		}
	}
	if p.wipes > 2 || p.f.Elapsed-p.previous > 180 {
		p.fail("solo ferry hunt exceeded two recoveries or three minutes")
	}
	checkpoint("return", "A roof for the crossing")
	p.claim(id)
	p.approachQuest("use:weir_boat")
	checkpoint("open", "")
	for _, from := range []string{"weir_boat", "sedge_boat"} {
		gold, xp := p.f.Gold, p.f.Progress.XP
		p.turn("use:" + from)
		if p.f.anchor() != p.f.place(p.f.place(from).Destination).point || p.f.Gold != gold || p.f.Progress.XP != xp {
			p.fail("failed crossing from " + from)
		}
		checkpoint(from, "")
	}
}

func TestFerryPassage(t *testing.T) {
	const id = "passage_roosts"
	f := fresh(t)
	var q questDef
	for _, entry := range f.questBook {
		if entry.ID == id {
			q = entry
			break
		}
	}
	if q.NPC != "farmer" || q.After != "cloth" || q.Level != 4 || q.Goal != 4 || len(q.Patrols) != 2 || !slices.Contains(q.Patrols, "ferry") || !slices.Contains(q.Patrols, "shade") {
		t.Fatalf("wrong ferry quest: %+v", q)
	}
	farmer := f.place(q.NPC)
	weir, sedge := f.place("weir_boat"), f.place("sedge_boat")
	if weir.ID == "" || sedge.ID == "" || weir.point == sedge.point {
		t.Fatal("missing ferry landings")
	}
	board := func(from, want fieldSite) {
		t.Helper()
		gold, xp := f.Gold, f.Progress.XP
		v := pulse(f, fieldCommand{Action: "use:" + from.ID})
		for _, landing := range []string{weir.ID, sedge.ID} {
			if slices.Contains(v.OpenFerries, landing) != f.done(id) {
				t.Fatalf("wrong ferry availability for %s: %v", landing, v.OpenFerries)
			}
		}
		if f.anchor() != want.point || len(v.Path) != 0 || len(f.path) != 0 || f.pending != "" || f.Gold != gold || f.Progress.XP != xp {
			t.Fatalf("using %s expected %s without payment or path, got %v, pending %q, combat %t: %s", from.ID, want.ID, f.anchor(), f.pending, v.Combat, v.Message)
		}
	}
	f.warp(farmer.point)
	if f.questAction("quest:accept:"+id) || !f.questAction("quest:accept:cloth") {
		t.Fatal("wrong offer before cloth")
	}
	if lead := f.ferryLead(id); lead.ID != "farm" {
		t.Fatalf("expected flax fields, got %+v", lead)
	}
	f.give("flax", 2)
	if lead := f.ferryLead(id); lead.ID != "bench" {
		t.Fatalf("expected workbench, got %+v", lead)
	}
	weavePatch(t, f)
	if !f.questAction("quest:cloth") {
		t.Fatal("cloth turn-in failed")
	}
	f.questKill(f.foe("ferry"))
	f.questKill(f.foe("shade"))
	talk := func(status string) {
		t.Helper()
		card := pulse(f, fieldCommand{Action: "talk:" + id}).Council
		if card == nil || card.Selected != id || card.Errand == nil || card.Errand.Status != status || card.Errand.Level != 4 || card.Errand.Item != "Free river ferry" {
			t.Fatalf("expected %s from farmer, got %+v", status, card)
		}
	}
	talk("offer")
	if f.Marks["accepted:"+id] != 0 {
		t.Fatal("preview accepted quest")
	}
	pulse(f, fieldCommand{Action: "reply:accept:" + id})
	if f.hostStatus(q) != "active" || f.progress(q) != 0 || f.anchor() != farmer.point || len(f.path) != 0 || f.pending != "" {
		t.Fatal("acceptance moved the party or counted earlier kills")
	}
	for _, step := range []struct {
		enemy string
		count int
	}{{"mill_bat", 0}, {"ferry", 1}, {"ferry", 2}, {"ferry", 2}, {"shade", 3}, {"shade", 4}} {
		if f.questAction("quest:" + id) {
			t.Fatal("premature reward")
		}
		f.questKill(f.foe(step.enemy))
		lead := f.ferryLead(id)
		if step.count < 2 && lead.ID != q.To && lead.ID != q.Alternate ||
			step.count >= 2 && step.count < 4 && lead.ID != q.Alternate ||
			step.count == 4 && lead.ID != q.NPC {
			t.Fatalf("wrong lead after %d kills: %+v", step.count, lead)
		}
		if got := f.progress(q); got != step.count {
			t.Fatalf("after %s got %d kills, want %d", step.enemy, got, step.count)
		}
	}
	f.warp(weir.point)
	board(weir, weir)
	if f.questAction("quest:" + id) {
		t.Fatal("remote turn-in")
	}
	file := filepath.Join(t.TempDir(), "ferry.json")
	reload := func() {
		t.Helper()
		if err := f.save(file); err != nil {
			t.Fatal(err)
		}
		var err error
		f, err = testGame(t).newField(fieldShared, file)
		if err != nil {
			t.Fatal(err)
		}
	}
	reload()
	f.warp(farmer.point)
	talk("ready")
	gold, xp := f.Gold+q.Gold, f.Progress.XP+f.questXP(q.Level, q.XP)
	for range 2 {
		v := pulse(f, fieldCommand{Action: "reply:complete:" + id})
		if !f.done(id) || f.Recent[0].Loot != q.Benefit || f.Gold != gold || f.Progress.XP != xp || f.anchor() != farmer.point || len(v.Path) != 0 || f.pending != "" {
			t.Fatal("incorrect payment or automatic travel after completion", v.Message)
		}
	}
	reload()
	f.warp(weir.point)
	f.foe("mill_bat").Chasing = true
	board(weir, weir)
	f.foe("mill_bat").Chasing = false
	board(weir, sedge)
	board(sedge, weir)
	f.warp(farmer.point)
	board(weir, farmer)
}
