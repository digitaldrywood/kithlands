package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func puzzleStation(t *testing.T, d storyDef, v fieldFrame) string {
	t.Helper()
	view := v.Detour
	p := d.Detour
	if view.Status != "active" || p.Mode != "order" && p.Mode != "links" && p.Mode != "survey" {
		if len(view.Stations) != 0 || view.MapClue != "" {
			t.Fatal("unexpected puzzle stations", view)
		}
		return view.Destination
	}
	stations := []string{stopID(d.ID, 1), stopID(d.ID, 2), stopID(d.ID, 3)}
	q := v.Quests[0]
	objective := p.Puzzle
	if p.Mode == "survey" {
		objective = p.Survey
		for i := len(stations) - 1; i >= 0; i-- {
			if view.Lit&(1<<i) != 0 {
				stations = slices.Delete(stations, i, i+1)
			}
		}
	}
	if view.MapClue == "" || view.MapClue != p.MapClue || view.Destination != "" || !slices.Equal(view.Stations, stations) || q.ID != detourID(d.ID) || q.Action != "" || q.Objective != objective || objective == "" || !strings.Contains(q.Description, p.Help) {
		t.Fatalf("expected a clue and available stations, got %+v and %+v", view, q)
	}
	if p.Mode == "survey" {
		return stations[0]
	}
	if p.Mode == "order" {
		notes := map[string][]string{
			"brin": {"Release the brake", "Lower the cage", "Catch the cart"},
			"fenn": {"Low buoy", "High buoy", "Low buoy", "Middle buoy"},
		}[d.ID]
		for n, name := range notes {
			if q.Progress == fmt.Sprintf("%d / %d", n, len(notes)) {
				for i, stop := range p.Stops[1:] {
					if stop.Name == name {
						return stations[i]
					}
				}
			}
		}
		t.Fatal("unrecognized call", q.Progress)
	}
	priority := []int{0, 1, 2}
	if d.ID == "rook" {
		priority = []int{0, 2, 1}
	}
	for _, i := range priority {
		if view.Lit&(1<<i) == 0 {
			return stations[i]
		}
	}
	t.Fatal("unreachable lights", view.Lit)
	return ""
}

// Use normal actions and the server clock. These routes are optional, even on
// a new character with no advanced skills, currency or party.
func TestDetourCampaign(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		if len(d.Detour.Rewards) != 2 {
			t.Fatal("expected two prizes for", d.ID)
		}
		for _, prize := range d.Detour.Rewards {
			t.Run(d.ID+"/"+prize.Slot, func(t *testing.T) {
				c := campaign{t: t, f: fresh(t), low: 100}
				c.tick("story:" + d.ID)
				runErrand(t, testGame(t), d, &c, prize.Slot, false)
				key := detourID(d.ID)
				local := c.f.frame(false).Quests[0]
				if !local.Done || local.ID != key || local.Reward == "" || !c.f.storyAction("story:leave") {
					t.Fatal("could not leave after hand-in", local)
				}
				f := reloadOrders(t, c.f)
				v := f.frame(false)
				found := 0
				for _, row := range v.Quests {
					if row.ID != key {
						continue
					}
					found++
					if !row.Done || row.Action != "" || row.Reward != local.Reward || row.Description != strings.Replace(local.Description, "\n"+d.Detour.OpeningLead, "", 1) {
						t.Fatal("lost outcome away from home", local, row)
					}
				}
				if found != 1 || v.Detour != nil || v.Guidance == key || v.Pinned == key {
					t.Fatal("expected one inactive journal record after departure", found, v.Guidance, v.Pinned)
				}
			})
		}
	}
}

func TestDetourFounders(t *testing.T) {
	for _, hero := range fresh(t).heroes {
		for _, path := range hero.Paths {
			t.Run(hero.ID+"_"+path, func(t *testing.T) {
				g := testGame(t)
				g.chooseFounder = true
				f, err := g.newField(fieldShared, "")
				if err != nil {
					t.Fatal(err)
				}
				c := campaign{t: t, f: f, low: 100}
				c.tick("create:" + hero.ID + ":" + path)
				if c.v.Creating || c.v.Level != 1 || f.hero(hero.ID).ClassID != path {
					t.Fatal("incorrect starting career", c.v.Message)
				}
				runErrand(t, g, f.story(hero.ID), &c, "", false)
			})
		}
	}
}

func runErrand(t *testing.T, g *game, d storyDef, c *campaign, slot string, stopAtReward bool) {
	t.Helper()
	key := detourID(d.ID)
	host := c.f.place(stopID(d.ID, 0))
	c.f.visitDetour(host)
	if c.f.Marks[key] != 0 {
		t.Fatal("remote visit accepted")
	}
	reload := func() {
		t.Helper()
		s := filepath.Join(t.TempDir(), "checkpoint.json")
		if err := c.f.save(s); err != nil {
			t.Fatal(err)
		}
		old := c.f.trail(d)
		var err error
		c.f, err = g.newField(fieldShared, s)
		if err != nil {
			t.Fatal(err)
		}
		if got := c.f.trail(d); got != old {
			t.Fatalf("reload %+v -> %+v", old, got)
		}
		c.v = c.f.frame(false)
	}
	reloaded := false
	paidOnce := false
	for range 240 {
		if c.v.Detour == nil {
			t.Fatal("lost mission", c.v.Message)
		}
		if c.v.Detour.Complete {
			break
		}
		if c.v.Combat {
			c.fight()
			continue
		}
		if len(c.f.path) > 0 || c.f.pending != "" || c.v.Remaining > 0 {
			c.turn("")
			continue
		}
		if !reloaded && c.f.trail(d).count > 0 {
			reload()
			reloaded = true
		}
		if card := c.f.conversation(); card != nil && card.Quest == d.Detour.Name && len(card.Replies) > 0 && !strings.HasSuffix(card.Replies[0].ID, ":hint") {
			if card.Errand == nil || card.Errand.Status != "ready" {
				c.turn("reply:" + card.Replies[0].ID)
				continue
			}
			if row := c.v.Quests[0]; !row.Ready || !strings.Contains(row.Objective, "Return to "+d.Detour.Host) || !strings.Contains(row.Objective, host.Name) || row.TurnInPlace != host.Name || row.Action != "use:"+host.ID {
				t.Fatal("missing return directions", row)
			}
			if stopAtReward {
				return
			}
			if paidOnce {
				t.Fatal("host offered another payout")
			}
			reopen := func(status string) *councilCard {
				t.Helper()
				reload()
				if !c.f.near(c.f.place(host.ID)) {
					t.Fatal("lost host on reload", host.ID)
				}
				c.turn("use:" + host.ID)
				got := c.f.conversation()
				if got == nil || got.Quest != d.Detour.Name || got.Errand == nil || got.Errand.Status != status {
					t.Fatalf("expected %s on return, got %+v", status, got)
				}
				return got
			}
			if slot != "" {
				offer := card.Errand
				card = reopen("ready")
				if card.Errand.XP != offer.XP || card.Errand.Gold != offer.Gold || !slices.Equal(card.Errand.Choices, offer.Choices) {
					t.Fatal("reward offer changed on reload")
				}
			}
			payErrand(t, c, d, card, slot, reopen)
			paidOnce = true
		} else if card != nil && card.Brush {
			c.turn(brushReply(t, d, c.f.trail(d).next, card))
		} else if site := c.f.place(puzzleStation(t, d, c.v)); !c.f.near(site) {
			c.input(fieldCommand{Go: true, point: site.point})
		} else {
			c.turn("use:" + site.ID)
		}
	}
	if !reloaded || !paidOnce || c.v.Detour == nil || !c.v.Detour.Complete || c.f.Chapters[d.ID] != 0 || c.v.Pinned == key {
		t.Fatalf("blocked %+v by %v after %d ticks %s, quest %+v", c.f.trail(d), c.f.anchor(), c.ticks, c.v.Message, c.v.Quests[0])
	}
	gold := c.f.Gold
	c.f.visitDetour(host)
	if c.f.Gold != gold || c.f.PaidQuests[key].Gold != d.Detour.Gold || c.f.material(d.Detour.Item).Name == "" {
		t.Fatal("bad reward", gold, d.Detour.Item)
	}
	t.Logf("%s completed in %d ticks, %d actions, %.1fm", d.Detour.Name, c.ticks, c.actions, c.walked)
}

func payErrand(t *testing.T, c *campaign, d storyDef, card *councilCard, slot string, reopen func(string) *councilCard) {
	t.Helper()
	key := detourID(d.ID)
	offer := card.Errand
	i := 0
	if slot != "" {
		i = slices.IndexFunc(offer.Choices, func(choice errandChoice) bool { return choice.ID == slot })
	}
	if i < 0 || i >= len(offer.Choices) || i >= len(card.Replies) {
		t.Fatal("missing quest prize", slot)
	}
	choice := offer.Choices[i]
	action := "reply:" + card.Replies[i].ID
	xp, gold := c.f.Progress.XP, c.f.Gold
	gear, goods := len(c.f.Equipment), c.f.count(d.Detour.Item)
	c.turn(action)
	paid := c.f.PaidQuests[key]
	check := func() {
		t.Helper()
		if paid.Name != d.Detour.Name || paid.Gold != offer.Gold || paid.XP != offer.XP || c.f.PaidQuests[key] != paid || c.f.Gold-gold != paid.Gold || c.f.Progress.XP-xp != paid.XP {
			t.Fatalf("offered %+v, recorded %+v, received %d XP and %d gold", offer, paid, c.f.Progress.XP-xp, c.f.Gold-gold)
		}
		if c.f.count(d.Detour.Item) != goods+2 || len(c.f.Equipment) != gear+1 || !slices.ContainsFunc(c.f.Equipment, func(item fieldItem) bool {
			return item.ID == "gear-"+key && item.Slot == choice.ID && item.Name == choice.Name
		}) {
			t.Fatal("missing or duplicated materials or gear", choice.Name)
		}
	}
	check()
	receipt := c.f.detourCard()
	if receipt == nil || receipt.Errand.GearID != "gear-"+key || receipt.Errand.GearBag == "" {
		t.Fatal("missing gear link after hand-in", key)
	}
	if slot != "" {
		done := reopen("done")
		if done.Errand.GearID != receipt.Errand.GearID || done.Errand.GearBag != receipt.Errand.GearBag {
			t.Fatal("lost equipment link on reload", key)
		}
		if done.Errand.Received != choice.Name || len(done.Replies) != 0 {
			t.Fatal("wrong prize on return", done.Errand)
		}
		check()
		c.turn(action)
		check()
	}
}

