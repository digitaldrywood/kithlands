package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestMintBoard(t *testing.T) {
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
		f.warp(f.place(mintReturn).point)
		f.detourHost = mintReturn
		f.awardXP(f.rules.Levels[13] - f.Progress.XP)
		f.questItem("done:"+diveFinal, 1)
		if f.canCompareRoads(mintReturn) {
			t.Fatal("available before Back pay")
		}
		f.questItem("done:salt_wages", 1)
		if f.canCompareRoads(mintReturn) {
			t.Fatal("available at level 14")
		}
		f.awardXP(f.rules.Levels[14] - f.Progress.XP)
		d := &f.secondToll.mint
		if f.canCompareRoads(mintReturn) != trial || f.canCompareRoads(d.Order.Site) {
			t.Fatal("invalid cap or station")
		}
		if !trial {
			continue
		}
		open := func(name string) *councilCard {
			f.reply("reply:toll:" + mintReturn + ":" + name)
			c := f.tollCard()
			if c == nil {
				t.Fatal("missing notice", name)
			}
			return c
		}
		f.setCount(d.Order.Item, 0)
		f.setCount(f.secondToll.shoals.Canvas.Item, 0)
		f.Gold = 2
		initial := f.tollCard()
		open("compare")
		b := f.provisionBundles(mintReturn)[0]
		if open("compare:stock").Quest != d.Board.Stock {
			t.Fatal("missing supplies")
		}
		open(b.action(f.Gold))
		if f.Gold != 2 || f.count(b.Item) != 0 {
			t.Fatal("unpaid provisions")
		}
		f.Gold = b.Price * 2
		buy := b.action(f.Gold)
		open(buy)
		open(buy)
		if f.Gold != b.Price || f.count(b.Item) != b.Count {
			t.Fatal("duplicate charge", f.Gold, f.count(b.Item))
		}
		open("compare")
		f.mintReply(mintReturn, b.action(f.Gold))
		if f.Gold != b.Price {
			t.Fatal("purchased outside shop")
		}
		f.detourHost = mintReturn
		f.Gold = 2
		f.setCount(b.Item, 0)
		c := open("compare")
		if !strings.Contains(c.Question, "2g") || !strings.Contains(c.Clue, fmt.Sprint(d.Order.Price)) {
			t.Fatal("missing budget", c)
		}
		c = open("compare:ash")
		if !strings.Contains(c.Clue, d.Board.Grate[0]) {
			t.Fatal("no ore", c)
		}
		c = open("compare:coast")
		if !strings.Contains(c.Clue, d.Board.Guard[0]) {
			t.Fatal("no meal", c)
		}
		if !reflect.DeepEqual(initial, open("compare:back")) {
			t.Fatal("cage options changed")
		}
		open("compare:track:ash")
		if f.Pinned != "" {
			t.Fatal("stale notice changed tracking")
		}
		open("compare")
		open("compare:ash")
		open("compare:track:ash")
		if f.Pinned != "coal_wind" {
			t.Fatal("missing orchard pin", f.Pinned)
		}
		open("compare")
		open("compare:coast")
		open("compare:track:coast")
		if f.Pinned != shoalPass {
			t.Fatal("missing island pin", f.Pinned)
		}
		f.setCount(d.Order.Item, 2)
		f.setCount(f.secondToll.shoals.Canvas.Item, 2)
		open("compare")
		if !strings.Contains(open("compare:ash").Clue, d.Board.Grate[1]) || !strings.Contains(open("compare:coast").Clue, d.Board.Guard[1]) {
			t.Fatal("spare items ignored")
		}
		open("send:crane")
		if f.Marks[mintParcel] != 0 {
			t.Fatal("stale shipment")
		}
		open("compare:back")
		open("compare")
		open("compare:parcel")
		item := f.secondToll.shoals.Canvas.Item
		f.memories = append(f.memories, questDef{ID: "promised", Item: item, Goal: 2})
		f.questItem("accepted:promised", 1)
		open("send:crane")
		if f.Marks[mintParcel] != 0 || f.count(item) != 2 {
			t.Fatal("promised supplies spent")
		}
		f.setCount(item, 3)
		c = open("send:crane")
		if c.Clue != d.Board.Sent[0] {
			t.Fatal("missing shipping receipt", c)
		}
		f.detourHost = mintReturn
		open("send:grate")
		if f.count(item) != 2 || f.count(d.Order.Item) != 2 || f.Marks[mintParcel] != craneParcel {
			t.Fatal("duplicate shipment")
		}
		f.detourHost = ""
		f.visitToll(f.place(mintReturn))
		if f.tollCard().Quest == d.Board.Title || d.Board.page != "" {
			t.Fatal("reopened in notice")
		}
		f.questItem(mintOrdered, 1)
		if !strings.Contains(open("compare").Clue, d.Board.Missing) {
			t.Fatal("recut offered without the original")
		}
		open("compare:back")
		f.storeGear(f.mintWeapon(d.Order.affixes[0]))
		h := f.Lineup[f.Leader]
		trade := d.Order.Recut.Trades[0]
		study := f.Studies[h]
		study.Primaries = []string{trade}
		study.Practice = map[string]int{trade: 5}
		f.Studies[h] = study
		if !strings.Contains(open("compare").Clue, fmt.Sprintf(d.Board.Recut, d.Order.Recut.Personal)) {
			t.Fatal("missing artisan price")
		}
		open("compare:back")
		f.questItem("accepted:coal_wind", 1)
		if f.canCompareRoads(mintReturn) {
			t.Fatal("still offering both roads")
		}
	}
}

