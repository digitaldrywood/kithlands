package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestHomelandHuntGuide(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			h := f.economy.Hunts.Homelands[d.ID]
			f.awardXP(f.rules.Levels[len(f.rules.Levels)-1] - f.Progress.XP)
			preview := func() *huntPreview {
				t.Helper()
				for _, hero := range f.frame(false).Roster {
					if hero.ID == d.ID && hero.Hunt != nil {
						return hero.Hunt
					}
				}
				t.Fatal("missing rare hunt in homeland guide")
				return nil
			}
			v := preview()
			if v.Active || v.Level != h.Level || v.Name != h.Name || v.Trophy != h.Trophy.Name || !strings.Contains(v.Lead, d.Workshop.Bench) || !strings.Contains(v.Lead, f.rareCall(d).Ingredients) {
				t.Fatal("wrong workshop lead", v)
			}
			if !f.travelHome(d.ID) {
				t.Fatal(f.Progress.Message)
			}
			f.callQuarry(h.ID)
			e := f.foe(h.ID)
			if e.Level != h.Level || e.MaxHP != h.Health || f.frame(false).Story.Level != h.Level {
				t.Fatal("hunt scaled to veteran party", e)
			}
			if !f.returnFromVisit() {
				t.Fatal(f.Progress.Message)
			}
			if v = preview(); !v.Active || v.Lead != h.Trail || v.Level != h.Level {
				t.Fatal("missing paid trail", v)
			}
			f.Hunting[h.ID]++
			if v = preview(); v.Level != h.Level {
				t.Fatal("legacy hunt changed the homeland level", v)
			}
		})
	}
}

func TestLegacyQuarryHealth(t *testing.T) {
	f := fresh(t)
	h := f.economy.Hunts.Homelands["alden"]
	for _, mode := range []string{"wrong kind", "ordinary", "living", "active hunt", "named", "negative"} {
		t.Run(mode, func(t *testing.T) {
			s := f.expedition
			s.Foes = []foeState{{fieldEnemy: fieldEnemy{ID: h.ID, Kind: h.Kind}}}
			e := &s.Foes[0]
			switch mode {
			case "wrong kind":
				e.Kind = "unknown"
			case "ordinary":
				e.ID = "vault_hound"
			case "living":
				e.HP = 1
			case "active hunt":
				s.Hunting = map[string]int{h.ID: h.Level}
			case "named":
				e.Name = h.Name
			case "negative":
				e.MaxHP = -1
			}
			if err := f.checkExpedition(&s); err == nil || err.Error() != "invalid patrol health" {
				t.Fatalf("invalid patrol unexpectedly migrated: %+v, error %v", e, err)
			}
		})
	}
}

