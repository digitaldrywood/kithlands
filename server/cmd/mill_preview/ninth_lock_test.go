package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func partyAtLift(t *testing.T) *fieldSession {
	t.Helper()
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.Battles = 2
	f.Progress.Wins = 2
	f.Progress.BossWins = 1
	f.awardXP(f.rules.Levels[9])
	f.warp(f.place(lift).point)
	if _, ok := f.lockOption(f.place(lift)); ok {
		t.Fatal("lift open before queen")
	}
	f.questItem("kill:boss", 1)
	for i := range f.Foes {
		if f.Foes[i].ID == "drowned" {
			f.Foes[i].HP = 0
			f.Foes[i].Respawn = 600
		}
	}
	return f
}

func openLiftOffer(t *testing.T, f *fieldSession) {
	t.Helper()
	before, pin := f.anchor(), f.Pinned
	v := pulse(f, fieldCommand{Action: "use:" + lift})
	if f.Lock != nil || f.anchor() != before || f.Pinned != pin || len(v.Path) != 0 || v.Council == nil {
		t.Fatal("expected lift offer without movement or acceptance", v.Message)
	}
	offer, plan := v.Council.Errand, f.court.Dock
	if offer == nil || offer.Status != "offer" || offer.Level != plan.Level || offer.XP != f.questXP(plan.Level, plan.XP) || offer.Gold != plan.Gold || offer.Item == "" || offer.Icon == "" || offer.Goal != len(plan.Wards) || v.Council.Question != plan.Mission {
		t.Fatalf("incomplete rescue offer %+v", offer)
	}
	if !strings.Contains(offer.Bonus, f.hero(f.Lineup[f.Leader]).Name) || !strings.Contains(offer.Bonus, f.slotLabel(f.questPiece(lockQuest, "").Slot)) {
		t.Fatal("missing rescue gear fit", offer.Bonus)
	}
	for _, id := range []string{"lock:accept", "lock:decline"} {
		if !slices.ContainsFunc(v.Council.Replies, func(a answer) bool { return a.ID == id && a.Label != "" }) {
			t.Fatalf("missing %s in %+v", id, v.Council.Replies)
		}
	}
}

func acceptLiftOffer(t *testing.T, f *fieldSession) {
	t.Helper()
	openLiftOffer(t, f)
	before := f.anchor()
	v := pulse(f, fieldCommand{Action: "reply:lock:accept"})
	if f.Lock == nil || f.Lock.Phase != "assign" || f.anchor() != before || len(v.Path) != 0 || v.Council != nil {
		t.Fatal("accepting should leave the party at the lift", v.Message)
	}
	if !slices.ContainsFunc(v.Quests, func(q journalEntry) bool { return q.ID == lockQuest && !q.Offer && q.Action == "use:"+lift }) {
		t.Fatal("accepted rescue missing from active journal")
	}
}

func TestNinthLockOffer(t *testing.T) {
	f := partyAtLift(t)
	gate, pin := f.anchor(), f.Pinned
	accept := fieldCommand{Action: "reply:lock:accept"}
	pulse(f, accept)
	if f.Lock != nil || f.anchor() != gate {
		t.Fatal("accepted without opening the lift offer")
	}
	openLiftOffer(t, f)
	v := pulse(f, fieldCommand{Action: "reply:lock:decline"})
	if v.Council != nil || f.Lock != nil || f.Pinned != pin || f.anchor() != gate {
		t.Fatal("declining changed the rescue")
	}
	pulse(f, accept)
	if f.Lock != nil {
		t.Fatal("accepted a declined offer")
	}
	openLiftOffer(t, f)
	f.Members[f.Leader] = gate.add(point{X: 3})
	v = pulse(f, accept)
	if f.Lock != nil || v.Council != nil || f.Pinned != pin || len(v.Path) != 0 || f.inLock() {
		t.Fatal("accepted from outside interaction range")
	}
	f.warp(gate)
	acceptLiftOffer(t, f)
	run := f.Lock
	state := *run
	pulse(f, accept)
	if f.Lock != run || *run != state || f.anchor() != gate {
		t.Fatal("duplicate acceptance restarted or entered the rescue")
	}
	save := filepath.Join(t.TempDir(), "accepted.json")
	if err := f.save(save); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Lock == nil || *loaded.Lock != state || !loaded.near(loaded.place(lift)) {
		t.Fatal("lost accepted rescue before descent")
	}
	pulse(loaded, fieldCommand{Action: "use:" + lift})
	if !loaded.inLock() || loaded.Pinned != lockQuest {
		t.Fatal("could not enter accepted rescue directly after reload")
	}
}

func lockCampaign(t *testing.T) *campaign {
	t.Helper()
	f := partyAtLift(t)
	acceptLiftOffer(t, f)
	v := pulse(f, fieldCommand{Action: "use:" + lift})
	if f.Lock == nil || !f.inLock() {
		t.Fatalf("entry failed %v, %s", f.anchor(), f.Progress.Message)
	}
	return &campaign{t: t, f: f, v: v, low: 100}
}

