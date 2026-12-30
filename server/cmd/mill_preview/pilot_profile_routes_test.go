package main

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"testing"
)

type roadRoles struct {
	matched                            *roadJourney
	damage                             [3]int
	guards, dazes, dodges, shieldTicks int
	heal, sparks, wards                int
	boss                               bool
}

func (r *roadRoles) observe(c *campaign, cmd fieldCommand, v fieldFrame) {
	if r.matched != nil {
		r.matched.gap.observe(c, v)
	}
	if !v.Combat && !c.v.Combat {
		return
	}
	if c.companionCombat() {
		if cmd.Action != "" && slices.ContainsFunc(c.v.Skills, func(skill fieldSkill) bool { return skill.ID == cmd.Action }) {
			c.fail("manual skill in companion combat: " + cmd.Action)
		}
		if exit := c.v.Party[c.f.Leader].DodgeExit; cmd.Go && exit != nil && cmd.point == *exit {
			c.fail("manual dodge in companion combat")
		}
	}
	if (cmd.Action == "spark" || cmd.Action == "mend") && (c.handoffs == nil || c.f.Leader == tank) {
		owned := c.f.Progress.Size == 1 && slices.ContainsFunc(c.v.Skills, func(skill fieldSkill) bool {
			return skill.ID == cmd.Action && skill.Owner == c.f.Leader
		})
		if !owned {
			c.fail("manual companion spell in profile comparison")
		}
	}
	if c.f.Shield > 0 {
		r.shieldTicks++
	}
	if cmd.Go && c.v.Combat && c.v.Party[c.f.Leader].DodgeExit != nil {
		r.dodges++
	}
	if c.roadAid != nil && v.Combat {
		for i, m := range v.Party {
			if m.HP == 0 && c.v.Party[i].HP > 0 {
				c.t.Logf("DOWN hero=%s encounter=%d foe=%s elapsed=%.1f aid=%+v", m.HeroID, c.pressure.episodes, c.pressure.id, c.f.Elapsed, m.Aid)
			}
		}
	}
	if v.Combat && !r.boss && c.f.bossEngaged() {
		r.boss = true
	}
	for _, e := range v.Events {
		i, err := strconv.Atoi(e.Actor)
		if err != nil || i < 0 || i >= len(r.damage) {
			continue
		}
		switch e.Kind {
		case "guard":
			r.guards++
		case "interrupt":
			r.dazes++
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
		c.t.Logf("ROLES fight=%d foe=%s elite=%t tank=%d dps=%d spark=%d assisted=%d heal=%d ward=%d guard=%d daze=%d dodges=%d shield=%.1fs", c.pressure.episodes, c.pressure.id, r.boss, r.damage[tank], r.damage[striker], r.sparks, r.damage[healer], r.heal, r.wards, r.guards, r.dazes, r.dodges, float64(r.shieldTicks)*fieldPulse.Seconds())
		if r.matched != nil {
			r.matched.record(c, r)
		}
		*r = roadRoles{matched: r.matched}
	}
}

func (p *pilgrimage) roadOrders(mode string) [enemyID]profilePair {
	var expected [enemyID]profilePair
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
		if mode == "mira" {
			pair.Switch = "preset"
			if i == healer {
				if id != "mira" {
					p.fail("expected Mira on the Mint road")
				}
				pair.Switch = "auto"
				for _, plan := range []*tacticProfile{&pair.Normal, &pair.Boss} {
					plan.Mana, plan.Heal = 60, 50
					plan.Evade, plan.Avoid = true, true
					plan.Cooldowns, plan.Moves = "ready", []string{"mend"}
				}
				p.t.Logf("MIRA %+v", pair)
			}
		}
		expected[i] = pair
		for j, slot := range []string{"normal", "boss"} {
			profile := []tacticProfile{pair.Normal, pair.Boss}[j]
			p.input(fieldCommand{Order: &fieldOrder{Mode: "profile", Hero: id, Switch: pair.Switch, Slot: slot, Profile: &profile}})
		}
		if !reflect.DeepEqual(pair, f.profilePair(i)) {
			p.fail("profile not applied for " + id)
		}
		if plan, active := f.activeProfile(i); active != (pair.Switch == "auto") || active && !reflect.DeepEqual(plan, pair.Normal) {
			p.fail("wrong profile mode for " + id)
		}
	}
	return expected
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

func TestCompanionRoadCounter(t *testing.T) {
	for _, passive := range []bool{true, false} {
		f, e := profileParty(t)
		f.markCast(e, "Sweep", 1.5, 3, e.point)
		c := &campaign{t: t, f: f, v: f.frame(false), low: 100, companionsOnly: passive}
		if !c.v.Combat || !slices.ContainsFunc(c.v.Skills, func(s fieldSkill) bool { return s.Counter && s.ID == "interrupt" }) {
			t.Fatal("expected a visible Daze counter")
		}
		c.haulTurn()
		if passive && (c.actions != 0 || c.counters != 0) || !passive && c.counters != 1 {
			t.Fatalf("passive=%t actions=%d counters=%d", passive, c.actions, c.counters)
		}
	}
}

func TestEarnedProfileRoads(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" && os.Getenv("KITHLANDS_MATCHED_TRIO") == "" {
		t.Skip("requires the earned post-Mint trio183.json")
	}
	dir := trialBandDir(t)
	assist := os.Getenv("KITHLANDS_COMPANION_ROADS")
	modes := []string{"preset", "auto"}
	if assist == "mira" {
		modes = []string{"mira"}
	}
	for _, road := range []string{"islands", "orchard"} {
		for _, mode := range modes {
			t.Run(road+"/"+mode, func(t *testing.T) {
				p, hold := trioMintRoad(t, root, dir)
				f := p.f
				if f.Progress.Size != 3 || p.v.Level != 15 || f.Leader != tank || !f.done("salt_wages") || f.done("coal_wind") || f.done(shoalPass) {
					p.fail("expected Mint trio")
				}
				p.continuous, p.skipBunks = true, true
				p.pressure = &partyPressure{}
				p.roles = &roadRoles{}
				expected := p.roadOrders(mode)
				p.logRoadKit("before")
				if assist == "1" || assist == "rally" || assist == "mira" {
					p.companionsOnly = true
					defer func() {
						t.Logf("COMPANIONS %s %s downs=%d wipes=%d healerMana=%.1f", road, mode, p.downs, p.wipes, f.Mana[healer])
					}()
					p.roadAid = &roadRecovery{name: road + "-" + mode, rally: assist != "1"}
				}
				start := f.Elapsed
				end := "shoal_light"
				if road == "islands" {
					pilotShoals(p, dir, 1)
					pilotLightship(p, dir, 1)
				} else {
					end = "coal_roof"
					p.directCoal = os.Getenv("KITHLANDS_ORCHARD_DIRECT")
					if os.Getenv("KITHLANDS_YARD_SUPPER") != "" {
						p.dodgeWarnings, p.skipCounters = false, true
						p.roadAid = &roadRecovery{}
						p.roles.matched = &roadJourney{}
					}
					switch p.directCoal {
					case "":
					case "rush", "shade":
						t.Setenv("KITHLANDS_LEAT", "split")
					default:
						t.Fatal("set KITHLANDS_ORCHARD_DIRECT to rush or shade")
					}
					orchardPassage(p, dir, 1, hold, p.directCoal == "")
					if p.directCoal != "" && (f.done("coal_foldcount") || f.done("coal_orr") || f.Marks[leatBell] != 1) {
						p.fail("lost direct Orchard route")
					}
				}
				if f != p.f || !f.done(end) || p.v.Level != 20 || p.wipes != 0 || p.pressure.episodes == 0 {
					p.fail("incomplete profile comparison")
				}
				p.logRoadKit("after")
				p.budget.log(p.campaign)
				t.Logf("ROLES ROAD %s %s time=%.1f combat=%.1f encounters=%d low=%d downs=%d", road, mode, f.Elapsed-start, float64(p.combat)*fieldPulse.Seconds(), p.pressure.episodes, p.low, p.downs)
				p.continuous = false
				if f.talentBand != nil {
					p.checkpoint("profile return")
				} else {
					trialCheckpoint(p, dir)
				}
				for i, id := range f.Lineup {
					if p.f.Lineup[i] != id || !reflect.DeepEqual(expected[i], p.f.profilePair(i)) {
						p.fail("profile lost for " + id)
					}
				}
			})
		}
	}
}

