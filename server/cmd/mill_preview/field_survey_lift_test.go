package main

import (
	"strings"
	"testing"
)

func TestSurveyLift(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	d := &f.secondToll.survey
	if f.surveyKeeper().HP != 0 || f.surveyLiftCard(f.place(surveyChain)) != nil {
		t.Fatal("available before survey")
	}
	visit := func(id string) {
		t.Helper()
		f.warp(f.place(id).point)
		use(t, f, id)
		if f.tollCard() == nil {
			t.Fatalf("missing %s", id)
		}
	}
	pick := func(n int) {
		t.Helper()
		c := f.tollCard()
		if c == nil || len(c.Replies) <= n {
			t.Fatalf("missing choice %d at %s: %+v", n, f.detourHost, c)
		}
		pulse(f, fieldCommand{Action: "reply:" + c.Replies[n].ID})
	}
	for i, j := range d.Jobs {
		q := j.Quest
		f.warp(f.place(q.NPC).point)
		f.Progress.XP = f.rules.Levels[q.Level-2]
		if f.questAction("quest:accept:" + q.ID) {
			t.Fatal("early", q.ID)
		}
		f.Progress.XP = f.rules.Levels[q.Level-1]
		f.rest(&f.Progress)
		if !f.questAction("quest:accept:" + q.ID) {
			t.Fatal("unavailable", q.ID)
		}
		if i > 0 {
			visit(surveyChain)
			pick(0)
			if !f.near(f.place(surveyLift)) {
				t.Fatal("missed quarry")
			}
			if i == 2 {
				visit(surveyLift)
				pick(0)
			}
		}
		for n, s := range j.Steps {
			if i > 0 && s.Site != surveyLift {
				if !f.inSurveyVault() {
					t.Fatal("missed Sluice")
				}
				seen := false
				for _, row := range f.frame(false).Quests {
					if row.ID == q.ID {
						seen = true
						if row.Action != "use:"+s.Site {
							t.Fatalf("wrong directions %q for %q", row.Action, s.Site)
						}
					}
				}
				if !seen {
					t.Fatal("quest invisible inside")
				}
			}
			if i == 2 && n == 1 {
				if f.foe(surveyGuardian) == nil || len(f.surveyLiftCard(f.place(s.Site)).Replies) != 0 {
					t.Fatal("missing keeper or tally prematurely open")
				}
				f = reloadOrders(t, f)
				if f.foe(surveyGuardian) == nil {
					t.Fatal("lost keeper on reload")
				}
				f.questKill(f.foe(surveyGuardian))
				f.prepareSurveyKeeper()
				if f.surveyKeeper().HP != 0 {
					t.Fatal("keeper returned")
				}
			}
			visit(s.Site)
			if s.Retry != "" {
				pick(0)
				if f.progress(q) != n || f.tollCard().Question != s.Retry {
					t.Fatal("retry missing")
				}
			}
			pick(s.Correct)
			if f.progress(q) != n+1 {
				t.Fatal("progress", s.Site)
			}
			if s.Site == surveyLift {
				f = reloadOrders(t, f)
			}
		}
		if i > 0 {
			f.warp(f.place("vault_exit").point)
			use(t, f, "vault_exit")
			visit(surveyLift)
			pick(1)
			if !f.near(f.place(surveyChain)) {
				t.Fatal("missed hill")
			}
		}
		f.warp(f.place(q.NPC).point)
		if i < 2 {
			if !f.questAction("quest:" + q.ID) {
				t.Fatal("unpaid", q.ID)
			}
		} else {
			if f.questAction("quest:"+q.ID) || !f.questChoice("quest:"+q.ID, q.Keepsake.Affixes[0]) || f.questChoice("quest:"+q.ID, q.Keepsake.Affixes[1]) {
				t.Fatal("invalid compass claim")
			}
			g := f.Equipment[len(f.Equipment)-1]
			if !strings.Contains(g.Name, q.Keepsake.Name) || g.Slot != d.Slot || g.ID != f.PaidQuests[q.ID].GearID {
				t.Fatal("wrong compass", g)
			}
		}
	}
	f = reloadOrders(t, f)
	mapped := false
	for _, row := range f.frame(false).Quests {
		if row.ID == "survey_marker" && row.Done && row.Discovery != nil && row.Discovery.Finding == d.Jobs[1].Quest.Finding {
			mapped = true
		}
	}
	if !mapped {
		t.Fatal("lost route map on reload")
	}
	if f.Replay != nil || f.Marks["bells"] != 0 || f.Progress.BossWins != 0 {
		t.Fatal("survey rewrote original vault")
	}
}

func TestSurveyKeeperPeal(t *testing.T) {
	for _, mode := range []string{"evade", "guard", "interrupt", "stay"} {
		t.Run(mode, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.Progress.XP = f.rules.Levels[8]
			f.rest(&f.Progress)
			f.questItem("done:survey_channel", 1)
			f.questItem("done:survey_marker", 1)
			f.questItem("accepted:survey_tally", 1)
			f.questItem("soundings:survey_tally", 1)
			f.prepareSurveyKeeper()
			e := f.surveyKeeper()
			f.warp(e.add(point{Z: -3}))
			f.Target = surveyGuardian
			i, _ := f.liveFoe(surveyGuardian)
			f.advanceFoe(i, .05)
			f.advanceFoe(i, .2)
			f = reloadOrders(t, f)
			e = f.surveyKeeper()
			if !liveBlast(e) || f.frame(false).Enemies[i].WindupCue != "toll" {
				t.Fatal("lost peal on reload")
			}
			hp := f.Progress.HP[tank]
			switch mode {
			case "evade":
				f.Members[tank].X += e.Radius + 1
			case "guard":
				pulse(f, fieldCommand{Action: "guard"})
				if f.Shield <= 0 {
					t.Fatal("no guard")
				}
			case "interrupt":
				f.Members[tank] = e.add(point{Z: -1})
				pulse(f, fieldCommand{Action: "interrupt"})
				if liveBlast(e) || e.Stun <= 0 {
					t.Fatal("peal could not be interrupted")
				}
				return
			}
			f.advanceFoe(i, e.Remaining+.01)
			if mode == "evade" {
				if liveBlast(e) || hp != f.Progress.HP[tank] {
					t.Fatal("clean dodge still hit")
				}
				return
			}
			if !liveBlast(e) || f.frame(false).Enemies[i].WindupCue != "toll_shards" {
				t.Fatal("missing second strike")
			}
			if mode == "stay" && hp == f.Progress.HP[tank] {
				t.Fatal("no damage")
			}
			f.Members[tank].X += e.Radius + 1
			hp = f.Progress.HP[tank]
			f.advanceFoe(i, e.Remaining+.01)
			if f.Progress.HP[tank] != hp {
				t.Fatal("shards followed dodge")
			}
			e.HP = e.MaxHP / 2
			f.advanceFoe(i, .1)
			if e.Phase != 2 {
				t.Fatal("second phase missing")
			}
		})
	}
}
