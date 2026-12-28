package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestStoryCheckpointRoster(t *testing.T) {
	f := fresh(t)
	saved := filepath.Join(t.TempDir(), "checkpoint.json")
	for _, hero := range f.heroes {
		d := f.story(hero.ID)
		if !f.storyAction("story:" + hero.ID) {
			t.Fatal(hero.ID, f.Progress.Message)
		}
		f.Chapters[hero.ID] = 1
		f.Foes[0].Chasing = true
		if f.storyAction("story:leave") || f.soloID() != hero.ID || f.Chapters[hero.ID] != 1 || f.Progress.Message != "Leave combat before leaving the story. Your checkpoint is safe." {
			t.Fatal(hero.ID, "combat exit should explain the block and preserve the checkpoint", f.Progress.Message)
		}
		f.Foes[0].Chasing = false
		if !f.storyAction("story:leave") {
			t.Fatal(hero.ID, "could not leave")
		}
		if err := f.save(saved); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(fieldShared, saved)
		if err != nil {
			t.Fatal(err)
		}
		var checkpoint *storyCheckpoint
		for _, row := range g.frame(false).Roster {
			if row.ID == hero.ID {
				checkpoint = row.Checkpoint
			}
		}
		if checkpoint == nil || checkpoint.Story == "" || checkpoint.Story != d.Name || checkpoint.Recap != d.Steps[0][2] || checkpoint.Progress == "" || checkpoint.Objective != d.Steps[1][1] {
			t.Fatal(hero.ID, checkpoint)
		}
		if !g.storyAction("story:"+hero.ID) || g.Chapters[hero.ID] != 1 {
			t.Fatal("lost story", hero.ID)
		}
		v := g.frame(false)
		if v.Story.Name != checkpoint.Story || v.Story.Objective != d.Steps[1][1] || v.Story.Progress != checkpoint.Progress {
			t.Fatal(hero.ID, v.Story.Objective)
		}
		for _, row := range v.Roster {
			if row.ID == hero.ID && row.Checkpoint != nil {
				t.Fatal("active story marked paused", hero.ID)
			}
		}
	}
}

func leaveOpeningGuide(t *testing.T, f *fieldSession, id string) {
	t.Helper()
	if !f.storyAction("story:" + id) {
		t.Fatal("missing opening")
	}
	guide := f.place(fellowID(id, 0))
	f.warp(guide.point)
	pulse(f, fieldCommand{Action: "use:" + guide.ID})
	pulse(f, fieldCommand{Action: "reply:aid:" + id + ":0"})
	if f.Fellows[id] == nil || f.Chapters[id] != 0 || !f.storyAction("story:leave") {
		t.Fatal("could not leave the opening guide", f.Progress.Message)
	}
}

func TestOpeningGuideAndRecruitment(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			leaveOpeningGuide(t, f, d.ID)
			f = reloadOrders(t, f)
			for _, row := range f.frame(false).Roster {
				if row.ID != d.ID {
					continue
				}
				if row.Checkpoint != nil || row.PendingGuide == nil || row.PendingGuide.Name != d.Fellow.Title {
					t.Fatal("guide replaced opening", row.Checkpoint, row.PendingGuide)
				}
				if !f.storyAction("story:chapter:"+d.ID) || !f.Fellows[d.ID].Paused || f.currentStoryCard().Name != d.Name {
					t.Fatal("could not start the first chapter independently", f.Progress.Message)
				}
				if !f.storyAction("story:leave") || !f.storyAction(row.PendingGuide.Action) || f.currentStoryCard().Name != d.Fellow.Title || f.Chapters[d.ID] != 0 {
					t.Fatal("lost the guide during recruitment", f.Progress.Message)
				}
				return
			}
			t.Fatal("missing hero")
		})
	}
}

