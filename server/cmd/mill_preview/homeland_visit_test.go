package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCampGuideOffer(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			id := fellowID(d.ID, 0)
			travel := "story:visit:" + d.ID + ":" + id
			hero := func(v fieldFrame) fieldHero {
				t.Helper()
				i := slices.IndexFunc(v.Roster, func(h fieldHero) bool { return h.ID == d.ID })
				if i < 0 || !v.Roster[i].VisitOpen {
					t.Fatal("missing recruited hero", d.ID)
				}
				return v.Roster[i]
			}
			camp := hero(f.frame(false))
			offer := camp.GuideOffer
			if offer == nil || !offer.Offer || offer.ID != id || offer.Name != d.Fellow.Title || offer.Level != d.Fellow.Level || offer.Objective != "Talk to "+d.Fellow.Name || offer.Action != travel || camp.PendingGuide != nil {
				t.Fatal("missing camp guide offer", offer, camp.PendingGuide)
			}
			v := pulse(f, fieldCommand{Action: offer.Action})
			local := hero(v)
			if f.Visiting != d.ID || v.Pinned != id || v.Guidance != id || f.Fellows[d.ID] != nil || local.GuideOffer != nil || local.PendingGuide != nil {
				t.Fatal("travel failed to pin the guide or changed the quest", v.Pinned, v.Guidance, local.GuideOffer)
			}
			rows := 0
			for _, row := range v.Quests {
				if row.ID == id {
					rows++
					if !row.Local || !row.Offer || row.Action != "use:"+id {
						t.Fatal("invalid local guide offer", row)
					}
				}
			}
			if rows != 1 {
				t.Fatal("expected one local guide offer", rows)
			}
			f.warp(d.Fellow.home)
			v = pulse(f, fieldCommand{Action: "use:" + id})
			if v.Council == nil || len(v.Council.Replies) != len(d.Fellow.Paths) || f.Fellows[d.ID] != nil {
				t.Fatal("expected a choice before acceptance", v.Council)
			}
			pulse(f, fieldCommand{Action: "reply:" + v.Council.Replies[0].ID})
			back := hero(pulse(f, fieldCommand{Action: "story:leave"}))
			if f.Visiting != "" || back.GuideOffer != nil || back.PendingGuide == nil || back.PendingGuide.Offer || back.PendingGuide.ID != id || back.PendingGuide.Action != travel {
				t.Fatal("accepted quest must replace the offer at camp", back.GuideOffer, back.PendingGuide)
			}
			v = pulse(f, fieldCommand{Action: back.PendingGuide.Action})
			i := slices.IndexFunc(v.Quests, func(q journalEntry) bool { return q.ID == id })
			if v.Guidance != id || i < 0 || v.Quests[i].Action != "use:"+id || v.Quests[i].Objective != offer.Objective || !f.Fellows[d.ID].Paused {
				t.Fatal("expected a manual return to the guide", v.Guidance)
			}
		})
	}
}

