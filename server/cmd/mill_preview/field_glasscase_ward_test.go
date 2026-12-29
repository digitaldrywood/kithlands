package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEarnGlassWard(t *testing.T) {
	path := os.Getenv("KITHLANDS_WARD_ROAD")
	if path == "" {
		t.Skip("requires an earned level ten trio at Saffron Quay before the first Saltglass job")
	}
	p, save := earnedDrillFrom(t, fieldShared, path, "ward-road")
	c := p.campaign
	if c.f.Progress.Size != 3 || c.f.done(saltNames) || c.f.unlocked("fenn") || c.v.Level < 10 {
		c.fail("wrong Saltglass start")
	}
	t.Setenv("KITHLANDS_HOUSE", "1")
	recallDrillPilot(c)
	p.recruit("fenn")
	c.visit("camp")
	c.turn("swap:fenn")
	lead := c.f.roleIndex(healer)
	c.input(fieldCommand{Leader: &lead})
	if c.f.Lineup[c.f.Leader] != "fenn" || c.f.hero("fenn").ClassID != "barrier" {
		c.fail("missing Fenn")
	}
	pilotGlasscase(c)
	c.visit("camp")
	p.campFit()
	lead = c.f.roleIndex(tank)
	c.input(fieldCommand{Leader: &lead})
	c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: "fenn", Switch: "auto"}})
	p.checkpoint("Nell's load returned")
	save("glass")
	p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road")
	pilotSaltArrival(p, 3)
	pilotSaltDive(p, 1, 1)
	p.visit("salt_camp")
	p.campFit()
	save("dive")
	pilotNight(p, 4, 1)
	p.visit("salt_camp")
	pilotSaltWorks(p, false, 3)
	save("works")
	if c.f.heroLevel("fenn") < 12 {
		pilotSaltSound(p, false, 1, 3)
	}
	p.visit("salt_camp")
	p.checkpoint("Field Alchemist in Dry Court")
	save("ready")
	t.Logf("Fenn level %d training %d", c.f.heroLevel("fenn"), c.f.Masteries["fenn"].Training)
	if c.f.heroLevel("fenn") < 12 {
		c.fail("Fenn needs more training")
	}
}

func TestEarnedGlassWard(t *testing.T) {
	path := os.Getenv("KITHLANDS_WARD_SAVE")
	if path == "" {
		t.Skip("requires a Field Alchemist trained on the road")
	}
	for _, variant := range []string{"solo", "trio"} {
		t.Run(variant, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, path, "ward-"+variant)
			c := p.campaign
			if variant == "solo" {
				c.visit("salt_camp")
				c.turn("class:rook:oath")
				c.turn("class:alden:spring")
				c.turn("swap:fenn")
			}
			i := c.f.roleIndex(healer)
			c.input(fieldCommand{Leader: &i})
			if c.f.Lineup[c.f.Leader] != "fenn" || variant == "solo" && c.f.Progress.Size != 1 || variant == "trio" && c.f.Progress.Size != 3 {
				c.fail(fmt.Sprintf("wrong team %v", c.f.Lineup))
			}
			pilotGlassWard(p, save)
		})
	}
}