func TestHomelandQuarries(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			h := f.economy.Hunts.Homelands[d.ID]
			seen := func(v fieldFrame) bool {
				return slices.ContainsFunc(v.Enemies, func(e fieldEnemy) bool { return e.ID == h.ID && e.HP > 0 })
			}
			huntRow := func(v fieldFrame, want bool) journalEntry {
				t.Helper()
				var row journalEntry
				for _, q := range v.Quests {
					if q.ID != h.ID {
						continue
					}
					if row.ID != "" || q.Level != h.Level || q.Done || q.Offer {
						t.Fatalf("unexpected hunt entry %+v", q)
					}
					row = q
				}
				if (row.ID != "") != want {
					t.Fatalf("expected hunt %s visible=%t, got %+v", h.ID, want, row)
				}
				return row
			}
			card := func(v fieldFrame) fieldRecipe {
				for _, r := range v.Recipes {
					if r.Quarry == h.ID {
						return r
					}
				}
				return fieldRecipe{}
			}
			path := filepath.Join(t.TempDir(), "quarry.json")
			reload := func() {
				t.Helper()
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				g, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				f = g
			}
			if v := f.frame(true); seen(v) || bytes.Contains(v.World, []byte(h.ID)) || card(v).ID != "" {
				t.Fatal("uninvited visitor or map marker")
			}
			call := fieldCommand{Action: "make:call_" + h.ID}
			visit := fieldCommand{Action: "story:visit:" + d.ID}
			if pulse(f, fieldCommand{Action: "pin:letter"}).Pinned != "letter" {
				t.Fatal("missing Vale pin")
			}
			v := pulse(f, visit)
			huntRow(v, false)
			visitLevel := v.Story.Level
			if card(v).CanMake || !strings.Contains(card(v).Description, h.Trail) || seen(v) {
				t.Fatal("missing clue or premature summon", v.Message)
			}
			ash, bait := f.economy.Hunts.Ash.ID, d.Technique.Output
			resume := fieldCommand{Action: visit.Action + ":" + h.ID}
			resumeFromCamp := func(unclaimed bool) fieldFrame {
				t.Helper()
				if !f.returnFromVisit() {
					t.Fatal("could not return to camp", f.Progress.Message)
				}
				delete(f.Marks, "track:"+h.ID)
				preview := f.huntPreview(d.ID)
				q := preview.Pending
				if preview.Unclaimed != unclaimed || preview.Active == unclaimed || q == nil || q.ID != h.ID || q.Action != "" || q.NextSite != "" || q.TrophySite != nil {
					t.Fatalf("invalid camp hunt preview: %+v, entry %+v", preview, q)
				}
				stock, lure, trophies, gold := f.count(ash), f.count(bait), f.count(h.Claim), f.Gold
				back := pulse(f, resume)
				if back.Visiting != d.ID || back.Pinned != h.ID || f.Pinned != "letter" || seen(back) == unclaimed {
					t.Fatal("failed to resume hunt", back.Visiting, back.Pinned, back.Message)
				}
				if f.count(ash) != stock || f.count(bait) != lure || f.count(h.Claim) != trophies || f.Gold != gold {
					t.Fatal("resuming spent supplies or collected loot")
				}
				return back
			}
			f.setCount(ash, 2)
			f.setCount(bait, 2)
			pulse(f, call)
			if f.count(ash) != 2 {
				t.Fatal("remote call")
			}
			use(t, f, "bench_"+d.ID)
			f.setCount(bait, 0)
			if card(pulse(f, call)).CanMake || f.count(ash) != 2 {
				t.Fatal("free call")
			}
			f.setCount(bait, 2)
			if !card(f.frame(false)).CanMake {
				t.Fatal("station locked")
			}
			v = pulse(f, call)
			if v.Story.Level != h.Level {
				t.Fatalf("hunt story level %d, want %d", v.Story.Level, h.Level)
			}
			if !seen(v) || !card(v).Hunting || card(v).CanMake || !strings.Contains(v.Story.Description, h.Trail) {
				t.Fatal("no lead", v.Message, v.Story)
			}
			huntRow(v, true)
			at := f.anchor()
			v = pulse(f, fieldCommand{Action: "pin:" + h.ID})
			if v.Pinned != h.ID || f.anchor() != at || len(v.Path) != 0 || f.pending != "" {
				t.Fatal("hunt pin missing or moved party", v.Pinned)
			}
			pulse(f, call)
			if f.count(ash) != 1 || f.count(bait) != 1 {
				t.Fatal("duplicate call")
			}
			level := f.Hunting[h.ID]
			if !f.returnFromVisit() || seen(f.frame(false)) {
				t.Fatal("quarry followed party home")
			}
			v = f.frame(false)
			huntRow(v, false)
			if v.Pinned != "letter" {
				t.Fatal("lost Vale pin on return", v.Pinned)
			}
			reload()
			v = pulse(f, visit)
			huntRow(v, true)
			if v.Pinned != h.ID {
				t.Fatal("lost hunt pin on reentry", v.Pinned)
			}
			if !seen(v) || level == 0 || f.Hunting[h.ID] != level || f.count(ash) != 1 {
				t.Fatal("lost paid call")
			}
			v = resumeFromCamp(false)
			e := f.foe(h.ID)
			if v.Story.Level != e.Level {
				t.Fatalf("reloaded hunt story level %d, enemy level %d", v.Story.Level, e.Level)
			}
			if d.Habitat != nil && (e.Model != d.Habitat.Model || e.Variant != "guardian") {
				t.Fatal("missing native creature")
			}
			if len(f.mesh.route(f.anchor(), e.point)) == 0 {
				t.Fatal("unreachable quarry")
			}
			f.warp(e.point)
			f.hit(e, tank, e.HP*3/4, "link")
			i := slices.IndexFunc(f.Foes, func(p foeState) bool { return p.ID == h.ID })
			f.advanceFoe(i, .1)
			if e.Phase != 2 || f.impactEffect(e, h.Phases[1].Name) != h.Effect {
				t.Fatal("missing second phase", e)
			}
			previous := *e
			reload()
			e = f.foe(h.ID)
			if *e != previous || e.Name != h.Name || e.Livery != h.Livery {
				t.Fatal("changed on reload", previous, e)
			}
			before := f.count(h.Claim)
			f.hit(e, tank, e.HP, "link")
			if f.count(h.Claim) != before || len(f.Drops) == 0 {
				t.Fatal("trophy must wait for pickup")
			}
			v = f.frame(false)
			row := huntRow(v, true)
			if v.Pinned != h.ID || !strings.Contains(strings.ToLower(row.Objective), "loot") {
				t.Fatalf("missing trophy lead after defeat: %+v, pin %s", row, v.Pinned)
			}
			pile := f.Drops[len(f.Drops)-1]
			if row.TrophySite == nil || row.TrophySite.point != pile.point || row.NextSite != pile.ID {
				t.Fatal("trophy route does not match the pile", row)
			}
			if !f.returnFromVisit() || !f.huntPreview(d.ID).Unclaimed {
				t.Fatal("no reminder at camp")
			}
			if e.HP != 0 || e.MaxHP != h.Health || e.Name != h.Name {
				t.Fatalf("defeated quarry %s lost its profile: %q %d/%d", h.ID, e.Name, e.HP, e.MaxHP)
			}
			if d.ID == "alden" {
				e.MaxHP, e.Name = 0, ""
			}
			reload()
			if dead := f.Foes[i]; dead.HP != 0 || dead.MaxHP != h.Health || dead.Name != h.Name || f.Hunting[h.ID] != 0 {
				t.Fatalf("incorrect quarry after reload: %q %d/%d", dead.Name, dead.HP, dead.MaxHP)
			}
			if !f.travelHome(d.ID) {
				t.Fatal(f.Progress.Message)
			}
			if msg := f.Progress.Message; !strings.Contains(msg, h.Trophy.Name) || !strings.Contains(msg, h.Name) || strings.Contains(msg, d.Workshop.Bench) {
				t.Fatal("arrival must direct the party to its unclaimed trophy", msg)
			}
			e = &f.Foes[i]
			v = f.frame(false)
			row = huntRow(v, true)
			if v.Pinned != h.ID || row.TrophySite == nil || row.TrophySite.point != pile.point || seen(v) {
				t.Fatal("lost trophy after leaving the homeland", row)
			}
			if !f.returnFromVisit() {
				t.Fatal(f.Progress.Message)
			}
			delete(f.Marks, "track:"+h.ID)
			untracked := pulse(f, visit)
			if untracked.Pinned != "letter" || !strings.Contains(untracked.Story.Description, h.Name) || untracked.Story.Objective != row.Objective || untracked.Story.Action != "" {
				t.Fatal("untracked arrival must explain pickup without replacing another pin", untracked.Pinned, untracked.Story)
			}
			if resumed := huntRow(resumeFromCamp(true), true); resumed.NextSite != pile.ID || resumed.TrophySite == nil || resumed.TrophySite.point != pile.point {
				t.Fatal("explicit return lost the trophy route", resumed)
			}
			f.warp(f.place("bench_" + d.ID).point)
			stock, lure := f.count(ash), f.count(bait)
			blocked := card(pulse(f, call))
			if !blocked.Stocked || blocked.CanMake || !strings.Contains(blocked.Description, "Collect") || f.Hunting[h.ID] != 0 || f.count(ash) != stock || f.count(bait) != lure || huntRow(f.frame(false), true).NextSite != pile.ID {
				t.Fatal("repeat call hid unclaimed trophy", blocked)
			}
			f.warp(pile.point)
			f.takeLoot(pile.ID + ":" + h.Claim)
			v = f.frame(false)
			huntRow(v, false)
			if v.Pinned == h.ID || f.Marks["track:"+h.ID] > 0 || f.huntPreview(d.ID).Unclaimed {
				t.Fatal("hunt still pinned after trophy pickup")
			}
			f.warp(f.place("bench_" + d.ID).point)
			if !card(f.frame(false)).CanMake {
				t.Fatal("pickup did not unlock another call")
			}
			f.advanceFoe(i, 100)
			if f.count(h.Claim) != before+1 || f.Hunting[h.ID] != 0 || e.HP != 0 || seen(f.frame(false)) {
				t.Fatal("trophy or despawn", f.Progress.Message)
			}
			reload()
			if f.count(h.Claim) != before+1 || seen(f.frame(false)) {
				t.Fatal("lost trophy")
			}
			huntRow(f.frame(false), false)
			if got := f.frame(false).Story.Level; got != visitLevel {
				t.Fatalf("visit level after hunt %d, want %d", got, visitLevel)
			}
			if !f.returnFromVisit() || f.huntPreview(d.ID).Pending != nil {
				t.Fatal("collected trophy still offered at camp")
			}
			camp := f.anchor()
			if stale := pulse(f, resume); stale.Visiting != "" || stale.Pinned != "letter" || f.anchor() != camp || f.Hunting[h.ID] != 0 || f.count(h.Claim) != before+1 {
				t.Fatal("stale hunt request changed camp state", stale.Message)
			}
		})
	}
}

