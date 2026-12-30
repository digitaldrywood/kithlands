package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPilotRendezvous(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[12] - f.Progress.XP - 168)
	f.rest(&f.Progress)
	q := f.secondToll.sound.Jobs[0].Quest
	f.questItem("done:salt_type", 1)
	f.questItem("done:salt_pans", 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, q.Goal)
	f.warp(f.place(q.NPC).point)
	use(t, f, q.NPC)
	f.reply("reply:complete:" + q.ID)
	checkPilotLeads(t, f)
	f = reloadOrders(t, f)
	use(t, f, q.NPC)
	checkPilotLeads(t, f)
	f.reply("reply:track:" + parcelQuest)
	if f.Pinned != parcelQuest || f.Marks["accepted:"+parcelQuest] != 0 {
		t.Fatal("lost the unaccepted lead")
	}
	f.awardXP(33)
	f = reloadOrders(t, f)
	if v := f.frame(false); v.Guidance != parcelQuest || v.Pinned != parcelQuest {
		t.Fatalf("lost pin %s / %s", v.Pinned, v.Guidance)
	}
	f.Pinned = ""
	f.HideObjective = true
	if f.frame(false).Guidance == "salt_moth" {
		t.Fatal("reactivated hidden guidance")
	}
	f.HideObjective = false
	use(t, f, q.NPC)
	if a := f.conversation(); a == nil || a.Selected != "salt_moth" {
		t.Fatal("wrong pilot offer after leveling", a)
	}
}

func checkPilotLeads(t *testing.T, f *fieldSession) {
	t.Helper()
	a := f.conversation()
	if a == nil || !strings.Contains(a.Clue, "33 XP") || !strings.Contains(a.Clue, f.place("salt_camp").Name) || len(a.Replies) != 2 {
		t.Fatal("missing night pilot leads", a)
	}
	for _, id := range []string{parcelQuest, "salt_berth"} {
		if !slices.ContainsFunc(a.Replies, func(r answer) bool { return r.ID == "track:"+id && strings.Contains(r.Label, "XP") }) {
			t.Fatal("missing offer", id)
		}
	}
}

func TestEarnedPilotRendezvous(t *testing.T) {
	source := os.Getenv("KITHLANDS_PILOT_RENDEZVOUS")
	if source == "" {
		t.Skip("provide Vara’s save after Moon Gate at 2967 XP")
	}
	dir := trialBandDir(t)
	for _, id := range []string{"salt_berth", parcelQuest} {
		t.Run(id, func(t *testing.T) {
			p := soloMintRoad(t, source, dir)
			c := p.campaign
			c.visit("salt_linn")
			checkPilotLeads(t, c.f)
			c.turn("reply:track:" + id)
			if c.v.Guidance != id || c.f.Marks["accepted:"+id] > 0 {
				t.Fatal("lost track or accepted", c.v.Guidance)
			}
			c.visit("salt_camp")
			if id == "salt_berth" {
				pilotBerth(p, false)
			} else {
				d := c.f.secondToll.works.Parcel
				for _, trade := range d.Trades {
					p.learnSecondary(trade)
				}
				c.acceptQuest(id)
				c.visit(d.Source)
				for n, s := range d.Steps {
					c.visit(s.Site)
					k := s.Correct
					if n == 2 {
						k = 0
					}
					if c.v.Council == nil || c.v.Council.Quest != d.Quest.Name {
						t.Fatal("missing dry pocket", n)
					}
					c.turn("reply:" + c.v.Council.Replies[k].ID)
				}
				c.visit(d.Quest.NPC)
				c.claim(id)
			}
			if !c.f.done(id) || c.v.Level != 13 || c.v.Guidance != "salt_moth" || c.wipes != 0 {
				t.Fatalf("handoff L%d pin %s guidance %s wipes %d", c.v.Level, c.v.Pinned, c.v.Guidance, c.wipes)
			}
			t.Logf("L%d XP %d after %s, low %d%%, kills %d", c.v.Level, c.v.XP, id, c.low, c.kills)
		})
	}
}

func TestSoloAppealLead(t *testing.T) {
	f := fresh(t)
	check := func(name, want string, v fieldFrame) {
		t.Helper()
		v.Guidance = appealQuest
		f.soloAppealLead(&v)
		if v.Guidance != want {
			t.Errorf("%s: got %s want %s", name, v.Guidance, want)
		}
	}
	f.Progress.Size = 1
	v := fieldFrame{Level: 13}
	v.Quests = []journalEntry{
		{ID: appealQuest, Local: true, Action: "use:" + appealBell},
		{ID: "salt_bounty", Offer: true, Local: true},
		{ID: "salt_tender", Level: 14, Offer: true, Local: true},
		{ID: "salt_moth", Level: 13, Offer: true, Local: true},
	}
	check("quiet", "salt_moth", v)
	v.Pinned = appealQuest
	check("pinned", appealQuest, v)
	v.Pinned = ""
	v.HideObjective = true
	check("hidden", appealQuest, v)
	v.HideObjective = false
	f.Progress.Size = 3
	check("party", appealQuest, v)
	f.Progress.Size = 1
	f.questItem("accepted:"+appealQuest, 1)
	f.questItem(appealRung, 1)
	check("rung", appealQuest, v)
	delete(f.Marks, appealRung)
	v.Quests[0].Ready = true
	check("paid", appealQuest, v)
	v.Quests[0].Ready = false
	v.Quests[0].Action = "use:" + appealBench
	check("retrieve", appealQuest, v)
	v.Quests[0].Offer = true
	check("unaccepted", "salt_moth", v)
	v.Quests[3].Done = true
	check("no alternative", appealQuest, v)
}

func TestEarnedSoloAppealLead(t *testing.T) {
	root := os.Getenv("KITHLANDS_PILOT_TRAIL")
	if root == "" {
		t.Skip("provide Vara’s trail from Dry Court to Tamsin")
	}
	dir := trialBandDir(t)
	for _, route := range []struct{ save, claim, want string }{
		{"otta", "salt_cove", "salt_shares"},
		{"stale", "", "salt_burn"},
		{"burn", "salt_burn", "salt_tender"},
		{"level15", "", shoalPass},
	} {
		t.Run(route.save, func(t *testing.T) {
			c := soloMintRoad(t, filepath.Join(root, route.save+".json"), dir).campaign
			if route.claim != "" {
				c.claim(route.claim)
			}
			if c.v.Guidance != route.want || c.v.Pinned != "" {
				t.Errorf("L%d guidance %s pin %s want %s", c.v.Level, c.v.Guidance, c.v.Pinned, route.want)
				for _, q := range c.v.Quests {
					if q.Local && !q.Done {
						t.Log(q.ID, q.Action, q.Offer, q.Ready)
					}
				}
			}
			c.turn("pin:" + appealQuest)
			if c.v.Guidance != appealQuest || c.v.Pinned != appealQuest {
				t.Fatal("lost manual pin", c.v.Guidance, c.v.Pinned)
			}
		})
	}
}