func TestStoryAndGuideCheckpoints(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			chapter := "story:chapter:" + d.ID
			if f.storyAction(chapter) || !f.storyAction("story:"+d.ID) {
				t.Fatal("invalid story start")
			}
			f.Chapters[d.ID] = 1
			f.Pinned = "letter"
			errand := detourID(d.ID)
			f.questItem(errand, 1)
			f.questItem("track:"+errand, 1)
			f.Fellows = map[string]*fellowshipRun{d.ID: {Guide: d.Fellow.home}}
			if !f.storyAction("story:leave") {
				t.Fatal("could not leave guide")
			}
			path := filepath.Join(t.TempDir(), "both.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			g, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			for _, row := range g.frame(false).Roster {
				if row.ID != d.ID {
					continue
				}
				if row.Checkpoint == nil || row.Checkpoint.Story != d.Name || row.PendingGuide == nil {
					t.Fatal("hidden checkpoint", row.Checkpoint, row.PendingGuide)
				}
				if !g.storyAction(chapter) || !g.Fellows[d.ID].Paused || g.currentStoryCard().Objective != row.Checkpoint.Objective {
					t.Fatal("wrong chapter", g.Progress.Message)
				}
				if v := g.frame(false); v.Guidance != "@story" || v.Pinned != "letter" || g.Marks[errand] != 1 {
					t.Fatal("chapter did not resume independently", v.Guidance, v.Pinned, g.Marks[errand])
				}
				if row.PendingErrand == nil || !g.storyAction("story:leave") || !g.storyAction(row.PendingErrand.Action) || g.frame(false).Guidance != errand || g.Chapters[d.ID] != 1 {
					t.Fatal("wrong errand", g.Progress.Message)
				}
				if !g.storyAction("story:leave") || !g.storyAction(row.PendingGuide.Action) || g.currentStoryCard().Name != d.Fellow.Title || g.Chapters[d.ID] != 1 {
					t.Fatal("wrong guide", g.Progress.Message)
				}
				return
			}
			t.Fatal("missing hero")
		})
	}
}

func TestFieldSoloHeroes(t *testing.T) {
	for _, h := range fresh(t).heroes {
		t.Run(h.ID, func(t *testing.T) {
			f := fresh(t)
			if !f.beginSolo(h.ID) {
				t.Fatal("could not start solo")
			}
			if f.beginSolo(h.ID) {
				t.Fatal("nested story")
			}
			v := f.frame(false)
			if len(v.Party) != 1 || v.Party[0].HeroID != h.ID || v.Party[0].Role != h.Role || v.CanSwap {
				t.Fatal("wrong active hero", v.Party)
			}
			var signature fieldSkill
			for _, s := range v.Skills {
				if s.Basic && s.UpgradeName == h.Signature {
					signature = s
					break
				}
			}
			if signature.ID == "" || signature.Owner != 0 || signature.Locked {
				t.Fatal("unusable signature", signature)
			}
			path := filepath.Join(t.TempDir(), "solo.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			b, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			if b.soloID() != h.ID || b.Company[0].Name != h.Name {
				t.Fatal("lost solo lineup")
			}
			e := &f.Foes[0]
			e.point = f.anchor().add(point{1, 0})
			e.HP = 100
			e.MaxHP = 100
			e.Chasing = true
			e.Timer = 5
			f.Progress.HP[0] -= 8
			before := f.Progress.HP[0]
			pulse(f, fieldCommand{Target: e.ID, Action: signature.ID})
			waitFor(t, f, func() bool { return f.Casting.Remaining <= 0 })
			if f.Cooldowns[signature.ID] <= 0 {
				t.Fatal("did not cast")
			}
			if h.Role == f.heroes[healer].Role {
				if f.Progress.HP[0] <= before {
					t.Fatal("no single heal")
				}
			} else if e.HP >= 90 {
				t.Fatal("no damage")
			}
			f.unlock(h.ID)
			f.endSolo()
			if f.soloID() != "" || !f.unlocked(h.ID) || f.Lineup[0] != "alden" {
				t.Fatal("no return")
			}
		})
	}
}

func TestFallenSwapPreview(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("brin")
	f.Leader = healer
	f.Progress.HP[tank] = 0
	s := reloadOrders(t, f)
	preview := s.previewSwap(s.hero("brin"))
	if preview == nil || preview.Blocked != "Help Alden up or rest before replacing them." {
		t.Fatal("missing recovery instructions", preview)
	}
	s.swap("brin")
	if s.Lineup[tank] != "alden" || s.Progress.Message != preview.Blocked {
		t.Fatal("preview does not match refusal", s.Progress.Message)
	}
	s.rest(&s.Progress)
	if s.previewSwap(s.hero("brin")).Blocked != "" {
		t.Fatal("stale blocker after resting")
	}
	s.swap("brin")
	if s.Lineup[tank] != "brin" {
		t.Fatal("swap failed after resting", s.Progress.Message)
	}
}