// Also cover the unchosen survey branches and the return trip from each
// outpost, which are not guaranteed to appear in the assisted playthrough.
func TestDetourPaths(t *testing.T) {
	f := fresh(t)
	for _, d := range f.storyDefs {
		for i := range d.Detour.Stops {
			s := f.place(stopID(d.ID, i))
			if q, _ := f.mesh.project(s.point); q.dist(s.point) > .001 {
				t.Errorf("%s off the walkable floor", s.ID)
			}
			for _, pair := range [][2]point{{d.Start, s.point}, {s.point, d.Start}} {
				start, end := pair[0], pair[1]
				for _, step := range f.mesh.route(start, end) {
					if !f.mesh.clear(start, step) {
						t.Errorf("%s blocked at %v -> %v", s.ID, start, step)
					}
					start = step
				}
				if start.dist(end) > .01 {
					t.Errorf("%s unreachable from %v", s.ID, pair[0])
				}
			}
		}
	}
}

func TestDetourSurveyJournal(t *testing.T) {
	for _, id := range []string{"kest", "sol"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + id)
			d := f.story(id)
			p := d.Detour
			visit := func(n int) {
				site := f.place(stopID(id, n))
				f.warp(site.point)
				f.visitDetour(site)
			}
			visit(0)
			offer := f.detourCard().Errand.Bonus
			f.reply("reply:detour:" + id + ":accept")
			journal := f.frame(false).Quests[0].Description
			for _, stop := range p.Stops[1:] {
				line := fmt.Sprintf("%s · %s · Farming %d", stop.Name, f.material(stop.Refuge).Name, f.refugeSeed(stop.Refuge).Level)
				if strings.Count(offer, line) != 1 || strings.Count(journal, line) != 1 {
					t.Fatal("missing seed requirement", line, offer, journal)
				}
			}
			first, second := p.Tasks[0].Action, p.Tasks[1].Action
			expected := [3]string{first, first, first}
			for _, n := range []int{3, 1, 2, 1, 3} {
				visit(n)
				if expected[n-1] == first {
					expected[n-1] = second
				} else {
					expected[n-1] = "Completed"
				}
				v := f.frame(false)
				if expected[2] == "Completed" {
					if v.Detour.Status != "ready" || v.Detour.Work != "" || !strings.Contains(v.Quests[0].Description, p.Ready) || strings.Contains(v.Quests[0].Description, p.Help) {
						t.Fatal("stale work after choosing a refuge", v.Quests[0])
					}
					continue
				}
				puzzleStation(t, d, v)
				visit(0)
				card := f.detourCard()
				if card == nil || card.Errand.Work != v.Detour.Work || !strings.Contains(v.Quests[0].Description, card.Errand.Bonus) {
					t.Fatal("host and journal disagree", v.Detour, card)
				}
				for i, stop := range p.Stops[1:] {
					complete := expected[i] == "Completed"
					line := stop.Name + " · " + expected[i]
					seed := stop.Name + " · " + f.material(stop.Refuge).Name
					if !strings.Contains(v.Detour.Work, line) || !strings.Contains(v.Quests[0].Description, line) || strings.Contains(card.Errand.Bonus, seed) == complete {
						t.Fatal("incorrect survey record", line, seed, v.Quests[0])
					}
				}
			}
		})
	}
}

func TestDetourSurveyRefuges(t *testing.T) {
	for _, id := range []string{"kest", "sol"} {
		for route := range 6 {
			spared := route%3 + 1
			interleaved := route >= 3
			t.Run(fmt.Sprintf("%s/spare_%d/interleaved_%t", id, spared, interleaved), func(t *testing.T) {
				f := fresh(t)
				f.storyAction("story:" + id)
				d := f.story(id)
				p := d.Detour
				host := f.place(stopID(id, 0))
				prefix := "reply:detour:" + id + ":"
				before := map[string]int{}
				for _, stop := range p.Stops[1:] {
					if _, exists := before[stop.Refuge]; exists || stop.Refuge == "" || stop.Refuge == p.Item {
						t.Fatalf("expected distinct refuge materials, got %+v", p.Stops)
					}
					before[stop.Refuge] = f.count(stop.Refuge)
				}
				reload := func() {
					t.Helper()
					path := filepath.Join(t.TempDir(), "survey.json")
					if err := f.save(path); err != nil {
						t.Fatal(err)
					}
					loaded, err := testGame(t).newField(fieldShared, path)
					if err != nil {
						t.Fatal(err)
					}
					f = loaded
				}
				bonus := p.Stops[spared].Refuge
				check := func(paid bool) {
					t.Helper()
					for item, want := range before {
						if paid && item == bonus {
							want++
						}
						if got := f.count(item); got != want {
							t.Fatalf("%s count %d, want %d with %s spared and paid=%t", item, got, want, p.Stops[spared].Name, paid)
						}
					}
				}
				f.warp(host.point)
				f.visitDetour(host)
				f.reply(prefix + "accept")
				second := (spared+1)%3 + 1
				if interleaved {
					site := f.place(stopID(id, second))
					f.warp(site.point)
					f.visitDetour(site)
				}
				for _, n := range []int{spared%3 + 1, second} {
					frame := f.frame(false)
					if frame.Detour.Roost != "" {
						t.Fatal("nest before the second station was marked")
					}
					puzzleStation(t, d, frame)
					if n == second {
						completed := f.place(stopID(id, spared%3+1))
						hint := f.detourSiteHint(completed)
						if !strings.Contains(hint, p.Stops[spared].Name) || !strings.Contains(hint, p.Stops[second].Name) || slices.Contains(frame.Detour.Stations, completed.ID) {
							t.Fatal("expected both remaining choices", hint, frame.Detour.Stations)
						}
					}
					site := f.place(stopID(id, n))
					f.warp(site.point)
					for i := f.Marks["work:"+site.ID]; i < len(p.Tasks); i++ {
						if n == second && i == len(p.Tasks)-1 {
							reload()
							options := f.frame(false).Nearby
							index := slices.IndexFunc(options, func(o fieldOption) bool { return o.ID == site.ID })
							want := fmt.Sprintf("Spare %s\n%s · Farming %d", p.Stops[spared].Name, f.material(bonus).Name, f.refugeSeed(bonus).Level)
							if index < 0 || options[index].Preview != want {
								t.Fatalf("last choice after reload %v, want %q", options, want)
							}
						}
						f.visitDetour(site)
						if i == 0 && f.trail(d).count == 1 && (!strings.Contains(f.Progress.Message, p.Stops[spared].Name) || !strings.Contains(f.Progress.Message, f.material(bonus).Name)) {
							t.Fatal("missing last choice preview", f.Progress.Message)
						}
					}
					check(false)
				}
				reload()
				checkNest := func() {
					t.Helper()
					v := f.frame(false)
					if v.Detour.Roost != stopID(id, spared) || !strings.Contains(v.Quests[0].Description, p.Nest+" "+p.Stops[spared].Name) {
						t.Fatal("wrong nest after reload", v.Detour, v.Quests[0])
					}
					want := fmt.Sprintf("%s (Farming %d)", f.material(bonus).Name, f.refugeSeed(bonus).Level)
					if v.Detour.Status == "ready" && !strings.Contains(v.Quests[0].Reward, want) {
						t.Fatalf("return journal missing %q after reload: %s", want, v.Quests[0].Reward)
					}
				}
				checkNest()
				if v := f.frame(false).Detour; v.Status != "ready" || v.Lit != 7^(1<<(spared-1)) || v.Destination != host.ID || len(v.Stations) != 0 {
					t.Fatalf("wrong return route %+v", v)
				}
				if _, ok := f.siteAction(f.place(stopID(id, spared))); ok {
					t.Fatal("third stop still usable")
				}
				f.warp(host.point)
				f.visitDetour(host)
				check(false)
				c := f.conversation()
				if c == nil || c.Errand == nil || len(c.Errand.Choices) != 2 {
					t.Fatal("missing survey turn-in", c)
				}
				name := f.material(bonus).Name
				if !strings.Contains(c.Errand.Bonus, name) || !strings.Contains(c.Errand.Bonus, p.Stops[spared].Name) {
					t.Fatal("wrong refuge preview", c.Errand.Bonus)
				}
				claim := prefix + "complete:" + c.Errand.Choices[0].ID
				f.reply(claim)
				check(true)
				reload()
				check(true)
				checkNest()
				f.warp(host.point)
				f.visitDetour(host)
				if got := f.conversation().Errand; got.Status != "done" || got.Bonus != c.Errand.Bonus || !strings.Contains(f.Recent[0].Loot, name) {
					t.Fatal("incorrect refuge receipt", got)
				}
				f.reply(claim)
				check(true)
				delete(f.Marks, "refuge:"+detourID(id))
				if got := f.conversation().Errand; got.Bonus != "" {
					t.Fatal("old turn-in shows an unearned bonus", got)
				}
				seed := f.refugeSeed(bonus)
				f.Trades["Farming"] = 5 * (seed.Level - 1)
				f.sow("plot", seed.ID)
				if seed.ID == "" || f.Beds["plot"].ID != seed.ID || f.count(bonus) != before[bonus] {
					t.Fatal("could not plant survey seeds", seed, f.Progress.Message)
				}
			})
		}
	}
}

func TestDetourRequestedHint(t *testing.T) {
	for _, id := range []string{"rook", "vara", "brin", "fenn"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + id)
			d := f.story(id)
			host := f.place(stopID(id, 0))
			f.warp(host.point)
			f.visitDetour(host)
			f.reply("reply:detour:" + id + ":accept")
			next := f.trail(d).next
			hint := "Try next • " + d.Detour.Stops[next].Name
			if strings.Contains(f.frame(false).Quests[0].Description, hint) {
				t.Fatal("revealed an unrequested hint")
			}
			f.visitDetour(host)
			f.reply("reply:detour:" + id + ":hint")
			if f.Progress.Message != d.Detour.Host+" • "+hint {
				t.Fatal(f.Progress.Message)
			}
			path := filepath.Join(t.TempDir(), "hint.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			g, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			v := g.frame(false)
			q := v.Quests[0]
			if !strings.Contains(q.Description, hint) || strings.Contains(q.Description, "for a hint") || q.Action != "" || v.Detour.Destination != "" {
				t.Fatal("expected one saved clue and manual travel", q)
			}
			if id == "brin" {
				next = next%3 + 1
			}
			station := g.place(stopID(id, next))
			g.warp(station.point)
			g.visitDetour(station)
			if row := g.frame(false).Quests[0]; strings.Contains(row.Description, "Try next") || !strings.Contains(row.Description, "for a hint") {
				t.Fatal("clue survived the next attempt", row)
			}
		})
	}
}

