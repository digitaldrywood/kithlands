package main

import (
	"path/filepath"
	"testing"
)

func TestPilotStudies(t *testing.T) {
	for _, route := range []struct {
		origin, recipe string
		craft          func(*campaign)
	}{
		{"alden", "field_compost", pilotFarming},
		{"rook", "pattern_towrope", pilotWeaving},
		{"brin", "guild_flaxlinen", pilotTailoring},
		{"sol", "field_compost", pilotFarming},
	} {
		t.Run(route.origin, func(t *testing.T) {
			id := route.origin
			var p *pilgrimage
			if id == "alden" {
				p = &pilgrimage{campaign: pilotFounder(t, "oath"), path: filepath.Join(t.TempDir(), "studies.json")}
			} else {
				p = lessonFounder(t, id, "oath")
			}
			pilotOathkeeper(p.campaign)
			vow := p.f.currentClassLesson().Quest.ID
			verifyLessonReturn(p, id, "hands")

			q := workshopAssignment(t, p.f, route.recipe).forHero(id)
			for _, quest := range []string{"letter", "watch"} {
				if p.v.Level >= q.Level {
					break
				}
				p.patrolQuests(quest)
			}
			if p.v.Level < q.Level {
				p.route("market", "buy:mint", "buy:brook")
				p.acceptQuest("soup")
				p.visit("hearth")
				p.learnSecondary("Cooking")
				p.route("make:broth", "warden", "quest:soup")
			}
			if p.v.Level < q.Level {
				p.fail("too early for " + q.Name)
			}
			p.visit("camp")
			p.report(id + " before " + q.Name)
			route.craft(p.campaign)
			p.checkpoint(id + " after " + q.Name)
			if p.downs != 0 || p.wipes != 0 || len(p.v.Party) != 1 || !p.f.done(q.ID) || !p.f.done(vow) || p.f.PaidQuests[q.ID].XP <= 0 {
				p.fail("unsafe or incomplete studies after reload")
			}
		})
	}
}
