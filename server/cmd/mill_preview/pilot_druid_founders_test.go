package main

import "testing"

func TestPilotDruidFounders(t *testing.T) {
	for _, id := range []string{"kest", "oren"} {
		t.Run(id, func(t *testing.T) {
			p := lessonFounder(t, id, "bloom")
			p.report(id + " before reed cutter")
			pilotDruid(p.campaign)
			verifyLessonReturn(p, id, "wrists")
		})
	}
}