func TestEarnedShaleApproach(t *testing.T) {
	root := os.Getenv("KITHLANDS_SHALE_REPLAY")
	if root == "" {
		t.Skip("requires preset.json and auto.json at Den after accepting The singing cask")
	}
	dir := trialBandDir(t)
	for _, profile := range []string{"preset", "auto"} {
		for _, play := range []string{"active", "dodge", "idle", "scout", "daze"} {
			t.Run(profile+"/"+play, func(t *testing.T) {
				p, save := earnedDrillFrom(t, dir, filepath.Join(root, profile+".json"), profile+"-"+play)
				c, f := p.campaign, p.f
				if f.Progress.Size != 3 || c.v.Level != 16 || f.Leader != tank || !f.done("shoal_chain") || f.Marks["accepted:shoal_salt"] == 0 || f.foe("shoal_slug") == nil || f.foe("shoal_hound") == nil {
					t.Fatal("expected Shale Bank trio")
				}
				for i := range f.Progress.Size {
					if f.profilePair(i).Switch != profile {
						t.Fatal("profile missing on arrival")
					}
				}
				c.roles, c.pressure = &roadRoles{}, &partyPressure{}
				c.patrolCasts, c.patrolStops, c.patrolImpacts = map[string]int{}, map[string]int{}, map[string]int{}
				c.ignoreCounters = play == "dodge"
				site := f.shoalStep(3, 0).Site
				if play == "scout" {
					scoutShoal(c, site, "shoal_slug", "shoal_hound", point{X: 12, Z: -2})
				}
				goal := f.place(site).point
				if play != "scout" {
					watchShalePair(c, site)
					goal.Z += 3
				}
				c.input(fieldCommand{Go: true, point: goal})
				joined, warned := false, false
				r := f.secondToll.shoals.Pannier
				before := f.count(r.Prize)
				for k := 0; k < 1200 && c.wipes == 0 && (c.kills == 0 || c.v.Combat); k++ {
					if c.v.Combat && !joined {
						s, h := f.foe(shaleSlug), f.foe(loftHound)
						if s != nil && h != nil && s.Chasing && h.Chasing {
							joined = true
							save("pair")
						}
					}
					if c.v.Combat && !warned {
						for _, e := range c.v.Enemies {
							if e.ID == shaleSlug && e.PriorityWarning {
								t.Logf("Threat %s", e.CastWarning)
								save("notice")
								warned = true
								break
							}
						}
					}
					if c.v.Combat && play == "daze" {
						c.haulTurn()
					} else if c.v.Combat && play != "idle" {
						c.fight()
					} else {
						c.tick("")
					}
				}
				a := c.pressure
				t.Logf("SHALE %s %s fight=%.1f incoming=%d heal=%d low=%d mana=%.1f kills=%d downs=%d wipes=%d joined=%t warned=%t casts=%v stops=%v hits=%v", profile, play, float64(c.combat)*fieldPulse.Seconds(), a.damage, a.heal, a.low, a.mana, c.kills, c.downs, c.wipes, joined, warned, c.patrolCasts, c.patrolStops, c.patrolImpacts)
				if play == "idle" && c.counters > 0 || a.episodes != 1 || c.wipes+c.kills == 0 || play == "scout" && c.kills != 1 || play == "active" && c.kills != 2 {
					c.fail("unexpected Shale pull")
				}
				if play == "scout" {
					if joined || f.Marks[lostPannier] != 0 {
						c.fail("pannier on split pull")
					}
				} else if play == "active" || play == "daze" {
					if !joined || c.kills != 2 || f.Marks[lostPannier] != 1 || f.count(r.Prize) != before {
						c.fail("missing paired pannier")
					}
					save("won")
					pickup := patrolCircuit{campaign: c, goods: map[string]int{}, seen: map[string]bool{}}
					for range 3 {
						if !pickup.pickup() {
							break
						}
					}
					if pickup.goods[r.Prize] != r.Portions || f.count(r.Prize) != before+r.Portions {
						c.fail("pannier loot")
					}
					trialCheckpoint(p, dir)
					f = p.f
					if f.Marks[lostPannier] != 1 || f.count(r.Prize) != before+r.Portions {
						c.fail("lost stew on reload")
					}
				}
				if play == "active" || play == "scout" || play == "daze" {
					if c.v.Combat || c.wipes > 0 {
						c.fail("failed cask defense")
					}
					pierChoice(c, site, ":0:0:"+strconv.Itoa(f.Marks[shoalClicks]+f.Marks[shoalSignal]))
					if f.progress(f.secondToll.shoals.Jobs[3].Quest) != 1 {
						c.fail("no salt sample")
					}
				}
			})
		}
	}
}

