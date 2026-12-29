package main

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGuardianResponse(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		for i, signal := range d.signals {
			t.Run(d.ID+"/"+signal.Counter, func(t *testing.T) {
				f := contractParty(t, d.ID)
				f.questItem("vow:"+d.ID, i+1)
				f.questItem("kept:"+d.ID, i+1)
				f.contractAction(d.ID)
				f.Contract.Index = slices.IndexFunc(d.Stages, func(s contractStage) bool { return s.Elite != "" })
				f.warp(f.contractGoal().point)
				f.spawnWave()
				idx := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == f.Target })
				if idx < 0 {
					t.Fatal("no active guardian")
				}
				e := &f.Foes[idx]
				p := signal.phases[signal.Phase-1]
				e.HP = int(float64(e.MaxHP) * p.Threshold / 100)
				f.Members[tank] = e.point
				f.Mana = [3]float64{25, 99, 0}
				f.Progress.HP = [3]int{15, 15, 0}
				f.markCast(e, p.Name, p.Windup, p.Radius, e.point)
				view := f.frame(false)
				if !strings.Contains(view.AllyCue, signal.instruction()) || view.AllyAnswered {
					t.Fatal("missing cue", view.AllyCue)
				}
				f.answerGuardian(e, "wrong cast", signal.Counter)
				if signal.Counter == "dodge" {
					f.stopCast(e)
				} else {
					f.answerGuardian(e, p.Name, "dodge")
				}
				if f.Contract.AnsweredUntil != 0 {
					t.Fatal("wrong counter paid out")
				}
				f.markCast(e, p.Name, p.Windup, p.Radius, e.point)
				if signal.Counter == "dodge" {
					e.Remaining = .001
					for j := range f.Progress.Size {
						f.Members[j] = e.add(point{p.Radius + 1, 0})
					}
					f.advanceFoe(idx, .01)
				} else {
					f.stopCast(e)
				}
				if v := f.frame(false); !v.AllyAnswered || !strings.Contains(v.AllyCue, signal.Ally) {
					t.Fatal("missing ally", v.AllyCue, e.Status)
				}
				switch signal.Aid {
				case "heal":
					if f.Progress.HP != [3]int{15 + int(signal.Amount), 15 + int(signal.Amount), 0} {
						t.Fatal("healing", f.Progress.HP)
					}
				case "stun":
					if e.Stun != signal.Amount {
						t.Fatal("stun", e.Stun)
					}
				case "mana":
					if f.Mana != [3]float64{25 + signal.Amount, 100, 0} {
						t.Fatal("mana", f.Mana)
					}
				}
				f = reloadOrders(t, f)
				f.Elapsed += 4
				if f.frame(false).AllyCue != "" || f.guardianSignal(f.foe(f.Target), p.Name) != nil || f.Contract.AnsweredUntil == 0 {
					t.Fatal("replayed signal")
				}
				f.nextContractStage()
				reloadOrders(t, f)
			})
		}
	}
}

func TestPledgeAfterFirstContract(t *testing.T) {
	f := fresh(t)
	for _, d := range f.contractBook {
		story := f.story(d.ID)
		before := f.chronicleCard(story)
		f.questItem("contract:"+d.ID, 1)
		after := f.chronicleCard(story)
		for i, signal := range d.signals {
			old, current := before.Replies[i], after.Replies[i]
			if !strings.Contains(old.Preview, signal.instruction()) || !strings.Contains(old.Preview, "First contract") {
				t.Fatalf("%s lost the first contract preview", old.ID)
			}
			if strings.Contains(current.Preview, "First contract") || strings.Contains(current.Preview, signal.instruction()) {
				t.Errorf("%s still offers spent contract help", current.ID)
			}
			if old.ID != current.ID || old.Label != current.Label || !strings.Contains(current.Preview, story.Chronicle.Vows[i].Title) {
				t.Errorf("%s lost the pledge route", old.ID)
			}
		}
	}
}