func pilotGlassWard(p *pilgrimage, save func(string)) {
	c := p.campaign
	u, base, ok := c.f.currentUtility()
	if !ok || u.ward == nil || !c.f.done(base.ID) {
		c.fail("missing glass study")
	}
	w := u.ward
	q := w.quest(c.f, base)
	start, gold, xp := c.f.Elapsed, c.f.Gold, c.f.Progress.XP
	c.acceptQuest(q.ID)
	if row := c.utilityRow(q.ID); !row.Local || row.Objective != q.Objective {
		c.fail("incorrect local directions " + row.Objective)
	}
	c.visit(q.To)
	if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, "HP") {
		c.fail("no chart")
	}
	save("chart")
	k := 0
	if strings.Contains(c.v.Council.Clue, "Hobb · 24 HP") {
		k = 1
	}
	c.tick("reply:" + c.v.Council.Replies[k].ID)
	for n := range 2 {
		a := c.v.LessonActor
		if a == nil || a.Name != w.Patients[k].Name {
			c.fail("missing bedside")
		}
		save(fmt.Sprintf("bed%d", n))
		for range 90 {
			a = c.v.LessonActor
			if a == nil {
				c.fail("deadline passed")
			}
			if !a.CanTend {
				eliteWalk(c, a.point)
				continue
			}
			if c.f.Cooldowns["mend"] <= 0 && len(c.f.path) == 0 {
				break
			}
			c.tick("")
		}
		save(fmt.Sprintf("near%d", n))
		mana := c.f.Mana[c.f.Leader]
		c.tick("mend")
		for range 25 {
			if c.v.Remaining <= 0 {
				break
			}
			c.tick("")
		}
		if c.f.Mana[c.f.Leader] >= mana {
			c.fail(fmt.Sprintf("no resource charge %.1f -> %.1f %s", mana, c.f.Mana[c.f.Leader], c.v.Message))
		}
		if n == 0 {
			p.checkpoint("First handler stable")
		}
		k = 1 - k
	}
	if c.f.progress(q) != q.Goal || c.v.LessonActor != nil {
		c.fail("unfinished triage")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	p.checkpoint("Ward key")
	if !c.f.done(q.ID) || c.f.Gold != gold || c.f.Progress.XP != xp {
		c.fail("unearned ward payment")
	}
	c.visit(q.To)
	save("service")
	if c.v.Council == nil || c.v.Council.Quest != w.Trade {
		c.fail("missing permanent exchange")
	}
	c.t.Logf("Ward only L%d size %d %.1fs", c.f.heroLevel(c.f.Lineup[c.f.Leader]), c.f.Progress.Size, c.f.Elapsed-start)
	item := w.Items[0]
	count := c.f.count(item)
	action := "reply:" + c.v.Council.Replies[0].ID
	c.tick(action)
	if c.f.count(item) != count+1 || c.f.Gold != gold-w.Price || c.f.Marks[wardIssued] != 1 || len(c.v.LootReceipt) != 2 || c.v.LootReceipt[1] != w.Sources {
		c.fail("missing first issue or replacement instructions")
	}
	p.checkpoint("Ward chest opened")
	c.visit(q.To)
	c.tick(action)
	if c.f.count(item) != count+1 || c.f.Gold != gold-w.Price || c.v.Council == nil || c.v.Council.Question != w.Give {
		c.fail("repeated first issue")
	}
	save("spare")
	c.tick("reply:" + c.v.Council.Replies[0].ID)
	save("exchange")
	c.tick("reply:" + c.v.Council.Replies[1].ID)
	if c.f.count(item) != count || c.f.Gold != gold-2*w.Price || len(c.v.LootReceipt) != 2 {
		c.fail("missing receipt or duplicated supply")
	}
	p.checkpoint("Ward exchange paid")
}

func TestGlassWard(t *testing.T) {
	for _, hero := range []string{"vara", "fenn"} {
		t.Run(hero, func(t *testing.T) {
			c := utilityPilot(t, hero, "barrier", -1)
			f := c.f
			u, base, _ := f.currentUtility()
			f.questItem("done:"+base.ID, 1)
			if len(f.appendClassUtility(nil)) != 1 {
				t.Fatal("early offer")
			}
			f.awardXP(f.rules.Levels[11] - f.Progress.XP)
			f.rest(&f.Progress)
			w := u.ward
			f.warp(f.place(w.Quest.NPC).point)
			c.v = f.frame(false)
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "ward.json")}
			pilotGlassWard(p, func(string) {})
			checkWardExchange(c, w)
		})
	}
}