func TestDetourMistakes(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		if d.Detour.Mode != "order" && d.Detour.Mode != "links" {
			continue
		}
		f := fresh(t)
		f.storyAction("story:" + d.ID)
		visit := func(n int) {
			s := f.place(stopID(d.ID, n))
			f.warp(s.point)
			f.visitDetour(s)
		}
		visit(0)
		f.reply("reply:detour:" + d.ID + ":accept")
		visit(f.trail(d).next)
		visit(1 + f.trail(d).next%3)
		if d.Detour.Mode == "order" && f.trail(d).count != 0 {
			t.Fatal("incorrect sequence accepted", d.ID)
		}
		for range 5 {
			if f.trail(d).ready {
				break
			}
			visit(f.trail(d).next)
		}
		if !f.trail(d).ready {
			t.Fatal("unrecoverable puzzle", d.ID)
		}
	}
}

func TestDetourRetryClues(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		p := d.Detour
		if p.Mode != "order" {
			continue
		}
		for step, wanted := range p.Sequence {
			for wrong := 1; wrong <= 3; wrong++ {
				if wrong == wanted {
					continue
				}
				t.Run(fmt.Sprintf("%s/%d/%d", d.ID, step, wrong), func(t *testing.T) {
					f := fresh(t)
					f.storyAction("story:" + d.ID)
					visit := func(n int) {
						site := f.place(stopID(d.ID, n))
						f.warp(site.point)
						f.visitDetour(site)
					}
					visit(0)
					f.reply("reply:detour:" + d.ID + ":accept")
					for _, n := range p.Sequence[:step] {
						visit(n)
					}
					visit(wrong)
					first := p.Stops[p.Sequence[0]].Name
					clue := fmt.Sprintf("Missed step %d • %s", step+1, p.Retries[step])
					restart := "Start again • " + first + "\n" + clue
					if f.Progress.Message != restart || f.trail(d).count != 0 || f.trail(d).mask != 0 {
						t.Fatal("missing feedback", f.Progress.Message)
					}
					path := filepath.Join(t.TempDir(), "retry.json")
					if err := f.save(path); err != nil {
						t.Fatal(err)
					}
					var err error
					f, err = testGame(t).newField(fieldShared, path)
					if err != nil {
						t.Fatal(err)
					}
					v := f.frame(false)
					puzzleStation(t, d, v)
					if !strings.HasPrefix(v.Quests[0].Description, restart) || v.Detour.Work != "" {
						t.Fatal("lost clue or kept previous sequence", v.Quests[0])
					}
					visit(0)
					if card := f.detourCard(); card == nil || card.Clue != restart {
						t.Fatal("missing restart at host")
					}
					f.reply("reply:detour:" + d.ID + ":hint")
					hint := "Try next • " + first
					card := f.detourCard()
					if card == nil || card.Errand.Work != hint || card.Clue != "Start again\n"+clue {
						t.Fatal("hint disagrees with restart", card)
					}
					text := f.frame(false).Quests[0].Description
					if !strings.Contains(text, hint+"\nStart again\n"+clue) {
						t.Fatal("journal disagrees with hint", text)
					}
					visit(p.Sequence[0])
					if f.trail(d).count != 1 || strings.Contains(f.frame(false).Quests[0].Description, clue) {
						t.Fatal("retry clue retained after restarting")
					}
				})
			}
		}
	}
}

func TestDetourSequenceRecord(t *testing.T) {
	for id, record := range map[string]string{"fenn": "Low · High · Low", "brin": "Brake released · Cage lowered"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + id)
			d := f.story(id)
			visit := func(n int) {
				s := f.place(stopID(id, n))
				f.warp(s.point)
				f.visitDetour(s)
			}
			visit(0)
			f.reply("reply:detour:" + id + ":accept")
			for _, n := range d.Detour.Sequence[:len(d.Detour.Sequence)-1] {
				visit(n)
			}
			path := filepath.Join(t.TempDir(), "sequence.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			var err error
			f, err = testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			v := f.frame(false)
			if v.Detour.Work != record || !strings.HasPrefix(v.Quests[0].Description, record+"\n") || v.Detour.Destination != "" {
				t.Fatal("lost sequence or revealed answer", v.Detour, v.Quests[0])
			}
			visit(0)
			if card := f.detourCard(); card == nil || card.Errand.Work != record {
				t.Fatal("host forgot sequence")
			}
			f.reply("reply:detour:" + id + ":hint")
			want := record + "\nTry next • " + d.Detour.Stops[f.trail(d).next].Name
			checkHint := func() {
				t.Helper()
				card := f.detourCard()
				if card == nil || card.Errand.Work != want || len(card.Replies) != 0 {
					t.Fatal("missing sequence or saved hint", card)
				}
			}
			checkHint()
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			f, err = testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			visit(0)
			checkHint()
			visit(1 + f.trail(d).next%3)
			if v := f.frame(false); v.Detour.Work != "" || strings.Contains(v.Quests[0].Description, record) || v.Detour.Lit != 0 {
				t.Fatal("stale sequence", v.Detour)
			}
			visit(0)
			if card := f.detourCard(); card == nil || card.Errand.Work != "" || len(card.Replies) != 1 {
				t.Fatal("stale host hint", card)
			}
		})
	}
}

func TestOpeningPriority(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			home := f.frame(false).Quests[0].ID
			f.journalAction("pin:" + home)
			f.storyAction("story:" + d.ID)
			host := f.place(stopID(d.ID, 0))
			f.warp(host.point)
			f.visitDetour(host)
			f.reply("reply:detour:" + d.ID + ":accept")
			key := detourID(d.ID)
			before := f.trail(d)
			if !before.active || f.frame(false).Guidance != key {
				t.Fatal("missing tracked errand")
			}
			track := "pin:story:" + d.ID
			at := f.anchor()
			f.journalAction("tracking:off")
			f.journalAction(track + "_other")
			if !f.HideObjective || f.journalView().Pinned != key {
				t.Fatal("an unrelated story changed tracking")
			}
			for range 2 {
				view := pulse(f, fieldCommand{Action: track})
				if view.Guidance != "@story" || view.HideObjective || view.Pinned != home || !view.Story.Offer || f.anchor() != at || len(f.path) != 0 || f.trail(d) != before {
					t.Fatal("tracking an offer displaced the Vale pin, moved, accepted or lost progress", view.Guidance, view.Pinned)
				}
			}
			f.journalAction("pin:" + key)
			f.warp(f.place(d.stepID(0)).point)
			f.advanceStory(d.stepID(0), false)
			offer := f.openingCard(d)
			if offer == nil || offer.Replies[0].Label != "Accept and track" {
				t.Fatal("missing switch notice")
			}
			f.reply("reply:" + offer.Dismiss)
			if f.frame(false).Guidance != key {
				t.Fatal("declining displaced the errand")
			}
			f.advanceStory(d.stepID(0), false)
			f.reply("reply:" + offer.Replies[0].ID)
			v := f.frame(false)
			if v.Guidance != "@story" || v.Story.Objective != d.Steps[1][1] || v.Pinned != home || f.trail(d) != before {
				t.Fatal("lost quest progress or wrong objective", v.Guidance, v.Story.Objective, v.Pinned)
			}
			f.journalAction("pin:" + key)
			if f.frame(false).Guidance != key {
				t.Fatal("cannot resume errand")
			}
			f.journalAction(track)
			f = reloadOrders(t, f)
			v = f.frame(false)
			if v.Guidance != "@story" || v.Pinned != home || v.Story.Offer || f.trail(d) != before || v.Story.Objective != d.Steps[1][1] {
				t.Fatal("main story pin did not survive reload", v.Guidance, v.Pinned)
			}
		})
	}
}

func TestDetourPin(t *testing.T) {
	f := fresh(t)
	home := f.frame(false).Quests[0].ID
	f.journalAction("pin:" + home)
	f.storyAction("story:alden")
	if f.frame(false).Pinned != home {
		t.Fatal("initial Vale pin lost")
	}
	id := detourID("alden")
	f.journalAction("pin:" + id)
	if f.frame(false).Pinned != id {
		t.Fatal("homeland pin missing")
	}
	f.journalAction("pin:auto")
	if f.frame(false).Pinned != home {
		t.Fatal("unpin cleared Vale pin")
	}
	f.journalAction("pin:" + id)
	f.storyAction("story:leave")
	if f.frame(false).Pinned != home {
		t.Fatal("return cleared Vale pin")
	}
	f.storyAction("story:alden")
	if f.frame(false).Pinned != id {
		t.Fatal("return to homeland lost pin")
	}
}

func TestDetourCargoReload(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		if d.Detour.Mode != "ferry" {
			continue
		}
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			host := f.place(stopID(d.ID, 0))
			f.warp(host.point)
			f.visitDetour(host)
			f.reply("reply:detour:" + d.ID + ":accept")
			next := host.ID
			if d.Detour.Spring != nil {
				next = stopID(d.ID, 1)
			} else if d.Detour.Bakery != nil {
				f.Marks["load:"+detourID(d.ID)] = 1
				next = workID(d.ID, 0)
			}
			path := filepath.Join(t.TempDir(), "delivery.json")
			for _, want := range []string{d.ID, ""} {
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				loaded, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				f = loaded
				view := f.frame(false).Detour
				if view == nil || view.Cargo != want {
					t.Fatalf("expected cargo %q after reload, got %+v", want, view)
				}
				if want != "" {
					stop := f.place(view.Destination)
					f.warp(stop.point)
					f.visitDetour(stop)
				} else if view.Lit != 1 || view.Destination != next {
					t.Fatalf("lost first delivery after reload: %+v", view)
				}
			}
		})
	}
}

