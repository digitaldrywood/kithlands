package main

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func chapterReply(id string, card *councilCard) string {
	if card != nil && len(card.Replies) > 1 && card.Replies[0].ID == "homecoming:"+id && card.Replies[len(card.Replies)-1].ID == "pupil:"+id+":begin" {
		return "reply:" + card.Replies[0].ID
	}
	if card != nil && len(card.Replies) == 3 && card.Replies[0].ID == "homecoming:"+id && card.Replies[1].ID == "keeper:0" {
		return "reply:" + card.Replies[0].ID
	}
	if card != nil && len(card.Replies) == 2 && card.Replies[0].ID == "homecoming:rook" && card.Replies[1].ID == "lostcoals:begin" {
		return "reply:" + card.Replies[0].ID
	}
	if card != nil && len(card.Replies) == 2 && card.Replies[1].ID == "unpledged:"+id {
		return "reply:" + card.Replies[1].ID
	}
	if card != nil && len(card.Replies) == 2 && card.Replies[0].ID == "homecoming:sol" && card.Replies[1].ID == "lastwatch:stay" {
		return "reply:" + card.Replies[0].ID
	}
	if card != nil && len(card.Replies) == 3 && card.Replies[0].ID == "homecoming:fenn" && card.Replies[1].ID == "manifest:test" && card.Replies[2].ID == "manifest:assay" {
		return "reply:" + card.Replies[0].ID
	}
	if card != nil && len(card.Replies) == 2 && card.Replies[0].ID == "homecoming:alden" && card.Replies[1].ID == "nine:work" {
		return "reply:" + card.Replies[0].ID
	}
	if card != nil && len(card.Replies) == 2 && card.Replies[0].ID == "opening:"+id && card.Replies[1].ID == "kit:"+id {
		return "reply:" + card.Replies[0].ID
	}
	if card != nil && len(card.Replies) == 1 && (card.Replies[0].ID == "opening:"+id || card.Replies[0].ID == "homecoming:"+id) {
		return "reply:" + card.Replies[0].ID
	}
	return ""
}

func playChapter(t *testing.T, f *fieldSession, d storyDef, step int) {
	t.Helper()
	s := f.place(d.stepID(step))
	if (step == sentinel || f.earlyStoryPatrol(d, step)) && f.count("ration") > 0 && f.Progress.HP[f.Leader] < f.member(f.Progress, f.Leader).MaxHP && !f.inBattle() {
		pulse(f, fieldCommand{Action: "consume:ration"})
		for range 100 {
			if f.supply.Cast == "" {
				break
			}
			pulse(f, fieldCommand{})
		}
	}
	pulse(f, fieldCommand{Action: "use:" + s.ID})
	for tick := range 550 {
		if f.Chapters[d.ID] > step {
			return
		}
		var cmd fieldCommand
		if trial := f.trialView(d); trial != nil {
			cmd.Action = trial.Serial + "guide"
		} else if (step == homecoming || step == fieldwork || step == 0) && f.near(s) && f.pending == "" && !f.inBattle() {
			cmd.Action = chapterReply(d.ID, f.conversation())
		} else if tick%6 == 0 {
			if v := f.frame(false); v.Combat {
				if exit := v.Party[f.Leader].DodgeExit; exit != nil && len(f.path) == 0 {
					pulse(f, fieldCommand{Go: true, point: *exit})
					continue
				}
				if v.Party[f.Leader].HP*2 < v.Party[f.Leader].MaxHP && f.count("potion") > 0 && f.Cooldowns["potion"] <= 0 {
					pulse(f, fieldCommand{Action: "potion"})
					continue
				}
				skills := v.Skills
				for _, skill := range skills {
					if skill.Counter && !skill.Locked && skill.Remaining == 0 && f.Casting.Remaining == 0 {
						cmd.Action = skill.ID
						break
					}
				}
				for _, skill := range skills {
					if cmd.Action == "" && skill.Remaining == 0 && !skill.Locked && f.Casting.Remaining == 0 && skill.ID != "retreat" && skill.ID != "potion" && skill.ID != "guard" {
						cmd.Action = skill.ID
						break
					}
				}
			} else if len(f.path) == 0 {
				cmd.Action = "use:" + s.ID
			}
		}
		pulse(f, cmd)
	}
	t.Fatalf("stuck in %s step %d by %v destination %v, %s, party HP %v", d.ID, step, f.anchor(), s.point, f.Progress.Message, f.Progress.HP)
}
func TestHostSlideBudget(t *testing.T) {
	f := fresh(t)
	center := f.place("assay_stove").point
	for _, sign := range []float64{-1, 1} {
		start := center.add(point{Z: hostRadius})
		next := start.add(point{X: .2 * sign, Z: -.025})
		at := f.walkPastHost(start, next)
		if start.dist(at) > start.dist(next)+1e-8 || at.dist(center) < hostRadius-1e-8 || (at.X-start.X)*sign < .19 {
			t.Fatalf("slide from %v to %v landed at %v", start, next, at)
		}
	}
}

func TestHostClearance(t *testing.T) {
	f := fresh(t)
	for _, site := range f.world.Sites {
		if host := f.hostAt(site.point); host.ID != "" && host.ID != site.ID {
			t.Errorf("click on %s at %v intercepted by %s at %v", site.ID, site.point, host.ID, host.point)
		}
	}
}