func TestPledgeContracts(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		for i, signal := range d.signals {
			t.Run(d.ID+"/"+strconv.Itoa(i+1), func(t *testing.T) {
				f := contractParty(t, d.ID)
				card := f.chronicleCard(f.story(d.ID))
				if !strings.Contains(card.Replies[i].Preview, signal.phases[signal.Phase-1].Name) {
					t.Fatal("missing warning preview")
				}
				f.questItem("vow:"+d.ID, i+1)
				if f.contractPledge(d.ID, 1) != 0 {
					t.Fatal("unfulfilled pledge awarded help")
				}
				f.questItem("kept:"+d.ID, 2-i)
				if !strings.Contains(f.guardianWarning(d, 1), signal.Signal) || strings.Contains(f.guardianWarning(d, 2), signal.Signal) {
					t.Fatal("wrong contract preview")
				}
				f.contractAction(d.ID)
				f.Contract.Index = d.work
				if f.frame(false).Story.Objective != signal.Task || f.contractGoal().ID != f.story(d.ID).stepID(signal.Site) {
					t.Fatal("missing return task")
				}
				f.Contract.Pledge = 0
				if f.contractStage() != d.Stages[d.work] || strings.Contains(f.guardianWarning(d, 1), signal.Signal) {
					t.Fatal("changed legacy run")
				}
				f.Contract.Pledge = i + 1
				f.Contract.Index = slices.IndexFunc(d.Stages, func(s contractStage) bool { return s.Elite != "" })
				f.warp(f.contractGoal().point)
				f.spawnWave()
				idx := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == f.Target })
				e := &f.Foes[idx]
				f.Members[0] = e.point
				for j, p := range d.Guardian.Phases {
					e.HP = int(float64(e.MaxHP) * p.Threshold / 100)
					e.endWindup()
					e.Hits, e.Timer = 1, 0
					f.advanceFoe(idx, .01)
					want := p.Windup
					if j+1 == signal.Phase {
						want += signal.Seconds
					}
					if e.Cast != p.Name || e.Duration != want {
						t.Fatalf("cast %s got %v, want %v", e.Cast, e.Duration, want)
					}
				}
				f = contractParty(t, d.ID)
				f.questItem("vow:"+d.ID, i+1)
				f.questItem("kept:"+d.ID, 2-i)
				playContract(t, f, d, 1)
			})
		}
	}
}

func playVow(t *testing.T, f *fieldSession, d storyDef, branch int, recovering bool) {
	t.Helper()
	route := d.Chronicle.Vows[branch]
	before := f.count(route.Gift)
	xp := f.Trades[route.Trade]
	f.advanceStory(d.stepID(restoration), false)
	if f.Chapters[d.ID] != restoration {
		t.Fatal("skipped evidence")
	}
	for i, s := range route.Stops {
		frame := f.frame(false)
		if frame.Story.Promise != route.Title || !strings.Contains(frame.Story.PathReward, f.material(route.Gift).Name+" ×2") || !strings.Contains(frame.Story.PathReward, route.Trade) {
			t.Fatal("missing path or reward", frame.Story)
		}
		if frame.Story.Objective != s.Action || frame.Story.Action != "use:"+d.stepID(s.Site) {
			t.Fatalf("wrong evidence marker %s at %d", frame.Story.Action, i)
		}
		use(t, f, d.stepID(s.Site))
		if f.Marks["evidence:"+d.ID] != i+1 {
			t.Fatal("lost evidence", f.Progress.Message)
		}
	}
	use(t, f, d.stepID(councilVisit))
	c := f.conversation()
	if c == nil || len(c.Replies) != 3 || c.Question != route.Question || !strings.Contains(c.Clue, route.Stops[0].Note) {
		t.Fatal("no hearing", c)
	}
	pulse(f, fieldCommand{Action: "reply:vow:" + d.ID + ":decline"})
	pulse(f, fieldCommand{Action: "reply:" + c.Replies[route.Correct].ID})
	if f.conversation() != nil || f.Marks["kept:"+d.ID] != 0 {
		t.Fatal("closed hearing still active")
	}
	use(t, f, d.stepID(councilVisit))
	pulse(f, fieldCommand{Action: "reply:vow:" + d.ID + ":42"})
	if f.Marks["repair:"+d.ID] != 0 || f.Marks["kept:"+d.ID] != 0 {
		t.Fatal("unknown answer accepted")
	}
	answer := route.Correct
	want := 2
	if recovering {
		answer = (answer + 1) % 3
		want = 1
	}
	pulse(f, fieldCommand{Action: "reply:" + c.Replies[answer].ID})
	pulse(f, fieldCommand{Action: "reply:" + c.Replies[route.Correct].ID})
	if recovering {
		if f.Marks["kept:"+d.ID] != 0 || f.frame(false).Story.Objective != route.Repair.Action {
			t.Fatal("no second chance")
		}
		if !strings.Contains(f.frame(false).Story.PathReward, f.material(route.Gift).Name+" ×1") {
			t.Fatal("recovery still shows full reward")
		}
		use(t, f, d.stepID(route.Repair.Site))
	}
	frame := f.frame(false)
	paid := f.Recent[0]
	if paid.Student != d.ID || paid.PracticeTrade != route.Trade || paid.Name != route.Title || frame.Story.PracticeTrade != route.Trade || !strings.Contains(paid.Loot, route.Trade+" practice +"+strconv.Itoa(f.Trades[route.Trade]-xp)) {
		t.Fatal("incorrect practice receipt", paid)
	}
	if frame.Story.Promise != "" || frame.Story.PathReward != "" {
		t.Fatal("completed promise still advertised")
	}
	if f.count(route.Gift) != before+want || f.Trades[route.Trade] < xp+want*2 || !strings.Contains(frame.Story.Description, route.Outcome) || frame.Story.Action != "use:"+d.stepID(restoration) {
		t.Fatal("missing reward or story continuation", f.Progress.Message, frame.Story)
	}
}

