package main

import (
	"os"
	"testing"
)

func TestEarnedBloomRecovery(t *testing.T) {
	if os.Getenv("KITHLANDS_BLOOM_RECOVERY") != "1" {
		t.Skip("opt in to a continuous graveyard return from an earned Mint trio")
	}
	source := os.Getenv("KITHLANDS_MATCHED_TRIO")
	dir := trialBandDir(t)
	p := trialMintRoad(t, source, dir, 3)
	f := p.f
	if p.v.Level != 15 || !f.done("salt_wages") || f.done(shoalPass) {
		p.fail("expected Mint departure")
	}
	start := f.Elapsed
	f.graveyards = true
	p.continuous, p.skipBunks, p.companionsOnly = true, true, true
	p.pressure, p.roles = &partyPressure{}, &roadRoles{}
	p.roadOrders("preset")
	p.roadAid = &roadRecovery{name: "bloom"}
	save := func(stage string) { p.roadAid.capture(p.campaign, "bloom-"+stage) }
	pilotShoals(p, dir, 1)
	pilotLightshipTrip(p, dir, 1, nil, func(site string) {
		if p.wipes != 0 || p.f != f {
			p.fail("lost the crew before the rudder")
		}
		save("approach")
		p.input(fieldCommand{Go: true, point: f.place(site).point})
		for range 300 {
			if p.v.Afterlife != nil {
				break
			}
			if p.v.Combat {
				p.fight()
			} else if len(f.path) > 0 {
				p.turn("")
			} else {
				break
			}
		}
		a := p.v.Afterlife
		if p.wipes != 1 || a == nil || a.Stage != "fallen" || f.rigGuard(13, 1) == nil || len(a.Hits) == 0 {
			p.fail("expected a live defeat at the guarded rudder")
		}
		save("fallen")
		xp, gold, body := f.Progress.XP, f.Gold, a.point
		p.tick("recovery:release")
		r := p.v.Afterlife
		if r == nil || r.Stage != "spirit" || r.Next == nil || len(r.Route) == 0 || r.Route[len(r.Route)-1].dist(body) > .01 || !f.near(f.place("shoal_bunk")) {
			p.fail("no return route to rudder")
		}
		save("spirit")
		t.Logf("Release at bunk, %.1fm to crew via %d markers", r.Distance, len(r.Route))
		p.tick("recovery:walk")
		for range 600 {
			if f.canReclaim() {
				break
			}
			if p.v.Combat || f.Afterlife == nil {
				p.fail("lost spirit route")
			}
			p.tick("")
		}
		if !f.canReclaim() || !p.v.Afterlife.CanReclaim {
			p.fail("no reclaim prompt at rudder")
		}
		p.tick("recovery:reclaim")
		if f.anchor().dist(body) > reclaimReach || p.v.Afterlife != nil || p.v.Combat || f.ReturningGrace <= 0 || f.Progress.XP != xp || f.Gold != gold || f.rigGuard(13, 1) == nil {
			p.fail("unsafe reclaim or changed rudder progress")
		}
		save("reclaimed")
		leader := tank
		p.input(fieldCommand{Leader: &leader})
		if f.Leader != tank || f.ReturningGrace <= 0 {
			p.fail("could not return to the tank during reclaim protection")
		}
		p.companionsOnly = false
		p.skipBunks = false
		t.Log("Switch to manual counters and dodge the bloom on retry")
	})
	if f != p.f || p.wipes != 1 || p.v.Level != 20 || !f.done("shoal_light") || !f.done("shoal_master") || !f.near(f.place(lightFerry)) || p.v.Afterlife != nil {
		p.fail("incomplete return after the bloom")
	}
	save("return")
	p.visit("salt_out")
	clerk := f.secondToll.shoals.Jobs[0].Quest.NPC
	walkShore(p.campaign, []point{f.place(clerk).point})
	p.tick("use:" + clerk)
	if p.v.Council == nil || p.wipes != 1 || p.f != f {
		p.fail("lost Tamsin after returning")
	}
	save("steps")
	t.Logf("Returned to %s in %.1fs L%d XP=%d encounters=%d downs=%d wipes=%d", clerk, f.Elapsed-start, p.v.Level, f.Progress.XP, p.encounters, p.downs, p.wipes)
}
