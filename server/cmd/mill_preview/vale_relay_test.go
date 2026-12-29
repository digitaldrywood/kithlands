package main

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func relaySave(c *campaign, name string) {
	path := filepath.Join(os.Getenv("KITHLANDS_RELAY"), name+".json")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		c.fail("new directory required " + path)
	}
	if err := c.f.save(path); err != nil {
		c.t.Fatal(err)
	}
	c.t.Logf("RELAY %s level=%d personal=%v location=%v hp=%v orders=%t", name, c.f.level(), c.f.heroLevels(c.f.Lineup, c.f.Masteries), c.f.anchor(), c.f.Progress.HP, c.f.allAutomatic())
}

func TestValeRelayStart(t *testing.T) {
	root := os.Getenv("KITHLANDS_PASS_INPUT")
	if root == "" || os.Getenv("KITHLANDS_RELAY") == "" {
		t.Skip("needs TestValeEscape input and new output")
	}
	t.Run("Cinder", func(t *testing.T) {
		c := ferryCheckpoint(t, filepath.Join(root, "before-1.json"))
		c.dodgeWarnings, c.provisioned = true, true
		c.patrolQuests("letter")
		c.patrolQuests("watch")
		c.visit("camp")
		valeWalk(c, point{36, -3}, "")
		c.input(fieldCommand{Target: "scout:scoria"})
		if c.v.Combat || c.f.Target != "scoria" {
			c.fail("cannot scout wolf")
		}
		relaySave(c, "cinder")
	})
	t.Run("Vale", func(t *testing.T) {
		c := ferryCheckpoint(t, filepath.Join(root, "before-3.json"))
		c.dodgeWarnings = true
		p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "party.json"), prepared: true, profiles: true}
		p.visit("camp")
		p.enableProfiles()
		p.vale()
		relaySave(c, "quarry")
		p.reachCourt()
		relaySave(c, "court")
		p.fightVesper()
		if p.f.Marks["kill:warden_hound"] == 0 {
			p.fail("Vesper survived")
		}
		p.route("amber_return", "hermit", "quest:vesper", "quest:queen", "camp")
		p.refit()
		p.visit("roads")
		relaySave(c, "roads")
		if p.downs != 0 {
			p.fail("casualty on approach")
		}
	})
}

func TestValeRelay(t *testing.T) {
	root := os.Getenv("KITHLANDS_RELAY")
	if root == "" {
		t.Skip("needs TestValeRelayStart")
	}
	for _, site := range []string{"quarry", "court", "roads"} {
		t.Run(site, func(t *testing.T) {
			c := ferryCheckpoint(t, filepath.Join(root, site+".json"))
			f := c.f
			c.dodgeWarnings = true
			enemy := "vault_hound"
			switch site {
			case "quarry":
				for _, id := range []string{"camp", "roads", "brine_down", "rowan_down", "clinker_camp"} {
					c.visit(id)
				}
				valeWalk(c, point{66, 320}, "")
				enemy = "clinker_boss"
			case "court":
				c.visit("amber_arch")
			default:
				for _, id := range []string{"brine_down", "rowan_down", "clinker_down", "rime_camp"} {
					c.visit(id)
				}
				valeWalk(c, point{-68, 400}, "")
				enemy = "rime_boss"
			}
			e := f.foe(enemy)
			t.Logf("START %s level=%d at=%v foe=%d %v hp=%v battle=%v", site, f.level(), f.anchor(), e.Level, e.point, f.Progress.HP, c.v.Combat)
			if c.v.Combat || f.level() != e.Level || !f.elite(e) {
				c.fail("unmatched approach")
			}
			path := filepath.Join(t.TempDir(), "approach.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			if site == "roads" && os.Getenv("KITHLANDS_RELAY_PROOF") != "" {
				relaySave(c, "howl")
			}
			modes := []string{"default", "ranged", "relay", "evade", "safe", "normal", "backline"}
			if site == "court" {
				modes = append(modes, "healer", "mend", "step")
			}
			for _, mode := range modes {
				t.Run(mode, func(t *testing.T) { measureRelay(t, path, site, enemy, mode) })
			}
		})
	}
}