func TestDetourRootSprings(t *testing.T) {
	f := fresh(t)
	f.storyAction("story:oren")
	d := f.story("oren")
	host := f.place(stopID(d.ID, 0))
	f.warp(host.point)
	f.visitDetour(host)
	f.reply("reply:detour:oren:accept")
	if !f.trail(d).load {
		t.Fatal("Linn did not fill the first cup")
	}
	reload := func() {
		t.Helper()
		path := filepath.Join(t.TempDir(), "springs.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		var err error
		f, err = testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
	}
	fill := func(n, count int) {
		t.Helper()
		site := f.place(stopID(d.ID, n))
		f.warp(site.point)
		old := f.trail(d)
		if old.count != count || old.load || f.frame(false).Detour.Destination != site.ID {
			t.Fatal("missing local refill", site.ID, old)
		}
		pulse(f, fieldCommand{Action: "use:" + site.ID})
		if f.gathering != site.ID || f.trail(d).load {
			t.Fatal("refill should take time", site.ID)
		}
		pulse(f, fieldCommand{DX: 1})
		if f.gathering != "" || f.trail(d).load {
			t.Fatal("moving did not cancel refill")
		}
		f.warp(site.point)
		reload()
		use(t, f, site.ID)
		reload()
		if got := f.trail(d); !got.load || got.mask != old.mask || got.count != count || f.frame(false).Detour.Cargo != d.ID {
			t.Fatal("lost refill or duplicate watering", got)
		}
		if _, ok := f.siteAction(site); ok {
			t.Fatal("offered a second cup", site.ID)
		}
	}
	for n := 1; n <= 3; n++ {
		tree := f.place(stopID(d.ID, n))
		f.warp(tree.point)
		use(t, f, tree.ID)
		if got := f.trail(d); got.count != n || got.load {
			t.Fatal("tree did not consume one cup", got)
		}
		if n < 3 {
			if _, ok := f.siteAction(f.place(stopID(d.ID, n+1))); ok {
				t.Fatal("dry tree offered water")
			}
			f.warp(host.point)
			if f.frame(false).Detour.Destination != host.ID {
				t.Fatal("Linn should be closest at the spring")
			}
			fill(1, n)
		}
	}
	if !f.trail(d).ready || f.frame(false).Detour.Destination != host.ID {
		t.Fatal("all trees watered without return to Linn")
	}
	for n := 1; n <= 3; n++ {
		if _, ok := f.siteAction(f.place(stopID(d.ID, n))); ok {
			t.Fatal("offered refill after final watering")
		}
	}
	blocked := func(n int) {
		t.Helper()
		id := springNode(d.ID, n)
		site := f.place(id)
		node := f.economy.Nodes[id]
		if site.ID != id || node.Profession != "Herbalism" || node.Delay <= 0 {
			t.Fatal("missing herb patch", id, node)
		}
		f.warp(site.point)
		if !f.done(detourID(d.ID)) {
			var v fieldFrame
			f.surveySite(&v, site)
			if _, ok := f.siteAction(site); ok || slices.Contains(v.Trackable, id) || v.SurveyIcons[id] != "" || strings.Contains(f.homelandSurvey(d, "Herbalism"), d.Detour.Stops[n].Name) {
				t.Fatal("herbs visible before turn-in", id)
			}
		}
		before := f.count(node.Item)
		use(t, f, id)
		if f.count(node.Item) != before || f.Refill[id] != 0 {
			t.Fatal("gathered locked herb", id)
		}
	}
	f.practice("Herbalism", 1)
	f.Survey = true
	if !f.hasProfession("Herbalism") || !f.knowsTrade("Herbalism") {
		t.Fatal("expected trained herb tracker")
	}
	for n := 1; n <= 3; n++ {
		blocked(n)
	}
	f.warp(host.point)
	f.visitDetour(host)
	card := f.conversation()
	if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
		t.Fatal("missing spring rewards", card)
	}
	claim := "reply:detour:oren:complete:" + card.Errand.Choices[0].ID
	f.reply(claim)
	if !f.done(detourID(d.ID)) {
		t.Fatal("missing turn-in")
	}
	gold, xp, gear := f.Gold, f.Progress.XP, len(f.Equipment)
	f.openSchool()
	if f.hasProfession("Herbalism") {
		t.Fatal("expected untrained hero")
	}
	for n := 1; n <= 3; n++ {
		blocked(n)
	}
	pulse(f, fieldCommand{Action: "trade:learn:Herbalism"})
	if !f.hasProfession("Herbalism") {
		t.Fatal("missing trained hero")
	}
	for n := 1; n <= 3; n++ {
		id := springNode(d.ID, n)
		site := f.place(id)
		item := f.economy.Nodes[id].Item
		f.warp(site.point)
		if _, ok := f.siteAction(site); !ok {
			t.Fatal("no harvest after turn-in", id)
		}
		v := f.frame(false)
		if !slices.Contains(v.Trackable, id) || v.SurveyIcons[id] != f.economy.Icons["Herbalism"] || !strings.Contains(f.homelandSurvey(d, "Herbalism"), d.Detour.Stops[n].Name) {
			t.Fatal("missing spring herb guidance", id, v.SurveyIcons, f.homelandSurvey(d, "Herbalism"))
		}
		before, practice := f.count(item), f.tradeXP("Herbalism")
		use(t, f, id)
		due, after := f.Refill[id], f.count(item)
		if due <= f.Elapsed || after <= before || f.tradeXP("Herbalism") <= practice {
			t.Fatal("missing herb harvest", id)
		}
		reload()
		if f.Refill[id] != due || f.count(item) != after || f.frame(false).SurveyIcons[id] != "" {
			t.Fatal("lost harvest on reload", id)
		}
		use(t, f, id)
		if f.Refill[id] != due || f.count(item) != after {
			t.Fatal("duplicate herb harvest", id)
		}
		f.Elapsed = due
		if _, ok := f.siteAction(site); !ok {
			t.Fatal("herb did not regrow", id)
		}
	}
	f.warp(host.point)
	f.visitDetour(host)
	f.reply(claim)
	if f.Gold != gold || f.Progress.XP != xp || len(f.Equipment) != gear {
		t.Fatal("replayed spring reward")
	}
}

func TestDetourHostMovement(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			host := f.place(stopID(d.ID, 0))
			start := host.add(point{1.6, 1.6})
			for _, mode := range []string{"ground", "keyboard"} {
				f.warp(start)
				if mode == "ground" {
					f.path = f.groundRoute(host.point)
				} else {
					f.direction = host.sub(start).mul(1 / host.dist(start))
				}
				for range 30 {
					f.walkLeader(.05)
				}
				if !f.near(host) || f.anchor().dist(host.point) < 1.19 || f.conversation() != nil {
					t.Errorf("%s approach ended at %v for host at %v", mode, f.anchor(), host.point)
				}
			}
			f.warp(host.point)
			f.direction = start.sub(host.point).mul(1 / host.dist(start))
			for range 6 {
				f.walkLeader(.05)
			}
			if f.anchor().dist(host.point) < 1 {
				t.Fatal("could not leave a previously overlapping position")
			}
		})
	}
}

func TestDetourHostApproach(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			host := f.place(stopID(d.ID, 0))
			f.warp(host.add(point{1.6, 1.6}))
			f.useSite(host.ID)
			f.resumeMarch()
			for range 20 {
				f.walkLeader(.05)
			}
			f.interact()
			at := f.anchor()
			if f.conversation() == nil || at.dist(host.point) < 1.6 || !f.near(host) {
				t.Fatalf("failed approach at %v to %v", at, host.point)
			}
			f.useSite(host.ID)
			f.walkLeader(.25)
			f.interact()
			if f.anchor() != at || f.conversation() == nil {
				t.Fatal("reopening moved the player")
			}
		})
	}
}

