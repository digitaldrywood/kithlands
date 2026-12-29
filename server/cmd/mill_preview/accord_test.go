package main

import (
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestGuardianCampReturn(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			if !f.storyAction("story:" + d.ID) {
				t.Fatal("start")
			}
			f.Chapters[d.ID] = sentinel
			f.questItem("approach:"+d.ID, offerAid)
			resume := func(want string) {
				t.Helper()
				before := f.currentStoryCard()
				if !f.storyAction("story:leave") {
					t.Fatal("leave")
				}
				f = reloadOrders(t, f)
				if c := f.storyCheckpoint(d.ID); c == nil || c.Recap != want || c.Objective != before.Objective || c.Story != before.Name {
					t.Errorf("camp showed %v, want %s", c, want)
				}
				if !f.storyAction("story:" + d.ID) {
					t.Fatal("resume")
				}
				if goal := f.frame(false).Story.Objective; goal == "" || !strings.HasSuffix(f.Progress.Message, goal) {
					t.Errorf("resume showed %q, want %q", f.Progress.Message, goal)
				}
			}
			resume(d.Chronicle.Accord.Clue + " " + d.Chronicle.Accord.Trial.Task)
			f.advanceStory(d.stepID(1), false)
			if f.Progress.Message != d.Chronicle.Accord.Offer {
				t.Fatal("wrong directions at a previous stop", f.Progress.Message)
			}
			f.warp(f.place(d.stepID(sentinel)).point)
			use(t, f, d.stepID(sentinel))
			v := f.frame(false)
			for n := 0; n < trialLimit && v.Trial != nil; n++ {
				v = pulse(f, fieldCommand{Action: v.Trial.Serial + "guide"})
			}
			if f.Chapters[d.ID] != restoration {
				t.Fatal("rescue did not finish")
			}
			resume(d.Chronicle.Accord.Result)
		})
	}
}

func TestGuardianHomecoming(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		f := fresh(t)
		pulse(f, fieldCommand{Action: "story:" + d.ID})
		f.questItem("approach:"+d.ID, offerAid)
		first := *f.homecomingCard(d).Errand
		name := f.contract(d.ID).Name
		if name == "" || strings.Contains(first.Bonus, name) {
			t.Fatalf("%s promised an unsettled contract %q", d.ID, first.Bonus)
		}
		for decision, other := range map[int]int{offerAid: standWatch, standWatch: offerAid} {
			f.Marks["settled:"+d.ID] = decision
			got := f.homecomingCard(d).Errand
			want := f.guardianBonus(d, decision)
			if !strings.Contains(got.Bonus, name+" · 3 heroes\n"+want) || !strings.HasPrefix(got.Bonus, first.Bonus) || strings.Contains(got.Bonus, f.guardianBonus(d, other)) {
				t.Fatalf("%s missing or stale agreement %q", d.ID, got.Bonus)
			}
			got.Bonus = first.Bonus
			if !reflect.DeepEqual(*got, first) {
				t.Fatalf("%s changed the turn-in reward", d.ID)
			}
		}
	}
}

func TestFreshGuardianOutcomes(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			var totals [2]int
			for i, route := range []string{"aid", "watch"} {
				f, _ := pilgrimWorld(t, 42, d.ID)
				for step := 0; step < sentinel; step++ {
					playChapter(t, f, d, step)
				}
				card := f.conversation()
				if card == nil || !card.Approach || len(card.Replies) != 2 {
					t.Fatal("missing guardian decision", f.Progress.Message)
				}
				choice := card.Replies[i]
				if choice.ID != "approach:"+d.ID+":"+route {
					t.Fatal("unexpected guardian reply", choice.ID)
				}
				before, training := f.Progress.XP, f.Masteries[d.ID].Training
				pulse(f, fieldCommand{Action: "reply:" + choice.ID})
				if f.guardianPlan(d.ID) != i+1 || f.Progress.XP != before {
					t.Fatal("choosing the approach must lock it without paying", route)
				}
				playChapter(t, f, d, sentinel)
				gain := f.Progress.XP - before
				if gain <= 0 || f.Masteries[d.ID].Training-training != gain || !strings.Contains(choice.Payout, fmt.Sprintf(" %d XP", gain)) {
					t.Fatalf("%s promised %q, earned %d company XP and %d training", route, choice.Payout, gain, f.Masteries[d.ID].Training-training)
				}
				playChapter(t, f, d, restoration)
				playChapter(t, f, d, homecoming)
				if f.Home != nil || f.Progress.XP != before+gain+originBaseXP || f.Gold != 10 {
					t.Fatal("unexpected fresh homecoming", route, f.Progress.XP, f.Gold)
				}
				totals[i] = f.Progress.XP
				t.Logf("%s approach %d XP, guardian +%d, homecoming %d XP at level %d", route, before, gain, f.Progress.XP, f.activeLevel())
			}
			if totals[0] != totals[1] {
				t.Errorf("guardian choice changed the founder’s final XP from %d in combat to %d on rescue", totals[1], totals[0])
			}
		})
	}
}

