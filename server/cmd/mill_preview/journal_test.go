package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestPayoutWithoutGold(t *testing.T) {
	paid := questPayout{XP: 96, Loot: "Daily provisions"}
	if text := paid.summary(); text != "96 XP · Daily provisions" {
		t.Fatal(text)
	}
	paid.Gold = 10
	if text := paid.summary(); text != "96 XP · 10 gold · Daily provisions" {
		t.Fatal(text)
	}
}

func TestTurnInAcrossVault(t *testing.T) {
	f := fresh(t)
	host := f.place("warden")
	f.warp(host.point)
	if !f.questAction("quest:accept:letter") {
		t.Fatal("missing Elin offer")
	}
	f.questKill(f.foe("barley"))
	f.questKill(f.foe("bank"))
	f.journalAction("pin:letter")
	path := filepath.Join(t.TempDir(), "vault.json")
	f.warp(f.place("vault_exit").point)
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	f, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	check := func(action string) {
		t.Helper()
		v := f.frame(false)
		for _, q := range v.Quests {
			if q.ID == "letter" {
				if !q.Ready || q.TurnIn != host.Name || q.Action != action || q.Objective != "Return to "+host.Name || len(v.Path) > 0 || v.Pinned != q.ID {
					t.Fatalf("want %s to %s, got %+v", action, host.Name, q)
				}
				return
			}
		}
		t.Fatal("missing ready quest")
	}
	check("use:vault_exit")
	if f.questAction("quest:letter") {
		t.Fatal("remote turn-in")
	}
	f.warp(f.place("camp").point)
	check("use:warden")
	f.warp(host.point)
	check("quest:letter")
	if !f.questAction("quest:letter") {
		t.Fatal("missing local hand-in")
	}
	for _, q := range f.frame(false).Quests {
		if q.TurnIn != "" {
			t.Fatalf("unexpected turn-in on %s", q.ID)
		}
	}
}

func firstOffer(t *testing.T, g *game) *fieldSession {
	t.Helper()
	g.chooseFounder = true
	f, err := g.newField(fieldShared, "")
	if err != nil {
		t.Fatal(err)
	}
	if !pulse(f, fieldCommand{Action: "create:alden:cleave"}).FirstSteps {
		t.Fatal("missing first steps")
	}
	f.warp(f.place(stopID("alden", 0)).add(point{-1.1, .5}))
	return f
}

func TestFirstQuestOrientation(t *testing.T) {
	for _, kind := range []string{"detour", "fellow", "vale"} {
		t.Run(kind, func(t *testing.T) {
			g := testGame(t)
			f := firstOffer(t, g)
			var accept string
			switch kind {
			case "detour":
				f.visitDetour(f.place(stopID("alden", 0)))
				accept = "reply:detour:alden:accept"
			case "fellow":
				site := f.place(fellowID("alden", 0))
				f.warp(site.point)
				f.visitFellow(site)
				f.fellowReply("reply:aid:alden:decline")
				if !f.FirstSteps || f.Fellows["alden"] != nil {
					t.Fatal("decline counted as acceptance")
				}
				f.visitFellow(site)
				card := f.conversation()
				if card == nil || len(card.Replies) == 0 {
					t.Fatal("missing guide offer")
				}
				accept = "reply:" + card.Replies[0].ID
			case "vale":
				f.storyAction("story:leave")
				f.warp(f.place("warden").point)
				pulse(f, fieldCommand{Action: "talk:letter"})
				accept = "reply:accept:letter"
			}
			if !f.frame(false).FirstSteps {
				t.Fatal("browsing ended orientation")
			}
			if pulse(f, fieldCommand{Action: accept}).FirstSteps {
				t.Fatal("orientation remained after accepting", accept, f.Progress.Message)
			}
			path := filepath.Join(t.TempDir(), "first.json")
			for _, stale := range []bool{false, true} {
				f.FirstSteps = stale
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				loaded, err := g.newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				if loaded.frame(false).FirstSteps {
					t.Fatalf("orientation returned after reload, legacy=%t", stale)
				}
			}
		})
	}
}