// Starting at a recruited company's camp with the lure ingredients, use the
// normal visit, workshop, movement and combat commands all the way to loot.
func TestTravelForRareHunts(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			runRareHunt(t, d, 6, "counter")
		})
	}
}

func TestResumeHomelandHuntFromCamp(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			runRareHunt(t, d, 6, "resume")
		})
	}
}

func (c *campaign) reloadHunt(home string) {
	c.t.Helper()
	c.f = reloadOrders(c.t, c.f)
	c.v = c.f.frame(true)
	if c.v.Visiting != home {
		c.fail("saved hunt reopened in the wrong region")
	}
}

func (c *campaign) resumeHunt(home string, h *homelandHunt, unclaimed bool) {
	c.t.Helper()
	c.reloadHunt(home)
	for range 20 {
		if c.v.Combat {
			c.fight()
		} else if c.f.Casting.Remaining > 0 {
			c.turn("")
		} else {
			break
		}
	}
	c.tick("story:leave")
	c.reloadHunt("")
	lead := c.f.huntPreview(home)
	if lead.Pending == nil || lead.Pending.ID != h.ID || lead.Unclaimed != unclaimed || lead.Active == unclaimed {
		c.fail("missing hunt on return to camp")
	}
	c.tick("story:visit:" + home + ":" + lead.Pending.ID)
	if c.v.Pinned != h.ID || c.v.Visiting != home || c.f.count(h.Claim) != 0 {
		c.fail("resumed hunt lost its pin or collected loot remotely")
	}
	if !unclaimed {
		return
	}
	for _, row := range c.v.Quests {
		if row.ID != h.ID || row.TrophySite == nil {
			continue
		}
		if !strings.Contains(row.Description, h.Trophy.Name) || !strings.Contains(row.Description, h.Name) {
			c.fail("trophy instructions missing quarry or item")
		}
		for range 160 {
			if c.v.Combat {
				c.fight()
			} else if c.f.inReach(row.TrophySite.point) {
				return
			} else if len(c.f.path) == 0 {
				c.input(fieldCommand{Go: true, point: row.TrophySite.point})
			} else {
				c.turn("")
			}
		}
	}
	c.fail("could not reach the tracked trophy")
}