func TestDetourHostConversation(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			host := f.place(stopID(d.ID, 0))
			key := detourID(d.ID)
			prefix := "reply:detour:" + d.ID + ":"
			f.warp(host.point)
			f.reply(prefix + "accept")
			if f.conversation() != nil || f.trail(d).active {
				t.Fatal("proximity opened a quest")
			}
			talk := func(status, action string) {
				t.Helper()
				old := f.trail(d)
				gold := f.Gold
				f.events = nil
				f.visitDetour(host)
				v := f.frame(false)
				c := v.Council
				if old != f.trail(d) || gold != f.Gold || v.Detour.Host != host.ID || v.Detour.Status != status || c == nil || c.Name != d.Detour.Host || c.Quest != d.Detour.Name || c.Reward == "" || c.Response == "" {
					t.Fatalf("host %s, got %+v, %+v", status, v.Detour, c)
				}
				p := d.Detour
				info := c.Errand
				if info == nil || info.Item != f.material(p.Item).Name || info.Icon == "" || info.Quantity != 2 || info.Gold != p.Gold || info.Status != status || info.Count != old.count || info.Goal != old.goal || info.Lit != old.mask {
					t.Fatalf("wrong quest details %+v", info)
				}
				if (len(info.Steps) == 3) != (p.Mode == "ferry" || p.Mode == "gather" || p.Mode == "links") || (info.Cargo != "") != old.load {
					t.Fatalf("wrong checklist %+v", info)
				}
				cargo := ""
				if old.load && p.Mode == "ferry" {
					cargo = d.ID
				}
				if v.Detour.Cargo != cargo {
					t.Fatalf("cargo on %s: got %q, want %q", action, v.Detour.Cargo, cargo)
				}
				want := map[string]string{"offer": p.Hook, "active": p.Active, "ready": p.Ready, "done": p.Finish + "\n" + p.OpeningLead}
				if p.Bakery != nil && !old.load {
					want["active"] = p.Bakery.Sites[0].Hint
				}
				if c.Clue == "" || c.Clue != want[status] || (c.Question == "") != (status == "ready" || status == "done") {
					t.Fatalf("unexpected dialogue for %s: %+v", status, c)
				}
				if len(f.events) != 1 || f.events[0].Kind != "council" || f.events[0].Target != host.ID {
					t.Fatal(f.events)
				}
				if status == "offer" || status == "ready" {
					if len(info.Choices) != 2 || info.Choices[0].ID == info.Choices[1].ID {
						t.Fatal("expected two distinct rewards", info.Choices)
					}
					for _, choice := range info.Choices {
						if choice.ID == "" || choice.Name == "" || choice.Icon == "" || choice.Summary == "" || choice.Comparison == "" {
							t.Fatal("incomplete reward preview", choice)
						}
					}
				} else if len(info.Choices) != 0 {
					t.Fatal("unexpected reward selection", status)
				}
				if status == "ready" {
					if c.Solved || len(c.Replies) != len(info.Choices) {
						t.Fatal("missing reward replies", c.Replies)
					}
					for i, choice := range info.Choices {
						if "reply:"+c.Replies[i].ID != prefix+action+":"+choice.ID {
							t.Fatal("mismatched choice", choice.ID, c.Replies[i])
						}
					}
				} else if action == "" {
					if c.Solved != (status == "done") || len(c.Replies) > 0 {
						t.Fatal("reopened reward")
					}
				} else if c.Solved || len(c.Replies) != 1 || "reply:"+c.Replies[0].ID != prefix+action {
					t.Fatalf("expected %s, got %+v", action, c)
				}
			}
			talk("offer", "accept")
			f.reply(prefix + "complete:" + f.conversation().Errand.Choices[0].ID)
			f.reply(prefix + "complete")
			f.reply(prefix + "refill")
			talk("offer", "accept")
			f.reply(prefix + "accept")
			if f.Progress.Message != d.Detour.Stops[0].Line {
				t.Fatal("expected the first instruction on acceptance", f.Progress.Message)
			}
			if d.Detour.Mode == "order" || d.Detour.Mode == "links" {
				talk("active", "hint")
				old := f.trail(d)
				at := f.anchor()
				f.Progress.Message = ""
				f.reply(prefix + "hint")
				if f.trail(d) != old || f.Progress.Message == "" || f.pending != "" || len(f.path) != 0 || f.anchor() != at {
					t.Fatal("hint should give advice without movement or credit", f.Progress.Message)
				}
				if hint := f.conversation(); hint == nil || !strings.Contains(hint.Errand.Work, d.Detour.Stops[old.next].Name) || len(hint.Replies) != 0 {
					t.Fatal("missing station hint", hint)
				}
				puzzleStation(t, d, f.frame(false))
			} else {
				talk("active", "")
			}
			if d.Detour.Mode == "ferry" && d.Detour.Bakery == nil {
				if !strings.Contains(f.conversation().Response, d.Detour.Carry) {
					t.Fatal("missing cargo")
				}
				delete(f.Marks, "load:"+key)
				talk("active", "refill")
				f.reply(prefix + "accept")
				if f.trail(d).load {
					t.Fatal("duplicate accept refilled cargo")
				}
				f.reply(prefix + "refill")
				talk("active", "")
			}
			at := f.anchor()
			f.reply(prefix + "follow")
			if f.pending != "" || len(f.path) != 0 || f.anchor() != at {
				t.Fatal("dialogue moved player")
			}
			f.warp(host.point)
			f.pending = ""
			f.Marks["lit:"+key] = 7
			f.Marks["order:"+key] = len(d.Detour.Sequence)
			delete(f.Marks, "load:"+key)
			gold := f.Gold
			xp := f.Progress.XP
			talk("ready", "complete")
			reward := f.conversation().Errand.XP
			if reward < 1 || reward > d.Detour.XP || f.conversation().Errand.Level != d.Detour.Level {
				t.Fatal("invalid quest XP", reward)
			}
			choices := f.conversation().Errand.Choices
			gear := len(f.Equipment)
			goods := f.count(d.Detour.Item)
			for _, action := range []string{"complete", "complete:", "complete:unknown"} {
				f.reply(prefix + action)
				if f.Progress.XP != xp || f.Gold != gold || f.done(key) || len(f.Equipment) != gear || f.count(d.Detour.Item) != goods {
					t.Fatal("paid without a valid choice", action)
				}
			}
			f.reply(prefix + "complete:" + choices[1].ID)
			talk("done", "")
			checkLead := func(want string) {
				t.Helper()
				var frame fieldFrame
				f.detourFrame(d, &frame)
				description := frame.Quests[0].Description
				lead := d.Detour.OpeningLead
				next := ""
				if strings.Contains(want, lead) {
					next = d.Name + "\n" + d.Steps[0][1]
				}
				if got := f.conversation().Errand.NextStory; got != next {
					t.Fatalf("next story %q, want %q", got, next)
				}
				if f.conversation().Clue != want || !strings.Contains(description, want) || strings.Contains(description, lead) != strings.Contains(want, lead) || frame.Detour.Destination != "" {
					t.Fatal("wrong story lead on completed errand", frame.Quests[0])
				}
			}
			checkLead(d.Detour.Finish + "\n" + d.Detour.OpeningLead)
			f.Chapters[d.ID] = 1
			checkLead(d.Detour.Finish)
			f.Chapters[d.ID] = 0
			f.Marks["completed_origin:"+d.ID] = 1
			checkLead(d.Detour.Finish)
			delete(f.Marks, "completed_origin:"+d.ID)
			for i := range 8 {
				f.receipt("Later adventure", i, i, "", "")
			}
			if got := f.conversation().Errand; got.XP != reward || got.Received != choices[1].Name {
				t.Fatal("incorrect receipt", got)
			}
			for _, choice := range choices {
				f.reply(prefix + "complete:" + choice.ID)
			}
			if len(f.Equipment) != gear+1 || f.Equipment[gear].Slot != choices[1].ID {
				t.Fatal("expected the selected piece exactly once", choices[1].ID)
			}
			if f.Progress.XP != xp+reward || f.Gold != gold+d.Detour.Gold || f.Marks["done:"+key] != 1 || f.count(d.Detour.Item) != goods+2 {
				t.Fatal("incorrect payout")
			}
			path := filepath.Join(t.TempDir(), "opening.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			loaded, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			for i, step := range d.Steps {
				if loaded.earlyStoryPatrol(d, i) {
					target := loaded.foe(d.stepID(i))
					if target == nil || !strings.Contains(step[1], target.Name) {
						t.Fatal("objective and target disagree", step, target)
					}
				}
			}
			first := d.stepID(0)
			loaded.HideObjective = true
			loaded.Pinned = "letter"
			loaded.warp(host.point)
			loaded.visitDetour(host)
			loaded.Fellows = map[string]*fellowshipRun{d.ID: {Guide: host.point}}
			if card := loaded.detourCard(); card == nil || card.Errand.NextStory != "" || card.Errand.Work != journeyReminder(d) {
				t.Fatal("offered to displace an active journey")
			}
			loaded.journalAction("track:opening:" + d.ID)
			if !loaded.HideObjective || loaded.Fellows[d.ID].Paused {
				t.Fatal("tracking interrupted a journey")
			}
			delete(loaded.Fellows, d.ID)
			at = loaded.anchor()
			view := pulse(loaded, fieldCommand{Action: "track:opening:" + d.ID})
			if view.HideObjective || loaded.Pinned != "letter" || !view.Story.Offer || view.Story.Action != "use:"+first || loaded.anchor() != at || len(loaded.path) > 0 || loaded.pending != "" {
				t.Fatal("tracking the next story should reveal the offer without moving or accepting it", view.Story)
			}
			loaded.warp(loaded.place(first).point)
			for _, accept := range []bool{false, true} {
				if story := loaded.frame(false).Story; !story.Offer || story.Description != d.Detour.OpeningIntro {
					t.Fatal("lost local errand in journal", story)
				}
				loaded.advanceStory(first, false)
				card := loaded.conversation()
				if card == nil || card.Clue != d.Detour.OpeningRequest || card.Name != d.Opening.Speaker {
					t.Fatal("lost local errand in opening", card)
				}
				if !accept {
					loaded.reply("reply:" + card.Dismiss)
				} else {
					loaded.reply("reply:opening:" + d.ID)
				}
			}
			if loaded.Chapters[d.ID] != 1 || loaded.Gold != f.Gold || loaded.frame(false).Story.Description != d.Steps[0][2] {
				t.Fatal("opening did not return to the main story")
			}
			notes := reloadOrders(t, loaded).frame(false).Story.Notes
			if len(notes) != 1 || !strings.Contains(notes[0].Text, d.Detour.OpeningIntro) || !strings.Contains(notes[0].Text, d.Detour.OpeningRequest) {
				t.Fatal("lost local opening in history", notes)
			}
		})
	}
}

func TestDetourGearLocation(t *testing.T) {
	f := fresh(t)
	d := f.story("alden")
	f.storyAction("story:" + d.ID)
	key := detourID(d.ID)
	host := f.place(stopID(d.ID, 0))
	f.warp(host.point)
	f.visitDetour(host)
	f.questItem(key, 1)
	f.questItem("done:"+key, 1)
	f.Marks["prize:"+key] = 1
	prize := f.errandGear(d, f.hero(d.ID), d.Detour.Rewards[0])
	other := prize
	other.ID = "gear-12"
	f.Equipment = append(f.Equipment, other)
	check := func(id, location string) {
		t.Helper()
		receipt := f.detourCard().Errand
		if receipt.GearID != id || receipt.GearBag != location || receipt.Received == "" {
			t.Fatal("incorrect receipt after moving gear", receipt)
		}
	}
	check("", "")
	prize.PackID = d.ID
	f.Equipment = append(f.Equipment, prize)
	check(prize.ID, "Alden’s pack")
	g := &f.Equipment[len(f.Equipment)-1]
	g.PackID, g.OwnerID, g.Equipped = "", d.ID, true
	check(prize.ID, "Worn by Alden")
	f.Equipment = f.Equipment[:len(f.Equipment)-1]
	check("", "")
}

func TestDetourHistoricalRewards(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		p := d.Detour
		if p.LegacyGold == 0 {
			continue
		}
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			key := detourID(d.ID)
			host := f.place(stopID(d.ID, 0))
			f.warp(host.point)
			f.visitDetour(host)
			if offer := f.detourCard().Errand; offer.Gold != p.Gold || offer.XP != p.XP {
				t.Fatal("stale offer", offer)
			}
			f.questItem(key, 1)
			f.questItem("done:"+key, 1)
			f.Marks["prize:"+key] = 1
			f.Marks["paid_xp:"+key] = 3
			check := func(xp, gold int) {
				t.Helper()
				card := f.detourCard()
				label := fmt.Sprintf("%d XP • %d gold", xp, gold)
				if card.Errand.Status != "done" || card.Errand.XP != xp || card.Errand.Gold != gold || !strings.HasPrefix(card.Reward, label) {
					t.Fatalf("wanted %s, got %+v and %s", label, card.Errand, card.Reward)
				}
			}
			check(3, p.LegacyGold)
			f.questReceipt(key, p.Name, 5, 7, "", "", "")
			check(5, 7)
		})
	}
}

