package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSunwashLocks(t *testing.T) {
	f := fresh(t)
	for seed := range 3 {
		f.Seed = int64(seed)
		for state := range 27 {
			f.Marks = map[string]int{deltaStart: 1}
			f.visitDelta("sun_sun")
			if f.Marks[deltaTurns] != 0 {
				t.Fatal("unsealed intake")
			}
			for i, c := range f.wild.Delta.Tale.Sections {
				f.questItem(c.Site, 1)
				f.questItem(deltaLocks[i], state%3)
				state /= 3
			}
			for n := 0; n < 7; n++ {
				d := f.deltaState()
				if d.Settings == d.Goal {
					break
				}
				if n == 6 || d.hint() < 0 {
					t.Fatal("unreachable target", d)
				}
				f.visitDelta(deltaLocks[d.hint()])
				if f.Marks[deltaTurns] != n+1 {
					t.Fatal("missed a turn")
				}
			}
		}
	}
}
func TestSunwashJourney(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(f.rules.Levels[7])
	f.rest(&f.Progress)
	c := campaign{t: t, f: f, low: 100, walkQuests: true}
	for _, id := range []string{"roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "sun_home"} {
		c.visit(id)
	}
	c.finishSunwash()
}

func (c *campaign) finishSunwash() {
	c.t.Helper()
	t, f := c.t, c.f
	if f.Marks[deltaStart] != 0 || c.v.Council == nil || c.v.Council.Errand.Status != "offer" {
		c.fail("chart handed out without acceptance")
	}
	c.turn("reply:accept:sunwash")
	if f.Marks[deltaStart] == 0 {
		c.fail("no chart")
	}
	if f.Pinned != "sunwash" {
		c.fail("no pin")
	}
	for _, i := range []int{1, 0, 2} {
		s := f.wild.Delta.Tale.Sections[i]
		c.visit(s.Source)
		c.visit(s.Site)
		if f.Marks[s.Site] == 0 {
			c.fail("intake " + s.Site)
		}
		c.visit("sun_camp")
	}
	c.visit("sun_heart")
	if !f.deltaState().ready() {
		c.fail("lost keys")
	}
	for i := 0; i < 7 && !f.deltaState().Flowing; i++ {
		if i == 1 {
			file := filepath.Join(t.TempDir(), "lock.json")
			if err := f.save(file); err != nil {
				t.Fatal(err)
			}
			loaded, err := testGame(t).newField(fieldShared, file)
			if err != nil {
				t.Fatal(err)
			}
			if loaded.deltaState() != f.deltaState() || loaded.Pinned != "sunwash" {
				t.Fatal("lost locks or pin")
			}
			c.f, f = loaded, loaded
			c.v = pulse(f, fieldCommand{Init: true})
		}
		c.visit(deltaLocks[f.deltaState().hint()])
	}
	c.visit("sun_gate")
	if f.Marks[deltaGrate] == 0 {
		c.visit("sun_gate")
	}
	if f.Marks[deltaGrate] != 1 || f.Marks[deltaDone] != 0 || f.Pinned != "sunwash" || f.deltaOption("sun_hive") {
		c.fail("wrong grate or ferry state before payment")
	}
	c.visit("sun_home")
	if c.v.Council == nil || c.v.Council.Errand.Status != "ready" || f.Marks[deltaDone] != 0 {
		c.fail("missing turn-in")
	}
	gold := f.Gold
	c.turn("reply:complete:sunwash")
	c.turn("reply:complete:sunwash")
	if f.Gold != gold+f.wild.Delta.Tale.Gold || f.Marks[deltaDone] != 1 || f.Pinned != "" {
		c.fail("wrong payment")
	}
	c.visit("sun_hive")
	if !f.near(f.place("rowan_home")) {
		c.fail("no ferry")
	}
	c.report("sunwash")
}