func TestEarnedMintBoard(t *testing.T) {
	root, source := os.Getenv("KITHLANDS_RESERVE_DIR"), os.Getenv("KITHLANDS_MATCHED_SOLO")
	if root == "" || source == "" {
		t.Skip("set KITHLANDS_RESERVE_DIR and KITHLANDS_MATCHED_SOLO for both Mint founders")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"solo", "trio"} {
		t.Run(mode, func(t *testing.T) {
			var p *pilgrimage
			if mode == "solo" {
				p = soloMintRoad(t, source, dir)
			} else {
				p, _ = reservePilot(t, filepath.Join(root, "trio183.json"), dir)
			}
			reopen := func() {
				if mode == "trio" {
					trialCheckpoint(p, dir)
					return
				}
				if err := p.f.save(p.path); err != nil {
					t.Fatal(err)
				}
				f, err := trialGame20(t).newField(dir, p.path)
				if err != nil {
					t.Fatal(err)
				}
				p.f = f
				p.v = f.step(fieldCommand{Init: true}, time.Unix(1, 0))
			}
			p.turn("pin:coal_wind")
			p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
			for _, site := range []string{mintLift, mintReturn} {
				p.visit(site)
				f := p.f
				first := p.v.Council
				if first == nil || f.Pinned != "coal_wind" {
					p.fail("lost cage or pin")
				}
				p.saveMintGuide(mode + "-" + site)
				gold, start, held, flags := f.Gold, f.anchor(), maps.Clone(f.Goods), maps.Clone(f.Marks)
				d := &f.secondToll.mint.Board
				for _, step := range []struct{ verb, title string }{{"compare", d.Title}, {"compare:ash", d.Ash}, {"compare:coast", d.Coast}, {"compare:back", first.Quest}} {
					replyPier(p.campaign, site, ":"+step.verb)
					c := p.v.Council
					if c == nil || c.Quest != step.title || f.Gold != gold || f.anchor() != start || !maps.Equal(held, f.Goods) || !maps.Equal(flags, f.Marks) || f.Pinned != "coal_wind" {
						p.fail("notice changed the journey " + step.verb)
					}
					if site == mintReturn {
						t.Log(c.Quest, c.Question, c.Clue)
					}
				}
				if !reflect.DeepEqual(first, p.v.Council) {
					p.fail("lost cage controls")
				}
				if site == mintLift {
					replyPier(p.campaign, site, ":descend")
					reopen()
				} else {
					replyPier(p.campaign, site, ":compare")
					reopen()
					p.visit(site)
					if p.v.Council == nil || !reflect.DeepEqual(first, p.v.Council) {
						p.fail("lost cage on reload")
					}
					if mode == "solo" {
						replyPier(p.campaign, site, ":ascend")
						if !p.f.near(p.f.place(mintLift)) {
							p.fail("ascend blocked")
						}
					} else {
						replyPier(p.campaign, site, ":quay")
						if !p.f.near(p.f.place("salt_out")) {
							p.fail("quay transfer blocked")
						}
					}
				}
			}
		})
	}
}

