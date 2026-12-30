package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type trialFittings struct {
	wearers    map[string]string
	switchLead bool
	suggest    bool
	compare    bool
	proofs     string
}

func (c *campaign) compareMintFitting(q questDef, id string, choices []errandChoice, pick int) (int, string) {
	c.t.Helper()
	if choices[0].Slot != "main_hand" || q.Keepsake == nil {
		return pick, ""
	}
	if id == "" {
		id = c.f.Lineup[c.f.Leader]
	}
	kit := c.f.rewardLoadout(c.f.hero(id))
	if kit.worn["main_hand"].ID != mintWeaponID {
		return pick, ""
	}
	q.Companion = id
	var better [2]bool
	for i, choice := range choices {
		item := c.f.keepsakeGear(q, q.Keepsake.Affixes[i])
		change := c.f.comparison(item, &kit)
		if item.Name != choice.Name || rewardComparison(change) != choice.Comparison {
			c.fail("incorrect Mint comparison for " + q.ID)
		}
		c.t.Logf("Mint comparison %s · %s · %s", choice.Name, choice.Summary, choice.Comparison)
		better[i] = c.f.requirement(item) == "" && bandImprovement(change)
	}
	if !better[pick] && better[1-pick] {
		pick = 1 - pick
	}
	return pick, choices[pick].Comparison
}

func (p *pilgrimage) turnInFitting(q questDef, pick int) {
	c := p.campaign
	prior := c.f.Leader
	hero := ""
	if p.fittings != nil {
		hero = p.fittings.wearers[q.ID]
		if path := p.fittings.proofs; path != "" {
			if err := p.f.save(filepath.Join(path, q.ID+".json")); err != nil {
				p.t.Fatal(err)
			}
		}
		if hero != "" && p.fittings.switchLead {
			recipient := slices.Index(c.f.Lineup[:c.f.Progress.Size], hero)
			if recipient < 0 {
				c.fail("missing hero " + hero)
			}
			c.input(fieldCommand{Leader: &recipient})
			if c.f.Leader != recipient {
				c.fail("failed to lead for " + q.ID)
			}
			c.visit(q.NPC)
		}
	}
	c.tick("talk:" + q.ID)
	if plan := p.fittings; plan != nil && plan.suggest && c.v.Council != nil {
		for _, fit := range c.v.Council.Batch {
			id, ok := strings.CutPrefix(fit.ID, "fit:"+q.ID+":")
			if !ok || fit.Task == "" {
				continue
			}
			c.t.Logf("RECOMMEND %s %s", q.ID, fit.Task)
			plan.wearers[q.ID] = id
			if !fit.Active {
				hero = id
			}
		}
	}
	if p.fittings != nil && p.fittings.compare && hero == "" {
		c.tick("")
	}
	if hero != "" && !p.fittings.switchLead {
		c.tick("reply:fit:" + q.ID + ":" + hero)
	}
	card := c.v.Council
	if card == nil || card.Errand == nil || len(card.Errand.Choices) < 2 {
		c.fail("no fittings for " + q.ID)
	}
	choices := card.Errand.Choices
	finishes := 2
	if q.ID == "shoal_chain" && c.f.Marks[takeClear] == takeWon {
		if len(choices) < 3 || !strings.HasSuffix(choices[2].ID, c.f.secondToll.shoals.Takeup.Finish) {
			c.fail("missing iron tread")
		}
		finishes = 3
	}
	if len(choices) > finishes {
		if len(choices) != finishes+1 || q.Keepsake.Alternate == nil || choices[finishes].Slot != q.Keepsake.Alternate.Slot || !strings.HasSuffix(choices[finishes].ID, "alternate") {
			c.fail("unexpected fitting for " + q.ID)
		}
		if p.fittings == nil || p.fittings.suggest {
			pick = finishes
			c.t.Logf("Alternate fitting %s · %s · %s", q.ID, choices[pick].Name, choices[pick].Comparison)
		}
	}
	pick, preview := c.compareMintFitting(q, hero, card.Errand.Choices, pick)
	c.turn("reply:complete:" + q.ID + ":" + card.Errand.Choices[pick].ID)
	paid := c.f.PaidQuests[q.ID]
	if !c.f.done(q.ID) || paid.GearID == "" || hero != "" && paid.GearHeroID != hero {
		c.fail("wrong recipient for " + q.ID + " wanted " + hero + " got " + paid.GearHeroID)
	}
	if preview != "" && !slices.ContainsFunc(c.v.Inventory, func(g fieldItem) bool {
		return g.ID == paid.GearID && g.Change != nil && rewardComparison(g.Change) == preview
	}) {
		c.fail("Mint comparison changed on claim for " + q.ID)
	}
	if hero != "" && p.fittings.compare {
		command := "wear_reward:" + q.ID + ":" + hero + ":" + paid.GearID
		if c.v.Council == nil || !slices.ContainsFunc(c.v.Council.Batch, func(a answer) bool { return a.ID == command && strings.Contains(a.Label, c.f.hero(hero).Name) }) {
			c.fail("missing recipient control for " + q.ID)
		}
	}
	if c.f.Leader != prior {
		c.input(fieldCommand{Leader: &prior})
		if c.f.Leader != prior {
			c.fail("leader changed after " + q.ID)
		}
	}
}