func TestPledgeBankedPractice(t *testing.T) {
	f := fresh(t)
	f.storyAction("story:alden")
	f.openSchool()
	d := f.story("alden")
	v := d.Chronicle.Vows[0]
	f.Chapters[d.ID] = restoration
	f.questItem("vow:"+d.ID, 1)
	if f.hasProfession(v.Trade) || !strings.Contains(f.frame(false).Story.PathReward, "saved until learned") {
		t.Fatal("expected saved practice for an unlearned primary")
	}
	before := f.tradeXP(v.Trade)
	preview := f.practiceXP(v.Trade, 4)
	playVow(t, f, d, 0, false)
	if got := f.vowCard(d).Reward; got != f.Recent[0].Loot+" (saved until learned)" {
		t.Fatal("missing banked practice on receipt", got)
	}
	f = reloadOrders(t, f)
	if got := f.vowCard(d).Reward; got != f.Recent[0].Loot+" (saved until learned)" {
		t.Fatal("lost banked practice on reload", got)
	}
	if f.tradeXP(v.Trade) != before+preview || len(f.primaries(d.ID)) != 0 {
		t.Fatal("practice did not match preview or enrolled automatically")
	}
	pulse(f, fieldCommand{Action: "trade:learn:" + v.Trade})
	if got := f.vowCard(d).Reward; got != f.Recent[0].Loot {
		t.Fatal("still showing saved practice after learning", got)
	}
	if !f.hasProfession(v.Trade) || f.tradeXP(v.Trade) != before+preview || len(f.primaries(d.ID)) != 1 {
		t.Fatal("learning did not preserve practice")
	}
}

func TestPledgeRecovery(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			if !f.storyAction("story:" + d.ID) {
				t.Fatal("cannot start")
			}
			f.Chapters[d.ID] = councilVisit
			f.warp(f.place(d.stepID(councilVisit)).point)
			use(t, f, d.stepID(councilVisit))
			pulse(f, fieldCommand{Action: "reply:pledge:" + d.ID + ":0"})
			f.Chapters[d.ID] = restoration
			playVow(t, f, d, 0, true)
		})
	}
}

