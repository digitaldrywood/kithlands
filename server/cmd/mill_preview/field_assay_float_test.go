package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTavFloat(t *testing.T) {
	for _, test := range []struct {
		founder string
		plan    int
	}{{"sol", offerAid}, {"sol", standWatch}, {"brin", standWatch}} {
		key := fmt.Sprintf("%s%d", test.founder, test.plan)
		t.Run(key, func(t *testing.T) {
			f, path := pilgrimWorld(t, 101, test.founder)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, collectNearby: true}
			if test.founder != "sol" {
				p := &pilgrimage{campaign: c, path: path}
				p.recruit(test.founder)
				c.visit("camp")
				c.turn("story:sol")
			}
			d := f.story("sol")
			for i := 0; i < sentinel; i++ {
				playChapter(t, f, d, i)
			}
			pulse(f, fieldCommand{Action: "reply:approach:sol:" + []string{"aid", "watch"}[test.plan-1]})
			for i := sentinel; i <= homecoming; i++ {
				playChapter(t, f, d, i)
			}
			c.tick("")
			if !f.completedOrigin("sol") || f.tavPlan() != test.plan {
				c.fail("wrong Wick Thief decision")
			}
			c.visit("camp")
			c.turn("story:visit:sol")
			pilotAssay(c)
			save := func(label string) {
				if root := os.Getenv("KITHLANDS_FLOAT_SAVES"); root != "" {
					path := filepath.Join(root, key+"-"+label+".json")
					if _, err := os.Lstat(path); !os.IsNotExist(err) {
						t.Fatal(path)
					}
					if err := c.f.save(path); err != nil {
						t.Fatal(err)
					}
				}
			}
			reload := func() {
				c.f = reloadOrders(t, c.f)
				c.v = c.f.step(fieldCommand{Init: true}, time.Unix(1, 0))
			}
			start, xp, gold := c.f.Elapsed, c.f.Progress.XP, c.f.Gold
			save("offer")
			reload()
			work := newHomelandPilot(c, "H09", "sol", "assay_", "board", false)
			bench := work.open("seal")
			if len(bench.Replies) != 2 || c.f.floatEquipped(test.plan) || len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != "assay_seal" {
				c.fail(fmt.Sprintf("bench unavailable %+v", c.v.Nearby))
			}
			save("bench")
			c.turn("reply:" + bench.Replies[test.plan-1].ID)
			reload()
			basin := work.open("basin")
			if len(basin.Replies) != 2 || len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != "assay_basin" {
				c.fail(fmt.Sprintf("basin unavailable %+v", c.v.Nearby))
			}
			save("basin")
			old := "reply:" + basin.Replies[test.plan-1].ID
			c.turn("reply:" + basin.Replies[2-test.plan].ID)
			reload()
			basin = work.open("basin")
			if !strings.Contains(basin.Clue, c.f.assay.Float.Retry[test.plan-1]) {
				c.fail("lost corrective clue")
			}
			c.turn(old)
			if c.f.floatEquipped(test.plan) {
				c.fail("stale draft accepted")
			}
			c.turn("reply:" + basin.Replies[test.plan-1].ID)
			reload()
			if !c.f.floatEquipped(test.plan) || c.f.Progress.XP != xp || c.f.Gold != gold {
				c.fail("lost float or duplicate reward")
			}
			t.Logf("%s float %.1fs, XP %d, gold %d", key, c.f.Elapsed-start, xp, gold)
			c.turn("story:leave")
			c.visit("millrace")
			for range 60 {
				if c.f.gathering == "" {
					break
				}
				c.tick("")
			}
			reload()
			fish := c.f.count("brook")
			save("line")
			for range 6 {
				if c.f.Lines["millrace"].Turn == 0 {
					break
				}
				r := c.f.Lines["millrace"]
				if r.Step == 0 {
					ok := false
					for _, card := range c.v.Angling {
						if card.ID == "millrace" && strings.Contains(card.Detail, "Tav") {
							ok = true
						}
					}
					if !ok {
						c.fail("no float cue")
					}
				}
				cmd := troutPull(c.v, "millrace")
				if cmd == "" {
					c.fail("no line command")
				}
				c.turn(cmd)
			}
			if c.f.count("brook") <= fish {
				c.fail("no second bite")
			}
			t.Logf("%s second bite at %.1fs", key, c.f.Elapsed)
		})
	}
}

