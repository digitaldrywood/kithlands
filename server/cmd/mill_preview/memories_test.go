package main

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func claimMemory(t *testing.T, f *fieldSession, q questDef, index int) {
	t.Helper()
	if !f.openQuestTopic(q.ID) {
		t.Fatal("missing turn-in", q.ID)
	}
	card := f.conversation()
	for step, signal := range q.Signals {
		if len(card.Replies) != 1 || card.Replies[0].Label != signal.Action || card.Clue != signal.Prompt || len(card.Errand.Choices) != 0 {
			t.Fatal("wrong signal prompt", q.ID, step, card)
		}
		if card.Errand.Status != "active" || card.Errand.Count != step || card.Errand.Goal != len(q.Signals) {
			t.Fatal("wrong signal progress", card.Errand)
		}
		if q.Keepsake != nil && f.questChoice("quest:"+q.ID, q.Keepsake.Affixes[index]) {
			t.Fatal("skipped signal", q.ID)
		}
		action := "reply:" + card.Replies[0].ID
		first := len(f.events)
		f.reply(action)
		f.reply(action)
		if len(f.events) != first+1 || f.events[first].Target != q.NPC || f.events[first].Kind != "chime" || f.events[first].Amount != signal.Beats {
			t.Fatal("wrong bell sequence", f.events[first:])
		}
		card = f.conversation()
	}
	if q.Keepsake == nil {
		f.reply("reply:complete:" + q.ID)
		return
	}
	if len(card.Errand.Choices) != 2 || len(card.Replies) != 2 {
		t.Fatal("missing keepsakes", q.ID)
	}
	serial, gold, xp, count := f.Serial, f.Gold, f.Progress.XP, len(f.Equipment)
	f.reply("reply:complete:" + q.ID)
	f.reply("reply:complete:" + q.ID + ":unknown")
	if f.questAction("quest:"+q.ID) || f.done(q.ID) || serial != f.Serial || gold != f.Gold || xp != f.Progress.XP {
		t.Fatal("paid without choosing", q.ID)
	}
	for i, choice := range card.Errand.Choices {
		if choice.Slot != "charm" || choice.Icon != q.Keepsake.Icon {
			t.Fatal("wrong keepsake artwork", q.ID, choice)
		}
		if choice.Comparison == "" || choice.ID != q.Keepsake.Affixes[i] || card.Replies[i].ID != "complete:"+q.ID+":"+choice.ID {
			t.Fatal("choice mismatch", q.ID, choice)
		}
	}
	f.reply("reply:" + card.Replies[index].ID)
	f.reply("reply:" + card.Replies[1-index].ID)
	if len(f.Equipment) != count+1 || f.Serial != serial+1 || !f.done(q.ID) {
		t.Fatal("expected exactly one reward", q.ID)
	}
	g := f.Equipment[count]
	if paid := f.Recent[0]; paid.GearID != g.ID || paid.GearHeroID != q.Companion || f.PaidQuests[q.ID] != paid {
		t.Fatal("missing keepsake recipient", q.ID, paid)
	}
	selected := card.Errand.Choices[index]
	if selected.Icon != q.Keepsake.Icon || g.Icon != selected.Icon || f.conversation().Errand.Icon != selected.Icon {
		t.Fatal("keepsake icon mismatch", q.ID)
	}
	if g.Name != selected.Name || g.Affix != selected.ID || g.Role != f.hero(q.Companion).Role || !strings.Contains(f.Recent[0].Loot, g.Name) || len(f.conversation().Errand.Choices) != 0 {
		t.Fatal("incorrect keepsake receipt", q.ID, g)
	}
}

func investigateMemory(t *testing.T, f *fieldSession, q questDef) {
	t.Helper()
	site := f.place(q.inspectionSite())
	if f.hostStatus(q) != "active" || f.questAction("quest:"+q.ID) || f.questDirections(q).To != site.ID {
		t.Fatal("stock bypassed investigation", q.ID)
	}
	f.warp(site.point)
	f.Refill[site.ID] = f.Elapsed + 30
	f.Progress.Picked = true
	if opt, ok := f.siteAction(site); !ok || opt.Label != q.Investigate || f.missingGatherTrade(site.ID) != "" {
		t.Fatal("missing investigation at depleted site", q.ID, opt)
	}
	start, count := f.anchor(), f.count(q.Item)
	f.useSite(site.ID)
	f.interact()
	if f.anchor() != start || f.Progress.Message != q.Finding || f.hostStatus(q) != "ready" || f.investigationAt(site.ID) != nil {
		t.Fatal("missing local finding", q.ID, f.Progress.Message, site.ID, start, site.point, f.near(site), f.pending, f.guardedSite(site))
	}
	if f.count(q.Item) != count || f.Refill[site.ID] != f.Elapsed+30 || !f.Progress.Picked {
		t.Fatal("investigation changed stock", q.ID)
	}
}

func TestMemoryTrainingPreview(t *testing.T) {
	f := mentoringParty(t)
	f.awardXP(f.rules.Levels[14])
	f.Chapters = map[string]int{"alden": len(f.story("alden").Steps)}
	f.questItem("pledge:alden:0", 1)
	q := f.memories[0]
	if q.Companion != "alden" || q.Level != 2 || q.XP != 10 {
		t.Fatal("expected the first Vale memory")
	}
	track := f.Masteries["alden"]
	track.Training = f.rules.Levels[9]
	ranks := f.rules.Mastery.Thresholds
	track.XP = ranks[len(ranks)-1] - 6
	f.Masteries["alden"] = track
	f.warp(f.place(q.NPC).point)
	if !f.openQuestTopic(q.ID) {
		t.Fatal("missing memory")
	}
	card := f.conversation()
	if card.Errand.XP != 1 || !strings.Contains(card.Errand.Item, "+2 mastery") {
		t.Fatal(card.Errand)
	}
	var v fieldFrame
	f.questRows(&v)
	for _, row := range v.Quests {
		if row.ID == q.ID && strings.Contains(row.Reward, "+2 mastery") {
			if !f.questAction("quest:accept:" + q.ID) {
				t.Fatal("could not accept memory")
			}
			f.give(q.Item, q.Goal)
			investigateMemory(t, f, q)
			f.warp(f.rules.Spawn)
			brin := f.Masteries["brin"]
			brin.Training = track.Training
			f.Masteries["brin"] = brin
			f.swap("brin")
			away := f.frame(false).AwayBonds
			if len(away) != 1 || away[0].Reward != row.Reward || !strings.Contains(row.Reward, "Alden 4 XP") {
				t.Fatal("wrong training while away", away, row.Reward)
			}
			f.swap("alden")
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:"+q.ID) || f.Recent[0].XP != 1 || f.Recent[0].Training != "Alden 4 XP" || f.Masteries["alden"].Training != track.Training+4 || f.memoryBonus(q, 0) != 0 {
				t.Fatal("actual award differs from the preview", f.Recent)
			}
			return
		}
	}
	t.Fatal("missing journal mastery bonus")
}

