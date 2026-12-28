package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
)

func TestPatrolCampChoice(t *testing.T) {
	f := fresh(t)
	q := f.questBook[slices.IndexFunc(f.questBook, func(q questDef) bool { return q.ID == "mine" })]
	f.questItem("done:"+q.After, 1)
	f.awardXP(f.rules.Levels[3])
	f.warp(f.place(q.NPC).point)
	f.questAction("quest:accept:mine")
	f.warp(f.place("camp").point)
	at := f.anchor()
	options := f.patrolChoices(q)
	if len(options) != 2 {
		t.Fatal(options)
	}
	action := options[1].ID
	v := pulse(f, fieldCommand{Action: action})
	if f.Pinned != q.ID || f.patrolDestination(q).ID != q.Alternate || len(v.Path) != 0 || f.anchor() != at || f.progress(q) != 0 {
		t.Fatal(f.Pinned, f.patrolDestination(q).ID, v.Path, f.anchor(), f.progress(q))
	}
	f = reloadOrders(t, f)
	options = f.patrolChoices(q)
	if len(options) != 3 || options[1].ID != "" || f.patrolDestination(q).ID != q.Alternate {
		t.Fatal(options)
	}
	pulse(f, fieldCommand{Action: options[2].ID})
	if len(f.patrolChoices(q)) != 2 || f.Marks["camp:mine"] != 0 {
		t.Fatal("failed to resume suggested route")
	}
	pulse(f, fieldCommand{Action: action})
	for i := 0; i < q.Goal/2; i++ {
		f.questKill(f.foe(q.Patrols[1]))
	}
	pulse(f, fieldCommand{Action: action})
	if len(f.patrolChoices(q)) != 0 || f.Marks["camp:mine"] != 0 || f.patrolDestination(q).ID != q.To {
		t.Fatal("finished camp still selectable", f.patrolChoices(q))
	}
}

func TestPatrolCampWaits(t *testing.T) {
	f := fresh(t)
	q := f.questBook[slices.IndexFunc(f.questBook, func(q questDef) bool { return q.ID == "mine" })]
	f.questItem("done:"+q.After, 1)
	f.warp(f.place(q.NPC).point)
	at := f.anchor()
	first, second := f.foe(q.Patrols[0]), f.foe(q.Patrols[1])
	first.HP, first.Respawn = 0, 17
	second.HP, second.Respawn = 0, 2.1
	if strings.Contains(f.patrolObjective(q), "Back in") || !f.questAction("quest:accept:"+q.ID) {
		t.Fatal("incorrect offer", f.patrolObjective(q))
	}
	choices := f.patrolChoices(q)
	wait := fmt.Sprintf("Back in %ds", int(math.Ceil(f.rules.PatrolRelief)))
	if len(choices) != 2 || !strings.HasSuffix(choices[0].Label, wait) || !strings.HasSuffix(choices[1].Label, "Back in 3s") {
		t.Fatal(choices)
	}
	f.trackPatrol(choices[1].ID)
	second.HP = second.MaxHP
	lines := f.patrolLines(q)
	if !strings.HasSuffix(lines[0], wait) || strings.Contains(lines[1], "Back in") || f.anchor() != at || f.patrolDestination(q).ID != q.Alternate {
		t.Fatal("live camp or manual directions changed", lines)
	}
	f.Marks["patrol:"+q.ID], f.Marks["first:"+q.ID] = 2, 2
	if strings.Contains(f.patrolObjective(q), "Back in") {
		t.Fatal("countdown on completed camp")
	}
}

func TestPatrolLiveAlternative(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		f := fresh(t)
		q := f.questBook[slices.IndexFunc(f.questBook, func(q questDef) bool { return q.ID == "mine" })]
		f.questItem("done:"+q.After, 1)
		f.questItem("accepted:"+q.ID, 1)
		f.awardXP(f.rules.Levels[3])
		a, b := f.place(q.To), f.place(q.Alternate)
		local, other := f.foe(q.Patrols[0]), f.foe(q.Patrols[1])
		if reverse {
			a, b = b, a
			local, other = other, local
		}
		f.warp(a.point)
		f.hit(local, 0, local.HP+100, "attack")
		if got := f.patrolDestination(q); got.ID != b.ID || f.anchor() != a.point {
			t.Fatal("expected directions to live camp without travel", got.ID, b.ID, f.anchor(), local.Respawn)
		}
		if !reverse {
			f.Progress.XP = f.rules.Levels[2]
			if f.activeLevel() != 3 || f.patrolDestination(q).ID != a.ID {
				t.Fatal("sent a level three hero to Quarry road")
			}
			f.Progress.XP = f.rules.Levels[3]
		}
		other.Returning = true
		if f.patrolDestination(q).ID != a.ID {
			t.Fatal("directed to unavailable patrol")
		}
		other.Returning = false
		local.Respawn = 1
		if f.patrolDestination(q).ID != a.ID || !strings.Contains(f.patrolHint(q, a), "returns in 1s") {
			t.Fatal("ignored imminent reinforcement")
		}
	}
}

func TestPatrolLevelDirections(t *testing.T) {
	f := fresh(t)
	count := 0
	for _, q := range slices.Concat(f.questBook, f.memories) {
		if len(q.Patrols) == 0 {
			continue
		}
		count++
		levels := f.patrolLevels(q)
		for i, id := range q.Patrols {
			e := f.foe(id)
			if e == nil || e.Level != levels[i] || levels[i] < 1 {
				t.Fatal(q.ID, id, levels)
			}
			hp := e.HP
			e.HP = 0
			if f.patrolLevels(q) != levels {
				t.Fatal("lost the fixed level during respawn", q.ID)
			}
			e.HP = hp
		}
	}
	if count != 14 {
		t.Fatal("missing patrols", count)
	}
	for _, id := range []string{"watch", "waterline"} {
		f := fresh(t)
		q := f.questBook[slices.IndexFunc(f.questBook, func(q questDef) bool { return q.ID == id })]
		f.questItem("done:"+q.After, 1)
		f.warp(f.place(q.NPC).point)
		if !f.questAction("quest:accept:" + id) {
			t.Fatal(id)
		}
		low, high := f.place(q.To), f.place(q.Alternate)
		if id == "waterline" {
			low, high = high, low
		}
		f.warp(high.point)
		if f.patrolDestination(q).ID != low.ID {
			t.Fatal("recommended higher patrol", id)
		}
		f = reloadOrders(t, f)
		if f.patrolDestination(q).ID != low.ID {
			t.Fatal("lost guidance after reload", id)
		}
		f.awardXP(f.rules.Levels[1])
		if f.patrolDestination(q).ID != high.ID {
			t.Fatal("did not resume nearest patrol at level two", id)
		}
	}
}

func TestApproachPractice(t *testing.T) {
	f := fresh(t)
	for host, last := range map[string]string{"hermit": "watch", "shaft": "drovers"} {
		npc := f.place(host)
		f.warp(f.rules.Spawn)
		road := f.world.Approaches[host]
		if len(road.Practice) == 0 || road.Practice[len(road.Practice)-1] != last {
			t.Fatal("missing practice route", host)
		}
		for _, id := range road.Practice {
			index := slices.IndexFunc(f.questBook, func(q questDef) bool { return q.ID == id })
			if index < 0 || !strings.Contains(f.approachAdvice(npc), f.questBook[index].Name) {
				t.Fatal("wrong practice quest", id, f.approachAdvice(npc))
			}
			f.questItem("accepted:"+id, 1)
			if !strings.Contains(f.approachAdvice(npc), "Finish") {
				t.Fatal("suggested restarting an accepted quest", id)
			}
			f.questItem("done:"+id, 1)
		}
		f.warp(npc.point)
		if f.approachAdvice(npc) != "" {
			t.Fatal("already at the destination")
		}
		for _, id := range road.Practice {
			delete(f.Marks, "accepted:"+id)
			delete(f.Marks, "done:"+id)
		}
	}
}

