package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestEarnedBasinNavigation(t *testing.T) {
	dir := frontierBandDir(t)
	g, _ := frontierGame(t, dir)
	for _, name := range []string{"LIGHT-arrival", "solo-level24", "active-level24"} {
		t.Run(name, func(t *testing.T) {
			root := os.Getenv("KITHLANDS_BASIN_TIERS")
			wood := name != "LIGHT-arrival"
			if wood {
				root = os.Getenv("KITHLANDS_BASIN_WOOD")
			}
			if root == "" {
				t.Skip("requires an earned Basin entry from the Shelf or Wood")
			}
			p, save := earnedDrillWithGame(t, g, dir, filepath.Join(root, name+".json"), name)
			c, f := p.campaign, p.f
			p.continuous = true
			c.collectNearby = true
			c.pressure = &partyPressure{}
			side := 1
			if name == "solo-level24" {
				side = 0
			}
			if f.Progress.Size != 1+2*side || !f.basinAccess() || f.done("basin_fry") || f.Marks["accepted:basin_fry"] != 0 {
				t.Fatal("need a first Basin visit")
			}
			if wood {
				if f.level() != 24 || !f.done("wood_line") || !f.near(f.place(woodHome)) {
					t.Fatal("expected level 24 at the Wood punt")
				}
				pierChoice(c, woodHome, ":punt")
			} else if f.level() != 25 || !f.done(shelfWatch) || f.TrialReserveID != "" {
				t.Fatal("expected a native level 25 team")
			}
			if !f.inBasin(f.anchor()) {
				t.Fatal("missed Basin landing")
			}
			start := f.Progress.XP
			c.turn("pin:auto")
			pilotBasinUntil(p, dir, name, side, 0, false, basinGrist)
			next := basinGrist
			if f.level() >= 25 {
				next = pilotBasinRescue(p, dir, name, side, save)
			}
			if c.wipes != 0 || c.f != f || f.done("basin_jaw") || f.Marks[basinTrap] != 0 || f.foe(basinWeirjaw) != nil {
				c.fail("lost non-elite path")
			}
			credited := 0
			for i, j := range f.secondToll.basin.Jobs[:next] {
				if i == basinBounty {
					continue
				}
				if !f.done(j.Quest.ID) {
					c.fail("missing credit " + j.Quest.ID)
				}
				credited += f.PaidQuests[j.Quest.ID].XP
			}
			if credited <= 0 || f.Progress.XP-start < credited {
				c.fail("inconsistent XP")
			}
			q := f.secondToll.basin.Jobs[next].Quest
			unlocked := slices.ContainsFunc(f.basinBook(nil), func(v questDef) bool { return v.ID == q.ID })
			if unlocked != (f.level() >= q.Level) {
				c.fail("incorrect eligibility " + q.ID)
			}
			t.Logf("L%d XP %d to %d, hand-ins %d, other %d, next %s L%d gap %d", f.level(), start, f.Progress.XP, credited, f.Progress.XP-start-credited, q.ID, q.Level, max(0, f.rules.Levels[q.Level-1]-f.Progress.XP))
			reportPassage(t, "Basin route", c)
			save("stop")
			p.continuous = false
			trialCheckpoint(p, dir)
			c.visit(basinBack)
			if c.v.Council == nil {
				c.fail("missing return boat")
			}
			line := c.v.Council.Clue
			if !unlocked && (next == basinGrist || next == basinRelief) && !strings.Contains(line, fmt.Sprint(q.Level)) {
				c.fail("missing return level " + line)
			}
			save("lead")
			replyPier(c, basinBack, ":return")
			if c.f.inBasin(c.f.anchor()) {
				c.fail("no ride back")
			}
			if !wood && next == basinRelief {
				d := &c.f.secondToll.basin
				j := c.f.secondToll.shelf.Jobs[netBowls]
				if !strings.Contains(line, j.Quest.Name) || !strings.Contains(line, d.Boat.Sheltered[side]) || c.f.Marks[basinRescued] != side+1 {
					c.fail("lost rescue lead " + line)
				}
				p.continuous = true
				c.acceptQuest(j.Quest.ID)
				for n := range j.Steps {
					s := c.f.shelfStep(netBowls, n)
					mintGuide(p, j.Quest.ID, s.Site, true)
					pierChoice(c, s.Site, ":"+c.f.shelfToken(netBowls, n)+fmt.Sprint(s.Correct))
				}
				c.visit(j.Quest.NPC)
				c.claim(j.Quest.ID)
				if c.f.level() < q.Level {
					c.fail("insufficient shore work")
				}
				pierChoice(c, shelfBack, ":punt")
				if c.f.Marks[basinRescued] != side+1 || c.f.basinShoreLead(basinRelief) != "" {
					c.fail("lost patient or stale advice")
				}
				pilotBasinCrossing(p, dir, name, side, basinRelief)
				if !c.f.done(q.ID) || c.f.Marks[basinRescued] != 3 || c.f.done("basin_jaw") || c.wipes != 0 {
					c.fail("lost second crossing")
				}
				save("relief")
				reportPassage(t, "Both families after shore lead", c)
				p.continuous = false
				trialCheckpoint(p, dir)
				pierChoice(c, basinBack, ":return")
			}
		})
	}
}