func checkReserveStory(t *testing.T, f *fieldSession, id, text string) {
	t.Helper()
	i := slices.IndexFunc(f.memories, func(q questDef) bool { return q.ID == id })
	if i < 0 {
		t.Fatal("missing companion chapter", id)
	}
	hero := f.memories[i].Companion
	slot := slices.Index(f.Lineup[:f.Progress.Size], hero)
	if slot < 0 {
		t.Fatal("companion already in reserve", hero)
	}
	f.Lineup[slot] = ""
	var frame fieldFrame
	f.awayBonds(&frame)
	f.Lineup[slot] = hero
	if !slices.ContainsFunc(frame.AwayBonds, func(row journalEntry) bool {
		return row.ID == id && strings.Contains(row.Description, text)
	}) {
		t.Fatal("reserve journal lost the story", id)
	}
}

func checkDiscovery(t *testing.T, f *fieldSession, id, source, finding string) {
	t.Helper()
	var frame fieldFrame
	f.questRows(&frame)
	hero := f.Lineup[0]
	f.Lineup[0] = ""
	f.awayBonds(&frame)
	f.Lineup[0] = hero
	for _, rows := range [][]journalEntry{frame.Quests, frame.AwayBonds} {
		i := slices.IndexFunc(rows, func(row journalEntry) bool { return row.ID == id })
		if i < 0 || !rows[i].Done {
			t.Fatal("missing completed chapter", id)
		}
		d := rows[i].Discovery
		if finding == "" {
			if d != nil {
				t.Fatal("unearned discovery", id, d)
			}
		} else if d == nil || d.Source != source || d.Finding != finding {
			t.Fatal("lost earned discovery", id, d)
		}
	}
}

func TestCompanionEvidence(t *testing.T) {
	count := 0
	for _, entry := range fresh(t).memories {
		if len(entry.Patrols) == 0 {
			continue
		}
		count++
		t.Run(entry.ID, func(t *testing.T) {
			f := fresh(t)
			hero := entry.Companion
			f.Lineup[0] = hero
			f.Unlocked[hero] = true
			if err := f.loadRoster(&f.fieldRoster, f.Progress.Size); err != nil {
				t.Fatal(err)
			}
			f.Progress.HP[0] = f.member(f.Progress, 0).MaxHP
			f.Chapters = map[string]int{hero: len(f.story(hero).Steps)}
			f.questItem("done:"+memoryID(hero, 0), 1)
			if entry.After != "opening" {
				f.questItem("done:"+entry.After, 1)
			}
			q := f.memoryChapter(entry)
			if q.Evidence == nil {
				t.Fatal("patrol has no clue")
			}
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:accept:" + q.ID) {
				t.Fatal("missing offer")
			}
			f.Lineup[0] = ""
			p := lootPile{}
			f.evidenceDrop(f.foe(q.Patrols[0]), &p)
			if len(p.Items) != 0 {
				t.Fatal("absent companion uncovered evidence")
			}
			f.Lineup[0] = hero
			for i, id := range q.Patrols {
				foe := f.foe(id)
				p := lootPile{point: foe.point, Name: foe.Name}
				f.evidenceDrop(foe, &p)
				if len(p.Items) != 1-i {
					t.Fatal("missing or repeated clue")
				}
				f.drop(p)
				for n := 0; n < (q.Goal+1-i)/2; n++ {
					f.questKill(foe)
				}
			}
			pile := f.sourcePile(q, questSource{Site: evidenceSource})
			if pile == nil || f.questDirections(q).Gold != q.Gold || f.hostStatus(q) != "ready" {
				t.Fatal("evidence must be optional")
			}
			checkMarker := func(want bool) {
				t.Helper()
				var frame fieldFrame
				f.questRows(&frame)
				for _, row := range frame.Quests {
					if row.ID != q.ID {
						continue
					}
					loot := row.OptionalLoot
					if len(q.Leads) == 2 && (!strings.Contains(row.Description, q.Leads[0]) || strings.Contains(row.Description, entry.Description)) {
						t.Fatal("turn-in lost branch or repeated finished objective", row.Description)
					}
					if !row.Ready || row.TurnIn != f.place(q.NPC).Name || (loot != nil) != want || loot != nil && (loot.point != pile.point || loot.ID != pile.ID || loot.Bonus != q.Evidence.Gold || loot.Name != q.Evidence.Name) {
						t.Fatal("incorrect clue or turn-in", row)
					}
					return
				}
				t.Fatal("missing patrol")
			}
			checkMarker(true)
			skipped := reloadOrders(t, f)
			skipped.warp(skipped.place(q.NPC).point)
			base := skipped.Gold
			if !skipped.openQuestTopic(q.ID) {
				t.Fatal("missing turn-in")
			}
			card := skipped.conversation()
			lead := card.Errand.OptionalLoot
			if !strings.Contains(card.Errand.Work, q.Evidence.Name) || strings.Contains(card.Clue, card.Errand.Work) {
				t.Fatal("expected one clue hint in objectives", card)
			}
			if lead == nil || lead.ID != pile.ID || lead.point != pile.point || lead.Bonus != q.Evidence.Gold || q.Keepsake == nil && card.Replies[0].Label != "Finish without clue" || skipped.Gold != base || skipped.done(q.ID) {
				t.Fatal("missing optional clue choice", card)
			}
			claimMemory(t, skipped, q, 0)
			if skipped.conversation().Errand.OptionalLoot != nil || !skipped.done(q.ID) || skipped.Gold != base+q.Gold || skipped.sourcePile(q, questSource{Site: evidenceSource}) != nil || !strings.Contains(skipped.conversation().Clue, q.Coda) {
				t.Fatal("skipping the clue changed the base reward or left stale loot")
			}
			f.warp(pile.point)
			if !slices.Contains(f.takeLoot(pile.ID+":all"), q.Evidence.Name) {
				t.Fatal("missing clue receipt")
			}
			f = reloadOrders(t, f)
			checkMarker(false)
			f.warp(f.place(q.NPC).point)
			gold := f.Gold
			if !f.openQuestTopic(q.ID) || f.conversation().Errand.OptionalLoot != nil || q.Keepsake == nil && f.conversation().Replies[0].Label != "Complete quest" {
				t.Fatal("already collected clue still offered")
			}
			claimMemory(t, f, q, 0)
			if !f.done(q.ID) || f.Gold != gold+q.Gold+q.Evidence.Gold || !strings.Contains(f.conversation().Clue, q.Evidence.Coda) {
				t.Fatal("missing clue payoff", f.Progress.Message)
			}
			for _, next := range f.openBook() {
				if next.After == q.ID {
					if next.AfterEvidence == "" || !strings.Contains(f.questDirections(next).Description, next.AfterEvidence) {
						t.Fatal("missing follow-up", next.ID)
					}
				}
			}
			checkReserveStory(t, f, q.ID, q.Evidence.Coda)
			checkDiscovery(t, f, q.ID, q.Evidence.Name, q.Evidence.Finding)
		})
	}
	if count != 6 {
		t.Fatal("unexpected patrol count", count)
	}
}

