package main

import "testing"

func TestFreshRookTwenty(t *testing.T) {
	pilotSoloTwenty(t, "rook", "flame", func(c *campaign, early bool) { pilotNurseryJourney(c, early, false) }, pilotEmber)
}