func TestSunwashPaymentReload(t *testing.T) {
	for _, paid := range []bool{false, true} {
		f := fresh(t)
		f.warp(f.place("sun_home").point)
		f.questItem(deltaStart, 1)
		f.questItem(deltaFlow, 1)
		f.questItem("guardian:"+f.wild.Delta.Tale.Guardian, 1)
		if paid {
			f.questItem(deltaDone, 1)
		} else {
			f.questItem(deltaGrate, 1)
		}
		file := filepath.Join(t.TempDir(), "river.json")
		if err := f.save(file); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(fieldShared, file)
		if err != nil {
			t.Fatal(err)
		}
		gold := g.Gold
		if g.deltaOption("sun_coast") != paid || g.deltaOption("sun_home") == paid {
			t.Fatal("wrong ferry or host after reload", paid)
		}
		g.visitDelta("sun_home")
		if !paid {
			card := g.conversation()
			if card == nil || card.Errand.Status != "ready" || card.Errand.Count != card.Errand.Goal {
				t.Fatal("missing payment after lifting grate")
			}
			g.warp(g.place("camp").point)
			g.reply("reply:complete:sunwash")
			if g.Gold != gold || g.deltaOption("sun_coast") {
				t.Fatal("paid away from Fen")
			}
			g.warp(g.place("sun_home").point)
			g.visitDelta("sun_home")
			checkTravelReward(t, g, g.wild.Delta.Tale.ID, "packet boats", "ready")
			gold += g.wild.Delta.Tale.Gold
		}
		g.reply("reply:complete:sunwash")
		if !paid {
			checkTravelReward(t, g, g.wild.Delta.Tale.ID, "packet boats", "done")
		}
		if g.Gold != gold || !g.deltaOption("sun_coast") || g.deltaOption("sun_home") {
			t.Fatal("missing or duplicate payment", paid)
		}
	}
}

func TestSunwashGates(t *testing.T) {
	f := fresh(t)
	f.warp(f.wild.Delta.Sunwash.Landing)
	var v fieldFrame
	v.Quests = []journalEntry{{ID: "remote"}}
	f.wildFrame(&v)
	if v.Delta == nil || v.Quests[0].Action != "use:sun_home" {
		t.Fatal("lost local quest")
	}
	for _, q := range v.Quests {
		if q.ID == "remote" && q.Action != "use:sun_back" {
			t.Fatal("didn't offer the local return boat")
		}
	}
	f.warp(f.place("sun_home").point)
	here := f.anchor()
	f.visitDelta("sun_home")
	checkTravelReward(t, f, f.wild.Delta.Tale.ID, "packet boats", "offer")
	f.reply("reply:accept:sunwash")
	if f.Marks[deltaStart] != 1 {
		t.Fatal("missing chart")
	}
	for _, s := range f.wild.Delta.Tale.Sections {
		f.visitDelta(s.Site)
		if f.Marks[s.Site] > 0 {
			t.Fatal("bypassed intake", s.Site)
		}
	}
	f.visitDelta("sun_coast")
	if f.anchor() != here {
		t.Fatal("took the packet boat before restoring the river")
	}
	f.questItem(deltaFlow, 1)
	f.visitDelta("sun_gate")
	if f.Marks[deltaDone] > 0 {
		t.Fatal("bypassed Lockjaw")
	}
}

func sunwashFounder(t *testing.T) *fieldSession {
	t.Helper()
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, "")
	if err != nil {
		t.Fatal(err)
	}
	pulse(f, fieldCommand{Action: "create:alden:cleave"})
	pulse(f, fieldCommand{Action: "story:leave"})
	if f.Studies == nil || f.hasProfession("Mining") || f.Home != nil {
		t.Fatal("expected a new founder without Mining")
	}
	f.awardXP(f.rules.Levels[7])
	f.rest(&f.Progress)
	f.warp(f.place("sun_home").point)
	use(t, f, "sun_home")
	pulse(f, fieldCommand{Action: "reply:accept:sunwash"})
	if f.Marks[deltaStart] == 0 {
		t.Fatal("missing accepted quest")
	}
	return f
}

func TestSunwashOldLoot(t *testing.T) {
	f := sunwashFounder(t)
	f.questItem(deltaFlow, 1)
	f.questItem("guardian:"+f.wild.Delta.Tale.Guardian, 1)
	gate := f.place("sun_gate")
	f.warp(gate.point)
	f.AutoLoot = false
	inside := gate.point.add(point{0, -4})
	behind := gate.point.add(point{0, -9})
	if f.mesh.clear(gate.point, behind) || len(f.mesh.route(gate.point, behind)) < 2 {
		t.Fatal("party needs a route around the sluice")
	}
	id := f.drop(lootPile{point: inside, Name: "Old drop", Gold: 17})
	file := filepath.Join(t.TempDir(), "old-delta.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	next, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	if len(next.Drops) != 1 || next.Drops[0].ID != id || next.Drops[0].point == inside {
		t.Fatal("old loot still inside the gate", next.Drops)
	}
	next.approachLoot(id)
	waitFor(t, next, func() bool { return next.inReach(next.Drops[0].point) })
	before := next.Gold
	next.takeLoot(id + ":all")
	next.takeLoot(id + ":all")
	if next.Gold != before+17 || len(next.Drops) != 0 {
		t.Fatal("old loot was lost or paid twice")
	}
}