func readyFerryLights(t *testing.T) *fieldSession {
	t.Helper()
	f := fresh(t)
	f.unlock("oren")
	f.swap("oren")
	f.Chapters = map[string]int{"oren": len(f.story("oren").Steps)}
	f.questItem("done:bond_oren_0", 1)
	f.questItem("done:bond_oren_2", 1)
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:accept:bond_oren_3") {
		t.Fatal("missing ferry chapter")
	}
	f.give("moss", 4)
	if !f.remoteQuestAction("use:frog_mooring") || f.investigationAt("moss") != nil {
		t.Fatal("wrong ferry directions")
	}
	f.warp(f.place("frog_mooring").point)
	return f
}

func TestFerryLights(t *testing.T) {
	f := reloadOrders(t, readyFerryLights(t))
	v := f.frame(false)
	if v.FerryLights != 4 || v.FerryLit || len(v.Nearby) == 0 || v.Nearby[0].ID != "frog_mooring" {
		t.Fatal("missing launch prompt", v.Nearby)
	}
	use(t, f, "frog_mooring")
	f = reloadOrders(t, f)
	v = f.frame(false)
	if !v.FerryLit || v.FerryLights != 4 || v.BoatsLit || f.investigationAt("frog_mooring") != nil || f.count("moss") != 4 {
		t.Fatal("launch lost or changed the memorial or delivery")
	}
}

func readyRollCall(t *testing.T) *fieldSession {
	t.Helper()
	f := fresh(t)
	f.unlock("brin")
	f.swap("brin")
	f.Chapters = map[string]int{"brin": len(f.story("brin").Steps)}
	f.questItem("done:bond_brin_0", 1)
	f.questItem("done:bond_brin_2", 1)
	f.warp(f.place("shaft").point.add(point{-1, .7}))
	if !f.questAction("quest:accept:bond_brin_3") {
		t.Fatal("missing roll call")
	}
	f.questItem("kill:boss", 1)
	return f
}

func ringRollCall(t *testing.T, f *fieldSession) *fieldSession {
	t.Helper()
	for step, action := range []string{"Ring the miner’s bell", "Sound three beats"} {
		if !f.openQuestTopic("bond_brin_3") {
			t.Fatal("missing bell", step)
		}
		card := f.conversation()
		if len(card.Replies) != 1 || card.Replies[0].Label != action {
			t.Fatal("lost signal after reload", step, card.Replies)
		}
		f.reply("reply:" + card.Replies[0].ID)
		f = reloadOrders(t, f)
	}
	return f
}

func TestRollCallResume(t *testing.T) {
	f := ringRollCall(t, reloadOrders(t, readyRollCall(t)))
	if !f.openQuestTopic("bond_brin_3") || len(f.conversation().Errand.Choices) != 2 {
		t.Fatal("missing reward choices")
	}
	f.reply("reply:complete:bond_brin_3:Oak")
	if !reloadOrders(t, f).done("bond_brin_3") {
		t.Fatal("lost completion")
	}
}

func TestRollCallHistoricalGold(t *testing.T) {
	f := ringRollCall(t, readyRollCall(t))
	const id = "bond_brin_3"
	f.memories = slices.Clone(f.memories)
	i := slices.IndexFunc(f.memories, func(q questDef) bool { return q.ID == id })
	if i < 0 || f.memories[i].Gold <= 32 {
		t.Fatal("missing boss premium")
	}
	f.memories[i].Gold = 32
	if !f.openQuestTopic(id) {
		t.Fatal("missing old reward offer")
	}
	before := f.Gold
	f.reply("reply:complete:" + id + ":Oak")
	g := reloadOrders(t, f)
	if g.Gold != before+32 || g.PaidQuests[id].Gold != 32 || !g.done(id) {
		t.Fatal("reloading a completed quest changed the old reward")
	}
	for _, row := range g.frame(false).Quests {
		if row.ID == id && strings.Contains(row.Reward, "32 gold") {
			return
		}
	}
	t.Fatal("journal lost the old reward")
}

