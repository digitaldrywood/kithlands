package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestFreshBrinTwenty(t *testing.T) {
	pilotSoloTwenty(t, "brin", "oath", pilotPlumbRoute, nil)
}

func pilotSoloTwenty(t *testing.T, origin, class string, early func(*campaign, bool), lesson func(*campaign)) {
	t.Helper()
	road := os.Getenv("KITHLANDS_FRESH_TWENTY")
	if road != "1" && road != "orchard" {
		t.Skip("set KITHLANDS_FRESH_TWENTY=1 to play the solo founder route")
	}
	for _, key := range []string{"REED", "FREIGHT", "SALT", "DIVE", "NIGHT", "MINT"} {
		t.Setenv("KITHLANDS_"+key, "1")
	}
	for _, key := range []string{"COAL", "HOUSE", "CROWN_BAIT", "HANDLINE", "PRESS"} {
		t.Setenv("KITHLANDS_"+key, "")
	}
	dir := trialBandDir(t)
	c := freshFounderPilot(t, dir, origin, class)
	f := c.f
	c.walkBackFromGrave = true
	c.planSoloHealer()
	completed := false
	defer func() {
		t.Logf("Founder result %s/%s road=%s seed=%d finished=%t clean=%t level=%d elapsed=%.1fs encounters=%d downs=%d wipes=%d", origin, class, road, f.Seed, completed, completed && !t.Failed() && c.wipes == 0, c.v.Level, c.f.Elapsed, c.encounters, c.downs, c.wipes)
	}()
	early(c, true)
	if c.v.Visiting == origin {
		c.turn("story:leave")
	}
	opening := &pilgrimage{campaign: c, prepared: true, continuous: true, trialDir: dir}
	if !f.completedOrigin(origin) {
		opening.recruit(origin)
	}
	c.visit("camp")
	t.Logf("Founder %s %s %.1fs L%d XP %d downs %d wipes %d", origin, class, f.Elapsed, c.v.Level, f.Progress.XP, c.downs, c.wipes)
	if lesson != nil {
		lesson(c)
	}
	pilotSupply(c)
	p := pilotWinterDeparture(c, "solo", false, dir)
	if !f.done("salt_wages") || f.Progress.Size != 1 || p.f != f || !p.continuous {
		p.fail("lost the solo founder before leaving the Mint")
	}
	t.Logf("Mint %.1fs L%d XP %d downs %d wipes %d", f.Elapsed, c.v.Level, f.Progress.XP, c.downs, c.wipes)
	if out := os.Getenv("KITHLANDS_DRILL_SAVES"); out != "" {
		path := filepath.Join(out, origin+"-"+class+"-mint.json")
		if err := f.writeSave(path, os.Link); err != nil {
			t.Fatal(err)
		}
	}
	end, label := "shoal_light", "Lightship"
	if road == "orchard" {
		end, label = "coal_roof", "Orchard"
		orchardPassage(p, dir, 0, bandReserve{}, true)
	} else {
		pilotShoals(p, dir, 0)
		pilotLightship(p, dir, 0)
	}
	if !f.done(end) || p.f != f || p.v.Level != 20 || f.heroLevel(origin) != 20 || f.Lineup[0] != origin || f.hero(origin).ClassID != class || f.Progress.XP < f.rules.Levels[19] {
		p.fail("incomplete solo founder journey")
	}
	t.Logf("%s %.1fs L%d XP %d combat %.1fs kills %d downs %d wipes %d", label, f.Elapsed, p.v.Level, f.Progress.XP, float64(p.combat)*fieldPulse.Seconds(), p.kills, p.downs, p.wipes)
	p.continuous = false
	p.checkpoint(origin + " " + strings.ToLower(label) + " return")
	if !p.f.done(end) || p.f.Founder != origin || p.f.heroLevel(origin) != 20 || p.f.Lineup[0] != origin || p.f.hero(origin).ClassID != class {
		p.fail("lost founder or ending on reload")
	}
	completed = true
}

func (c *campaign) reclaimFounder() {
	start := c.ticks
	c.tick("recovery:release")
	if c.v.Afterlife == nil || c.v.Afterlife.Stage != "spirit" {
		c.fail("could not release at graveyard")
	}
	if !c.f.canReclaim() {
		c.tick("recovery:walk")
	}
	for range 2400 {
		if c.f.canReclaim() || len(c.f.path) == 0 {
			break
		}
		c.tick("")
	}
	if !c.f.canReclaim() {
		c.fail("spirit could not reach the body")
	}
	c.tick("recovery:reclaim")
	if c.f.departed() || c.v.Afterlife != nil {
		c.fail("could not reclaim the body")
	}
	c.t.Logf("Reclaimed after %.1f simulated seconds at encounter %d", float64(c.ticks-start)*fieldPulse.Seconds(), c.encounters)
}

