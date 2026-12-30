package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestTidemarksReceiptDirections(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	pulse(f, fieldCommand{})
	f.questItem("done:"+diveFinal, 1)
	f.questItem("done:"+shoalPass, 1)
	jobs := f.secondToll.shoals.Jobs
	for _, trip := range []struct {
		from, to int
		stop     string
	}{
		{0, 1, shoalFerry},
		{1, 0, shoalReturn},
	} {
		f.warp(f.place(jobs[trip.from].Quest.NPC).point)
		q := jobs[trip.to].Quest
		got := f.leadDirections(q, "offer")
		if want := f.place(trip.stop).Name; want == "" || !strings.Contains(got, "Via "+want) {
			t.Fatalf("%s receipt should route via %s, got %q", q.ID, trip.stop, got)
		}
	}
}

func TestQuaySurety(t *testing.T) {
	dir := trialBandDir(t)
	for _, path := range []string{"quiet", "east", "west", "escape", "legacy"} {
		t.Run(path, func(t *testing.T) {
			g := testGame(t)
			f, err := g.newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			pulse(f, fieldCommand{})
			f.openSchool()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			f.rest(&f.Progress)
			f.questItem("done:"+diveFinal, 1)
			f.questItem("accepted:"+shoalPass, 1)
			save := filepath.Join(t.TempDir(), "quay.json")
			reload := func() {
				t.Helper()
				if err := f.save(save); err != nil {
					t.Fatal(err)
				}
				f, err = testGame(t).newField(dir, save)
				if err != nil {
					t.Fatal(err)
				}
			}
			d := f.secondToll.shoals.Surety
			for n := 0; n < 3; n++ {
				s := f.shoalStep(0, n)
				f.warp(f.place(s.Site).point)
				k := s.Correct
				if n == 0 && path == "quiet" {
					k = 1
				}
				f.shoalReply(s.Site, f.shoalAnswer(0, n, k, s))
				if n == 0 && path == "legacy" {
					delete(f.Marks, suretyTrail)
				}
			}
			f.questItem("done:"+shoalPass, 1)
			j := f.secondToll.shoals.Jobs[1]
			f.questItem("accepted:"+j.Quest.ID, 1)
			reload()
			if path == "quiet" || path == "legacy" {
				if f.Marks[suretyTrail] != 0 || f.foe(collectorEast) != nil || f.foe(collectorWest) != nil {
					t.Fatal("unexpected collector")
				}
				return
			}
			if f.shoalStep(1, 0).Task != d.East || f.foe(collectorEast) == nil || f.foe(collectorWest) != nil {
				t.Fatal("wrong east warning")
			}
			f.warp(f.place(j.Steps[0].Site).point)
			if path == "east" {
				f.hit(f.foe(collectorEast), tank, 10000, "attack")
			}
			f.hit(f.foe(bondHound), tank, 10000, "attack")
			reload()
			if path == "east" {
				if f.Marks[suretyTrail] != suretyBook || f.foe(collectorWest) != nil {
					t.Fatal("defeated collector returned")
				}
			} else {
				if f.shoalStep(1, 2).Task != d.West || f.foe(collectorEast) != nil || f.foe(collectorWest) == nil {
					t.Fatal("missing fallback")
				}
				if path == "west" {
					f.warp(f.place(j.Steps[2].Site).point)
					f.hit(f.foe(collectorWest), tank, 10000, "attack")
				}
			}
			f.suretyStep(1, 2)
			f.questItem(j.Quest.Event, j.Quest.Goal)
			reload()
			if f.foe(collectorEast) != nil || f.foe(collectorWest) != nil {
				t.Fatal("collector stayed after closing the chain")
			}
			for _, q := range f.shoalBook(nil) {
				if q.ID != j.Quest.ID {
					continue
				}
				if path == "escape" {
					if q.Gold != j.Quest.Gold || !strings.Contains(q.ReadyLine, d.Lost) {
						t.Fatal("unearned book")
					}
				} else if q.Gold != j.Quest.Gold+d.Bonus || !strings.Contains(q.ReadyLine, d.Paid) {
					t.Fatal("missing reward")
				}
				if path == "east" {
					f.warp(f.place(q.NPC).point)
					gold := f.Gold
					pulse(f, fieldCommand{Action: "talk:" + q.ID})
					pulse(f, fieldCommand{Action: "reply:complete:" + q.ID})
					if !f.done(q.ID) || f.Gold != gold+q.Gold {
						t.Fatal("missing first payment", f.Progress.Message, f.Gold-gold)
					}
					reload()
					pulse(f, fieldCommand{Action: "reply:complete:" + q.ID})
					if f.Gold != gold+q.Gold || f.foe(collectorEast) != nil || f.foe(collectorWest) != nil {
						t.Fatal("repeated bounty after reload")
					}
				}
				return
			}
			t.Fatal("missing chain payout")
		})
	}
}