func TestStoryHostSpacing(t *testing.T) {
	f := fresh(t)
	for _, d := range f.storyDefs {
		for i, step := range d.Steps {
			site := f.place(d.stepID(i))
			if step[0] != "npc" {
				if f.hostAt(site.point).ID != "" {
					t.Fatal("blocked story object", site.ID)
				}
				continue
			}
			t.Run(site.ID, func(t *testing.T) {
				f := fresh(t)
				f.storyAction("story:" + d.ID)
				f.Chapters[d.ID] = i
				for _, mode := range []string{"ground", "direct", "keyboard"} {
					f.warp(site.add(point{2.5, 0}))
					switch mode {
					case "ground":
						f.path = f.groundRoute(site.point)
					case "direct":
						f.useSite(site.ID)
					case "keyboard":
						f.direction = point{-1, 0}
					}
					for range 25 {
						f.walkLeader(.05)
					}
					if !f.near(site) || f.anchor().dist(site.point) < 1.19 {
						t.Fatal(mode, site.Name, f.anchor(), site.point)
					}
					if mode == "direct" && i == 0 {
						f.interact()
						if f.openingCard(d) == nil {
							t.Fatal("missing opening conversation", site.Name)
						}
					}
				}
			})
		}
	}
}

func TestOpeningRecap(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			host := d.stepID(0)
			f.warp(f.place(host).point)
			f.advanceStory(host, false)
			f.reply("reply:opening:" + d.ID)
			if f.Chapters[d.ID] != 1 {
				t.Fatal("opening was not accepted")
			}
			if d.Steps[0][0] != "npc" {
				if _, ok := f.siteAction(f.place(host)); ok || f.questHosts()[host] != "" {
					t.Fatal("spent opening prop still prompts for a conversation", host)
				}
				f.advanceStory(host, false)
				if f.conversation() != nil {
					t.Fatal("spent prop offered a recap", host)
				}
				return
			}
			key := detourID(d.ID)
			f.journalAction("pin:" + key)
			f = reloadOrders(t, f)
			f.warp(f.place(host).point)
			view := f.frame(false)
			if view.Guidance != key || view.Story.ReminderSite != host || view.QuestHosts[host] != "active" || !slices.ContainsFunc(view.Nearby, func(o fieldOption) bool {
				return o.ID == host && o.Label != ""
			}) {
				t.Fatal("missing active speaker or lost side quest", view.Guidance, view.QuestHosts[host], view.Nearby)
			}
			gold, xp, gear, at := f.Gold, f.Progress.XP, len(f.Equipment), f.anchor()
			recap := "recap:" + d.ID
			open := func() {
				t.Helper()
				f.useSite(host)
				f.interact()
				card := f.conversation()
				if card == nil || card.Errand == nil || card.Errand.Status != "active" || card.Name != d.Opening.Speaker ||
					!strings.Contains(card.Question+" "+card.Clue+" "+card.Errand.Work, view.Story.Objective) {
					t.Fatal("missing current objective at original speaker", card, view.Story.Objective)
				}
				if card.Dismiss != recap+":decline" || len(card.Replies) != 2 || card.Replies[0].ID != recap || card.Replies[1].ID != "kit:"+d.ID {
					t.Fatal("expected tracking, preparation and dismissal", card)
				}
			}
			check := func(target string) {
				t.Helper()
				if v := f.frame(false); v.Guidance != target || f.Chapters[d.ID] != 1 || f.anchor() != at || len(f.path) != 0 ||
					f.Gold != gold || f.Progress.XP != xp || len(f.Equipment) != gear {
					t.Fatal("recap changed tracking, story progress, position or rewards", v.Guidance, target)
				}
			}
			open()
			check(key)
			f.reply("reply:opening:" + d.ID)
			check(key)
			f.reply("reply:" + recap + ":decline")
			if f.conversation() != nil {
				t.Fatal("recap did not close")
			}
			f.reply("reply:" + recap)
			check(key)
			open()
			f.reply("reply:" + recap)
			check("@story")
			if f.conversation() != nil {
				t.Fatal("tracking did not close the recap")
			}
		})
	}
}

func TestPledgeReminderAfterReload(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		for i, route := range d.Chronicle.Vows {
			t.Run(d.ID+"/"+route.Title, func(t *testing.T) {
				check := func(evidence, repair int, target vowStop) {
					t.Helper()
					f := fresh(t)
					f.storyAction("story:" + d.ID)
					f.Chapters[d.ID] = restoration
					f.questItem("vow:"+d.ID, i+1)
					f.questItem("evidence:"+d.ID, evidence)
					f.questItem("repair:"+d.ID, repair)
					f = reloadOrders(t, f)
					story := f.currentStoryCard()
					if story.Objective != target.Action || (repair == 0 && !strings.Contains(story.Description, route.Question)) {
						t.Fatal("journal lost pledge question or objective", story.Description, story.Objective)
					}
					site := f.reminderSite(d)
					if target.Site == 0 {
						if site != "" {
							t.Fatal("reminder displaced pledge interaction")
						}
						return
					}
					f.warp(f.place(site).point)
					f.useSite(site)
					f.interact()
					if d.Steps[0][0] != "npc" {
						f.reply("reply:reminder:" + d.ID)
					}
					card := f.conversation()
					want := route.Question
					if repair > 0 {
						want = route.Setbacks[repair-firstRepairChoice]
					} else if evidence > 0 {
						want = route.Stops[evidence-1].Note
					}
					to := f.place(d.stepID(target.Site))
					if !f.near(to) {
						want += fmt.Sprintf("\n%.0f m %s", math.Ceil(f.anchor().dist(to.point)), compassDirection(f.anchor(), to.point))
					}
					if card == nil || card.Question != target.Action || card.Clue != want {
						t.Fatalf("expected %q with %q, got %+v", target.Action, want, card)
					}
				}
				for n, stop := range route.Stops {
					check(n, 0, stop)
				}
				check(len(route.Stops), 0, vowStop{Site: councilVisit, Action: "Report to " + d.Chronicle.Speaker})
				check(len(route.Stops), firstRepairChoice+(route.Correct+1)%len(route.Options), route.Repair)
			})
		}
	}
}