func TestVisitGuideEscort(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		for index, path := range d.Fellow.Paths {
			t.Run(d.ID+"/"+path.Label, func(t *testing.T) {
				c := campaign{t: t, f: contractParty(t, d.ID), low: 100, walkQuests: true}
				party, size := c.f.Lineup, c.f.Progress.Size
				id := fellowID(d.ID, 0)
				travel := "story:visit:" + d.ID + ":" + id
				c.turn(travel)
				if c.f.Visiting != d.ID || c.v.Fellow == nil || c.f.Fellows[d.ID] != nil {
					t.Fatal("expected an optional guide quest", c.v.Message)
				}
				c.visit(id)
				if c.v.Council == nil || len(c.v.Council.Replies) != len(d.Fellow.Paths) {
					t.Fatal("missing guide choices", c.v.Council)
				}
				c.turn("reply:" + c.v.Council.Replies[index].ID)
				resumed := false
				for range 390 {
					run := c.f.Fellows[d.ID]
					if run == nil || run.Path != index || c.v.Fellow == nil || !c.v.Fellow.Active || c.f.Visiting != d.ID || c.f.Home != nil {
						t.Fatal("lost party escort", c.v.Message, c.v.Fellow)
					}
					if run.Pending {
						break
					}
					if c.v.Combat {
						c.fight()
						continue
					}
					if !resumed && run.Stage > 0 {
						stage := run.Stage
						c.turn("story:leave")
						if c.f.Visiting != "" || !run.Paused {
							t.Fatal("departure failed to pause the escort", c.v.Message)
						}
						c.f = reloadOrders(t, c.f)
						row := c.f.pendingGuide(d.ID)
						if row == nil || row.Action != travel {
							t.Fatal("journal lost party return", row)
						}
						c.turn(row.Action)
						if c.f.Fellows[d.ID].Paused {
							c.visit(id)
							if c.v.Council == nil || len(c.v.Council.Replies) != 1 || c.v.Council.Replies[0].ID != "aid:resume:"+d.ID {
								t.Fatal("missing guide resume", c.v.Council)
							}
							c.turn("reply:" + c.v.Council.Replies[0].ID)
						}
						if c.f.Fellows[d.ID].Stage != stage || c.f.Fellows[d.ID].Paused {
							t.Fatal("lost escort checkpoint", c.v.Message)
						}
						resumed = true
						continue
					}
					if len(c.f.path) > 0 || c.f.pending != "" || c.v.Remaining > 0 {
						c.turn("")
						continue
					}
					if !strings.HasPrefix(c.v.Story.Action, "use:aid_"+d.ID+"_") {
						t.Fatal("lost guide objective", c.v.Story.Action)
					}
					c.turn(c.v.Story.Action)
				}
				if !resumed || !c.f.guideReady(d.ID) || c.v.Council == nil || c.v.Council.Errand == nil || !strings.Contains(c.v.Council.Clue, path.Outcome) {
					t.Fatal("missing escort conclusion", c.v.Message, c.v.Fellow)
				}
				gold, count := c.f.Gold, c.f.count(path.Gift)
				for range 2 {
					c.turn("reply:aid:claim:" + d.ID)
				}
				if c.f.Gold != gold+d.Fellow.Gold || c.f.count(path.Gift) != count+d.Fellow.Quantity+path.Extra || c.f.fellowGift(d.ID) != path.Gift {
					t.Fatal("escort payment was missing or repeated")
				}
				c.turn("story:leave")
				if c.f.Visiting != "" || c.f.Lineup != party || c.f.Progress.Size != size || c.f.Chapters[d.ID] != len(d.Steps) || !c.f.completedOrigin(d.ID) || c.f.storyAction(travel) {
					t.Fatal("party or completed journey changed", c.f.Lineup, c.f.Chapters)
				}
			})
		}
	}
}

func TestVisitGuideClaim(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		for index, path := range d.Fellow.Paths {
			t.Run(d.ID+"/"+path.Label, func(t *testing.T) {
				f := contractParty(t, d.ID)
				id := fellowID(d.ID, 0)
				run := &fellowshipRun{Path: index, Stage: len(path.Stops) - 1, Paused: true, Guide: d.Fellow.home}
				f.Fellows = map[string]*fellowshipRun{d.ID: run}
				travel := "story:visit:" + d.ID + ":" + id
				run.Pending = true
				lineup, gold, count := f.Lineup, f.Gold, f.count(path.Gift)
				qty := run.quantity(d.Fellow)
				v := pulse(f, fieldCommand{Action: travel})
				rows := 0
				for _, q := range v.Quests {
					if q.ID == id {
						rows++
					}
				}
				if rows != 1 {
					t.Fatal("expected one local turn-in", rows)
				}
				if v.Guidance != id || v.Pinned != id || f.Visiting != d.ID || f.questHosts()[id] != "ready" {
					t.Fatal("lost guide on trip", v.Guidance, v.Pinned, f.Visiting)
				}
				if v.Story.Action != "use:"+id || !strings.Contains(v.Story.Objective, d.Fellow.Name) || !strings.Contains(v.Story.Description, d.Fellow.Title) || !strings.Contains(v.Story.Description, path.Label) {
					t.Errorf("arrival points away from guide: %s / %s", v.Story.Objective, v.Story.Description)
				}
				for _, hero := range v.Roster {
					if hero.ID == d.ID && hero.PendingGuide != nil {
						t.Fatal("duplicate journal row")
					}
				}
				f = reloadOrders(t, f)
				site := f.place(d.projectSite(d.Project.Tasks[0].At))
				f.warp(site.point)
				v = f.frame(false)
				if v.Guidance != id || v.TownWork.Route != nil {
					t.Fatal("nearby town project displaced guide", v.Guidance)
				}
				f.journalAction("pin:auto")
				if v = f.frame(false); v.Guidance != "@work" || v.Story.Action == "use:"+id {
					t.Fatal("project not restored after clearing pin", v.Guidance)
				}
				f.journalAction("pin:" + id)
				claim := fieldCommand{Action: "reply:aid:claim:" + d.ID}
				pulse(f, claim)
				if f.Gold != gold || !f.guideReady(d.ID) {
					t.Fatal("remote claim")
				}
				f.warp(d.Fellow.home)
				v = pulse(f, fieldCommand{Action: "use:" + id})
				if v.Council == nil || v.Council.Errand == nil || v.Council.Errand.Quantity != qty || v.Guidance != id {
					t.Fatal("missing reward", v.Council, v.Guidance)
				}
				v = pulse(f, claim)
				pulse(f, claim)
				if f.Gold != gold+d.Fellow.Gold || f.count(path.Gift) != count+qty || f.fellowGift(d.ID) != path.Gift || f.Lineup != lineup || v.Pinned == id || v.Story.Action == "use:"+id || f.Visiting != d.ID || !f.completedOrigin(d.ID) {
					t.Fatal("wrong payout or progress", f.Gold, f.count(path.Gift), v.Pinned)
				}
			})
		}
	}
}