func watchShalePair(c *campaign, site string) {
	c.t.Helper()
	dest := c.f.place(site).point
	walkShore(c, []point{dest.add(point{X: 12, Z: -2})})
	c.input(fieldCommand{Target: "scout:shoal_slug"})
	previous := 0.0
	for range 390 {
		if c.v.Combat {
			c.fail("unsafe cask approach")
		}
		for _, e := range c.v.Enemies {
			if e.ID == "shoal_hound" {
				gap := e.dist(dest)
				if gap < previous && gap <= 10 && c.v.Focus != nil && c.v.Focus.ApproachRisk {
					return
				}
				previous = gap
				break
			}
		}
		c.tick("")
	}
	c.fail("hound never came to the cask")
}

type roadRecovery struct {
	name                       string
	saved, busy, rally, packed bool
	tried                      int
}

func (r *roadRecovery) regroup(c *campaign) {
	c.t.Helper()
	r.busy = true
	defer func() { r.busy = false }()
	if r.packed {
		c.partyMealBreak()
		return
	}
	for i, m := range c.v.Party {
		if m.HP > 0 {
			continue
		}
		if i == tank && !r.saved {
			r.capture(c, r.name+"-down")
			r.saved = true
		}
		start := c.f.Elapsed
		for range 50 {
			a := c.v.Party[i].Aid
			if a == nil || a.State != "busy" && a.State != "moving" {
				break
			}
			c.tick("")
			if c.v.Combat {
				return
			}
		}
		c.tick("help-up:" + m.HeroID)
		for range 240 {
			if c.v.Combat {
				return
			}
			if c.v.Party[i].HP > 0 || c.f.helping == "" {
				break
			}
			c.tick("")
		}
		c.t.Logf("HELP hero=%s encounter=%d foe=%s elapsed=%.1f duration=%.1f hp=%d/%d", m.HeroID, c.pressure.episodes, c.pressure.id, c.f.Elapsed, c.f.Elapsed-start, c.v.Party[i].HP, m.MaxHP)
		if c.v.Party[i].HP <= 0 {
			c.fail("could not help " + m.HeroID)
		}
	}
	if c.f.Leader != tank {
		leader := tank
		c.input(fieldCommand{Leader: &leader})
		if c.f.Leader != tank {
			c.fail("lost tank after help")
		}
	}
}