func TestMemoryBranches(t *testing.T) {
	for _, h := range fresh(t).heroes {
		for branch := range 2 {
			t.Run(memoryID(h.ID, branch), func(t *testing.T) {
				f := fresh(t)
				f.Lineup[0] = h.ID
				f.Unlocked[h.ID] = true
				if len(f.openBook()) != len(f.questBook) {
					t.Fatal("premature memory")
				}
				f.Chapters = map[string]int{h.ID: len(f.story(h.ID).Steps)}
				f.questItem("pledge:"+h.ID+":"+string(rune('0'+branch)), 1)
				gift := f.memoryGift(h.ID)
				start := f.count(gift)
				previous := ""
				for _, chapter := range []int{branch, 2, 3} {
					id := memoryID(h.ID, chapter)
					book := f.openBook()
					q := book[len(book)-1]
					if q.ID != id {
						t.Fatal("incorrect branch", id, q.ID)
					}
					if q.Investigate != "" {
						var frame fieldFrame
						f.questRows(&frame)
						n := slices.IndexFunc(frame.Quests, func(row journalEntry) bool { return row.ID == id })
						if n < 0 {
							t.Fatal("missing offer", id)
						}
						row := frame.Quests[n]
						if !row.Offer || !strings.Contains(row.Description, q.Description) || !strings.Contains(row.Description, q.Objective) || !strings.Contains(row.Description, q.Investigate) || !strings.Contains(row.Objective, f.place(q.NPC).Name) {
							t.Fatal("incomplete investigation lead", row)
						}
					}
					work := func() {
						switch {
						case len(q.Patrols) > 0:
							for i := range q.Goal {
								f.questKill(f.foe(q.Patrols[i%2]))
							}
						case q.Event != "":
							f.questItem(q.Event, q.Goal)
						default:
							f.give(q.Item, q.Goal)
						}
					}
					work()
					f.warp(f.place(q.NPC).point)
					if f.progress(q) != 0 || f.questAction("quest:"+id) || !f.openQuestHost(q.NPC) {
						t.Fatal("credited before acceptance or missing host", id)
					}
					f.reply("reply:topic:" + id)
					offer := f.conversation()
					if offer == nil || offer.Selected != id || offer.Errand.Status != "offer" || !strings.Contains(offer.Clue, h.Name) {
						t.Fatal("missing companion offer", id, offer)
					}
					if chapter == 2 && (!strings.Contains(offer.Clue, q.Leads[branch]) || strings.Contains(offer.Clue, q.Leads[1-branch])) {
						t.Fatal("offer lost the completed opening", offer.Clue)
					}
					f.reply("reply:accept:" + id)
					if f.Pinned != id || f.questAction("quest:accept:"+id) {
						t.Fatal("acceptance failed or repeated", id)
					}
					if chapter == 2 {
						checkReserveStory(t, f, id, q.Leads[branch])
					}
					if q.Item != "" {
						if !f.remoteQuestAction("use:" + q.inspectionSite()) {
							t.Fatal("allowed remote inspection", id)
						}
						f.Lineup[0] = ""
						if f.investigationAt(q.inspectionSite()) != nil {
							t.Fatal("could investigate without companion")
						}
						f.Lineup[0] = h.ID
						investigateMemory(t, f, q)
						f.warp(f.place(q.NPC).point)
					}
					if q.Event != "" {
						f.Lineup[0] = ""
						work()
						if f.progress(q) != 0 {
							t.Fatal("credited absent companion")
						}
						f.Lineup[0] = h.ID
						if len(q.Patrols) > 0 {
							f.questItem(q.Event, q.Goal)
							if f.progress(q) != 0 {
								t.Fatal("credited generic kill", id)
							}
						}
						work()
						if len(q.Patrols) > 0 && !strings.HasSuffix(f.Progress.Message, "Return to "+f.place(q.NPC).Name) {
							t.Fatal("missing companion return directions", id, f.Progress.Message)
						}
					}
					var frame fieldFrame
					f.questFrame(&frame)
					// Brin's boss objective also unlocks the Ninth Lock in this frame.
					pos := slices.IndexFunc(frame.Quests, func(e journalEntry) bool { return e.ID == id })
					if pos < 0 {
						t.Fatal("missing memory", id)
					}
					if q.Event == "kill:boss" && !slices.ContainsFunc(frame.Quests, func(e journalEntry) bool { return e.ID == lockQuest }) {
						t.Fatal("boss reward did not open the Ninth Lock")
					}
					row := frame.Quests[pos]
					if q.Keepsake != nil && (row.Prize == nil || !slices.Equal(row.Prize.Affixes, q.Keepsake.Affixes)) {
						t.Fatal("missing journal affix choices", id)
					}
					if q.Keepsake != nil {
						if len(offer.Errand.Choices) != 2 || len(row.Prize.Comparisons) != 2 {
							t.Fatal("missing keepsake comparisons", id)
						}
						for _, choice := range offer.Errand.Choices {
							if choice.Comparison == "" || row.Prize.Comparisons[choice.ID] != choice.Comparison {
								t.Fatal("journal and offer disagree on charm upgrade", id, choice)
							}
						}
					}
					if row.Previous != previous {
						t.Fatal("wrong personal story link", row.ID, row.Previous, previous)
					}
					previous = id
					if row.Action != "quest:"+id || row.Companion != h.ID || !row.Ready {
						t.Fatal("missing claim", row)
					}
					f.Lineup[0] = ""
					if f.questAction(row.Action) {
						t.Fatal("claimed without companion")
					}
					f.Lineup[0] = h.ID
					gold, xp := f.Gold, f.Progress.XP
					expected := f.questNarrative(q)
					expectedXP := f.questXP(q.Level, q.XP)
					claimMemory(t, f, q, branch)
					paid := f.PaidQuests[id]
					if paid.Gold != expected.Gold || paid.XP != expectedXP || f.Gold-gold != paid.Gold || f.Progress.XP-xp != paid.XP {
						t.Fatalf("%s expected %d XP and %d gold, recorded %+v, received %d XP and %d gold", id, expectedXP, expected.Gold, paid, f.Progress.XP-xp, f.Gold-gold)
					}
					if q.Investigate != "" {
						checkDiscovery(t, f, id, f.place(q.inspectionSite()).Name, q.Finding)
					} else if q.Evidence != nil {
						checkDiscovery(t, f, id, "", "")
					}
					card := f.conversation()
					if card == nil || !card.Solved || !strings.Contains(card.Clue, q.Coda) || card.Errand.Item != f.Recent[0].Loot || f.questAction(row.Action) || f.Pinned != "" {
						t.Fatal("claim or duplicate", id)
					}
					if chapter == 3 {
						if !strings.Contains(card.Clue, q.Endings[branch]) || strings.Contains(card.Clue, q.Endings[1-branch]) {
							t.Fatal("ending lost the completed opening", card.Clue)
						}
						checkReserveStory(t, f, id, q.Endings[branch])
						if card.Errand.Slot != "charm" || card.Errand.Icon != q.Keepsake.Icon {
							t.Fatal("missing keepsake artwork on receipt", id)
						}
						if card.Errand.Work != "" || len(card.Replies) != 0 {
							t.Fatal("unexpected follow-up after last chapter")
						}
					} else {
						book := f.openBook()
						next := book[len(book)-1]
						if !strings.Contains(card.Errand.Work, next.Name) || !strings.Contains(card.Errand.Work, f.place(next.NPC).Name) || f.hostStatus(next) != "offer" {
							t.Fatal("missing or auto-accepted follow-up", id, card.Errand.Work)
						}
						start := f.anchor()
						f.reply("reply:track:" + next.ID)
						if f.Pinned != next.ID || f.hostStatus(next) != "offer" || f.conversation() != nil || f.anchor() != start || len(f.path) > 0 {
							t.Fatal("tracking must only pin the next lead", id)
						}
					}
				}
				if f.count(gift) != start+3 || len(f.Equipment) == 0 {
					t.Fatal("gift or gear", gift)
				}
			})
		}
	}
}

func TestKeepsakeJournalComparison(t *testing.T) {
	f := fresh(t)
	f.awardXP(f.rules.Levels[5])
	f.unlock("mira")
	f.Leader = 1
	f.Chapters = map[string]int{"alden": len(f.story("alden").Steps)}
	f.questItem("done:bond_alden_2", 1)
	book := f.openBook()
	q := book[len(book)-1]
	if q.ID != "bond_alden_3" || f.Lineup[f.Leader] == q.Companion {
		t.Fatal("expected a companion finale")
	}
	affix := q.Keepsake.Affixes[0]
	charm := f.keepsakeGear(q, affix)
	charm.OwnerID = q.Companion
	f.Equipment = append(f.Equipment, charm)
	serial := f.Serial
	preview := func() string {
		t.Helper()
		var frame fieldFrame
		f.questRows(&frame)
		for _, row := range frame.Quests {
			if row.ID == q.ID && row.Prize != nil && row.Prize.Wearer == f.hero(q.Companion).Name {
				return row.Prize.Comparisons[affix]
			}
		}
		t.Fatal("missing companion prize")
		return ""
	}
	if change := preview(); change != "No stat change" {
		t.Fatal("identical charm compared against wrong wearer", change)
	}
	f.unlock("brin")
	f.questItem("accepted:"+q.ID, 1)
	f.swap("brin")
	paused := f.frame(false).AwayBonds
	i := slices.IndexFunc(paused, func(row journalEntry) bool { return row.ID == q.ID })
	if i < 0 || paused[i].Prize == nil || paused[i].Prize.Comparisons[affix] != "No stat change" || paused[i].Prize.Wearer != f.hero(q.Companion).Name {
		t.Fatal("lost reserve comparison", paused)
	}
	f.swap("alden")
	active := f.frame(false).Quests
	j := slices.IndexFunc(active, func(row journalEntry) bool { return row.ID == q.ID })
	if j < 0 || paused[i].Reward == "" || paused[i].Reward != active[j].Reward {
		t.Fatal("reward changed on rejoining", paused[i])
	}
	f.Equipment = f.Equipment[:len(f.Equipment)-1]
	if change := preview(); change == "" || change == "No stat change" || serial != f.Serial {
		t.Fatal("stale comparison or consumed a gear roll", change)
	}
}