func pilotBasinRescue(p *pilgrimage, dir, name string, side int, save func(string)) int {
	pilotBasinLeg(p, dir, name, side, 0, false, basinGrist, basinBounty)
	c := p.campaign
	for _, i := range []int{basinWrap, basinBoat, basinRelief} {
		j := c.f.secondToll.basin.Jobs[i]
		q := j.Quest
		if c.f.level() < q.Level {
			return i
		}
		pilotBasinCrossing(p, dir, name, side, i)
		if save != nil {
			save(q.ID)
		}
	}
	return basinTow
}

func pilotBasinCrossing(p *pilgrimage, dir, name string, side, i int) {
	c := p.campaign
	j := c.f.secondToll.basin.Jobs[i]
	q := j.Quest
	c.acceptQuest(q.ID)
	for n := range j.Steps {
		s := c.f.basinStep(i, n)
		mintGuide(p, q.ID, s.Site, true)
		press := func(k int) { pierChoice(c, s.Site, fmt.Sprintf(":%d:%d:%d", i, n, k)) }
		if i == basinWrap {
			press(s.Correct)
		} else {
			pilotBoat(p, dir, name, i, n, side, s, press)
		}
		if c.f.progress(q) != n+1 {
			c.fail("lost rescue step " + s.Site)
		}
	}
	mintGuide(p, q.ID, q.NPC, true)
	c.visit(q.NPC)
	c.claim(q.ID)
}

func TestEarnedBasinKitchen(t *testing.T) {
	root := os.Getenv("KITHLANDS_BASIN_UPPER")
	if root == "" {
		t.Skip("requires solo and active saves after both rescues")
	}
	dir := frontierBandDir(t)
	g, _ := frontierGame(t, dir)
	for side, name := range []string{"solo", "active"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillWithGame(t, g, dir, filepath.Join(root, "upper-"+name+"-level26.json"), name)
			p.continuous = true
			p.pressure = &partyPressure{}
			offer := p.f.secondToll.basin.Sieve.Offers[side]
			before := p.f.count(offer.Gift)
			pilotBasinKitchenRun(p, dir, side, save)
			reportPassage(t, "Tow delivered", p.campaign)
			p.continuous = false
			trialCheckpoint(p, dir)
			if p.f.Marks[sieveSupper] != 1 || p.f.count(offer.Gift) != before+1 {
				p.fail("supper lost after tow")
			}
		})
	}
}

func pilotBasinKitchen(p *pilgrimage, dir string, side int) {
	pilotBasinKitchenRun(p, dir, side, func(string) {})
}

