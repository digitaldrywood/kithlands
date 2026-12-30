package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func coalGuide(p *pilgrimage, q questDef, site string, local bool) {
	p.t.Helper()
	for _, r := range p.v.Quests {
		if r.ID != q.ID {
			continue
		}
		if r.Action != "use:"+site || r.Local != local || r.Region != "Coal Orchard" {
			p.t.Fatalf("wrong %s journal %s %t %s wanted %s %t", q.ID, r.Action, r.Local, r.Region, site, local)
		}
		return
	}
	p.fail("no orchard quest " + q.ID)
}

func pilotCoal(p *pilgrimage, hunt bool, side, limit int) {
	c := p.campaign
	rescue := p.continuous && os.Getenv("KITHLANDS_FERRA") == "1"
	if rescue {
		side = 1
	}
	start, xp, kills, wipes := c.f.Elapsed, c.f.Progress.XP, c.kills, c.wipes
	d := c.f.secondToll.coal
	if !c.f.done(d.Jobs[0].Quest.ID) {
		coalGuide(p, d.Jobs[0].Quest, coalTram, false)
	}
	pierChoice(c, coalTram, ":out")
	p.checkpoint("Ash wagon")
	if c.f.skyReport().Place != "coal" {
		c.fail("wrong orchard sky")
	}
	for i, j := range d.Jobs[:limit] {
		q := j.Quest
		if c.f.done(q.ID) {
			continue
		}
		if c.v.Level < q.Level {
			c.fail("underlevel " + q.ID)
		}
		if i > 0 {
			p.bunk("coal_camp")
		}
		c.acceptQuest(q.ID)
		for n := 0; n < 2; n++ {
			s := c.f.coalStep(i, n)
			coalGuide(p, q, s.Site, true)
			if i == 1 && n == 1 && hunt {
				e := c.f.foe(coalClock)
				if e == nil {
					c.fail("no cinder clock")
				}
				stock := c.f.count(d.Prize)
				pickup := c.collectNearby
				c.collectNearby = false
				c.input(fieldCommand{Go: true, point: c.f.place(s.Site).point})
				for k := 0; k < 90 && e.dist(c.f.anchor()) > 12 && !c.v.Combat; k++ {
					c.turn("")
				}
				c.turn("engage:" + coalClock)
				for k := 0; k < 320 && c.wipes == wipes && c.f.progress(q) < 2; k++ {
					c.fight()
				}
				if c.wipes != wipes || c.f.progress(q) != 2 || c.f.count(d.Prize) != stock || e.LootID == "" {
					c.fail("missing clock ore")
				}
				c.turn("approach-loot:" + e.LootID)
				for k := 0; k < 75 && c.f.lootWalk != nil; k++ {
					c.turn("")
				}
				c.turn("loot:" + e.LootID + ":all")
				if c.f.count(d.Prize) <= stock {
					c.fail("failed to loot clock")
				}
				c.collectNearby = pickup
				break
			}
			choice := s.Correct
			if i == 1 && n == 0 && (hunt || !p.continuous) {
				choice = 1
			}
			if i == 2 && n == 0 {
				choice = side - 1
				if rescue {
					c.visit(s.Site)
					saveFerra(c, "fork")
				}
			}
			if rescue && i == 2 && n == 1 {
				pierChoice(c, s.Site, ":1:1")
				c.turn("engage:" + coalHound)
				for range 280 {
					if c.f.Marks[coalPicker] != 1 || c.f.coalRemaining() == 0 || c.wipes != wipes {
						break
					}
					if c.v.Combat {
						c.fight()
					} else {
						c.turn("")
					}
				}
				c.visit(s.Site)
				if c.f.Marks[coalPicker] != 2 {
					c.fail("missing picker")
				}
				replyPier(c, s.Site, ":1:0")
				if c.f.Marks[coalPicker] != 2 || c.f.progress(q) != 2 {
					c.fail("lost Ferra")
				}
				continue
			}
			if i == 0 && n == 0 && !p.continuous {
				pierChoice(c, s.Site, ":0:1")
				if c.f.progress(q) != 0 {
					c.fail("wrong wind accepted")
				}
			}
			pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, choice))
			if i == 1 && n == 0 && !hunt && !p.continuous {
				pierChoice(c, s.Site, ":1:0")
			}
			if n == 0 {
				p.checkpoint("Orchard crossing")
			}
			if c.wipes != wipes || c.f.progress(q) != n+1 {
				c.fail("stuck at " + s.Site)
			}
		}
		coalGuide(p, q, q.NPC, true)
		c.visit(q.NPC)
		c.claim(q.ID)
		p.checkpoint(q.Name)
	}
	if limit == 3 && c.f.Marks[coalFirst] != side {
		c.fail("lost burn line")
	}
	pierChoice(c, coalHome, ":back")
	if !c.f.near(c.f.place(coalTram)) || c.f.skyReport().Place != "reach" {
		c.fail("lost wagon")
	}
	c.t.Logf("Coal arrival hunt %t side %d %.1fs XP %d to %d kills %d min HP %d%% downs %d", hunt, side, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.low, c.downs)
}