func TestReserveSwapPreview(t *testing.T) {
	f := marchingTrio(t)
	for i := range f.Progress.Size {
		f.defaultAuto(i)
	}
	for _, h := range f.heroes {
		f.unlock(h.ID)
	}
	for _, slot := range []string{"body", "head"} {
		f.rollGear(f.classPiece(f.hero("brin"), slot).ID, 2)
		f.commerce("outfit:brin:wear:" + f.Equipment[len(f.Equipment)-1].ID)
	}
	compare := func(id string) {
		t.Helper()
		lineup := f.Lineup
		var plan *swapPreview
		for _, h := range f.frame(false).Roster {
			if h.Active && h.Swap != nil {
				t.Fatal("offered active hero", h.ID)
			}
			if h.ID == id {
				plan = h.Swap
			}
		}
		if plan == nil || lineup != f.Lineup {
			t.Fatal("missing or mutating forecast", id)
		}
		if id == "brin" && plan.Worn != 2 {
			t.Fatal("lost reserve equipment", plan)
		}
		f.swap(id)
		m := f.frame(false).Party[plan.Slot]
		if m.HeroID != id || m.MaxHP != plan.MaxHP || m.Power != plan.Power || m.Armor != plan.Armor || m.Tactic.Switch != plan.Orders {
			t.Fatalf("%s preview %+v, actual %d %d %d %s", id, plan, m.MaxHP, m.Power, m.Armor, m.Tactic.Switch)
		}
	}
	for _, h := range f.heroes[3:] {
		slot := f.roleIndex(f.roleOrder(h.Role))
		original := f.Lineup[slot]
		compare(h.ID)
		f.updateProfile(slot, fieldOrder{Mode: "switch", Switch: "boss"})
		compare(original)
		compare(h.ID)
		if f.profilePair(slot).Switch != "boss" {
			t.Fatal("lost hero orders", h.ID)
		}
		compare(original)
	}
	f.Progress.HP[0] = 3
	f.Mana[0] = 5
	f.swap(f.Lineup[0])
	if f.Progress.HP[0] != 3 || f.Mana[0] != 5 {
		t.Fatal("repeated swap restored resources")
	}
	f.Foes[0].Chasing = true
	for _, h := range f.frame(false).Roster {
		if h.Swap != nil {
			t.Fatal("swap forecast in combat")
		}
	}
}

func TestLegacyReserveRecovery(t *testing.T) {
	f := fresh(t)
	f.unlock("brin")
	delete(f.Unlocked, "alden")
	f.Progress.HP[0] = 3
	path := filepath.Join(t.TempDir(), "legacy.json")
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
	reload()
	f.swap("brin")
	reload()
	f.swap("alden")
	if f.Lineup[0] != "alden" || f.Progress.HP[0] != 3 {
		t.Fatal("lost original hero", f.Lineup, f.Progress.HP)
	}
}

func TestInsertionPreservesCaster(t *testing.T) {
	f := fresh(t)
	f.unlock("fenn")
	f.Tide = &tidePulse{Hero: "fenn", Owner: 1, Next: .75, Ticks: 2}
	f.Attack[1], f.decisions[1] = 1.4, "Healing"
	f.unlock("rook")
	if f.Tide == nil || f.Tide.Owner != 2 || f.Tide.Next != .75 || f.Tide.Ticks != 2 {
		t.Fatal("lost active caster on insertion", f.Tide)
	}
	if f.Attack[1] != 0 || f.decisions[1] != "" || f.Attack[2] != 1.4 || f.decisions[2] != "Healing" {
		t.Fatal("attack state did not follow Fenn", f.Attack, f.decisions)
	}
	f.Pool = emberPool{Hero: "rook", Owner: 1, Ticks: 2, Next: .25}
	f.unlock("vara")
	f.swap("vara")
	if f.Pool.Ticks != 0 || f.Lineup[1] != "vara" {
		t.Fatal("lingering pool", f.Pool)
	}
}