func (r *roadRecovery) tryRally(c *campaign) bool {
	if !r.rally || !c.v.Combat || r.tried == c.encounters {
		return false
	}
	h := c.v.Party[healer]
	cost := c.f.rules.Rally.Mana
	for i, m := range c.v.Party {
		if m.HP > 0 || m.Aid == nil || i == healer {
			continue
		}
		r.tried = c.encounters
		tag := r.name + "-" + strconv.Itoa(c.encounters)
		r.capture(c, tag+"-fallen")
		c.t.Logf("RALLY check encounter=%d fallen=%s healer=%d mana=%d gap=%.1f cue=%s", c.encounters, m.HeroID, h.HP, h.Mana, h.dist(m.point), m.Aid.State)
		if h.HP <= 0 || float64(h.Mana) < cost || h.dist(m.point) > c.f.rules.Rally.Reach || m.Aid.State != "switch" && m.Aid.State != "rally" {
			return false
		}
		previous := c.f.Leader
		if previous != healer {
			lead := healer
			c.input(fieldCommand{Leader: &lead})
		}
		for range 18 {
			a := c.v.Party[i].Aid
			if !c.v.Combat || a == nil || a.State != "busy" {
				break
			}
			c.tick("")
		}
		if c.v.Combat && c.f.Leader == healer {
			start := c.f.Elapsed
			c.tick("help-up:" + m.HeroID)
			for range 60 {
				if !c.f.rallying {
					break
				}
				c.tick("")
			}
			c.t.Logf("RALLY result encounter=%d hero=%s duration=%.1f hp=%d mana=%.1f cooldown=%.1f message=%q", c.encounters, m.HeroID, c.f.Elapsed-start, c.v.Party[i].HP, c.f.Mana[healer], c.f.Cooldowns[rescueCooldown], c.v.Message)
			if c.f.Cooldowns[rescueCooldown] > 0 {
				r.capture(c, tag+"-raised")
			}
		}
		if c.v.Party[tank].HP > 0 {
			previous = tank
		}
		if c.f.Leader != previous && c.v.Party[previous].HP > 0 {
			c.input(fieldCommand{Leader: &previous})
		}
		return true
	}
	return false
}
func (r *roadRecovery) capture(c *campaign, name string) {
	if dir := os.Getenv("KITHLANDS_AID_SAVES"); dir != "" {
		path := filepath.Join(dir, name+".json")
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			c.t.Fatal(path)
		}
		if err := c.f.save(path); err != nil {
			c.t.Fatal(err)
		}
	}
}