func TestFounderGraveyard(t *testing.T) {
	f := fallenCompany(t)
	c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{}), walkBackFromGrave: true}
	at := f.anchor()
	c.reclaimFounder()
	if f.anchor().dist(at) > reclaimReach || c.v.Party[0].HP <= 0 || !f.graveyards {
		t.Fatal("founder did not return to the fight")
	}
}

func freshFounderPilot(t *testing.T, dir, origin, class string) *campaign {
	t.Helper()
	var seed int64
	if raw := os.Getenv("KITHLANDS_FOUNDER_SEED"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n < 1 || n > 1<<52 {
			t.Fatalf("KITHLANDS_FOUNDER_SEED must be an integer from 1 to %d, got %q", 1<<52, raw)
		}
		seed = n
	}
	f, err := trialGame20(t).newFieldWithSeed(dir, "", seed)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Replay %s/%s: KITHLANDS_FOUNDER_MATRIX=1 KITHLANDS_FRESH_TWENTY=%s KITHLANDS_FOUNDER_SEED=%d go test -count=1 -v -run '^TestFreshFounderMatrix$/^%s$/^%s$' .", origin, class, os.Getenv("KITHLANDS_FRESH_TWENTY"), f.Seed, origin, class)
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, budget: &journeyBudget{}, pressure: &partyPressure{}, provisioned: true, collectNearby: true}
	if !c.v.Creating || len(c.v.Party) != 0 {
		t.Fatal("expected blank roster")
	}
	c.tick("create:" + origin + ":" + class + ":Dara")
	checkFounderInventory(t, c.v)
	if c.v.Level != 1 || f.soloID() != origin || f.hero(origin).ClassID != class {
		c.fail("wrong founder")
	}
	return c
}

func TestFreshFounderReplay(t *testing.T) {
	if os.Getenv("KITHLANDS_FOUNDER_MATRIX") != "1" {
		t.Skip("set KITHLANDS_FOUNDER_MATRIX=1 to verify a fresh founder replay")
	}
	dir := trialBandDir(t)
	t.Setenv("KITHLANDS_FOUNDER_SEED", "")
	first := freshFounderPilot(t, dir, "vara", "frost")
	pilotTestimonyRoute(first, true)
	t.Setenv("KITHLANDS_FOUNDER_SEED", strconv.FormatInt(first.f.Seed, 10))
	replay := freshFounderPilot(t, dir, "vara", "frost")
	if replay.f.Seed != first.f.Seed || !reflect.DeepEqual(replay.f.world, first.f.world) {
		t.Fatal("founder replay changed the world")
	}
	pilotTestimonyRoute(replay, true)
	if !reflect.DeepEqual(replay.f.expedition, first.f.expedition) {
		t.Fatal("founder replay changed the opening rewards or progress")
	}
}

func TestFreshFounderMatrix(t *testing.T) {
	if os.Getenv("KITHLANDS_FOUNDER_MATRIX") != "1" {
		t.Skip("set KITHLANDS_FOUNDER_MATRIX=1 for all solo journeys through level 20")
	}
	if os.Getenv("KITHLANDS_FRESH_TWENTY") != "orchard" {
		t.Setenv("KITHLANDS_FRESH_TWENTY", "1")
	}
	openings := map[string]func(*campaign, bool){
		"alden": func(c *campaign, _ bool) { pilotFirstWatch(c) },
	}
	for _, plan := range homelandJourneys() {
		openings[plan.home] = plan.early
	}
	openings["rook"] = func(c *campaign, early bool) { pilotNurseryJourney(c, early, false) }
	lessons := map[string]func(*campaign){
		"cleave": pilotLesson, "chain": pilotLesson, "spring": pilotLesson,
		"ward": pilotStonebreaker, "leech": pilotDuskKnight, "anchor": pilotIronbound,
		"flame": pilotEmber, "frost": pilotFrostblade, "song": pilotSkald,
		"barrier": pilotAlchemist, "bloom": pilotDruid, "oath": pilotOathkeeper,
	}
	pairs := 0
	for _, hero := range fresh(t).heroes {
		for _, class := range hero.Paths {
			pairs++
			early, lesson := openings[hero.ID], lessons[class]
			if early == nil || lesson == nil {
				t.Fatalf("missing journey for %s/%s", hero.ID, class)
			}
			t.Run(hero.ID+"/"+class, func(t *testing.T) { pilotSoloTwenty(t, hero.ID, class, early, lesson) })
		}
	}
	if pairs != 38 {
		t.Fatalf("expected 38 legal founders, got %d", pairs)
	}
}
