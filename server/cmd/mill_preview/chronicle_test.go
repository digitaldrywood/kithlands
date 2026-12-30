package main

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestChroniclePracticeReceipts(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			for _, step := range []int{fieldwork, restoration} {
				trade := d.Chronicle.Trade
				if step == fieldwork {
					trade = d.Chronicle.Profession
				}
				before := f.Trades[trade]
				f.finishChapter(d, step, false)
				gained := f.Trades[trade] - before
				if gained <= 0 || len(f.Recent) == 0 || !strings.Contains(f.Progress.Message, f.vowPractice(trade, gained)) {
					t.Fatal("missing practice", trade, gained, f.Progress.Message)
				}
				paid := f.Recent[0]
				if paid.Name != d.Steps[step][1] || paid.Student != d.ID || paid.PracticeTrade != trade || !strings.Contains(paid.Loot, trade+" practice +"+strconv.Itoa(gained)) {
					t.Fatal("incorrect practice receipt", paid)
				}
				if step == fieldwork && !strings.Contains(paid.Loot, f.material(d.Chronicle.Resource).Name+" ×1") {
					t.Fatal("missing gathered resource", paid)
				}
				count := len(f.Recent)
				f.chronicleStep(d, step)
				if len(f.Recent) != count || f.Trades[trade] != before+gained {
					t.Fatal("repeat visit awarded practice twice")
				}
			}
		})
	}
}

func TestReplayJournal(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.unlock(d.ID)
			f.Chapters = map[string]int{d.ID: len(d.Steps)}
			f.Marks = map[string]int{"opening:" + d.ID: directOpening, "done:" + detourID(d.ID): 1, "settled:" + d.ID: standWatch, "pledge:" + d.ID + ":0": 1, "vow:" + d.ID: 1, "evidence:" + d.ID: 1}
			if d.Chronicle.Manifest != nil {
				f.Marks[ferryService] = 1
			}
			if d.Opening.Kit != nil {
				f.Marks[pupilKey(d.ID)] = pupilRescued
			}
			read := func() []storyNote {
				t.Helper()
				for _, hero := range pulse(f, fieldCommand{ReadStory: d.ID}).Roster {
					if hero.ID == d.ID {
						return hero.History
					}
				}
				t.Fatal("missing hero")
				return nil
			}
			original := read()
			gift := f.material(d.Chronicle.Choices[0][2]).Name + " ×1"
			if !strings.Contains(original[councilVisit+1].Text, gift) {
				t.Fatal("missing original pledge gift", gift)
			}
			if len(original) < len(d.Steps) || !f.storyAction("story:"+d.ID) {
				t.Fatal("cannot replay")
			}
			f.warp(f.place(d.stepID(0)).point)
			f.advanceStory(d.stepID(0), false)
			f.reply("reply:opening:" + d.ID)
			if f.Marks["opening:"+d.ID] != detourOpening {
				t.Fatal("missed new opening")
			}
			f.Chapters[d.ID] = restoration
			f.Marks["settled:"+d.ID] = offerAid
			f.Marks["evidence:"+d.ID] = len(d.Chronicle.Vows[0].Stops)
			f.Marks["kept:"+d.ID] = 1
			if !slices.Equal(original, read()) {
				t.Fatal("replay rewrote a completed story")
			}
			f = reloadOrders(t, f)
			if !slices.Equal(original, read()) {
				t.Fatal("reload rewrote a completed story")
			}
			f.Chapters[d.ID] = homecoming
			current := f.journalNotes(d, len(d.Steps))
			f.finishChapter(d, homecoming, false)
			if slices.Equal(original, current) || !slices.Equal(current, read()) {
				t.Fatal("new ending missing after homecoming")
			}
		})
	}
}

func TestFinishedStories(t *testing.T) {
	f := fresh(t)
	f.Marks = map[string]int{}
	f.Chapters = map[string]int{}
	for _, d := range f.storyDefs {
		f.unlock(d.ID)
		request := fieldCommand{ReadStory: d.ID}
		check := func(c fieldCommand, allowed bool) {
			t.Helper()
			v := pulse(f, c)
			found := false
			for _, hero := range v.Roster {
				if len(hero.History) == 0 {
					continue
				}
				if hero.ID != d.ID || hero.StoryTitle != d.Chronicle.Title || hero.History[len(hero.History)-1].Text != d.Steps[homecoming][2] {
					t.Fatal("unexpected story", hero.ID)
				}
				found = true
			}
			if found != allowed {
				t.Fatal("history visibility", d.ID, found)
			}
		}
		f.Chapters[d.ID] = homecoming
		check(request, false)
		f.Chapters[d.ID] = len(d.Steps)
		check(fieldCommand{}, false)
		check(request, true)
		check(fieldCommand{}, false)
		f.Marks["completed_origin:"+d.ID] = 1
		f.Chapters[d.ID] = 1
		check(request, true)
	}
}

func TestJournalOpening(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			first := d.stepID(0)
			f.warp(f.place(first).point)
			f.advanceStory(first, false)
			f.reply("reply:opening:" + d.ID + ":decline")
			if f.Marks["opening:"+d.ID] != 0 || len(f.frame(false).Story.Notes) != 0 {
				t.Fatal("declined quest appeared in history")
			}
			f.advanceStory(first, false)
			f.reply("reply:opening:" + d.ID)
			f.Marks["done:"+detourID(d.ID)] = 1
			f = reloadOrders(t, f)
			notes := f.frame(false).Story.Notes
			if len(notes) != 1 || !strings.Contains(notes[0].Text, d.Intro) || !strings.Contains(notes[0].Text, d.Opening.Request) || !strings.HasSuffix(notes[0].Text, d.Steps[0][2]) {
				t.Fatal("lost original offer after later errand", notes)
			}
			if f.storyNotes(d, 1)[0].Text != d.Steps[0][2] {
				t.Fatal("expanded the roster recap")
			}
			delete(f.Marks, "opening:"+d.ID)
			if f.frame(false).Story.Notes[0].Text != d.Steps[0][2] {
				t.Fatal("assumed an opening for a legacy save")
			}
		})
	}
}

func TestStoryNotes(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			for i := range d.Steps {
				f.Chapters[d.ID] = i
				notes := f.frame(false).Story.Notes
				if len(notes) != i {
					t.Fatal("wrong chapter history", i, notes)
				}
				for step, note := range notes {
					want := d.Steps[step][2]
					if step == councilVisit {
						want = d.Chronicle.Speaker + " · " + d.Chronicle.Clue + "\n" + d.Chronicle.Question + "\n\n" + want
					}
					if note.Text != want {
						t.Fatal("wrong chapter note", i, step, note)
					}
				}
			}
			f.Chapters[d.ID] = restoration
			f.questItem("settled:"+d.ID, offerAid)
			for branch, route := range d.Chronicle.Vows {
				key := "pledge:" + d.ID + ":" + strconv.Itoa(branch)
				f.Marks[key] = 1
				f.Marks["vow:"+d.ID] = branch + 1
				for n := 0; n <= len(route.Stops); n++ {
					f.Marks["evidence:"+d.ID] = n
					notes := f.frame(false).Story.Notes
					if !strings.Contains(notes[councilVisit].Text, d.Chronicle.Question) || !strings.Contains(notes[councilVisit].Text, d.Chronicle.Clue) {
						t.Fatal("missing council context", notes[councilVisit])
					}
					if len(notes) != restoration+1+n || notes[councilVisit+1].Title != d.Chronicle.Choices[branch][0] || notes[sentinel+1].Text != d.Chronicle.Accord.Result {
						t.Fatal("wrong path or guardian", notes)
					}
					if n > 0 && notes[len(notes)-1].Text != route.Stops[n-1].Note {
						t.Fatal("wrong evidence", notes)
					}
				}
				f.Marks["kept:"+d.ID] = 1
				notes := f.frame(false).Story.Notes
				if notes[len(notes)-1].Text != route.Outcome {
					t.Fatal("missing outcome", notes)
				}
				delete(f.Marks, "kept:"+d.ID)
				delete(f.Marks, key)
			}
		})
	}
}