func TestKeepsakeReceiptBags(t *testing.T) {
	for _, tc := range []struct {
		level               int
		route, full, packed bool
		label               string
	}{
		{1, true, false, false, "Company bag"},
		{5, false, false, false, "Company bag"},
		{5, true, false, false, "Alden’s pack"},
		{5, false, true, false, "Alden’s pack"},
		{5, true, true, true, "Company bag (over capacity)"},
	} {
		f := fresh(t)
		f.Chapters = map[string]int{"alden": len(f.story("alden").Steps)}
		f.questItem("done:bond_alden_2", 1)
		book := f.openBook()
		q := book[len(book)-1]
		f.awardXP(f.rules.Levels[tc.level-1])
		f.RouteLoot = tc.route
		if tc.full {
			for range f.freeSpaces(companyBag) {
				f.Equipment = append(f.Equipment, f.rollItem("", 1))
			}
		}
		if tc.packed {
			old := f.keepsakeGear(q, q.Keepsake.Affixes[0])
			f.Serial++
			old.PackID = "alden"
			f.Equipment = append(f.Equipment, old)
		}
		f.warp(f.place(q.NPC).point)
		if !f.questAction("quest:accept:" + q.ID) {
			t.Fatal("missing finale")
		}
		f.questItem(q.Event, q.Goal)
		claimMemory(t, f, q, 0)
		g := f.Equipment[len(f.Equipment)-1]
		receipt := f.conversation().Errand
		if receipt.GearID != g.ID || receipt.GearBag != tc.label || g.Equipped {
			t.Fatalf("expected %s, got %s in %s", tc.label, receipt.GearID, receipt.GearBag)
		}
	}
}

func benchedKeepsake(t *testing.T) (*fieldSession, questDef) {
	t.Helper()
	f := fresh(t)
	f.Chapters = map[string]int{"alden": len(f.story("alden").Steps)}
	f.questItem("done:bond_alden_2", 1)
	book := f.openBook()
	q := book[len(book)-1]
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("missing finale")
	}
	f.questItem(q.Event, q.Goal)
	claimMemory(t, f, q, 0)
	f.unlock("brin")
	f.warp(f.rules.Spawn)
	f.swap("brin")
	if f.Lineup[0] != "brin" {
		t.Fatal("expected Alden in reserve")
	}
	return f, q
}

func TestKeepsakeRecipientReload(t *testing.T) {
	f, q := benchedKeepsake(t)
	want := f.Recent[0]
	legacy := want
	legacy.GearHeroID = ""
	for _, mode := range []string{"current", "missing hero", "recent only", "archived only"} {
		t.Run(mode, func(t *testing.T) {
			f.Recent = []questPayout{legacy}
			f.PaidQuests[q.ID] = legacy
			switch mode {
			case "current":
				f.Recent[0], f.PaidQuests[q.ID] = want, want
			case "recent only":
				delete(f.PaidQuests, q.ID)
			case "archived only":
				f.Recent = nil
			}
			g := reloadOrders(t, f)
			if g.PaidQuests[q.ID] != want || len(g.Recent) != len(f.Recent) || len(g.Recent) > 0 && g.Recent[0] != want {
				t.Fatal("lost recipient after swap", g.Recent, g.PaidQuests[q.ID])
			}
		})
	}
	f.Recent = []questPayout{legacy, legacy}
	f.Recent[0].GearID = "another-item"
	f.Recent[1].GearHeroID = "brin"
	f.restorePayouts()
	if f.Recent[0].GearHeroID != "" || f.Recent[1].GearHeroID != "brin" {
		t.Fatal("changed unrelated or assigned recipient", f.Recent)
	}
}

func TestKeepsakeDelivery(t *testing.T) {
	f := fresh(t)
	f.Chapters = map[string]int{"alden": len(f.story("alden").Steps)}
	f.questItem("done:bond_alden_2", 1)
	book := f.openBook()
	q := book[len(book)-1]
	if q.ID != "bond_alden_3" {
		t.Fatal("missing finale")
	}
	f.warp(f.place(q.NPC).point)
	if !f.openQuestTopic(q.ID) {
		t.Fatal("missing offer")
	}
	f.reply("reply:accept:" + q.ID)
	f.questItem(q.Event, q.Goal)
	claimMemory(t, f, q, 1)
	earned := f.Equipment[0]
	f.unlock("brin")
	f.awardXP(f.rules.Levels[earned.Minimum-1])
	f.warp(f.place("market").point)
	f.commerce("outfit:brin:mail:" + earned.ID)
	earned.PackID = "brin"
	if f.Equipment[0] != earned {
		t.Fatal("mail changed keepsake", f.Progress.Message)
	}
	base, ok := f.equipmentTemplate(earned)
	if !ok || earned.Icon == base.Icon {
		t.Fatal("expected a distinct keepsake")
	}
	f.Equipment[0].Icon = base.Icon
	path := filepath.Join(t.TempDir(), "keepsake.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Equipment) != 1 || loaded.Equipment[0] != earned || !strings.Contains(loaded.PaidQuests[q.ID].Loot, earned.Name) {
		t.Fatal("lost mailed keepsake or receipt", loaded.Equipment)
	}
}