func TestEarnedMintNotices(t *testing.T) {
	root := os.Getenv("KITHLANDS_MINT_CAGE")
	if root == "" {
		t.Skip("set KITHLANDS_MINT_CAGE to the earned Mint cage save after Back pay")
	}
	dir := trialBandDir(t)
	for _, route := range []struct{ page, job, other, alt string }{
		{"ash", "coal_wind", "coast", shoalPass},
		{"coast", shoalPass, "ash", "coal_wind"},
	} {
		for _, mode := range []string{"track", "dismiss"} {
			t.Run(route.page+"/"+mode, func(t *testing.T) {
				p := soloMintRoad(t, root, dir)
				c := p.campaign
				start, began := c.f.anchor(), c.f.Elapsed
				row := func() journalEntry { return mintGuideEntry(t, c.v, route.job) }
				if q := row(); q.Action != "use:"+mintReturn || q.Label != c.f.secondToll.mint.Quay || !strings.HasPrefix(q.Objective, q.Label) {
					t.Fatalf("cage step %s %s %s", q.Action, q.Label, q.Objective)
				}
				visit := func() string {
					t.Helper()
					q := row()
					if q.Speaker != "" && (q.Action == "quest:accept:"+route.job || q.Action == "quest:"+route.job) {
						c.visit(q.Speaker)
						return q.Speaker
					}
					site, ok := strings.CutPrefix(q.Action, "use:")
					if !ok {
						t.Fatalf("expected travel, got %s %s", q.Action, q.Objective)
					}
					c.visit(site)
					return site
				}
				notice := func(page string) {
					t.Helper()
					visit()
					replyPier(c, mintReturn, ":compare")
					replyPier(c, mintReturn, ":compare:"+page)
				}
				if mode == "track" {
					notice(route.other)
					replyPier(c, mintReturn, ":compare:track:"+route.other)
					trialCheckpoint(p, dir)
					if c.v.Pinned != route.alt {
						t.Fatal("lost original pin", c.v.Pinned)
					}
					notice(route.page)
					replyPier(c, mintReturn, ":compare:track:"+route.page)
					m := &c.f.secondToll.mint
					hint := m.Board.TrackingCoast
					if route.page == "ash" {
						hint = m.Board.TrackingAsh
					}
					if c.v.Council == nil || !strings.HasPrefix(c.v.Council.Clue, hint+" "+m.Quay) {
						t.Fatal("missing visible choice confirmation")
					}
					trialCheckpoint(p, dir)
					if c.v.Pinned != route.job || c.v.Guidance != route.job {
						t.Fatal("failed to switch", c.v.Pinned, c.v.Guidance)
					}
				} else {
					before := c.v.Pinned
					c.turn("tracking:off")
					notice(route.page)
					replyPier(c, mintReturn, ":compare:back")
					trialCheckpoint(p, dir)
					if !c.v.HideObjective || c.v.Pinned != before {
						t.Fatal("read-only comparison changed tracking")
					}
				}
				p.saveMintGuide(route.page + "-" + mode)
				if !row().Offer || !mintGuideEntry(t, c.v, route.alt).Offer || start != c.f.anchor() {
					t.Fatal("notice committed to a road")
				}
				visit()
				replyPier(c, mintReturn, ":quay")
				if visit() != "salt_out" {
					t.Fatal("lost launch")
				}
				checkSign := func(pin, site string) {
					t.Helper()
					dest := c.f.place(site)
					if c.v.Pinned != pin || c.v.Guidance != pin || !strings.Contains(c.v.Message, dest.Name) || !c.f.near(dest) && !strings.Contains(c.v.Message, compassDirection(c.f.anchor(), dest.point)) {
						t.Fatalf("expected %s via %s, got %s / %s / %s", pin, site, c.v.Pinned, c.v.Guidance, c.v.Message)
					}
				}
				if mode == "track" {
					if route.page == "ash" {
						checkSign(route.job, coalTram)
					} else {
						checkSign(route.job, "salt_clerk")
					}
					p.saveMintGuide(route.page + "-customs")
					trialCheckpoint(p, dir)
					skiff := c.f.place("salt_back")
					if c.f.near(skiff) || len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != "salt_clerk" {
						t.Fatal("unsafe landing", c.f.anchor(), c.v.Nearby)
					}
					if route.page == "ash" {
						for n := 0; n < 8 && (len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != skiff.ID); n++ {
							c.input(fieldCommand{DX: -1})
						}
						if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != skiff.ID {
							t.Fatal("walking back did not restore the return prompt")
						}
						c.turn("use:" + c.v.Nearby[0].ID)
					} else {
						c.turn("use:" + c.v.Nearby[0].ID)
						if c.v.Council == nil || !c.f.near(c.f.place("salt_clerk")) {
							t.Fatal("repeat interaction failed to open customs")
						}
						c.visit(skiff.ID)
					}
					if !c.f.near(c.f.place("salt_out")) || visit() != "salt_out" || c.f.near(skiff) {
						t.Fatal("failed to retrace a tracked crossing")
					}
				} else if c.f.anchor() != c.f.wild.Reach.Landing || !c.v.HideObjective || c.v.Message != c.f.almanac.Places["reach"].Name {
					t.Fatal("displayed a hidden route", c.v.Message)
				}
				if route.page == "ash" {
					replyPier(c, visit(), ":out")
					if c.v.Message != c.f.secondToll.mint.Board.Yard {
						t.Fatal("missing Jori", c.v.Message)
					}
					if mode == "track" {
						c.turn("pin:" + route.alt)
						trialCheckpoint(p, dir)
						alt := mintGuideEntry(t, c.v, route.alt)
						if alt.Action != "use:"+coalHome {
							t.Fatal("missing return ride", alt.Action)
						}
						pierChoice(c, coalHome, ":back")
						checkSign(route.alt, "salt_clerk")
						c.turn("pin:" + route.job)
						replyPier(c, visit(), ":out")
					}
				}
				visit()
				replyPier(c, row().Speaker, "accept:"+route.job)
				if mode == "dismiss" {
					c.turn("tracking:off")
				}
				if route.page == "ash" {
					replyPier(c, visit(), ":0:0")
					replyPier(c, visit(), ":1:1")
				} else {
					replyPier(c, visit(), ":cross")
					if c.v.Message != row().Objective {
						t.Fatal("missing warrant", c.v.Message, row().Objective)
					}
					if mode == "track" {
						c.turn("pin:" + route.alt)
						trialCheckpoint(p, dir)
						pierChoice(c, shoalReturn, ":cross")
						checkSign(route.alt, coalTram)
						c.turn("pin:" + route.job)
						pierChoice(c, shoalFerry, ":cross")
						if c.v.Message != row().Objective {
							t.Fatal("lost active warrant", c.v.Message)
						}
					}
					replyPier(c, visit(), ":0:1:0")
					replyPier(c, visit(), ":1:0:0")
					replyPier(c, visit(), ":2:1:0")
					replyPier(c, visit(), ":cross")
					if c.v.Message != c.f.secondToll.shoals.Jobs[0].Quest.ReturnNote {
						t.Fatal("missing Tamsin", c.v.Message)
					}
				}
				visit()
				if q := row(); !q.Ready || c.v.QuestHosts[q.Speaker] != "ready" {
					t.Fatal("no turn-in marker", q.Speaker, q.Action)
				}
				replyPier(c, row().Speaker, "complete:"+route.job)
				if !c.f.done(route.job) || c.f.done(route.alt) {
					t.Fatal("wrong hand-in")
				}
				t.Logf("first hand-in after %.1f simulated seconds with %d kills", c.f.Elapsed-began, c.kills)
				if mode == "track" && route.page == "coast" {
					c.turn("pin:shoal_snag")
					pierChoice(c, shoalFerry, ":cross")
					checkSign("shoal_snag", "shoal_pilot")
				}
			})
		}
	}
}

