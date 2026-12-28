package main

import (
	"path/filepath"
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
}