func TestInvestigationAdvice(t *testing.T) {
	f := fresh(t)
	for _, q := range f.memories {
		if q.ID != memoryID("rook", 1) {
			continue
		}
		guard := f.foe("quarry")
		f.Progress.Size = 1
		if guard == nil || q.Level != guard.Level || guard.Name == "" || q.guardName != guard.Name || !strings.Contains(f.questAdvice(q), guard.Name) || !strings.Contains(f.questAdvice(q), q.Landmark) {
			t.Fatal("missing quarry danger", f.questAdvice(q))
		}
		f.Progress.Size = 2
		if f.questAdvice(q) != "" {
			t.Fatal("party still asked to recruit")
		}
		f.Progress.Size = 1
		f.questItem("accepted:"+q.ID, 1)
		f.questItem("investigate:"+q.ID, 2)
		if f.questAdvice(q) != "" {
			t.Fatal("warning persisted after investigation")
		}
		return
	}
	t.Fatal("missing Rook pledge")
}

func TestTrackedSpeakerByForge(t *testing.T) {
	f := fresh(t)
	at := point{-25.645, -3.775}
	f.warp(at)
	check := func(want string) {
		t.Helper()
		v := f.frame(false)
		if len(v.Nearby) < 2 || v.Nearby[0].ID != want || !slices.ContainsFunc(v.Nearby, func(o fieldOption) bool {
			return o.ID == "smith"
		}) {
			t.Fatalf("expected %s first with forge still available, got %v", want, v.Nearby)
		}
	}
	check("smith")
	f.Pinned = "letter"
	check("warden")
	f.HideObjective = true
	check("smith")
	f.HideObjective = false
	offer := pulse(f, fieldCommand{Action: "use:warden"})
	if offer.Council == nil || offer.Council.Selected != "letter" || f.anchor() != at || len(f.path) != 0 || f.Marks["accepted:letter"] != 0 {
		t.Fatal("talking must only open the offer", offer.Council)
	}
	if !f.questAction("quest:accept:letter") {
		t.Fatal("could not accept at conversation distance")
	}
	check("smith")
	f.questKill(f.foe("bank"))
	f.questKill(f.foe("barley"))
	check("warden")
	ready := pulse(f, fieldCommand{Action: "use:warden"})
	if ready.Council == nil || ready.Council.Errand.Status != "ready" || f.done("letter") || f.anchor() != at {
		t.Fatal("talking must only open the reward preview")
	}
	f.warp(f.place("warden").add(point{0, 3.6}))
	if !f.remoteQuestAction("use:warden") || f.questAction("quest:letter") {
		t.Fatal("remote conversation")
	}
}

func TestConversationReach(t *testing.T) {
	f := fresh(t)
	at := f.anchor()
	for _, id := range []string{"warden", "smith", "mint", "origin_alden_0", "detour_alden_0", "origin_brin_0"} {
		site := f.place(id)
		site.point = at.add(point{3.5, 0})
		f.mesh = makeMesh([]fieldRect{{point: at, W: 12, D: 12}}, nil)
		talk := id == "warden" || id == "origin_alden_0" || id == "detour_alden_0"
		if site.ID == "" || f.near(site) != talk {
			t.Fatalf("incorrect range for %s", id)
		}
		f.mesh = makeMesh([]fieldRect{{point: at, W: 12, D: 12}}, []fieldRect{{point: at.add(point{2, 0}), W: .5, D: 5}})
		if f.near(site) {
			t.Fatalf("could interact through wall at %s", id)
		}
	}
}

func TestCampaignOfferPriority(t *testing.T) {
	for _, tc := range []struct {
		level     int
		pin, want string
	}{
		{2, "", "letter"},
		{3, "", "letter"},
		{4, "", "soup"},
		{2, "soup", "soup"},
	} {
		f := fresh(t)
		f.awardXP(f.rules.Levels[tc.level-1])
		f.Pinned = tc.pin
		f.warp(f.place("warden").point)
		card := pulse(f, fieldCommand{Action: "use:warden"}).Council
		if card == nil || card.Selected != tc.want || card.Errand.Status != "offer" {
			t.Fatalf("level %d pin %q expected %s, got %+v", tc.level, tc.pin, tc.want, card)
		}
	}
}

func TestQuestTopicPriority(t *testing.T) {
	for _, tc := range []struct {
		name          string
		level         int
		pin           string
		ready         bool
		first, second string
	}{
		{"starting hero", 1, "", false, "nettle", "cache"},
		{"level match", 5, "", false, "cache", "nettle"},
		{"explicit pin", 1, "cache", false, "cache", "nettle"},
		{"turn in before offer", 5, "", true, "nettle", "cache"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fresh(t)
			f.awardXP(f.rules.Levels[tc.level-1])
			if f.activeLevel() != tc.level {
				t.Fatal("wrong starting level", f.activeLevel())
			}
			at := f.place("hermit").point
			f.warp(at)
			status := "offer"
			if tc.ready {
				if !f.questAction("quest:accept:nettle") {
					t.Fatal("cannot prepare turn-in")
				}
				f.harvestSource("moss")
				f.harvestSource("moss_east")
				f.journalAction("pin:auto")
				status = "ready"
			}
			if tc.pin != "" {
				f.journalAction("pin:" + tc.pin)
			}
			card := pulse(f, fieldCommand{Action: "use:hermit"}).Council
			if card == nil || card.Selected != tc.first || card.Errand == nil || card.Errand.Status != status {
				t.Fatalf("expected %s %s, got %+v", tc.first, status, card)
			}
			if len(card.Topics) < 2 || card.Topics[0].ID != tc.first || card.Topics[0].Status != status || card.Topics[1].ID != tc.second || card.Topics[1].Status != "offer" {
				t.Fatalf("expected %s before %s, got %+v", tc.first, tc.second, card.Topics)
			}
			card = pulse(f, fieldCommand{Action: "reply:topic:" + tc.second}).Council
			if card == nil || card.Selected != tc.second || card.Errand == nil || card.Errand.Status != "offer" {
				t.Fatalf("manual topic did not override %s: %+v", tc.first, card)
			}
			if f.Pinned != tc.pin || f.Marks["accepted:"+tc.second] != 0 || f.done(tc.first) || f.anchor() != at || len(f.path) != 0 || f.pending != "" {
				t.Fatal("preview changed tracking, progress or movement")
			}
		})
	}
}

func TestNoSelectedHealerAdvice(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	for _, h := range f.heroes[2:] {
		if h.Role != f.heroes[2].Role {
			continue
		}
		for _, c := range h.Classes {
			if c.Role != h.Role {
				f.changeClass(h.ID + ":" + c.ID)
				break
			}
		}
	}
	h := f.heroes[2]
	if hint := f.recruitmentHint(); f.frame(false).RecruitPick != h.ID || !strings.Contains(hint, h.Name+" to "+h.Title) || !strings.Contains(hint, "finish") {
		t.Fatal(hint)
	}
	f.unlock(h.ID)
	if hint := f.recruitmentHint(); !strings.Contains(hint, h.Name+" to "+h.Title) || !strings.Contains(hint, "Join party") {
		t.Fatal(hint)
	}
}

func TestReserveClassForVacancy(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("kest")
	for _, change := range []string{"mira:chain", "fenn:frost", "oren:cleave"} {
		f.changeClass(change)
	}
	f = reloadOrders(t, f)
	v := f.frame(false)
	if v.RecruitPick != "kest" || v.RecruitClass != "bloom" || !strings.Contains(f.recruitmentHint(), "Kest to Fen Druid") {
		t.Fatal(v.RecruitPick, v.RecruitClass, f.recruitmentHint())
	}
	if f.hero("kest").Role != f.hero("rook").Role || f.Progress.Size != 2 {
		t.Fatal("recommendation changed the company")
	}
	v = pulse(f, fieldCommand{Action: "class:" + v.RecruitPick + ":" + v.RecruitClass})
	if v.RecruitPick != "kest" || v.RecruitClass != "" || len(v.Party) != 2 {
		t.Fatal("class choice should leave Join party available")
	}
	v = pulse(f, fieldCommand{Action: "swap:" + v.RecruitPick})
	if len(v.Party) != 3 || v.Party[2].HeroID != "kest" || v.RecruitPick != "" || v.RecruitClass != "" {
		t.Fatal("expected Kest in the third slot")
	}
}