func TestStewardLevy(t *testing.T) {
	for _, mode := range []string{"seal", "debt", "move", "guard", "interrupt", "automatic", "new notice", "reload", "aftershock", "low", "fallen", "wall"} {
		t.Run(mode, func(t *testing.T) {
			f := stewardParty(t)
			f.wakeLock("hound")
			i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == lockGuard+"captain" })
			e := &f.Foes[i]
			f.Target = e.ID
			f.Members = [3]point{e.add(point{1, 0}), e.add(point{-5, 0}), e.add(point{0, 5})}
			f.Mana = [3]float64{40, 60, 90}
			e.Timer, e.Phase, e.Hits, e.HP = 0, 0, 1, e.MaxHP/2
			mark, label := f.Members[healer], "levy_interest"
			switch mode {
			case "seal":
				e.HP, mark, label = e.MaxHP, f.Members[tank], "levy_seal"
			case "debt", "low":
				e.HP, mark, label = e.MaxHP/5, e.point, "levy_debt"
				if mode == "low" {
					f.Mana[tank] = 3
				}
			case "aftershock":
				f.Members[striker] = mark
			case "fallen":
				f.Progress.HP[healer] = 0
				mark = f.Members[striker]
			case "wall":
				f.Members[healer] = f.place("vault_seal").point
				mark = f.Members[striker]
			}
			f.advanceFoe(i, .01)
			if !liveBlast(e) || (point{e.AOEX, e.AOEZ}) != mark {
				t.Fatal("incorrect mark", e, f.Progress.Message)
			}
			switch mode {
			case "interrupt", "automatic", "new notice":
				want := f.tacticSkill("interrupt").Name
				if mode == "interrupt" {
					f.cast("interrupt")
				} else {
					f.handoff(healer)
					e.Remaining = 1
					want = "Interrupted • " + e.Cast
					if mode == "new notice" {
						want = "Another warning"
						f.Progress.Message = want
					}
					f.assist(combatStep, e)
				}
				if liveBlast(e) || e.Stun <= 0 || f.Progress.Message != want {
					t.Fatal("Daze failed", f.Progress.Message)
				}
				f.advanceFoe(i, .05)
				if f.Mana[healer] != 90 {
					t.Fatal("interrupted cast drained mana")
				}
				return
			case "guard":
				f.Shield = 3
			case "move":
				f.Members[healer] = e.add(point{0, -4})
			case "reload":
				f.transferLeadership(healer)
				e.HP = e.MaxHP / 5
				f = reloadOrders(t, f)
				e = &f.Foes[i]
				if (point{e.AOEX, e.AOEZ}) != mark {
					t.Fatal("reload moved mark")
				}
			}
			want := f.Mana
			switch mode {
			case "debt":
				want[tank] -= 6
			case "low":
				want[tank] = 0
			case "fallen", "wall":
				want[striker] -= 8
			case "reload":
				want[healer] -= 8
			case "aftershock":
				want[healer] -= 8
				want[striker] -= 8
			}
			f.advanceFoe(i, e.Remaining)
			if f.Mana != want || !slices.ContainsFunc(f.events, func(v fieldEvent) bool { return v.Kind == "rupture" && v.Label == label }) {
				t.Fatalf("got %v want %v for %s, %v", f.Mana, want, label, f.events)
			}
			if mode == "aftershock" {
				if !e.Aftershock {
					t.Fatal("expected second warning")
				}
				f.advanceFoe(i, e.Remaining)
				if f.Mana != want {
					t.Fatal("aftershock collected twice")
				}
			}
		})
	}
}

func TestNinthLockVanguard(t *testing.T) {
	f := lockCampaign(t).f
	f.Lock = &lockRun{Phase: "steward", Leg: 3, Captains: f.Lineup}
	f.warp(f.court.Dock.Base.point)
	for _, id := range []string{"captain", "scribe", "hound"} {
		f.wakeLock(id)
	}
	pulse(f, fieldCommand{Go: true, point: f.place(steward).point})
	waitFor(t, f, func() bool { return f.Target != "" })
	if f.Target != "lock_hound" {
		t.Fatal("expected the hound to intercept the party", f.Target)
	}
	for _, id := range []string{"lock_captain", "lock_scribe", "lock_hound"} {
		i := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == id })
		if e := f.foe(id); e == nil || e.Level != f.court.Dock.Level || i < 0 || f.world.Patrols[i].Group != "lock_last" {
			t.Fatal("missing fixed-level defender", id)
		}
	}
	pulse(f, fieldCommand{Target: "lock_captain"})
	if v := pulse(f, fieldCommand{}); v.Target != "lock_captain" {
		t.Fatal("lost manual target", v.Target)
	}
}

func TestNinthLockParty(t *testing.T) {
	t.Run("ordinary", func(t *testing.T) { lockPassage(t, false) })
	t.Run("regroup", func(t *testing.T) { lockPassage(t, true) })
}

func lockPassage(t *testing.T, exerciseDefeat bool) {
	t.Helper()
	c := lockCampaign(t)
	equipTrialNecklaces(t, c.f)
	c.walkQuests = true
	// Keep the lightly equipped party mobile through the Steward’s blasts.
	for _, id := range c.f.Lineup[1:] {
		mobile := slices.IndexFunc(c.f.rules.Tactics[c.f.hero(id).Role], func(plan tacticPlan) bool { return plan.Evade })
		if mobile < 0 {
			t.Fatal("missing evasion tactic", id)
		}
		c.v = pulse(c.f, fieldCommand{Formation: "spread", Order: &fieldOrder{Hero: id, Mode: "plan", Plan: &mobile}})
	}
	save := filepath.Join(t.TempDir(), "lock.json")
	sailLockWithRetry(t, c, save, exerciseDefeat)
	f := c.f
	gold := f.Gold
	f.visitLock(f.place(steward))
	if f.Gold != gold || f.Marks["done:"+lockQuest] != 1 {
		t.Fatal("duplicate payout")
	}
	if err := f.save(save); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, save)
	if err != nil || !loaded.done(lockQuest) || *loaded.Lock != *f.Lock {
		t.Fatalf("lost completed crews: %v", err)
	}
	testHomecoming(t, loaded, save)
	t.Log(c.ticks, c.encounters, c.walked, c.low)
}