func TestCoalArrival(t *testing.T) {
	for _, r := range []struct {
		party           bool
		side, limit, xp int
	}{{false, 1, 3, 4708}, {true, 2, 3, 5647}, {false, 2, 2, 3920}} {
		t.Run(fmt.Sprintf("%t-%d", r.party, r.limit), func(t *testing.T) {
			mk := fresh
			if r.party {
				mk = marchingTrio
			}
			f := mk(t)
			f.openSchool()
			f.awardXP(r.xp - f.Progress.XP)
			f.rest(&f.Progress)
			f.warpInFormation(f.place("salt_clerk").point)
			if r.limit == 2 {
				f.questItem("done:"+diveFinal, 1)
				f.questItem(diveRuling, 2)
			} else {
				f.questItem("done:salt_wages", 1)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "wagon.json")}
			pilotCoal(p, r.party, r.side, r.limit)
		})
	}
}

func checkCoalClock(t *testing.T, f *fieldSession, task string, seconds int) {
	t.Helper()
	if got, want := f.coalStep(2, 1).Task, fmt.Sprintf("%d s left · %s", seconds, task); got != want {
		t.Fatalf("tracked objective %q, want %q", got, want)
	}
}

func TestCoalTurn(t *testing.T) {
	for _, side := range []int{0, 1} {
		f := fresh(t)
		f.openSchool()
		f.awardXP(f.rules.Levels[14] - f.Progress.XP)
		f.rest(&f.Progress)
		for _, id := range []string{"done:" + diveFinal, diveRuling, "done:coal_wind", "done:coal_flue"} {
			f.questItem(id, 1)
		}
		j := f.secondToll.coal.Jobs[2]
		f.questItem("accepted:"+j.Quest.ID, 1)
		f.Pinned = j.Quest.ID
		start := f.place(j.Steps[0].Site)
		f.warpInFormation(start.point)
		use(t, f, start.ID)
		f.reply(fmt.Sprintf("reply:toll:%s:0:%d", start.ID, side))
		site := f.place(f.coalStep(2, 1).Site)
		if root := os.Getenv("KITHLANDS_TURN_SAVES"); root != "" {
			if err := f.writeSave(filepath.Join(root, fmt.Sprintf("ditch-%d.json", side)), os.Link); err != nil {
				t.Fatal(err)
			}
		}
		v := f.frame(true)
		t.Logf("from %v to %v guidance %s turn %v path %v", f.anchor(), site.point, v.Guidance, v.GuideTurn, f.mesh.route(f.anchor(), site.point))
		if v.GuideTurn == nil || v.GuideTurn.Site != site.ID || len(f.path) > 0 {
			t.Fatal("missing turn or automatic movement")
		}
		v.HideObjective = true
		if f.nextTurn(&v) != nil {
			t.Fatal("hidden route")
		}
		if v.GuideTurn.X != start.X || v.GuideTurn.Z != site.Z {
			t.Fatal("expected a turn onto the firebreak")
		}
		for i := 0; i < 130 && !f.near(site); i++ {
			goal := site.point
			if turn := f.frame(false).GuideTurn; turn != nil {
				goal = turn.point
			}
			at := f.anchor()
			if !f.mesh.clear(at, goal) || at.dist(goal) < .01 {
				t.Fatal("blocked turn", goal)
			}
			f.direction = at.toward(goal, 1).sub(at)
			f.walkLeader(.1)
			if at == f.anchor() {
				t.Fatal("stalled at", at)
			}
		}
		if root := os.Getenv("KITHLANDS_TURN_SAVES"); root != "" {
			f.direction = point{}
			if err := f.writeSave(filepath.Join(root, fmt.Sprintf("brake-%d.json", side)), os.Link); err != nil {
				t.Fatal(err)
			}
		}
		if !f.near(site) || f.frame(false).GuideTurn != nil || len(f.path) != 0 {
			t.Fatal("failed to walk to brake", f.anchor())
		}
	}
}