func TestJournalPreferences(t *testing.T) {
	game := testGame(t)
	game.chooseFounder = true
	save := filepath.Join(t.TempDir(), "adventure.json")
	f, err := game.newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	act := func(action string) fieldFrame { return f.step(fieldCommand{Action: action}, time.Unix(5, 0)) }
	view := act("create:kest:chain")
	if !view.FirstSteps || view.Creating || len(view.Quests) == 0 {
		t.Fatal("missing field orientation")
	}
	id := view.Quests[0].ID
	if act("pin:"+id).Pinned != id || act("pin:unknown").Pinned != id || act("pin:confluence").Pinned != id {
		t.Fatal("accepted invalid pin or rejected an available quest")
	}
	if act("guide:seen").FirstSteps {
		t.Fatal("guide dismissal lost")
	}
	if !act("tracking:off").HideObjective {
		t.Fatal("tracker still visible")
	}
	if err = f.save(save); err != nil {
		t.Fatal(err)
	}
	f, err = game.newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	view = act("")
	if view.FirstSteps || view.Pinned != id || !view.HideObjective {
		t.Fatal("preferences lost on reload")
	}
	view = act("tracking:on")
	if view.HideObjective || view.Pinned != id || act("pin:auto").Pinned != "" {
		t.Fatal("tracking toggle")
	}
	f.questItem("done:"+id, 1)
	if act("pin:"+id).Pinned != "" {
		t.Fatal("pinned completed quest")
	}
}

func TestRecruitmentGuide(t *testing.T) {
	game := testGame(t)
	game.chooseFounder = true
	save := filepath.Join(t.TempDir(), "company.json")
	f, err := game.newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	act := func(action string) fieldFrame { return f.step(fieldCommand{Action: action}, time.Unix(5, 0)) }
	if v := act("create:kest:chain"); v.RecruitGuide || len(v.RecruitOptions) != 0 || act("guide:companions").RecruitSeen {
		t.Fatal("prompt before origin")
	}
	f.endSolo()
	f.warp(f.rules.Spawn)
	if act("").RecruitGuide {
		t.Fatal("abandoned origin")
	}
	f.Chapters["kest"] = len(f.story("kest").Steps)
	if !act("").RecruitGuide {
		t.Fatal("missing invitation at camp")
	}
	checkOptions := func(tank, healer string) {
		t.Helper()
		v := act("")
		if len(v.RecruitOptions) != 2 {
			t.Fatal("missing solo options", v.RecruitOptions)
		}
		for i, id := range []string{tank, healer} {
			want := f.hero(id)
			if v.RecruitOptions[i] != (recruitOption{Hero: id, Role: want.Role, Class: want.ClassID}) {
				t.Fatal(id, v.RecruitOptions)
			}
		}
	}
	checkOptions("alden", "mira")
	f.Chapters["brin"], f.Chapters["sol"] = 1, 2
	checkOptions("sol", "mira")
	f.Unlocked["brin"] = true
	checkOptions("brin", "mira")
	f.unlock("rook")
	if !act("").RecruitGuide {
		t.Fatal("a reserve left the player alone without recruitment guidance")
	}
	f.Foes[0].Chasing = true
	if v := f.frame(false); v.RecruitGuide || len(v.RecruitOptions) != 0 {
		t.Fatal("invitation during combat")
	}
	f.Foes[0].Chasing = false
	if v := act("guide:companions"); v.RecruitGuide || len(v.RecruitOptions) != 0 || v.FirstSteps || !v.RecruitSeen {
		t.Fatal("dismissal failed")
	}
	if err = f.save(save); err != nil {
		t.Fatal(err)
	}
	f, err = game.newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	if v := act(""); v.RecruitGuide || !v.RecruitSeen {
		t.Fatal("dismissal lost on reload")
	}
}

func TestLastRecruitGuide(t *testing.T) {
	for _, roles := range [][]string{{"alden", "rook", "Healer"}, {"alden", "mira", "DPS"}, {"rook", "mira", "Tank"}} {
		t.Run(roles[2], func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			save := founderCamp(t, g, roles[0])
			f, err := g.newField(fieldShared, save)
			if err != nil {
				t.Fatal(err)
			}
			f.addCompanion(roles[1])
			f.NewRecruit = roles[1]
			if f.frame(false).RecruitGuide {
				t.Fatal("let the player review the new companion first")
			}
			v := pulse(f, fieldCommand{Action: "guide:recruit:" + roles[1]})
			if !v.RecruitGuide || v.RecruitPick == "" || f.hero(v.RecruitPick).Role != roles[2] {
				t.Fatal("missing final role", v.RecruitGuide, v.RecruitPick, roles[2])
			}
			if err := f.save(save); err != nil {
				t.Fatal(err)
			}
			f, err = g.newField(fieldShared, save)
			if err != nil {
				t.Fatal(err)
			}
			if resumed := f.frame(false); !resumed.RecruitGuide || resumed.RecruitPick != v.RecruitPick {
				t.Fatal("lost invitation on reload")
			}
			f.addCompanion(v.RecruitPick)
			if f.Progress.Size != 3 || f.frame(false).RecruitGuide {
				t.Fatal("full party should stop recruitment", f.Lineup)
			}
		})
	}
}

