package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func (p *pilgrimage) saveMintGuide(tag string) {
	p.t.Helper()
	if out := os.Getenv("KITHLANDS_MINT_GUIDE_SAVES"); out != "" {
		path := filepath.Join(out, tag+".json")
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			p.t.Fatal("existing proof", path)
		}
		if err := p.f.save(path); err != nil {
			p.t.Fatal(err)
		}
	}
}

func TestEarnedMintDeparture(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires earned Mint departures")
	}
	dir := trialBandDir(t)
	for _, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, _ := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
			d := &p.f.secondToll.mint.Departure
			shore, label := "shoal_paper", d.Paper
			if name == "trio" {
				shore, label = shoalPass, d.Packet
			}
			check := func(want string) {
				t.Helper()
				if p.v.Guidance != want {
					t.Fatalf("guide %s, expected %s at %v", p.v.Guidance, want, p.f.anchor())
				}
				for id, alt := range map[string]fieldOption{shore: {ID: "coal_wind", Label: d.Orchard}, "coal_wind": {ID: shore, Label: label}} {
					q := mintGuideEntry(t, p.v, id)
					stake := p.f.secondToll.mint.News.Islands
					if id == "coal_wind" {
						stake = p.f.secondToll.mint.News.Orchard
					}
					if strings.Count(q.Description, stake) != 1 {
						t.Fatal("missing or repeated stakes", id)
					}
					if !q.Offer || q.AlternateQuest == nil || *q.AlternateQuest != alt || q.PartyGuide != d.Track {
						t.Fatalf("incomplete route %s %v", id, q.AlternateQuest)
					}
				}
			}
			check(shore)
			p.saveMintGuide(name + "-camp")
			p.turn("pin:coal_wind")
			check("coal_wind")
			trialCheckpoint(p, dir)
			check("coal_wind")
			for _, site := range []string{"roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out"} {
				mintGuide(p, "coal_wind", site, false)
				mintGuide(p, shore, site, false)
				p.visit(site)
				check("coal_wind")
			}
			checkSaltLanding(t, p.v)
			mintGuide(p, "coal_wind", coalTram, false)
			offer := mintGuideEntry(t, p.v, shore)
			if !offer.Local || !offer.Offer || offer.Speaker != "salt_clerk" || offer.Action != "quest:accept:"+shore || p.f.Marks["accepted:"+shore] != 0 {
				t.Fatal("landing should allow manual acceptance from Tamsin", offer)
			}
			p.saveMintGuide(name + "-wagon")
			trialCheckpoint(p, dir)
			check("coal_wind")
			checkSaltLanding(t, p.v)
			p.turn("pin:auto")
			check(shore)
			p.saveMintGuide(name + "-landing")
			p.turn("pin:salt_cradle")
			check("salt_cradle")
			p.turn("pin:" + shore)
			check(shore)
			p.saveMintGuide(name + "-tamsin")
			if name == "solo" {
				p.turn("pin:coal_wind")
				pierChoice(p.campaign, coalTram, ":out")
				mintGuide(p, "coal_wind", "coal_jori", true)
				p.acceptQuest("coal_wind")
			} else {
				p.acceptQuest(shore)
			}
			for _, q := range p.v.Quests {
				if (q.ID == shore || q.ID == "coal_wind") && q.AlternateQuest != nil {
					t.Fatal("accepted route still offers comparison", q.ID)
				}
			}
		})
	}
}

func TestAutomaticMintCrossing(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires earned Mint departures")
	}
	dir := trialBandDir(t)
	for _, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, _ := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
			shore := "shoal_paper"
			if name == "trio" {
				shore = shoalPass
			}
			for _, site := range []string{"roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out"} {
				mintGuide(p, shore, site, false)
				p.visit(site)
				if site == "roads" {
					trialCheckpoint(p, dir)
				}
				if p.v.Guidance != shore || p.v.Pinned != "" || p.f.Marks["accepted:"+shore] != 0 {
					t.Fatalf("after %s expected automatic %s, got %s, pin %q", site, shore, p.v.Guidance, p.v.Pinned)
				}
			}
			checkSaltLanding(t, p.v)
			pierChoice(p.campaign, mintLift, ":descend")
			trialCheckpoint(p, dir)
			for _, id := range []string{shore, "coal_wind"} {
				mintGuide(p, id, mintReturn, false)
				if p.v.Guidance != shore || mintGuideEntry(t, p.v, id).PartyGuide != p.f.secondToll.mint.Departure.Cage {
					t.Fatal("missing transfer at the cage", id, p.v.Guidance)
				}
			}
			p.saveMintGuide(name + "-cage")
			if name == "solo" {
				pierChoice(p.campaign, mintReturn, ":ascend")
				if !p.f.near(p.f.place(mintLift)) || !mintGuideEntry(t, p.v, shore).Local {
					t.Fatal("lost Tamsin on the walk from Linn")
				}
			} else {
				pierChoice(p.campaign, mintReturn, ":quay")
				mintGuide(p, shore, "salt_out", false)
				p.visit("salt_out")
				checkSaltLanding(t, p.v)
			}
			if p.v.Guidance != shore || p.v.Pinned != "" || p.f.Marks["accepted:"+shore] != 0 {
				t.Fatal("lost automatic handoff after the cage", p.v.Guidance)
			}
			mintGuide(p, "coal_wind", coalTram, false)
		})
	}
}

