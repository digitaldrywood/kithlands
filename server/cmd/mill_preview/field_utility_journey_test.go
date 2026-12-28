package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestEarnedUtilityJourney(t *testing.T) {
	if testing.Short() {
		t.Skip("level ten journey")
	}
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, "")
	if err != nil {
		t.Fatal(err)
	}
	p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}, profiles: true, path: filepath.Join(t.TempDir(), "lessons.json")}
	p.pressure = &partyPressure{}
	t.Log("Encounter columns: party size, player level, highest enemy level, enemy, seconds, minimum HP percent, attacks, hits taken, hits for 1–2, damage taken, direct healing, passive healing, prior recovery, minimum healer mana, direct heal events, encounter")
	p.tick("create:kest:anchor")
	p.turn("guide:seen")
	p.origins([3]string{"kest", "rook", "mira"})
	for i, route := range []func(*campaign){pilotRoost, pilotNursery, pilotApiary} {
		p.visit("camp")
		p.turn("story:visit:" + p.f.Lineup[i])
		route(p.campaign)
		p.turn("story:leave")
	}
	p.checkpoint("Homeland visits")
	p.vale()
	p.reachCourt()
	p.fightVesper()
	p.route("amber_return", "hermit", "quest:vesper", "quest:queen", "market", "buy:flax", "bench", "make:quest_cloth", "farmer", "quest:cloth")
	p.patrolQuests("")
	p.visit("camp")
	p.checkpoint("After Vesper")
	p.visit("roads")
	for _, r := range p.f.wild.Regions {
		for n, step := range r.Steps {
			for tries := 0; tries < 4 && p.f.wildStep(r) == n; tries++ {
				if step.Source != "" && (tries == 0 || !p.f.hasRouteSupply(step)) {
					p.visit(step.Source)
				}
				p.visit(step.Site)
				p.answerWildStory(r, n)
			}
			if p.f.wildStep(r) != n+1 {
				p.fail("route blocked " + step.Site)
			}
		}
		p.visit(r.ID + "_camp")
		p.checkpoint(r.Name)
		if p.f.level() >= 10 {
			p.visit(r.ID + "_back")
			break
		}
	}
	if p.f.level() < 10 {
		p.fail("not enough training")
	}
	p.visit("camp")
	p.checkpoint("Field studies")
	pilotCapstan(p.campaign)
	p.checkpoint("Widow's drum")
	lead := 1
	p.input(fieldCommand{Leader: &lead})
	pilotBeacon(p.campaign)
	p.checkpoint("Ridge signals")
	if p.wipes != 0 || !p.f.done("ridge_signal_rook") || !p.f.done("widow_drum_kest") {
		p.fail("incomplete field journey")
	}
	p.visit("camp")
	p.recruit("fenn")
	p.checkpoint("Fenn's homecoming")
	prove := func(hero, job string, route func(*campaign)) {
		t.Helper()
		p.visit("camp")
		if p.f.hero(hero).ClassID != job {
			p.turn("class:" + hero + ":" + job)
		}
		if !slices.Contains(p.f.Lineup[:p.f.Progress.Size], hero) {
			p.turn("swap:" + hero)
		}
		leader := slices.Index(p.f.Lineup[:p.f.Progress.Size], hero)
		if p.f.Progress.Size != 3 || leader < 0 || p.f.hero(hero).ClassID != job || p.f.heroLevel(hero) < 10 {
			p.fail("could not lead with " + hero + " as " + job)
		}
		p.input(fieldCommand{Leader: &leader})
		_, q, ok := p.f.currentUtility()
		if !ok || p.f.Leader != leader || p.f.done(q.ID) {
			p.fail("missing field lesson for " + job)
		}
		route(p.campaign)
		p.checkpoint(q.Name)
		if p.wipes != 0 || !p.f.done(q.ID) {
			p.fail("lost field lesson " + q.ID)
		}
	}
	prove("mira", "spring", pilotSpringhead)
	if os.Getenv("KITHLANDS_CISTERN") == "1" {
		pilotCistern(p)
	}
	prove("mira", "bloom", pilotSeedbed)
	if os.Getenv("KITHLANDS_TIDE_ROOT") == "1" {
		pilotTideRoot(p)
	}
	prove("fenn", "barrier", pilotGlasscase)
	if os.Getenv("KITHLANDS_GLOWDEW") == "1" {
		pilotGlowdew(p)
	}
	prove("mira", "cleave", pilotSluice)
	prove("kest", "frost", pilotFloe)
	if os.Getenv("KITHLANDS_ICE_PASS") == "1" {
		pilotIcePass(p)
	}
	prove("kest", "chain", pilotStag)
	p.route("camp", "class:kest:bloom")
	prove("fenn", "song", func(c *campaign) { pilotBallad(c, 1) })
	if os.Getenv("KITHLANDS_FOG_PILOT") == "1" {
		pilotFogBoat(p)
	}
	prove("rook", "ward", pilotSeam)
	prove("rook", "leech", func(c *campaign) { pilotPrints(c, 0) })
	prove("rook", "oath", func(c *campaign) { pilotShelter(c, 1) })
	if os.Getenv("KITHLANDS_LEVEE") == "1" {
		pilotLevee(p)
	}
}