func TestGuardianAgreements(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			pulse(f, fieldCommand{Action: "story:" + d.ID})
			f.Chapters[d.ID] = fieldwork
			a := d.Chronicle.Accord
			method := "approach:" + d.ID
			settled := "settled:" + d.ID
			act := func(command string) fieldFrame { return pulse(f, fieldCommand{Action: command}) }
			aid := "reply:" + method + ":aid"
			act(aid)
			f.warp(f.place(d.stepID(fieldwork)).point)
			playChapter(t, f, d, fieldwork)
			c := f.conversation()
			if f.Marks[method] != 0 || c == nil || len(c.Replies) != 2 || c.Name != a.Voice {
				t.Fatal("no decision", c)
			}
			if !strings.Contains(c.Question, "lock your choice") || !strings.Contains(c.Response, fmt.Sprintf("+%d mastery unaided", a.Trial.Mastery)) || !strings.HasSuffix(c.Response, fmt.Sprintf("• %d gold", f.rules.Foes[d.Chronicle.Foe].Gold)) {
				t.Fatal("missing immediate reward comparison", c.Response)
			}
			trial, battle := c.Replies[0], c.Replies[1]
			guardian := strings.TrimPrefix(d.Chronicle.Guard, "The ")
			if !strings.HasPrefix(battle.Label, "Defeat ") || !strings.Contains(battle.Label, guardian) || !strings.HasPrefix(trial.Label, a.Offer) {
				t.Fatal("guardian paths must distinguish victory from the trial", c.Replies)
			}
			if trial.Task != a.Trial.Task || trial.Payout+"\n"+battle.Payout != c.Response {
				t.Fatal("wrong guardian tasks or payouts", c.Replies)
			}
			if c.Reward != "" || !strings.Contains(c.Replies[0].Preview, "fewer wave") || !strings.Contains(c.Replies[1].Preview, f.material(d.Chronicle.Resource).Name+" ×1") {
				t.Fatal("missing contract comparison", c)
			}
			act("reply:" + method + ":decline")
			act(aid)
			if f.Marks[method] != 0 || f.conversation() != nil || f.questHosts()[d.stepID(fieldwork)] != "approach" {
				t.Fatal("closed guardian choice still active")
			}
			pending := f.frame(false).Story
			if pending.ChoiceSite != d.stepID(fieldwork) || pending.ChoiceName != a.Voice || pending.Action != "use:"+d.stepID(sentinel) || pending.ContractBonus != "" {
				t.Fatal("review link replaced the guardian objective", pending)
			}
			use(t, f, d.stepID(fieldwork))
			v := act(aid)
			act("reply:" + method + ":watch")
			if f.questHosts()[d.stepID(fieldwork)] != "" || f.Marks[method] != offerAid || v.Envoy == nil || v.Story.Objective != a.Offer || f.foe(d.stepID(sentinel)) != nil || v.Council == nil || !v.Council.Solved {
				t.Fatal("approach not preserved")
			}
			if v.Story.ChoiceSite != "" || v.Story.ContractBonus != c.Replies[0].Preview || v.Council.Reward != c.Replies[0].Preview || v.Council.Response != a.Trial.Task {
				t.Fatal("trial plan differs from preview", v.Council)
			}
			if h := d.Habitat; h != nil && (v.Envoy.Model != h.Model || v.Envoy.Variant != "guardian" || v.Envoy.Name != d.Chronicle.Guard) {
				t.Fatal("wrong peaceful guardian", v.Envoy)
			}
			before := f.Progress.Wins
			use(t, f, d.stepID(sentinel))
			v = act("")
			if v.Trial == nil || v.Trial.Title != a.Trial.Title || v.Combat {
				t.Fatal("failed to approach", v.Story, v.Message)
			}
			preview := v.Trial.XP
			if !strings.Contains(c.Response, fmt.Sprintf("Trial   %d XP", preview)) {
				t.Fatal("rescue XP differs from decision", c.Response, preview)
			}
			if preview <= 0 || v.Trial.Award == 0 {
				t.Fatal("missing rescue preview", v.Trial)
			}
			v = act(v.Trial.Serial + "guide")
			if v.Trial == nil || v.Trial.Count != 1 || v.Trial.XP != preview || v.Trial.Award != 0 {
				t.Fatal("guide failed")
			}
			reload := func() {
				file := filepath.Join(t.TempDir(), "guardian.json")
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
				g, err := testGame(t).newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				f = g
				v = pulse(f, fieldCommand{Init: true})
			}
			reload()
			if v.Trial == nil || v.Trial.Count != 1 || v.Trial.XP != preview || v.Trial.Award != 0 {
				t.Fatal("lost guardian trial")
			}
			xp := f.Progress.XP
			f.HideObjective = true
			for n := 0; n < trialLimit && v.Trial != nil; n++ {
				v = act(v.Trial.Serial + "guide")
			}
			if f.Chapters[d.ID] != restoration || f.Marks[settled] != offerAid || f.Marks[method] != 0 || f.Progress.Wins != before || v.Envoy != nil {
				t.Fatal("unresolved rescue", v.Message, f.Marks[settled])
			}
			gain := f.Progress.XP - xp
			if strings.Contains(v.Message, v.Story.Objective) {
				t.Fatal("rescue showed hidden directions", v.Message)
			}
			if gain != preview || !strings.HasPrefix(v.Message, fmt.Sprintf("+%d XP", gain)) || !strings.Contains(v.Message, a.Result) {
				t.Fatal("missing rescue reward", gain, v.Message)
			}
			reload()
			if v.Story.ContractBonus != c.Replies[0].Preview || f.Marks[settled] != offerAid || f.Marks["rescueXP:"+d.ID] != 1 {
				t.Fatal("lost agreement")
			}
			f.questItem(method, offerAid)
			f.resolveAccord(d)
			if f.Progress.XP != xp+gain || f.Progress.Message != a.Result {
				t.Fatal("repeated rescue reward", f.Progress.XP, f.Progress.Message)
			}
			for _, step := range []int{restoration, homecoming} {
				playChapter(t, f, d, step)
			}
			if !f.completedOrigin(d.ID) {
				t.Fatal("could not finish after negotiating")
			}

			party := contractParty(t, d.ID)
			party.questItem(settled, f.Marks[settled])
			party.contractAction(d.ID)
			stages := party.contract(d.ID).Stages
			met := 0
			for i, s := range stages {
				party.Contract.Index = i
				live := party.contractStage()
				if s.Waves <= 1 {
					if live != s {
						t.Fatal("changed unrelated stage")
					}
					continue
				}
				v := party.frame(false)
				met++
				if v.Envoy == nil || live.Waves != s.Waves-1 || live.Room == s.Room || v.Story.Objective != a.Aid || party.contractGoal().ID != d.stepID(a.Room) {
					t.Fatal("no change to return mission")
				}
			}
			if met != 1 {
				t.Fatal("expected one rescue stage")
			}
			party.leaveContract(false)
			playContract(t, party, party.contract(d.ID), 1)
		})
	}
}