func TestPledgeReportMarker(t *testing.T) {
	answers := map[string][2]string{
		"alden": {"Blue key, half a turn", "Over the gravel shelf"},
		"rook":  {"Two", "The amber ring"},
		"mira":  {"White, green, blue", "Long, short, short"},
		"brin":  {"The chipped wheel", "East gallery"},
		"kest":  {"East to the eyrie", "Bitter fern"},
		"fenn":  {"Two", "Reef mint"},
		"vara":  {"Siv", "A bird facing left"},
		"oren":  {"The green channel", "Along the outer ring"},
		"sol":   {"Two flames", "One flash"},
	}
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			f.Chapters[d.ID] = restoration
			site := d.stepID(councilVisit)
			for branch, route := range d.Chronicle.Vows {
				f.Marks = map[string]int{"vow:" + d.ID: branch + 1}
				for _, stop := range route.Stops {
					if f.questHosts()[site] != "" {
						t.Fatal("early report marker", branch)
					}
					f.vowVisit(d, d.stepID(stop.Site))
				}
				v := f.frame(false)
				if v.QuestHosts[site] != "ready" || v.Story.Action != "use:"+site {
					t.Fatal("report missing from map", branch, v.QuestHosts[site], v.Story.Action)
				}
				f.warp(f.place(site).point)
				c := f.vowCard(d)
				if c == nil {
					t.Fatal("missing report", branch)
				}
				if d.ID == "rook" && branch == 0 && !strings.Contains(c.Clue, "two pairs") {
					t.Fatal("unclear number of children per jar", c.Clue)
				}
				for _, stop := range route.Stops {
					if !strings.Contains(c.Clue, stop.Note) {
						t.Fatal("missing evidence", stop.Note)
					}
				}
				label := answers[d.ID][branch]
				i := slices.IndexFunc(c.Replies, func(a answer) bool { return a.Label == label })
				if i < 0 {
					t.Fatal("missing answer", label)
				}
				before := f.count(route.Gift)
				f.vowReply(c, "reply:"+c.Replies[i].ID)
				if f.count(route.Gift) != before+2 {
					t.Fatal("expected two gifts for", label)
				}
				if f.questHosts()[site] != "" || f.Marks["kept:"+d.ID] != 2 {
					t.Fatal("report still active", branch)
				}
			}
		})
	}
}

func TestPledgeConsequences(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			f.Chapters[d.ID] = restoration
			f.warp(f.place(d.stepID(councilVisit)).point)
			for branch, v := range d.Chronicle.Vows {
				for i, answer := range v.Options {
					if i == v.Correct {
						continue
					}
					f.Marks = map[string]int{"vow:" + d.ID: branch + 1, "evidence:" + d.ID: len(v.Stops)}
					card := f.vowCard(d)
					f.vowReply(card, "reply:"+card.Replies[i].ID)
					story := f.frame(false).Story
					last := story.Notes[len(story.Notes)-1]
					reply := f.vowCard(d)
					if f.questHosts()[d.stepID(councilVisit)] != "" || reply.Reward != "" || !strings.Contains(reply.Response, f.material(v.Gift).Name+" ×1") {
						t.Fatal("repair reward must be pending", reply)
					}
					if !strings.Contains(reply.Response, f.vowPractice(v.Trade, f.practiceXP(v.Trade, 2))) {
						t.Fatal("missing practice for repair", reply.Response)
					}
					if last.Title != answer || last.Text != v.Setbacks[i] || story.Description != last.Text || !strings.Contains(reply.Response, last.Text) {
						t.Fatal("lost answer consequence", branch, answer, last)
					}
					f.vowVisit(d, d.stepID(v.Repair.Site))
					notes := f.storyNotes(d, homecoming)
					end := notes[len(notes)-4:]
					if end[0] != last || end[1].Text != v.Repair.Note || end[2].Text != v.Outcome || end[3].Text != d.Steps[restoration][2] {
						t.Fatal("out of order pledge history", end)
					}
				}
				if v.setback(1).Title != "Second chance" {
					t.Fatal("inferred an answer from an older save")
				}
			}
		})
	}
}

func TestPledgeCampCheckpoint(t *testing.T) {
	f := fresh(t)
	d := f.story("alden")
	if !f.storyAction("story:" + d.ID) {
		t.Fatal(f.Progress.Message)
	}
	f.Chapters[d.ID] = restoration
	f.questItem("vow:"+d.ID, 1)
	v := f.vow(d)
	path := filepath.Join(t.TempDir(), "camp.json")
	check := func(want string) {
		t.Helper()
		before := f.currentStoryCard()
		if before.Objective != want || !f.storyAction("story:leave") {
			t.Fatal(before, f.Progress.Message)
		}
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		f = g
		c := f.storyCheckpoint(d.ID)
		if c == nil || c.Story != before.Name || c.Progress != before.Progress || c.Objective != want || c.Recap != before.Description {
			t.Fatal("wrong checkpoint", c, before)
		}
		if !f.storyAction("story:"+d.ID) || f.currentStoryCard().Objective != want {
			t.Fatal("wrong resumed objective", f.Progress.Message)
		}
	}
	for i, stop := range v.Stops {
		f.warp(f.place(d.stepID(stop.Site)).point)
		use(t, f, d.stepID(stop.Site))
		if i+1 < len(v.Stops) {
			check(v.Stops[i+1].Action)
		}
	}
	check("Report to " + d.Chronicle.Speaker)
	f.warp(f.place(d.stepID(councilVisit)).point)
	use(t, f, d.stepID(councilVisit))
	pulse(f, fieldCommand{Action: "reply:vow:alden:0"})
	check(v.Repair.Action)
}