func TestGuideArchive(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		for index, path := range d.Fellow.Paths {
			t.Run(d.ID+"/"+path.Label, func(t *testing.T) {
				f := fresh(t)
				if !f.storyAction("story:" + d.ID) {
					t.Fatal(f.Progress.Message)
				}
				id := fellowID(d.ID, 0)
				f.Fellows = map[string]*fellowshipRun{d.ID: {Path: index, Stage: len(path.Stops) - 1, Pending: true, Guide: d.Fellow.home}}
				f.warp(d.Fellow.home)
				f.visitFellow(f.place(id))
				f.fellowReply("reply:aid:claim:" + d.ID)
				paid, ok := f.PaidQuests[id]
				if !ok {
					t.Fatal("missing payment")
				}
				check := func() {
					t.Helper()
					view := f.frame(false)
					count := 0
					for _, q := range view.Quests {
						if q.ID != id {
							continue
						}
						count++
						if !q.Done || q.Action != "" || q.Reward != paid.summary() || view.Guidance == id {
							t.Fatal("invalid guide archive", q)
						}
						for _, detail := range []string{f.hero(d.ID).Homeland, d.Fellow.Name, path.Label, path.Outcome, f.contract(d.ID).Name, f.material(path.Gift).Name} {
							if detail == "" || !strings.Contains(q.Description, detail) {
								t.Fatal("missing consequence", detail, q)
							}
						}
					}
					if count != 1 {
						t.Fatal("archive entries", count)
					}
				}
				check()
				if !f.storyAction("story:leave") {
					t.Fatal(f.Progress.Message)
				}
				f.Recent = nil
				f = reloadOrders(t, f)
				check()
				for _, other := range f.storyDefs {
					if other.ID != d.ID {
						if !f.storyAction("story:" + other.ID) {
							t.Fatal(f.Progress.Message)
						}
						check()
						break
					}
				}
			})
		}
	}
}

func TestGuideReunion(t *testing.T) {
	seen := map[string]bool{}
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			if !f.travelHome(d.ID) {
				t.Fatal("cannot visit")
			}
			meet := func() *councilCard {
				t.Helper()
				f.warp(d.Fellow.home)
				v := pulse(f, fieldCommand{Action: "use:" + fellowID(d.ID, 0)})
				if v.Council == nil || len(v.Council.Replies) != 0 || v.Council.Dismiss == "" || v.Fellow == nil {
					t.Fatal("missing visit dialogue or offered solo actions", v.Council)
				}
				return v.Council
			}
			f.Fellows = map[string]*fellowshipRun{}
			for index, path := range d.Fellow.Paths {
				f.Fellows[d.ID] = &fellowshipRun{Path: index, Stage: len(path.Stops), Guide: d.Fellow.home}
				f = reloadOrders(t, f)
				party, gold, count := f.Lineup, f.Gold, f.count(path.Gift)
				card := meet()
				if !card.Solved || seen[card.Question] || card.Question != path.Reunion || card.Clue != path.Label || !strings.Contains(card.Response, f.material(path.Gift).Name) {
					t.Fatal("lost branch", card)
				}
				seen[card.Question] = true
				f.reply("reply:aid:claim:" + d.ID)
				f.reply("reply:" + card.Dismiss)
				if f.conversation() != nil || f.Lineup != party || f.Gold != gold || f.count(path.Gift) != count || f.fellowGift(d.ID) != path.Gift {
					t.Fatal("visit changed progress or paid twice")
				}
			}
		})
	}
}