func TestCoalEmber(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.coal
	if f.coalPass() >= 0 {
		t.Fatal("missing ledger requirement")
	}
	f.questItem("done:"+diveFinal, 1)
	f.questItem(diveRuling, 1)
	f.questItem("done:coal_wind", 1)
	f.questItem("done:coal_flue", 1)
	j := d.Jobs[2]
	f.questItem("accepted:"+j.Quest.ID, 1)
	act := func(site, key string) {
		f.warp(f.place(site).point)
		use(t, f, site)
		f.reply("reply:toll:" + site + ":" + key)
	}
	f.Pinned = j.Quest.ID
	opening := f.coalStep(2, 0)
	act(j.Steps[0].Site, "0:0")
	if f.Progress.Message != d.Carry {
		t.Fatal("missing road guidance", f.Progress.Message)
	}
	checkCoalClock(t, f, j.Steps[1].Task, d.Seconds)
	f.Elapsed += 7
	checkCoalClock(t, f, j.Steps[1].Task, d.Seconds-7)
	f.Elapsed += float64(d.Seconds - 7)
	f = reloadOrders(t, f)
	act(j.Steps[1].Site, "1:0")
	if f.progress(j.Quest) != 1 || f.Marks[coalFirst] != 0 || f.coalStep(2, 1).Site != j.Steps[0].Site {
		t.Fatal("cold ember credited")
	}
	if root := os.Getenv("KITHLANDS_TURN_SAVES"); root != "" {
		if err := f.writeSave(filepath.Join(root, "retry.json"), os.Link); err != nil {
			t.Fatal(err)
		}
	}
	retry := f.coalStep(2, 1)
	if retry.Line != d.Picker.Lead || retry.Task != d.Starter || retry.Choices[0] != d.Picker.West || retry.Choices[1] != opening.Choices[1] || f.Pinned != j.Quest.ID {
		t.Fatalf("lost rescue after expiry and reload: %+v, pin %q", retry, f.Pinned)
	}
	act(j.Steps[0].Site, "1:0")
	f = reloadOrders(t, f)
	if west := f.coalStep(2, 1); west.Site != j.Steps[1].Site || len(west.Choices) != 2 || west.Choices[1] != d.Picker.Accept || f.Pinned != j.Quest.ID {
		t.Fatalf("lost west choice on retry: %+v, pin %q", west, f.Pinned)
	}
	f.Elapsed += float64(d.Seconds)
	act(j.Steps[0].Site, "1:1")
	if f.Progress.Message != d.Carry {
		t.Fatal("missing retry guidance", f.Progress.Message)
	}
	checkCoalClock(t, f, j.Alternate.Task, d.Seconds)
	old := f.count(d.Gifts[1])
	act(j.Alternate.Site, "1:0")
	f.reply("reply:toll:" + j.Alternate.Site + ":1:0")
	if f.progress(j.Quest) != 2 || f.Marks[coalFirst] != 2 || f.count(d.Gifts[1]) != old+1 {
		t.Fatal("wrong replacement ember")
	}
}

