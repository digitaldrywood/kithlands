package main

import (
	"fmt"
	"os"
	"testing"
)

func TestEarnedLightshipFinish(t *testing.T) {
	source := os.Getenv("KITHLANDS_DOCK_PINS")
	if source == "" {
		t.Skip("requires a level 19 crew before setting either lantern")
	}
	dir := trialBandDir(t)
	var autoKills, autoTicks, autoDamage int
	for _, mode := range []string{"auto", "active"} {
		t.Run(mode, func(t *testing.T) {
			p, save := earnedLanternCrew(t, dir, source, "helm-"+mode)
			c, f := p.campaign, p.f
			h := &f.secondToll.shoals
			q := h.Jobs[15].Quest
			if c.v.Level != 19 || f.Progress.Size != 3 || f.progress(q) != 2 || f.done(q.ID) {
				t.Fatal("expected an earned crew on the lightship")
			}
			p.continuous = true
			c.pressure = &partyPressure{}
			c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: f.Lineup[f.Leader], Switch: "auto"}})
			site := h.Lightship.Sights.Flash.Site
			c.visit(site)
			replyPier(c, site, ":flash:call")
			if !c.v.Combat || f.Marks[flashStage] != flashCall {
				c.fail("no paired guard challenge")
			}
			save("guard")
			for i := 0; i < 600 && c.v.Combat && c.wipes == 0; i++ {
				if mode == "auto" {
					c.tick("")
				} else {
					c.fight()
				}
			}
			t.Logf("lanterns %s %.1fs damage %d healed %d mana %.1f low %d%% kills %d downs %d wipes %d", mode, float64(c.combat)*fieldPulse.Seconds(), c.pressure.damage, c.pressure.heal, c.pressure.mana, c.pressure.low, c.kills, c.downs, c.wipes)
			if mode == "auto" {
				autoKills, autoTicks, autoDamage = c.kills, c.combat, c.pressure.damage
				return
			}
			if autoKills == 2 && autoTicks <= c.combat && autoDamage <= c.pressure.damage {
				c.fail("waiting on Auto won as quickly and safely as taking control")
			}
			if c.kills != 2 || c.wipes != 0 || f.Marks[lightGuards] != 0 {
				c.fail("lantern guards held")
			}
			pierChoice(c, site, ":flash:3:1")
			pierChoice(c, site, ":flash:2:0")
			if f.Marks[lightPending] != 0 {
				c.fail("lantern sight unresolved")
			}
			s := f.shoalStep(15, 3)
			pierChoice(c, s.Site, fmt.Sprintf(":3:%d:%d", s.Correct, f.shoalToken()))
			c.visit(q.NPC)
			c.claim(q.ID)
			save("offer")
			pilotHelmWatch(p, dir, mode, save)
			pierChoice(c, lightReturn, ":mill")
			if c.wipes != 0 || f.Marks[watchWon] != 1 || !f.done("shoal_master") || !f.near(f.place(lightFerry)) {
				c.fail("watch incomplete")
			}
			p.visit("sun_back")
			p.continuous = false
			trialCheckpoint(p, dir)
			if !p.f.near(p.f.place("roads")) || p.f.Marks[watchWon] != 1 || !p.f.done("shoal_master") {
				c.fail("lost the captain's reward on the way home")
			}
			save("home")
		})
	}
}