func pilotBasinKitchenRun(p *pilgrimage, dir string, side int, save func(string)) {
	c, f := p.campaign, p.f
	t := c.t
	t.Helper()
	if !p.continuous {
		c.fail("expected continuous upper Basin route")
	}
	previous := c.collectNearby
	defer func() { c.collectNearby = previous }()
	kills, wipes := c.kills, c.wipes
	c.collectNearby = true
	if f.Progress.Size != 1+2*side || f.level() != 26 || !f.done("basin_relief") || f.done(sieveQuest) || f.done("basin_jaw") {
		t.Fatal("expected a level 26 crew after both rescues")
	}
	start := f.Progress.XP
	c.turn("pin:auto")
	d := &f.secondToll.basin
	if f.basinShoreLead(basinTow) != fmt.Sprintf(d.Sieve.Lead, d.Jobs[basinTow].Quest.Level) || slices.ContainsFunc(f.basinBook(nil), func(q questDef) bool { return q.ID == d.Jobs[basinTow].Quest.ID }) {
		c.fail("missing lead before tow opens")
	}
	pilotSieve(p, dir, []string{"release", "fight"}[side], save)
	offer := f.secondToll.basin.Sieve.Offers[side]
	if c.f != f || c.wipes != wipes || c.kills-kills != side || !f.done(sieveQuest) || f.done("basin_jaw") || f.foe(basinWeirjaw) != nil {
		c.fail("lost non-elite route")
	}
	t.Logf("kitchen L%d XP %d to %d, %d to 27, %s needs %s (%d owned)", f.level(), start, f.Progress.XP, f.rules.Levels[26]-f.Progress.XP, offer.Gift, offer.Item, f.count(offer.Item))
	before := f.count(offer.Gift)
	replyPier(c, sieveKiln, ":supper")
	if f.count(offer.Gift) != before+1 || f.Marks[sieveSupper] != 1 {
		c.fail("missing supper")
	}
	if f.level() < d.Jobs[basinTow].Quest.Level {
		c.visit(basinBack)
		shore := f.shoalIndex(basinFrom)
		offer := f.basinShoreOffer(basinTow, shore)
		if offer.ID == "" {
			offer = f.basinShoreOffer(basinTow, 1-shore)
		}
		if offer.ID == "" || c.v.Council == nil || !strings.Contains(c.v.Council.Clue, offer.Name) {
			c.fail("missing tow lead for " + offer.ID)
		}
		save("lead")
		replyPier(c, basinBack, ":return")
		save("shore")
		if f.inWood(f.anchor()) {
			pierChoice(c, woodHome, ":cross")
			pierChoice(c, shelfSail, ":cross")
		}
		pilotTowApproach(p, dir, side, save)
	}
	if c.f != f || !f.inBasin(f.anchor()) || f.level() != 27 || c.wipes != wipes || f.done("basin_jaw") || f.done(kiteQuest) || f.foe(brassRoarer) != nil {
		c.fail("did not unlock tow without the elite branches")
	}
	t.Logf("Tow unlocked at %d XP, %d past 27", f.Progress.XP, f.Progress.XP-f.rules.Levels[26])
	save("tow")
	pilotTowRun(p, dir, 1+side, save)
	if c.f != f || f.Marks[towLost] != 0 || !f.done(d.Jobs[basinTow].Quest.ID) || c.wipes != wipes {
		c.fail("lost load on tow")
	}
	t.Logf("Tow delivered at %d XP, %d short of 28", f.Progress.XP, f.rules.Levels[27]-f.Progress.XP)
}

func pilotTowApproach(p *pilgrimage, dir string, side int, save func(string)) {
	c, f := p.campaign, p.f
	for _, i := range []int{mereRace, kiteFirst, havenList} {
		if f.level() >= f.secondToll.basin.Jobs[basinTow].Quest.Level {
			pierChoice(c, shelfBack, ":punt")
			return
		}
		q := f.secondToll.shelf.Jobs[i].Quest
		c.acceptQuest(q.ID)
		for n := range q.Goal {
			s := f.shelfStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			k := s.Correct
			if i == mereRace && n == 2 || i == havenList && n == 1 {
				k = side
			}
			pierChoice(c, s.Site, ":"+f.shelfToken(i, n)+fmt.Sprint(k))
		}
		c.visit(q.NPC)
		c.claim(q.ID)
	}
	save("manifest")
	if f.level() >= f.secondToll.basin.Jobs[basinTow].Quest.Level {
		pierChoice(c, shelfBack, ":punt")
		return
	}
	pierChoice(c, shelfBack, ":cross")
	pierChoice(c, woodCart, ":cross")
	jobs := []int{11, 17, 18, 19, pullIndex}
	projected := f.Progress.XP
	for _, i := range jobs {
		q := f.secondToll.wood.Jobs[i].Quest
		projected += f.questXP(q.Level, q.XP)
	}
	if projected < f.nextLevelXP() {
		jobs = slices.Insert(jobs, 1, 12)
	}
	for _, i := range jobs {
		if i == pullIndex {
			pilotBellPull(p, dir, save, false)
			break
		}
		pilotTowWoodJob(p, side, i)
	}
	save("marit")
	pierChoice(c, woodHome, ":punt")
}