func TestGuardianReminder(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			for _, plan := range []int{0, standWatch, offerAid} {
				f := fresh(t)
				f.storyAction("story:" + d.ID)
				f.Chapters[d.ID] = sentinel
				f.questItem("approach:"+d.ID, plan)
				f = reloadOrders(t, f)
				site := f.reminderSite(d)
				f.warp(f.place(site).point)
				f.useSite(site)
				f.interact()
				if d.Steps[0][0] != "npc" {
					f.reply("reply:reminder:" + d.ID)
				}
				card := f.conversation()
				want := d.Opening.Recaps[sentinel-1]
				switch plan {
				case 0:
					a := d.Chronicle.Accord
					want = a.Clue + "\n" + a.trialDirection()
					story := f.currentStoryCard()
					if story.Objective != a.Choice || !strings.Contains(story.Description, a.Voice) || story.ChoiceSite != d.stepID(fieldwork) || f.guardianPlan(d.ID) != 0 {
						t.Fatal("missing guardian choice after reload", story)
					}
				case offerAid:
					want = d.Chronicle.Accord.Trial.Task
				}
				if card == nil || card.Clue != want || card.Question != f.currentStoryCard().Objective {
					t.Fatalf("plan %d expected %q, got %+v", plan, want, card)
				}
			}
		})
	}
}

func expectedRecap(d storyDef, step int) string {
	if step == sentinel {
		return d.Chronicle.Accord.Clue + "\n" + d.Chronicle.Accord.trialDirection()
	}
	return d.Opening.Recaps[step-1]
}

func TestResidentReminder(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		if d.Steps[0][0] == "npc" {
			continue
		}
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			site := d.stepID(-2)
			open := func() *councilCard {
				t.Helper()
				f.warp(f.place(site).point)
				f.useSite(site)
				f.interact()
				card := f.conversation()
				if card == nil || card.Name != d.Resident {
					t.Fatal("missing resident", card)
				}
				return card
			}
			if open().Reminder != "" || f.frame(false).Story.ReminderSite != "" {
				t.Fatal("offered reminder before acceptance")
			}
			f.reply("reply:resident:" + d.ID + ":decline")
			f.warp(f.place(d.stepID(0)).point)
			f.advanceStory(d.stepID(0), false)
			f.reply("reply:opening:" + d.ID)
			key := detourID(d.ID)
			f.journalAction("pin:" + key)
			f = reloadOrders(t, f)
			original := open()
			at, gold, xp, gear := f.anchor(), f.Gold, f.Progress.XP, len(f.Equipment)
			if f.frame(false).Story.ReminderSite != site || original.Reminder != "reminder:"+d.ID || len(original.Replies) != 3 || f.questHosts()[site] != "active" {
				t.Fatal("missing question or reminder", original)
			}
			for step := 1; step <= homecoming; step++ {
				f.Chapters[d.ID] = step
				want := f.currentStoryCard()
				f.reply("reply:" + original.Reminder)
				c := f.conversation()
				if c == nil || c.Name != d.Resident || c.Clue != expectedRecap(d, step) || c.Question != want.Objective || c.Errand == nil || c.Errand.Status != "active" {
					t.Fatal("wrong chapter reminder", step, c)
				}
				f.reply("reply:" + original.Replies[d.Council.Correct].ID)
				f.reply("reply:" + c.Dismiss)
				f.reply("reply:recap:" + d.ID)
				if f.conversation() != nil || f.Chapters[d.ID] != step || f.anchor() != at || len(f.path) != 0 || f.Gold != gold || f.Progress.XP != xp || len(f.Equipment) != gear || f.Marks["council:"+d.ID] != 0 {
					t.Fatal("reminder altered gameplay", step)
				}
				if step == 1 && f.frame(false).Guidance != key {
					t.Fatal("lost pinned detour")
				}
				if !slices.Equal(open().Replies, original.Replies) {
					t.Fatal("council answers changed")
				}
			}
			f.Chapters[d.ID] = 1
			before := f.count(d.Council.Supply)
			f.reply("reply:" + original.Replies[d.Council.Correct].ID)
			if !f.conversation().Solved || f.conversation().Reminder == "" {
				t.Fatal("training displaced reminder")
			}
			f.reply("reply:" + original.Reminder)
			f.reply("reply:recap:" + d.ID)
			if f.conversation() != nil || f.frame(false).Guidance != "@story" || len(f.Equipment) != gear || f.count(d.Council.Supply) != before+1 {
				t.Fatal("failed to resume story after training")
			}
		})
	}
}