func (c *campaign) equipFitting(q questDef) {
	paid := c.f.PaidQuests[q.ID]
	if c.keepingMintKit() {
		if !slices.ContainsFunc(c.v.Inventory, func(g fieldItem) bool { return g.ID == paid.GearID && !g.Equipped }) {
			c.fail("missing held reward for " + q.ID)
		}
		c.t.Logf("Carried %s for %s", paid.GearID, q.ID)
		c.turn("")
		return
	}
	command := "wear_reward:" + q.ID + ":" + paid.GearHeroID + ":" + paid.GearID
	if c.v.Council == nil || !slices.ContainsFunc(c.v.Council.Batch, func(a answer) bool { return a.ID == command }) {
		c.turn("equip:" + paid.GearID)
		return
	}
	prior := c.f.Leader
	c.turn("reply:" + command)
	card := c.v.Council
	if c.f.Leader != prior || c.f.PaidQuests[q.ID] != paid || card == nil || card.Errand == nil || card.Errand.GearBag != "Worn by "+c.f.hero(paid.GearHeroID).Name || slices.ContainsFunc(card.Batch, func(a answer) bool { return a.ID == command }) {
		c.fail("stale fitted receipt for " + q.ID)
	}
	c.t.Logf("Receipt equipped %s for %s", q.ID, paid.GearHeroID)
}

func (c *campaign) equipRoadFitting(q questDef) bool {
	paid := c.f.PaidQuests[q.ID]
	for _, g := range c.v.Inventory {
		if g.ID == paid.GearID && g.Change != nil && g.Change.noGain() {
			c.t.Logf("Kept existing %s for %s · %s", g.Slot, q.ID, rewardComparison(g.Change))
			return false
		}
	}
	c.equipFitting(q)
	return !c.keepingMintKit()
}

func roadWearers(islands bool) map[string]string {
	if islands {
		return map[string]string{"shoal_chain": "mira", "shoal_reef": "rook", "shoal_tiller": "rook"}
	}
	return map[string]string{"coal_catch": "mira", "coal_lift": "rook", "coal_orr": "mira", "coal_draft": "mira"}
}

func roadFittings(islands bool) *trialFittings {
	if os.Getenv("KITHLANDS_FIXED_FITTINGS") == "1" {
		return &trialFittings{compare: true, wearers: roadWearers(islands)}
	}
	return &trialFittings{compare: true, suggest: true, wearers: map[string]string{}}
}