func TestGlassWardRetry(t *testing.T) {
	c := utilityPilot(t, "vara", "barrier", -1)
	f := c.f
	u, base, _ := f.currentUtility()
	f.awardXP(f.rules.Levels[11] - f.Progress.XP)
	f.rest(&f.Progress)
	w := u.ward
	q := w.quest(f, base)
	f.warp(f.place(q.NPC).point)
	if f.questAction("quest:accept:" + q.ID) {
		t.Fatal("no prerequisite")
	}
	f.questItem("done:"+base.ID, 1)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("no ward")
	}
	f.warp(f.place(q.To).point)
	f = reloadOrders(t, f)
	pick := func(n int) string {
		t.Helper()
		use(t, f, q.To)
		card := f.utilityCard()
		if card == nil || len(card.Replies) <= n {
			t.Fatal("missing patient choice")
		}
		action := "reply:" + card.Replies[n].ID
		f.reply(action)
		return action
	}
	first := int(f.Seed & 1)
	pick(1 - first)
	f.warp(w.Patients[1-first].point)
	f.castMend(12, true)
	f.castMendFor(12, false, "vara")
	if f.Marks[q.Event+":saved"] != 0 {
		t.Fatal("automatic or directed heal credited")
	}
	f.cast("mend")
	f.advanceManualCasts(2)
	if f.Marks[q.Event+":saved"] != 2-first {
		t.Fatal("did not treat selected patient")
	}
	f.Elapsed += 6.1
	f = reloadOrders(t, f)
	if f.lessonActor() != nil || f.progress(q) > 0 || f.appendClassUtility(nil)[1].Objective != w.Retry {
		t.Fatal("late rescue succeeded or lost retry")
	}
	f.warp(f.place(q.To).point)
	pick(first)
	if a := f.lessonActor(); a == nil || a.Name != w.Patients[first].Name || a.CanTend {
		t.Fatal("retry did not reset chart", a)
	}
	before := f.Mana[f.Leader]
	f.cast("mend")
	f.advanceManualCasts(2)
	if f.Marks[q.Event+":saved"] > 0 || f.Mana[f.Leader] != before {
		t.Fatal("treated out of range")
	}
	old := pick(1)
	f.reply(old)
	if f.lessonActor() != nil || f.Marks[q.Event+":start"] != 0 {
		t.Fatal("could not hand back")
	}
}

func checkWardExchange(c *campaign, w *glassWard) {
	c.t.Helper()
	f := c.f
	from, to := w.Items[0], w.Items[1]
	f.give(from, 1)
	count, want := f.count(from), f.count(to)
	f.Gold = w.Price - 1
	c.utilityUse(w.Quest.To, 0)
	c.tick("reply:" + c.v.Council.Replies[1].ID)
	if f.count(from) != count || f.count(to) != want || f.Gold != w.Price-1 {
		c.fail("unpaid exchange")
	}
	f.Gold = w.Price
	c.utilityUse(w.Quest.To, 0)
	action := "reply:" + c.v.Council.Replies[1].ID
	c.tick(action)
	c.visit(w.Quest.To)
	c.tick(action)
	if f.count(from) != count-1 || f.count(to) != want+1 || f.Gold != 0 {
		c.fail("wrong exchange cost")
	}
}

func TestGlassWardFull(t *testing.T) {
	c := utilityPilot(t, "fenn", "barrier", -1)
	f := c.f
	f.awardXP(f.rules.Levels[11] - f.Progress.XP)
	u, base, _ := f.currentUtility()
	w := u.ward
	q := w.quest(f, base)
	f.questItem("done:"+base.ID, 1)
	f.questItem("done:"+q.ID, 1)
	f.warp(f.place(q.To).point)
	for i := 0; i < 100 && !f.bagFull(companyBag); i++ {
		f.rollGear("", 1)
	}
	gear := len(f.Equipment)
	f.Gold = w.Price - 1
	c.v = f.frame(false)
	c.utilityUse(q.To, 2)
	if f.Marks[wardIssued] != 0 || f.count(w.Items[2]) != 0 || f.Gold != w.Price-1 {
		t.Fatal("failed purchase consumed allowance")
	}
	f.Gold = 3 * w.Price
	c.utilityUse(q.To, 2)
	c.utilityUse(q.To, 2)
	c.tick("reply:" + c.v.Council.Replies[1].ID)
	if !f.bagFull(companyBag) || len(f.Equipment) != gear || f.count(w.Items[2]) != 0 || f.count(w.Items[1]) != 1 || f.Gold != w.Price {
		t.Fatal("ward supplies changed gear slots or lost goods")
	}
}