// The long tour arrives via the actual road with its earned equipment.
// Exercise the same phase-by-phase reloads as the focused fixture.
func (p *pilgrimage) lastLock() {
	for n := 0; n < 5 && !p.f.inLock(); n++ {
		p.visit(lift)
		if p.f.Lock == nil && p.v.Council != nil {
			p.turn("reply:lock:accept")
		}
	}
	if !p.f.inLock() {
		p.fail("could not reach lock")
	}
	sailLock(p.t, p.campaign, p.path)
	p.checkpoint("Iron Steward")
	for _, q := range p.f.court.Dock.Homecoming {
		p.visit(q.NPC)
		p.acceptQuest(q.ID)
		if q.Item != "" && p.f.progress(q) < q.Goal {
			p.collectWick(q, false)
		}
		for _, w := range q.Witnesses {
			p.visit(w.NPC)
			p.turn("reply:topic:" + q.ID)
			p.turn("reply:witness:" + q.ID)
		}
		if q.Ceremony != "" {
			p.lightBoats(q)
		}
		p.visit(q.NPC)
		p.claim(q.ID)
	}
	if p.f.paperBoats() != 7 {
		p.fail("missing river memorial")
	}
	p.visit("camp")
	p.checkpoint("Paper boats")
}

func (c *campaign) lightBoats(q questDef) {
	c.t.Helper()
	site := c.f.place(q.Ceremony)
	for range 120 {
		switch {
		case c.v.Combat:
			c.fight()
		case len(c.f.path) > 0:
			c.turn("")
		case !c.f.near(site):
			c.input(fieldCommand{Go: true, point: site.point})
		default:
			if c.f.Marks["ceremony:"+q.ID] != 0 || c.f.remoteQuestAction("use:"+site.ID) {
				c.fail("expected an unlit flotilla within reach")
			}
			c.turn("use:" + site.ID)
			if c.v.Combat && c.f.Marks["ceremony:"+q.ID] == 0 {
				continue
			}
			if c.f.Marks["ceremony:"+q.ID] != 1 || c.f.paperBoats() != 7 || c.f.done(q.ID) {
				c.fail("missing ceremony before turn-in")
			}
			return
		}
	}
	c.fail("could not walk to " + site.ID)
}

func TestHomecomingRescueStories(t *testing.T) {
	f := wickParty(t)
	f.questItem("done:wick", 1)
	for seed := range 3 {
		f.Seed = int64(seed)
		for id, crews := range f.court.Dock.Allies {
			for branch, crew := range crews {
				for leg := range 3 {
					f.Lock.Captains[leg] = id
					f.Lock.Choices[leg] = branch
					ward := f.wardAt(leg)
					book := f.addHomecoming(nil)
					if len(book) != 3 {
						t.Fatal("incomplete homecoming")
					}
					for _, q := range book {
						if q.RescueWard != ward.ID {
							continue
						}
						line := strings.ReplaceAll(crew[3], "{pilot}", f.hero(id).Name)
						if !strings.Contains(q.ReadyLine, line) || !strings.Contains(q.ReadyLine, f.hero(id).Name) || !strings.Contains(q.Coda, crew[1]+" • "+ward.Name) {
							t.Fatalf("lost %s branch %d at %s: %s", id, branch, ward.Name, q.ReadyLine)
						}
					}
					f.Lock.Captains[leg] = f.Lineup[leg]
					f.Lock.Choices[leg] = 0
				}
			}
		}
	}
}

func TestHomecomingCeremony(t *testing.T) {
	f := wickParty(t)
	f.questItem("done:wick", 1)
	for i := range f.Foes {
		f.Foes[i].HP, f.Foes[i].Respawn = 0, 600
	}
	q := f.court.Dock.Homecoming[2]
	if q.ID != "launch" || q.Ceremony == "" {
		t.Fatal("missing river ceremony")
	}
	site := f.place(q.Ceremony)
	use := "use:" + site.ID
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("missing final chapter")
	}
	key := "ceremony:" + q.ID
	if n, ok := f.Marks[key]; !ok || n != 0 {
		t.Fatal("missing ceremony state")
	}
	gold, xp, gear := f.Gold, f.Progress.XP, len(f.Equipment)
	f.warp(site.point)
	pulse(f, fieldCommand{Action: use})
	if v := f.frame(false); f.progress(q) != 0 || v.Boats != 5 || v.RiverCrowd || v.BoatsLit {
		t.Fatal("early launch")
	}
	f.warp(f.place(q.NPC).point)
	f.questItem("witness:"+q.ID, 2)
	if f.questAction("quest:" + q.ID) {
		t.Fatal("early turn-in")
	}
	reload := func() *fieldSession {
		t.Helper()
		file := filepath.Join(t.TempDir(), "company.json")
		if err := f.save(file); err != nil {
			t.Fatal(err)
		}
		next, err := testGame(t).newField(fieldShared, file)
		if err != nil {
			t.Fatal(err)
		}
		return next
	}
	f = reload()
	at := f.anchor()
	v := pulse(f, fieldCommand{Action: "pin:" + q.ID})
	if !v.RiverCrowd || v.BoatsLit || v.Pinned != q.ID || !f.remoteQuestAction(use) || f.anchor() != at || f.pending != "" || len(v.Path) != 0 ||
		!slices.ContainsFunc(v.Quests, func(row journalEntry) bool {
			return row.ID == q.ID && !row.Ready && row.Progress == "2 / 3" && row.Action == use
		}) {
		t.Fatal("tracking must point to the bridge without starting travel")
	}
	delete(f.Marks, key)
	legacy := reload()
	if !legacy.questAction("quest:"+q.ID) || legacy.paperBoats() != 7 {
		t.Fatal("old order should remain ready after both witnesses")
	}
	f.Marks[key] = 0
	c := campaign{t: t, f: f, v: v, low: 100}
	c.lightBoats(q)
	pulse(f, fieldCommand{Action: use})
	f = reload()
	if f.questAction("quest:"+q.ID) || f.done(q.ID) || f.Gold != gold || f.Progress.XP != xp || len(f.Equipment) != gear || f.progress(q) != 3 || f.paperBoats() != 7 {
		t.Fatal("ceremony must survive reload without payout")
	}
	v = f.frame(false)
	if !v.BoatsLit || !v.RiverCrowd || slices.Contains(v.Available, site.ID) {
		t.Fatal("reloaded lights or guests missing, or ceremony still offered")
	}
	if !slices.ContainsFunc(v.Quests, func(row journalEntry) bool {
		return row.ID == q.ID && row.Ready && row.Progress == "3 / 3" && row.Action == "use:"+q.NPC
	}) {
		t.Fatal("missing route back to Elin")
	}
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:"+q.ID) || f.Gold != gold+q.Gold || f.questAction("quest:"+q.ID) {
		t.Fatal("expected one local reward")
	}
	v = f.frame(false)
	if v.RiverCrowd || !v.BoatsLit || v.Boats != 7 {
		t.Fatal("families should leave after the ceremony and lights should remain")
	}
}