func TestBandFittingRoutes(t *testing.T) {
	root := os.Getenv("KITHLANDS_FITTING_DIR")
	if root == "" && os.Getenv("KITHLANDS_MATCHED_TRIO") == "" {
		t.Skip("requires an earned post-Mint trio via KITHLANDS_FITTING_DIR or KITHLANDS_MATCHED_TRIO")
	}
	dir := trialBandDir(t)
	for _, route := range []string{"coal", "islands"} {
		for _, mode := range []string{"counter", "switch", "default", "receipt", "suggested"} {
			t.Run(route+"/"+mode, func(t *testing.T) {
				p, _ := trioMintRoad(t, root, dir)
				start := p.f.Elapsed
				plan := &trialFittings{switchLead: mode == "switch", compare: mode == "default" || mode == "receipt"}
				plan.wearers = roadWearers(route == "islands")
				if mode == "suggested" {
					plan.compare, plan.suggest = true, true
					plan.wearers = map[string]string{}
				}
				if root := os.Getenv("KITHLANDS_FITTING_PROOF"); root != "" {
					plan.proofs = filepath.Join(root, route, mode)
				}
				if plan.compare {
					if mode == "default" {
						plan.wearers = nil
					}
					p.continuous = true
					p.pressure = &partyPressure{}
					finale := "coal_roof"
					if route == "islands" {
						finale = "shoal_light"
					}
					auditCap(p, finale)
				}
				p.fittings = plan
				initial := p.f
				if route == "coal" {
					approachYard(p, 1)
					pilotYard(p, dir, false, 4)
					pilotSounding(p, dir, true)
					pilotKilnChoir(p, dir, 2, true)
				} else {
					pilotShoals(p, dir, 1)
					pilotLightship(p, dir, 1)
				}
				if plan.compare && p.f != initial {
					p.fail("interrupted fitting route")
				}
				p.continuous = false
				trialCheckpoint(p, dir)
				if p.f.Leader != 0 || p.wipes != 0 || p.v.Level != 20 {
					p.fail("unexpected end of trial")
				}
				if plan.suggest {
					for _, hero := range p.f.Lineup[1:p.f.Progress.Size] {
						kit := p.f.rewardLoadout(p.f.hero(hero))
						if len(kit.worn) < 2 || !slices.ContainsFunc(p.wear.upgrades, func(u bandUpgrade) bool {
							return u.hero == hero && u.source == "quest" && kit.worn[u.slot].ID == u.id && p.wear.items[u.id].worn > 0
						}) {
							t.Fatal("no additional equipment worn by", hero)
						}
					}
				}
				for quest, id := range plan.wearers {
					gear := p.f.PaidQuests[quest].GearID
					if !slices.ContainsFunc(p.wear.upgrades, func(u bandUpgrade) bool {
						return u.id == gear && u.hero == id && u.source == "quest" && p.wear.items[u.id].worn > 0
					}) {
						t.Fatalf("%s did not wear an upgrade from %s", id, quest)
					}
				}
				for _, u := range p.wear.upgrades {
					if w := p.wear.items[u.id]; w.worn > 0 {
						retained := p.f.rewardLoadout(p.f.hero(u.hero)).worn[u.slot].ID == u.id
						t.Logf("FIT %s %s +%.1fs %s %s %s worn %.1fs retained=%t", route, mode, u.at, u.hero, u.slot, rewardComparison(&u.change), w.worn, retained)
					}
				}
				t.Logf("FINISH %s %s %.1fs downs %d min %d%% combat %.1fs kills %d rests %d", route, mode, p.f.Elapsed-start, p.downs, p.low, float64(p.combat)*fieldPulse.Seconds(), p.kills, p.budget.rests)
			})
		}
	}
}