func TestPledgeBondPreview(t *testing.T) {
	f := fresh(t)
	for _, d := range f.storyDefs {
		for i := range 2 {
			id := memoryID(d.ID, i)
			var want string
			for _, q := range f.memories {
				if q.ID == id {
					want = "Lv " + strconv.Itoa(q.Level) + " · " + q.Name
				}
			}
			card := f.chronicleCard(d)
			if want == "" || !strings.Contains(card.Replies[i].Preview, "Bond · "+want) || i == 0 && !strings.Contains(card.Response, want) {
				t.Fatal("missing bond consequence", id, want, card)
			}
			for _, prefix := range []string{"accepted:", "memory:", "done:"} {
				f.questItem(prefix+id, 1)
				card = f.chronicleCard(d)
				for _, reply := range card.Replies {
					if !strings.Contains(reply.Preview, "Bond locked · "+want) {
						t.Fatal("replay offered a different bond", id, prefix, reply)
					}
				}
				delete(f.Marks, prefix+id)
			}
		}
	}
}

func TestPledgeHandoff(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		for i, route := range d.Chronicle.Vows {
			t.Run(d.ID+"/"+route.Title, func(t *testing.T) {
				f := fresh(t)
				f.storyAction("story:" + d.ID)
				f.Chapters[d.ID] = councilVisit
				f.warp(f.place(d.stepID(councilVisit)).point)
				v := pulse(f, fieldCommand{Action: "use:" + d.stepID(councilVisit)})
				if v.Council == nil || v.Council.FollowUp != "" {
					t.Fatal("premature promise")
				}
				v = pulse(f, fieldCommand{Action: "reply:" + v.Council.Replies[i].ID})
				c := v.Council
				if c == nil || !c.Solved || c.Question != d.Chronicle.Choices[i][0] || c.Response != d.Chronicle.Choices[i][1] || c.Reward != f.material(d.Chronicle.Choices[i][2]).Name {
					t.Fatal("missing decision receipt", c)
				}
				gift := f.material(d.Chronicle.Choices[i][2]).Name + " ×1"
				if len(f.Recent) == 0 || f.Recent[0].Name != c.Question || f.Recent[0].Loot != gift || !strings.Contains(v.Story.Notes[councilVisit+1].Text, gift) {
					t.Fatal("missing council gift", gift, f.Recent)
				}
				if c.FollowUp != "Next  ·  "+v.Story.Objective+"\nAfter the guardian  ·  "+route.Title+"\n"+route.Stops[0].Action || v.Story.Action != "use:"+d.stepID(fieldwork) {
					t.Fatal("pledge misdirected fieldwork", c.FollowUp, v.Story)
				}
				f.Chapters[d.ID] = restoration
				if target, ok := f.vowTarget(d); !ok || target.Action != route.Stops[0].Action {
					t.Fatal("wrong promised objective", target)
				}
				delete(f.Marks, "vow:"+d.ID)
				if strings.Contains(f.chronicleCard(d).FollowUp, route.Title) {
					t.Fatal("legacy choice advertised unavailable work")
				}
				f.Chapters[d.ID] = fieldwork
				if site, _, _ := f.openDecision(d); site != "" || f.pendingPledge(d) {
					t.Fatal("legacy pledge offered again")
				}
			})
		}
	}
}

func replayKeptPledge(f *fieldSession, d storyDef, i int) {
	f.storyAction("story:" + d.ID)
	f.questItem("pledge:"+d.ID+":"+strconv.Itoa(i), 1)
	f.questItem("vow:"+d.ID, i+1)
	f.questItem("evidence:"+d.ID, len(d.Chronicle.Vows[i].Stops))
	f.questItem("kept:"+d.ID, 1)
	f.Chapters[d.ID] = len(d.Steps)
	f.storyAction("story:" + d.ID)
	f.Chapters[d.ID] = fieldwork
	f.warp(f.place(d.stepID(councilVisit)).point)
}

func TestKeptPledgeHandoff(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		for i, route := range d.Chronicle.Vows {
			t.Run(d.ID+"/"+route.Title, func(t *testing.T) {
				f := fresh(t)
				replayKeptPledge(f, d, i)
				f = reloadOrders(t, f)
				v := pulse(f, fieldCommand{Init: true})
				c := v.Council
				if c == nil || !c.Solved || c.Response != route.Outcome || c.Reward != "" || c.FollowUp != "Next  ·  "+v.Story.Objective+"\nPledge kept  ·  "+route.Title+"\nAfter the guardian  ·  "+d.Steps[restoration][1] {
					t.Fatal("wrong replay objective", c)
				}
				f.Chapters[d.ID] = restoration
				if _, ok := f.vowTarget(d); ok || f.frame(false).Story.Action != "use:"+d.stepID(restoration) {
					t.Fatal("kept pledge blocked restoration")
				}
			})
		}
	}
}

func TestCampDecisionReminder(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			for _, step := range []int{fieldwork, sentinel} {
				f.Chapters[d.ID] = step
				site, name, _ := f.openDecision(d)
				if !f.storyAction("story:leave") {
					t.Fatal("leave")
				}
				f = reloadOrders(t, f)
				c := f.storyCheckpoint(d.ID)
				if name == "" || c == nil || !strings.Contains(c.Recap, name) || c.Objective != d.Steps[step][1] {
					t.Fatal("missing decision at camp", c)
				}
				if !f.storyAction("story:"+d.ID) || f.currentStoryCard().ChoiceSite != site {
					t.Fatal("lost decision on resume", site)
				}
			}
		})
	}
}

func TestAldenFieldworkAtNorthWaterline(t *testing.T) {
	f := fresh(t)
	f.storyAction("story:alden")
	d := f.story("alden")
	site := f.place(d.stepID(fieldwork))
	want := point{-278, -31.5}
	if site.point != want {
		t.Fatalf("%s at %v, want north waterline at %v", site.ID, site.point, want)
	}
	if projected, cell := f.mesh.project(site.point); cell < 0 || projected != site.point {
		t.Fatalf("%s is off the walkable surface at %v, projected to %v", site.ID, site.point, projected)
	}
	council := f.place(d.stepID(councilVisit))
	path := f.mesh.route(council.point, site.point)
	if len(path) == 0 || path[len(path)-1] != site.point {
		t.Fatalf("no route from %s to %s at %v, got %v", council.ID, site.ID, site.point, path)
	}
}

func TestChapterWorkPrompts(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			check := func(step int, seconds float64) {
				t.Helper()
				f.Chapters[d.ID] = step
				site := f.place(d.stepID(step))
				f.warp(site.point)
				frame := f.frame(false)
				for _, prompt := range frame.Nearby {
					if prompt.ID == site.ID {
						if prompt.WorkSeconds != seconds || step == fieldwork && prompt.Preview == "" {
							t.Fatal("wrong work prompt", step, prompt)
						}
						return
					}
				}
				t.Fatal("missing work prompt", step, frame.Nearby)
			}
			check(councilVisit, 0)
			check(fieldwork, 1.5)
			check(restoration, 2.2)
		})
	}
}