func TestMemorySurvivesLatePledge(t *testing.T) {
	f := fresh(t)
	d := f.story("alden")
	f.Chapters = map[string]int{d.ID: len(d.Steps)}
	id := memoryID(d.ID, 0)
	f.warp(f.place("farmer").point)
	if !f.openQuestHost("farmer") {
		t.Fatal("missing host")
	}
	f.reply("reply:topic:" + id)
	f.reply("reply:accept:" + id)
	if f.Marks["accepted:"+id] == 0 {
		t.Fatal("opening was not accepted")
	}
	f.give("sage", 1)
	f.warp(f.rules.Spawn)
	if !f.storyAction("story:" + d.ID) {
		t.Fatal("cannot replay")
	}
	f.Chapters[d.ID] = councilVisit
	use(t, f, d.stepID(councilVisit))
	pulse(f, fieldCommand{Action: "reply:pledge:alden:1"})
	if f.Marks["pledge:alden:1"] == 0 || !f.storyAction("story:leave") {
		t.Fatal("could not leave after pledge")
	}
	path := filepath.Join(t.TempDir(), "replay.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	book := g.openBook()
	q := book[len(book)-1]
	if q.ID != id || !g.memoryActive(q) || g.progress(q) != 1 {
		t.Fatal("lost accepted opening after replay", q.ID, g.progress(q))
	}
	g.give("sage", q.Goal-1)
	investigateMemory(t, g, q)
	g.warp(g.place(q.NPC).point)
	if !g.questAction("quest:"+id) || !g.done(id) {
		t.Fatal("cannot finish original opening", g.Progress.Message)
	}
}

func TestMemoryLegacyBranchPriority(t *testing.T) {
	f := fresh(t)
	f.questItem("pledge:alden:1", 1)
	if f.memoryBranch("alden") != 1 {
		t.Fatal("pledge should select an unstarted opening")
	}
	f.questItem("memory:bond_alden_0", 1)
	if f.memoryBranch("alden") != 0 {
		t.Fatal("lost legacy progress without an acceptance flag")
	}
	f.questItem("done:bond_alden_1", 1)
	if f.memoryBranch("alden") != 1 {
		t.Fatal("legacy progress displaced a completed opening")
	}
}

func TestRejoinSplitHunt(t *testing.T) {
	for _, branch := range []int{0, 1} {
		f := fresh(t)
		f.unlock("brin")
		f.Chapters = map[string]int{"brin": len(f.story("brin").Steps)}
		f.questItem("done:"+memoryID("brin", branch), 1)
		id := memoryID("brin", 2)
		f.questItem("accepted:"+id, 1)
		f.questItem("picked:"+id+":"+evidenceSource, 1)
		f.questItem("memory:"+id, 3)
		f.questItem("first:"+id, 3)
		first, second := f.foe("quarry"), f.foe("tomb")
		first.HP, first.Respawn = 0, 40
		second.HP, second.Respawn = 0, 40
		f.warp(f.rules.Spawn)
		f.resumeBond(id + ":alden")
		if first.Respawn != 40 || second.Respawn != f.rules.PatrolRelief {
			t.Errorf("expected relief only at the unfinished camp, got %v and %v", first.Respawn, second.Respawn)
		}
		i := slices.IndexFunc(f.memories, func(q questDef) bool { return q.ID == id })
		q := f.memories[i]
		check := func(rows []journalEntry) {
			t.Helper()
			for _, row := range rows {
				if row.ID == id && strings.Contains(row.Description, q.Leads[branch]) && !strings.Contains(row.Description, q.Leads[1-branch]) && strings.Count(row.Description, q.Evidence.Finding) == 1 {
					return
				}
			}
			t.Error("lost the chosen lead or clue", branch)
		}
		check(f.frame(false).Quests)
		second.Respawn = 40
		patrol := func(id string) *foeState {
			return &f.Foes[slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == id })]
		}
		f = reloadOrders(t, f)
		verify := func() {
			t.Helper()
			if patrol("quarry").Respawn != 40 || patrol("tomb").Respawn != f.rules.PatrolRelief || f.progress(q) != 3 {
				t.Errorf("return lost patrol relief or credit: %v %v %d", patrol("quarry").Respawn, patrol("tomb").Respawn, f.progress(q))
			}
			check(f.frame(false).Quests)
		}
		verify()
		if !f.beginSolo("mira") {
			t.Fatal("cannot leave for another story")
		}
		patrol("tomb").Respawn = 40
		f = reloadOrders(t, f)
		if patrol("tomb").Respawn != 40 {
			t.Fatal("paused hunt changed timers")
		}
		f.endSolo()
		verify()
		f.swap("alden")
		check(f.frame(false).AwayBonds)
	}
}

func TestMemoryReserveHistory(t *testing.T) {
	f := fresh(t)
	f.Chapters = map[string]int{"alden": len(f.story("alden").Steps)}
	f.unlock("brin")
	accept := func(id string) questDef {
		t.Helper()
		for _, q := range f.openBook() {
			if q.ID == id {
				f.warp(f.place(q.NPC).point)
				if !f.questAction("quest:accept:" + id) {
					t.Fatal("cannot accept memory", id)
				}
				return q
			}
		}
		t.Fatal("missing memory", id)
		return questDef{}
	}
	opening := accept("bond_alden_0")
	f.give(opening.Item, opening.Goal)
	investigateMemory(t, f, opening)
	f.warp(f.place(opening.NPC).point)
	if !f.questAction("quest:" + opening.ID) {
		t.Fatal("cannot complete opening")
	}
	paid := f.Recent[0].summary()
	hunt := accept("bond_alden_2")
	f.questKill(f.foe(hunt.Patrols[0]))
	f.warp(f.rules.Spawn)
	f.swap("brin")
	f.questKill(f.foe(hunt.Patrols[1]))
	away := f.frame(false)
	if len(away.AwayBonds) != 2 || away.AwayBonds[0].ID == away.AwayBonds[1].ID || f.progress(hunt) != 1 {
		t.Fatal("unexpected reserve history or inactive credit", away.AwayBonds, f.progress(hunt))
	}
	for _, row := range away.AwayBonds {
		if row.Companion != "alden" || row.Action != "" || row.Ready || row.Offer {
			t.Fatal("actionable reserve entry", row)
		}
		switch row.ID {
		case opening.ID:
			if !row.Done || !strings.Contains(row.Description, opening.Coda) || row.Reward != paid {
				t.Fatal("lost ending or actual payout", row, paid)
			}
		case hunt.ID:
			if row.Done || row.Previous != opening.ID || row.Objective != f.patrolObjective(hunt) || strings.Contains(row.Description, hunt.Coda) {
				t.Fatal("premature ending", row)
			}
		default:
			t.Fatal("unexpected chapter", row)
		}
	}
	f.Pinned = ""
	f.HideObjective = true
	f.resumeBond(hunt.ID + ":rook")
	f.resumeBond(opening.ID + ":brin")
	if f.Lineup[0] != "brin" || f.Pinned != "" {
		t.Fatal("stale swap or paid chapter changed the party")
	}
	back := pulse(f, fieldCommand{Action: "resume-bond:" + hunt.ID + ":brin"})
	if back.Pinned != hunt.ID || f.HideObjective || back.guidance() != hunt.ID {
		t.Fatal("resumed quest not tracked", f.Pinned, back.guidance())
	}
	f = reloadOrders(t, f)
	if f.Pinned != hunt.ID || f.Lineup[0] != "alden" {
		t.Fatal("lost companion or quest after reload")
	}
	if len(back.AwayBonds) != 0 || !slices.ContainsFunc(back.Quests, func(row journalEntry) bool {
		return row.ID == hunt.ID && row.Progress == "1 / 5" && !row.Offer
	}) {
		t.Fatal("missing resumed hunt", back.AwayBonds, f.progress(hunt))
	}
	f.questKill(f.foe(hunt.Patrols[1]))
	if f.progress(hunt) != 2 {
		t.Fatal("hunt did not resume")
	}
}