func TestPausedRecruitAdvice(t *testing.T) {
	f := fresh(t)
	for i, id := range []string{"rook", "mira"} {
		if !f.storyAction("story:" + id) {
			t.Fatal(id)
		}
		f.Chapters[id] = i + 1
		if !f.storyAction("story:leave") {
			t.Fatal("leave", id)
		}
	}
	f = reloadOrders(t, f)
	if v := f.frame(false); v.RecruitPick != "mira" || !strings.Contains(f.recruitmentHint(), "Resume story") {
		t.Fatal("lost furthest saved recruit", v.RecruitPick, f.recruitmentHint())
	}
	if !f.storyAction("story:mira") {
		t.Fatal("resume")
	}
	f = reloadOrders(t, f)
	v := f.frame(false)
	if v.RecruitPick != "" || len(v.Party) != 1 || v.Party[0].HeroID != "mira" || f.Chapters["mira"] != 2 {
		t.Fatal("wrong solo party or story step")
	}
	for _, hero := range v.Roster {
		if hero.AtCamp != (hero.ID == "alden") {
			t.Fatal("incorrect home party", hero.ID, hero.AtCamp)
		}
	}
	if !strings.Contains(f.homecomingCard(f.story("mira")).Errand.Work, "active party") {
		t.Fatal("healer should join")
	}
	f.storyAction("story:leave")
	f.unlock("kest")
	v = f.frame(false)
	if v.RecruitPick != "mira" {
		t.Fatal("suggested an occupied role", v.RecruitPick)
	}
	for _, hero := range v.Roster {
		if hero.AtCamp {
			t.Fatal("stale home party after return", hero.ID)
		}
	}
	f.unlock("rook")
	f.swap("rook")
	f.changeClass("kest:bloom")
	if f.frame(false).RecruitPick != "kest" {
		t.Fatal("ready reserve should take precedence", f.recruitmentHint())
	}
}

func TestReserveAlongsideStory(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("kest")
	f = reloadOrders(t, f)
	check := func(want string) {
		t.Helper()
		v := f.frame(false)
		for _, h := range v.Roster {
			if h.ID == "kest" {
				if h.OpenClass != want {
					t.Fatal("wrong reserve option", h.OpenClass, want)
				}
			} else if h.OpenClass != "" {
				t.Fatal("unexpected suggestion", h.ID)
			}
		}
	}
	check("bloom")
	if v := f.frame(false); v.RecruitPick != "mira" || v.RecruitClass != "" || !strings.Contains(f.recruitmentHint(), "Kest can fill Healer as Fen Druid") {
		t.Fatal("lost recruitment options", f.recruitmentHint())
	}
	f.warp(f.place("shaft").point)
	check("")
	f.warp(f.rules.Spawn)
	check("bloom")
	f.changeClass("kest:bloom")
	check("")
	if f.Progress.Size != 2 || f.frame(false).RecruitPick != "kest" {
		t.Fatal("class selection changed the party")
	}
	f.swap("kest")
	check("")
	if f.Progress.Size != 3 || f.Lineup[striker] != "rook" || f.Lineup[healer] != "kest" {
		t.Fatal("reserve displaced a member", f.Lineup)
	}
}

func TestReserveBossAdvice(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("kest")
	if f.Progress.Size != 2 || f.frame(false).RecruitPick != "mira" || !strings.Contains(f.recruitmentHint(), "Mira") {
		t.Fatal("expected a story for the open healer slot", f.recruitmentHint())
	}
	reserve := f.hero("kest")
	for _, c := range reserve.Classes {
		if c.Role != f.heroes[2].Role {
			continue
		}
		f.changeClass(reserve.ID + ":" + c.ID)
		f = reloadOrders(t, f)
		hint := f.recruitmentHint()
		if f.frame(false).RecruitPick != reserve.ID || !strings.Contains(hint, reserve.Name) || !strings.Contains(hint, "Join party") || strings.Contains(hint, "story") {
			t.Fatal("expected a ready reserve", hint)
		}
		f.swap(reserve.ID)
		if f.Progress.Size != 3 || f.frame(false).RecruitPick != "" || f.recruitmentHint() != "" {
			t.Fatal("reserve did not fill the role", f.recruitmentHint())
		}
		return
	}
	t.Fatal("missing healer path")
}

func TestBossQuestAdvice(t *testing.T) {
	for _, id := range []string{"queen", "vesper"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			index := slices.IndexFunc(f.questBook, func(q questDef) bool { return q.ID == id })
			if index < 0 {
				t.Fatal("missing quest", id)
			}
			q := f.questBook[index]
			f.questItem("done:"+q.After, 1)
			f.warp(f.place(q.NPC).point)
			if !f.openQuestTopic(id) {
				t.Fatal("missing boss offer")
			}
			check := func(status, want string) {
				t.Helper()
				card := f.hostCard()
				if card == nil || card.Selected != id || card.Errand.Status != status || !strings.Contains(card.Errand.Work, want) {
					t.Fatalf("expected %s with %q, got %+v", status, want, card)
				}
				var frame fieldFrame
				f.questRows(&frame)
				if !slices.ContainsFunc(frame.Quests, func(r journalEntry) bool {
					return r.ID == id && strings.Contains(r.Description, card.Errand.Work)
				}) {
					t.Fatal("journal and speaker disagree")
				}
			}
			check("offer", "Three heroes recommended")
			if !f.questAction("quest:accept:" + id) {
				t.Fatal("solo acceptance blocked")
			}
			f.unlock("rook")
			check("active", "Missing "+f.heroes[2].Role+".")
			f.unlock("mira")
			check("active", f.rules.Foes[strings.TrimPrefix(q.Event, "kill:")].Cast)
			f.questItem(q.Event, 1)
			if c := f.hostCard(); c == nil || c.Errand.Status != "ready" || c.Errand.Work != "" {
				t.Fatal("boss advice persisted after the kill", c)
			}
		})
	}
}

func watchReceipt(t *testing.T, level int) (*fieldSession, *councilCard) {
	t.Helper()
	f := fresh(t)
	at := f.place("warden").point
	f.warp(at)
	if !f.questAction("quest:accept:letter") {
		t.Fatal("missing letter offer")
	}
	f.questKill(f.foe("barley"))
	f.questKill(f.foe("bank"))
	if !f.questAction("quest:letter") || !f.questAction("quest:accept:watch") {
		t.Fatal("could not start watch")
	}
	f.questKill(f.foe("mill_bat"))
	f.questKill(f.foe("stalker"))
	if level > 2 {
		f.awardXP(f.rules.Levels[level-1] - f.Progress.XP)
	}
	pulse(f, fieldCommand{Action: "use:warden"})
	card := pulse(f, fieldCommand{Action: "reply:complete:watch"}).Council
	if f.activeLevel() != level || !f.done("watch") || card == nil || card.Selected != "watch" || card.Errand == nil || card.Errand.Status != "done" {
		t.Fatalf("expected level %d watch receipt, got level %d and %+v", level, f.activeLevel(), card)
	}
	if len(card.Replies) != 3 {
		t.Fatalf("expected three follow-ups, got %+v", card.Replies)
	}
	return f, card
}

func archivedWatch(t *testing.T) *fieldSession {
	t.Helper()
	f, _ := watchReceipt(t, 2)
	gloves := f.PaidQuests["watch"].GearID
	if gloves == "" || f.Lineup[f.Leader] != "alden" {
		t.Fatal("expected gloves for Alden")
	}
	f.warp(f.rules.Spawn)
	f.unlock("brin")
	f.swap("brin")
	g := reloadOrders(t, f)
	if g.Lineup[g.Leader] != "brin" {
		t.Fatal("expected Brin to lead after reload")
	}
	for _, receipt := range []questPayout{g.PaidQuests["watch"], g.Recent[0]} {
		if receipt.GearID != gloves || receipt.GearHeroID != "alden" {
			t.Fatalf("watch gloves lost their original recipient after handoff: %+v", receipt)
		}
	}
	for range 8 {
		g.receipt("Supply run", 1, 0, "", "")
	}
	return reloadOrders(t, g)
}

func TestWatchRewardAfterHandoff(t *testing.T) {
	g := archivedWatch(t)
	gloves := g.PaidQuests["watch"].GearID
	frame := g.frame(false)
	if len(frame.Recent) != 8 || slices.ContainsFunc(frame.Recent, func(r questPayout) bool { return r.GearID == gloves }) {
		t.Fatal("expected gloves to age out of recent rewards")
	}
	for _, row := range frame.Quests {
		if row.ID == "watch" && row.Done && row.GearID == gloves && row.GearHeroID == "alden" {
			return
		}
	}
	t.Fatal("completed Watch entry lost Alden's gloves")
}

