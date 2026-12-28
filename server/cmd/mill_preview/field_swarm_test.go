package main

import (
	"strings"
	"testing"
)

func TestSwarmPaths(t *testing.T) {
	f := fresh(t)
	f.swarmJobs().checkLocalPaths(t)
	if f.pendingSwarm("mira") != nil {
		t.Fatal("invitation before hive rescue")
	}
	if h := f.material(f.swarm.Honey); h.Name == "" || h.Value >= f.swarm.Price {
		t.Fatal("invalid stall price", h)
	}
	for _, r := range f.swarm.Routes {
		if f.material(r.Herb).Name == "" {
			t.Fatal("missing route crop", r.Herb)
		}
	}
}
func TestSwarmScreenLessons(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "mira"))
	f.questItem("done:apiary_quiet", 1)
	row := f.pendingWatch("mira")
	if row == nil || !row.Offer || row.ID != "swarm_eaves_job" {
		t.Fatal("missing invitation", row)
	}
	pulse(f, fieldCommand{Action: row.Action})
	answer := localResponder(t, &f, "swarm_")
	answer("board", 0)
	answer("ribbon", 0)
	if f.swarmState().Traced != 0 {
		t.Fatal("loaded bee led away from hive")
	}
	answer("ribbon", 1)
	answer("eaves", 0)
	answer("shutters", 0)
	n := len(f.Equipment)
	old := answer("board", 0)
	f.reply(old)
	if len(f.Equipment) != n+1 || f.PaidQuests["swarm_eaves_job"].GearID != f.Equipment[n].ID {
		t.Fatal("missing or repeated hood")
	}
	answer("board", 0)
	answer("mason", 1)
	if f.swarmState().Consent {
		t.Fatal("unsafe test approved")
	}
	answer("mason", 0)
	answer("screen", (f.swarmWind(0)+1)%3)
	if _, ok := f.swarmOption(f.place("swarm_screen")); ok {
		t.Fatal("inspection during gust")
	}
	waitFor(t, f, func() bool { return f.swarmState().Gust <= 0 })
	answer("screen", 0)
	if v := f.swarmState(); v.Bursts != 0 || v.Side != "" {
		t.Fatal("dusty cloth passed", v)
	}
	seen := map[string]bool{}
	for i := range 3 {
		side := f.swarmWind(i)
		old = answer("screen", side)
		v := f.swarmState()
		if v.Side != v.Wind || seen[v.Wind] {
			t.Fatal("wind or slide repeated", v)
		}
		seen[v.Wind] = true
		if i == 1 {
			f = reloadOrders(t, f)
			if f.swarmState() != v {
				t.Fatal("gust changed on reload")
			}
		}
		waitFor(t, f, func() bool { return f.swarmState().Gust <= 0 })
		answer("screen", 0)
		f.reply(old)
		if f.swarmState().Bursts != i+1 || f.swarmState().Side != "" {
			t.Fatal("lost clean test")
		}
	}
	answer("mason", 0)
	answer("board", 0)
	if !f.swarmState().Workshop {
		t.Fatal("pattern unavailable")
	}
}
func TestSwarmReturn(t *testing.T) {
	for route, name := range []string{"arch", "roof"} {
		t.Run(name, func(t *testing.T) {
			f := reloadOrders(t, contractParty(t, "mira"))
			for _, id := range []string{"apiary_quiet", "swarm_eaves_job", "swarm_screen_job"} {
				f.questItem("done:"+id, 1)
			}
			pulse(f, fieldCommand{Action: "story:visit:mira"})
			answer := localResponder(t, &f, "swarm_")
			answer("board", 0)
			answer("fork", 1-route)
			answer("fork", 1)
			if f.swarmState().Route != 0 || f.Marks["swarm_plan"] != 0 {
				t.Fatal("committed after review")
			}
			answer("fork", route)
			f = reloadOrders(t, f)
			old := answer("fork", 0)
			f.reply(old)
			if f.swarmState().Route != route+1 {
				t.Fatal("lost plan")
			}
			r := f.swarm.Routes[route]
			other := f.swarm.Routes[1-route]
			if _, ok := f.swarmOption(f.place(other.Path[0].Site)); ok {
				t.Fatal("other route open")
			}
			answer(name, 1-route)
			if f.swarmState().Guided != 0 {
				t.Fatal("incorrect screen installation")
			}
			answer(name, route)
			pulse(f, fieldCommand{Action: "story:leave"})
			f = reloadOrders(t, f)
			row := f.pendingWatch("mira")
			if row == nil || row.Progress != "1 / 3 stops" {
				t.Fatal("missing flight route", row)
			}
			pulse(f, fieldCommand{Action: row.Action})
			f.journalAction("tracking:off")
			answer([]string{"shade", "rail"}[route], 1-route)
			answer("meadow", 0)
			if _, ok := f.swarmOption(f.place("swarm_stall")); ok {
				t.Fatal("premature stall")
			}
			answer("board", 0)
			f = reloadOrders(t, f)
			if !f.swarmState().Open || !f.HideObjective || !strings.Contains(f.PaidQuests["swarm_common"].Loot, r.Name) {
				t.Fatal("garden lost on reload")
			}
			f.Gold = f.swarm.Price
			before := f.count("honey")
			old = answer("stall", 0)
			f.reply(old)
			if f.Gold != 0 || f.count("honey") != before+1 {
				t.Fatal("lost or repeated honey sale")
			}
			f.visitSwarm(f.place("swarm_stall"))
			if c := f.swarmCard(); c == nil || len(c.Replies) != 0 {
				t.Fatal("sale with insufficient funds")
			}
			f.detourHost = ""
			f.Studies = map[string]heroStudy{}
			herb := f.place(r.Path[1].Site)
			if _, ok := f.swarmOption(herb); ok {
				t.Fatal("untrained harvest")
			}
			f.Studies[f.Lineup[f.Leader]] = heroStudy{Primaries: []string{"Herbalism"}}
			if _, ok := f.swarmOption(f.place(other.Path[1].Site)); ok {
				t.Fatal("inactive route harvest")
			}
			f.warp(herb.point)
			before = f.count(r.Herb)
			f.visitSwarm(herb)
			after := f.count(r.Herb)
			f.visitSwarm(herb)
			if after <= before || f.count(r.Herb) != after || f.swarmState().Bloom {
				t.Fatal("incorrect crop or missing cooldown")
			}
			f.Elapsed += f.swarm.Cooldown
			if !f.swarmState().Bloom {
				t.Fatal("garden did not regrow")
			}
		})
	}
}