func TestMemoryResume(t *testing.T) {
	f := fresh(t)
	f.Chapters = map[string]int{"alden": len(f.story("alden").Steps)}
	f.give("sage", 3)
	f.warp(f.place("farmer").point)
	f.questItem("accepted:bond_alden_0", 1)
	if !f.questAction("quest:bond_alden_0") {
		t.Fatal("first claim")
	}
	f.Marks["memory:bond_alden_2"] = 2
	f.journalAction("pin:bond_alden_2")
	path := filepath.Join(t.TempDir(), "mid.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	book := g.openBook()
	if g.progress(book[len(book)-1]) != 2 || g.Pinned != "bond_alden_2" {
		t.Fatal("missing chapter progress")
	}
	q := book[len(book)-1]
	if got := g.focusCredit(g.foe(q.Patrols[1])); got == nil || got.Name != q.Name || got.Count != 1 {
		t.Fatal("missing companion quota", got)
	}
	g.questKill(g.foe(q.Patrols[1]))
	g.questKill(g.foe(q.Patrols[1]))
	if g.progress(q) != 3 || g.hostStatus(q) != "active" {
		t.Fatal("legacy progress lost or quota exceeded")
	}
	g.questKill(g.foe(q.Patrols[0]))
	g.questKill(g.foe(q.Patrols[0]))
	if g.hostStatus(q) != "ready" {
		t.Fatal("could not finish migrated hunt")
	}
}

func TestCommissionSharedSupplies(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.unlock("fenn")
	f.unlock("brin")
	f.Chapters = map[string]int{"fenn": len(f.story("fenn").Steps), "alden": len(f.story("alden").Steps)}
	f.questItem("done:bond_fenn_0", 1)
	f.questItem("accepted:bond_alden_0", 1)
	f.warp(f.rules.Spawn)
	f.swap("brin")
	if slices.Contains(f.Lineup[:f.Progress.Size], "alden") {
		t.Fatal("expected Alden in reserve")
	}
	id := "bond_fenn_2"
	q := f.memories[slices.IndexFunc(f.memories, func(q questDef) bool { return q.ID == id })]
	f.Gold = 10
	f.setCount("sage", 3)
	f.setCount("mint", 2)
	f.warp(f.place(q.NPC).point)
	if !f.openQuestTopic(id) {
		t.Fatal("missing offer")
	}
	f.reply("reply:accept:" + id)
	card := f.conversation()
	if card == nil || !strings.Contains(card.Question, "Water on credit") || !strings.Contains(card.Question, "3 to 2") || strings.Contains(card.Question, q.Name) {
		t.Fatal("missing shared supply warning", card)
	}
	request := "reply:" + card.Replies[0].ID
	f.give("mint", 1)
	f.reply(request)
	f.reply("reply:commission:" + id + ":0")
	if f.Gold != 10 || f.count("sage") != 3 || f.progress(q) != 0 {
		t.Fatal("stale offer spent supplies")
	}
	confirmed := "reply:" + f.conversation().Replies[0].ID
	f.reply(confirmed)
	f.reply(confirmed)
	if f.Gold != 10-q.Commission || f.count("sage") != 2 || f.progress(q) != 1 {
		t.Fatal("expected one reviewed batch")
	}
	f.give("sage", 2)
	safe := f.conversation()
	if safe.Replies[0].ID != "commission:"+id+":1" || strings.Contains(safe.Question, "Water on credit") {
		t.Fatal("warning with enough for both orders", safe)
	}
}

func TestMemoryCommission(t *testing.T) {
	for _, id := range []string{"bond_mira_3", "bond_fenn_2"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			index := slices.IndexFunc(f.memories, func(q questDef) bool { return q.ID == id })
			if index < 0 {
				t.Fatal("missing memory", id)
			}
			q := f.memories[index]
			f.unlock(q.Companion)
			f.openSchool()
			f.Chapters = map[string]int{q.Companion: len(f.story(q.Companion).Steps)}
			f.questItem("done:"+memoryID(q.Companion, 0), 1)
			if q.After != "opening" {
				f.questItem("done:"+q.After, 1)
			}
			r, ok := f.commissionRecipe(q)
			if !ok || q.Commission <= 0 || q.Goal != 2 {
				t.Fatal("missing untrained commission", id)
			}
			visit := func() {
				t.Helper()
				f.warp(f.place(q.NPC).point)
				use(t, f, q.NPC)
				f.reply("reply:topic:" + q.ID)
				if card := f.conversation(); card == nil || card.Selected != id {
					t.Fatal("missing memory at host", id)
				}
			}
			first := "reply:commission:" + id + ":0"
			f.Gold = 100
			visit()
			offer := f.conversation().Errand
			budget := map[string]string{
				"bond_mira_3": "38g left to pay · 32g reward · Net -6g",
				"bond_fenn_2": "26g left to pay · 18g reward · Net -8g",
			}[id]
			if offer == nil || !strings.Contains(offer.Work, budget) {
				t.Fatal("missing full commission cost", offer)
			}
			f.reply(first)
			if f.memoryAccepted(q) || f.Gold != 100 {
				t.Fatal("commission before acceptance")
			}
			f.reply("reply:accept:" + id)
			if c := f.conversation(); c == nil || !strings.Contains(c.Question, r.Ingredients) || !strings.Contains(c.Question, f.place(q.NPC).Name) {
				t.Fatal("missing local commission directions", c)
			}
			f.reply(first)
			if f.Gold != 100 || f.progress(q) != 0 {
				t.Fatal("charged without supplies")
			}
			f.warp(f.place("market").point)
			for item, n := range r.Needs {
				for range n * q.Goal {
					pulse(f, fieldCommand{Action: "buy:" + item})
				}
				if f.count(item) < n*q.Goal {
					t.Fatal("untrained buyer cannot source", item)
				}
			}
			gold := f.Gold
			f.reply(first)
			if f.Gold != gold || f.progress(q) != 0 {
				t.Fatal("remote commission")
			}
			f.warp(f.place("camp").point)
			pulse(f, fieldCommand{Action: "trade:learn:" + r.Profession})
			visit()
			f.reply(first)
			if !f.hasProfession(r.Profession) || f.progress(q) != 0 || f.Gold != gold || f.conversation().Question != q.Objective || strings.Contains(f.conversation().Errand.Work, "left to pay") {
				t.Fatal("trained hero must use the original recipe", f.Progress.Message)
			}
			f.warp(f.place("camp").point)
			pulse(f, fieldCommand{Action: "trade:forget:" + r.Profession})
			visit()
			f.Gold = q.Commission - 1
			f.reply(first)
			if f.progress(q) != 0 || !f.stocked(r) {
				t.Fatal("commission without gold")
			}
			f.Gold = gold
			before := f.count(r.Output)
			practice := f.tradeXP(r.Profession)
			f.reply(first)
			f.reply(first)
			if f.progress(q) != 1 || f.Gold != gold-q.Commission || !f.stocked(r) {
				t.Fatal("expected exactly one paid batch", f.Progress.Message)
			}
			if !strings.HasPrefix(f.questAdvice(q), "Remaining fees · "+strconv.Itoa(q.Commission)+"g\n") {
				t.Fatal("charged for supplies on hand or a completed batch", f.questAdvice(q))
			}
			path := filepath.Join(t.TempDir(), "commission.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			next, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			f = next
			visit()
			if f.progress(q) != 1 {
				t.Fatal("lost paid batch")
			}
			f.reply("reply:commission:" + id + ":1")
			if f.hostStatus(q) != "ready" || f.Gold != gold-q.Commission*q.Goal || f.count(r.Output) != before || f.tradeXP(r.Profession) != practice || f.Marks[q.Event] != 0 || f.done(q.ID) {
				t.Fatal("commission leaked crafting, rewards or trade credit", f.Progress.Message)
			}
			for item := range r.Needs {
				if f.count(item) != 0 {
					t.Fatal("leftover supplies", item, f.count(item))
				}
			}
			claimMemory(t, f, q, 0)
			if !f.done(id) {
				t.Fatal("explicit turn-in failed")
			}
		})
	}
}