func mintGuideEntry(t *testing.T, v fieldFrame, id string) journalEntry {
	t.Helper()
	for _, q := range v.Quests {
		if q.ID == id {
			return q
		}
	}
	t.Fatal("missing route", id)
	return journalEntry{}
}

func TestMintDeparture(t *testing.T) {
	for _, trial := range []bool{false, true} {
		f := fresh(t)
		if trial {
			var err error
			f, err = testGame(t).newField(trialBandDir(t), "")
			if err != nil {
				t.Fatal(err)
			}
		}
		f.openSchool()
		f.awardXP(f.rules.Levels[13] - f.Progress.XP)
		d := &f.secondToll.mint
		f.questItem("done:"+diveFinal, 1)
		f.questItem("done:salt_payroll", 1)
		f.questItem(mintWages, 1)
		f.questItem("done:salt_wages", 1)
		coda := func() string {
			for _, q := range f.mintBook(nil) {
				if q.ID == "salt_wages" {
					return q.Coda
				}
			}
			t.Fatal("missing Back pay")
			return ""
		}
		if !trial {
			if coda() != d.Departure.Wagon {
				t.Fatal("public guide offers a closed road")
			}
			continue
		}
		if coda() != d.Departure.Fork {
			t.Fatal("missing two departure leads")
		}
		f.warpInFormation(f.place("salt_back").point)
		v := fieldFrame{Guidance: "salt_cradle"}
		v.Quests = []journalEntry{
			{ID: "salt_cradle", Local: true},
			{ID: "shoal_paper", Local: true, Offer: true},
			{ID: "coal_wind", Offer: true},
		}
		f.mintDeparture(&v)
		if v.Guidance != "salt_cradle" || v.Quests[1].AlternateQuest == nil {
			t.Fatal("displaced active job")
		}
		v.Quests[0].Offer = true
		v.HideObjective = true
		f.mintDeparture(&v)
		if v.Guidance != "salt_cradle" {
			t.Fatal("displaced hidden tracker")
		}
		v.HideObjective = false
		f.mintDeparture(&v)
		if v.Guidance != "shoal_paper" {
			t.Fatal("overlooked the soaked mail")
		}
		f.warpInFormation(f.place(mintReturn).point)
		v.Quests[1].Action, v.Quests[1].Local = "use:"+mintReturn, false
		for _, i := range []int{3, 4} {
			f.Recent = []questPayout{{Name: d.Jobs[i].Quest.Name}}
			v.Guidance = "salt_cradle"
			f.mintDeparture(&v)
			if v.Guidance != "shoal_paper" || v.Quests[1].PartyGuide != d.Departure.Cage || v.Quests[2].PartyGuide != d.Departure.Cage {
				t.Fatal("missing departure after", f.Recent[0].Name)
			}
			v.Guidance, v.Pinned = "coal_wind", "coal_wind"
			f.mintDeparture(&v)
			if v.Guidance != "coal_wind" {
				t.Fatal("displaced the pinned wagon")
			}
			v.Pinned = ""
		}
		f.questItem("accepted:coal_wind", 1)
		if coda() != "" {
			t.Fatal("offered an accepted wagon route")
		}
	}
}