func TestBakeryLegacyStock(t *testing.T) {
	f := fresh(t)
	f.storyAction("story:alden")
	d := f.story("alden")
	key := detourID(d.ID)
	f.questItem(key, 1)
	f.questItem("lit:"+key, 1)
	f.questItem("flour:"+key, 1)
	f.questItem("wheat:"+key, 2)
	plot := f.place(workID(d.ID, 1))
	f.warp(plot.point)
	path := filepath.Join(t.TempDir(), "old-bakery.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	v := g.frame(false).Detour
	if v.Work != "Wheat 2 · Flour 1" || v.Lit != 1 || v.Destination != workID(d.ID, 3) {
		t.Fatal("lost old stock or delivery", v)
	}
	g.bake(plot)
	g.bake(plot)
	if g.Marks["wheat:"+key] != 3 || g.Marks["cut:"+plot.ID] != 1 {
		t.Fatal("historical crop must count toward the nine sheaves")
	}
}

func TestBakerySiteHints(t *testing.T) {
	f := fresh(t)
	f.storyAction("story:alden")
	key := detourID("alden")
	plot, mill, oven := workID("alden", 0), workID("alden", 2), workID("alden", 3)
	check := func(id, want string) {
		t.Helper()
		f.warp(f.place(id).point)
		v := f.frame(false)
		if want == "" {
			if !slices.Contains(v.Available, id) || v.SiteHints[id] != "" {
				t.Fatal("hint blocked work", id, v.SiteHints)
			}
		} else if !strings.Contains(v.SiteHints[id], want) || slices.Contains(v.Available, id) {
			t.Fatal(id, want, v.SiteHints)
		}
	}
	check(mill, "Talk to Kit")
	host := f.place(stopID("alden", 0))
	f.warp(host.point)
	f.visitDetour(host)
	f.reply("reply:detour:alden:accept")
	check(plot, "")
	check(mill, "Cut wheat 0/3")
	check(oven, "Cut wheat 0/3")
	f.Marks["wheat:"+key] = 5
	f.Marks["cut:"+plot] = 5
	check(plot, "Bed empty")
	check(oven, "Grind flour")
	check(mill, "")
	f.bake(f.place(mill))
	check(oven, "")
	f.bake(f.place(oven))
	check(mill, "Deliver bread")
	f.warp(host.point)
	if len(f.frame(false).SiteHints) != 0 {
		t.Fatal("station hints outside reach")
	}
}

func TestBakeryHarvest(t *testing.T) {
	for first := range 2 {
		f := fresh(t)
		f.storyAction("story:alden")
		d := f.story("alden")
		host := f.place(stopID(d.ID, 0))
		f.warp(host.point)
		f.visitDetour(host)
		f.reply("reply:detour:alden:accept")
		plot := f.place(workID(d.ID, first))
		other := workID(d.ID, 1-first)
		f.warp(plot.point)
		for i := range 5 {
			op, ok := f.siteAction(plot)
			if !ok || !strings.Contains(op.Label, fmt.Sprintf("%d left", 5-i)) {
				t.Fatal("incorrect standing crop", op)
			}
			f.bake(plot)
		}
		f.bake(plot)
		key := detourID(d.ID)
		if f.Marks["wheat:"+key] != 5 {
			t.Fatal("cut depleted plot")
		}
		for _, n := range []int{2, 3} {
			site := f.place(workID(d.ID, n))
			f.warp(site.point)
			f.bake(site)
		}
		stop := f.place(stopID(d.ID, 1))
		f.warp(stop.point)
		f.visitDetour(stop)
		f.warp(plot.point)
		path := filepath.Join(t.TempDir(), "harvest.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		v := g.frame(false).Detour
		if text := g.frame(false).Quests[0].Description; !strings.Contains(text, "Cut wheat ×4 · Grind flour ×2 · Bake bread ×2") || strings.Contains(text, d.Detour.Help) {
			t.Fatal("incorrect remaining work after reload", text)
		}
		if v.Capacity != 5 || v.Harvest[plot.ID] != 5 || v.Harvest[other] != 0 || v.Destination != other || g.Marks["wheat:"+key] != 2 {
			t.Fatalf("lost harvest or pointed to empty bed: %+v", v)
		}
		if _, ok := g.siteAction(plot); ok {
			t.Fatal("depleted plot still available")
		}
	}
}

func TestFirstBasket(t *testing.T) {
	for first, item := range []string{"sage", "flax", "iron", ""} {
		t.Run(fmt.Sprint(first), func(t *testing.T) {
			f := fresh(t)
			const id = "alden"
			f.storyAction("story:" + id)
			d := f.story(id)
			host := f.place(stopID(id, 0))
			f.warp(host.point)
			f.visitDetour(host)
			if bonus := f.detourCard().Errand.Bonus; !strings.Contains(bonus, "First basket") {
				t.Fatal("no preview", bonus)
			}
			f.reply("reply:detour:alden:accept")
			key := detourID(id)
			for i := range 3 {
				if item == "" && i == 0 {
					f.Marks["lit:"+key] = 1
					continue
				}
				f.Marks["load:"+key] = 1
				if i == 0 {
					f.trackDetourStop(stopID(id, first+1))
					row := f.frame(false).Quests[0]
					gift := d.Detour.Stops[first+1].FirstBasket
					if !strings.Contains(row.Description, gift.Tip) || !strings.Contains(row.Description, f.material(item).Name) || len(row.Stops) != 2 || f.firstBasket(d) != nil {
						t.Fatal("preview should explain the gift without claiming it", row)
					}
					for _, option := range row.Stops {
						if option.Preview == "" || option.Preview == f.material(item).Name {
							t.Fatal("missing alternate gift", option)
						}
					}
				}
				stop := f.place(stopID(id, (first+i)%3+1))
				pin := stopID(id, (first+1)%3+1)
				if i == 0 {
					f.trackDetourStop(pin)
				}
				f.warp(stop.point)
				frame := f.frame(false)
				index := slices.IndexFunc(frame.Nearby, func(o fieldOption) bool { return o.ID == stop.ID })
				if index < 0 {
					t.Fatal("missing delivery prompt", frame.Nearby)
				}
				want := ""
				if i == 0 {
					want = stop.Name + "\nAt turn-in · " + f.material(item).Name
					if frame.Detour.Destination != pin || f.firstBasket(d) != nil {
						t.Fatal("approach changed the route or committed the gift")
					}
				}
				if got := frame.Nearby[index].Preview; got != want {
					t.Fatalf("delivery preview %q, want %q", got, want)
				}
				f.visitDetour(stop)
			}
			path := filepath.Join(t.TempDir(), "basket.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			f, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			f.warp(host.point)
			f.visitDetour(host)
			card := f.detourCard()
			want := d.Detour.OpeningRequest
			if item != "" {
				gift := d.Detour.Stops[first+1].FirstBasket
				want = gift.Request
				if !strings.Contains(card.Errand.Bonus, gift.Tip) || !strings.Contains(card.Errand.Bonus, f.material(item).Name) || !strings.Contains(f.frame(false).Quests[0].Description, gift.Line) {
					t.Fatal("lost first delivery", card.Errand.Bonus)
				}
			} else if card.Errand.Bonus != "" {
				t.Fatal("invented a first delivery")
			}
			before := map[string]int{}
			for _, s := range d.Detour.Stops[1:] {
				before[s.FirstBasket.Item] = f.count(s.FirstBasket.Item)
			}
			reply := "reply:detour:alden:complete:" + card.Errand.Choices[0].ID
			f.reply(reply)
			f.reply(reply)
			if item != "" && !strings.Contains(f.frame(false).Quests[0].Description, d.Detour.Stops[first+1].FirstBasket.Tip) {
				t.Fatal("lost crafting tip after turn-in")
			}
			for k, count := range before {
				if k == item {
					count++
				}
				if f.count(k) != count {
					t.Fatal("wrong bonus", k, f.count(k), count)
				}
			}
			f.warp(f.place(d.stepID(0)).point)
			f.advanceStory(d.stepID(0), false)
			if card := f.conversation(); card == nil || card.Clue != want {
				t.Fatal("wrong mill handoff", card)
			}
			f.reply("reply:opening:" + id)
			if !strings.Contains(f.journalNotes(d, 1)[0].Text, want) {
				t.Fatal("lost mill story")
			}
			f.finishChapter(d, homecoming, false)
			original := f.finishedNotes(d)
			if !f.storyAction("story:"+id) || f.Chapters[id] != 0 {
				t.Fatal("could not replay the mill story")
			}
			f = reloadOrders(t, f)
			for _, hero := range pulse(f, fieldCommand{ReadStory: id}).Roster {
				if hero.ID == id {
					if !slices.Equal(original, hero.History) || !strings.Contains(original[0].Text, want) {
						t.Fatal("replay changed the first delivery in the completed journal", want)
					}
					return
				}
			}
			t.Fatal("missing founder")
		})
	}
}

func TestBakeryIslandOrder(t *testing.T) {
	g := testGame(t)
	f := fresh(t)
	const id = "alden"
	f.storyAction("story:" + id)
	host := f.place(stopID(id, 0))
	f.warp(host.point)
	f.visitDetour(host)
	f.reply("reply:detour:alden:accept")
	path := filepath.Join(t.TempDir(), "quay.json")
	d := f.story(id)
	for delivered, n := range []int{3, 2, 1} {
		f.Marks["load:"+detourID(id)] = 1
		if v := f.frame(false); v.Detour.Destination != stopID(id, 1) {
			t.Fatal("previous island still tracked", v.Detour)
		}
		stop := f.place(stopID(id, n))
		f.warp(stop.point)
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		var err error
		f, err = g.newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		v := f.frame(false)
		if v.Detour.Destination != stop.ID || v.Quests[0].Action != "use:"+stop.ID || v.Quests[0].Objective != "Deliver to "+stop.Name {
			t.Fatalf("nearby delivery missing at %s: %+v", stop.Name, v.Quests[0])
		}
		f.visitDetour(stop)
		v = f.frame(false)
		if left := 2 - delivered; left > 0 {
			want := fmt.Sprintf("Cut wheat ×%d · Grind flour ×%d · Bake bread ×%d", left*d.Detour.Bakery.Sheaves, left, left)
			if !strings.Contains(v.Quests[0].Description, want) {
				t.Fatal("incorrect remaining work", v.Quests[0].Description)
			}
		}
		if v.Detour.Cargo != "" || !strings.Contains(v.Message, fmt.Sprintf("%d/3 delivered", delivered+1)) || !strings.Contains(v.Quests[0].Description, "Delivered to "+stop.Name) {
			t.Fatalf("missing confirmation for %s: %s %s", stop.Name, v.Message, v.Quests[0].Description)
		}
	}
	row := f.frame(false).Quests[0]
	if !row.Ready || !strings.Contains(row.Description, d.Detour.Ready) || strings.Contains(row.Description, d.Detour.Help) {
		t.Fatalf("expected return instructions: %+v", row)
	}
}

func TestDetourBakery(t *testing.T) {
	f := fresh(t)
	const id = "alden"
	f.storyAction("story:" + id)
	host := f.place(stopID(id, 0))
	f.warp(host.point)
	f.visitDetour(host)
	f.reply("reply:detour:alden:accept")
	f.reply("reply:detour:alden:refill")
	d := f.story(id)
	if f.trail(d).load || f.detourCard().Errand.Work == "" || f.frame(false).Detour.Work == "" {
		t.Fatal("accepted without work")
	}
	station := func(n int) fieldSite { return f.place(workID(id, n)) }
	askKit := func(n int) {
		t.Helper()
		at := host.point
		if n == 1 {
			at.X += 1
		}
		f.warp(at)
		f.visitDetour(host)
		card := f.detourCard()
		if card == nil || card.Clue != d.Detour.Bakery.Sites[n].Hint || card.Question != f.bakeryObjective(d, n) {
			t.Fatalf("wrong bakery directions for station %d: %+v", n, card)
		}
	}
	askKit(0)
	askKit(1)
	work := func(n int) {
		t.Helper()
		site := station(n)
		f.warp(site.point)
		pulse(f, fieldCommand{Action: "use:" + site.ID})
		if f.gathering != site.ID {
			t.Fatalf("no cast at %s", site.Name)
		}
		for range 100 {
			pulse(f, fieldCommand{})
			if f.gathering == "" {
				return
			}
		}
		t.Fatal("cast never finished")
	}
	for _, n := range []int{2, 3} {
		if _, ok := f.siteAction(station(n)); ok {
			t.Fatal("missing ingredients accepted")
		}
	}
	f.warp(station(0).point)
	pulse(f, fieldCommand{Action: "use:" + station(0).ID})
	pulse(f, fieldCommand{DX: 1})
	if f.gathering != "" || f.Marks["wheat:"+detourID(id)] != 0 || f.Marks["cut:"+station(0).ID] != 0 {
		t.Fatal("interrupted harvest counted")
	}
	if !strings.Contains(f.Progress.Message, "Stand still") {
		t.Fatal("missing interruption guidance", f.Progress.Message)
	}
	pulse(f, fieldCommand{Action: "use:" + station(0).ID})
	if f.gathering != station(0).ID || strings.Contains(f.Progress.Message, "Stand still") {
		t.Fatal("retry kept the interruption warning", f.gathering, f.Progress.Message)
	}
	pulse(f, fieldCommand{DX: -1})
	if f.gathering != "" || !strings.Contains(f.Progress.Message, "Stand still") {
		t.Fatal("missing second interruption guidance", f.Progress.Message)
	}
	tracker := func(delivered int, destination, objective, stock string) {
		t.Helper()
		v := f.frame(false)
		if v.Detour == nil || v.Detour.Destination != destination || len(v.Quests) == 0 {
			t.Fatalf("missing destination %s in %+v", destination, v.Detour)
		}
		row := v.Quests[0]
		if row.ID != detourID(id) || row.Action != "use:"+destination || row.Progress != fmt.Sprintf("%d / 3", delivered) || !strings.Contains(row.Objective, objective) || row.Ready != (delivered == 3) {
			t.Fatalf("expected %q after %d deliveries, got %+v", objective, delivered, row)
		}
		for i, job := range d.Detour.Bakery.Sites {
			if strings.Contains(row.Description, job.Hint) != (destination == workID(id, i)) {
				t.Fatalf("wrong journal instructions for %s: %s", destination, row.Description)
			}
		}
		if row.Ready && row.TurnInPlace != host.Name {
			t.Fatal("missing return location", row)
		}
		if stock != "" && v.Detour.Work != stock {
			t.Fatalf("wanted stock %q, got %q", stock, v.Detour.Work)
		}
	}
	path := filepath.Join(t.TempDir(), "bakery.json")
	reload := func() {
		t.Helper()
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		loaded, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		f = loaded
	}
	work(0)
	tracker(0, station(0).ID, "Cut wheat 1/3", "Wheat 1 · Flour 0")
	work(1)
	reload()
	tracker(0, station(1).ID, "Cut wheat 2/3", "Wheat 2 · Flour 0")
	for i := range 7 {
		work(i % 2)
	}
	askKit(2)
	tracker(0, station(2).ID, "Grind flour", "Wheat 9 · Flour 0")
	for flour := range 3 {
		for field := range 2 {
			if _, ok := f.siteAction(station(field)); ok {
				t.Fatalf("excess wheat with %d flour", flour)
			}
		}
		work(2)
	}
	reload()
	if _, ok := f.siteAction(station(2)); ok {
		t.Fatal("reused wheat")
	}
	for delivered := range 3 {
		askKit(3)
		tracker(delivered, station(3).ID, "Bake bread", fmt.Sprintf("Wheat 0 · Flour %d", 3-delivered))
		if text := f.frame(false).Quests[0].Description; strings.Contains(text, "Cut") || strings.Contains(text, "Grind") || !strings.Contains(text, fmt.Sprintf("Bake bread ×%d", 3-delivered)) {
			t.Fatal("asked for more grain after milling", text)
		}
		f.warp(station(3).point)
		nearby := f.frame(false).Nearby
		oven := slices.IndexFunc(nearby, func(o fieldOption) bool { return o.ID == station(3).ID })
		if oven < 0 {
			t.Fatal("missing oven")
		}
		preview := nearby[oven].Preview
		if delivered == 0 {
			for _, stop := range d.Detour.Stops[1:] {
				if !strings.Contains(preview, stop.Name+" · "+f.material(stop.FirstBasket.Item).Name) {
					t.Fatal("missing first basket choice", stop.Name, preview)
				}
			}
		} else if preview != "" {
			t.Fatal("offered another first basket bonus", preview)
		}
		work(3)
		if !strings.Contains(f.Progress.Message, "Deliver to "+d.Detour.Stops[delivered+1].Name) || strings.Contains(f.Progress.Message, "another island") != (delivered < 2) {
			t.Fatal("wrong delivery choice", f.Progress.Message)
		}
		if delivered == 1 {
			reload()
		}
		for n := range 4 {
			if _, ok := f.siteAction(station(n)); ok {
				t.Fatal("work allowed with loaded basket", n)
			}
		}
		if !f.trail(d).load || f.Marks["flour:"+detourID(id)] != 2-delivered {
			t.Fatal("invalid basket")
		}
		stop := f.place(stopID(id, delivered+1))
		tracker(delivered, stop.ID, "Deliver to "+stop.Name, "")
		row := f.frame(false).Quests[0]
		entry := row.Description
		waiting, _, ok := strings.Cut(entry, "\n")
		if delivered == 0 {
			waiting = row.Objective
			for _, option := range row.Stops {
				waiting += "\n" + option.Label
			}
		}
		if !ok || !strings.Contains(entry, fmt.Sprintf("%s · Wheat 0 · Flour %d", d.Detour.Carry, 2-delivered)) {
			t.Fatal("missing provisions", entry)
		}
		for i, island := range d.Detour.Stops[1:] {
			if strings.Contains(waiting, island.Name) != (i >= delivered) || strings.Contains(entry, island.Line) != (i < delivered) {
				t.Fatal("incorrect delivery record", entry)
			}
		}
		f.warp(host.point)
		f.visitDetour(host)
		if card := f.detourCard(); card == nil || card.Clue != d.Detour.Active || card.Question != "Deliver to "+stop.Name {
			t.Fatalf("wrong delivery directions: %+v", card)
		}
		f.warp(stop.point)
		f.visitDetour(stop)
		next := "Bake bread"
		if delivered == 2 {
			next = "Return to Kit"
		}
		if !strings.Contains(f.Progress.Message, next) {
			t.Fatal("lost delivery handoff", f.Progress.Message)
		}
		if f.trail(d).load || f.trail(d).count != delivered+1 {
			t.Fatal("delivery did not consume one basket")
		}
	}
	tracker(3, host.ID, "Kit", "")
}

func brushReply(t *testing.T, d storyDef, n int, card *councilCard) string {
	t.Helper()
	stop := d.Detour.Stops[n]
	if card == nil || !card.Brush || card.HeroID != d.ID || card.Place != stop.Name || card.Quest != "" || len(card.Replies) != 3 || stop.Brush == nil {
		t.Fatalf("missing brush choices at %s: %+v", stop.Name, card)
	}
	return "reply:" + card.Replies[stop.Brush.Correct].ID
}

func startLocalStop(t *testing.T, id string, n int) *fieldSession {
	t.Helper()
	f := fresh(t)
	f.storyAction("story:" + id)
	host := f.place(stopID(id, 0))
	f.warp(host.point)
	f.visitDetour(host)
	f.reply("reply:detour:" + id + ":accept")
	f.warp(f.place(stopID(id, n)).point.add(point{-1, .7}))
	return f
}

func TestDetourStopChoice(t *testing.T) {
	for _, id := range []string{"alden", "mira", "oren"} {
		t.Run(id, func(t *testing.T) {
			f := startLocalStop(t, id, 3)
			key := detourID(id)
			target := stopID(id, 2)
			if f.story(id).Detour.Bakery != nil {
				if len(f.frame(false).Quests[0].Stops) != 0 {
					t.Fatal("offered destinations before loading")
				}
				f.Marks["load:"+key] = 1
			}
			before := f.anchor()
			if len(f.frame(false).Quests[0].Stops) != 2 {
				t.Fatal("missing alternatives")
			}
			v := pulse(f, fieldCommand{Action: "detour:track:" + target})
			if v.Detour.Destination != target || v.Quests[0].Action != "use:"+target || f.anchor() != before || len(v.Path) != 0 || f.pending != "" || v.Detour.Lit != 0 {
				t.Fatal("selection moved party or lost destination", v.Detour)
			}
			f = reloadOrders(t, f)
			if v := f.frame(false); v.Detour.Destination != target {
				t.Fatal("lost choice", v.Detour)
			}
			f.visitDetour(f.place(stopID(id, 3)))
			if id == "mira" {
				f.reply(brushReply(t, f.story(id), 3, f.conversation()))
				f.visitDetour(f.place(stopID(id, 3)))
			}
			if f.Marks["route:"+key] != 0 || f.trail(f.story(id)).count != 1 {
				t.Fatal("manual stop did not advance route", f.Marks)
			}
			if f.story(id).Detour.Mode == "ferry" && len(f.frame(false).Quests[0].Stops) != 0 {
				t.Fatal("offered destinations with empty hands")
			}
			f.journalAction("detour:track:" + stopID(id, 3))
			if f.Marks["route:"+key] != 0 {
				t.Fatal("accepted completed destination")
			}
		})
	}
}

func TestLocalDetourAction(t *testing.T) {
	for _, id := range []string{"mira", "oren"} {
		t.Run(id, func(t *testing.T) {
			f := startLocalStop(t, id, 3)
			d := f.story(id)
			site := f.place(stopID(id, 3))
			verify := func() {
				t.Helper()
				frame := f.frame(false)
				q := frame.Quests[0]
				option, ok := f.detourOption(site)
				if id == "mira" && !strings.Contains(q.Description, site.Name+" · "+option.Label) {
					t.Fatal("missing local bloom progress", q.Description)
				}
				if !ok || frame.Detour.Destination != site.ID || q.Action != "use:"+site.ID || q.Objective != option.Label+" · "+site.Name {
					t.Fatalf("at %s got %q for %s, wanted %q", site.Name, q.Objective, frame.Detour.Destination, option.Label)
				}
			}
			verify()
			f.visitDetour(site)
			verify()
			if id == "mira" {
				f.reply(brushReply(t, d, 3, f.conversation()))
				verify()
			}
			f.visitDetour(site)
			view := f.frame(false)
			if !strings.Contains(view.Quests[0].Description, d.Detour.Stops[3].Line) {
				t.Fatal("missing local outcome", view.Quests[0].Description)
			}
			if view.Detour.Destination != stopID(id, 1) || view.Detour.Lit != 4 || !strings.Contains(view.Quests[0].Description, site.Name) {
				t.Fatal("served stop stayed selected or disappeared from record", view.Detour)
			}
		})
	}
}

func TestDetourUnfinishedBlooms(t *testing.T) {
	f := fresh(t)
	f.storyAction("story:mira")
	d := f.story("mira")
	host := f.place(stopID(d.ID, 0))
	f.warp(host.point)
	f.visitDetour(host)
	f.reply("reply:detour:" + d.ID + ":accept")
	for _, n := range []int{1, 3, 2, 1} {
		site := f.place(stopID(d.ID, n))
		f.warp(site.point)
		f.visitDetour(site)
		if n == 3 {
			f.reply(brushReply(t, d, n, f.conversation()))
		}
		v := f.frame(false).Detour
		if v.Destination != site.ID || !strings.Contains(v.Work, f.detourTask(d, site.ID).Action) {
			t.Fatal("tracker lost current bloom", site.ID, v)
		}
	}
}

func TestDetourPollenDecisions(t *testing.T) {
	f := fresh(t)
	f.storyAction("story:mira")
	d := f.story("mira")
	host := f.place(stopID(d.ID, 0))
	f.warp(host.point)
	f.visitDetour(host)
	f.reply("reply:detour:" + d.ID + ":accept")
	var previous string
	for n := 1; n <= 3; n++ {
		site := f.place(stopID(d.ID, n))
		work := "work:" + site.ID
		use := fieldCommand{Action: "use:" + site.ID}
		f.warp(site.point)
		pulse(f, use)
		waitFor(t, f, func() bool { return f.gathering == "" })
		card := f.conversation()
		correct := brushReply(t, d, n, card)
		if previous != "" {
			f.reply(previous)
		}
		for _, choice := range card.Replies {
			action := "reply:" + choice.ID
			if action == correct {
				continue
			}
			f.reply(action)
			feedback := f.conversation()
			if feedback == nil || feedback.Response == "" || f.Marks[work] != 1 || f.trail(d).count != n-1 {
				t.Fatal("wrong brush should give a clue without taking pollen", choice, feedback)
			}
		}
		f.warp(host.point)
		f.reply(correct)
		if f.Marks[work] != 1 {
			t.Fatal("remote answer advanced the brush")
		}
		f.warp(site.point)
		pulse(f, use)
		if brushReply(t, d, n, f.conversation()) != correct {
			t.Fatal("wrong petal reopened")
		}
		f.reply(correct)
		f.reply(correct)
		if f.Marks[work] != 2 || f.conversation() != nil || f.trail(d).count != n-1 {
			t.Fatal("answer must unlock collection exactly once", site.Name)
		}
		pulse(f, use)
		pulse(f, fieldCommand{DX: 1})
		if f.gathering != "" || f.Marks[work] != 2 || f.trail(d).count != n-1 {
			t.Fatal("interrupted brush lost its answer or collected pollen")
		}
		f.warp(site.point)
		pulse(f, use)
		waitFor(t, f, func() bool { return f.gathering == "" })
		f.reply(correct)
		if f.Marks[work] != 0 || f.trail(d).count != n {
			t.Fatal("stale answer changed the collected petal")
		}
		previous = correct
	}
	if !f.trail(d).ready || f.done(detourID(d.ID)) {
		t.Fatal("pollen still needs an in-person turn-in")
	}
}

func TestDetourTaskChannels(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		if len(d.Detour.Tasks) == 0 {
			continue
		}
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			host := f.place(stopID(d.ID, 0))
			f.warp(host.point)
			f.visitDetour(host)
			f.reply("reply:detour:" + d.ID + ":accept")
			site := f.place(stopID(d.ID, 3))
			f.warp(site.point)
			useSite := fieldCommand{Action: "use:" + site.ID}
			pulse(f, useSite)
			pulse(f, fieldCommand{DX: 1})
			if f.gathering != "" || f.Marks["work:"+site.ID] != 0 || f.trail(d).mask != 0 {
				t.Fatal("movement did not interrupt work")
			}
			for n, task := range d.Detour.Tasks {
				f.warp(site.point)
				opt, ok := f.siteAction(site)
				if !ok || opt.Label != task.Action {
					t.Fatal("wrong action", n, opt)
				}
				pulse(f, useSite)
				if n == 1 && d.Detour.Stops[3].Brush != nil {
					if f.gathering != "" || f.Marks["work:"+site.ID] != 1 {
						t.Fatal("reopening a petal must wait for the choice")
					}
					pulse(f, fieldCommand{Action: brushReply(t, d, 3, f.conversation())})
				} else if f.gathering != site.ID || f.trail(d).mask != 0 {
					t.Fatal("missing channel", n)
				}
				for range 100 {
					pulse(f, fieldCommand{})
					if f.gathering == "" {
						break
					}
				}
				if n+1 < len(d.Detour.Tasks) {
					path := filepath.Join(t.TempDir(), "work.json")
					if err := f.save(path); err != nil {
						t.Fatal(err)
					}
					loaded, err := testGame(t).newField(fieldShared, path)
					if err != nil {
						t.Fatal(err)
					}
					f = loaded
					frame := f.frame(false)
					v := frame.Detour
					dest := site.ID
					if d.Detour.Mode == "survey" {
						puzzleStation(t, d, frame)
						dest = ""
					}
					if f.Marks["work:"+site.ID] != n+1 || v.Destination != dest || !strings.Contains(v.Work, d.Detour.Tasks[n+1].Action) {
						t.Fatalf("lost work %+v", v)
					}
				}
			}
			want, reversible := 4, d.Detour.Mode == "links"
			if reversible {
				want = d.Detour.Links[2]
			}
			if _, ok := f.siteAction(site); ok != (reversible || d.Detour.Spring != nil) || f.trail(d).mask != want || f.Marks["work:"+site.ID] != 0 {
				t.Fatal("incorrect task completion")
			}
		})
	}
}