func watchSupper(t *testing.T, f *fieldSession, ready bool) {
	t.Helper()
	f.questItem("done:letter", 1)
	f.warp(f.place("warden").add(point{-1.62, .73}))
	if !f.questAction("quest:accept:watch") || !f.questAction("quest:accept:soup") {
		t.Fatal("missing watch or supper offer")
	}
	f.questKill(f.foe("mill_bat"))
	if ready {
		f.questKill(f.foe("stalker"))
	}
	f.questItem("craft:broth", 1)
}

func TestStoryThreadStages(t *testing.T) {
	for _, q := range fresh(t).questBook {
		for _, thread := range q.Threads {
			t.Run(q.ID+"/"+thread.Quest, func(t *testing.T) {
				f := fresh(t)
				for _, next := range f.questBook {
					if next.ID != thread.Quest {
						continue
					}
					f.questItem("done:"+next.After, 1)
					check := func(stage int, want string) {
						t.Helper()
						lead, line := f.storyThread([]questThread{thread})
						if lead == nil || lead.ID != next.ID || line != want || f.threadStage(*lead) != stage {
							t.Fatalf("stage %d expected %q, got %q", stage, want, line)
						}
						f.meeting.host = q.NPC
						var card councilCard
						f.offerStoryThread(&card, &errandDetails{}, []questThread{thread})
						action := "track:" + next.ID
						if q.NPC == next.NPC {
							action = "topic:" + next.ID
						}
						if len(card.Replies) != 1 || card.Replies[0].ID != action || !strings.Contains(card.Clue, want) {
							t.Fatal("wrong handoff", card)
						}
					}
					check(threadOffer, thread.Line)
					f.questItem("accepted:"+next.ID, 1)
					check(threadActive, thread.Active)
					switch {
					case len(next.Patrols) > 0:
						f.questItem("patrol:"+next.ID, next.Goal)
					case len(next.Chests) > 0:
						f.questItem("legacy:"+next.ID, next.Goal)
					case next.Item != "":
						f.questItem("delivery:"+next.ID, next.Goal)
					default:
						f.questItem(next.Event, next.Goal)
					}
					check(threadReady, thread.Ready)
					f.questItem("done:"+next.ID, 1)
					if lead, _ := f.storyThread([]questThread{thread}); lead != nil {
						t.Fatal("reopened a completed quest")
					}
					return
				}
				t.Fatal("missing story destination")
			})
		}
	}
}

func TestWatchSupper(t *testing.T) {
	for _, tc := range []struct{ status, line, label string }{
		{"active", "Keep a bowl", "Review progress"},
		{"ready", "Lamps bob", "Review turn-in"},
	} {
		t.Run(tc.status, func(t *testing.T) {
			f := fresh(t)
			watchSupper(t, f, tc.status == "ready")
			pulse(f, fieldCommand{Action: "use:warden"})
			card := pulse(f, fieldCommand{Action: "reply:complete:soup"}).Council
			if card == nil || !card.Solved || !strings.Contains(card.Clue, tc.line) || strings.Contains(card.Clue, "still on the far bank") || len(card.Replies) != 1 || card.Replies[0].Label != tc.label {
				t.Fatalf("wrong watch handoff %+v", card)
			}
			gold, at := f.Gold, f.anchor()
			next := pulse(f, fieldCommand{Action: "reply:" + card.Replies[0].ID}).Council
			if next == nil || next.Selected != "watch" || next.Errand.Status != tc.status || f.Gold != gold || f.done("watch") || f.anchor() != at {
				t.Fatal("review changed progress or failed to open the watch", next)
			}
			if tc.status == "active" {
				f.questKill(f.foe("stalker"))
			}
			f = reloadOrders(t, f)
			if f.questAction("quest:soup") || f.Gold != gold || !f.questAction("quest:watch") || f.questAction("quest:watch") {
				t.Fatal("expected only the watch payout after reload")
			}
			f = reloadOrders(t, f)
			if !slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool {
				return row.ID == "soup" && row.Lead == "mine" && strings.ReplaceAll(row.Description, "\n\n", " ") == card.Clue
			}) {
				t.Fatal("supper account changed after completing watch")
			}
		})
	}
}

func TestSmithRepairDirections(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("shaft").point)
	if !f.questAction("quest:accept:smith") {
		t.Fatal("missing smith offer")
	}
	f.questItem("craft:oreblade", 1)
	f = reloadOrders(t, f)
	v := pulse(f, fieldCommand{Action: "use:shaft"})
	if v.Council == nil || v.Council.Selected != "smith" || v.Council.Errand.Status != "active" {
		t.Fatal("expected active repair", v.Council)
	}
	clue := v.Council.Clue
	if !strings.Contains(clue, "west of the mine") || !strings.Contains(clue, "loose end") || strings.Contains(clue, "3 gold") {
		t.Fatal("unexpected repair instructions", clue)
	}
	if !slices.ContainsFunc(v.Quests, func(row journalEntry) bool {
		return row.ID == "smith" && !row.Ready && row.Description == clue
	}) {
		t.Fatal("journal and dialogue disagree")
	}
}

func TestLeadDirections(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("shaft").point)
	f.meeting.host = "shaft"
	for _, q := range f.questBook {
		if q.ID != "letter" {
			continue
		}
		host := f.place(q.NPC)
		bearing := fmt.Sprintf("%.0f m %s", math.Ceil(f.anchor().dist(host.point)), compassDirection(f.anchor(), host.point))
		for _, status := range []string{"offer", "ready"} {
			line := f.leadDirections(q, status)
			if !strings.Contains(line, host.Name) || !strings.Contains(line, bearing) {
				t.Fatal(status, line)
			}
		}
		f.questItem("accepted:"+q.ID, 1)
		if line := f.leadDirections(q, "active"); strings.Contains(line, bearing) || !strings.Contains(line, f.questDirections(q).Objective) {
			t.Fatal("directed back to host before work was done", line)
		}
		f.warp(host.point)
		if line := f.leadDirections(q, "ready"); strings.Contains(line, " m ") {
			t.Fatal("unneeded travel directions", line)
		}
		return
	}
	t.Fatal("missing letter")
}

func TestSmithStoryThreads(t *testing.T) {
	chain := []string{"letter", "watch", "mine", "bells", "queen"}
	for i, want := range append(slices.Clone(chain), "finished") {
		t.Run(want, func(t *testing.T) {
			f := fresh(t)
			f.Foes = nil
			f.warp(f.place("shaft").point)
			for _, id := range chain[:i] {
				f.questItem("done:"+id, 1)
			}
			if !f.questAction("quest:accept:smith") {
				t.Fatal("missing smith offer")
			}
			f.questItem("craft:oreblade", 1)
			f.warp(f.place("quarry_road").point)
			use(t, f, "quarry_road")
			f.warp(f.place("shaft").point)
			ready := pulse(f, fieldCommand{Action: "use:shaft"}).Council
			smith := f.questLead("smith")
			if ready == nil || ready.Selected != "smith" || smith.ReadyLine == "" || ready.Clue != smith.ReadyLine || smith.Finding == "" || ready.Question != smith.Finding {
				t.Fatal("expected hand-in dialogue", ready)
			}
			card := pulse(f, fieldCommand{Action: "reply:complete:smith"}).Council
			if card == nil || !card.Solved || !f.done("smith") {
				t.Fatal("missing hand-in", card)
			}
			rows := f.frame(false).Quests
			row := slices.IndexFunc(rows, func(row journalEntry) bool { return row.ID == "smith" })
			if row < 0 {
				t.Fatal("missing completed order")
			}
			completed := rows[row]
			if want == "finished" && completed.Lead != "" || want != "finished" && completed.Lead != want {
				t.Fatal("journal lost the next lead", completed)
			}
			if strings.ReplaceAll(completed.Description, "\n\n", " ") != card.Clue {
				t.Fatal("journal lost the clue", completed.Description, card.Clue)
			}
			if want == "finished" {
				if len(card.Replies) != 0 {
					t.Fatal("reopened completed story", card.Replies)
				}
				return
			}
			index := slices.IndexFunc(f.questBook, func(q questDef) bool { return q.ID == want })
			if index < 0 || len(card.Replies) != 1 || !strings.Contains(card.Errand.Work, f.questBook[index].Name) {
				t.Fatal("wrong next quest", card)
			}
			gold := f.Gold
			at := f.anchor()
			next := pulse(f, fieldCommand{Action: "reply:" + card.Replies[0].ID}).Council
			if f.Marks["accepted:"+want] != 0 || f.Gold != gold || f.anchor() != at {
				t.Fatal("asking for a lead should not accept, pay or travel")
			}
			if want == "mine" || want == "bells" {
				if next == nil || next.Selected != want || next.Errand.Status != "offer" {
					t.Fatal("expected local conversation", next)
				}
			} else if next != nil || f.Pinned != want {
				t.Fatal("expected remote quest pin", f.Pinned, next)
			}
			for j, id := range chain[i:] {
				f.questItem("done:"+id, 1)
				f = reloadOrders(t, f)
				lead := ""
				if i+j+1 < len(chain) {
					lead = chain[i+j+1]
				}
				if !slices.ContainsFunc(f.frame(false).Quests, func(q journalEntry) bool {
					return q.ID == "smith" && q.Lead == lead && q.Description == completed.Description
				}) {
					t.Fatalf("after %s, expected Linn's original account and lead %q", id, lead)
				}
			}
		})
	}
}