func TestEarnedMintApproach(t *testing.T) {
	dir := os.Getenv("KITHLANDS_COVE_DIR")
	if dir == "" {
		t.Skip("requires earned moth handoffs")
	}
	for i, key := range []string{"boot38150", "bootteam38150"} {
		t.Run(key, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, filepath.Join(dir, "moth-"+key+"-paid.json"), "mint-"+key)
			check := func(id string) {
				t.Helper()
				q := mintGuideEntry(t, p.v, id)
				t.Logf("Level %d after %s: ordinary pick %s, tracker %s via %s", p.v.Level, p.f.Recent[0].Name, p.v.guidance(), p.v.Guidance, q.Action)
				if !q.Offer || q.Level > p.v.Level || p.v.Guidance != id || p.v.Pinned != "" || p.f.Marks["accepted:"+id] != 0 {
					t.Fatalf("missing unclaimed offer %s at Linn", id)
				}
			}
			check("salt_cove")
			pilotSaltSound(p, false, i+1, 3)
			j := p.f.secondToll.mint.Jobs[0]
			if p.v.Level < j.Quest.Level {
				night := p.f.secondToll.house.Jobs[4].Quest
				q := mintGuideEntry(t, p.v, night.ID)
				if p.v.Guidance != night.ID || !q.Ready || q.PartyGuide != fmt.Sprintf(p.f.secondToll.mint.Departure.Return, j.Quest.Level) {
					t.Fatal("missing turn-in at Dory", p.v.Guidance, q.PartyGuide)
				}
				save("dory")
				mintGuide(p, night.ID, night.NPC, true)
				p.visit(night.NPC)
				p.claimSaltFitting(night)
				p.checkpoint("Dory's boots")
				check(mintStart)
				mintGuide(p, mintStart, j.Quest.NPC, true)
				save("return")
				p.visit(j.Quest.NPC)
			}
			check(mintStart)
			save("linn")
			p.turn("pin:" + cradleQuest)
			p.checkpoint("Pinned wire")
			if p.v.Guidance != cradleQuest {
				t.Fatal("lost a deliberate detour")
			}
			p.turn("pin:auto")
			check(mintStart)
			p.acceptQuest(mintStart)
			pierChoice(p.campaign, mintLift, ":descend")
			for n, step := range j.Steps {
				pierChoice(p.campaign, step.Site, fmt.Sprintf(":%d:%d", n, step.Correct))
			}
			pierChoice(p.campaign, mintReturn, ":ascend")
			p.visit(j.Quest.NPC)
			p.claim(mintStart)
			p.checkpoint("Edda's lead")
			check("salt_sluices")
			mintGuide(p, "salt_sluices", mintLift, false)
			if mintGuideEntry(t, p.v, "salt_sluices").PartyGuide != p.f.secondToll.mint.Departure.Sluices {
				t.Fatal("missing cage direction")
			}
			save("edda")
			pierChoice(p.campaign, mintLift, ":descend")
			check("salt_sluices")
			mintGuide(p, "salt_sluices", "mint_edda", true)
		})
	}
}

func TestMintWagesBeforeVell(t *testing.T) {
	f := mintPilot(t, true).f
	jobs := f.secondToll.mint.Jobs
	f.warpInFormation(f.place("mint_edda").point)
	for _, j := range jobs[:3] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	f.Recent = []questPayout{{Name: jobs[2].Quest.Name}}
	v := f.frame(false)
	if !mintGuideEntry(t, v, "salt_coiner").Offer || v.Guidance != "salt_wages" || !mintGuideEntry(t, v, "salt_wages").Offer {
		t.Fatal("lost peaceful payment route", v.Guidance)
	}
	f.Pinned = "salt_coiner"
	if f.frame(false).Guidance != "salt_coiner" {
		t.Fatal("displaced the selected hunt")
	}
	f.Pinned = ""
	f.questItem("accepted:salt_coiner", 1)
	if f.frame(false).Guidance != "salt_coiner" {
		t.Fatal("displaced an active hunt")
	}
}

func TestMintSharesLead(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[12] - f.Progress.XP)
	f.warpInFormation(f.place("salt_linn").point)
	for _, id := range []string{"salt_cove", houseRoute, "salt_pans", "salt_roof", "salt_glare"} {
		f.questItem("done:"+id, 1)
	}
	f.Recent = []questPayout{{Name: f.secondToll.sound.Jobs[2].Quest.Name}}
	v := f.frame(false)
	q := mintGuideEntry(t, v, worksEnd)
	if v.Guidance != worksEnd || !q.Offer || q.PartyGuide == "" || f.Marks["accepted:"+worksEnd] != 0 {
		t.Fatal("missing Ren's alternative", v.Guidance)
	}
	f.Pinned = worksEnd
	if mintGuideEntry(t, f.frame(false), worksEnd).PartyGuide != "" {
		t.Fatal("added automatic handoff to a pinned job")
	}
}

func (p *pilgrimage) followMaud() {
	p.t.Helper()
	card := p.v.Council
	if card == nil || card.Errand == nil || len(card.Replies) == 0 || card.Replies[0].ID != "track:"+storeQuest || !strings.Contains(card.Errand.Work, p.f.secondToll.house.stores.Quest.Name) {
		p.fail("missing lead to Maud at Back pay")
	}
	p.t.Logf("Mint lead %s at %d XP", card.Errand.Work, p.f.Progress.XP)
	p.turn("reply:track:" + storeQuest)
	if p.f.Pinned != storeQuest || p.f.Marks["accepted:"+storeQuest] != 0 {
		p.fail("tracking Maud accepted the order or lost the lead")
	}
	mintGuide(p, storeQuest, mintReturn, false)
}