func TestKeepsakeFromCamp(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			for _, company := range []bool{false, true} {
				f := fresh(t)
				key := "keepsake_" + d.ID
				action := "story:errand:" + d.ID
				if company {
					f = contractParty(t, d.ID)
					action = "story:visit:" + d.ID + ":" + key
				}
				if f.storyAction(action) {
					t.Fatal("travel without a keepsake")
				}
				f.questItem("done:"+detourID(d.ID), 1)
				f.Refill[hollowChest(d.ID)] = 1
				f = reloadOrders(t, f)
				camp := f.frame(false)
				i := slices.IndexFunc(camp.Roster, func(h fieldHero) bool { return h.ID == d.ID })
				row := camp.Roster[i].PendingErrand
				if row == nil || row.ID != key || !row.Ready || row.TurnIn != d.Detour.Host || row.Local || (company && row.Action != "") || (!company && row.Action != action) {
					t.Fatalf("company %v, lost return at camp %+v", company, row)
				}
				party := f.Lineup
				f.warp(f.place("market").point)
				if f.storyAction(action) {
					t.Fatal("departed away from camp")
				}
				f.warp(f.rules.Spawn)
				back := pulse(f, fieldCommand{Action: action})
				if back.Guidance != key || back.Pinned != key || back.Roster[i].PendingErrand != nil || len(f.path) > 0 || f.errandID() != d.ID {
					t.Fatalf("company %v, wrong return %q %q %q", company, back.Guidance, back.Pinned, f.errandID())
				}
				if back.Detour == nil || !strings.Contains(back.Detour.Reminder, d.Detour.Hollow.Keepsake.Item) || !strings.Contains(back.Detour.Reminder, d.Detour.Host) {
					t.Fatal("arrival sent the party away from the keepsake owner")
				}
				if company && (f.Lineup != party || f.Visiting != d.ID) || !company && f.soloID() != d.ID {
					t.Fatal("changed journey type")
				}
				host := f.place(stopID(d.ID, 0))
				f.warp(host.point)
				f.visitDetour(host)
				f.reply("reply:detour:" + d.ID + ":return")
				if !f.storyAction("story:leave") || f.frame(false).Roster[i].PendingErrand != nil || f.storyAction(action) {
					t.Fatal("completed return still offered")
				}
			}
		})
	}
}

func TestUnfinishedErrandReturn(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.Progress.XP = f.rules.Levels[len(f.rules.Levels)-1]
			key := detourID(d.ID)
			action := "story:errand:" + d.ID
			if f.storyAction(action) || !f.storyAction("story:"+d.ID) {
				t.Fatal("unexpected first journey")
			}
			f.questItem(key, 1)
			if !f.storyAction("story:leave") {
				t.Fatal("cannot leave")
			}
			f = reloadOrders(t, f)
			camp := f.frame(false)
			i := slices.IndexFunc(camp.Roster, func(h fieldHero) bool { return h.ID == d.ID })
			row := camp.Roster[i].PendingErrand
			if row == nil || row.ID != key || row.Action != action || camp.Roster[i].VisitOpen {
				t.Fatal("lost unfinished errand", row)
			}
			f.warp(f.place("market").point)
			if f.storyAction(action) {
				t.Fatal("resumed away from camp")
			}
			f.warp(f.rules.Spawn)
			back := pulse(f, fieldCommand{Action: action})
			if back.Detour == nil || back.Detour.Reminder != d.Detour.Active || back.Pinned != key || f.soloID() != d.ID || back.Roster[i].PendingErrand != nil || f.Chapters[d.ID] != 0 {
				t.Fatal("failed to resume solo errand", back.Pinned, f.soloID())
			}
			j := slices.IndexFunc(back.Quests, func(q journalEntry) bool { return q.ID == key })
			if j < 0 || back.Quests[j].Reward != row.Reward || back.Quests[j].Progress != row.Progress {
				t.Fatal("quest changed after resume", row.Reward)
			}
		})
	}
}