func (c *campaign) collectWick(q questDef, harvest bool) {
	c.t.Helper()
	for _, id := range []string{"roads", "brine_down", "rowan_down", "clinker_down", "sun_road"} {
		c.visit(id)
	}
	restoreLoot := c.f.AutoLoot
	if restoreLoot {
		c.turn("loot-auto:off")
	}
	for n, source := range q.Sources {
		if harvest {
			c.visit(source.Site)
			if c.f.progress(q) != n+1 {
				c.fail("missing harvest at " + source.Site)
			}
			continue
		}
		for range 180 {
			if c.v.Combat {
				c.fight()
				continue
			}
			i := slices.IndexFunc(c.v.Loot, func(p lootView) bool {
				return slices.ContainsFunc(p.Items, func(m fieldItem) bool { return m.Delivery == q.ID && m.Source == source.Site })
			})
			if i >= 0 {
				pile := c.v.Loot[i]
				if pile.Near {
					c.turn("loot:" + pile.ID + ":" + q.Item)
					break
				}
				c.turn("approach-loot:" + pile.ID)
			} else if site := c.f.place(source.Site); c.f.anchor().dist(site.point) > 12 {
				c.input(fieldCommand{Go: true, point: site.point})
				c.turn("")
			} else if c.f.engaging == "" && c.f.foe(source.Foe) != nil {
				c.turn("engage:" + source.Foe)
			} else {
				c.turn("")
			}
		}
		if c.f.progress(q) != n+1 {
			c.fail("missing loot from " + source.Foe)
		}
	}
	if restoreLoot {
		c.turn("loot-auto:on")
	}
	if c.f.progress(q) != q.Goal {
		c.fail("missing nettle at Sunwash")
	}
	c.visit("sun_back")
}

func TestHomecomingWick(t *testing.T) {
	for _, trade := range []string{"Herbalism", "salvage"} {
		t.Run(trade, func(t *testing.T) {
			c := lockCampaign(t)
			f := c.f
			f.Lock = &lockRun{Phase: "done", Leg: 3, Captains: f.Lineup}
			f.questItem("done:"+lockQuest, 1)
			f.questItem("done:manifest", 1)
			f.Studies = map[string]heroStudy{}
			if trade == "Herbalism" {
				f.schoolAction("learn:Herbalism")
				if !f.hasProfession(trade) {
					t.Fatal("failed to learn Herbalism")
				}
			}
			f.AutoLoot = true
			f.warp(f.place("hermit").point)
			c.acceptQuest("wick")
			q := f.court.Dock.Homecoming[1]
			c.collectWick(q, trade == "Herbalism")
			c.visit(q.NPC)
			c.claim(q.ID)
			c.report(trade)
		})
	}
}

func sailLock(t *testing.T, c *campaign, save string) {
	t.Helper()
	sailLockWithRetry(t, c, save, false)
}

// A real wipe returns the company to the Vale. Save at camp, reload, then
// follow the pinned journal route on foot.
func resumeLock(t *testing.T, c *campaign, save string) {
	t.Helper()
	f := c.f
	if f.anchor() != f.rules.Spawn || f.inBattle() || f.Pinned != lockQuest || f.Lock == nil || f.Target != "" || f.Support != ([3]supportCast{}) {
		c.fail("missing defeat checkpoint")
	}
	for i := range f.Progress.Size {
		if f.Progress.HP[i] != f.member(f.Progress, i).MaxHP || f.Mana[i] != 100 {
			t.Fatal("incomplete party recovery", f.Progress.HP, f.Mana)
		}
	}
	if err := f.save(save); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	if g.Lock == nil || *g.Lock != *f.Lock || g.Lineup != f.Lineup || g.Progress.HP != f.Progress.HP || g.Leader != f.Leader || g.Pinned != lockQuest || g.Gold != f.Gold || g.Progress.XP != f.Progress.XP {
		t.Fatal("lost recovery state")
	}
	c.f = g
	c.tick("")
	j := slices.IndexFunc(c.v.Quests, func(q journalEntry) bool { return q.ID == lockQuest })
	if j < 0 || c.v.Quests[j].Action != "use:"+lift {
		t.Fatal("missing lift route")
	}
	lead := 0
	c.v = pulse(g, fieldCommand{Leader: &lead})
	for _, id := range g.Lineup[1:] {
		mobile := slices.IndexFunc(g.rules.Tactics[g.hero(id).Role], func(plan tacticPlan) bool { return plan.Evade })
		c.v = pulse(g, fieldCommand{Formation: "spread", Order: &fieldOrder{Hero: id, Mode: "plan", Plan: &mobile}})
	}
	c.visit(lift)
	if !g.inLock() || *g.Lock != *f.Lock {
		c.fail("could not resume rescue")
	}
}