func TestGuardianReplay(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			key := "settled:" + d.ID
			site := d.stepID(fieldwork)
			guardian := d.stepID(sentinel)
			start := func(previous int) *fieldSession {
				f := fresh(t)
				f.questItem(key, previous)
				if previous == offerAid {
					f.questItem("rescueXP:"+d.ID, 1)
				}
				f.Chapters = map[string]int{d.ID: len(d.Steps)}
				if !f.storyAction("story:" + d.ID) {
					t.Fatal("cannot replay")
				}
				f.Chapters[d.ID] = fieldwork
				f.warp(f.place(site).point)
				playChapter(t, f, d, fieldwork)
				c := f.conversation()
				if c == nil || len(c.Replies) != 2 || !strings.Contains(c.Question, "replaces your contract bonus") {
					t.Fatal("missing replay decision", c)
				}
				frame := pulse(f, fieldCommand{Action: "reply:" + c.Dismiss})
				if frame.Story.ChoiceSite != site || frame.Story.ContractBonus != f.guardianBonus(d, previous) || (frame.Envoy != nil) != (previous == offerAid) {
					t.Fatal("lost previous decision", frame.Story)
				}
				return f
			}
			f := start(offerAid)
			f.warp(f.place(guardian).point)
			for range 12 {
				pulse(f, fieldCommand{})
			}
			if f.foe(guardian) != nil || f.inBattle() {
				t.Fatal("replay started combat")
			}
			path := filepath.Join(t.TempDir(), "replay.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			g, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			xp := g.Progress.XP
			v := pulse(g, fieldCommand{Action: "use:" + guardian})
			if v.Trial == nil || v.Trial.XP != 0 || v.Story.ChoiceSite != "" {
				t.Fatal("trial not locked on start", v.Trial)
			}
			playChapter(t, g, d, sentinel)
			if g.Marks[key] != offerAid || g.Progress.XP != xp {
				t.Fatal("trial replaced bonus or repeated XP")
			}
			for _, prior := range []int{offerAid, standWatch} {
				h := start(prior)
				use(t, h, site)
				next := standWatch
				if prior == standWatch {
					next = offerAid
				}
				card := h.conversation()
				v := pulse(h, fieldCommand{Action: "reply:" + card.Replies[next-1].ID})
				if h.Marks[key] != prior || v.Story.ContractBonus != h.guardianBonus(d, next) || v.Story.ChoiceSite != "" {
					t.Fatal("incorrect pending change")
				}
				playChapter(t, h, d, sentinel)
				if h.Marks[key] != next {
					t.Fatal("explicit choice did not replace bonus")
				}
			}
		})
	}
}

