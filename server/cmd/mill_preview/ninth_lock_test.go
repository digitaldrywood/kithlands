package main

import (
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

func TestNinthLockParty(t *testing.T) {
	t.Run("ordinary", func(t *testing.T) { lockPassage(t, false) })
	t.Run("regroup", func(t *testing.T) { lockPassage(t, true) })
}

func lockPassage(t *testing.T, exerciseDefeat bool) {
	t.Helper()
	c := lockCampaign(t)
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
		p.turn("quest:accept:" + q.ID)
		if q.Item != "" && p.f.count(q.Item) < q.Goal {
			p.collectWick(q)
		}
		for _, w := range q.Witnesses {
			p.visit(w.NPC)
			p.turn("reply:topic:" + q.ID)
			p.turn("reply:witness:" + q.ID)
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

func (c *campaign) collectWick(q questDef) {
	c.t.Helper()
	for _, id := range []string{"roads", "brine_down", "rowan_down", "clinker_down", "sun_road"} {
		c.visit(id)
	}
	for range 15 {
		if c.f.count(q.Item) >= q.Goal {
			break
		}
		if !c.f.hasProfession("Herbalism") && c.f.foe(q.Salvage[0]) != nil {
			c.turn("engage:" + q.Salvage[0])
		}
		c.visit(q.To)
	}
	if c.f.count(q.Item) < q.Goal {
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
			if trade == "salvage" {
				f.Studies = map[string]heroStudy{}
			}
			f.AutoLoot = true
			f.warp(f.place("hermit").point)
			c.turn("quest:accept:wick")
			q := f.court.Dock.Homecoming[1]
			c.collectWick(q)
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
	c.turn("use:" + lift)
	if !f.inLock() || f.lockDest() != lockPrefix+w.ID+"_cross" {
		t.Fatal("lost the rescue on re-entry")
	}
	f.Lock.Captains[1] = id
	if f.validLock(&f.expedition) {
		t.Fatal("accepted invalid second captain")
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
			f.give(q.Item, q.Goal)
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
			f.questSite(f.place(w.NPC))
			f.reply("reply:topic:" + q.ID)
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
		for _, row := range frame.Quests {
			if row.ID == q.ID && row.Done && strings.Contains(row.Description, f.hero(f.Lock.Captains[i]).Name) {
				found = true
			}
		}
		if !found || frame.Boats != 3+i*2 {
			t.Fatal("missing pilot or fleet", q.ID, frame.Boats)
		}
	}
}