func pilotTowWoodJob(p *pilgrimage, side, i int) {
	c, f := p.campaign, p.f
	q := f.secondToll.wood.Jobs[i].Quest
	c.acceptQuest(q.ID)
	for n := range q.Goal {
		s := f.woodStep(i, n)
		mintGuide(p, q.ID, s.Site, true)
		k := s.Correct
		switch {
		case i == 11 && n == 1 || i == 12 && n == 0:
			k = f.ridgeOutlet()
		case i == 18 && n == 0:
			k = side
		case i == 18 && n == 1 && side == 1:
			c.collectNearby = false
			fightPip(c, q)
			c.collectNearby = true
			continue
		case i == 19 && n > 0:
			k = side
		}
		pierChoice(c, s.Site, ":"+f.woodToken(i, n, k))
	}
	c.visit(q.NPC)
	c.claim(q.ID)
}

func TestEarnedTowReturn(t *testing.T) {
	root := os.Getenv("KITHLANDS_TOW_RETURNS")
	if root == "" {
		t.Skip("set KITHLANDS_TOW_RETURNS to the four fresh tow deliveries")
	}
	dir := frontierBandDir(t)
	g, _ := frontierGame(t, dir)
	for _, road := range []string{"Lightship", "Orchard"} {
		for side, party := range []string{"solo", "trio"} {
			name := road + "-" + party
			t.Run(name, func(t *testing.T) {
				p, save := earnedDrillWithGame(t, g, dir, filepath.Join(root, name+"-tow.json"), name)
				c, f := p.campaign, p.f
				if !f.done("basin_tow") || f.done("basin_comb") || f.level() != 27 || f.Progress.Size != 1+2*side {
					t.Fatal("expected earned Pole Reach delivery")
				}
				p.continuous = true
				c.collectNearby = true
				c.provisioned = true
				c.pressure = &partyPressure{}
				pilotTowReturn(p, dir, side, save)
				p.continuous = false
				trialCheckpoint(p, dir)
				if !p.f.done(combQuest) || p.f.Marks[combCut] != f.Marks[combCut] || p.f.Progress.XP != f.Progress.XP {
					t.Fatal("lost fish ladder on return")
				}
				save("return")
			})
		}
	}
}

func pilotTowReturn(p *pilgrimage, dir string, side int, save func(string)) {
	c, f := p.campaign, p.f
	t, kills := c.t, c.kills
	start, xp := f.Elapsed, f.Progress.XP
	offer := f.basinShoreOffer(basinComb, f.shoalIndex(basinFrom))
	if offer.ID == "" || !strings.Contains(f.basinShoreLead(basinComb), offer.Name) {
		c.fail("missing next shore job")
	}
	pierChoice(c, basinBack, ":return")
	if f.inShelf(f.anchor()) {
		pierChoice(c, shelfBack, ":cross")
		pierChoice(c, woodCart, ":cross")
	}
	pilotWhale(p, dir, 0, side, "")
	if !f.done("wood_batch") {
		pilotGarthBatch(p, side)
	}
	pierChoice(c, f.woodCradle(false), ":cross")
	for i := 5; i <= 7; i++ {
		if !f.done(f.secondToll.wood.Jobs[i].Quest.ID) {
			pilotBarrelJob(p, side, i)
		}
	}
	runRootboundWell(p, dir, 0, f.Marks[woodShaft]-1)
	projected := f.Progress.XP
	for _, i := range shelfReturnJobs() {
		q := f.secondToll.shelf.Jobs[i].Quest
		if !f.done(q.ID) {
			projected += f.questXP(q.Level, q.XP)
		}
	}
	if projected < f.rules.Levels[27] && !f.done("wood_span") {
		pilotTowWoodJob(p, side, 12)
	}
	pierChoice(c, f.woodCradle(true), ":cross")
	whaleReunion(p, dir, 0, side, "")
	pilotShelfReturn(p, side)
	pierChoice(c, shelfBack, ":punt")
	t.Logf("Return %.1fs XP %d gain %d margin %d kills %d", f.Elapsed-start, f.Progress.XP, f.Progress.XP-xp, f.Progress.XP-f.rules.Levels[27], c.kills-kills)

	if c.f != f || !p.continuous || f.level() < 28 || !f.inBasin(f.anchor()) || f.Marks[whaleAddress] != side+1 || !f.done("wood_graft") || f.done("wood_drawroot") || f.done(kiteQuest) || c.wipes > 0 {
		c.fail("lost return to Doss")
	}
	save("ladder")
	pilotCombRun(p, dir, 0)
	if c.f != f || !f.done(combQuest) || f.Marks[combCut] != f.Marks[basinFirst] || c.wipes > 0 {
		c.fail("lost fish ladder")
	}
}

