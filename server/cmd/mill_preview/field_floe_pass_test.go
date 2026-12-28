package main

import (
	"strings"
	"testing"
)

func pilotIcePass(p *pilgrimage) {
	p.t.Helper()
	start, kills, downs := p.f.Elapsed, p.kills, p.downs
	p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "rime_camp")
	for i, name := range []string{"cairn", "ridge"} {
		p.utilityUse("utility_floe_"+name, 0)
		card := p.v.Council
		if card == nil || len(card.Replies) != 3 {
			p.fail("no readings at " + name)
		}
		safe := []string{"Dry edge · clear ring", "Still bubbles · clear ring"}[i]
		for _, reply := range card.Replies {
			if reply.Label == safe {
				p.tick("reply:" + reply.ID)
				break
			}
		}
		next := p.v.Council
		if next == nil || len(next.Replies) != i+1 {
			p.fail("bad anchor at " + name)
		}
		p.tick("reply:" + next.Replies[0].ID)
		if !p.f.near(p.f.place("utility_floe_cairn")) {
			p.fail("crossing failed")
		}
		p.checkpoint("Ice screw at " + name)
	}
	p.utilityUse("utility_floe_cairn", 0)
	if !p.f.near(p.f.place("utility_floe_ridge")) || p.f.Progress.Size != 3 || p.downs != downs {
		p.fail("party crossing failed")
	}
	for _, at := range p.f.Members[:p.f.Progress.Size] {
		if at.dist(p.f.anchor()) > 6 {
			p.fail("left member behind")
		}
	}
	p.t.Logf("CL07.2 Cloudbreak %.1fs %d kills %d downs", p.f.Elapsed-start, p.kills-kills, p.downs-downs)
	p.visit("rime_back")
}

func TestFloePass(t *testing.T) {
	f := utilityPilot(t, "fenn", "frost", -1).f
	_, q, _ := f.currentUtility()
	const ridge = "utility_floe_ridge"
	site := f.place(ridge)
	if _, ok := f.utilityOption(site); ok {
		t.Fatal("premature rope")
	}
	f.questItem("done:"+q.ID, 1)
	choose := localResponder(t, &f, "utility_floe_")
	read := func(name string) utilityStop {
		t.Helper()
		_, _, s, ok := f.utilityAt(f.place("utility_floe_" + name))
		if !ok {
			t.Fatal("missing ice post", name)
		}
		return s
	}
	for _, name := range []string{"ridge", "cairn"} {
		for _, bad := range []string{"hollow knock", "Wet ledge", "Rising bubbles"} {
			if name == "ridge" && bad == "Wet ledge" || name == "cairn" && bad == "Rising bubbles" {
				continue
			}
			choose(name, 0)
			s := read(name)
			for i, label := range s.Choices {
				if strings.Contains(label, bad) {
					choose(name, i)
					break
				}
			}
			if read(name).Value != 10 || f.Progress.Message == "" {
				t.Fatal("failed ice gave credit", bad)
			}
		}
		stale := choose(name, 0)
		f = reloadOrders(t, f)
		f.reply(stale)
		s := read(name)
		if len(s.Choices) != 3 {
			t.Fatal("lost ice reading")
		}
		for i, label := range s.Choices {
			if strings.HasPrefix(label, "Dry edge") || strings.HasPrefix(label, "Still bubbles · clear") {
				choose(name, i)
				break
			}
		}
		f = reloadOrders(t, f)
		if name == "ridge" {
			choose(name, 0)
			if !f.near(site) || !strings.Contains(f.Progress.Message, "Blue Stair") {
				t.Fatal("crossed without both anchors")
			}
		}
	}
	choose("cairn", 1)
	if !f.near(f.place("utility_floe_cairn")) {
		t.Fatal("stay crossed")
	}
	choose("cairn", 0)
	if !f.near(site) {
		t.Fatal("crossing unavailable")
	}
	choose("ridge", 0)
	if !f.near(f.place("utility_floe_cairn")) {
		t.Fatal("reverse crossing unavailable")
	}
}