func TestOpeningRecapProgress(t *testing.T) {
	for _, origin := range fresh(t).storyDefs {
		if origin.Steps[0][0] != "npc" {
			continue
		}
		id := origin.ID
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + id)
			d := f.story(id)
			host := d.stepID(0)
			f.warp(f.place(host).point)
			f.advanceStory(host, false)
			offer := f.conversation().Errand
			f.reply("reply:opening:" + id)
			for step := 1; step <= homecoming; step++ {
				f.Chapters[id] = step
				want := f.currentStoryCard()
				f.advanceStory(host, false)
				card := f.conversation()
				if card == nil || card.Quest != want.Name || card.Question != want.Objective {
					t.Fatal("wrong chapter reminder", step, card, want)
				}
				if card.Name != d.Opening.Speaker || card.Clue != expectedRecap(d, step) || card.Clue == want.Description {
					t.Fatal("speaker repeated the hero’s journal", step, card.Clue)
				}
				if id == "vara" && step == 4 && (!strings.Contains(card.Clue, "your sister") || !strings.Contains(want.Description, "my sister")) {
					t.Fatal("lost the informant’s perspective", card.Clue, want.Description)
				}
				if f.currentStoryCard().Description != want.Description {
					t.Fatal("speaker changed the hero’s journal", step)
				}
				if reward := card.Errand; reward == nil || reward.Gold != offer.Gold || reward.Item != offer.Item || reward.XP != offer.XP {
					t.Fatal("changed the promised reward", step, reward, offer)
				}
				f.reply("reply:recap:" + id + ":decline")
			}
			f.Chapters[id] = 1
			f.Fellows = map[string]*fellowshipRun{id: {Guide: d.Fellow.home}}
			f.advanceStory(host, false)
			card := f.conversation()
			if card == nil || len(card.Replies) != 0 || card.Question != d.Steps[1][1] || !strings.Contains(card.Errand.Work, d.Fellow.Title) {
				t.Fatal("guide displaced the story recap", card)
			}
			f.reply("reply:recap:" + id)
			if f.Fellows[id].Paused || f.conversation() == nil {
				t.Fatal("stale tracking reply interrupted the guide")
			}
		})
	}
}

func TestOpeningRecapDuringVisit(t *testing.T) {
	for _, id := range []string{"alden", "vara"} {
		t.Run(id, func(t *testing.T) {
			f := contractParty(t, id)
			f.questItem("council:"+id, 1)
			if v := pulse(f, fieldCommand{Action: "story:visit:" + id}); v.Visiting != id {
				t.Fatal("visit did not start")
			}
			host := f.story(id).stepID(0)
			f.warp(f.place(host).point)
			f.advanceStory(host, false)
			if _, ok := f.siteAction(f.place(host)); ok || f.questHosts()[host] != "" || f.conversation() != nil {
				t.Fatal("visit reopened the original story", host)
			}
		})
	}
}

func TestStoryFightPrompts(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			pulse(f, fieldCommand{Action: "story:" + d.ID})
			check := func(step int, interactable bool) {
				t.Helper()
				id := d.stepID(step)
				f.warp(f.place(id).point)
				v := f.frame(false)
				if !slices.Contains(v.Available, id) {
					t.Fatal("lost map marker", id)
				}
				if slices.ContainsFunc(v.Nearby, func(o fieldOption) bool { return o.ID == id }) != interactable {
					t.Fatal("wrong interaction", id, v.Nearby)
				}
			}
			check(0, true)
			for _, step := range []int{1, 3, sentinel} {
				f.Chapters[d.ID] = step
				pulse(f, fieldCommand{})
				check(step, false)
				foe := f.foe(d.stepID(step))
				if foe == nil {
					t.Fatal("missing encounter", step)
				}
				foe.Chasing = true
				check(step, false)
				f.pending = foe.ID
				f.Progress.Message = "Moving"
				f.interact()
				if f.pending != "" || f.Progress.Message != "Moving" {
					t.Fatal("arrival interrupted combat", step, f.Progress.Message)
				}
				foe.Chasing = false
			}
			check(fieldwork, true)
			f.questItem("approach:"+d.ID, standWatch)
			check(sentinel, false)
			f.Marks["approach:"+d.ID] = offerAid
			check(sentinel, true)
		})
	}
}