func TestFieldworkApproach(t *testing.T) {
	offsets := map[string]float64{"ore": .75, "flower": .34}
	for _, d := range fresh(t).storyDefs {
		offset, ok := offsets[d.Chronicle.Prop]
		if !ok {
			continue
		}
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			f.Chapters[d.ID] = fieldwork
			f.questItem("vow:"+d.ID, 1)
			site := f.place(d.stepID(fieldwork))
			stand := site.add(point{0, offset})
			cmd := fieldCommand{Action: "use:" + site.ID}
			if !f.remoteQuestAction(cmd.Action) {
				t.Fatal("fieldwork allowed remote travel")
			}
			start := site.add(point{1.45, 0})
			f.warp(start)
			pulse(f, fieldCommand{})
			if f.anchor() != start || f.pending != "" || f.remoteQuestAction(cmd.Action) {
				t.Fatal("expected nearby site to wait for explicit use")
			}
			mesh := f.mesh
			f.mesh = makeMesh([]fieldRect{{site.point, 5, 5}}, []fieldRect{{stand, .25, .25}})
			f.useSite(site.ID)
			f.interact()
			if f.pending != "" || len(f.path) > 0 || f.gathering != "" {
				t.Fatal("gathering through a blocked stance")
			}
			f.mesh = mesh
			pulse(f, cmd)
			if f.pending != site.ID || !slices.Equal(f.path, []point{stand}) || f.gathering != "" {
				t.Fatal("must approach before gathering", f.pending, f.path, f.gathering)
			}
			pulse(f, fieldCommand{DX: -1})
			if f.pending != "" || len(f.path) > 0 {
				t.Fatal("movement failed to cancel approach")
			}
			before := f.count(d.Chronicle.Resource)
			pulse(f, cmd)
			waitFor(t, f, func() bool { return f.gathering == site.ID })
			if f.anchor() != stand || f.Facing != (point{0, -1}) || f.gatherCast.Remaining != 1.5 {
				t.Fatal("incorrect gathering stance", f.anchor(), f.Facing, f.gatherCast)
			}
			pulse(f, fieldCommand{DX: 1})
			if f.gathering != "" || f.pending != "" || f.count(d.Chronicle.Resource) != before || f.Chapters[d.ID] != fieldwork {
				t.Fatal("interrupted gathering progressed")
			}
			use(t, f, site.ID)
			if f.anchor() != stand || f.count(d.Chronicle.Resource) != before+1 || f.Chapters[d.ID] != sentinel {
				t.Fatal("gathering channel did not complete", f.anchor(), f.Progress.Message)
			}
		})
	}
}

func TestUnpledgedFieldwork(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			f.Chapters[d.ID] = fieldwork
			site := d.stepID(fieldwork)
			f.warp(f.place(site).point)
			before := f.count(d.Chronicle.Resource)
			skip := "reply:unpledged:" + d.ID
			f.reply(skip)
			use(t, f, site)
			card := f.conversation()
			if card == nil || chapterReply(d.ID, card) != skip || !strings.Contains(card.Clue, d.Chronicle.Speaker) || len(card.Replies) != 2 || card.Replies[0].ID != card.Dismiss {
				t.Fatal("missing pledge warning", card)
			}
			for i, choice := range d.Chronicle.Choices {
				if !strings.Contains(card.Response, choice[0]) || !strings.Contains(card.Response, f.bondPreview(d.ID, i)) {
					t.Fatal("missing pledge alternative", choice[0], card.Response)
				}
			}
			if !strings.Contains(card.Question, f.bondPreview(d.ID, -1)) {
				t.Fatal("missing default bond", card.Question)
			}
			key := "accepted:" + memoryID(d.ID, 1)
			f.questItem(key, 1)
			locked := f.conversation()
			if !strings.Contains(locked.Question, f.bondPreview(d.ID, 1)) || strings.Contains(locked.Response, "Lv ") {
				t.Fatal("locked bond shown as a choice", locked)
			}
			delete(f.Marks, key)
			f.reply("reply:" + card.Dismiss)
			f.reply(skip)
			if f.conversation() != nil || f.Chapters[d.ID] != fieldwork || f.count(d.Chronicle.Resource) != before || f.Marks["chronicle:"+site] != 0 {
				t.Fatal("dismissal spent the pledge or paid early")
			}
			use(t, f, site)
			f.reply(skip)
			f.reply(skip)
			if next := f.conversation(); next == nil || !next.Approach || f.Chapters[d.ID] != sentinel || f.count(d.Chronicle.Resource) != before+1 || f.vow(d) != nil {
				t.Fatal("expected one harvest and the guardian choice", next)
			}
			notes := f.frame(false).Story.Notes
			if len(notes) != sentinel || !strings.Contains(notes[councilVisit].Text, d.Chronicle.Question) {
				t.Fatal("unpledged harvest lost the council question", notes)
			}
		})
	}
}