func shelfReturnJobs() []int {
	return []int{mereRace, kiteFirst, kiteMimic, havenList, havenSound}
}

func pilotShelfReturn(p *pilgrimage, side int) {
	c, f := p.campaign, p.f
	for _, i := range shelfReturnJobs() {
		q := f.secondToll.shelf.Jobs[i].Quest
		if f.done(q.ID) {
			continue
		}
		c.acceptQuest(q.ID)
		for n := range q.Goal {
			s := f.shelfStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			k := s.Correct
			if i == mereRace && n == 2 || i == kiteMimic && n == 0 || i == havenList && n == 1 {
				k = side
			}
			pierChoice(c, s.Site, ":"+f.shelfToken(i, n)+fmt.Sprint(k))
		}
		c.visit(q.NPC)
		c.claim(q.ID)
	}
}

func pilotGarthBatch(p *pilgrimage, side int) {
	c, f := p.campaign, p.f
	q := f.secondToll.wood.Jobs[15].Quest
	c.acceptQuest(q.ID)
	for n := range q.Goal {
		s := f.woodStep(15, n)
		mintGuide(p, q.ID, s.Site, true)
		k := 0
		if n == 0 {
			k = side
		} else if n == 2 {
			k = 1 - side
		}
		pierChoice(c, s.Site, ":"+f.woodToken(15, n, k))
	}
	c.visit(q.NPC)
	c.claim(q.ID)
}

func TestEarnedShoreTracker(t *testing.T) {
	root := os.Getenv("KITHLANDS_TOW_RETURNS")
	if root == "" {
		t.Skip("requires earned Pole Reach deliveries")
	}
	dir := frontierBandDir(t)
	g, _ := frontierGame(t, dir)
	for _, name := range []string{"Lightship-solo", "Lightship-trio", "Orchard-solo", "Orchard-trio"} {
		t.Run(name, func(t *testing.T) {
			p, _ := earnedDrillWithGame(t, g, dir, filepath.Join(root, name+"-tow.json"), name)
			c, f := p.campaign, p.f
			c.turn("pin:auto")
			offer := f.basinShoreOffer(basinComb, f.shoalIndex(basinFrom))
			assertOffer := func() {
				row := mintGuideEntry(t, c.v, offer.ID)
				if offer.ID == "" || !row.Offer || !strings.Contains(f.basinShoreLead(basinComb), offer.Name) || c.v.Guidance != offer.ID || c.v.Pinned != "" {
					t.Fatalf("shore %s, guidance %s pin %s", offer.ID, c.v.Guidance, c.v.Pinned)
				}
			}
			assertOffer()
			if row := mintGuideEntry(t, c.v, offer.ID); row.Action != "use:"+basinBack {
				t.Fatal("missing punt", row.Action)
			}
			c.turn("tracking:off")
			if !c.v.HideObjective {
				t.Fatal("lost hidden tracker")
			}
			c.turn("tracking:on")
			assertOffer()
			pierChoice(c, basinBack, ":return")
			assertOffer()
			if row := mintGuideEntry(t, c.v, offer.ID); !row.Local || row.Action == "use:"+basinBack {
				t.Fatal("did not reach shore", row.Action)
			}
			c.turn("pin:" + offer.ID)
			trialCheckpoint(p, dir)
			if c.v.Pinned != offer.ID {
				t.Fatal("lost explicit pin")
			}
		})
	}
}