func TestGuardianReplayTraining(t *testing.T) {
	f := fresh(t)
	d := f.story("alden")
	f.Progress.XP = f.rules.Levels[10]
	if !f.storyAction("story:"+d.ID) || f.activeLevel() != 11 || f.heroLevel(d.ID) != 10 {
		t.Fatal("expected a level ten veteran in a level eleven company")
	}
	f.Chapters[d.ID] = sentinel
	f.warp(f.place(d.stepID(fieldwork)).point)
	offer := f.approachRewards(d)
	use(t, f, d.stepID(fieldwork))
	pulse(f, fieldCommand{Action: "reply:approach:alden:aid"})
	use(t, f, d.stepID(sentinel))
	view := f.trialView(d)
	if view == nil {
		t.Fatal("missing rescue trial")
	}
	preview := view.XP
	before, training := f.Progress.XP, f.Masteries[d.ID].Training
	f.HideObjective = true
	var result fieldFrame
	for n := 0; n < trialLimit && view != nil; n++ {
		result = pulse(f, fieldCommand{Action: view.Serial + "guide"})
		view = result.Trial
	}
	gain := f.Masteries[d.ID].Training - training
	company := f.Progress.XP - before
	if gain <= company || preview != gain || !strings.Contains(offer, fmt.Sprintf("Trial   %d XP", gain)) {
		t.Fatalf("trial showed %d, earned %d personal and %d company, offer %s", preview, gain, company, offer)
	}
	if !strings.HasPrefix(result.Message, fmt.Sprintf("+%d XP • Company +%d XP", gain, company)) {
		t.Fatal("missing personal and company rewards", result.Message)
	}
	if f.rescueXP(d) != 0 {
		t.Fatal("trial still offers training after payout")
	}
}