func measureRelay(t *testing.T, path, site, enemy, mode string) {
	c := ferryCheckpoint(t, path)
	f := c.f
	e := f.foe(enemy)
	c.pressure = &partyPressure{}
	c.patrolCasts = map[string]int{}
	c.patrolImpacts = map[string]int{}
	c.patrolStops = map[string]int{}
	c.dodgeWarnings = mode == "evade" || mode == "relay" || mode == "healer" || mode == "mend"
	if mode == "mend" {
		c.onlySkill = "mend"
	}
	c.watchDodgeCue = c.dodgeWarnings
	if mode == "safe" {
		plan := f.profilePair(healer).Boss
		plan.Heal = 90
		plan.Damage = false
		c.input(fieldCommand{Order: &fieldOrder{Mode: "profile", Hero: f.Lineup[healer], Slot: "boss", Profile: &plan}})
	} else if mode == "normal" {
		c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: f.Lineup[f.Leader], Switch: "normal"}})
	} else {
		c.tick("")
	}
	if mode == "ranged" || mode == "relay" || mode == "backline" || mode == "step" || mode == "healer" || mode == "mend" {
		next := int(striker)
		if mode == "healer" || mode == "mend" {
			next = healer
		}
		c.input(fieldCommand{Leader: &next})
	} else {
		c.tick("")
	}
	c.tick("engage:" + enemy)
	victims := [3]int{}
	switched, wait, close := 0, 0, 0
	witnessed := false
	for range 1100 {
		if c.wipes > 0 || e.HP <= 0 || c.v.Afterlife != nil {
			break
		}
		if !e.Chasing {
			c.tick("")
			continue
		}
		plan := "boss"
		if mode == "normal" {
			plan = "normal"
		}
		if c.v.Party[healer].Tactic.Active != plan {
			c.fail("wrong healer profile")
		}
		if e.Cast == "Whiteout" && !witnessed {
			if mode == "evade" && (f.Leader != tank || e.Marked&(1<<healer) == 0) {
				c.fail("expected healer exposure under tank control")
			}
			witnessed = true
			t.Logf("WHITE mode=%s at=%v mana=%v marked=%v left=%v position=%v", mode, point{e.AOEX, e.AOEZ}, f.Mana, e.Marked, e.Remaining, f.Members)
			if os.Getenv("KITHLANDS_RELAY_PROOF") != "" && (mode == "default" || mode == "evade" || mode == "backline") {
				relaySave(c, "howl-"+mode)
			}
		}
		if mode == "backline" && !witnessed && f.thorns(e) && os.Getenv("KITHLANDS_COLLAR") != "" {
			relaySave(c, "collar")
			witnessed = true
		}
		if mode == "step" && f.thorns(e) && len(f.path) == 0 {
			if exit := c.v.Party[f.Leader].DodgeExit; exit != nil {
				c.input(fieldCommand{Go: true, point: *exit})
				continue
			}
		}
		if v := f.pursuitVictim(e); v >= 0 {
			victims[v]++
		}
		if e.dist(f.Members[striker]) <= 3 {
			close++
		}
		if mode == "relay" && wait <= 0 && switched < 2 && c.combat > 9 {
			next := []int{healer, tank}[switched]
			c.input(fieldCommand{Leader: &next})
			if f.Leader != next || f.Target != enemy {
				c.fail("failed handoff")
			}
			switched++
			wait = 14
			continue
		}
		start := c.ticks
		if mode == "default" || mode == "normal" || mode == "safe" || mode == "backline" || mode == "step" {
			c.tick("")
		} else {
			c.fight()
		}
		wait -= c.ticks - start
	}
	if e.HP > 0 && c.wipes == 0 && c.v.Afterlife == nil {
		c.fail("unresolved elite")
	}
	t.Logf("RESULT %s %s seconds=%.1f low=%d downs=%d win=%t hp=%v target=%v melee=%d switches=%d stops=%v impacts=%v casts=%v", site, mode, float64(c.combat)/10, c.low, c.downs, e.HP <= 0, f.Progress.HP, victims, close, switched, c.patrolStops, c.patrolImpacts, c.patrolCasts)

	if mode == "ranged" || mode == "relay" || mode == "evade" || mode == "healer" || mode == "mend" || mode == "step" {
		if c.downs > 0 || e.HP > 0 || victims[tank] == 0 {
			c.fail("lost active fight or tank control")
		}
	}
	if mode == "relay" && switched != 2 {
		c.fail("missing leader changes")
	}
	if site == "roads" && mode == "evade" && (!witnessed || c.patrolImpacts["Whiteout"] != 0) {
		c.fail("auto companion failed Whiteout")
	}
	if site == "court" && mode == "step" && (c.patrolCasts[f.court.Collar.Name] == 0 || c.patrolImpacts[f.court.Collar.Name] != 0) {
		c.fail("moving clear did not break the collar")
	}
	if site == "court" && mode == "default" && c.downs == 0 {
		c.fail("no cost for missing Wildfire")
	}
}

func TestWhiteoutMark(t *testing.T) {
	for _, dist := range []float64{1, 5} {
		t.Run(strconv.Itoa(int(dist)), func(t *testing.T) {
			f := marchingTrio(t)
			i, e := f.liveFoe("rime_boss")
			f.awardXP(f.rules.Levels[e.Level-1])
			f.rest(&f.Progress)
			f.warpInFormation(e.add(point{X: dist}))
			f.command(fieldOrder{Mode: "party_profiles", Hero: f.Lineup[tank], Switch: "auto"})
			f.Target = e.ID
			e.Chasing = true
			e.Timer = 0
			e.Hits = 1
			f.Mana = [3]float64{15, 35, 95}
			f.advanceFoe(i, .05)
			if e.Cast != "Rime choir" || (point{e.AOEX, e.AOEZ}) != f.anchor() || f.frame(false).Enemies[i].CastWarning == "" {
				t.Fatal("missing tank warning", e.fieldCast)
			}
			f.stopCast(e)
			e.HP = e.MaxHP / 3
			e.Timer = 0
			f.advanceFoe(i, .05)
			mark := f.Members[healer]
			if e.Cast != "Whiteout" || (point{e.AOEX, e.AOEZ}) != mark || f.frame(false).Enemies[i].CastWarning == "" || e.Marked&(1<<healer) == 0 {
				t.Fatal("missing mana warning", e.fieldCast)
			}
			f.Mana = [3]float64{90, 55, 15}
			next := int(striker)
			v := pulse(f, fieldCommand{Leader: &next})
			if f.Leader != striker || v.Target != e.ID || (point{e.AOEX, e.AOEZ}) != mark || v.Enemies[i].CastWarning == "" {
				t.Fatal("switch moved storm", e.fieldCast)
			}
		})
	}
}
