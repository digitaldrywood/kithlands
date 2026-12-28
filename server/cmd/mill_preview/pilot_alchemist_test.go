package main

import "testing"

func TestPilotAlchemistFounders(t *testing.T) {
	for _, id := range []string{"vara", "fenn"} {
		t.Run(id, func(t *testing.T) {
			p := lessonFounder(t, id, "barrier")
			p.report(id + " before the kiln")
			pilotAlchemist(p.campaign)
			verifyLessonReturn(p, id, "body")
		})
	}
}

func pilotAlchemist(c *campaign) {
	c.t.Helper()
	pilotTreatment(c, "volley")
}