func TestGuardianUnaidedReward(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			pulse(f, fieldCommand{Action: "story:" + d.ID})
			f.questItem("vow:"+d.ID, 1)
			f.Chapters[d.ID] = sentinel
			f.warp(f.place(d.stepID(fieldwork)).point)
			use(t, f, d.stepID(fieldwork))
			c := f.conversation()
			if c == nil || len(c.Replies) != 2 {
				t.Fatal("missing guardian decision", c)
			}
			aid := c.Replies[0]
			pulse(f, fieldCommand{Action: "reply:" + aid.ID})
			site := d.stepID(sentinel)
			f.warp(f.place(site).point)
			v := pulse(f, fieldCommand{Action: "use:" + site})
			if v.Trial == nil || v.Trial.Task != aid.Task || v.Trial.XP <= 0 || v.Trial.Award <= 0 {
				t.Fatal("missing unaided trial", v.Trial)
			}
			base, extra := v.Trial.XP, v.Trial.Award
			if aid.Payout != fmt.Sprintf("Trial   %d XP • +%d mastery unaided", base, extra) {
				t.Fatal("trial payout mismatch", aid.Payout)
			}
			before := f.Masteries[d.ID]
			act := func(key string) {
				t.Helper()
				if v.Trial == nil {
					t.Fatal("trial closed early")
				}
				v = pulse(f, fieldCommand{Action: v.Trial.Serial + key})
			}
			q := d.Chronicle.Accord.Trial
			if q.Kind == "signal" {
				act("2")
			}
			for i, key := range q.solution(q.Start) {
				if q.Kind == "signal" {
					for n := 0; n < 7 && v.Trial.Needle != int(q.Goal[i]-'0'); n++ {
						act("3")
					}
				}
				act(string(key))
			}
			after := f.Masteries[d.ID]
			route := d.Chronicle.Vows[0]
			if !strings.Contains(v.Message, route.Stops[0].Action) || !strings.Contains(v.Message, d.Chronicle.Accord.Result) || !strings.Contains(v.Story.Description, route.Question) {
				t.Fatal("lost rescue outcome or first pledge objective", v.Message, v.Story.Description)
			}
			if f.Chapters[d.ID] != restoration || after.Training-before.Training != base || after.XP-before.XP != base+extra {
				t.Fatalf("promised %s, gained %d training and %d mastery", aid.Payout, after.Training-before.Training, after.XP-before.XP)
			}
		})
	}
}

func TestGuardianPreviewCap(t *testing.T) {
	f := fresh(t)
	d := f.story("alden")
	f.storyAction("story:" + d.ID)
	track := f.Masteries[d.ID]
	caps := f.rules.Mastery.Thresholds
	track.XP = caps[len(caps)-1] - f.rescueXP(d) - 1
	f.Masteries[d.ID] = track
	if preview := f.approachRewards(d); !strings.Contains(preview, "+1 mastery unaided") {
		t.Fatal("did not account for rescue training", preview)
	}
	f.questItem("rescueXP:"+d.ID, 1)
	f.questItem("trial:"+d.stepID(sentinel), 1)
	if preview := f.approachRewards(d); !strings.HasPrefix(preview, "Trial   0 XP\n") {
		t.Fatal("repeated rewards advertised", preview)
	}
}

func TestGuardianTrialWarning(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			pulse(f, fieldCommand{Action: "story:" + d.ID})
			f.Chapters[d.ID] = sentinel
			f.warp(f.place(d.stepID(fieldwork)).point)
			use(t, f, d.stepID(fieldwork))
			f.Target = d.stepID(sentinel)
			check := func(want string) {
				t.Helper()
				v := f.focusReadout()
				if v == nil || v.TrialContact != want {
					t.Fatal("unexpected guardian trial warning", v)
				}
			}
			check(d.Chronicle.Accord.Voice)
			f.HideObjective = true
			check("")
			f.HideObjective = false
			f.reply("reply:approach:" + d.ID + ":watch")
			if f.Marks["approach:"+d.ID] != standWatch {
				t.Fatal("combat was not confirmed")
			}
			check("")
		})
	}
}

