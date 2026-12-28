package main

import "testing"

func TestPilotSkaldFounders(t *testing.T) {
	for _, id := range []string{"oren", "brin", "fenn", "vara"} {
		t.Run(id, func(t *testing.T) {
			p := lessonFounder(t, id, "song")
			p.report(id + " before the drummer")
			pilotSkald(p.campaign)
			verifyLessonReturn(p, id, "hands")
		})
	}
}

func pilotSkald(c *campaign) {
	c.t.Helper()
	pilotSling(c, "beat", "Mail")
}