func TestMemoryDeliverySalvage(t *testing.T) {
	for _, id := range []string{"bond_alden_0", "bond_rook_1", "bond_brin_1", "bond_kest_1", "bond_rook_2", "bond_mira_1", "bond_brin_0", "bond_fenn_0", "bond_fenn_1", "bond_vara_1", "bond_vara_2", "bond_oren_0", "bond_oren_1", "bond_oren_3", "bond_sol_1", "bond_sol_2"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			index := slices.IndexFunc(f.memories, func(q questDef) bool { return q.ID == id })
			if index < 0 {
				t.Fatal("missing memory")
			}
			q := f.memories[index]
			f.unlock(q.Companion)
			f.swap(q.Companion)
			f.Chapters = map[string]int{q.Companion: len(f.story(q.Companion).Steps)}
			if id == memoryID(q.Companion, 1) {
				f.questItem("pledge:"+q.Companion+":1", 1)
			}
			if q.After != "" {
				f.questItem("done:"+memoryID(q.Companion, 0), 1)
				if q.After != "opening" {
					f.questItem("done:"+q.After, 1)
				}
			}
			if len(q.Salvage) == 0 || f.questDirections(q).To != q.To {
				t.Fatal("missing hunt or lost original gathering directions")
			}
			f.warp(f.place(q.NPC).point)
			checkEmpty := func(e *foeState) {
				t.Helper()
				var p lootPile
				f.salvageQuest(e, &p)
				if len(p.Items) != 0 {
					t.Fatal("unexpected delivery", p.Items)
				}
			}
			e := f.foe(q.Salvage[0])
			f.openSchool()
			checkEmpty(e)
			if !f.questAction("quest:accept:"+id) || f.questDirections(q).To != q.SearchArea {
				t.Fatal("missing untrained directions", f.Progress.Message)
			}
			studies := f.Studies
			f.Studies = nil
			checkEmpty(e)
			f.Studies = studies
			checkEmpty(f.foe("bank"))
			away := *e
			away.point = f.place("camp").point
			checkEmpty(&away)
			party := f.Lineup
			clear(f.Lineup[:])
			checkEmpty(e)
			f.Lineup = party
			for _, patrol := range q.Salvage {
				foe := f.foe(patrol)
				var p lootPile
				credit := f.focusCredit(foe)
				if credit == nil || credit.Count != 0 || credit.Goal != q.Goal || credit.Name != "Loot · "+f.material(q.Item).Name {
					t.Fatal("incorrect companion item preview", credit)
				}
				f.salvageQuest(foe, &p)
				if foe.Level < q.Level-1 || foe.Level > q.Level+1 || len(p.Items) != 1 || p.Items[0].Delivery != q.ID || p.Items[0].Value != 0 {
					t.Fatal("invalid local salvage", patrol, p.Items)
				}
			}
			f.AutoLoot = false
			f.warp(e.point)
			f.hit(e, 0, e.HP+100, "attack")
			if f.progress(q) != 0 || !strings.Contains(f.questDirections(q).Objective, "Loot "+f.material(q.Item).Name+" from") {
				t.Fatal("missing pickup directions", f.questDirections(q))
			}
			checkEmpty(e)
			if id == "bond_rook_2" {
				path := filepath.Join(t.TempDir(), "delivery.json")
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				reloaded, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				f = reloaded
				checkEmpty(e)
			}
			pile := f.salvageLoot(q)
			if pile == nil || pile.ID != e.LootID {
				t.Fatal("missing companion drop")
			}
			checkPickupMarker(t, f, id, pile, "")
			f.warp(f.place("brine_back").point)
			checkPickupMarker(t, f, id, nil, "use:brine_back")
			f.warp(pile.point)
			checkPickupMarker(t, f, id, pile, "")
			f.takeLoot(pile.ID + ":" + q.Item)
			next := q.SearchArea
			if q.Goal == 1 {
				next = q.NPC
			}
			checkPickupMarker(t, f, id, nil, "use:"+next)
			if f.progress(q) != 1 || f.count(q.Item) != 0 || f.salvageLoot(q) != nil {
				t.Fatal("pickup did not credit only this delivery", f.progress(q), f.count(q.Item))
			}
			if q.Goal > 2 {
				f.give(q.Item, 1)
			}
			f.AutoLoot = true
			for i := f.progress(q); i < q.Goal; i++ {
				p := lootPile{point: e.point}
				f.salvageQuest(e, &p)
				drop := f.drop(p)
				if drop == "" || f.progress(q) != i {
					t.Fatal("unclaimed loot advanced the order")
				}
				f.takeLoot(drop + ":all")
				if f.progress(q) != i+1 {
					t.Fatal("selected pile did not advance the order")
				}
			}
			checkEmpty(e)
			if q.Investigate != "" {
				investigateMemory(t, f, q)
			}
			if f.hostStatus(q) != "ready" || f.questAction("quest:"+id) {
				t.Fatal("expected local turn-in")
			}
			f.warp(f.place(q.NPC).point)
			claimMemory(t, f, q, 1)
			if !f.done(id) || f.questAction("quest:"+id) || f.count(q.Item) != 0 {
				t.Fatal("incorrect hand-in", f.Progress.Message)
			}
			checkEmpty(e)
		})
	}
}