func sailLockWithRetry(t *testing.T, c *campaign, save string, exerciseDefeat bool) {
	t.Helper()
	retries := 0
	standDown := exerciseDefeat
	initial := c.encounters
	seen := map[string]bool{}
	for i := range 500 {
		f := c.f
		r := f.Lock
		if r.Phase == "done" {
			if !seen["return"] || !f.inLock() || !f.near(f.place(dock)) {
				t.Fatal("completion skipped captain or forced exit")
			}
			c.visit(surface)
			break
		}
		if !f.inLock() {
			if retries >= 3 {
				c.fail("too many rescue defeats")
			}
			t.Logf("defeat %d in %s at %.1fs", retries+1, r.Phase, f.Elapsed)
			resumeLock(t, c, save)
			retries++
			if r.Phase == "steward" {
				standDown = false
			}
			continue
		}
		if c.v.Combat {
			if standDown && r.Phase == "steward" {
				c.turn("")
				continue
			}
			c.fight()
			continue
		}
		if f.pending != "" || c.v.Remaining > 0 {
			c.turn("")
			continue
		}
		if !seen[r.Phase] {
			seen[r.Phase] = true
			if r.Phase == "return" {
				gold := f.Gold
				f.reply("reply:lock:claim")
				if f.Gold != gold || f.done(lockQuest) || f.near(f.place(dock)) || f.lockDest() != dock {
					t.Fatal("remote claim or missing captain")
				}
			}
			t.Log(i, r.Phase, f.anchor(), f.Progress.Message)
			if err := f.save(save); err != nil {
				t.Fatal(err)
			}
			reloaded, err := testGame(t).newField(fieldShared, save)
			if err != nil {
				t.Fatal(r.Phase, err)
			}
			if reloaded.Lock == nil || *reloaded.Lock != *r {
				t.Fatalf("rescue lost on reload: %+v vs %+v", r, reloaded.Lock)
			}
			c.f = reloaded
			c.tick("")
			continue
		}
		if card := c.v.Council; card != nil {
			choice := card.Replies[0].ID
			if r.Phase == "land" {
				index := int(uint64(f.Seed) / 5 % 3)
				if r.Wrong == 0 {
					index = (index + 1) % 3
				}
				choice = "lock:boat:" + strconv.Itoa(index)
			}
			c.turn("reply:" + choice)
			continue
		}
		if r.Phase == "winch" && f.posts != nil {
			c.turn("")
			continue
		}
		if c.v.Quests[0].ID != lockQuest {
			t.Fatalf("wrong destination %v %s %s", f.anchor(), c.v.Quests[0].ID, f.Progress.Message)
		}
		if standDown && r.Phase == "steward" {
			manual := 0
			for _, id := range f.Lineup[1:] {
				c.v = pulse(f, fieldCommand{Formation: "wedge", Order: &fieldOrder{Hero: id, Mode: "plan", Plan: &manual}})
			}
			c.input(fieldCommand{Go: true, point: f.place(steward).point})
			c.turn("")
			continue
		}
		if c.walkQuests && r.Phase == "steward" && !f.near(f.place(steward)) {
			if c.v.Quests[0].Action != "use:"+steward {
				t.Fatal("missing route to the Steward", c.v.Quests[0].Action)
			}
			destination := f.place(steward).point
			if len(f.path) == 0 || f.path[len(f.path)-1] != destination {
				c.approaches++
				c.input(fieldCommand{Go: true, point: destination})
			} else {
				c.turn("")
			}
			continue
		}
		c.turn(c.v.Quests[0].Action)
	}
	f := c.f
	if standDown {
		t.Fatal("missing steward defeat")
	}
	if !f.done(lockQuest) || f.inLock() || !seen["tow"] || !seen["winch"] || c.encounters-initial < 6 {
		t.Fatalf("incomplete %+v %v %d fights", f.Lock, seen, c.encounters)
	}

}

// Recruiting earlier or swapping the roster later must not rewrite the
// source of a relief shipment. Check every pledge against every calling.
func TestNinthPilotOutlook(t *testing.T) {
	f := lockCampaign(t).f
	f.warp(f.place(dock).point)
	for seed := 3; seed < 6; seed++ {
		f.Seed = int64(seed)
		for leg := 0; leg < 3; leg++ {
			f.Lock.Leg = leg
			f.Lock.Captains = [3]string{}
			copy(f.Lock.Captains[:leg], f.Lineup[:leg])
			card := f.lockCard()
			var v fieldFrame
			f.lockFrame(&v)
			for i := 0; i < 3; i++ {
				w := f.wardAt(i)
				line := fmt.Sprintf("Boat %d · %s · ", i+1, w.Call)
				var names []string
				for _, id := range f.Lineup[leg:] {
					if _, match := f.lockAid(id, w); match {
						names = append(names, f.hero(id).Name)
					}
				}
				if len(names) == 0 {
					names = []string{"No match in party"}
				}
				line += strings.Join(names, " or ")
				if strings.Contains(card.Question, line) != (i > leg) || strings.Contains(v.Quests[0].Description, line) != (i > leg) {
					t.Fatal(seed, leg, line, card.Question, v.Quests[0].Description)
				}
			}
		}
	}
}

func TestNinthRescueLog(t *testing.T) {
	f := lockCampaign(t).f
	r := f.Lock
	if f.rescueLog() != "" {
		t.Fatal("log before first pilot")
	}
	r.Captains[0] = "rook"
	r.Aid[0] = 1
	r.Phase = "cross"
	for _, check := range []struct {
		aid         int
		open, final string
	}{
		{1, "1 more to divert one escort", "Neither escort diverted"},
		{2, "3 more for both", "One escort diverted"},
		{5, "Both escorts diverted", "Both escorts diverted"},
	} {
		r.Aid[0] = check.aid
		r.Captains = [3]string{"rook"}
		if !strings.Contains(f.rescueLog(), check.open) {
			t.Fatal(f.rescueLog())
		}
		r.Captains = [3]string{"rook", "alden", "mira"}
		if log := f.rescueLog(); !strings.Contains(log, check.final) || strings.Contains(log, "more") {
			t.Fatal(log)
		}
	}
}