func TestDungeonJournalRegions(t *testing.T) {
	for _, id := range []string{"bells", "queen", "orchard", "vesper"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			for _, q := range f.questBook {
				if q.ID != id {
					continue
				}
				f.questItem("done:"+q.After, 1)
				host := f.place(q.NPC)
				f.warp(host.point)
				check := func(offer bool, region string) {
					t.Helper()
					for _, row := range f.frame(false).Quests {
						if row.ID == id {
							if row.Offer != offer || row.Region != region || offer && row.Objective != "Speak to "+host.Name {
								t.Fatalf("offer=%t region=%q objective=%q", row.Offer, row.Region, row.Objective)
							}
							return
						}
					}
					t.Fatal("missing journal entry")
				}
				check(true, "Kingfisher Vale")
				if !f.questAction("quest:accept:" + id) {
					t.Fatal("cannot accept at host")
				}
				region := "The Sunken Vault"
				if q.To == "amber_gate" {
					region = "Amber Court"
				}
				check(false, region)
				return
			}
			t.Fatal("missing dungeon quest")
		})
	}
}

func TestJournalOfferRegions(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.questItem("kill:boss", 1)
	f.questItem("bells", 2)
	check := func(rows []journalEntry, id, region string, offer, ready bool) {
		t.Helper()
		for _, row := range rows {
			if row.Region == "" || row.Offer && (row.Ready || row.Done) {
				t.Fatal("inconsistent journal state", row)
			}
			if row.ID == id {
				if row.Region != region || row.Offer != offer || row.Ready != ready {
					t.Fatal("wrong region or offer state", row)
				}
				return
			}
		}
		t.Fatal("missing quest", id)
	}
	rows := f.frame(false).Quests
	check(rows, "letter", "Kingfisher Vale", true, false)
	check(rows, lockQuest, "The Ninth Lock", true, false)
	check(rows, bellQuest, "The Sunken Vault", true, false)
	check(rows, f.wild.Crossing.ID, "The Far Roads", true, false)
	check(rows, f.wild.Delta.Tale.ID, "Sunwash Delta", true, false)
	for _, r := range f.wild.Regions {
		check(rows, r.ID, r.Name, true, false)
		check([]journalEntry{f.huntNotice(r)}, r.Hunt.Host, r.Name, true, false)
		f.questItem("route:"+r.ID, 1)
		f.questItem(r.Hunt.Host, 1)
	}
	f.questItem(deltaStart, 1)
	f.questItem("accepted:"+f.wild.Crossing.ID, 1)
	f.warp(f.place("warden").point)
	if !f.questAction("quest:accept:letter") {
		t.Fatal("missing offer")
	}
	rows = f.frame(false).Quests
	check(rows, "letter", "Kingfisher Vale", false, false)
	check(rows, f.wild.Crossing.ID, "The Far Roads", false, false)
	check(rows, f.wild.Delta.Tale.ID, "Sunwash Delta", false, false)
	for _, r := range f.wild.Regions {
		check(rows, r.ID, r.Name, false, false)
		check(rows, r.Hunt.Host, r.Name, false, false)
	}
	f.questKill(f.foe("barley"))
	f.questKill(f.foe("bank"))
	check(f.frame(false).Quests, "letter", "Kingfisher Vale", false, true)
	f.questItem("done:watch", 1)
	check(f.frame(false).Quests, "orchard", "Kingfisher Vale", true, false)
	for _, d := range f.storyDefs {
		var frame fieldFrame
		f.detourFrame(d, &frame)
		check(frame.Quests, detourID(d.ID), f.almanac.Places[d.ID].Name, true, false)
	}
}