func TestEarnedSuretyWithdraw(t *testing.T) {
	path := os.Getenv("KITHLANDS_SURETY_REPLAY")
	if path == "" {
		t.Skip("set KITHLANDS_SURETY_REPLAY to an earned solo exposed stamp at the start of A chain under strain")
	}
	dir := trialBandDir(t)
	for _, branch := range []string{"retreat", "release"} {
		t.Run(branch, func(t *testing.T) {
			p, save := earnedDrillWithGame(t, trialGame20(t), dir, path, branch)
			f := p.f
			f.graveyards = true
			j := f.secondToll.shoals.Jobs[1]
			box := j.Steps[1].Site
			if !f.canWithdrawWrit(box) || f.Marks[suretyTrail] != suretyEast || f.Progress.Size != 1 || f.progress(j.Quest) != 0 {
				p.fail("wrong surety start")
			}
			p.input(fieldCommand{Go: true, point: f.place(j.Steps[0].Site).point})
			for range 250 {
				if p.v.Combat {
					break
				}
				p.tick("")
			}
			if !p.v.Combat {
				p.fail("missed pull")
			}
			save("fight")
			if branch == "release" {
				for range 400 {
					if p.v.Afterlife != nil {
						break
					}
					p.tick("")
				}
				if p.wipes != 1 || p.v.Afterlife == nil || p.v.Afterlife.Stage != "fallen" || f.Marks[suretyTrail] != suretyEast {
					p.fail("missed linked defeat")
				}
				save("fallen")
				p.tick("recovery:release")
				if p.v.Afterlife == nil || p.v.Afterlife.Stage != "spirit" {
					p.fail("no spirit")
				}
				p.tick("recovery:walk")
				for range 520 {
					if f.canReclaim() {
						break
					}
					p.tick("")
				}
				p.tick("recovery:reclaim")
				if p.v.Afterlife != nil || f.ReturningGrace <= 0 {
					p.fail("failed to reclaim")
				}
			}
			for range 240 {
				if !p.v.Combat && f.near(f.place(box)) {
					break
				}
				if len(f.path) == 0 || f.path[len(f.path)-1].dist(f.place(box).point) > .2 {
					p.input(fieldCommand{Go: true, point: f.place(box).point})
				} else {
					p.tick("")
				}
			}
			if p.v.Combat || !f.near(f.place(box)) || f.Marks[suretyTrail] != suretyEast || p.wipes > 1 {
				p.fail("unable to reach box")
			}
			save("box")
			pierChoice(p.campaign, box, ":withdraw")
			if f.Marks[suretyTrail] != suretyWithdrawn || f.foe(collectorEast) != nil || f.foe(collectorWest) != nil {
				p.fail("collector still here")
			}
			p.checkpoint("withdrawn")
			f = p.f
			if f.Marks[suretyTrail] != suretyWithdrawn || f.canWithdrawWrit(box) {
				p.fail("forgot sealed names")
			}
			p.islandBunk(f.shoalGrave(f.anchor()).ID)
			for n := range j.Steps {
				s := f.shoalStep(1, n)
				pierChoice(p.campaign, s.Site, ":"+f.shoalAnswer(1, n, s.Correct, s))
				if f.progress(j.Quest) != n+1 {
					p.fail("blocked ferry chain")
				}
			}
			p.visit(j.Quest.NPC)
			gold := f.Gold
			p.claim(j.Quest.ID)
			p.tick("reply:complete:" + j.Quest.ID)
			if f.Gold != gold+j.Quest.Gold || p.wipes != map[string]int{"retreat": 0, "release": 1}[branch] {
				p.fail("incorrect payment after withdrawal")
			}
			save("done")
		})
	}
}

func TestEarnedWarrantChoice(t *testing.T) {
	source := os.Getenv("KITHLANDS_WARRANT_CASE")
	if source == "" {
		t.Skip("set KITHLANDS_WARRANT_CASE to an earned arrival at Kite Island before choosing evidence")
	}
	p, save := earnedDrillWithGame(t, trialGame20(t), trialBandDir(t), source, "warrant")
	site := p.f.shoalStep(0, 0).Site
	walkShore(p.campaign, []point{p.f.place(site).point})
	save("box")
	p.tick("use:" + site)
	c := p.v.Council
	if c == nil || len(c.Replies) < 2 || !strings.Contains(c.Clue, "Nerik") || !strings.Contains(c.Replies[0].Label, "bounty") || !strings.Contains(c.Replies[1].Label, "Quiet") {
		p.fail("missing warning or choice")
	}
}