func TestLockjawDrill(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(f.rules.Levels[7])
	f.rest(&f.Progress)
	f.FirstSteps = false
	f.questItem(deltaStart, 1)
	f.questItem(deltaFlow, 1)
	f.Pinned = f.wild.Delta.Tale.ID
	boss := f.foe(f.wild.Delta.Tale.Guardian)
	f.warp(boss.point.add(point{X: 1.8, Z: 0.6}))
	f.Target = boss.ID
	boss.Chasing, boss.Threat[tank] = true, 400
	boss.Hits, boss.Timer = 1, 2.2
	settleParty(t, f)
	file := filepath.Join(t.TempDir(), "lockjaw.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	game := testGame(t)
	game.chooseFounder = true
	g, err := game.newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	v := pulse(g, fieldCommand{Init: true})
	if v.Creating || !v.Combat || v.Target != boss.ID || g.Progress.Size != 3 {
		t.Fatal("expected full party engaged with Lockjaw after reload")
	}
	e := g.foe(boss.ID)
	waitFor(t, g, func() bool { return e.Remaining > 0 })
	if e.Cast != f.rules.Foes[boss.ID].Cast {
		t.Fatal("unexpected opening cast", e.Cast)
	}
	if path := os.Getenv("KITHLANDS_LOCKJAW_FIXTURE"); path != "" {
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSunwashGuardianReturn(t *testing.T) {
	f := sunwashFounder(t)
	id := f.wild.Delta.Tale.Guardian
	e := f.foe(id)
	e.HP, e.Respawn = 0, 12.3
	f.questItem(deltaFlow, 1)
	if got := f.deltaJournal(f.deltaState(), true, true).Objective; got != e.Name+" returns in 13s" {
		t.Errorf("missing wait before credit: %q", got)
	}
	e.disengage()
	e.HP, e.Respawn, e.Returning, e.Status = 1, 0, false, ""
	checkGuardianPrompt(t, f, "sun_gate", f.wild.Delta.Tale.Title, e)
	f.warp(e.point)
	pulse(f, fieldCommand{Action: "engage:" + id})
	waitFor(t, f, func() bool { return e.HP == 0 })
	if f.Marks["guardian:"+id] != 1 {
		t.Fatal("missing Lockjaw credit")
	}
	f.warp(f.place("sun_home").point)
	for ticks := int(e.Respawn*10) + 5; ticks > 0; ticks-- {
		f.fight(.1)
	}
	if e.HP != 0 {
		t.Error("Lockjaw returned before the grate was lifted")
	}
	path := filepath.Join(t.TempDir(), "lockjaw.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	next, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if next.foe(id) != nil || next.deltaJournal(next.deltaState(), true, true).Objective != next.place("sun_gate").Name {
		t.Fatal("reload lost the clear path to the grate")
	}
	next.warp(next.place("sun_gate").point)
	if next.deltaState().Opened {
		t.Fatal("grate opened on defeat without an interaction")
	}
	v := pulse(next, fieldCommand{Action: "use:sun_gate"})
	if v.Delta == nil || !v.Delta.Opened || len(v.Events) != 1 || v.Events[0].Kind != "chime" || v.Events[0].Target != "sun_gate" {
		t.Fatalf("missing grate feedback: %+v %+v", v.Delta, v.Events)
	}
	if next.deltaOption("sun_gate") {
		t.Fatal("grate can be opened twice")
	}
	if next.Marks[deltaGrate] != 1 || next.Marks[deltaDone] != 0 {
		t.Fatal("grate interaction should leave payment with Fen")
	}
	if err := next.save(path); err != nil {
		t.Fatal(err)
	}
	next, err = testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if !next.deltaState().Opened || next.deltaStatus() != "ready" {
		t.Fatal("reload closed the grate or lost the hand-in")
	}
	next.warp(next.place("sun_home").point)
	for ticks := int(next.rules.Foes[id].Respawn*10) + 5; ticks > 0; ticks-- {
		next.fight(.1)
	}
	if next.foe(id) == nil {
		t.Fatal("Lockjaw did not return after the grate opened")
	}
}

func TestSunwashSharedSupplies(t *testing.T) {
	for _, item := range []string{"silver", "apple"} {
		t.Run(item, func(t *testing.T) {
			f := sunwashFounder(t)
			var q questDef
			for _, candidate := range f.memories {
				if candidate.Item == item {
					q = candidate
					break
				}
			}
			if q.ID == "" {
				t.Fatal("missing companion delivery")
			}
			f.questItem("accepted:"+q.ID, 1)
			f.questItem("cache:sun_bones", 1)
			f.setCount(item, q.Goal)
			f.warp(f.place("sun_spring").point)
			visit := fieldCommand{Action: "use:sun_spring"}
			pulse(f, visit)
			card := f.conversation()
			if card == nil || !strings.Contains(card.Question, q.Name) || len(card.Replies) != 2 || f.count(item) != q.Goal || f.Marks["sun_spring"] != 0 {
				t.Fatal("unreviewed repair", card, f.count(item))
			}
			f.reply("reply:" + card.Dismiss)
			if f.count(item) != q.Goal || f.Marks["sun_spring"] != 0 || f.conversation() != nil {
				t.Fatal("declining changed the spring")
			}
			pulse(f, visit)
			confirm := "reply:" + card.Replies[1].ID
			f.setCount(item, q.Goal+1)
			f.reply(confirm)
			if f.Marks["sun_spring"] != 0 || f.count(item) != q.Goal+1 {
				t.Fatal("stale confirmation spent supplies")
			}
			f.setCount(item, q.Goal)
			pulse(f, visit)
			pulse(f, fieldCommand{Action: confirm})
			f.reply(confirm)
			if f.count(item) != q.Goal-1 || f.Marks["sun_spring"] != 1 || f.conversation() != nil {
				t.Fatal("confirmed repair should spend one item")
			}
		})
	}
}

func TestSunwashWithoutMining(t *testing.T) {
	f := sunwashFounder(t)
	tracked := func(id string) {
		t.Helper()
		q := f.deltaJournal(f.deltaState(), true, true)
		if q.Action != "use:"+id || q.Label != f.place(id).Name {
			t.Fatal("wrong destination", q)
		}
	}
	visit := func(id string) {
		t.Helper()
		f.warp(f.place(id).point)
		use(t, f, id)
		waitFor(t, f, func() bool { return f.gathering == "" })
	}
	tracked("sun_red")
	visit("sun_spring")
	tracked("sun_red")
	visit("sun_red")
	tracked("sun_bones")
	visit("sun_bones")
	tracked("sun_spring")
	if f.count("silver") != 2 || f.Marks["sun_spring"] != 0 {
		t.Fatal("lost cache or premature repair")
	}
	file := filepath.Join(t.TempDir(), "cache.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	visit("sun_spring")
	if f.count("silver") != 1 || f.Marks["sun_spring"] != 1 {
		t.Fatal("missing silver repair")
	}
	var err error
	f, err = testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	if !f.take("silver", 2) {
		t.Fatal("missing cache on reload")
	}
	tracked("sun_apples")
	visit("sun_apples")
	tracked("sun_spring")
	if !f.take("apple", f.count("apple")) {
		t.Fatal("expected apples")
	}
	tracked("sun_apples")
	f.Elapsed = f.Refill["sun_apples"] + 1
	visit("sun_apples")
	before := f.count("apple")
	visit("sun_spring")
	visit("sun_spring")
	if f.Marks["sun_spring"] != 1 || f.count("apple") != before-1 || f.count("silver") != 0 || f.tradeXP("Mining") != 0 {
		t.Fatal("incorrect barter")
	}
	tracked("sun_basin")
}

func TestSunwashLicensedRoute(t *testing.T) {
	f := sunwashFounder(t)
	pulse(f, fieldCommand{Action: "trade:learn:Blacksmithing"})
	if q := f.deltaJournal(f.deltaState(), true, true); q.Action != "use:sun_ore" {
		t.Fatal("licensed route", q)
	}
}