func TestPledgeReload(t *testing.T) {
	f := fresh(t)
	d := f.story("alden")
	f.storyAction("story:" + d.ID)
	f.Chapters[d.ID] = restoration
	f.questItem("pledge:alden:0", 1)
	if f.frame(false).Story.Promise != "" || f.frame(false).Story.Action != "use:"+d.stepID(restoration) {
		t.Fatal("retroactive pledge on a legacy save")
	}
	f.questItem("vow:alden", 1)
	v := f.vow(d)
	f.warp(f.place(d.stepID(v.Stops[0].Site)).point)
	use(t, f, d.stepID(v.Stops[0].Site))
	path := filepath.Join(t.TempDir(), "promise.json")
	reload := func() {
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		f = g
		pulse(f, fieldCommand{Init: true})
	}
	reload()
	if f.frame(false).Story.Objective != v.Stops[1].Action {
		t.Fatal("lost evidence")
	}
	use(t, f, d.stepID(v.Stops[1].Site))
	use(t, f, d.stepID(councilVisit))
	pulse(f, fieldCommand{Action: "reply:vow:alden:0"})
	reload()
	if story := f.frame(false).Story; story.Objective != v.Repair.Action || story.Description != v.Setbacks[0] {
		t.Fatal("lost repair")
	}
	use(t, f, d.stepID(v.Repair.Site))
	reload()
	if !strings.Contains(f.frame(false).Roster[0].Description, v.Outcome) || strings.Contains(f.hero(d.ID).Description, v.Outcome) {
		t.Fatal("promise history missing or changed template")
	}
	if f.count(v.Gift) != 1 || f.Marks["kept:alden"] != 1 || f.frame(false).Story.Action != "use:"+d.stepID(restoration) {
		t.Fatal("lost resolution")
	}
	f.Chapters[d.ID] = homecoming
	f.warp(f.place(d.stepID(homecoming)).point)
	reload()
	use(t, f, d.stepID(homecoming))
	if card := f.conversation(); card == nil || !strings.Contains(card.Clue, v.Outcome) {
		t.Fatal("missing repaired pledge after reload", card)
	}
}

func TestPledgeHomecoming(t *testing.T) {
	f := fresh(t)
	f.Marks = map[string]int{}
	for _, q := range f.memories {
		f.Marks["done:"+q.ID] = 1
	}
	for _, d := range f.storyDefs {
		restored := d.Steps[restoration][2]
		unpledged := f.homecomingCard(d).Clue
		intro, ok := strings.CutSuffix(unpledged, restored)
		if !ok || restored == "" {
			t.Fatal("unpledged homecoming", d.ID, unpledged)
		}
		for _, route := range d.Chronicle.Vows {
			if strings.Contains(unpledged, route.Outcome) {
				t.Fatal("unearned pledge outcome", d.ID, unpledged)
			}
		}
		for branch, route := range d.Chronicle.Vows {
			f.Marks["vow:"+d.ID] = branch + 1
			f.Marks["kept:"+d.ID] = 0
			if got := f.homecomingCard(d).Clue; got != unpledged {
				t.Fatal("unfulfilled pledge", d.ID, got)
			}
			for _, kept := range []int{1, 2} {
				f.Marks["kept:"+d.ID] = kept
				if got := f.homecomingCard(d).Clue; got != intro+route.Outcome+"\n\n"+restored {
					t.Fatal("missing pledge outcome", d.ID, branch, kept, got)
				}
			}
		}
	}
}