func TestLinkedStationPreview(t *testing.T) {
	for _, id := range []string{"rook", "vara"} {
		t.Run(id, func(t *testing.T) {
			f := startLocalStop(t, id, 1)
			d := f.story(id)
			p := d.Detour
			for mask := range 7 {
				for index, changed := range p.Links {
					f.Marks["lit:"+detourID(id)] = mask
					site := f.place(stopID(id, index+1))
					f.warp(site.point)
					frame := f.frame(false)
					i := slices.IndexFunc(frame.Nearby, func(o fieldOption) bool { return o.ID == site.ID })
					if i < 0 || frame.Detour.Destination != "" || f.trail(d).mask != mask {
						t.Fatal("preview changed the puzzle or gave away the route", site.Name, mask)
					}
					f.visitDetour(site)
					var want []string
					for j, stop := range p.Stops[1:] {
						if changed&(1<<j) == 0 {
							continue
						}
						label := p.DarkLabel
						if f.trail(d).mask&(1<<j) != 0 {
							label = p.LitLabel
						}
						want = append(want, stop.Name+" → "+label)
					}
					if got := frame.Nearby[i].Preview; got != strings.Join(want, "\n") {
						t.Fatalf("%s mask %d preview %q, want %v", site.Name, mask, got, want)
					}
				}
			}
		})
	}
}

