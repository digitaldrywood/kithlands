package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func troutPull(v fieldFrame, site string) string {
	for _, card := range v.Angling {
		if card.ID != site || card.Command == "" {
			continue
		}
		if strings.HasPrefix(card.First, "Land") || card.Tension+card.Pull < 4 {
			return card.Command + "a"
		}
		return card.Command + "b"
	}
	return ""
}

func pilotFishing(c *campaign) {
	c.t.Helper()
	f := c.f
	q, ok := f.fishingQuest()
	if !ok {
		c.fail("no level 3 fishing lesson")
	}
	hero := f.Lineup[f.Leader]
	slots := f.primaries(hero)
	start, gold, skill := f.Elapsed, f.Gold, f.tradeXP("Fishing")
	c.acceptQuest(q.ID)
	shop := func(item string) {
		if f.count(item) > 0 {
			return
		}
		if !f.near(f.place("market")) {
			c.visit("market")
		}
		c.turn("buy:" + item)
		if f.count(item) == 0 {
			c.fail("no " + item + " for fly or supper")
		}
	}
	batch := func(id string) {
		for _, r := range c.v.Recipes {
			if r.ID != id || !r.CanMake {
				continue
			}
			cmd, review := "make:"+r.ID, r.BatchReview
			if r.Reserved {
				cmd, review = "make:keep:"+r.ID, r.KeepReview
			}
			if review != nil {
				cmd = review.Command
			}
			c.turn(cmd)
			return
		}
		c.fail("missing recipe " + id)
	}
	shop("flax")
	shop("sage")
	c.visit("bench")
	batch("field_fly")
	if !f.Prepared["Fishing"] {
		c.turn("prepare:Fishing:pack")
	}
	if f.progress(q) != 1 || !f.Prepared["Fishing"] {
		c.fail("fly not ready")
	}
	site := "millrace"
	if f.Refill[site] > f.Elapsed && f.Refill["crossing"] <= f.Elapsed {
		site = "crossing"
	}
	item := f.economy.Nodes[site].Item
	scale, fish := f.count("opalscale"), f.count(item)
	c.visit(site)
	for range 60 {
		if f.gathering == "" {
			break
		}
		c.tick("")
	}
	if f.count("opalscale") <= scale || f.count(item) <= fish || f.progress(q) != 2 {
		c.fail("no first cast")
	}
	first := f.count(item)
	for range 8 {
		if f.progress(q) == q.Goal {
			break
		}
		cmd := troutPull(c.v, site)
		if cmd == "" {
			c.fail("no second bite beside " + site)
		}
		c.turn(cmd)
	}
	if f.progress(q) != q.Goal || f.count(item) <= first {
		c.fail("failed to land second bite")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	recipe, herb := "broth", "mint"
	if item == "trout" {
		recipe, herb = "fish", "sage"
	}
	shop(herb)
	c.visit("hearth")
	(&pilgrimage{campaign: c}).learnSecondary("Cooking")
	kept := f.count(item)
	batch(recipe)
	if f.count(item) != kept-1 || f.count(item) <= fish || !slices.Equal(slots, f.primaries(hero)) {
		c.fail("catch not kept and cooked or primary slots changed")
	}
	paid := f.PaidQuests[q.ID]
	c.t.Logf("Fishing %s · %.1fs, %d → %d practice, kept %d %s after cooking %s, %d primary slots, earned %d XP and %d gold, net %d gold", hero, f.Elapsed-start, skill, f.tradeXP("Fishing"), f.count(item)-fish, item, recipe, len(slots), paid.XP, paid.Gold, f.Gold-gold)
	c.visit("camp")
}

func TestPilotChime(t *testing.T) {
	src := os.Getenv("KITHLANDS_CHIME_REPLAY")
	if src == "" {
		t.Skip("requires an earned solo save at camp, L12 or higher")
	}
	path := restSaveCopy(t, src)
	c := restReplay(t, path)
	c.dodgeWarnings = true
	p := &pilgrimage{campaign: c, path: path}
	proof := func(label string) {
		if dir := os.Getenv("KITHLANDS_CHIME_PROOF"); dir != "" {
			if err := p.f.save(filepath.Join(dir, label+".json")); err != nil {
				t.Fatal(err)
			}
		}
	}
	pilotFishing(c)
	l := p.f.fishingLesson.Release
	r := l.unlock
	if p.f.tradeLevel(r.Profession) < r.Level {
		p.route("market", "buy:flax", "buy:sage", "bench", "make:field_fly")
	}
	q, ok := p.f.releaseQuest()
	if !ok || p.f.knowsPattern(r) {
		t.Fatal("missing release challenge", p.f.tradeXP(r.Profession))
	}
	start, gold := p.f.Elapsed, p.f.Gold
	c.acceptQuest(q.ID)
	proof("accepted")
	p.visit(q.To)
	for range 60 {
		if p.f.gathering == "" {
			break
		}
		p.tick("")
	}
	if p.f.Lines[q.To].ReleaseFor != q.ID || p.f.count("pike") == 0 {
		p.fail("no silver pike")
	}
	hook := p.f.Lines[q.To]
	water := p.f.economy.Husbandry.Waters[q.To]
	fish, scales := p.f.count("pike"), p.f.count("opalscale")
	for i := range water.Pulls {
		if i == 2 {
			p.checkpoint("On the line")
		}
		cmd := troutPull(p.v, q.To)
		if cmd == "" {
			p.fail("lost pike")
		}
		p.turn(cmd)
	}
	release := p.f.Lines[q.To]
	if release.Marks < water.Marks {
		p.fail("lost steady line")
	}
	proof("release")
	cmd := troutPull(p.v, q.To)
	if !strings.HasSuffix(cmd, "a") {
		p.fail("cannot land")
	}
	p.turn(strings.TrimSuffix(cmd, "a") + "b")
	if p.f.progress(q) != 1 || p.f.count("pike") != fish || p.f.count("opalscale") != scales+1 || p.f.knowsPattern(r) {
		p.fail("no release credit")
	}
	p.visit(q.NPC)
	proof("ready")
	c.claim(q.ID)
	p.checkpoint("Pattern learned")
	if !p.f.knowsPattern(r) {
		p.fail("lost pattern")
	}
	p.visit("bench")
	proof("bench")
	before := p.f.count(r.Output)
	p.turn("make:" + r.ID)
	if p.f.count(r.Output) != before+1 || p.f.count("pike") != fish-1 || p.f.count("opalscale") != scales {
		p.fail("no chime")
	}
	p.turn("consume:" + r.Output)
	if p.f.count(r.Output) != before+1 {
		p.fail("healthy use")
	}
	proof("packed")
	t.Logf("Chime L%d %.1fs %d→%d gold %d/%d steady pulls (offset %d), relinquished %d pike", p.v.Level, p.f.Elapsed-start, gold, p.f.Gold, release.Marks, len(water.Pulls), hook.Offset, water.Land)
	p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
	key := "disease:" + p.f.Lineup[0]
	spent := false
	restPullWith(c, "dive_snuffer", func() {
		if spent || p.v.Target != "dive_snuffer" {
			p.fight()
			return
		}
		if left := p.f.Cooldowns[key]; left > 0 && !p.f.channeling(0) {
			proof("fever")
			healing := p.f.afterWound(0, 100)
			p.tick("consume:" + r.Output)
			if p.f.Cooldowns[key] > 0 || p.f.count(r.Output) != before || healing >= p.f.afterWound(0, 100) {
				p.fail("disease persisted")
			}
			t.Logf("Ring against %s · %.1fs disease lifted, healing per 100 %d→%d", p.v.Target, left, healing, p.f.afterWound(0, 100))
			spent = true
		} else {
			p.tick("")
		}
	})
	if !spent || p.downs > 0 {
		p.fail("no cure")
	}
	p.checkpoint("Recovered")
	proof("recovered")
}