func TestReserveVitals(t *testing.T) {
	f := fresh(t)
	f.unlock("brin")
	f.unlock("mira")
	f.Progress.HP[0], f.Mana[0] = 3, 7.5
	f.Progress.HP[1], f.Mana[1] = 6, 20
	f.swap("brin")
	if f.Lineup[0] != "brin" || f.Progress.HP[0] != f.member(f.Progress, 0).MaxHP || f.Mana[0] != 100 {
		t.Fatal("new reserve inherited wounds")
	}
	path := filepath.Join(t.TempDir(), "reserve.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	for _, hero := range g.frame(false).Roster {
		if hero.ID == "alden" && hero.ReserveStatus != "3 HP · 7 MP" {
			t.Fatal("missing reserve preview", hero.ReserveStatus)
		}
	}
	g.swap("alden")
	if g.Lineup[0] != "alden" || g.Progress.HP[0] != 3 || g.Mana[0] != 7.5 {
		t.Fatal("returning from reserve restored resources", g.Lineup, g.Progress.HP, g.Mana)
	}
	g.changeClass("alden:chain")
	if g.Lineup != [3]string{"brin", "alden", "mira"} || g.Progress.HP[1] != 3 || g.Mana[1] != 7.5 || g.Progress.HP[2] != 6 || g.Mana[2] != 20 {
		t.Fatal("class change lost hero resources", g.Lineup, g.Progress.HP, g.Mana)
	}
}

func TestReserveRest(t *testing.T) {
	f := fresh(t)
	f.unlock("mira")
	f.unlock("brin")
	f.Progress.HP[0] = 0
	f.Leader = 1
	f.swap("brin")
	f.changeClass("mira:chain")
	if f.Lineup[0] != "alden" || f.Progress.HP[0] != 0 || f.hero("mira").ClassID == "chain" {
		t.Fatal("roster change replaced a fallen hero")
	}
	f.Progress.HP[0], f.Mana[0] = 2, 17
	f.swap("brin")
	if f.ReserveVitals["alden"] != (reserveVitals{2, 17}) {
		t.Fatal("missing reserve", f.ReserveVitals)
	}
	use(t, f, "camp")
	f.swap("alden")
	if f.Lineup[0] != "alden" || f.Progress.HP[0] != f.member(f.Progress, 0).MaxHP || f.Mana[0] != 100 || len(f.ReserveVitals) != 0 {
		t.Fatal("rest missed reserves", f.Progress.HP, f.Mana, f.ReserveVitals)
	}
}

func TestFieldPartySwap(t *testing.T) {
	f := fresh(t)
	f.swap("brin")
	if f.Lineup[0] != "alden" {
		t.Fatal("swapped locked hero")
	}
	f.unlock("oren")
	f.Progress.XP = 24
	if f.Progress.Size != 2 || f.Lineup[1] != "oren" || f.frame(false).Skills[3].Owner != 1 {
		t.Fatal("support before damage")
	}
	f.Leader = 1
	f.unlock("vara")
	if f.Progress.Size != 3 || f.Lineup != [3]string{"alden", "vara", "oren"} || f.Leader != 2 {
		t.Fatal(f.Lineup)
	}
	f.unlock("brin")
	pulse(f, fieldCommand{Action: "swap:brin"})
	if f.Lineup[0] != "brin" || f.Company[0].Class != "brawler" {
		t.Fatal("wrong swap")
	}
	f.Foes[0].Chasing = true
	f.swap("alden")
	if f.Lineup[0] != "brin" {
		t.Fatal("swapped during combat")
	}
}