func TestLinkedStationRecovery(t *testing.T) {
	for _, id := range []string{"rook", "vara"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + id)
			d := f.story(id)
			host := f.place(stopID(id, 0))
			f.warp(host.point)
			f.visitDetour(host)
			f.reply("reply:detour:" + id + ":accept")
			if state := f.trail(d); !state.active || state.mask != 0 {
				t.Fatal("new puzzle must start dark", state)
			}
			key := "lit:" + detourID(id)
			path := filepath.Join(t.TempDir(), "puzzle.json")
			for initial := range 8 {
				f.Marks[key] = initial
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				g, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				if g.trail(d).mask != initial {
					t.Fatal("lost signal", initial)
				}
				g.visitDetour(host)
				card := g.detourCard()
				row := g.frame(false).Quests[0]
				if card == nil || len(card.Errand.Steps) != 3 || row.Ready != (initial == 7) {
					t.Fatal("missing station report", initial, row)
				}
				for i, stop := range d.Detour.Stops[1:] {
					label := d.Detour.DarkLabel
					if initial&(1<<i) != 0 {
						label = d.Detour.LitLabel
					}
					want := stop.Name + " · " + label
					if card.Errand.Steps[i] != want || strings.Count(row.Description, want) != 1 {
						t.Fatal("station state after reload", initial, want, card.Errand.Steps, row.Description)
					}
				}
				g.detourHost = ""
				visited := 0
				for range 3 {
					state := g.trail(d)
					if state.ready {
						break
					}
					if state.next < 1 || state.next > 3 || visited&(1<<state.next) != 0 {
						t.Fatal("bad hint", initial, state)
					}
					visited |= 1 << state.next
					puzzleStation(t, d, g.frame(false))
					s := g.place(stopID(id, state.next))
					g.warp(s.point)
					g.visitDetour(s)
					next := g.trail(d)
					if next.mask != state.mask^d.Detour.Links[state.next-1] || !strings.Contains(g.Progress.Message, s.Name) {
						t.Fatal("wrong feedback", state, next, g.Progress.Message)
					}
				}
				solution := map[string]int{"rook": 1<<1 | 1<<2 | 1<<3, "vara": 1<<1 | 1<<3}[id]
				if !g.trail(d).ready || g.trail(d).next != 0 || initial == 0 && visited != solution {
					t.Fatal("incomplete route", initial, visited, g.trail(d))
				}
				g.warp(host.point)
				g.visitDetour(host)
				if c := g.conversation(); c == nil || c.Errand.Lit != 7 || c.Errand.Status != "ready" {
					t.Fatal("missing reward", initial)
				}
			}
			for _, bad := range [][]int{nil, {3, 7, 6}, {3, 3, 4}, {3, 6, 5}, {1, 1, 5}, {-1, 2, 6}, {3, 2, 14}} {
				p := *d.Detour
				p.Links = bad
				if p.validLinks() {
					t.Fatal("invalid puzzle", bad)
				}
			}
		})
	}
}