func TestNinthPilotForecast(t *testing.T) {
	f := lockCampaign(t).f
	f.warp(f.place(dock).point)
	w := f.wardAt(0)
	f.Marks["kept:alden"] = 1
	card := f.lockCard()
	if !card.Pilots || len(card.Replies) != 3 || !strings.Contains(card.Response, "Aid earned 0") {
		t.Fatal(card)
	}
	for i, reply := range card.Replies {
		id := f.Lineup[i]
		aid, match := f.lockAid(id, w)
		guards := 3
		if match {
			guards--
		}
		if reply.Label != f.hero(id).Name || !strings.Contains(reply.Preview, strconv.Itoa(guards)+" guards") || !strings.Contains(reply.Preview, f.material(f.memoryGift(id)).Name+" ×"+strconv.Itoa(aid+1)) {
			t.Fatal(reply)
		}
	}
	gift := f.memoryGift("alden")
	aid, _ := f.lockAid("alden", w)
	f.reply("reply:lock:0:alden")
	f.visitLock(f.place(surface))
	f.warp(f.place("camp").point)
	f.unlock("brin")
	f.swap("brin")
	if slices.Contains(f.Lineup[:], "alden") {
		t.Fatal("pilot still in party")
	}
	f.Marks["pledge:alden:1"] = 1
	f = reloadOrders(t, f)
	f.warp(f.place(lift).point)
	f.visitLock(f.place(lift))
	f.warp(f.place(dock).point)
	f.landCrew()
	var v fieldFrame
	f.lockFrame(&v)
	note := v.Quests[0].Description
	if !strings.Contains(note, f.material(gift).Name+" ×"+strconv.Itoa(aid+1)) || !strings.Contains(note, "Alden · "+f.court.Dock.Allies["alden"][f.Lock.Choices[0]][1]) {
		t.Fatal("lost original pilot or promised supplies", note)
	}
	before := f.count(gift)
	f.visitLock(f.place(dock))
	if f.count(gift) != before+aid+1 || f.Lock.Leg != 1 || !strings.Contains(f.lockCard().Response, "Aid earned "+strconv.Itoa(aid)) {
		t.Fatal("lost pilot supplies after roster change", f.Progress.Message)
	}
}

func TestPledgeAfterDispatch(t *testing.T) {
	f := lockCampaign(t).f
	f.warp(f.place(dock).point)
	f.reply("reply:lock:0:alden")
	f = reloadOrders(t, f)
	if f.Lock.Captains[0] != "alden" {
		t.Fatal("missing captain")
	}
	allies := f.court.Dock.Allies["alden"]
	for _, reply := range f.chronicleCard(f.story("alden")).Replies {
		if !strings.Contains(reply.Preview, "Already sent  ·  "+allies[f.Lock.Choices[0]][1]) || strings.Contains(reply.Preview, allies[1-f.Lock.Choices[0]][1]) {
			t.Fatal("offered to change crew in transit", reply.Preview)
		}
	}
	for i, reply := range f.chronicleCard(f.story("rook")).Replies {
		if !strings.Contains(reply.Preview, f.court.Dock.Allies["rook"][i][1]) {
			t.Fatal("lost available crew", reply.Preview)
		}
	}
	f.Lock.Captains = [3]string{"alden", "rook", "mira"}
	f.Lock.Leg = 3
	f.Lock.Phase = "steward"
	for _, id := range []string{"alden", "brin"} {
		for _, reply := range f.chronicleCard(f.story(id)).Replies {
			if strings.Contains(reply.Preview, "Rescue allies") {
				t.Fatal("no boats left", reply.Preview)
			}
		}
	}
	f.questItem("done:"+lockQuest, 1)
	f.Lock.Phase = "done"
	for _, reply := range f.chronicleCard(f.story("alden")).Replies {
		if strings.Contains(reply.Preview, "Already sent") || strings.Contains(reply.Preview, "Rescue allies") {
			t.Fatal("finished rescue", reply.Preview)
		}
	}
}

func TestNinthLockLatePledge(t *testing.T) {
	f := lockCampaign(t).f
	f.warp(f.place(dock).point)
	d := f.story("alden")
	opening := memoryID(d.ID, 0)
	f.questItem("accepted:"+opening, 1)
	f.questItem("pledge:alden:1", 1)
	f.questItem("vow:alden", 2)
	ally := f.court.Dock.Allies[d.ID][1]
	gift := d.Chronicle.Choices[1][2]
	for _, ward := range f.court.Dock.Wards {
		if _, match := f.lockAid(d.ID, ward); match != (ward.Call == ally[0]) {
			t.Fatal("wrong rescue crew for", ward.Call)
		}
	}
	preview := f.lockCard().Replies[0].Preview
	if !strings.Contains(preview, ally[1]) || !strings.Contains(preview, f.material(gift).Name) {
		t.Fatal("late pledge missing from pilot forecast", preview)
	}
	f.reply("reply:lock:0:alden")
	if f.Lock.Choices[0] != 1 || f.Lock.Phase != "cross" {
		t.Fatal("wrong rescue crew dispatched", f.Lock)
	}
	f = reloadOrders(t, f)
	f.landCrew()
	before := f.count(gift)
	f.visitLock(f.place(dock))
	if f.count(gift) != before+f.Lock.Aid[0]+1 || f.memoryBranch(d.ID) != 0 || f.memoryGift(d.ID) != d.Chronicle.Choices[0][2] {
		t.Fatal("rescue supplies and accepted memory must keep their own choices")
	}
}