func TestGuardianVictoryNotice(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			for _, hide := range []bool{false, true} {
				f := fresh(t)
				pulse(f, fieldCommand{Action: "story:" + d.ID})
				f.Chapters[d.ID] = sentinel
				id := f.Lineup[0]
				track := f.Masteries[id]
				track.Rested = 3 * restUnit
				f.Masteries[id] = track
				f.warp(f.place(d.stepID(fieldwork)).point)
				use(t, f, d.stepID(fieldwork))
				card := f.conversation()
				if card == nil || len(card.Replies) != 2 {
					t.Fatal("missing guardian decision", card)
				}
				battle := card.Replies[1]
				pulse(f, fieldCommand{Action: "reply:" + battle.ID})
				site := d.stepID(sentinel)
				i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == site })
				if i < 0 || f.Marks["approach:"+d.ID] != standWatch {
					t.Fatal("missing guardian or combat plan")
				}
				e := &f.Foes[i]
				if (d.Openers[sentinel] == nil) == (f.natives[site] == nil) {
					t.Fatal("expected exactly one story or native opener")
				}
				f.warp(e.add(point{-2, 0}))
				f.advanceFoe(i, .1)
				seen := f.frame(false).Enemies
				j := slices.IndexFunc(seen, func(v fieldEnemy) bool { return v.ID == site })
				if j < 0 || !liveBlast(e) || seen[j].Cast == "" || seen[j].CastWarning == "" {
					t.Fatal("missing opening cast or warning", e.Cast)
				}
				if !strings.Contains(battle.Task, seen[j].Cast) || !strings.Contains(battle.Task, seen[j].CastWarning) {
					t.Fatalf("decision %q differs from opening %q, %q", battle.Task, seen[j].Cast, seen[j].CastWarning)
				}
				if f.Masteries[id].Rested != track.Rested {
					t.Fatal("preview spent rested XP")
				}
				f.HideObjective = hide
				f.economy.Drops.Ordinary.Potion = 10000
				f.economy.Drops.Starter.Potion = f.economy.Drops.Ordinary.Potion
				potions := f.count("potion")
				before, coins := f.Progress.XP, f.Gold
				f.hit(e, 0, e.MaxHP*10, "link")
				v := f.frame(false)
				gain := f.Progress.XP - before
				gold := f.rules.Foes[e.Kind].Gold
				if want := fmt.Sprintf("Combat   %d XP + 3 rested • %d gold", gain-3, gold); battle.Payout != want {
					t.Fatalf("combat payout %q, want %q", battle.Payout, want)
				}
				if gold <= 0 || f.Gold != coins {
					t.Fatal("guardian gold missing or awarded before looting", gold, f.Gold-coins)
				}
				if f.Chapters[d.ID] != restoration || gain <= 0 || e.LootID == "" {
					t.Fatal("guardian outcome", gain, v.Story)
				}
				for _, want := range []string{e.Name, fmt.Sprintf("+%d XP", gain), "3 rested XP", "Loot the body"} {
					if !strings.Contains(v.Message, want) {
						t.Fatalf("missing %q in %q", want, v.Message)
					}
				}
				if strings.Contains(v.Message, d.Steps[sentinel][2]) == hide || strings.Contains(v.Message, d.Steps[restoration][1]) == hide || !strings.Contains(v.Story.Description, d.Steps[sentinel][2]) {
					t.Fatal("lost story or ignored tracking", v.Message, v.Story)
				}
				potion := f.material("potion").Name
				if f.count("potion") != potions || strings.Contains(v.Message, potion) {
					t.Fatal("guardian potion awarded before looting", v.Message)
				}
				f.warp(e.point)
				receipt := f.takeLoot(e.LootID + ":all")
				if f.Gold-coins != gold || !slices.Contains(receipt, fmt.Sprintf("+%d gold", gold)) {
					t.Fatal("guardian gold differs from preview", battle.Payout, receipt)
				}
				if f.count("potion") != potions+1 || !slices.Contains(receipt, potion) {
					t.Fatal("missing guardian potion on pickup", receipt)
				}
			}
		})
	}
}