func TestWarrantReturn(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	pulse(f, fieldCommand{})
	d := &f.secondToll.shoals
	h := &d.Surety.Home
	site := d.Jobs[0].Quest.NPC
	f.warp(f.place(site).point)
	f.meeting = questMeeting{host: site}
	f.questItem("done:"+shoalPass, 1)
	f.Marks[suretyTrail] = suretyBook
	if f.warrantCard(nil) != nil {
		t.Fatal("ending leaked before the light")
	}
	f.questItem("done:shoal_light", 1)
	for _, s := range []struct {
		trail, route int
		want         *warrantEnding
	}{
		{suretyBook, 1, &h.Ledger}, {suretyLost, 1, &h.Hearing}, {suretyWithdrawn, 1, &h.Sealed}, {0, 2, &h.Ink}, {0, 0, nil}, {0, 1, nil}, {suretyEast, 1, nil},
	} {
		f.Marks[suretyTrail] = s.trail
		f.Marks[warrantRoute] = s.route
		card := f.warrantCard(nil)
		if s.want == nil {
			if card != nil {
				t.Fatal("invented warrant outcome", s)
			}
			continue
		}
		if card == nil || card.Clue != s.want.Tamsin || card.Dismiss == "" {
			t.Fatal("wrong warrant outcome", s)
		}
		f.meeting = questMeeting{host: site, paid: &councilCard{}}
		if f.warrantCard(nil) != nil {
			t.Fatal("receipt replaced")
		}
		f.meeting = questMeeting{host: site}
	}
}

func TestEarnedWarrantReturn(t *testing.T) {
	root := os.Getenv("KITHLANDS_WARRANT_RETURN")
	if root == "" {
		t.Skip("requires stamp, withdrawn and ink trio saves at Aster before shoal_light hand-in")
	}
	dir := trialBandDir(t)
	g := trialGame20(t)
	for _, route := range []string{"stamp", "withdrawn", "ink"} {
		t.Run(route, func(t *testing.T) {
			p, save := earnedDrillWithGame(t, g, dir, filepath.Join(root, route+"-aster.json"), route)
			d := &p.f.secondToll.shoals
			h := &d.Surety.Home
			want := map[string]warrantEnding{"stamp": h.Ledger, "withdrawn": h.Sealed, "ink": h.Ink}[route]
			q := d.Jobs[15].Quest
			save("aster")
			p.tick("talk:" + q.ID)
			if c := p.v.Council; c == nil || !strings.Contains(c.Clue, want.Aster) || !strings.Contains(c.Clue, h.Route) || !strings.Contains(c.Clue, p.f.secondToll.mint.News.Lead) {
				p.fail("lost Aster's news or onward directions")
			}
			p.claim(q.ID)
			pierChoice(p.campaign, lightReturn, ":cross")
			if !p.f.near(p.f.place(lightFerry)) {
				p.fail("missed Saffron Quay")
			}
			p.visit("salt_out")
			clerk := d.Jobs[0].Quest.NPC
			walkShore(p.campaign, []point{p.f.place(clerk).point})
			save("steps")
			xp, gold, pin := p.f.Progress.XP, p.f.Gold, p.f.Pinned
			previous := ""
			for n := range 2 {
				p.tick("use:" + clerk)
				a := p.v.Council
				if a == nil {
					p.fail("no tallywoman")
				}
				if a.Errand != nil {
					if n > 0 && a.Selected != previous {
						p.fail("lost work after warrant")
					}
					if !slices.ContainsFunc(a.Batch, func(b answer) bool { return b.ID == warrantNews && b.Label == h.Ask }) {
						p.fail("missing warrant action on quest sheet")
					}
					previous = a.Selected
					p.tick("reply:" + warrantNews)
				}
				c := p.v.Council
				if c == nil || c.Clue != want.Tamsin || c.Dismiss == "" {
					p.fail("missing household news")
				}
				p.tick("reply:" + c.Dismiss)
				if p.v.Council != nil || p.f.Gold != gold || p.f.Progress.XP != xp || p.f.Pinned != pin {
					p.fail("warrant changed rewards or tracking")
				}
				if n == 0 {
					trialCheckpoint(p, dir)
				}
			}
			t.Logf("WARRANT %s at %s alongside %q: %s", route, clerk, previous, want.Tamsin)
		})
	}
}