func TestLandingSign(t *testing.T) {
	f := fresh(t)
	f.warp(f.wild.Reach.Landing)
	name := f.almanac.Places["reach"].Name
	f.landAt(name)
	v := fieldFrame{Guidance: "coal_wind", Message: name}
	v.Quests = []journalEntry{{ID: "coal_wind", Action: "use:" + coalTram}}
	f.showLanding(&v)
	if !strings.Contains(v.Message, f.place(coalTram).Name) || !strings.Contains(v.Message, "northeast") {
		t.Fatal("missing wagon direction", v.Message)
	}
	if f.Progress.Message != v.Message || f.dockSign.name != "" {
		t.Fatal("arrival was not recorded once")
	}
	f.landAt(name)
	v.Message = name
	v.HideObjective = true
	f.showLanding(&v)
	if v.Message != name {
		t.Fatal("hidden pin leaked")
	}
	f.landAt(name)
	v.HideObjective = false
	v.Message = "Other message"
	f.showLanding(&v)
	if v.Message != "Other message" {
		t.Fatal("overrode notice")
	}
	f.landAt(name)
	v.Message = name
	f.warp(f.place("salt_out").point)
	f.showLanding(&v)
	if v.Message != name {
		t.Fatal("stale landing hint")
	}
}

func TestMintCrewNotice(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("mint_camp").point)
	f.Unlocked["mira"] = true
	hint := f.mintCrewNotice()
	if !strings.Contains(hint, "Join party · Mira (Healer)") || !strings.Contains(hint, "Finish story to recruit · Rook (DPS)") {
		t.Fatal("reserve and new hero need different actions", hint)
	}
	v := pulse(f, fieldCommand{Action: "swap:mira"})
	if len(v.Party) != 2 || v.Party[1].HeroID != "mira" || strings.Contains(f.mintCrewNotice(), "Mira") {
		t.Fatal("healer did not fill vacancy", f.mintCrewNotice())
	}
	f.Unlocked["rook"] = true
	if hint = f.mintCrewNotice(); strings.Contains(hint, "story") || !strings.Contains(hint, "Join party · Rook") {
		t.Fatal("unnecessary story", hint)
	}
	v = pulse(f, fieldCommand{Action: "swap:rook"})
	if len(v.Party) != 3 || f.mintCrewNotice() != "" {
		t.Fatal("full party still offered a recruit")
	}
}