func TestRareHuntPressure(t *testing.T) {
	if os.Getenv("KITHLANDS_HUNT_MATRIX") != "1" {
		t.Skip("set KITHLANDS_HUNT_MATRIX=1 to compare hunt tactics")
	}
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			for _, level := range []int{5, 6} {
				protected := runRareHunt(t, d, level, "counter")
				slow := runRareHunt(t, d, level, "slow")
				exposed := runRareHunt(t, d, level, "exposed")
				if protected.counters == 0 || protected.downs > 0 || slow.wipes > 0 || exposed.counters != 0 || protected.low-exposed.low < 15 {
					t.Errorf("level %d lowest health with counters %d%%, slower decisions %d%%, exposed %d%%", level, protected.low, slow.low, exposed.low)
				}
			}
		})
	}
}

func runRareHunt(t *testing.T, d storyDef, level int, mode string) campaign {
	t.Helper()
	f := contractParty(t, d.ID)
	h := f.economy.Hunts.Homelands[d.ID]
	f.Progress.XP = f.rules.Levels[level-1]
	f.rest(&f.Progress)
	f.give(f.economy.Hunts.Ash.ID, 1)
	f.give(d.Technique.Output, 1)
	c := campaign{t: t, f: f, low: 100, walkQuests: mode == "resume", ignoreCounters: mode == "exposed", relaxedParty: mode == "slow"}
	c.turn("story:visit:" + d.ID)
	c.visit("bench_" + d.ID)
	c.turn("make:call_" + h.ID)
	if mode == "resume" {
		c.resumeHunt(d.ID, h, false)
		f = c.f
		if f.count(f.economy.Hunts.Ash.ID) != 0 || f.count(d.Technique.Output) != 0 {
			c.fail("summoning ingredients returned after reload")
		}
	}
	if f.Hunting[h.ID] == 0 {
		c.fail("missing quarry")
	}
	issued := false
	for range 180 {
		if f.Hunting[h.ID] == 0 {
			break
		}
		if f.Visiting == "" {
			c.fail("wiped")
		}
		if c.v.Combat {
			issued = false
			c.fight()
		} else if !issued {
			if c.v.Story.Action != "use:"+d.stepID(councilVisit) {
				c.fail("wrong landmark")
			}
			c.tick(c.v.Story.Action)
			issued = true
		} else {
			c.turn("")
		}
	}
	if mode == "resume" {
		c.resumeHunt(d.ID, h, true)
	}
	c.collectTrophy(h.Claim)
	if mode == "resume" {
		c.reloadHunt(d.ID)
		f = c.f
		if f.unclaimedTrophy(h.ID) {
			c.fail("picked up trophy still on ground after reload")
		}
	}
	if f.Hunting[h.ID] != 0 || f.count(h.Claim) != 1 || !slices.ContainsFunc(c.v.Enemies, func(e fieldEnemy) bool { return e.ID == h.ID && e.HP == 0 }) {
		c.fail("missing trophy or death state")
	}
	t.Logf("%s level %d %s: %.1fs, %d encounters, %d counters, %d downs, lowest %d%%", d.ID, level, mode, f.Elapsed, c.encounters, c.counters, c.downs, c.low)
	return c
}