func TestLegacySmithTurnIn(t *testing.T) {
	f := fresh(t)
	f.questItem("accepted:smith", 1)
	f.questItem("craft:oreblade", 1)
	f = reloadOrders(t, f)
	f.warp(f.place("shaft").point)
	for _, q := range f.questBook {
		if q.ID != "smith" {
			continue
		}
		old := f.questDirections(q)
		if old.ReturnNote != q.LegacyOrder.ReturnNote || old.ReadyLine != q.LegacyOrder.ReadyLine || old.Coda != q.LegacyOrder.Coda || f.investigationAt(q.WorkSite) != nil || !f.questAction("quest:smith") {
			t.Fatal("legacy blade lost its original hand-in")
		}
		return
	}
	t.Fatal("missing smith order")
}

func TestLegacySmithJournal(t *testing.T) {
	f := fresh(t)
	f.questItem("done:smith", 1)
	f.questItem("done:letter", 1)
	f = reloadOrders(t, f)
	for _, row := range f.frame(false).Quests {
		if row.ID != "smith" {
			continue
		}
		smith := f.questBook[slices.IndexFunc(f.questBook, func(q questDef) bool { return q.ID == row.ID })]
		if !row.Done || row.Lead != "watch" || slices.ContainsFunc(smith.Threads, func(thread questThread) bool {
			return strings.Contains(row.Description, thread.Line)
		}) {
			t.Fatalf("legacy entry should retain its lead without inventing a conversation: %+v", row)
		}
		return
	}
	t.Fatal("lost legacy smith order")
}

func TestWatchFollowupPatrols(t *testing.T) {
	for _, level := range []int{2, 3, 4} {
		f, card := watchReceipt(t, level)
		want := map[string]string{
			"track:waterline": "Lv 2 · Tess the Weaver · 42 m northwest",
			"track:mine":      "Lv 4 · Miner Linn · 78 m northeast",
			"track:orchard":   "Lv 6 · Old Tor · 54 m north",
		}
		if level < 4 {
			want["track:mine"] += "\nRoad patrol · Lv 4 Hoist Rigger"
		}
		if level < 3 {
			want["track:orchard"] += "\nRoad patrol · Lv 3 Briar Wolf"
		}
		for _, quest := range f.questBook {
			if quest.After == "watch" {
				if quest.Letter == nil {
					t.Fatal("missing letter", quest.ID)
				}
				want["track:"+quest.ID] += "\n“" + quest.Letter.Request + "”"
			}
		}
		for _, reply := range card.Replies {
			if preview, ok := want[reply.ID]; !ok || reply.Preview != preview {
				t.Errorf("level %d %s preview %q, want %q", level, reply.ID, reply.Preview, preview)
			}
			delete(want, reply.ID)
		}
	}
}

func TestWatchLetters(t *testing.T) {
	f, _ := watchReceipt(t, 2)
	for _, route := range []string{"", "orchard", "waterline", "mine"} {
		if route != "" {
			f.questItem("done:"+route, 1)
		}
		f = reloadOrders(t, f)
		rows := f.frame(false).Quests
		idx := slices.IndexFunc(rows, func(row journalEntry) bool { return row.ID == "watch" && row.Done })
		if idx < 0 {
			t.Fatal("lost watch history")
		}
		text := rows[idx].Description
		for _, q := range f.questBook {
			if q.After != "watch" {
				continue
			}
			if q.Letter == nil || strings.Contains(text, q.Letter.Request) == f.done(q.ID) || strings.Contains(text, q.Letter.Reply) != f.done(q.ID) {
				t.Fatal("incorrect letter after reload", route, q.ID, text)
			}
		}
	}
}

func TestDroverLeads(t *testing.T) {
	for _, tc := range []struct {
		level   int
		rescued bool
		track   string
	}{{3, false, "mine"}, {5, false, "levy"}, {5, true, "levy"}} {
		f := fresh(t)
		f.awardXP(f.rules.Levels[tc.level-1])
		for _, id := range []string{"letter", "watch", "waterline"} {
			f.questItem("done:"+id, 1)
		}
		if tc.rescued {
			f.questItem("done:mine", 1)
		}
		at := f.place("farmer").point
		f.warp(at)
		if !f.questAction("quest:accept:drovers") {
			t.Fatal("missing drovers offer")
		}
		f.questItem("patrol:drovers", 5)
		pulse(f, fieldCommand{Action: "use:farmer"})
		card := pulse(f, fieldCommand{Action: "reply:complete:drovers"}).Council
		want := []string{"mine", "levy"}
		if tc.rescued {
			want = want[1:]
		}
		if card == nil || !card.Solved || len(card.Replies) != len(want) || !strings.Contains(card.Clue, "Linn") {
			t.Fatalf("missing Tess handoff %+v: %+v", tc, card)
		}
		for i, id := range want {
			if card.Replies[i].ID != "track:"+id {
				t.Fatal(tc, card.Replies)
			}
		}
		pulse(f, fieldCommand{Action: "reply:track:" + tc.track})
		if f.Pinned != tc.track || f.anchor() != at || len(f.path) != 0 || f.pending != "" || f.Marks["accepted:mine"] != 0 || f.Marks["accepted:levy"] != 0 {
			t.Fatal("tracking moved the party or accepted an offer", tc, f.Pinned)
		}
		f = reloadOrders(t, f)
		for _, id := range want {
			rows := f.frame(false).Quests
			if !slices.ContainsFunc(rows, func(q journalEntry) bool { return q.ID == "drovers" && q.Lead == id }) {
				t.Fatal("missing lead after reload", tc, id)
			}
			f.questItem("done:"+id, 1)
		}
		f = reloadOrders(t, f)
		if !slices.ContainsFunc(f.frame(false).Quests, func(q journalEntry) bool {
			return q.ID == "drovers" && q.Lead == "" && strings.ReplaceAll(q.Description, "\n\n", " ") == card.Clue
		}) {
			t.Fatal("expected Tess's original account with no remaining lead", tc)
		}
	}
}