func TestCoalBrakeReading(t *testing.T) {
	for _, side := range []int{0, 1} {
		t.Run([]string{"roots", "kiln"}[side], func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			f.rest(&f.Progress)
			d := f.secondToll.coal
			j := d.Jobs[2]
			for _, id := range []string{diveFinal, "coal_wind", "coal_flue"} {
				f.questItem("done:"+id, 1)
			}
			f.questItem("accepted:"+j.Quest.ID, 1)
			cradle := j.Steps[0].Site
			f.warp(f.place(cradle).point)
			use(t, f, cradle)
			f.reply(fmt.Sprintf("reply:toll:%s:0:%d", cradle, side))
			tick := func(seconds int) {
				for range seconds * 60 {
					f.fight(1. / 60)
				}
			}
			tick(5)
			brake := f.coalStep(2, 1).Site
			f.warp(f.place(brake).point)
			read := func(want int) *councilCard {
				t.Helper()
				use(t, f, brake)
				c := f.conversation()
				if c == nil || c.Dismiss == "" {
					t.Fatal("missing brake dialogue")
				}
				tick(d.Seconds + 2)
				if f.coalRemaining() != want {
					t.Fatalf("reading changed remaining time to %d, want %d", f.coalRemaining(), want)
				}
				return c
			}
			card := read(d.Seconds - 5)
			f.reply("reply:" + card.Dismiss)
			tick(3)
			read(d.Seconds - 8)
			f = reloadOrders(t, f)
			tick(1)
			card = read(d.Seconds - 9)
			if side == 1 {
				f.reply("reply:" + card.Replies[0].ID)
				if f.progress(j.Quest) != 2 || f.coalRemaining() != 0 {
					t.Fatal("kiln stayed open")
				}
				return
			}
			f.reply("reply:" + card.Replies[1].ID)
			use(t, f, brake)
			tick(3)
			if f.coalRemaining() != d.Picker.Seconds-3 {
				t.Fatal("reopening the brake banked time during the hunt")
			}
			f.coalDrop(f.foe(coalHound), &lootPile{})
			card = read(d.Picker.Seconds - 3)
			f.reply("reply:" + card.Dismiss)
			tick(d.Picker.Seconds)
			f.reply("reply:" + card.Replies[0].ID)
			if f.progress(j.Quest) != 1 || f.coalRemaining() != 0 {
				t.Fatal("stale rescue claim after expiry")
			}
		})
	}
}