func TestEarlyStoryPatrol(t *testing.T) {
	for _, story := range fresh(t).storyDefs {
		t.Run(story.ID, func(t *testing.T) {
			f := fresh(t)
			pulse(f, fieldCommand{Action: "story:" + story.ID})
			for _, step := range []int{1, 3} {
				id := story.stepID(step)
				index := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == id })
				if index < 0 || f.foe(id) == nil {
					t.Fatal("missing patrol", id)
				}
				e := &f.Foes[index]
				if f.focusCredit(e) != nil {
					t.Fatal("future patrol marked before its chapter", id)
				}
				guaranteeCoins(f, e.Kind)
				f.hit(e, 0, e.MaxHP*10, "link")
				delay := e.Respawn
				if f.Chapters[story.ID] != step-1 || delay <= f.rules.PatrolRelief || e.LootID == "" {
					t.Fatal("early kill should leave ordinary loot and no story credit", id, e)
				}
				loot, xp := e.LootID, f.Progress.XP
				if step == 1 {
					host := story.stepID(0)
					f.warp(f.place(host).point)
					f.advanceStory(host, false)
					checkOffer := func(wait float64) {
						t.Helper()
						card := f.conversation()
						want := story.Steps[1][1]
						if wait > 0 {
							want += fmt.Sprintf("\nReturns within %ds of accepting", int(math.Ceil(wait)))
						}
						if card == nil || card.Question != want {
							t.Fatal("wrong early patrol offer", want, card)
						}
					}
					checkOffer(f.rules.PatrolRelief)
					f.reply("reply:opening:" + story.ID + ":decline")
					if e.Respawn != delay || f.Chapters[story.ID] != 0 || f.Progress.XP != xp || e.LootID != loot {
						t.Fatal("declining an offer changed the patrol")
					}
					f.advanceStory(host, false)
					e.Respawn = 2.5
					checkOffer(2.5)
					e.HP = e.MaxHP
					checkOffer(0)
					e.HP, e.Respawn = 0, delay
					checkOffer(f.rules.PatrolRelief)
					f.reply("reply:opening:" + story.ID)
				} else {
					e.Respawn = 2.5
					f.finishChapter(story, 2, false)
				}
				wait := min(delay, f.rules.PatrolRelief)
				if step == 3 {
					wait = 2.5
				}
				v := f.frame(false)
				if f.Chapters[story.ID] != step || e.Respawn != wait || e.LootID != loot || f.Progress.XP != xp || v.Story.Action != "use:"+id {
					t.Fatal("wrong pending patrol", id, e.Respawn, v.Story)
				}
				if step == 1 && f.Progress.Message != "Quest accepted • "+v.Story.Objective {
					t.Fatal("missing patrol wait on acceptance", f.Progress.Message)
				}
				if !strings.Contains(v.Story.Objective, e.Name+" returns in ") || !strings.Contains(v.Story.Description, story.Steps[step][1]) {
					t.Fatal("missing patrol countdown", e.Name, v.Story)
				}
				if step == 1 {
					path := filepath.Join(t.TempDir(), "early.json")
					e.Respawn = delay
					if err := f.save(path); err != nil {
						t.Fatal(err)
					}
					back, err := testGame(t).newField(fieldShared, path)
					if err != nil {
						t.Fatal(err)
					}
					f = back
					e = &f.Foes[index]
					if e.Respawn != wait || e.LootID != loot {
						t.Fatal("old save kept long wait or lost loot", e.Respawn, e.LootID)
					}
				}
				f.advanceFoe(index, wait-.4)
				if !strings.HasSuffix(f.frame(false).Story.Objective, "returns in 1s") {
					t.Fatal("countdown not live", f.frame(false).Story)
				}
				f.advanceFoe(index, .5)
				f.advanceFoe(index, .1)
				if f.foe(id) == nil || f.frame(false).Story.Objective != story.Steps[step][1] {
					t.Fatal("patrol did not return", id, f.frame(false).Story)
				}
				other := *e
				other.ID = "elsewhere"
				if got := f.focusCredit(e); got == nil || got.Name != story.Name || got.Goal != 1 || got.Count != 0 || f.focusCredit(&other) != nil {
					t.Fatal("expected only the current origin target", id, got)
				}
				f.HideObjective = step == 3
				if f.HideObjective && f.focusCredit(e) != nil {
					t.Fatal("hidden story credit", id)
				}
				f.hit(e, 0, e.MaxHP*10, "link")
				if !strings.Contains(f.Progress.Message, " XP") || strings.Contains(f.Progress.Message, story.Steps[step+1][1]) == f.HideObjective {
					t.Fatal("lost XP notice or ignored tracking", f.Progress.Message)
				}
				if strings.Contains(f.Progress.Message, story.Steps[step][2]) == f.HideObjective {
					t.Fatal("unexpected patrol story feedback", f.Progress.Message)
				}
				if f.Chapters[story.ID] != step+1 {
					t.Fatal("new kill did not advance story", id)
				}
			}
		})
	}
}

func TestVeteranOriginReceipt(t *testing.T) {
	f := fresh(t)
	f.awardXP(f.rules.Levels[10])
	for _, d := range f.storyDefs {
		if f.unlocked(d.ID) {
			continue
		}
		pulse(f, fieldCommand{Action: "story:" + d.ID})
		for i := range d.Steps {
			playChapter(t, f, d, i)
		}
		if len(f.Recent) == 0 || f.Recent[0].XP != 2 {
			t.Fatal("expected reduced origin XP in journal", f.Recent)
		}
		return
	}
	t.Fatal("missing recruit")
}