func TestPatrolOutcome(t *testing.T) {
	for _, id := range []string{"night_ferry", "mine", "levy"} {
		for _, paired := range []bool{false, true} {
			for _, evidence := range []bool{false, true} {
				if id == "night_ferry" && evidence {
					continue
				}
				t.Run(fmt.Sprintf("%s/paired=%t/evidence=%t", id, paired, evidence), func(t *testing.T) {
					f := marchingTrio(t)
					q := f.questBook[slices.IndexFunc(f.questBook, func(q questDef) bool { return q.ID == id })]
					f.questItem("done:letter", 1)
					if id != "night_ferry" {
						f.questItem("done:night_ferry", 1)
					}
					if id == "levy" {
						f.questItem("done:mine", 1)
					}
					f.warp(f.place(q.NPC).point)
					if !f.questAction("quest:accept:" + id) {
						t.Fatal("failed to accept")
					}
					ready, coda, note, gold := q.ReadyLine, q.Coda, q.ReturnNote, q.Gold
					if paired {
						winPatrolPair(t, f, q.Patrols[0], q.Patrols[1])
						p := q.PairedVictory
						ready, coda, note = p.ReadyLine, p.Coda, p.ReturnNote
					} else {
						for range q.Goal / 2 {
							for _, patrol := range q.Patrols {
								f.questKill(f.foe(patrol))
							}
						}
					}
					if evidence {
						f.questItem("picked:"+id+":"+evidenceSource, 1)
						gold += q.Evidence.Gold
						ready, coda = q.Evidence.Ready, q.Evidence.Coda
						if paired {
							ready, coda = q.PairedVictory.EvidenceReady, q.PairedVictory.EvidenceCoda
						}
					}
					f = reloadOrders(t, f)
					f.warp(f.place(q.NPC).point)
					v := pulse(f, fieldCommand{Action: "talk:" + id})
					if v.Council == nil || !strings.HasPrefix(v.Council.Clue, ready) || v.Council.Errand.Gold != gold {
						t.Fatalf("unexpected return: %+v", v.Council)
					}
					if !evidence && !slices.ContainsFunc(v.Quests, func(r journalEntry) bool { return r.ID == id && strings.HasPrefix(r.Description, note) }) {
						t.Fatal("missing return note", note)
					}
					before := f.Gold
					verb := "complete"
					if !evidence && q.Evidence != nil && q.Evidence.CoachDiscount > 0 {
						pulse(f, fieldCommand{Action: "reply:review_clue:" + id})
						verb = "forfeit"
					}
					card := pulse(f, fieldCommand{Action: "reply:" + verb + ":" + id}).Council
					if card == nil || !strings.HasPrefix(card.Clue, coda) || f.Gold-before != gold {
						t.Fatalf("unexpected receipt: %+v", card)
					}
					f = reloadOrders(t, f)
					if !slices.ContainsFunc(f.frame(false).Quests, func(r journalEntry) bool { return r.ID == id && r.Done && strings.HasPrefix(r.Description, coda) }) {
						t.Fatal("lost outcome after reload", coda)
					}
				})
			}
		}
	}
}

func winPatrolPair(t *testing.T, f *fieldSession, a, b string) {
	t.Helper()
	first, second := f.foe(a), f.foe(b)
	first.Chasing, second.Chasing = true, true
	f.hit(first, tank, first.HP+100, "attack")
	f.hit(second, tank, second.HP+100, "attack")
}

func finishFerryPatrol(t *testing.T, f *fieldSession) {
	t.Helper()
	f.warp(f.place("warden").point)
	if !f.questAction("quest:accept:night_ferry") {
		t.Fatal("missing ferry offer")
	}
	for range 2 {
		f.questKill(f.foe("ravens"))
		f.questKill(f.foe("ferry"))
	}
}

func TestPartyFerryAfterRecruitment(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.warp(f.place("warden").point)
	f.Progress.XP = f.rules.Levels[1]
	for _, id := range f.Lineup {
		f.questItem("completed_origin:"+id, 1)
	}
	if slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool { return row.AlternateQuest != nil }) {
		t.Fatal("party route suggested below level three")
	}
	if f.questAction("quest:accept:night_ferry") {
		t.Fatal("direct entry below level three")
	}
	f.Progress.XP = f.rules.Levels[2]
	f.Pinned = "letter"
	v := pulse(f, fieldCommand{Action: "use:warden"})
	if v.Council == nil || v.Council.Selected != "letter" || !f.questAction("quest:accept:night_ferry") {
		t.Fatal("missing choice between pinned solo and party work")
	}
	f.unlock("brin")
	f.warp(f.rules.Spawn)
	f.swap("brin")
	if f.Lineup[0] != "brin" || f.completedOrigin("brin") {
		t.Fatal("expected a replacement with an unfinished origin")
	}
	f = reloadOrders(t, f)
	for range 2 {
		if !slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool {
			return row.ID == "night_ferry" && !row.Offer && row.Previous == "" && row.AlternateQuest == nil
		}) {
			t.Fatal("direct ferry lost or linked to a later quest")
		}
		f.questItem("done:letter", 1)
	}
}

func TestPartyFerryAlongsideSoloWork(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.XP = f.rules.Levels[2]
	for _, id := range f.Lineup {
		f.questItem("completed_origin:"+id, 1)
	}
	f.warp(f.place("warden").point)
	if !f.questAction("quest:accept:letter") || f.Pinned != "letter" {
		t.Fatal("missing solo work")
	}
	for _, pin := range []string{"letter", "auto"} {
		f.journalAction("pin:" + pin)
		want := "letter"
		if pin == "auto" {
			want = "night_ferry"
		}
		v := pulse(f, fieldCommand{Action: "use:warden"})
		if v.Guidance != want || v.Council == nil || v.Council.Selected != want {
			t.Fatalf("pin %s guide %s expected %s, got %+v", pin, v.Guidance, want, v.Council)
		}
		if !slices.ContainsFunc(v.Council.Topics, func(q questTopic) bool {
			return q.ID == "night_ferry" && q.PartyStart && q.PartyGuide == "Party advised"
		}) || !slices.ContainsFunc(v.Council.Topics, func(q questTopic) bool {
			return q.ID == "letter" && q.Status == "active" && !q.PartyStart && q.PartyGuide == "Solo"
		}) {
			t.Fatal("missing route labels", v.Council.Topics)
		}
		for id, alt := range map[string]fieldOption{
			"letter":      {ID: "night_ferry", Label: "Lv 3 party quest"},
			"night_ferry": {ID: "letter", Label: "Lv 1 solo quest"},
		} {
			if !slices.ContainsFunc(v.Quests, func(row journalEntry) bool {
				return row.ID == id && row.AlternateQuest != nil && row.AlternateQuest.ID == alt.ID && row.AlternateQuest.Label == alt.Label
			}) {
				t.Fatal("missing journal alternative", id)
			}
		}
		if f.Marks["accepted:night_ferry"] != 0 || len(f.path) != 0 {
			t.Fatal("suggestion accepted work or started travel")
		}
		if pin == "letter" {
			preview := pulse(f, fieldCommand{Action: "reply:topic:night_ferry"})
			if preview.Council == nil || preview.Council.Selected != "night_ferry" || preview.Council.Errand.Status != "offer" || f.Pinned != pin || len(f.path) != 0 {
				t.Fatal("preview replaced the pinned quest or started travel")
			}
			if advice := preview.Council.Errand.Work; !strings.Contains(advice, "Move outside every circle, even if they overlap.") {
				t.Fatal("missing advice for overlapping attacks", advice)
			}
		}
	}
}

func TestSecondLanternRewardTerms(t *testing.T) {
	for _, tc := range []struct{ level, xp int }{{3, 24}, {2, 20}} {
		f := fresh(t)
		f.unlock("rook")
		q := f.rules.Watch.Quest
		f.Progress.XP = f.rules.Levels[7]
		f.warp(f.place(q.NPC).point)
		if tc.level == 3 {
			f.questItem("accepted:"+q.ID, 1)
		} else if !f.questAction("quest:accept:" + q.ID) {
			t.Fatal("missing pair offer")
		}
		f.creditWatch("link")
		f.creditWatch("patrol")
		f = reloadOrders(t, f)
		v := pulse(f, fieldCommand{Action: "use:warden"})
		if v.Council == nil || v.Council.Errand == nil || v.Council.Errand.Level != tc.level || v.Council.Errand.XP != tc.xp {
			t.Fatalf("expected level %d and %d XP, got %+v", tc.level, tc.xp, v.Council)
		}
		before := f.Progress.XP
		pulse(f, fieldCommand{Action: "reply:complete:" + q.ID})
		if got := f.Progress.XP - before; got != tc.xp || !f.done(q.ID) {
			t.Fatalf("expected %d XP, got %d", tc.xp, got)
		}
	}
}