func TestHomelandVisit(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			party, captain := f.Lineup, f.Leader
			home := f.frame(false).Quests[0].ID
			f.journalAction("pin:" + home)
			f.questItem("council:"+d.ID, 1)
			frame := pulse(f, fieldCommand{Action: "story:visit:" + d.ID})
			if frame.Visiting != d.ID || frame.Detour == nil || frame.Legacy == nil || frame.Story.ID != d.ID || f.Home != nil || f.Contract != nil || f.canSwap() {
				t.Fatal("missing services", frame.Story, f.Progress.Message)
			}
			if _, ok := f.siteAction(f.place(d.stepID(0))); ok {
				t.Fatal("chapter act selectable during visit")
			}
			pulse(f, fieldCommand{Action: "pin:" + detourID(d.ID)})
			if f.Marks["track:"+detourID(d.ID)] != 1 {
				t.Fatal("untrackable errand")
			}
			use(t, f, d.stepID(-2))
			card := f.frame(false).Council
			if card == nil || len(card.Replies) != 2 {
				t.Fatal("trainer not available", f.Progress.Message)
			}
			pulse(f, fieldCommand{Action: "reply:" + card.Dismiss})
			pulse(f, fieldCommand{Action: card.Replies[0].ID})
			if f.lesson(d.ID).Name != "" || f.conversation() != nil {
				t.Fatal("learned from a closed trainer")
			}
			reopened := pulse(f, fieldCommand{Action: "use:" + d.stepID(-2)})
			if reopened.Council == nil || len(reopened.Events) == 0 || reopened.Events[0].Kind != "council" {
				t.Fatal("trainer did not reopen", reopened.Events)
			}
			pulse(f, fieldCommand{Action: card.Replies[0].ID})
			if f.lesson(d.ID).Name == "" {
				t.Fatal("lesson did not register")
			}
			use(t, f, "shop_"+d.ID)
			if _, vendor := f.facilities(); vendor != "shop_"+d.ID {
				t.Fatal("merchant unavailable", vendor, f.Progress.Message)
			}
			path := filepath.Join(t.TempDir(), "trip.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			g, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			if g.Visiting != d.ID || g.Marks["track:"+detourID(d.ID)] != 1 {
				t.Fatal("lost visit on reload")
			}
			if g.lesson(d.ID) != f.lesson(d.ID) || g.frame(false).Pinned != detourID(d.ID) {
				t.Fatal("lost local progress")
			}
			c := campaign{t: t, f: g, low: 100}
			c.tick("")
			c.visit(stopID(d.ID, 0))
			offer := g.conversation()
			if g.trail(d).active || offer == nil || offer.Quest != d.Detour.Name || len(offer.Replies) != 1 || offer.Replies[0].ID != "detour:"+d.ID+":accept" {
				t.Fatalf("expected an unaccepted errand on return, got %+v", offer)
			}
			c.turn("reply:" + offer.Replies[0].ID)
			if !g.trail(d).active {
				t.Fatal("could not start errand", g.Progress.Message)
			}
			c.visit(d.stepID(-1))
			key := detourID(d.ID)
			rosterHero := func(v fieldFrame) fieldHero {
				t.Helper()
				i := slices.IndexFunc(v.Roster, func(h fieldHero) bool { return h.ID == d.ID })
				if i < 0 {
					t.Fatal("missing homeland hero", d.ID)
				}
				return v.Roster[i]
			}
			local := func(q journalEntry) bool { return q.ID == key }
			checkCamp := func(v fieldFrame) {
				t.Helper()
				if v.Pinned != home || slices.ContainsFunc(v.Quests, local) {
					t.Fatal("local errand leaked into Vale tracking", v.Pinned)
				}
				hero := rosterHero(v)
				q := hero.PendingErrand
				if q == nil || q.ID != key || q.Action != "" || q.Offer || q.Done || q.Region != hero.Homeland {
					t.Fatalf("incorrect pending errand at camp: %+v", q)
				}
			}
			checkCamp(g.frame(false))
			if g.Visiting != "" || g.Lineup != party || g.Leader != captain || g.Chapters[d.ID] != len(d.Steps) || !g.canSwap() {
				t.Fatal("gate", g.Progress.Message, g.Lineup, party)
			}
			if err := g.save(path); err != nil {
				t.Fatal(err)
			}
			resumed, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			camp := resumed.frame(true)
			checkCamp(camp)
			back := pulse(resumed, fieldCommand{Action: "story:visit:" + d.ID})
			if wanted := rosterHero(camp).PendingErrand.Objective; back.Quests[0].Objective != wanted {
				t.Fatal("objective changed on arrival", wanted, back.Quests[0].Objective)
			}
			if back.Detour == nil || back.Detour.Reminder != d.Detour.Active {
				t.Fatal("missing arrival reminder", back.Detour)
			}
			if back.Visiting != d.ID || back.Pinned != key || resumed.Pinned != home || rosterHero(back).PendingErrand != nil {
				t.Fatal("failed to restore local tracking", back.Visiting, back.Pinned, resumed.Pinned)
			}
			i := slices.IndexFunc(back.Quests, local)
			if i < 0 || back.Quests[i].Offer || back.Quests[i].Done || !back.Quests[i].Local {
				t.Fatal("lost accepted local quest on return", key)
			}
			if !resumed.returnFromVisit() {
				t.Fatal(resumed.Progress.Message)
			}
			delete(resumed.Marks, "track:"+key)
			travel := "story:visit:" + d.ID + ":"
			if wrong := pulse(resumed, fieldCommand{Action: travel + detourID("unknown")}); wrong.Visiting != "" || wrong.Pinned != home {
				t.Fatal("invalid objective moved the company")
			}
			if selected := pulse(resumed, fieldCommand{Action: travel + key}); selected.Visiting != d.ID || selected.Pinned != key || resumed.Pinned != home {
				t.Fatal("travel did not track the requested errand", selected.Message)
			}
		})
	}
}