func TestFieldFirstStoryAuto(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			pulse(f, fieldCommand{Action: "story:" + d.ID})
			low := f.Progress.HP[0]
			attacks := 0
			for i := range d.Steps {
				if i == sentinel || f.earlyStoryPatrol(d, i) {
					for range 20 * time.Second / fieldPulse {
						if f.inBattle() || f.Progress.HP[0]*5 >= f.member(f.Progress, 0).MaxHP*4 {
							break
						}
						pulse(f, fieldCommand{})
					}
					t.Logf("step %d level %d health %d/%d", i, f.activeLevel(), f.Progress.HP[0], f.member(f.Progress, 0).MaxHP)
				}
				pulse(f, fieldCommand{Action: "use:" + d.stepID(i)})
				for tick := 0; tick < 500 && f.Chapters[d.ID] == i && f.soloID() != ""; tick++ {
					var cmd fieldCommand
					if trial := f.trialView(d); trial != nil {
						cmd.Action = trial.Serial + "guide"
					} else if i == homecoming || i == fieldwork || i == 0 {
						cmd.Action = chapterReply(d.ID, f.conversation())
					}
					if cmd.Action == "" && tick%5 == 0 && f.inBattle() {
						v := f.frame(false)
						m := v.Party[f.Leader]
						switch {
						case m.DodgeExit != nil && len(f.path) == 0:
							cmd = fieldCommand{Go: true, point: *m.DodgeExit}
						case m.HP*2 < m.MaxHP && f.count("potion") > 0 && f.Cooldowns["potion"] <= 0:
							cmd.Action = "potion"
						case v.Focus != nil && !v.Focus.Closing && v.Focus.Distance >= v.Focus.Reach && len(f.path) == 0 && m.Impact <= 0 && v.Remaining <= 0:
							cmd.Action = "engage:" + v.Target
						}
					}
					v := pulse(f, cmd)
					low = min(low, f.Progress.HP[0])
					for _, e := range v.Events {
						if e.Actor == "0" && e.Amount > 0 && e.Target == d.stepID(i) {
							attacks++
						}
					}
				}
				if f.Chapters[d.ID] <= i {
					t.Fatalf("story failed at %d, %v, %s", i, f.anchor(), f.Progress.Message)
				}
			}
			if attacks == 0 {
				t.Fatal("missing basic attacks")
			}
			t.Logf("%.1fs, %d attacks, minimum health %d", f.Elapsed, attacks, low)
		})
	}
}

func TestFieldActiveObjective(t *testing.T) {
	f := fresh(t)
	d := f.story("alden")
	check := func(want string, recap bool) {
		t.Helper()
		expected := map[string]bool{d.stepID(-1): true, d.stepID(-2): true, want: true}
		if recap {
			expected[d.stepID(0)] = true
		}
		for _, s := range f.world.Sites {
			if s.Kind != "story" {
				continue
			}
			if action, ok := f.siteAction(s); ok {
				if !expected[s.ID] {
					t.Fatal("stale objective", s.ID)
				}
				if recap && s.ID == d.stepID(0) && action.Label != "Talk to "+d.Opening.Speaker {
					t.Fatal("expected a conversation with the opening speaker", action.Label)
				}
				delete(expected, s.ID)
			}
		}
		if len(expected) != 0 {
			t.Fatal("missing story interactions", expected)
		}
	}
	pulse(f, fieldCommand{Action: "story:alden"})
	check(d.stepID(0), false)
	use(t, f, d.stepID(-2))
	if f.Chapters["alden"] != 0 {
		t.Fatal("resident advanced story")
	}
	use(t, f, d.stepID(0))
	check(d.stepID(0), false)
	pulse(f, fieldCommand{Action: chapterReply(d.ID, f.conversation())})
	check(d.stepID(1), true)
	use(t, f, d.stepID(0))
	if f.Chapters[d.ID] != 1 || f.currentStoryCard().Action != "use:"+d.stepID(1) {
		t.Fatal("reminder displaced the active objective")
	}
	f = contractParty(t, "alden")
	f.contractAction("alden")
	check(f.contractGoal().ID, false)
	use(t, f, d.stepID(-2))
	if f.Contract.Index != 0 || f.Contract.Wave != 0 {
		t.Fatal("resident advanced contract")
	}
	use(t, f, d.stepID(-1))
	if f.Contract == nil || f.conversation() == nil || f.conversation().Dismiss != "contract:stay" {
		t.Fatal("gate skipped the abandonment warning")
	}
	pulse(f, fieldCommand{Action: "reply:contract:stay"})
	pulse(f, fieldCommand{Action: "reply:contract:abandon:alden"})
	if f.Contract == nil || f.conversation() != nil {
		t.Fatal("dismissed gate allowed a stale exit")
	}
	use(t, f, d.stepID(-1))
	pulse(f, fieldCommand{Action: "reply:contract:abandon:alden"})
	if f.Contract != nil {
		t.Fatal("contract exit failed")
	}
}