func TestOriginsAsFirstUnlock(t *testing.T) {
	for _, story := range fresh(t).storyDefs {
		t.Run(story.ID, func(t *testing.T) {
			f := fresh(t)
			v := pulse(f, fieldCommand{Action: "story:" + story.ID})
			if v.Story.ID != story.ID || v.Party[0].HeroID != story.ID || len(v.Party) != 1 {
				t.Fatal("failed to enter prologue", v.Story, v.Message)
			}
			ending := story.Steps[homecoming][2]
			checkEnding := func(frame fieldFrame, complete bool) {
				t.Helper()
				for _, hero := range frame.Roster {
					if hero.ID == story.ID {
						if strings.Contains(hero.Description, ending) != complete {
							t.Fatal("unexpected story ending in roster", hero.Description)
						}
						return
					}
				}
				t.Fatal("missing hero", story.ID)
			}
			checkEnding(v, false)
			f.advanceStory(story.stepID(4), false)
			if f.Chapters[story.ID] != 0 {
				t.Fatal("out-of-order objective")
			}
			for i := range story.Steps {
				playChapter(t, f, story, i)
				if i == 1 {
					path := filepath.Join(t.TempDir(), "journey.json")
					if err := f.save(path); err != nil {
						t.Fatal(err)
					}
					next, err := testGame(t).newField(fieldShared, path)
					if err != nil {
						t.Fatal(err)
					}
					f = next
					if !f.storyAction("story:leave") || !f.storyAction("story:"+story.ID) || f.Chapters[story.ID] != 2 {
						t.Fatal("lost checkpoint")
					}
				}
			}
			if !f.unlocked(story.ID) || f.soloID() != "" || f.anchor() != f.rules.Spawn {
				t.Fatal("failed to return with recruit")
			}
			if !strings.Contains(f.Progress.Message, ending) {
				t.Error("missing ending at camp", f.Progress.Message)
			}
			checkEnding(f.frame(false), true)
			path := filepath.Join(t.TempDir(), "camp.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			reloaded, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			checkEnding(reloaded.frame(false), true)
			f.swap(story.ID)
			ok := false
			for _, m := range f.frame(false).Party {
				if m.HeroID == story.ID {
					ok = true
				}
			}
			if !ok {
				t.Fatal("new recruit missing")
			}
		})
	}
}

func TestRecruitOpenRole(t *testing.T) {
	for _, leave := range []bool{false, true} {
		f := fresh(t)
		f.unlock("brin")
		f.changeClass("brin:flame")
		d := f.story("kest")
		if f.hero("brin").Role != f.hero(d.ID).Role || f.Progress.Size != 1 {
			t.Fatal("expected a reserve matching the new recruit", f.Lineup)
		}
		pulse(f, fieldCommand{Action: "story:kest"})
		if offer := f.originDetails(d, "offer"); !strings.Contains(offer.Work, "active party") {
			t.Fatal("missing open role in offer", offer)
		}
		if leave {
			pulse(f, fieldCommand{Action: "story:leave"})
			if f.Progress.Size != 1 || f.Lineup[0] != "alden" {
				t.Error("leaving a story changed the original party", f.Lineup)
			}
			continue
		}
		for i := 0; i < homecoming; i++ {
			playChapter(t, f, d, i)
		}
		use(t, f, d.stepID(homecoming))
		if !strings.Contains(f.conversation().Errand.Work, "active party") {
			t.Error("no active party preview", f.conversation().Errand.Work)
		}
		pulse(f, fieldCommand{Action: "reply:homecoming:kest"})
		if f.Progress.Size != 2 || f.Lineup[1] != "kest" || !f.unlocked("brin") || f.Lineup[f.Leader] != "alden" {
			t.Error("recruit lost the open role", f.Lineup)
		}
	}
}

func TestRecruitCompletedSave(t *testing.T) {
	f := fresh(t)
	f.unlock("brin")
	f.changeClass("brin:flame")
	pulse(f, fieldCommand{Action: "story:kest"})
	f.Chapters["kest"] = len(f.story("kest").Steps)
	path := filepath.Join(t.TempDir(), "completed.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	r, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if r.soloID() != "" || r.Lineup != [3]string{"alden", "kest"} || r.Gold != f.Gold || r.Progress.XP != f.Progress.XP {
		t.Fatal("legacy homecoming changed lineup or rewards", r.Lineup, r.Gold, r.Progress.XP)
	}
}

func TestRecoverHomecomingGear(t *testing.T) {
	for _, mode := range []string{"missing", "bag", "vault", "claimed"} {
		t.Run(mode, func(t *testing.T) {
			f := fresh(t)
			id := "kest"
			d := f.story(id)
			f.storyAction("story:" + id)
			f.Chapters[id] = len(d.Steps)
			if mode != "missing" {
				f.chronicleReward(d)
				if mode == "vault" {
					i := len(f.Equipment) - 1
					f.Vault = append(f.Vault, f.Equipment[i])
					f.Equipment = f.Equipment[:i]
				}
				if mode != "claimed" {
					delete(f.Marks, "heirloom:"+id)
				}
			}
			path := filepath.Join(t.TempDir(), "handoff.json")
			for range 2 {
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				g, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				count := 0
				for _, gear := range slices.Concat(g.Equipment, g.Vault) {
					if gear.Heirloom == id {
						count++
					}
				}
				if count != 1 || g.Marks["heirloom:"+id] != 1 || g.Gold != f.Gold || g.Progress.XP != f.Progress.XP {
					t.Fatal("incorrect handoff", count, g.Marks)
				}
				if mode == "missing" && (len(g.Recent) != 1 || g.Recent[0].GearHeroID != id || g.Recent[0].GearID == "") || mode != "missing" && len(g.Recent) != 0 {
					t.Fatal("incorrect receipt", g.Recent)
				}
				f = g
			}
		})
	}
}

func TestReserveHomecomingTraining(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(f.rules.Levels[10])
	home := f.Lineup
	d := f.story("brin")
	if f.Progress.Size != 3 || f.unlocked(d.ID) {
		t.Fatal("expected a full company and an untrained recruit")
	}
	pulse(f, fieldCommand{Action: "story:" + d.ID})
	use(t, f, d.stepID(0))
	offer := f.openingCard(d)
	if offer == nil || !strings.Contains(offer.Errand.Work, "reserve") || !strings.Contains(offer.Errand.Work, f.hero(home[0]).Name) {
		t.Fatal("missing reserve placement in offer", offer)
	}
	pulse(f, fieldCommand{Action: "reply:opening:" + d.ID})
	for i := 1; i < homecoming; i++ {
		playChapter(t, f, d, i)
	}
	use(t, f, d.stepID(homecoming))
	action := "reply:homecoming:" + d.ID
	reload := func() {
		t.Helper()
		path := filepath.Join(t.TempDir(), "home.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		next, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		f = next
		pulse(f, fieldCommand{Init: true})
	}
	reload()
	use(t, f, d.stepID(homecoming))
	before := f.Masteries[d.ID]
	card := f.conversation()
	if card == nil || card.Errand == nil || card.Errand.XP != 2 || card.Errand.Training != f.hero(d.ID).Name+" 12 XP" {
		t.Fatal("missing company and personal homecoming rewards", card)
	}
	if !strings.Contains(card.Errand.Work, "reserve") || !strings.Contains(card.Errand.Work, f.hero(home[0]).Name) {
		t.Error("missing role conflict", card.Errand.Work)
	}
	xp := f.Progress.XP
	var training [3]int
	for i, id := range home {
		training[i] = f.Masteries[id].Training
	}
	if active := f.frame(false); active.CompanyLevel != f.level() || active.Level >= active.CompanyLevel {
		t.Fatal("missing veteran company level during recruitment", active.CompanyLevel, active.Level)
	}
	returned := pulse(f, fieldCommand{Action: action})
	if !strings.Contains(returned.Message, card.Errand.Training) || !strings.Contains(returned.Message, "2 company XP") {
		t.Fatal("homecoming message lost personal or company XP", returned.Message)
	}
	verify := func() {
		t.Helper()
		if !f.unlocked(d.ID) || f.Lineup != home || f.Progress.XP != xp+2 {
			t.Fatal("wrong company after recruitment", f.Lineup, f.Progress.XP-xp)
		}
		if len(f.Recent) == 0 || f.Recent[0].Training != card.Errand.Training || f.Recent[0].XP != card.Errand.XP {
			t.Fatal("homecoming journal differs from offer", f.Recent)
		}
		if got := f.Masteries[d.ID].Training - before.Training; got != originBaseXP {
			t.Fatalf("reserve earned %d training, want %d", got, originBaseXP)
		}
		for i, id := range home {
			if got := f.Masteries[id].Training - training[i]; got != 0 {
				t.Fatalf("%s earned %d training while at home", id, got)
			}
		}
		if paid := f.Recent[0]; paid.GearHeroID != d.ID || paid.GearID == "" || paid.GearID != f.Equipment[len(f.Equipment)-1].ID {
			t.Fatal("heirloom receipt lost the recruit or item", paid)
		}
	}
	verify()
	reload()
	pulse(f, fieldCommand{Action: action})
	verify()
	view := pulse(f, fieldCommand{Fitting: d.ID})
	paid := view.Recent[0]
	if paid.GearHeroID != d.ID || !slices.ContainsFunc(view.Inventory, func(item fieldItem) bool { return item.ID == paid.GearID }) {
		t.Fatal("missing heirloom in the company inventory", paid)
	}
	worn := pulse(f, fieldCommand{Fitting: paid.GearHeroID, Action: "outfit:" + paid.GearHeroID + ":wear:" + paid.GearID})
	locker := lockerFor(worn, d.ID)
	if f.Lineup != home || locker == nil || !slices.ContainsFunc(locker.Items, func(item fieldItem) bool {
		return item.ID == paid.GearID && item.OwnerID == d.ID && item.Equipped
	}) {
		t.Fatal("reserve could not equip their heirloom", worn.Message)
	}
}

func TestReserveBondOffer(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	d := f.story("brin")
	pendingHomecoming(t, f, d)
	use(t, f, d.stepID(homecoming))
	v := pulse(f, fieldCommand{Action: "reply:homecoming:" + d.ID})
	offer := func(v fieldFrame) *bondOffer {
		for _, h := range v.Roster {
			if h.ID == d.ID {
				return h.BondOffer
			}
		}
		return nil
	}
	preview := offer(v)
	if preview == nil || preview.Speaker == "" || preview.Level == 0 || v.Party[0].HeroID != "alden" {
		t.Fatal("missing reserve story", preview)
	}
	v = pulse(f, fieldCommand{Action: "swap:" + d.ID})
	if offer(v) != nil || v.Party[v.Leader].HeroID != d.ID {
		t.Fatal("reserve preview survived replacement")
	}
	for _, q := range v.Quests {
		if q.Companion == d.ID && q.Offer {
			if preview.Name != q.Name || preview.Level != q.Level || q.Objective != "Speak to "+preview.Speaker {
				t.Fatal("reserve story changed on joining", preview, q)
			}
			f.questItem("accepted:"+q.ID, 1)
			if offer(pulse(f, fieldCommand{Action: "swap:alden"})) != nil || f.Lineup[0] != "alden" {
				t.Fatal("paused quest advertised as new")
			}
			return
		}
	}
	t.Fatal("no companion quest after swap")
}

func TestRecruitCampReview(t *testing.T) {
	for _, id := range []string{"rook", "brin"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			d := f.story(id)
			pendingHomecoming(t, f, d)
			if f.NewRecruit != "" {
				t.Fatal("premature recruitment")
			}
			use(t, f, d.stepID(homecoming))
			v := pulse(f, fieldCommand{Action: "reply:homecoming:" + id})
			if v.NewRecruit != id || !v.CanSwap || !f.unlocked(id) {
				t.Fatal("missing camp review", v.Message)
			}
			lineup := f.Lineup
			if (f.Progress.Size == 2) != (id == "rook") {
				t.Fatal("wrong placement", lineup)
			}
			path := filepath.Join(t.TempDir(), "recruit.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			g, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			if pulse(g, fieldCommand{Action: "guide:recruit:alden"}).NewRecruit != id {
				t.Fatal("lost review after reload or stale dismissal")
			}
			if pulse(g, fieldCommand{Action: "guide:recruit:" + id}).NewRecruit != "" || g.Lineup != lineup {
				t.Fatal("review changed party")
			}
			if !g.storyAction("story:" + id) {
				t.Fatal("cannot replay")
			}
			g.Chapters[id] = homecoming
			g.finishChapter(d, homecoming, false)
			if g.NewRecruit != "" {
				t.Fatal("already recruited")
			}
		})
	}
}

