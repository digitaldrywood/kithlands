package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
)

type roadRoles struct {
	damage              [3]int
	heal, sparks, wards int
	boss                bool
}

func (r *roadRoles) observe(c *campaign, cmd fieldCommand, v fieldFrame) {
	if !v.Combat && !c.v.Combat {
		return
	}
	if cmd.Action == "spark" || cmd.Action == "mend" {
		c.fail("manual companion spell in profile comparison")
	}
	if v.Combat && !r.boss && c.f.bossEngaged() {
		r.boss = true
	}
	for _, e := range v.Events {
		i, err := strconv.Atoi(e.Actor)
		if err != nil || i < 0 || i >= len(r.damage) {
			continue
		}
		if e.Amount > 0 && e.Kind != "hit" {
			r.damage[i] += e.Amount
			if e.Kind == "spark" && i == striker {
				r.sparks++
			}
		}
		if i == healer && e.Kind == "mend" && !e.Passive {
			r.heal -= e.Amount
		}
		if e.Kind == "ward" && i != tank {
			r.wards++
		}
	}
	if !v.Combat {
		c.t.Logf("ROLES fight=%d foe=%s elite=%t tank=%d dps=%d spark=%d assisted=%d heal=%d ward=%d", c.pressure.episodes, c.pressure.id, r.boss, r.damage[tank], r.damage[striker], r.sparks, r.damage[healer], r.heal, r.wards)
		*r = roadRoles{}
	}
}

func (p *pilgrimage) roadOrders(mode string) {
	f := p.f
	for i, id := range f.Lineup {
		pair := f.profilePair(i)
		if mode == "auto" {
			switch i {
			case striker:
				pair.Normal.Cooldowns = "ready"
				pair.Normal.Mana = 20
			case healer:
				pair.Normal.Heal, pair.Boss.Heal = 75, 90
				pair.Normal.Dispel, pair.Boss.Dispel = true, true
				pair.Normal.Rebuff, pair.Boss.Rebuff = true, true
			}
		}
		pair.Switch = mode
		for j, slot := range []string{"normal", "boss"} {
			profile := []tacticProfile{pair.Normal, pair.Boss}[j]
			p.input(fieldCommand{Order: &fieldOrder{Mode: "profile", Hero: id, Switch: mode, Slot: slot, Profile: &profile}})
		}
		if !reflect.DeepEqual(pair, f.profilePair(i)) {
			p.fail("profile not applied for " + id)
		}
		if _, active := f.activeProfile(i); active != (mode == "auto") {
			p.fail("wrong profile mode for " + id)
		}
	}
}

func (p *pilgrimage) logRoadKit(at string) {
	f := p.f
	for i, id := range f.Lineup {
		var gear []string
		for _, item := range f.Equipment {
			if item.OwnerID == id && item.Equipped {
				gear = append(gear, item.ID+" "+item.Name)
			}
		}
		_, plan := f.plan(i)
		p.t.Logf("ROLES %s %s %s level=%d hp=%d max=%d plan=%s gear=%v", at, id, f.hero(id).ClassID, f.heroLevel(id), f.Progress.HP[i], f.member(f.Progress, i).MaxHP, plan.Label, gear)
	}
}

func TestEarnedProfileRoads(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires the earned post-Mint trio183.json")
	}
	dir := trialBandDir(t)
	for _, road := range []string{"islands", "orchard"} {
		for _, mode := range []string{"preset", "auto"} {
			t.Run(road+"/"+mode, func(t *testing.T) {
				p, hold := reservePilot(t, filepath.Join(root, "trio183.json"), dir)
				f := p.f
				if f.Progress.Size != 3 || p.v.Level != 15 || f.Leader != tank || !f.done("salt_wages") || f.done("coal_wind") || f.done(shoalPass) {
					p.fail("expected Mint trio")
				}
				p.continuous, p.skipBunks = true, true
				p.pressure = &partyPressure{}
				p.roles = &roadRoles{}
				p.roadOrders(mode)
				p.logRoadKit("before")
				start := f.Elapsed
				end := "shoal_light"
				if road == "islands" {
					pilotShoals(p, dir, 1)
					pilotLightship(p, dir, 1)
				} else {
					end = "coal_roof"
					orchardPassage(p, dir, 1, hold, true)
				}
				if f != p.f || !f.done(end) || p.v.Level != 20 || p.wipes != 0 || p.pressure.episodes == 0 {
					p.fail("incomplete profile comparison")
				}
				p.logRoadKit("after")
				p.budget.log(p.campaign)
				t.Logf("ROLES ROAD %s %s time=%.1f combat=%.1f encounters=%d low=%d downs=%d", road, mode, f.Elapsed-start, float64(p.combat)*fieldPulse.Seconds(), p.pressure.episodes, p.low, p.downs)
				p.continuous = false
				trialCheckpoint(p, dir)
				for i, id := range f.Lineup {
					if p.f.Lineup[i] != id || p.f.profilePair(i).Switch != mode || !reflect.DeepEqual(f.profilePair(i), p.f.profilePair(i)) {
						p.fail("profile lost for " + id)
					}
				}
			})
		}
	}
}