func testVendorFork(t *testing.T) {
	t.Helper()
	t.Setenv("KITHLANDS_MINT", "1")
	dir := trialBandDir(t)
	c := pilotFounderRules(t, "oath", &journeyBudget{}, trialGame20(t), dir)
	c.provisioned = true
	p := pilotWinterRules(c, "solo", false, dir)
	if !p.continuous || p.f.Progress.Size != 1 || !p.f.done("salt_wages") || p.f.secondarySkill("Cooking") != 0 || p.f.secondarySkill("First Aid") != 0 || len(p.f.Studies["alden"].Primaries) > 0 {
		p.fail("vendor route changed before leaving the Mint")
	}
	if p.v.Level != 15 || p.wipes != 0 {
		p.fail("short of 15 at fork")
	}
	p.saveMintGuide("roads")
	verifyVendorFork(t, p, dir)
}

func verifyVendorFork(t *testing.T, p *pilgrimage, dir string) {
	t.Helper()
	for _, site := range []string{"roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out"} {
		mintGuide(p, "coal_wind", site, false)
		mintGuide(p, shoalPass, site, false)
		p.visit(site)
	}
	p.saveMintGuide("tamsin")
	roads := [2]string{"coal_wind", shoalPass}
	for i, id := range roads {
		p.turn("pin:" + id)
		row := mintGuideEntry(t, p.v, id)
		if !row.Offer || p.v.Guidance != id || row.AlternateQuest == nil || row.AlternateQuest.ID != roads[1-i] || p.f.Marks["accepted:"+id] != 0 {
			p.fail("missing departure choice " + id)
		}
	}
	mintGuide(p, "coal_wind", coalTram, false)
	shore := mintGuideEntry(t, p.v, shoalPass)
	if !shore.Local || shore.Speaker != "salt_clerk" {
		p.fail("missing Tamsin")
	}
	p.checkpoint("Both roads open")
	verifyForkAcceptance(t, p.path, dir)
}

func verifyForkAcceptance(t *testing.T, path, dir string) {
	t.Helper()
	for _, id := range []string{shoalPass, "coal_wind"} {
		t.Run(id, func(t *testing.T) {
			branch := soloMintRoad(t, path, dir)
			if branch.v.Level != 15 || branch.v.Pinned != shoalPass || !branch.f.done("salt_wages") {
				t.Fatal("level, marker or wages lost on reload")
			}
			if id == "coal_wind" {
				branch.turn("pin:" + id)
				pierChoice(branch.campaign, coalTram, ":out")
				mintGuide(branch, id, "coal_jori", true)
			}
			branch.acceptQuest(id)
			for _, other := range []string{shoalPass, "coal_wind"} {
				if other != id && branch.f.Marks["accepted:"+other] != 0 {
					branch.fail("both routes accepted")
				}
			}
		})
	}
}

func TestMintLandingLead(t *testing.T) {
	for _, state := range []string{"short", "active", "cleared", "leveled"} {
		t.Run(state, func(t *testing.T) {
			p := mintPilot(t, false)
			f := p.f
			jobs := f.secondToll.mint.Jobs
			q := jobs[4].Quest
			for _, id := range []string{"salt_wash", houseRoute, jobs[0].Quest.ID, jobs[1].Quest.ID, jobs[2].Quest.ID} {
				f.questItem("done:"+id, 1)
			}
			f.questItem(houseShift, 2)
			f.questItem(mintWages, 2)
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(q.Event, q.Goal)
			switch state {
			case "leveled":
				f.awardXP(f.nextLevelXP() - f.Progress.XP - q.XP)
			case "active":
				f.questItem("accepted:"+storeQuest, 1)
			case "cleared":
				f.questItem("done:"+storeQuest, 1)
			}
			f.warpInFormation(f.place(q.NPC).point)
			p.turn("pin:" + cradleQuest)
			p.campaign.claim(q.ID)
			if f.Pinned != cradleQuest || p.v.Guidance != cradleQuest {
				t.Fatal("Maud displaced an existing lead", f.Pinned, p.v.Guidance)
			}
			card := p.v.Council
			found := false
			for _, r := range card.Replies {
				if r.ID == "track:"+storeQuest {
					found = true
				}
			}
			if found != (state == "short") {
				t.Fatal("incorrect offer for Maud", p.v.Level, card.Replies)
			}
			if found {
				p.followMaud()
			}
		})
	}
}
