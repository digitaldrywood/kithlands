package main

import (
	"path/filepath"
	"testing"
)

func TestPilotOathkeeperFounders(t *testing.T) {
	for _, id := range []string{"alden", "rook", "brin", "sol"} {
		t.Run(id, func(t *testing.T) {
			var p *pilgrimage
			if id == "alden" {
				p = &pilgrimage{campaign: pilotFounder(t, "oath"), path: filepath.Join(t.TempDir(), "pilgrim.json")}
			} else {
				p = lessonFounder(t, id, "oath")
			}
			p.report(id + " before Lower spring")
			pilotOathkeeper(p.campaign)
			verifyLessonReturn(p, id, "hands")
		})
	}
}

func pilotOathkeeper(c *campaign) {
	c.t.Helper()
	pilotTreatment(c, "shelter")
}
