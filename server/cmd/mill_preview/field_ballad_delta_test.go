package main

import (
	"strings"
	"testing"
)

const fogPost = "utility_ballad_delta_"

func TestBalladFog(t *testing.T) {
	for seed := range 4 {
		f := utilityPilot(t, "fenn", "song", -1).f
		_, q, _ := f.currentUtility()
		f.Seed = int64(seed + 4)
		if _, ok := f.utilityOption(f.place(fogPost + "quay")); ok {
			t.Fatal("unearned signal")
		}
		f.questItem("done:"+q.ID, 1)
		send := localResponder(t, &f, fogPost)
		send("quay", 0)
		ports := []string{"nursery", "dhow"}
		bank := ports[seed%2]
		tune := fogTune(f.Seed)
		if balladPitch(f.Progress.Message) != tune[2] || f.events[len(f.events)-1].Label != []string{"low", "middle", "high"}[tune[2]] {
			t.Fatal("missing pilot bearing")
		}
		if _, ok := f.utilityOption(f.place(fogPost + ports[1-seed%2])); ok {
			t.Fatal("boat at both landings")
		}
		send("quay", 0)
		if f.events[len(f.events)-1].Label != []string{"low", "middle", "high"}[tune[1]] || !strings.Contains(f.Progress.Message, f.place(fogPost+bank).Name) {
			t.Fatal("missing second note")
		}
		send(bank, tune[0])
		send(bank, tune[2])
		if f.Marks[q.Event+":echo"] != 0 || !strings.Contains(f.Progress.Message, "rocks") {
			t.Fatal("no response to wrong pitch")
		}
		send(bank, tune[0])
		stale := send(bank, tune[1])
		f = reloadOrders(t, f)
		f.reply(stale)
		if f.Marks[q.Event+":echo"] != 2 {
			t.Fatal("stale input")
		}
		send(bank, tune[2])
		send(bank, 1)
		if !f.near(f.place(fogPost + bank)) {
			t.Fatal("left without consent")
		}
		send(bank, 0)
		if !f.near(f.place(fogPost + "quay")) {
			t.Fatal("not home")
		}
		send("quay", 2)
		if f.Marks[q.Event+":run"] != 0 {
			t.Fatal("assignment forced")
		}
		route := seed / 2
		stale = send("quay", route)
		f = reloadOrders(t, f)
		f.reply(stale)
		if _, ok := f.utilityOption(f.place(fogPost + ports[1-route])); ok || f.Marks[q.Event+":run"] != route+1 {
			t.Fatal("both routes open")
		}
		send("quay", 0)
		if !f.near(f.place(fogPost + ports[route])) {
			t.Fatal("wrong route")
		}
		send(ports[route], 0)
		if !f.near(f.place(fogPost + "quay")) {
			t.Fatal("missing return ferry")
		}
	}
}

func pilotFogBoat(p *pilgrimage) {
	p.t.Helper()
	start, kills, downs := p.f.Elapsed, p.kills, p.downs
	p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "sun_camp")
	p.utilityUse(fogPost+"quay", 0)
	v := p.v.Council
	if v == nil {
		p.fail("lost pilot call")
	}
	first := balladPitch(v.Question)
	bank := "nursery"
	if first == 2 {
		bank = "dhow"
	} else if first != 0 {
		p.fail("ambiguous bearing")
	}
	p.tick("reply:" + v.Replies[0].ID)
	p.visit(fogPost + bank)
	v = p.v.Council
	if v == nil || len(v.Replies) != 3 {
		p.fail("no reply pipes at " + bank)
	}
	_, after, found := strings.Cut(v.Question, ", then ")
	second := balladPitch(after)
	if !found || second < 0 || first == second {
		p.fail("missing second note")
	}
	for i, n := range []int{3 - first - second, second, first} {
		p.tick("reply:" + p.v.Council.Replies[n].ID)
		if p.v.Council == nil {
			p.fail("lost skiff")
		}
		if i == 1 {
			p.checkpoint("Fog signal")
			p.visit(fogPost + bank)
			if p.v.Council == nil || len(p.v.Council.Replies) != 3 {
				p.fail("lost notes on reload")
			}
		}
	}
	if len(p.v.Council.Replies) != 2 {
		p.fail("no rescue")
	}
	p.tick("reply:" + p.v.Council.Replies[0].ID)
	p.utilityUse(fogPost+"quay", 1)
	if p.v.Council == nil || !strings.Contains(p.v.Council.Clue, "Dhow Anchorage") {
		p.fail("no divers")
	}
	p.tick("reply:" + p.v.Council.Replies[0].ID)
	if !p.f.near(p.f.place(fogPost + "dhow")) {
		p.fail("missed divers")
	}
	p.checkpoint("Kessa’s run")
	p.utilityUse(fogPost+"dhow", 0)
	if !p.f.near(p.f.place(fogPost+"quay")) || p.f.Progress.Size != 3 || p.downs != downs {
		p.fail("ferry return failed")
	}
	p.t.Logf("CL08.2 fog boat %s %.1fs %d kills %d downs", bank, p.f.Elapsed-start, p.kills-kills, p.downs-downs)
	p.visit("sun_back")
}

func TestBalladRecall(t *testing.T) {
	for seed, bank := range []string{"nursery", "dhow"} {
		t.Run(bank, func(t *testing.T) {
			f := utilityPilot(t, "fenn", "song", -1).f
			_, q, _ := f.currentUtility()
			f.Seed = int64(4 + seed)
			f.questItem("done:"+q.ID, 1)
			send := localResponder(t, &f, fogPost)
			send("quay", 0)
			f = reloadOrders(t, f)
			tune := fogTune(f.Seed)
			stale := send(bank, tune[1])
			card := f.conversation()
			if card == nil || !strings.Contains(card.Question, "No reply") || f.Marks[q.Event+":echo"] != 0 || f.Marks[q.Event+":listen"] != 1 || f.Marks[q.Event+":home"] != 0 {
				t.Fatal("wrong call revealed the answer", card)
			}
			send(bank, tune[2])
			f.reply(stale)
			card = f.conversation()
			if card == nil || !strings.Contains(card.Question, ", then ") || f.Marks[q.Event+":echo"] != 0 || f.events[len(f.events)-1].Label != []string{"low", "middle", "high"}[tune[1]] {
				t.Fatal("lost second pitch or replayed call", card)
			}
			f = reloadOrders(t, f)
			send(bank, tune[0])
			if f.Marks[q.Event+":echo"] != 1 {
				t.Fatal("lost bearing")
			}
			f.Marks[q.Event+":listen"] = 1
			f = reloadOrders(t, f)
			send(bank, tune[2])
			if f.Marks[q.Event+":miss"] != 1 {
				t.Fatal("lost earlier progress")
			}
			for _, note := range tune {
				send(bank, note)
			}
			send(bank, 0)
			if f.Marks[q.Event+":home"] != 1 || !f.near(f.place(fogPost+"quay")) {
				t.Fatal("rescue unavailable")
			}
		})
	}
}