func TestHomelandVisitReplay(t *testing.T) {
	f := fresh(t)
	f.unlock("alden")
	f.Chapters = map[string]int{"alden": 1}
	if f.storyAction("story:visit:alden") {
		t.Fatal("visit before recruitment story complete")
	}
	f.questItem("completed_origin:alden", 1)
	if !f.storyAction("story:visit:alden") {
		t.Fatal("lost visit on replay", f.Progress.Message)
	}
	f.advanceStory(f.story("alden").stepID(1), false)
	if f.storyAction("story:alden") || f.Chapters["alden"] != 1 {
		t.Fatal("replay resumed during visit")
	}
	f.Foes[0].Chasing = true
	if f.storyAction("story:leave") {
		t.Fatal("escaped combat")
	}
	f.recall()
	if f.Visiting != "" || !f.canSwap() {
		t.Fatal("recall did not end visit")
	}
	if !f.storyAction("story:visit:alden") || !f.storyAction("story:leave") || f.Chapters["alden"] != 1 {
		t.Fatal("lost suspended replay")
	}
}

func TestHomelandVisitLocation(t *testing.T) {
	f := contractParty(t, "alden")
	s := f.expedition
	s.Visiting = "alden"
	if f.validateVisit(&s) == nil {
		t.Fatal("accepted visit outside homeland")
	}
	s.Visiting = "unknown"
	if f.validateVisit(&s) == nil {
		t.Fatal("accepted unknown homeland")
	}
}

func TestSurveyHomecoming(t *testing.T) {
	for _, id := range []string{"kest", "sol"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			d := f.story(id)
			c := campaign{walkQuests: true, t: t, f: f, low: 100}
			c.tick("")
			c.turn("story:" + id)
			c.visit(stopID(id, 0))
			prefix := "reply:detour:" + id + ":"
			c.turn(prefix + "accept")
			for _, n := range []int{1, 3} {
				for range d.Detour.Tasks {
					c.visit(stopID(id, n))
				}
			}
			c.visit(stopID(id, 0))
			if c.v.Council == nil || c.v.Council.Errand == nil || len(c.v.Council.Errand.Choices) == 0 {
				t.Fatal("survey unavailable", c.v.Message)
			}
			c.turn(prefix + "complete:" + c.v.Council.Errand.Choices[0].ID)
			c.turn("story:leave")
			c.mission("story", id)
			for _, other := range []string{"rook", "mira"} {
				if f.Progress.Size < 3 {
					c.mission("story", other)
				}
			}
			c.turn("story:visit:" + id)
			if f.Progress.Size != 3 || c.v.Visiting != id || c.v.Detour == nil || !c.v.Detour.Complete || c.v.Detour.Roost != stopID(id, 2) {
				t.Fatal("lost survey on return", c.v.Visiting, c.v.Detour, f.Lineup, c.v.Message)
			}
			c.approachQuest("use:" + stopID(id, 2))
			path := filepath.Join(t.TempDir(), "homecoming.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			g, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			v := g.frame(false)
			if v.Detour == nil || v.Detour.Roost != stopID(id, 2) || !v.Detour.Complete || g.Lineup != f.Lineup {
				t.Fatal("lost survey after reload", v.Detour)
			}
		})
	}
}
