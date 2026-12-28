package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const cargoPost = "utility_glasscase_"

func TestGlasscaseMeasures(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(fieldShared, "field_glasscase.json"))
	if err != nil {
		t.Fatal(err)
	}
	var l glasscaseLesson
	if err = json.Unmarshal(raw, &l); err != nil {
		t.Fatal(err)
	}
	d := &l.Freight
	if err = d.prepare(fresh(t)); err != nil {
		t.Fatal(err)
	}
	if len(d.measures) < 10 {
		t.Fatal("no alternative pours")
	}
	for start := range d.measures {
		fill := start
		seen := map[[3]int]bool{}
		for fill != d.Goal {
			step := d.measures[fill]
			if seen[fill] || step == nil || len(step.pours) == 0 || len(step.card.Choices) != len(step.pours)+1 {
				t.Fatal("unrecoverable measures", fill)
			}
			seen[fill] = true
			for _, next := range step.pours {
				if next[0]+next[1]+next[2] != d.Caps[0] {
					t.Fatal("lost glowdew", next)
				}
				for i, n := range next {
					if n < 0 || n > d.Caps[i] {
						t.Fatal("overfilled", next)
					}
				}
			}
			fill = step.pours[step.hint]
		}
	}
}

func TestGlasscaseFreight(t *testing.T) {
	for reward, home := range []string{"fenn", "vara"} {
		f := utilityPilot(t, home, "barrier", -1).f
		_, q, _ := f.currentUtility()
		choose := localResponder(t, &f, cargoPost)
		panel := func(name string) utilityStop {
			t.Helper()
			_, _, s, _ := f.utilityAt(f.place(cargoPost + name))
			return s
		}
		if panel("beam").Site != "" {
			t.Fatal("early measurements")
		}
		f.questItem("done:"+q.ID, 1)
		f.Seed = int64(11 + reward)
		for _, id := range []string{"moon", "wax"} {
			if panel("beam").Value != 1 {
				t.Fatal("bypassed tests")
			}
			choose(id, 0)
			s := panel(id)
			choose(id, (s.Value-5)%3)
			if panel(id).Value != 2 {
				t.Fatal("bad diagnosis cleared freight")
			}
			choose(id, 0)
			choose(id, s.Value-6)
		}
		for n := 0; n < 20 && panel("beam").Value == 4; n++ {
			s := panel("beam")
			choose("beam", len(s.Choices)-1)
			hint := panel("beam").Clue
			found := false
			for i, label := range s.Choices[:len(s.Choices)-1] {
				if strings.Contains(hint, label) {
					stale := choose("beam", i)
					if n == 2 {
						old := panel("beam").Question
						f = reloadOrders(t, f)
						f.reply(stale)
						if panel("beam").Question != old {
							t.Fatal("replayed pour")
						}
					}
					found = true
					break
				}
			}
			if !found {
				t.Fatal("no hint", hint)
			}
		}
		if s := panel("beam"); s.Value != 5 || !strings.Contains(s.Choices[0], "First Aid 25") {
			t.Fatal("no payout", s)
		}
		tape, honey := f.count("honey_wrap"), f.count("honey")
		choose("beam", 2)
		if panel("beam").Value != 5 || tape != f.count("honey_wrap") || honey != f.count("honey") {
			t.Fatal("lost decision")
		}
		stale := choose("beam", reward)
		f = reloadOrders(t, f)
		f.reply(stale)
		if panel("beam").Site != "" || f.count("honey_wrap")-tape != 2*(1-reward) || f.count("honey")-honey != 3*reward {
			t.Fatal("wrong reward")
		}
	}
}

func pilotGlowdew(p *pilgrimage) {
	p.t.Helper()
	start, kills, downs := p.f.Elapsed, p.kills, p.downs
	p.route("camp", "roads", "brine_down")
	p.utilityUse(cargoPost+"beam", 0)
	for _, site := range []string{"wax", "moon"} {
		p.utilityUse(cargoPost+site, 0)
		i := glassAnswer(p.campaign)
		p.tick("reply:" + p.v.Council.Replies[i].ID)
	}
	p.visit(cargoPost + "beam")
	for n, label := range []string{"Vat → Jug", "Jug → Cup", "Cup → Vat", "Jug → Cup", "Vat → Jug", "Jug → Cup", "Cup → Vat"} {
		card := p.v.Council
		if card == nil || !strings.Contains(card.Question, "Vat") {
			p.fail("no gauges")
		}
		found := false
		for _, option := range card.Replies {
			if strings.HasPrefix(option.Label, label) {
				p.tick("reply:" + option.ID)
				found = true
				break
			}
		}
		if !found {
			p.fail("missing transfer " + label)
		}
		if n == 2 {
			p.checkpoint("Three glowdew pours")
			p.visit(cargoPost + "beam")
		}
	}
	if p.v.Council == nil || !strings.Contains(p.v.Council.Question, "four for each") {
		p.fail("no delivery")
	}
	before := p.f.count("honey")
	p.tick("reply:" + p.v.Council.Replies[1].ID)
	if p.f.count("honey")-before != 3 || len(p.v.LootReceipt) == 0 || p.downs != downs {
		p.fail("missing honey")
	}
	p.t.Logf("CL10.2 Hartwood %.1fs kills %d downs %d", p.f.Elapsed-start, p.kills-kills, p.downs-downs)
	p.checkpoint("Glowdew restored")
	p.visit("rowan_back")
}