func TestChronicleChoices(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			if len(d.Steps) != 10 || !f.storyAction("story:"+d.ID) {
				t.Fatal("incomplete origin", d.ID)
			}
			f.Chapters[d.ID] = councilVisit
			f.warp(f.place(d.stepID(councilVisit)).point)
			frame := pulse(f, fieldCommand{Action: "use:" + d.stepID(councilVisit)})
			c := frame.Council
			if c == nil || len(c.Replies) != 2 || c.Name != d.Chronicle.Speaker || frame.Story.Name != d.Chronicle.Title {
				t.Fatal("no choice", c, frame.Story)
			}
			if !strings.Contains(c.Response, "optional") || !strings.Contains(c.Response, d.Steps[fieldwork][1]) {
				t.Fatal("missing deadline for optional pledge", c.Response)
			}
			for i, route := range d.Chronicle.Vows {
				preview := c.Replies[i].Preview
				gift := f.material(route.Gift).Name
				first := "First try  ·  " + gift + " ×2  ·  " + f.vowPractice(route.Trade, f.practiceXP(route.Trade, 4))
				repair := "After repair  ·  " + gift + " ×1  ·  " + f.vowPractice(route.Trade, f.practiceXP(route.Trade, 2))
				if !strings.Contains(preview, first+"\n"+repair) {
					t.Fatal("missing pledge reward comparison", preview)
				}
				if !strings.HasPrefix(preview, "After the guardian  ·  "+route.Title+"\n"+route.Stops[0].Action) || !strings.Contains(preview, f.material(route.Gift).Name+" ×2") || !strings.Contains(preview, route.Trade+" practice") || !strings.Contains(preview, f.court.Dock.Allies[d.ID][i][1]) {
					t.Fatal("preview does not match chosen route", i)
				}
			}
			pulse(f, fieldCommand{Action: "reply:pledge:" + d.ID + ":decline"})
			pulse(f, fieldCommand{Action: "reply:" + c.Replies[0].ID})
			if f.conversation() != nil || f.Marks["vow:"+d.ID] != 0 || f.questHosts()[d.stepID(councilVisit)] != "pledge" {
				t.Fatal("closed pledge still active")
			}
			pending := f.frame(false).Story
			if len(pending.Notes) != fieldwork || !strings.Contains(pending.Notes[councilVisit].Text, c.Clue+"\n"+c.Question) {
				t.Fatal("missing undecided council question", pending.Notes)
			}
			prompt := fieldOption{ID: d.stepID(fieldwork)}
			f.storyPrompt(&prompt)
			if !strings.Contains(c.Response, d.Steps[fieldwork][1]) || !strings.Contains(pending.Description, "Return to "+c.Name) || !strings.Contains(prompt.Preview, "skips the pledge") {
				t.Fatal("pledge deadline missing", c.Response, pending.Description, prompt.Preview)
			}
			if pending.ChoiceSite != d.stepID(councilVisit) || pending.ChoiceName != d.Chronicle.Speaker || pending.Action != "use:"+d.stepID(fieldwork) {
				t.Fatal("review link replaced the fieldwork objective", pending)
			}
			use(t, f, d.stepID(councilVisit))
			first, second := d.Chronicle.Choices[0][2], d.Chronicle.Choices[1][2]
			before := len(f.Recent)
			pulse(f, fieldCommand{Action: "reply:pledge:unknown:1"})
			pulse(f, fieldCommand{Action: "reply:" + c.Replies[1].ID})
			prompt.Preview = ""
			f.storyPrompt(&prompt)
			if prompt.Preview != "" || strings.Contains(f.frame(false).Story.Description, "Optional pledge") {
				t.Fatal("stale pledge warning")
			}
			pulse(f, fieldCommand{Action: "reply:" + c.Replies[0].ID})
			if f.questHosts()[d.stepID(councilVisit)] != "" || f.count(second) != 1 || f.count(first) != 0 || !f.conversation().Solved {
				t.Fatal("choice missing or duplicated")
			}
			if len(f.Recent) != before+1 {
				t.Fatal("duplicate or missing pledge receipt", f.Recent)
			}
			selected := f.frame(false).Story
			if selected.ChoiceSite != "" || selected.Promise != d.Chronicle.Vows[1].Title || selected.Action != "use:"+d.stepID(fieldwork) {
				t.Fatal("choice missing or displaced current objective", selected)
			}
			path := filepath.Join(t.TempDir(), "chronicle.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			g, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			if len(g.Recent) != before+1 || g.Recent[0].Loot != g.material(second).Name+" ×1" {
				t.Fatal("lost pledge receipt", g.Recent)
			}
			if g.Chapters[d.ID] != fieldwork || g.conversation() == nil || !g.conversation().Solved || g.conversation().Response != d.Chronicle.Choices[1][1] {
				t.Fatal("lost pledge")
			}
			restored := g.frame(false).Story
			if restored.Promise != selected.Promise || restored.PathReward != selected.PathReward || restored.Action != selected.Action {
				t.Fatal("lost journal path after reload", restored)
			}
			g.warp(g.place(d.stepID(fieldwork)).point)
			cmd := fieldCommand{Action: "use:" + d.stepID(fieldwork)}
			pulse(g, cmd)
			waitFor(t, g, func() bool { return len(g.path) == 0 })
			if g.gathering != d.stepID(fieldwork) {
				t.Fatal("missing forage cast")
			}
			for range 6 {
				pulse(g, cmd)
			}
			pulse(g, fieldCommand{DX: 1})
			if g.Chapters[d.ID] != fieldwork || g.count(d.Chronicle.Resource) != 0 {
				t.Fatal("cancelled harvest rewarded")
			}
			for i := fieldwork; i < len(d.Steps); i++ {
				if i == restoration {
					playVow(t, g, d, 1, false)
				}
				playChapter(t, g, d, i)
			}
			if !g.unlocked(d.ID) || g.count(d.Chronicle.Resource) != 1 || g.Trades[d.Chronicle.Profession] == 0 || g.Trades[d.Chronicle.Trade] == 0 {
				t.Fatal("no profession credit")
			}
			reward := g.Equipment[len(g.Equipment)-1]
			if reward.Slot != d.Chronicle.Reward || reward.Role != g.hero(d.ID).Role || reward.Affix == "" {
				t.Fatal("wrong heirloom", reward)
			}
			if g.chronicleReward(d).ID != "" {
				t.Fatal("repeat reward")
			}
		})
	}
}

func TestChronicleMigration(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.StoryEdition = 0
	f.Chapters = map[string]int{"alden": 5, "mira": 3}
	path := filepath.Join(t.TempDir(), "legacy.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	d := g.contract("alden")
	if !g.contractReady(d) || g.Chapters["mira"] != 3 || g.contractReady(g.contract("mira")) {
		t.Fatal("broken legacy access", g.Chapters)
	}
	if !g.storyAction("story:alden") || !g.storyAction("story:leave") || !g.contractReady(d) {
		t.Fatal("replay blocked a completed contract")
	}
	g.Chapters["alden"] = councilVisit
	if err := g.save(path); err != nil {
		t.Fatal(err)
	}
	h, err := testGame(t).newField(fieldShared, path)
	if err != nil || h.Chapters["alden"] != councilVisit {
		t.Fatal("new midpoint mistaken for legacy completion", err)
	}
}

func TestLegacyCouncilContinuation(t *testing.T) {
	f := fresh(t)
	f.StoryEdition = 0
	f.Chapters = map[string]int{}
	for _, d := range f.storyDefs {
		f.unlock(d.ID)
		f.Chapters[d.ID] = councilVisit
	}
	path := filepath.Join(t.TempDir(), "legacy.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	for _, d := range f.storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			g, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			if !g.contractReady(g.contract(d.ID)) || !g.visitReady(d.ID) || len(g.finishedNotes(d)) != councilVisit || !g.storyAction("story:chapter:"+d.ID) {
				t.Fatal("lost access or skipped the council", g.Chapters[d.ID])
			}
			for i := councilVisit; i < len(d.Steps); i++ {
				playChapter(t, g, d, i)
			}
			if g.soloID() != "" || len(g.finishedNotes(d)) < len(d.Steps) || g.Marks["heirloom:"+d.ID] != 1 || g.Recent[0].Gold != 0 || g.Recent[0].XP != 0 || g.Recent[0].GearHeroID != d.ID {
				t.Fatal("incorrect continuation payout or history", g.Recent)
			}
		})
	}
}

func pendingHomecoming(t *testing.T, f *fieldSession, d storyDef) {
	t.Helper()
	if !f.storyAction("story:" + d.ID) {
		t.Fatal("cannot start origin", d.ID)
	}
	for i := 0; i < homecoming; i++ {
		playChapter(t, f, d, i)
	}
	use(t, f, d.stepID(homecoming))
	if chapterReply(d.ID, f.conversation()) != "reply:homecoming:"+d.ID {
		t.Fatal("missing homecoming")
	}
	pulse(f, fieldCommand{Action: "reply:homecoming:" + d.ID + ":decline"})
}

func TestHomecomingBondHandoff(t *testing.T) {
	f := fresh(t)
	for _, d := range f.storyDefs {
		for _, branch := range []int{-1, 0, 1} {
			t.Run(d.ID+"/"+strconv.Itoa(branch), func(t *testing.T) {
				f.Marks = map[string]int{}
				if branch >= 0 {
					f.Marks["pledge:"+d.ID+":"+strconv.Itoa(branch)] = 1
				}
				id := memoryID(d.ID, max(0, branch))
				index := slices.IndexFunc(f.memories, func(q questDef) bool { return q.ID == id })
				if index < 0 {
					t.Fatal("missing opening", id)
				}
				q := f.memories[index]
				clue := f.homecomingCard(d).Clue
				for _, want := range []string{q.Name, f.place(q.NPC).Name, "Lv " + strconv.Itoa(q.Level)} {
					if want == "" || !strings.Contains(clue, want) {
						t.Fatalf("missing %q in %q", want, clue)
					}
				}
				if f.memoryStarted(id) {
					t.Fatal("preview accepted the quest", id)
				}
				for _, prefix := range []string{"accepted:", "memory:", "done:"} {
					f.Marks[prefix+id] = 1
					replay := f.homecomingCard(d).Clue
					if strings.Contains(replay, q.Name) {
						t.Fatal("replay advertised the opening", prefix+id, replay)
					}
					delete(f.Marks, prefix+id)
				}
			})
		}
	}
}