func TestGuardianPatrol(t *testing.T) {
	f := fresh(t)
	d := f.story("alden")
	f.storyAction("story:" + d.ID)
	f.Chapters[d.ID] = sentinel
	f.warp(f.place(d.stepID(fieldwork)).point)
	pulse(f, fieldCommand{Action: "reply:approach:" + d.ID + ":watch"})
	if f.Marks["approach:"+d.ID] != 0 {
		t.Fatal("guardian chosen by proximity")
	}
	use(t, f, d.stepID(fieldwork))
	preview := f.conversation().Replies[1].Preview
	frame := pulse(f, fieldCommand{Action: "reply:approach:" + d.ID + ":watch"})
	if frame.Story.ContractBonus != preview || frame.Council == nil || !frame.Council.Solved || frame.Council.Reward != preview || frame.Envoy != nil || f.Marks["approach:"+d.ID] != standWatch {
		t.Fatal("patrol choice was ignored")
	}
	playChapter(t, f, d, sentinel)
	if f.Marks["settled:"+d.ID] != standWatch || f.Marks["rescueXP:"+d.ID] != 0 {
		t.Fatal("missing patrol")
	}
	f = contractParty(t, d.ID)
	f.questItem("settled:"+d.ID, standWatch)
	f.contractAction(d.ID)
	before := f.count(d.Chronicle.Resource)
	f.leaveContract(true)
	if f.count(d.Chronicle.Resource) != before+1 {
		t.Fatal("missing supplies")
	}
}

func TestMoonfenGuardianOpener(t *testing.T) {
	for _, dodge := range []bool{false, true} {
		g := testGame(t)
		g.chooseFounder = true
		f, err := g.newField(fieldShared, "")
		if err != nil {
			t.Fatal(err)
		}
		pulse(f, fieldCommand{Action: "create:oren:song:Willow"})
		d := f.story("oren")
		for step := range sentinel {
			playChapter(t, f, d, step)
		}
		f.rollGear("starfall", 1)
		f.Equipment[0].Power = 7
		f.commerce("equip:" + f.Equipment[0].ID)
		pulse(f, fieldCommand{Action: "reply:approach:oren:watch"})
		v := pulse(f, fieldCommand{Action: "use:" + d.stepID(sentinel)})
		e := f.foe(d.stepID(sentinel))
		waitFor(t, f, func() bool { return e.Remaining > 0 })
		before := f.Progress.HP[0]
		t.Logf("level=%d power=%d before=%d guardian=%d/%d warning=%s", v.Level, v.Party[0].Power, before, e.HP, e.MaxHP, e.Cast)
		center := point{e.AOEX, e.AOEZ}
		for tick := 0; e.Remaining > 0 && tick < 50; tick++ {
			cmd := fieldCommand{}
			if dodge {
				cmd.DX = 1
			}
			pulse(f, cmd)
		}
		lost := before - f.Progress.HP[0]
		t.Logf("dodge=%t lost=%d distance=%.1f remaining=%d", dodge, lost, center.dist(f.anchor()), e.HP)
		if e.Remaining > 0 || e.HP <= 0 || (lost == 0) != dodge || lost >= before/2 {
			t.Fatal("guardian opener did not reward movement")
		}
	}
}

func TestGuardianPreparation(t *testing.T) {
	f, _ := pilgrimWorld(t, 2048, "sol")
	d := f.story("sol")
	f.Chapters[d.ID] = sentinel
	f.warp(f.place(d.stepID(fieldwork)).point)
	f.setCount("ration", 1)
	f.setCount("bandage", 1)
	full := f.member(f.Progress, f.Leader).MaxHP
	f.Progress.HP[f.Leader] = full
	before := f.approachCard(d)
	check := func(want string) {
		t.Helper()
		c := f.approachCard(d)
		if !strings.Contains(c.Question, want) || !strings.Contains(c.Question, "Winning the fight rules out the trial.") || c.Clue != before.Clue || !reflect.DeepEqual(c.Replies, before.Replies) {
			t.Fatalf("expected %q without changing options, got %+v", want, c)
		}
	}
	check("Close to decide later.")
	f.Progress.HP[f.Leader] = full / 2
	check(f.material("ration").Name + " in Bags (B)")
	if f.count("ration") != 1 || f.supply.Cast != "" {
		t.Fatal("advice consumed food")
	}
	f.setCount("ration", 0)
	check("rest before combat")
	f.saveTraining("First Aid", tradeTraining{Skill: 1, Cap: 75})
	check(f.material("bandage").Name + " in Bags (B)")
	f.Cooldowns["bandage:"+f.Lineup[f.Leader]] = 4
	check("rest before combat")
	f.Marks["settled:"+d.ID] = offerAid
	if !strings.Contains(f.approachCard(d).Question, "Close to keep the trial") {
		t.Fatal("displaced prior guardian choice")
	}
}