func (c *campaign) collectTrophy(claim string) {
	if c.f.count(claim) != 0 {
		c.fail("trophy collected before looting")
	}
	for _, pile := range c.v.Loot {
		if !slices.ContainsFunc(pile.Items, func(m fieldItem) bool { return m.ID == claim }) {
			continue
		}
		if !pile.Near {
			c.tick("approach-loot:" + pile.ID)
			for range 100 {
				if slices.ContainsFunc(c.v.Loot, func(v lootView) bool { return v.ID == pile.ID && v.Near }) {
					break
				}
				c.tick("")
			}
		}
		c.tick("loot:" + pile.ID + ":" + claim)
		break
	}
}

func TestRecallDuringRareHunt(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			if !f.travelHome(d.ID) {
				t.Fatal(f.Progress.Message)
			}
			id := rarePrefix + d.ID
			f.callQuarry(id)
			e := f.foe(id)
			f.warp(e.point)
			f.hit(e, tank, 3, "link")
			f.recall()
			if f.Hunting[id] == 0 || f.Visiting != "" {
				t.Fatal("lost call or stuck in visit")
			}
			for range 4 {
				f.fight(.1)
			}
			if e.HP > 0 || e.Chasing || e.Returning {
				t.Fatalf("quarry still active after recall, hp=%d returning=%t", e.HP, e.Returning)
			}
			if !f.travelHome(d.ID) || f.foe(id) != e || e.HP != e.MaxHP {
				t.Fatal("paid hunt not restored", f.Progress.Message)
			}
		})
	}
}