func TestOriginHomecomingRequiresLocalConfirmation(t *testing.T) {
	f := fresh(t)
	d := f.story("rook")
	pulse(f, fieldCommand{Action: "story:" + d.ID})
	for i := 0; i < homecoming; i++ {
		playChapter(t, f, d, i)
	}
	site := d.stepID(homecoming)
	action := "reply:homecoming:" + d.ID
	gold, xp, gear, receipts := f.Gold, f.Progress.XP, len(f.Equipment), len(f.Recent)
	checkPending := func() {
		t.Helper()
		if f.soloID() != d.ID || f.Chapters[d.ID] != homecoming || f.unlocked(d.ID) || f.completedOrigin(d.ID) || f.Gold != gold || f.Progress.XP != xp || len(f.Equipment) != gear || len(f.Recent) != receipts {
			t.Fatal("origin closed or paid before confirmation", f.Progress.Message)
		}
	}
	use(t, f, site)
	if c := f.frame(false).Council; chapterReply(d.ID, c) != action {
		t.Fatal("missing local homecoming reply", c)
	} else if c.Errand == nil || !strings.Contains(c.Errand.Work, f.hero(d.ID).Name) || c.Errand.Item == "" {
		t.Fatal("missing recruit or heirloom", c.Errand)
	}
	pulse(f, fieldCommand{Action: "reply:homecoming:alden"})
	checkPending()
	path := filepath.Join(t.TempDir(), "pending.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	next, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	f = next
	if v := pulse(f, fieldCommand{Init: true}); v.Council != nil {
		t.Fatal("resumed a conversation without interaction")
	}
	pulse(f, fieldCommand{Action: action})
	checkPending()
	use(t, f, site)
	if chapterReply(d.ID, f.conversation()) != action {
		t.Fatal("missing pending homecoming after reopening")
	}
	pulse(f, fieldCommand{Action: "reply:homecoming:" + d.ID + ":decline"})
	pulse(f, fieldCommand{Action: action})
	if f.conversation() != nil {
		t.Fatal("closed homecoming still active")
	}
	checkPending()
	pulse(f, fieldCommand{Action: "story:leave"})
	pulse(f, fieldCommand{Action: action})
	if f.unlocked(d.ID) || f.soloID() != "" || f.Chapters[d.ID] != homecoming {
		t.Fatal("stale homecoming reply after leaving")
	}
	pulse(f, fieldCommand{Action: "story:" + d.ID})
	f.warp(f.place(d.stepID(fieldwork)).point)
	if f.near(f.place(site)) {
		t.Fatal("expected fieldwork to be away from the homecoming site")
	}
	pulse(f, fieldCommand{Action: action})
	checkPending()
	use(t, f, site)
	pulse(f, fieldCommand{Action: action})
	if !f.completedOrigin(d.ID) || !f.unlocked(d.ID) || f.soloID() != "" || f.anchor() != f.rules.Spawn || len(f.Recent) != receipts+1 || f.Gold <= gold || f.Marks["heirloom:"+d.ID] != 1 {
		t.Fatal("confirmed homecoming did not recruit and pay", f.Progress.Message)
	}
	gold, xp, gear = f.Gold, f.Progress.XP, len(f.Equipment)
	pulse(f, fieldCommand{Action: action})
	if f.Gold != gold || f.Progress.XP != xp || len(f.Equipment) != gear || len(f.Recent) != receipts+1 {
		t.Fatal("duplicate homecoming payout")
	}
}