func TestHomecomingTracker(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			pendingHomecoming(t, f, d)
			site := d.stepID(homecoming)
			check := func() {
				t.Helper()
				v := pulse(f, fieldCommand{Init: true})
				if v.Council != nil || v.QuestHosts[site] != "ready" || v.Story.Action != "use:"+site {
					t.Fatalf("homecoming tracker %s, action %s, council %v", v.QuestHosts[site], v.Story.Action, v.Council != nil)
				}
				for _, option := range v.Nearby {
					if option.ID == site && option.MissingTrade == "" {
						return
					}
				}
				t.Fatal("turn-in missing from nearby sites")
			}
			check()
			f = reloadOrders(t, f)
			check()
			v := pulse(f, fieldCommand{Action: f.frame(false).Story.Action})
			if chapterReply(d.ID, v.Council) != "reply:homecoming:"+d.ID {
				t.Fatal("tracker failed to reopen homecoming")
			}
			v = pulse(f, fieldCommand{Action: chapterReply(d.ID, v.Council)})
			if v.QuestHosts[site] != "" || !f.completedOrigin(d.ID) {
				t.Fatal("homecoming still pending")
			}
		})
	}
}

func TestHomecomingSpace(t *testing.T) {
	f := fresh(t)
	for _, d := range f.storyDefs {
		end := f.place(d.stepID(homecoming))
		for i := 0; i < homecoming; i++ {
			prev := f.place(d.stepID(i))
			if end.dist(prev.point) < 2.6 {
				t.Errorf("%s crowds %s", end.ID, prev.ID)
			}
		}
	}
}