func TestTavDrag(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.questItem("done:assay_tin", 1)
	f.questItem("settled:sol", standWatch)
	const bank = "millrace"
	f.warp(f.place(bank).point)
	f.hook(bank)
	f.Refill[bank] = f.Elapsed + 30
	r := f.Lines[bank]
	r.Offset = 0
	r.Tension = 3
	f.Lines[bank] = r
	legacy := reloadOrders(t, f)
	legacy.drawLine(bank, r.Turn, "b")
	if line := legacy.Lines[bank]; line.WickUsed || line.Tension != 2 || line.Marks != 0 {
		t.Fatal("unbuilt wick altered an old catch", line)
	}
	f.questItem(tavReady, standWatch)
	c := farmPlay{Pull: 1}
	f.tavGuide(r, f.economy.Husbandry.Waters[bank], &c)
	if !strings.HasSuffix(c.Second, "→ 3") {
		t.Fatal("wick prediction missing", c)
	}
	f.drawLine(bank, r.Turn, "b")
	f.drawLine(bank, r.Turn, "b")
	f = reloadOrders(t, f)
	r = f.Lines[bank]
	if !r.WickUsed || r.Tension != 3 || r.Marks != 1 || r.Step != 1 {
		t.Fatal("wick failed to catch", r)
	}
	f.drawLine(bank, r.Turn, "b")
	if line := f.Lines[bank]; line.Tension != 2 || line.Marks != 1 {
		t.Fatal("second wick after reload", line)
	}
	f.questItem("done:"+f.secondToll.pier.fry.Quest.ID, 1)
	f.Marks[fryWindow] = 1
	f.hook(bank)
	r = f.Lines[bank]
	r.Offset, r.Tension = 0, 1
	f.Lines[bank] = r
	f.drawLine(bank, r.Turn, "b")
	if line := f.Lines[bank]; !line.GlassUsed || line.WickUsed || line.Marks != 0 {
		t.Fatal("wick interfered with Fry", line)
	}
	f.Marks["settled:sol"], f.Marks[tavReady] = offerAid, offerAid
	for id, w := range f.economy.Husbandry.Waters {
		for i := range w.Pulls {
			play := farmPlay{}
			f.tavGuide(lineRun{Step: i, Offset: 1}, w, &play)
			want := fmt.Sprintf(f.assay.Float.Forecast, w.Pulls[(i+2)%len(w.Pulls)])
			if i == len(w.Pulls)-1 && play.Detail != "" || i < len(w.Pulls)-1 && !strings.Contains(play.Detail, want) {
				t.Fatal("incorrect next flag", id, i, want, play)
			}
		}
	}
}

func TestTavLegacy(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "sol"))
	pulse(f, fieldCommand{Action: "story:visit:sol"})
	s := f.place(f.assay.Seal.Site)
	f.warp(s.point)
	f.detourHost = s.ID
	f.questItem("settled:sol", offerAid)
	if f.tavCard() != nil {
		t.Fatal("workshop before clearing the mint")
	}
	for _, q := range f.assay.Quests {
		f.questItem("done:"+q.ID, 1)
	}
	delete(f.Marks, "settled:sol")
	if f.tavCard() != nil || f.tavLead() != f.assay.Float.Wait {
		t.Fatal("workshop before Wick Thief decision")
	}
	f.questItem("settled:sol", offerAid)
	f = reloadOrders(t, f)
	f.detourHost = s.ID
	if card := f.tavCard(); card == nil || len(card.Replies) != 2 || f.assayState().Floating != 0 {
		t.Fatal("missing two shells in older cleared mint", card)
	}
}