func TestPartyFerryPriority(t *testing.T) {
	for _, tc := range []struct {
		size, level int
		pin, want   string
	}{
		{1, 3, "", "watch"},
		{2, 2, "", "second_lamp"},
		{2, 2, "watch", "watch"},
		{2, 3, "", "watch"},
		{3, 2, "", "watch"},
		{3, 3, "", "night_ferry"},
		{3, 3, "watch", "watch"},
		{3, 4, "", "night_ferry"},
	} {
		f := fresh(t)
		for _, hero := range []string{"rook", "mira"}[:tc.size-1] {
			f.unlock(hero)
		}
		f.questItem("done:letter", 1)
		f.Progress.XP = f.rules.Levels[tc.level-1]
		f.Pinned = tc.pin
		f.warp(f.place("warden").point)
		v := pulse(f, fieldCommand{Action: "use:warden"})
		if v.Council == nil || v.Council.Selected != tc.want || v.Council.Topics[0].ID != tc.want || f.Pinned != tc.pin {
			t.Fatalf("size %d level %d pin %q wanted %s, got %+v", tc.size, tc.level, tc.pin, tc.want, v.Council)
		}
		if !slices.ContainsFunc(v.Quests, func(row journalEntry) bool {
			want := tc.size == 3 && tc.level >= 3
			return row.ID == "night_ferry" && row.Offer && row.Recommended == want && (row.AlternateQuest != nil) == want && (!want || row.AlternateQuest.ID == "watch")
		}) {
			t.Fatal("journal and host disagree about the ferry", tc)
		}
	}
}

func TestPartyFerryHandoff(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.XP = f.rules.Levels[2]
	f.warp(f.place("warden").point)
	if !f.questAction("quest:accept:letter") {
		t.Fatal("missing letter offer")
	}
	f.questKill(f.foe("barley"))
	f.questKill(f.foe("bank"))
	pulse(f, fieldCommand{Action: "use:warden"})
	card := pulse(f, fieldCommand{Action: "reply:complete:letter"}).Council
	if card == nil || len(card.Replies) < 2 || card.Replies[0].ID != "track:night_ferry" || !slices.ContainsFunc(card.Replies, func(a answer) bool { return a.ID == "track:watch" }) {
		t.Fatalf("missing party or solo route: %+v", card)
	}
	for id, preview := range map[string]string{"track:night_ferry": "Lv 3 · Party advised · Ferry Bank", "track:watch": "Lv 1 · Solo · Mill bridge"} {
		if !slices.ContainsFunc(card.Replies, func(a answer) bool { return a.ID == id && a.Preview == preview }) {
			t.Fatalf("missing route preview %q: %+v", preview, card.Replies)
		}
	}
}

func TestWatchBeforeFerry(t *testing.T) {
	f, _ := watchReceipt(t, 4)
	finishFerryPatrol(t, f)
	pulse(f, fieldCommand{Action: "talk:night_ferry"})
	card := pulse(f, fieldCommand{Action: "reply:complete:night_ferry"}).Council
	if card == nil || !card.Solved || slices.ContainsFunc(card.Replies, func(a answer) bool { return a.ID == "track:mine" }) {
		t.Fatal("repeated Linn's introduction after the bridge crossing")
	}
	f = reloadOrders(t, f)
	if !slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool {
		return row.ID == "mine" && row.Previous == "watch" && row.Offer
	}) {
		t.Fatal("lost the watch introduction")
	}
}

func TestTollRoadHandoff(t *testing.T) {
	for _, stage := range []struct {
		done []string
		next string
	}{
		{[]string{"watch"}, "mine"},
		{[]string{"watch", "mine"}, "bells"},
		{[]string{"watch", "mine", "bells"}, "queen"},
		{[]string{"watch", "mine", "bells", "queen"}, ""},
	} {
		f := fresh(t)
		f.questItem("done:drovers", 1)
		for _, id := range stage.done {
			f.questItem("done:"+id, 1)
		}
		f.warp(f.place("shaft").point)
		if !f.questAction("quest:accept:levy") {
			t.Fatal("missing toll offer")
		}
		winPatrolPair(t, f, "archer", "watch")
		pile := f.sourcePile(questDef{ID: "levy"}, questSource{Site: evidenceSource})
		if pile == nil {
			t.Fatal("missing seal")
		}
		f.warp(pile.point)
		f.takeLoot(pile.ID + ":all")
		f.warp(f.place("shaft").point)
		at := f.anchor()
		pulse(f, fieldCommand{Action: "talk:levy"})
		card := pulse(f, fieldCommand{Action: "reply:complete:levy"}).Council
		if card == nil || !card.Solved || !strings.Contains(card.Clue, "3 gold less") || card.Errand.Gold != 44 {
			t.Fatalf("lost seal reward: %+v", card)
		}
		if stage.next == "" {
			if len(card.Replies) != 0 {
				t.Fatal("reopened finished story", card.Replies)
			}
			continue
		}
		action := "topic:" + stage.next
		if stage.next == "queen" {
			action = "track:queen"
		}
		if len(card.Replies) != 1 || card.Replies[0].ID != action {
			t.Fatalf("expected %s, got %+v", action, card.Replies)
		}
		view := pulse(f, fieldCommand{Action: "reply:" + action})
		if f.anchor() != at || len(f.path) != 0 || f.pending != "" || f.Marks["accepted:"+stage.next] != 0 {
			t.Fatal("lead moved the party or accepted a quest")
		}
		if stage.next == "queen" {
			if reloadOrders(t, f).Pinned != "queen" {
				t.Fatal("lost Elin lead on reload")
			}
		} else if view.Council == nil || view.Council.Selected != stage.next {
			t.Fatal("missing local offer", stage.next)
		}
	}
}

func TestTollRoadIntroductions(t *testing.T) {
	for _, via := range []string{"drovers", "mine"} {
		f := fresh(t)
		for _, id := range []string{"letter", "watch", "waterline", "mine"} {
			f.questItem("done:"+id, 1)
		}
		f.warp(f.place("shaft").point)
		if f.questAction("quest:accept:levy") {
			t.Fatal("the quarry alone skipped the drovers")
		}
		if via == "mine" {
			f.questItem("done:night_ferry", 1)
			if !f.questAction("quest:accept:levy") {
				t.Fatal("missing ferry route")
			}
		}
		f.warp(f.place("farmer").point)
		if !f.questAction("quest:accept:drovers") {
			t.Fatal("lost the drovers")
		}
		f.questItem("patrol:drovers", 5)
		if !f.questAction("quest:drovers") {
			t.Fatal("missing drover hand-in")
		}
		if via == "drovers" {
			f.questItem("done:night_ferry", 1)
		}
		f = reloadOrders(t, f)
		if !slices.ContainsFunc(f.frame(false).Quests, func(q journalEntry) bool {
			return q.ID == "levy" && q.Previous == via
		}) {
			t.Fatal("changed the introduction after both routes", via)
		}
	}
}

func TestFerryQuarryLead(t *testing.T) {
	f := fresh(t)
	f.questItem("done:letter", 1)
	finishFerryPatrol(t, f)
	f.warp(f.place("shaft").point)
	if f.questAction("quest:accept:mine") {
		t.Fatal("opened quarry before reporting back")
	}
	f.warp(f.place("warden").point)
	pulse(f, fieldCommand{Action: "talk:night_ferry"})
	card := pulse(f, fieldCommand{Action: "reply:complete:night_ferry"}).Council
	if card == nil || !card.Solved || !slices.ContainsFunc(card.Replies, func(a answer) bool { return a.ID == "track:mine" }) {
		t.Fatalf("missing quarry lead after the ferry: %+v", card)
	}
	at := f.anchor()
	pulse(f, fieldCommand{Action: "reply:track:mine"})
	if f.Pinned != "mine" || f.anchor() != at || len(f.path) > 0 || f.pending != "" || f.Marks["accepted:mine"] != 0 || f.done("watch") || f.Marks["accepted:watch"] != 0 {
		t.Fatal("tracking should only pin Linn")
	}
	f = reloadOrders(t, f)
	if f.questAction("quest:accept:mine") || f.questLead("mine").ID != "mine" {
		t.Fatal("quarry requires a visit to Linn")
	}
	for _, row := range f.frame(false).Quests {
		if row.ID == "waterline" || row.ID == "orchard" {
			t.Fatal("unearned watch lead", row.ID)
		}
	}
	f.warp(f.place("shaft").point)
	if !f.questAction("quest:accept:mine") {
		t.Fatal("no quarry offer from Linn after reload")
	}
	f.warp(f.place("warden").point)
	if !f.questAction("quest:accept:watch") {
		t.Fatal("lost solo work")
	}
	f.questKill(f.foe("mill_bat"))
	f.questKill(f.foe("stalker"))
	if !f.questAction("quest:watch") {
		t.Fatal("lost watch reward")
	}
	f = reloadOrders(t, f)
	if !slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool {
		return row.ID == "mine" && row.Previous == "night_ferry" && !row.Offer && !row.Done
	}) {
		t.Fatal("lost ferry introduction when the watch returned")
	}
}