// Save just before the real council interaction. Never replace an existing file.
func TestCouncilFixture(t *testing.T) {
	path := os.Getenv("KITHLANDS_COUNCIL_FIXTURE")
	if path == "" {
		t.Skip("set KITHLANDS_COUNCIL_FIXTURE to a new file")
	}
	f := fresh(t)
	id := os.Getenv("KITHLANDS_COUNCIL_HERO")
	d := f.story(id)
	visitTree := func(at point) {
		f.warp(at)
		for i := range f.Foes {
			if f.Foes[i].Kind != f.court.Throne.Enemy {
				f.Foes[i].HP, f.Foes[i].Respawn = 0, 600
			}
		}
	}
	if os.Getenv("KITHLANDS_COUNCIL_SPLIT_GUIDE") == "1" {
		leaveOpeningGuide(t, f, id)
	} else if mode := os.Getenv("KITHLANDS_COUNCIL_BELLS"); mode == "retry" || mode == "choir" {
		f = diverCrew(t)
		f.bellReply(f.bellCard(), "reply:bell:0:route:0")
		r := f.Replay
		w := f.reprise.Routes[r.Route]
		f.bellKill(f.reprise.Verses[r.Verse].Guard)
		f.bellKill(w.Watch)
		f.warp(f.place(w.Bell).point)
		if mode == "choir" {
			f.bellKill(f.reprise.Verses[1-r.Verse].Guard)
		} else {
			card := f.bellCard()
			wrong := (f.reprise.Riddles[r.Riddle].Answer + 1) % 3
			f.bellReply(card, "reply:"+card.Replies[wrong].ID)
			e := f.foe(w.Watch)
			e.HP = 1
			f.warp(e.point)
		}
	} else if mode == "1" || mode == "seal" {
		f.questItem("done:mine", 1)
		f.warp(f.place("shaft").point)
		if !f.questAction("quest:accept:bells") {
			t.Fatal("missing bell offer")
		}
		f.questSite(f.place("gateway"))
		f.questSite(f.place("dusk"))
		f.journalAction("pin:bells")
		if mode == "seal" {
			f.questSite(f.place("dawn"))
			visitTree(f.place("vault_seal").point)
		} else {
			visitTree(f.place("dawn").point)
		}
	} else if first := os.Getenv("KITHLANDS_COUNCIL_CROSSING"); first != "" {
		f.warp(f.place("warden").point)
		if !f.questAction("quest:accept:letter") {
			t.Fatal("missing crossings offer")
		}
		order := []string{"barley", "bank"}
		if first == "bank" {
			slices.Reverse(order)
		} else if first != "barley" {
			t.Fatal("unknown crossing", first)
		}
		for _, key := range order {
			foe := f.foe(key)
			f.warp(foe.point)
			f.chartPosition(&fieldFrame{}, 0)
			f.hit(foe, 0, foe.HP, "link")
		}
		f.journalAction("pin:letter")
		f.warp(f.place("warden").point)
	} else if os.Getenv("KITHLANDS_COUNCIL_ARCHIVE") == "1" {
		f = archivedWatch(t)
	} else if tree := os.Getenv("KITHLANDS_COUNCIL_TREE"); tree != "" {
		site := f.place(tree + "_key")
		if site.Kind != "dial" {
			t.Fatal("invalid court tree", tree)
		}
		f.questItem("done:watch", 1)
		f.Marks["amber:turns"] = int(f.Seed % 7)
		if os.Getenv("KITHLANDS_COUNCIL_SAP") == "1" {
			f.questSite(f.place("ash_key"))
			f.warp(f.place("hermit").point)
			if f.lights() != 7 || !f.questAction("quest:accept:orchard") {
				t.Fatal("missing sap offer")
			}
		} else {
			f.questItem("accepted:orchard", 1)
		}
		f.Pinned = "orchard"
		visitTree(site.add(point{Z: 1.6}))
	} else if hunt := os.Getenv("KITHLANDS_COUNCIL_CARVING"); hunt != "" {
		if id != "rook" && id != "vara" {
			t.Fatal("invalid carving companion", id)
		}
		f.Pinned = companionCarvingHunt(f, id)
		if hunt == "nearby" {
			visitTree(f.place("yew_key").point)
			f.chooseCarving("lesson:track:yew_key:" + f.Pinned)
		}
		if hunt == "rematch" {
			f.questItem("done:vesper", 1)
		}
	} else if stage := os.Getenv("KITHLANDS_COUNCIL_PROMISE"); stage != "" {
		f.storyAction("story:" + id)
		f.questItem("council:"+id, 1)
		for step := 0; step <= councilVisit; step++ {
			playChapter(t, f, d, step)
		}
		card := f.conversation()
		pulse(f, fieldCommand{Action: "reply:" + card.Replies[0].ID})
		if stage == "reunion" {
			for step := fieldwork; step < len(d.Steps); step++ {
				if step == restoration {
					playVow(t, f, d, 0, false)
				}
				playChapter(t, f, d, step)
			}
			pulse(f, fieldCommand{Action: "story:visit:" + id})
			if f.Visiting != id {
				t.Fatal("missing return", id)
			}
		}
		f.warp(f.place(d.stepID(-2)).point)
	} else if os.Getenv("KITHLANDS_COUNCIL_CLEARED") == "1" {
		f.storyAction("story:" + id)
		f.Chapters[id] = len(d.Steps)
		f.questItem("contract:"+id, 1)
		f.storyAction("story:" + id)
		f.Chapters[id] = councilVisit
		f.warp(f.place(d.stepID(councilVisit)).point)
	} else if os.Getenv("KITHLANDS_COUNCIL_KEPT") == "1" {
		replayKeptPledge(f, d, 0)
	} else if os.Getenv("KITHLANDS_COUNCIL_MERCHANT") == "1" && os.Getenv("KITHLANDS_COUNCIL_MOUNTED") == "1" {
		f = mountedVisitor(t)
		f.warp(f.place("market").add(point{1.6, .65}))
		if !f.near(f.place("market")) || f.mountCard("market", false).RideBlocked != "" {
			t.Fatal("cannot ride up to the merchant")
		}
	} else if os.Getenv("KITHLANDS_COUNCIL_MERCHANT") == "1" {
		pulse(f, fieldCommand{Action: "story:" + id})
		if id == "fenn" {
			f.unlock("brin")
			f.rollGear("weirguard_head", 1)
		}
		w := d.Workshop
		across := point{-w.Z, w.X}
		center := f.place("shop_" + id).sub(across.mul(w.Layout.Counter.X)).add(w.mul(w.Layout.Counter.Z))
		f.warp(center)
	} else if os.Getenv("KITHLANDS_COUNCIL_SPRING") == "1" {
		f = sunwashFounder(t)
		r := f.wild.Regions[slices.IndexFunc(f.wild.Regions, func(r wildRegion) bool { return r.ID == "rime" })]
		f.routeReply(r, "accept")
		step := r.Steps[slices.IndexFunc(r.Steps, func(s wildStep) bool { return s.Item == "silver" })]
		f.setCount(step.Item, 1)
		f.recordRouteSupply(step.Item, step.Source)
		f.warp(f.place("sun_spring").add(point{Z: 1.2}))
	} else if os.Getenv("KITHLANDS_COUNCIL_SUPPLY") == "1" {
		r := f.wild.Regions[slices.IndexFunc(f.wild.Regions, func(r wildRegion) bool { return r.ID == "brine" })]
		q := f.memories[slices.IndexFunc(f.memories, func(q questDef) bool { return q.ID == memoryID("oren", 0) })]
		f.unlock(q.Companion)
		f.swap(q.Companion)
		f.Chapters = map[string]int{q.Companion: len(f.story(q.Companion).Steps)}
		f.questItem("accepted:"+q.ID, 1)
		f.routeReply(r, "accept")
		f.Marks["route:"+r.ID] = 3
		f.Pinned = r.ID
		f.setCount(q.Item, q.Goal)
		f.recordRouteSupply(q.Item, r.Steps[3].Source)
		f.warp(f.place(r.Steps[3].Site).add(point{Z: 1.2}))
	} else if os.Getenv("KITHLANDS_COUNCIL_GARDEN") == "1" {
		f.openSchool()
		f.Gold = 7
		f.setCount("mint", 1)
		f.setCount("sage", 0)
		f.warp(f.place("farmer").point)
		if !f.questAction("quest:accept:brew") {
			t.Fatal("missing garden order")
		}
		f.Beds["plot"] = farmBed{ID: "sage", Due: f.Elapsed, Watered: true}
		f.Pinned = "brew"
	} else if cable := os.Getenv("KITHLANDS_COUNCIL_CABLE"); cable == "1" || cable == "directions" {
		f.openSchool()
		f.Gold = 10
		f.setCount("iron", 2)
		f.warp(f.place("shaft").point)
		f.openQuestHost("shaft")
		f.reply("reply:topic:smith")
		f.reply("reply:accept:smith")
		f.reply("reply:commission:smith:0")
		if f.Gold != 7 || f.investigationAt("quarry_road") == nil {
			t.Fatal("missing commissioned blade")
		}
		if cable == "directions" {
			visitTree(f.place("shaft").point)
		} else {
			visitTree(f.place("quarry_road").point)
		}
	} else if os.Getenv("KITHLANDS_COUNCIL_CRAFTER") == "shipment" {
		f, _, _ = overlappingOrders(t, "brew", "bond_fenn_2")
		f.openSchool()
		f.Studies["fenn"] = heroStudy{Primaries: []string{"Alchemy"}}
		f.Gold = 5
		f.setCount("mint", 1)
		f.setCount("sage", 1)
		f.warp(f.place("farmer").point)
	} else if os.Getenv("KITHLANDS_COUNCIL_CRAFTER") == "1" {
		f = alchemistOrder(t)
	} else if os.Getenv("KITHLANDS_COUNCIL_COMMISSION") == "1" {
		f = competingTopics(t)
	} else if os.Getenv("KITHLANDS_COUNCIL_RELIC") == "1" {
		f = lootContractAtReturn(t, id, false)
		f.warp(f.contractGoal().point)
	} else if os.Getenv("KITHLANDS_COUNCIL_LEDGER") == "1" {
		f = diverCrew(t)
		f.Pinned = "bells"
	} else if mode := os.Getenv("KITHLANDS_COUNCIL_SEQUENCE"); mode == "1" || mode == "retry" {
		f = startLocalStop(t, id, 1)
		sequence := f.story(id).Detour.Sequence
		if len(sequence) < 2 {
			t.Fatal("expected a sequence puzzle")
		}
		for _, n := range sequence[:len(sequence)-1] {
			site := f.place(stopID(id, n))
			f.warp(site.point)
			f.visitDetour(site)
		}
		if mode == "retry" {
			wrong := sequence[len(sequence)-1]%3 + 1
			site := f.place(stopID(id, wrong))
			f.warp(site.point)
			f.visitDetour(site)
		}
		f.warp(f.place(stopID(id, 0)).add(point{-1, .7}))
	} else if stop := os.Getenv("KITHLANDS_COUNCIL_LOCAL"); stop != "" {
		n, err := strconv.Atoi(stop)
		if err != nil || n < 1 || n > 3 {
			t.Fatal("invalid local stop", stop)
		}
		f = startLocalStop(t, id, n)
		if f.story(id).Detour.Bakery != nil {
			f.Marks["load:"+detourID(id)] = 1
		}
	} else if os.Getenv("KITHLANDS_COUNCIL_FIRST") == "1" {
		f = firstOffer(t, testGame(t))
	} else if os.Getenv("KITHLANDS_COUNCIL_FERRY") == "1" {
		f = readyFerryLights(t)
	} else if os.Getenv("KITHLANDS_COUNCIL_ROLL_CALL") == "1" {
		f = readyRollCall(t)
	} else if os.Getenv("KITHLANDS_COUNCIL_KEEPSAKE") == "1" {
		f, _ = benchedKeepsake(t)
	} else if os.Getenv("KITHLANDS_COUNCIL_SEAL") == "1" {
		f.questItem("done:drovers", 1)
		f.questItem("done:mine", 1)
		f.warp(f.place("shaft").point)
		if !f.questAction("quest:accept:levy") {
			t.Fatal("could not accept the second toll")
		}
		paired := os.Getenv("KITHLANDS_COUNCIL_PAIRED") == "1"
		if paired {
			winPatrolPair(t, f, "archer", "watch")
		} else {
			for range 3 {
				f.questKill(f.foe("archer"))
				f.questKill(f.foe("watch"))
			}
		}
		if paired {
			pile := f.sourcePile(questDef{ID: "levy"}, questSource{Site: evidenceSource})
			if pile == nil {
				t.Fatal("missing seal after paired win")
			}
			if os.Getenv("KITHLANDS_COUNCIL_UNCLAIMED") != "1" {
				f.warp(pile.point)
				f.takeLoot(pile.ID + ":all")
				f.warp(f.place("shaft").point)
			}
		} else if os.Getenv("KITHLANDS_COUNCIL_UNCLAIMED") == "1" {
			enemy := f.foe("archer")
			pile := lootPile{point: enemy.point, Name: enemy.Name}
			f.evidenceDrop(enemy, &pile)
			if f.drop(pile) == "" {
				t.Fatal("missing seal")
			}
		} else {
			f.questItem("picked:levy:evidence", 1)
		}
	} else if stage := os.Getenv("KITHLANDS_COUNCIL_WATCH_SUPPER"); stage != "" {
		watchSupper(t, f, stage == "ready")
	} else if os.Getenv("KITHLANDS_COUNCIL_SUPPER") == "1" {
		f.questItem("done:letter", 1)
		f.questItem("done:watch", 1)
		f.warp(f.place("warden").add(point{-1.62, .73}))
		if !f.questAction("quest:accept:soup") {
			t.Fatal("missing supper offer")
		}
		f.questItem("craft:broth", 1)
	} else if os.Getenv("KITHLANDS_COUNCIL_EARLY") == "watch-chest" {
		f.warp(f.place("hermit").point)
		if !f.questAction("quest:accept:cache") {
			t.Fatal("missing watch assignment")
		}
		f.journalAction("chest:track:crown")
		e := f.foe("ruin")
		e.HP, e.Respawn = 0, f.rules.Foes[e.Kind].Respawn
		f.warp(f.place("abbey").add(point{-5, 0}))
	} else if os.Getenv("KITHLANDS_COUNCIL_EARLY") == "fish-order" {
		f.openSchool()
		f.Gold = 7
		f.setCount("mint", 0)
		f.setCount("sage", 0)
		f.warp(f.place("farmer").point)
		if !f.questAction("quest:accept:brew") {
			t.Fatal("missing commission")
		}
		f.warp(f.place("millrace").add(point{-5, 0}))
	} else if os.Getenv("KITHLANDS_COUNCIL_EARLY") == "banks" {
		f.warp(f.place("brine_watch").point)
		if !f.wildHostReply("brine_watch", "accept") {
			t.Fatal("missing patrol")
		}
		for range 2 {
			f.wildHuntKill(f.foe("brine_pack0"))
			f.wildHuntKill(f.foe("brine_pack1"))
		}
		f.journalAction("pin:brine_watch")
	} else if os.Getenv("KITHLANDS_COUNCIL_EARLY") == "risk" {
		f.openSchool()
		f.warp(f.place("hermit").add(point{-.8, .6}))
	} else if os.Getenv("KITHLANDS_COUNCIL_EARLY") == "sprigs" {
		f.Studies = map[string]heroStudy{}
		f.schoolAction("learn:Herbalism")
		f.warp(f.place("hermit").point)
		if !f.hasProfession("Herbalism") || !f.questAction("quest:accept:nettle") {
			t.Fatal("missing herbalist order")
		}
		e := f.foe("shadeleaf")
		e.HP, e.Respawn = 0, f.rules.Foes[e.Kind].Respawn
		f.warp(f.place("moss_east").add(point{-5, 0}))
	} else if os.Getenv("KITHLANDS_COUNCIL_EARLY") == "nettle" {
		f.openSchool()
		f.warp(f.place("hermit").point)
		if !f.questAction("quest:accept:nettle") {
			t.Fatal("missing nettle quest")
		}
		e := f.foe("ruin")
		e.HP, e.Respawn = 0, f.rules.Foes[e.Kind].Respawn
		f.warp(point{-40, 39})
	} else if os.Getenv("KITHLANDS_COUNCIL_EARLY") == "opening" {
		f.storyAction("story:" + id)
		e := f.foe(d.stepID(1))
		f.hit(e, 0, e.MaxHP*10, "link")
		f.warp(f.place(d.stepID(0)).point)
	} else if os.Getenv("KITHLANDS_COUNCIL_QUARRY_RETURN") == "1" {
		f = marchingTrio(t)
		f.Progress.XP = f.rules.Levels[4]
		f.rest(&f.Progress)
		f.questItem("done:letter", 1)
		f.questItem("done:night_ferry", 1)
		f.warp(f.place("shaft").add(point{-1.45, .73}))
		if !f.questAction("quest:accept:mine") {
			t.Fatal("missing quarry job")
		}
		if os.Getenv("KITHLANDS_COUNCIL_PAIRED") == "1" {
			winPatrolPair(t, f, "slate", "mine")
		} else {
			for range 2 {
				f.questKill(f.foe("slate"))
				f.questKill(f.foe("mine"))
			}
		}
		f.questItem("picked:mine:"+evidenceSource, 1)
	} else if os.Getenv("KITHLANDS_COUNCIL_PATROL") == "1" {
		if os.Getenv("KITHLANDS_COUNCIL_FERRY_INTRO") == "1" {
			f.warp(f.place("warden").point)
			if !f.questAction("quest:accept:letter") {
				t.Fatal("missing letter offer")
			}
			f.questKill(f.foe("barley"))
			f.questKill(f.foe("bank"))
		} else {
			f.questItem("done:letter", 1)
		}
		if os.Getenv("KITHLANDS_COUNCIL_NIGHT_FERRY") == "1" {
			switch os.Getenv("KITHLANDS_COUNCIL_SHORE") {
			case "solo":
				f.Pinned = "night_ferry"
			case "duo":
				f.unlock("rook")
				f.Pinned = "night_ferry"
			default:
				f.unlock("rook")
				f.unlock("mira")
			}
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
		}
		if os.Getenv("KITHLANDS_COUNCIL_FERRY_RETURN") == "1" {
			if os.Getenv("KITHLANDS_COUNCIL_PAIRED") == "1" {
				f.warp(f.place("warden").point)
				if !f.questAction("quest:accept:night_ferry") {
					t.Fatal("missing ferry offer")
				}
				winPatrolPair(t, f, "ravens", "ferry")
			} else {
				finishFerryPatrol(t, f)
			}
		}
		if os.Getenv("KITHLANDS_COUNCIL_EARLY") == "patrol" {
			e := f.foe("mill_bat")
			f.hit(e, 0, e.MaxHP*10, "link")
		}
		f.warp(f.place("warden").add(point{-1.62, .73}))
	} else if os.Getenv("KITHLANDS_COUNCIL_BENCHED") == "1" {
		f, _ = benchedContractPreview(t)
	} else if os.Getenv("KITHLANDS_COUNCIL_MOUNTED") == "1" {
		f = mountedVisitor(t)
	} else if os.Getenv("KITHLANDS_COUNCIL_HOMECOMING") == "1" {
		if os.Getenv("KITHLANDS_COUNCIL_VETERAN") == "1" {
			f.unlock("rook")
			f.unlock("mira")
			f.awardXP(f.rules.Levels[10])
		}
		pendingHomecoming(t, f, d)
	} else if os.Getenv("KITHLANDS_COUNCIL_BENCH") == "1" {
		f = contractParty(t, id)
		pulse(f, fieldCommand{Action: "story:visit:" + id})
		for _, task := range d.Project.Tasks {
			f.warp(f.place(d.projectSite(task.At)).point)
			if !f.projectAction(id + ":" + task.At + ":" + strconv.Itoa(task.Correct)) {
				t.Fatal("missing project contribution", task.At)
			}
		}
		f.warpInFormation(f.place(d.projectSite("bench")).point)
	} else if os.Getenv("KITHLANDS_COUNCIL_HINTS") == "1" && os.Getenv("KITHLANDS_COUNCIL_VISIT") != "1" {
		if !f.storyAction("story:" + id) {
			t.Fatal("invalid origin", id)
		}
		f.warp(f.place(d.stepID(-2)).point)
	} else if os.Getenv("KITHLANDS_COUNCIL_VISIT") == "1" {
		f = contractParty(t, id)
		if os.Getenv("KITHLANDS_COUNCIL_HINTS") != "1" {
			f.questItem("council:"+id, 1)
		}
		pulse(f, fieldCommand{Action: "story:visit:" + id})
		if f.Visiting != id {
			t.Fatal("cannot visit", id)
		}
		host := f.place(d.stepID(-2))
		if os.Getenv("KITHLANDS_COUNCIL_HINTS") == "1" {
			path := f.siteRoute(host)
			if !host.routeEndsHere(path) {
				t.Fatal("missing instructor approach", id)
			}
			f.warpInFormation(path[len(path)-1])
		} else {
			f.warp(host.point)
		}
	} else if os.Getenv("KITHLANDS_COUNCIL_REWARD") == "1" {
		c := campaign{t: t, f: f, low: 100}
		c.tick("story:" + id)
		c.tick("guide:seen")
		runErrand(t, testGame(t), d, &c, "", true)
		f = c.f
		if !f.near(f.place(stopID(id, 0))) || !f.trail(d).ready || f.FirstSteps {
			t.Fatal("missing starter reward at", id)
		}
	} else {
		if !f.storyAction("story:" + id) {
			t.Fatal("invalid origin", id)
		}
		if route := os.Getenv("KITHLANDS_COUNCIL_ROUTE"); route != "" {
			if route == "pledge" {
				f.Chapters[id] = restoration
				f.questItem("vow:"+id, 1)
			} else {
				f.Chapters[id] = sentinel
				f.questItem("approach:"+id, offerAid)
			}
			target := strings.TrimPrefix(f.currentStoryCard().Action, "use:")
			f.warp(f.place(target).point)
			f.chartPosition(&fieldFrame{}, 0)
		} else if stage := os.Getenv("KITHLANDS_COUNCIL_CHECKPOINT"); stage == "pledge" {
			f.Chapters[id] = restoration
			f.questItem("vow:"+id, 1)
			f.questItem("evidence:"+id, 1)
		} else if stage == "rescue" || stage == "reminder" || stage == "undecided" {
			f.Chapters[id] = sentinel
			if stage != "undecided" {
				f.questItem("approach:"+id, offerAid)
			}
			if stage != "rescue" {
				f.warp(f.place(f.reminderSite(d)).point)
			}
		} else if os.Getenv("KITHLANDS_COUNCIL_SKIP") == "1" {
			f.Chapters[id] = fieldwork
			f.warp(f.place(d.stepID(fieldwork)).point)
		} else if os.Getenv("KITHLANDS_COUNCIL_APPROACH") == "1" {
			f.Chapters[id] = sentinel
			f.warp(f.place(d.stepID(fieldwork)).point)
		} else {
			f.Chapters[id] = councilVisit
			f.warp(f.place(d.stepID(councilVisit)).point)
		}
	}
	dir, err := os.MkdirTemp(filepath.Dir(path), ".council-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	candidate := filepath.Join(dir, "fixture.json")
	if err := f.save(candidate); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(candidate, path); err != nil {
		t.Fatal(err)
	}
}

func TestChronicleMoonfenFlax(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, "")
	if err != nil {
		t.Fatal(err)
	}
	pulse(f, fieldCommand{Action: "create:oren:bloom"})
	pulse(f, fieldCommand{Action: "trade:learn:Alchemy"})
	d := f.story("oren")
	for i := 0; i < fieldwork; i++ {
		playChapter(t, f, d, i)
	}
	before := f.count("flax")
	playChapter(t, f, d, fieldwork)
	frame := f.frame(false)
	if f.count("flax") != before+1 || !strings.Contains(frame.Message, "+1 Flax") {
		t.Fatal(frame.Message, f.count("flax"), before, d.Chronicle.Resource)
	}
	held := 0
	for _, item := range frame.Inventory {
		if item.ID == "flax" {
			held += item.Quantity
		}
	}
	if held != before+1 {
		t.Fatal("missing in bags", held)
	}
	path := filepath.Join(t.TempDir(), "moonfen.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	restored, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	restored.chronicleStep(d, fieldwork)
	if restored.count("flax") != held {
		t.Fatal("harvest duplicated or missing")
	}
}

func TestOriginRewardPreview(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	for _, h := range fresh(t).heroes {
		t.Run(h.ID, func(t *testing.T) {
			f, err := g.newField(fieldShared, "")
			if err != nil {
				t.Fatal(err)
			}
			frame := pulse(f, fieldCommand{Action: "create:" + h.ID + ":" + h.Paths[len(h.Paths)-1]})
			d := f.story(h.ID)
			preview := frame.Story.CompletionReward
			offer := f.originDetails(d, "offer")
			if !strings.Contains(preview, "12 XP · 10 gold") || !strings.Contains(preview, f.economy.StarterRewards.Heirloom+" "+offer.Item+" · "+f.slotLabel(d.Chronicle.Reward)) || strings.Contains(preview, "joins") {
				t.Fatal("founder preview", preview)
			}
			serial := f.Serial
			for i := range d.Steps {
				f.Chapters[d.ID] = i
				if got := f.currentStoryCard().CompletionReward; got != preview || f.Serial != serial {
					t.Fatal("changed preview", i, got, serial, f.Serial)
				}
			}
			f.finishChapter(d, homecoming, false)
			paid := f.Recent[0]
			if paid.XP != offer.XP || paid.Gold != offer.Gold || !strings.Contains(paid.Loot, offer.Item) {
				t.Fatal("payout mismatch", paid, preview)
			}
			if !f.storyAction("story:"+d.ID) || !strings.Contains(f.currentStoryCard().CompletionReward, "Already collected") {
				t.Fatal("repeat reward offered")
			}
			delete(f.Marks, "heirloom:"+d.ID)
			if got := f.currentStoryCard().CompletionReward; !strings.Contains(got, "Already collected") {
				t.Fatal("offered another heirloom from bags", got)
			}
			f.Vault, f.Equipment = f.Equipment, nil
			if got := f.currentStoryCard().CompletionReward; !strings.Contains(got, "Already collected") {
				t.Fatal("offered another heirloom from vault", got)
			}
			f.Vault = nil
			if got := f.currentStoryCard().CompletionReward; !strings.Contains(got, offer.Item) || strings.Contains(got, "gold") {
				t.Fatal("legacy journey still owes only the heirloom", got)
			}
		})
	}
}

func TestOriginRewardPreviewRecruit(t *testing.T) {
	f := fresh(t)
	f.awardXP(f.rules.Levels[10])
	d := f.story("brin")
	f.storyAction("story:" + d.ID)
	preview := f.currentStoryCard().CompletionReward
	offer := f.originDetails(d, "offer")
	if !strings.Contains(preview, "reserve") || offer.XP != 2 || offer.Training != "Brin 12 XP" || !strings.Contains(preview, "2 company XP · 10 gold\nTraining · Brin 12 XP") {
		t.Fatal("reserve and training", preview)
	}
	run := &fellowshipRun{Guide: d.Fellow.home}
	f.Fellows = map[string]*fellowshipRun{d.ID: run}
	if got := f.currentStoryCard().CompletionReward; got != "" {
		t.Fatal("guide offers story prize", got)
	}
	run.Paused = true
	if got := f.currentStoryCard().CompletionReward; got != preview {
		t.Fatal("paused guide hid reward", got)
	}
}