func TestBandWeaponPulls(t *testing.T) {
	root := os.Getenv("KITHLANDS_WEAPON_REPLAY")
	if root == "" {
		t.Skip("requires TestBandFittingRoutes counter saves")
	}
	dir := trialBandDir(t)
	for _, run := range []struct {
		route, quest, recipient string
		pick                    int
	}{
		{"coal", "coal_draft", "mira", 1},
		{"islands", "shoal_tiller", "rook", 0},
	} {
		t.Run(run.route, func(t *testing.T) {
			src := filepath.Join(root, run.route, "counter", run.quest+".json")
			var start float64
			for _, hero := range []string{"alden", run.recipient} {
				t.Run(hero, func(t *testing.T) {
					path := restSaveCopy(t, src)
					g := testGame(t)
					g.chooseFounder = true
					f, err := g.newField(dir, path)
					if err != nil {
						t.Fatal(err)
					}
					c := &campaign{t: t, f: f, low: 100, walkQuests: true, dodgeWarnings: true}
					p := &pilgrimage{campaign: c, path: path, trialDir: dir, prepared: true}
					trialCheckpoint(p, dir)
					c.measureGearWear()
					q := p.f.secondToll.shoals.Jobs[13].Quest
					if run.route == "coal" {
						q = p.f.secondToll.coal.Sounding.Jobs[2].Quest
					}
					if q.ID != run.quest || p.f.Leader != 0 || p.f.Progress.Size != 3 || p.f.done(q.ID) || p.f.progress(q) != q.Goal {
						p.fail("wrong weapon handoff")
					}
					if hero == "alden" {
						c.tick("")
					} else {
						p.fittings = &trialFittings{wearers: map[string]string{q.ID: hero}}
					}
					p.turnInFitting(q, run.pick)
					c.fitBandWeapon(q)
					trialCheckpoint(p, dir)
					gear := p.f.PaidQuests[q.ID].GearID
					if p.f.rewardLoadout(p.f.hero(hero)).worn["main_hand"].ID != gear || p.f.Leader != 0 {
						p.fail("lost weapon after reload")
					}
					if start != 0 && p.f.Elapsed != start {
						p.fail("mismatched departure")
					}
					start = p.f.Elapsed
					if run.route == "coal" {
						pilotSounding(p, dir, true)
					} else {
						pilotLightship(p, dir, 1)
					}
					trialCheckpoint(p, dir)
					if p.downs > 0 || p.wear.items[gear].worn <= 0 || p.f.Leader != 0 || p.f.PaidQuests[q.ID].GearHeroID != hero {
						p.fail("lost weapon route")
					}
					t.Logf("Weapon %s %s from %.1fs, %.1fs worn, %.1fs combat, %d kills, %d%% min HP, %d front damage taken, %d restored", run.quest, hero, start, p.wear.items[gear].worn, float64(c.combat)/10, c.kills, c.low, c.tankHits, c.tankHeals)
				})
			}
		})
	}
}

func (f *fieldSession) payrollFitting() string {
	if f.done("salt_cove") || !f.intakeOpen(mintPayWindow) {
		return ""
	}
	for _, g := range f.Equipment {
		if g.OwnerID == "" || !slices.Contains(f.Lineup[:f.Progress.Size], g.OwnerID) {
			continue
		}
		for id, paid := range f.PaidQuests {
			if paid.GearID != "" && g.ID == paid.GearID && g.OwnerID == paid.GearHeroID && f.done(id) && (strings.HasPrefix(id, "shoal_") || strings.HasPrefix(id, "coal_")) {
				return id
			}
		}
	}
	return ""
}

func TestPayrollFitting(t *testing.T) {
	f := marchingTrio(t)
	f.questItem("done:salt_wages", 1)
	f.questItem("done:shoal_chain", 1)
	f.questItem(underExit, 1)
	f.questItem(underCounter, 1)
	f.questItem(mintWages, 1)
	var g fieldItem
	g.ID, g.OwnerID = "chain", f.Lineup[healer]
	f.Equipment = append(f.Equipment, g)
	f.recordPayout("shoal_chain", questPayout{GearID: g.ID, GearHeroID: g.OwnerID})
	if f.payrollFitting() != "" {
		t.Fatal("counted a road fitting before resolving the payroll")
	}
	f.questItem("done:"+underJob, 1)
	if f.payrollFitting() != "shoal_chain" {
		t.Fatal("missing replacement for the skipped ring")
	}
	f.Equipment[len(f.Equipment)-1].OwnerID = ""
	if f.payrollFitting() != "" {
		t.Fatal("counted unworn equipment")
	}
	f.Equipment[len(f.Equipment)-1].OwnerID = f.Lineup[tank]
	if f.payrollFitting() != "" {
		t.Fatal("counted another hero's receipt")
	}
	f.Equipment[len(f.Equipment)-1] = g
	f.questItem("done:salt_cove", 1)
	if f.payrollFitting() != "" {
		t.Fatal("double-counted the Cove route")
	}
}