func TestWatchFollowupPriority(t *testing.T) {
	f, card := watchReceipt(t, 2)
	at := f.place("warden").point
	for i, id := range []string{"waterline", "mine", "orchard"} {
		if a := card.Replies[i]; a.ID != "track:"+id || a.Label == "" || a.Preview == "" {
			t.Fatalf("expected %s in slot %d, got %+v", id, i, a)
		}
	}
	check := func(pin string) {
		t.Helper()
		if f.Pinned != pin || f.anchor() != at || len(f.path) != 0 || f.pending != "" {
			t.Fatalf("wanted pin %q without travel, got %q at %v", pin, f.Pinned, f.anchor())
		}
		var frame fieldFrame
		f.questRows(&frame)
		for _, id := range []string{"mine", "orchard", "waterline"} {
			if !slices.ContainsFunc(frame.Quests, func(q journalEntry) bool { return q.ID == id && q.Offer && q.Previous == "watch" }) {
				t.Fatal("missing follow-up offer", id)
			}
			if f.Marks["accepted:"+id] != 0 || f.done(id) {
				t.Fatal("follow-up committed without acceptance", id)
			}
		}
	}
	check("")
	if pulse(f, fieldCommand{Action: "reply:track:levy"}).Council == nil {
		t.Fatal("accepted an unavailable follow-up")
	}
	check("")
	if pulse(f, fieldCommand{Action: "reply:track:mine"}).Council != nil {
		t.Fatal("tracking did not dismiss receipt")
	}
	check("mine")
}

func TestValePartyGuide(t *testing.T) {
	for label, ids := range map[string][]string{
		"Solo":             {"letter", "watch", "waterline", "cloth", "nettle", "smith", "brew", "soup", "cache"},
		"Solo if split":    {"mine", "drovers", "levy", "passage_roosts"},
		"Party advised":    {"bells", "orchard", "night_ferry"},
		"3 heroes advised": {"queen", "vesper"},
	} {
		for _, id := range ids {
			t.Run(id, func(t *testing.T) {
				f := fresh(t)
				idx := slices.IndexFunc(f.questBook, func(q questDef) bool { return q.ID == id })
				if idx < 0 {
					t.Fatal("missing quest", id)
				}
				q := f.questBook[idx]
				if q.After != "" {
					f.questItem("done:"+q.After, 1)
				}
				f.warp(f.place(q.NPC).point)
				if !f.openQuestTopic(id) {
					t.Fatal("missing offer", id)
				}
				card := f.hostCard()
				if card == nil || card.Errand == nil || card.Errand.PartyGuide != label {
					t.Fatal("missing party guidance", id, label)
				}
				if !slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool { return row.ID == id && row.PartyGuide == label }) {
					t.Fatal("journal lost party guidance", id)
				}
			})
		}
	}
}

func TestFerryShoreChoice(t *testing.T) {
	for _, tc := range []struct{ companion, missing string }{{"", "DPS and Healer"}, {"rook", "Healer"}, {"mira", "DPS"}} {
		t.Run(tc.missing, func(t *testing.T) {
			f := fresh(t)
			if tc.companion != "" {
				f.unlock(tc.companion)
			}
			f.questItem("done:letter", 1)
			f.Progress.XP = f.rules.Levels[2]
			f.warp(f.place("warden").point)
			q := f.questLead("night_ferry")
			if !f.openQuestTopic(q.ID) {
				t.Fatal("missing ferry offer")
			}
			work := f.hostCard().Errand.Work
			if !strings.Contains(work, "Missing "+tc.missing+".") || !strings.Contains(work, q.SplitApproach.Alternate) || strings.Contains(work, "Spread") {
				t.Fatal(work)
			}
			if !f.questAction("quest:accept:night_ferry") {
				t.Fatal("accept ferry")
			}
			check := func(site, hint, advice string) {
				t.Helper()
				v := f.frame(false)
				if f.patrolDestination(q).ID != site || len(v.Path) != 0 || !slices.ContainsFunc(v.Quests, func(row journalEntry) bool {
					return row.ID == q.ID && row.PartyGuide == hint && strings.Contains(row.Description, advice)
				}) {
					t.Fatalf("route, journal and manual choice disagree at %s: %q", site, f.questAdvice(q))
				}
			}
			check(q.Alternate, "Shore route", q.SplitApproach.Alternate)
			pulse(f, fieldCommand{Action: "patrol:track:night_ferry:ravens"})
			f = reloadOrders(t, f)
			check(q.To, q.PartyGuide, q.SplitApproach.Primary)
			pulse(f, fieldCommand{Action: "patrol:track:night_ferry:auto"})
			check(q.Alternate, "Shore route", q.SplitApproach.Alternate)
			f.questKill(f.foe("ferry"))
			check(q.Alternate, "Shore route", q.SplitApproach.Alternate)
			f.questKill(f.foe("ferry"))
			check(q.To, q.PartyGuide, q.SplitApproach.Primary)
		})
	}
}

func TestFerryFormationAdvice(t *testing.T) {
	for _, size := range []int{1, 3} {
		f := fresh(t)
		if size == 3 {
			f.unlock("rook")
			f.unlock("mira")
		}
		f.questItem("done:letter", 1)
		f.warp(f.place("warden").point)
		check := func(want string) {
			t.Helper()
			for _, row := range f.frame(false).Quests {
				if row.ID == "night_ferry" {
					hint := ""
					if want == "Use Spread" {
						hint = "spread"
					}
					if row.PartyGuide != want || row.FormationHint != hint {
						t.Fatalf("size %d in %s got %q/%q, want %q/%q", size, f.Formation, row.PartyGuide, row.FormationHint, want, hint)
					}
					return
				}
			}
			t.Fatal("missing ferry")
		}
		check("Party advised")
		if !f.questAction("quest:accept:night_ferry") {
			t.Fatal("missing ferry offer")
		}
		for _, shape := range []string{"wedge", "column", "spread", "wedge"} {
			before := f.anchor()
			f.dirty = false
			pulse(f, fieldCommand{Formation: shape})
			if f.anchor() != before || len(f.path) != 0 || f.Formation != shape || shape == "spread" && !f.dirty {
				t.Fatal("formation should persist without moving to the quest", shape)
			}
			switch {
			case size == 1:
				check("Party advised")
			case shape == "spread":
				check("Exit all circles")
			default:
				check("Use Spread")
			}
		}
		f.questKill(f.foe("ravens"))
		check("Party advised")
	}
}

func TestPatrolPartyAdvice(t *testing.T) {
	for _, size := range []int{1, 3} {
		f := fresh(t)
		if size == 3 {
			f.unlock("rook")
			f.unlock("mira")
		}
		for _, id := range []string{"letter", "watch", "waterline", "drovers", "passage_roosts", "mine", "levy"} {
			q := f.questBook[slices.IndexFunc(f.questBook, func(q questDef) bool { return q.ID == id })]
			if q.After != "" {
				f.questItem("done:"+q.After, 1)
			}
			f.warp(f.place(q.NPC).point)
			if !f.openQuestTopic(id) {
				t.Fatal("missing offer", id)
			}
			card := f.hostCard()
			if card == nil || card.Errand == nil || card.Errand.Status != "offer" || !strings.HasPrefix(card.Errand.Work, "Solo") || card.Errand.Work != q.PartyAdvice || card.Errand.PartyGuide != q.PartyGuide {
				t.Fatalf("party of %d has no advice for %s", size, id)
			}
			if strings.Contains(q.PartyAdvice, "separated") != (q.PartyGuide == "Solo if split") {
				t.Fatal("unexpected pair warning", id)
			}
			if !f.questAction("quest:accept:" + id) {
				t.Fatal("could not accept", id)
			}
			rows := f.frame(false).Quests
			if !slices.ContainsFunc(rows, func(row journalEntry) bool {
				return row.ID == id && row.PartyGuide == q.PartyGuide && strings.Contains(row.Description, q.PartyAdvice)
			}) {
				t.Fatal("journal lost party advice", id)
			}
		}
	}
}