func TestNinthLockCrews(t *testing.T) {
	c := lockCampaign(t)
	f := c.f
	for _, h := range f.heroes {
		for branch := range 2 {
			f.Marks["pledge:"+h.ID+":1"] = branch
			count := 0
			for _, w := range f.court.Dock.Wards {
				if _, ok := f.lockAid(h.ID, w); ok {
					count++
				}
			}
			if count != 1 || f.memoryBranch(h.ID) != branch || f.material(f.memoryGift(h.ID)).Name == "" {
				t.Fatalf("invalid crew %s %d", h.ID, branch)
			}
		}
		f.Marks["kept:"+h.ID] = 1
		f.Marks["trial:"+f.story(h.ID).stepID(2)] = 1
	}
	c.turn("reply:lock:0:alden")
	if f.Lock.Phase != "assign" {
		t.Fatal("assigned a pilot from afar")
	}
	use(t, f, dock)
	w := f.wardAt(0)
	id := "alden"
	c.turn("reply:lock:0:" + id)
	choice := f.Lock.Captains[0]
	if choice != id || f.Lock.Choices[0] != 1 || f.Lock.Aid[0] < 2 {
		t.Fatal("pledge ignored")
	}
	_, matching := f.lockAid(id, w)
	if f.lockStanding(w.ID+"2") == matching {
		t.Fatal("watch does not reflect pledge")
	}
	c.turn("reply:lock:0:mira")
	f.Marks["pledge:"+id+":1"] = 0
	if f.Lock.Captains[0] != choice || f.Lock.Choices[0] != 1 {
		t.Fatal("changed a crew in transit")
	}
	c.turn("use:" + surface)
	for f.pending != "" {
		c.turn("")
	}
	if f.inLock() || f.Pinned == lockQuest {
		t.Fatal("exit did not restore original journal")
	}
	c.visit(lift)
	if !f.inLock() || f.lockDest() != lockPrefix+w.ID+"_cross" {
		t.Fatal("lost the rescue on re-entry")
	}
	f.Lock.Captains[1] = id
	if f.validLock(&f.expedition) {
		t.Fatal("accepted invalid second captain")
	}
}

func TestNinthWinchHandoff(t *testing.T) {
	f := lockCampaign(t).f
	f.Seed = 3
	f.Lock.Captains[0] = f.Lineup[0]
	f.Lock.Phase = "land"
	wheel := f.place(lockPrefix + "foundry")
	f.warp(wheel.point)
	if opt, ok := f.lockOption(wheel); !ok || opt.Label != "Operate winch" {
		t.Fatal(opt)
	}
	f.visitLock(wheel)
	if f.winchObjective() != "Stay at the wheel" {
		t.Fatal(f.winchObjective())
	}
	for i, p := range f.lockPlates() {
		f.Members[i+1] = p
	}
	f.lockTick(.5)
	if _, available := f.lockOption(wheel); available || !strings.Contains(f.winchObjective(), "0.5 / 3") {
		t.Fatal(f.winchObjective())
	}
	f.transferLeadership(1)
	f.lockTick(.1)
	if f.winchObjective() != "Return to the winch" {
		t.Fatal(f.winchObjective())
	}
	f.Members[1] = wheel.point
	f.lockTick(.1)
	if opt, _ := f.lockOption(wheel); opt.Label != "Reassign crew" || f.frame(false).Quests[0].Objective != "Use winch to reassign crew" {
		t.Fatal(opt, f.winchObjective())
	}
	f.visitLock(wheel)
	if f.winchObjective() != "Stay at the wheel" {
		t.Fatal(f.winchObjective())
	}
	f.visitLock(f.place(surface))
	f.visitLock(f.place(lift))
	if f.winchObjective() != "Return to the winch" {
		t.Fatal(f.winchObjective())
	}
	f.warp(wheel.point)
	if f.winchObjective() != "Use winch to reassign crew" {
		t.Fatal(f.winchObjective())
	}
}

func TestNinthRollCallRecovery(t *testing.T) {
	f := lockCampaign(t).f
	r := f.Lock
	for f.wardAt(r.Leg).ID != "records" {
		r.Leg++
	}
	r.Phase = "land"
	r.Captains = f.Lineup
	desk := f.place(lockPrefix + "records")
	f.warp(desk.point)
	row := func() journalEntry {
		var v fieldFrame
		f.lockFrame(&v)
		return v.Quests[0]
	}
	answer := int(uint64(f.Seed) / 5 % 3)
	for j := 1; j <= 2; j++ {
		wrong := (answer + j) % 3
		f.lockReply(f.lockCard(), "reply:lock:boat:"+strconv.Itoa(wrong))
		moth := f.lockDefender("paper")
		if _, ok := f.lockOption(desk); ok || moth == nil || !strings.Contains(row().Objective, moth.Name) || !strings.Contains(row().Description, f.court.Dock.Boats[wrong]) {
			t.Fatalf("false call failed to redirect the crew: %+v", row())
		}
		moth.HP = 0
		card := f.lockCard()
		if card == nil || card.Name != f.court.Dock.Clerk || len(card.Replies) != 3-j || card.Clue != f.rollCallNote() || row().Description != card.Clue+f.rescueLog() || strings.Contains(row().Description, f.court.Dock.Boats[answer]) || !strings.Contains(row().Objective, desk.Name) {
			t.Fatalf("clerk lost the rejected boats: %+v", card)
		}
	}
	f.lockReply(f.lockCard(), "reply:lock:boat:"+strconv.Itoa(answer))
	if r.Phase != "report" {
		t.Fatal("correct answer did not finish the rescue")
	}
	f.warp(f.place(lift).point)
	r.Leg = 3
	r.Phase = "return"
	if q := row(); q.Ready || q.Progress != "3 / 3" || q.Action != "use:"+lift || !strings.Contains(q.Description, f.court.Dock.Captain) || !strings.Contains(q.Objective, "resume") {
		t.Fatalf("lost turn-in while outside: %+v", q)
	}
	f.visitLock(f.place(lift))
	if q := row(); !q.Ready || q.Action != "use:"+dock {
		t.Fatalf("lost turn-in after reentry: %+v", q)
	}
}