func TestCoalPicker(t *testing.T) {
	for _, mode := range []string{"rescue", "skip", "late", "late return", "decline"} {
		t.Run(mode, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			f.rest(&f.Progress)
			d := f.secondToll.coal
			j := d.Jobs[2]
			root := j.Steps[1].Site
			for _, id := range []string{"salt_wages", "coal_wind", "coal_flue"} {
				f.questItem("done:"+id, 1)
			}
			f.questItem("accepted:"+j.Quest.ID, 1)
			act := func(site, key string) {
				f.warp(f.place(site).point)
				use(t, f, site)
				f.reply("reply:toll:" + site + ":" + key)
			}
			act(j.Steps[0].Site, "0:0")
			f = reloadOrders(t, f)
			before := f.count(d.Gifts[0])
			f.coalDrop(f.foe(coalHound), &lootPile{})
			if f.Marks[coalPicker] != 0 || f.coalRemaining() != d.Seconds || len(f.coalStep(2, 1).Choices) != 2 {
				t.Fatalf("west offer picker=%d remaining=%d progress=%d choices=%v message=%s", f.Marks[coalPicker], f.coalRemaining(), f.progress(j.Quest), f.coalStep(2, 1).Choices, f.Progress.Message)
			}
			if mode != "skip" {
				act(root, "1:1")
				if f.Marks[coalPicker] != 1 || f.coalRemaining() != d.Picker.Seconds || f.progress(j.Quest) != 1 {
					t.Fatal("missing rescue choice", f.Marks[coalPicker], f.coalRemaining(), f.progress(j.Quest), f.Progress.Message)
				}
				if f.Progress.Message != d.Picker.Hunt {
					t.Fatal("missing rescue guidance", f.Progress.Message)
				}
				f = reloadOrders(t, f)
				f.Elapsed += 3
				checkCoalClock(t, f, d.Picker.Hunt, d.Picker.Seconds-3)
				deadline := f.Marks[coalEmber]
				act(root, "1:1")
				if f.Marks[coalEmber] != deadline || f.progress(j.Quest) != 1 {
					t.Fatal("replayed rescue choice")
				}
				if mode == "late" {
					f.Elapsed += float64(d.Picker.Seconds)
				}
				if mode != "decline" {
					f.coalDrop(f.foe(coalClock), &lootPile{})
					if f.Marks[coalPicker] != 1 {
						t.Fatal("wrong kill")
					}
					f.coalDrop(f.foe(coalHound), &lootPile{})
					if mode != "late" {
						checkCoalClock(t, f, d.Picker.Back, d.Picker.Seconds-3)
					}
					if mode == "late return" {
						f.Elapsed += float64(d.Picker.Seconds)
					}
					f = reloadOrders(t, f)
				}
			}
			act(root, "1:0")
			f = reloadOrders(t, f)
			act(root, "1:0")
			want := 1
			if mode == "rescue" {
				want = 2
			}
			if f.progress(j.Quest) != 2 || f.Marks[coalFirst] != 1 || f.coalRemaining() != 0 || f.count(d.Gifts[0]) != before+want || (f.Marks[coalPicker] == 2) != (want == 2) {
				t.Fatal("wrong rescue outcome", f.progress(j.Quest), f.Marks[coalPicker], f.count(d.Gifts[0])-before)
			}
		})
	}
}

func TestOrchardHandoff(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	d := &f.secondToll.coal
	f.warpInFormation(f.place(coalHome).point)
	for _, pair := range [][2]questDef{
		{d.Jobs[7].Quest, d.Yard.Jobs[0].Quest},
		{d.Yard.Jobs[3].Quest, d.Sounding.Jobs[0].Quest},
		{d.Sounding.Jobs[3].Quest, d.Choir.Jobs[0].Quest},
		{d.Choir.Jobs[2].Quest, d.Choir.Jobs[4].Quest},
	} {
		prev, next := pair[0], pair[1]
		f.questItem("done:"+prev.ID, 1)
		f.Recent = []questPayout{{Name: prev.Name}}
		other := d.Meadow.Jobs[0].Quest.ID
		v := fieldFrame{Guidance: other}
		v.Level = 20
		v.Quests = []journalEntry{{ID: other, Offer: true}, {ID: next.ID, Offer: true}, {ID: d.Choir.Jobs[3].Quest.ID, Offer: true}}
		v.Pinned = other
		f.orchardHandoff(&v)
		if v.Guidance != other {
			t.Fatal("replaced pinned quest", prev.ID)
		}
		v.Pinned = ""
		v.Quests[0].Offer = false
		f.orchardHandoff(&v)
		if v.Guidance != other {
			t.Fatal("replaced active quest", prev.ID)
		}
		v.Quests[0].Offer = true
		f.orchardHandoff(&v)
		if v.Guidance != next.ID || f.Marks["accepted:"+next.ID] != 0 {
			t.Fatal("expected an offer after", prev.ID, next.ID, v.Guidance)
		}
	}
}