func TestMintCrewClassFallback(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("mint_camp").point)
	f.addCompanion("rook")
	for _, change := range []string{"mira:chain", "fenn:frost", "oren:cleave"} {
		pulse(f, fieldCommand{Action: "class:" + change})
	}
	f.unlock("mira")
	if f.Progress.Size != 2 {
		t.Fatal("expected two damage dealers and no healer in the roster defaults")
	}
	picks := f.mintCrewOptions()
	h := f.hero("mira")
	path := f.vacancyClass(h)
	if len(picks) != 1 || picks[0].Hero != h.ID || picks[0].Class != path.ID || path.ID == "" || !strings.Contains(f.mintCrewNotice(), path.Title) {
		t.Fatal("wrong healer suggestion", picks, f.mintCrewNotice())
	}
	pulse(f, fieldCommand{Action: "join-class:" + h.ID + ":" + path.ID})
	if f.Lineup[healer] != h.ID || f.mintCrewNotice() != "" {
		t.Fatal("reserve could not fill the suggested slot")
	}
}

func TestEarnedMintRecruit(t *testing.T) {
	source := os.Getenv("KITHLANDS_MATCHED_SOLO")
	if source == "" {
		t.Skip("set KITHLANDS_MATCHED_SOLO to a solo founder after Back pay")
	}
	p := soloMintRoad(t, source, trialBandDir(t))
	cage := func() {
		p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", mintLift)
		replyPier(p.campaign, mintLift, ":descend")
		p.visit(mintReturn)
	}
	cage()
	p.saveMintGuide("recruit-cage")
	replyPier(p.campaign, mintReturn, ":compare")
	for _, key := range []string{"ash", "coast"} {
		replyPier(p.campaign, mintReturn, ":compare:"+key)
		c := p.v.Council
		if c == nil || !strings.Contains(c.Clue, p.f.place("mint_camp").Name) || !strings.Contains(c.Clue, "Finish story") || strings.Contains(c.Clue, "Join party") {
			p.fail("missing recruitment terms")
		}
		t.Log(c.Clue)
	}
	hint := p.v.Council.Clue
	replyPier(p.campaign, mintReturn, ":compare:back")
	p.visit("mint_camp")
	p.saveMintGuide("recruit-bunk")
	id := p.v.RecruitPick
	if !p.v.CanSwap || id == "" || !strings.Contains(hint, p.f.hero(id).Name) {
		p.fail("bunk recommendation did not match notice")
	}
	p.recruit(id)
	if p.f.Progress.Size != 2 || !p.f.unlocked(id) || p.f.anchor().dist(p.f.rules.Spawn) > 2 {
		p.fail("missing recruit on return")
	}
	cage()
	p.saveMintGuide("recruit-duo")
	replyPier(p.campaign, mintReturn, ":compare")
	replyPier(p.campaign, mintReturn, ":compare:ash")
	if c := p.v.Council; c == nil || strings.Contains(c.Clue, p.f.hero(id).Name) || !strings.Contains(c.Clue, "Finish story") {
		p.fail("stale advice after recruiting")
	}
}
