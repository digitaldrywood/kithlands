package main

import (
	"strings"
	"testing"
)

const keeperPost = "utility_springhead_"
const ashWell = keeperPost + "ash"

func TestSpringheadDistrict(t *testing.T) {
	f := utilityPilot(t, "mira", "spring", -1).f
	_, q, _ := f.currentUtility()
	if _, ok := f.utilityOption(f.place(ashWell)); ok {
		t.Fatal("premature cistern")
	}
	f.questItem("done:"+q.ID, 1)
	choose := localResponder(t, &f, keeperPost)
	choose("pit", 0)
	choose("pit", 0)
	choose("ash", 0)
	if f.Marks[q.Event+":samples"] != 2 || f.Marks[q.Event+":clear"] != 0 {
		t.Fatal("single feeder accepted")
	}
	f = reloadOrders(t, f)
	choose("flue", 0)
	answer := int(uint64(f.Seed) % 2)
	stale := choose("ash", 1-answer)
	if f.Marks[q.Event+":clear"] != 0 {
		t.Fatal("oil through screen")
	}
	choose("ash", answer)
	f.reply(stale)
	f = reloadOrders(t, f)
	if v := f.frame(false).Utility; v[ashWell] != 10 || v[keeperPost+"pit"] != 0 {
		t.Fatal("filters lost", v)
	}
	choose("ash", 0)
	if f.Refill[ashWell] > f.Elapsed {
		t.Fatal("full party drained basin")
	}
	f.Progress.HP[f.Leader] = 1
	before := f.member(f.Progress, f.Leader).MaxHP
	stale = choose("ash", 0)
	if f.Progress.HP[f.Leader] != 1+(before*25+50)/100 || f.Refill[ashWell] != f.Elapsed+300 {
		t.Fatal("wrong wash", f.Progress.HP, f.Refill[ashWell])
	}
	f = reloadOrders(t, f)
	f.reply(stale)
	f.Mana[f.Leader] = 10
	stale = choose("ash", 0)
	if f.Mana[f.Leader] != 10 || f.frame(false).Utility[ashWell] != 12 {
		t.Fatal("refill lost")
	}
	f.Elapsed = f.Refill[ashWell]
	f.reply(stale)
	choose("ash", 1)
	if f.Mana[f.Leader] != 35 || !strings.Contains(f.Progress.Message, "25 mana") {
		t.Fatal("mana", f.Mana, f.Progress.Message)
	}
}

func TestSpringheadParty(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(f.rules.Levels[9])
	f.rest(&f.Progress)
	f.Leader = healer
	_, q, ok := f.currentUtility()
	if !ok || q.ID != "dyers_daughter_mira" {
		t.Fatal("wrong company", f.Lineup, q.ID)
	}
	f.questItem("done:"+q.ID, 1)
	f.questItem(q.Event+":clear", 1)
	site := f.place(ashWell)
	f.warp(site.point)
	f.Mana = [3]float64{3, 93, 6}
	f.Members[tank] = site.point.sub(point{X: 9})
	f.Progress.HP[striker] = 0
	f.useSite(site.ID)
	f.interact()
	card := f.conversation()
	if card == nil || len(card.Replies) != 3 {
		t.Fatal("no basin")
	}
	action := "reply:" + card.Replies[1].ID
	f.Foes[0].Chasing = true
	f.reply(action)
	if f.Mana[healer] != 6 || f.Refill[ashWell] > f.Elapsed {
		t.Fatal("recovered under attack")
	}
	f.Foes[0].Chasing = false
	f.reply(action)
	if f.Mana != [3]float64{3, 93, 31} || f.Progress.HP[striker] != 0 {
		t.Fatal("recovered out of range or fallen", f.Mana, f.Progress.HP)
	}
}

func pilotCistern(p *pilgrimage) {
	p.t.Helper()
	start, kills, downs := p.f.Elapsed, p.kills, p.downs
	p.route("camp", "roads", "brine_down", "rowan_down", "clinker_camp")
	p.utilityUse(keeperPost+"flue", 0)
	p.checkpoint("Flue rubbing")
	p.utilityUse(keeperPost+"pit", 0)
	p.visit(ashWell)
	card := p.v.Council
	if card == nil || len(card.Replies) != 2 {
		p.fail("missing samples")
	}
	west, _, ok := strings.Cut(card.Question, "Charcoal Pit")
	if !ok {
		p.fail("no pit reading")
	}
	answer := 0
	if strings.Contains(west, "Grease") {
		answer = 1
	}
	p.tick("reply:" + card.Replies[answer].ID)
	if p.v.Utility[ashWell] != 10 || p.v.Council == nil {
		p.fail("cistern still tainted")
	}
	p.tick("reply:" + p.v.Council.Replies[2].ID)
	if p.f.Mana[tank] >= fieldMaxMana {
		p.tick("guard")
	}
	before := p.f.Mana
	p.utilityUse(ashWell, 1)
	if p.v.Utility[ashWell] != 12 || p.downs > downs {
		p.fail("no recovery after sampling")
	}
	p.t.Logf("CL09.2 Bellows Deep %.1fs kills %d downs %d mana %.1f to %.1f", p.f.Elapsed-start, p.kills-kills, p.downs-downs, before, p.f.Mana)
	p.checkpoint("Cistern recovery")
	if p.v.Utility[ashWell] != 12 {
		p.fail("no refill on reload")
	}
	p.visit("clinker_back")
}