func TestNinthLockRecovery(t *testing.T) {
	c := lockCampaign(t)
	f := c.f
	// Issue the two guard orders after a companion went down in Hoist Row.
	f.Seed = 3
	r := f.Lock
	r.Captains[0] = "alden"
	r.Phase = "land"
	winch := f.place(lockPrefix + "foundry")
	f.warp(winch.point)
	f.Progress.HP[1] = 0
	c.turn("use:" + winch.ID)
	if r.Phase != "winch" || f.Progress.HP[1] == 0 || len(f.posts) != 2 {
		t.Fatalf("winch crew unavailable %+v", f.posts)
	}
	c.turn("")
	if r.Plates == 0 {
		t.Fatal("winch did not start")
	}
	f.command(fieldOrder{Mode: "rally"})
	c.turn("")
	if r.Plates != 0 {
		t.Fatal("clutch held with empty plates")
	}
	c.turn("use:" + winch.ID)
	for range 4 {
		c.turn("")
	}
	if r.Phase != "report" {
		t.Fatal("could not restart winch after rally")
	}

	// Stopping the party must also stop the boat. The idle clock cannot
	// complete a rescue or cause the boat to leave its escorts behind.
	berth := f.place(lockPrefix + "clinic")
	f.warp(berth.point)
	r.Leg = 1
	r.Captains[1] = "rook"
	r.Phase = "land"
	c.turn("use:" + berth.ID)
	for range 5 {
		c.turn("")
	}
	if r.Phase != "tow" || r.Barge != berth.point {
		t.Fatal("boat left before party")
	}
	c.turn("use:" + dock)
	if r.Barge == berth.point || r.Barge.dist(f.anchor()) > 4 {
		t.Fatal("towline not following leader")
	}
	before := r.Barge
	f.warp(f.place(dock).point)
	c.turn("")
	if r.Barge != before || f.lockDest() != berth.ID {
		t.Fatal("missing regroup route")
	}
	row := f.frame(false).Quests[0]
	if row.Beacon == nil || row.Beacon.point != before || row.Beacon.Name == "" || row.Objective != "Regroup at the barge" {
		t.Fatal(row)
	}
	f.warp(before)
	if f.frame(false).Quests[0].Beacon != nil {
		t.Fatal("regrouped crew should see the dock")
	}
	f.warp(f.place(dock).point)
	r.Barge = f.anchor()
	row = f.frame(false).Quests[0]
	if row.Action != "use:"+lockPrefix+"clinic_cross" || !strings.Contains(row.Objective, "Keel runner") {
		t.Fatal(row)
	}
	f.warp(f.place(lockPrefix + "clinic_cross").point)
	f.lockDefender("tow").HP = 0
	f.lockTick(.1)
	if r.Phase != "report" {
		t.Fatal("secured barge waited for crew to return to the dock")
	}
}

func testHomecoming(t *testing.T, f *fieldSession, save string) {
	t.Helper()
	for i, q := range f.court.Dock.Homecoming {
		action := "quest:" + q.ID
		if f.paperBoats() != 1+2*i || f.questAction(action) {
			t.Fatal("payout away from homecoming host", q.ID)
		}
		f.warp(f.place(q.NPC).point)
		if f.questAction(action) || !f.questAction("quest:accept:"+q.ID) {
			t.Fatal("missing homecoming offer", q.ID)
		}
		if q.Item != "" {
			if f.questAction(action) {
				t.Fatal("delivery without goods")
			}
			studies, auto := f.Studies, f.AutoLoot
			f.Studies, f.AutoLoot = map[string]heroStudy{}, false
			for n := range q.Sources {
				source := q.Sources[len(q.Sources)-1-n]
				e := f.foe(source.Foe)
				if e == nil {
					t.Fatal("missing wick patrol", source.Foe)
				}
				f.warp(e.point)
				pile := lootPile{point: e.point, Name: source.Foe}
				f.salvageQuest(e, &pile)
				id := f.drop(pile)
				if id == "" || f.progress(q) != n {
					t.Fatal("expected an uncollected sprig", source.Site)
				}
				f.takeLoot(id + ":" + q.Item)
				if f.progress(q) != n+1 {
					t.Fatal("missing sprig", source.Site)
				}
			}
			f.Studies, f.AutoLoot = studies, auto
			f.warp(f.place(q.NPC).point)
		}
		for n, w := range q.Witnesses {
			if f.progress(q) != n || f.questAction(action) || f.questDirections(q).To != w.NPC {
				t.Fatal("incorrect roll call", q.ID, n)
			}
			f.reply("reply:witness:" + q.ID)
			if f.progress(q) != n {
				t.Fatal("remote witness credit")
			}
			f.warp(f.place(w.NPC).point)
			if !f.openQuestTopic(q.ID) || f.meeting.host != w.NPC {
				t.Fatal("journal did not select witness", w.NPC)
			}
			card := f.hostCard()
			if card == nil || card.Clue != w.Line || len(card.Replies) != 1 || card.Replies[0].Label != w.Reply {
				t.Fatal("missing witness", q.ID, w.NPC, card)
			}
			f.reply("reply:witness:" + q.ID)
			f.reply("reply:witness:" + q.ID)
			if f.progress(q) != n+1 {
				t.Fatal("witness must count once")
			}
			if err := f.save(save); err != nil {
				t.Fatal(err)
			}
			next, err := testGame(t).newField(fieldShared, save)
			if err != nil || next.progress(q) != n+1 {
				t.Fatal("lost roll call", err)
			}
			f = next
			f.warp(f.place(q.NPC).point)
		}
		if q.Ceremony != "" {
			c := campaign{t: t, f: f, v: f.frame(false), low: 100}
			c.lightBoats(q)
			c.visit(q.NPC)
		}
		f.journalAction("pin:" + q.ID)
		if f.Pinned != q.ID || !f.questAction(action) || f.Pinned != "" || f.questAction(action) {
			t.Fatal("chapter claim or pin", q.ID)
		}
		if err := f.save(save); err != nil {
			t.Fatal(err)
		}
		next, err := testGame(t).newField(fieldShared, save)
		if err != nil {
			t.Fatal(err)
		}
		f = next
		frame := fieldFrame{}
		f.questFrame(&frame)
		found := false
		leg := 0
		for leg < 3 && f.wardAt(leg).ID != q.RescueWard {
			leg++
		}
		for _, row := range frame.Quests {
			if leg < 3 && row.ID == q.ID && row.Done && strings.Contains(row.Description, f.hero(f.Lock.Captains[leg]).Name) && strings.Contains(row.Description, f.wardAt(leg).Name) {
				found = true
			}
		}
		if !found || frame.Boats != 3+i*2 {
			t.Fatal("missing pilot or fleet", q.ID, frame.Boats)
		}
	}
}
