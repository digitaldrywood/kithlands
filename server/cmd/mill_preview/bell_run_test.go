package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func diverCrew(t *testing.T) *fieldSession {
	f := marchingTrio(t)
	f.awardXP(2400)
	f.rest(&f.Progress)
	f.questSite(f.place("dawn"))
	f.questSite(f.place("dusk"))
	f.questItem("kill:boss", 1)
	f.warp(f.reprise.Chart.point)
	return f
}

// Use normal navigation and combat after setting up a post-Queen company.
func TestBellReturn(t *testing.T) {
	f := diverCrew(t)
	equipTrialNecklaces(t, f)
	f.Pinned = "bells"
	c := campaign{t: t, f: f, low: 100, walkQuests: true}
	c.tick("")
	for turn := range 2 {
		p := &f.reprise
		c.visit(p.Chart.ID)
		if c.v.Council == nil || c.v.Council.Backdrop != "vault" || len(c.v.Council.Replies) != 2 {
			t.Fatal("ledger unavailable", c.v.Message)
		}
		if f.Replay != nil || !strings.Contains(c.v.Council.Question, fmt.Sprintf("Level %d", p.Level)) {
			t.Fatal("ledger must show the recommended level before acceptance", c.v.Council)
		}
		for i, route := range p.Routes {
			reply := c.v.Council.Replies[i]
			if !strings.HasPrefix(reply.Label, "Accept "+route.Name) || !strings.Contains(reply.Preview, route.Warning) || !strings.Contains(reply.Preview, f.bellReward(route)) {
				t.Fatal("unclear contract terms", reply)
			}
		}
		c.turn("reply:" + c.v.Council.Replies[turn].ID)
		r := f.Replay
		if r == nil || r.Route != turn || c.v.Pinned != bellQuest {
			t.Fatal("contract not active", r, c.v.Message)
		}
		w := p.Routes[turn]
		c.visit(p.Verses[r.Verse].Site)
		if !r.Found[r.Verse] {
			t.Fatal("first verse missing", c.v.Message)
		}
		if turn == 1 {
			q := f.bellTask()
			if len(q.RouteChoices) != 2 {
				t.Fatal("missing optional detour", q)
			}
			c.turn(q.RouteChoices[1].ID)
			if q = f.bellTask(); q.Action != "use:"+p.Verses[1-r.Verse].Site {
				t.Fatal("detour did not point to the other guard", q)
			}
			c.visit(strings.TrimPrefix(q.Action, "use:"))
			if q = f.bellTask(); q.Action != "use:"+w.Bell || len(q.RouteChoices) != 0 {
				t.Fatal("expected to resume the bell after collecting both verses", q)
			}
		}
		c.visit(w.Bell)
		if c.v.Council == nil || len(c.v.Council.Replies) != 3 {
			t.Fatal("missing puzzle", r, c.v.Message, f.anchor(), f.foe(w.Watch))
		}
		solution := p.Riddles[r.Riddle].Answer
		if turn == 0 {
			c.turn("reply:" + c.v.Council.Replies[(solution+1)%3].ID)
			if r.Tuned {
				t.Fatal("wrong note accepted")
			}
			c.visit(w.Bell)
			if c.v.Council == nil {
				t.Fatal("no second try")
			}
		}
		c.turn("reply:" + c.v.Council.Replies[solution].ID)
		if !r.Tuned {
			t.Fatal("not tuned", c.v.Message)
		}
		c.visit("vault_seal")
		for range 100 {
			if r.Ready {
				break
			}
			if c.v.Combat {
				c.fight()
			} else {
				c.turn("engage:" + p.Boss)
			}
		}
		if q := f.bellTask(); !q.Ready || q.TurnIn != p.Host || q.Action != "use:"+p.Lift.ID || f.Replays != turn || c.v.Pinned != bellQuest {
			t.Fatal("missing return to ledger", q, c.v.Pinned)
		}
		c.visit(p.Lift.ID)
		if !f.near(p.Chart) {
			t.Fatal("shortcut unavailable")
		}
		c.visit(p.Chart.ID)
		if c.v.Council == nil || len(c.v.Council.Replies) != 1 || c.v.Council.Reward != f.bellTask().Reward {
			t.Fatal("missing turn-in", c.v.Council)
		}
		c.turn("reply:" + c.v.Council.Replies[0].ID)
		if f.Replay != nil || f.Replays != turn+1 || f.Marks["bells"] != 2 || c.v.Pinned != "bells" {
			t.Fatal("lost replay or overwrote pin", f.Replay, c.v.Pinned)
		}
		if f.Recent[0].Gold != p.Gold+turn*p.Bonus || f.Recent[0].Loot != f.bellReward(w) {
			t.Fatal("wrong payout", f.Recent[0])
		}
		c.report(w.Name)
	}
}

func TestBellSentryWaitsForAnswer(t *testing.T) {
	for route, w := range diverCrew(t).reprise.Routes {
		t.Run(w.Name, func(t *testing.T) {
			f := diverCrew(t)
			pulse(f, fieldCommand{Action: fmt.Sprintf("reply:bell:0:route:%d", route)})
			r := f.Replay
			if r == nil || r.Route != route {
				t.Fatal("missing bell contract", w.Name)
			}
			defeat := func(id string) float64 {
				t.Helper()
				e := f.foe(id)
				if e == nil {
					t.Fatal("missing guard", id)
				}
				e.HP = 1
				f.warp(e.point)
				pulse(f, fieldCommand{Action: "engage:" + id})
				waitFor(t, f, func() bool { return e.HP == 0 })
				return e.Respawn
			}
			defeat(f.reprise.Verses[r.Verse].Guard)
			delay := defeat(w.Watch)
			waitPastRespawn := func() {
				for range int(delay*10) + 10 {
					f.fight(.1)
				}
			}
			open := func() *councilCard {
				t.Helper()
				f.warp(f.place(w.Bell).point)
				use(t, f, w.Bell)
				waitPastRespawn()
				v := pulse(f, fieldCommand{})
				if v.Combat || v.Council == nil || len(v.Council.Replies) != 3 || f.foe(w.Watch) != nil {
					t.Fatal("sentry interrupted puzzle", v.Message)
				}
				return v.Council
			}
			card := open()
			other := f.reprise.Verses[1-r.Verse]
			if !strings.Contains(card.Response, other.Name) || !strings.Contains(card.Response, fmt.Sprintf("%dg", f.reprise.Bonus)) {
				t.Fatal("missing warning before tuning", card.Response)
			}
			answer := f.reprise.Riddles[r.Riddle].Answer
			xp, wins, drops := f.Progress.XP, f.Progress.Wins, f.LootSerial
			for attempt := range 2 {
				pulse(f, fieldCommand{Action: "reply:" + card.Replies[(answer+1)%3].ID})
				if attempt == 1 {
					f = reloadOrders(t, f)
					r = f.Replay
				}
				if r == nil || r.Quiet || r.Tuned || f.foe(w.Watch) == nil {
					t.Fatal("false note did not revive the sentry")
				}
				defeat(w.Watch)
				if f.Progress.XP != xp || f.Progress.Wins != wins || f.LootSerial != drops {
					t.Fatalf("retry %d awarded %d XP, %d wins and %d drops", attempt+1, f.Progress.XP-xp, f.Progress.Wins-wins, f.LootSerial-drops)
				}
				card = open()
			}
			pulse(f, fieldCommand{Action: "reply:" + card.Replies[answer].ID})
			if !r.Tuned {
				t.Fatal("correct answer rejected", f.Progress.Message)
			}
			f.bellKill(other.Guard)
			if r.Found[1-r.Verse] || len(f.bellTask().RouteChoices) != 0 || f.bellGold() != f.reprise.Gold {
				t.Fatal("bonus available after tuning", f.bellTask())
			}
			f.warp(f.reprise.Chart.point)
			waitPastRespawn()
			if f.foe(w.Watch) == nil {
				t.Fatal("sentry did not resume patrol after tuning")
			}
		})
	}
}

func TestBellKillTracking(t *testing.T) {
	for _, tracking := range []string{"on", "off"} {
		f := diverCrew(t)
		f.Replay = &bellRun{}
		f.journalAction("tracking:" + tracking)
		check := func(id string) {
			t.Helper()
			f.Progress.Message = "Victory • +2 XP"
			f.bellKill(id)
			msg := f.Progress.Message
			if !strings.HasPrefix(msg, "Victory • +2 XP") || strings.Contains(msg, f.bellTask().Objective) != (tracking == "on") {
				t.Fatal(tracking, id, msg)
			}
		}
		check(f.reprise.Verses[0].Guard)
		if !f.Replay.Found[0] {
			t.Fatal("missing verse")
		}
		f.Replay.Tuned = true
		check(f.reprise.Boss)
		if !f.Replay.Ready {
			t.Fatal("lost boss credit")
		}
	}
}

func TestVaultRouteChoice(t *testing.T) {
	for _, revisit := range []bool{false, true} {
		f := fresh(t)
		f.questItem("done:mine", 1)
		if revisit {
			f.questSite(f.place("dusk"))
			f.questSite(f.place("dawn"))
		}
		f.warp(f.place("shaft").point)
		const action = "bell:track:dusk"
		pulse(f, fieldCommand{Action: action})
		if f.Marks["bell-route:dusk"] != 0 || !f.questAction("quest:accept:bells") {
			t.Fatal("accepted a premature route")
		}
		at := f.anchor()
		f.Pinned = ""
		v := pulse(f, fieldCommand{Action: action})
		if len(v.Path) != 0 || f.anchor() != at || f.Pinned != "bells" || f.Marks["signal:dusk"] != 0 {
			t.Fatal("tracking changed the run", f.Pinned, f.anchor(), v.Path)
		}
		f = reloadOrders(t, f)
		f.questSite(f.place("gateway"))
		if !strings.Contains(f.Progress.Message, f.vaultPaths["dusk"]) {
			t.Fatal(f.Progress.Message)
		}
		check := func(id string, choices int) {
			t.Helper()
			for _, row := range f.frame(false).Quests {
				if row.ID != "bells" {
					continue
				}
				if row.Action != "use:"+id || len(row.RouteChoices) != choices || !strings.Contains(row.Description, f.vaultPaths[id]) {
					t.Fatal(row.Action, row.RouteChoices, row.Description)
				}
				return
			}
			t.Fatal("missing bell route")
		}
		check("dusk", 2)
		pulse(f, fieldCommand{Action: "bell:track:dawn"})
		check("dawn", 2)
		pulse(f, fieldCommand{Action: "bell:track:unknown"})
		check("dawn", 2)
		f.questSite(f.place("dusk"))
		pulse(f, fieldCommand{Action: action})
		check("dawn", 0)
		if f.Marks["signal:dusk"] != 1 || f.Marks["bell-route:dawn"] != 0 || f.Marks["bell-route:dusk"] != 0 {
			t.Fatal("directions overrode the player's action")
		}
	}
}

func TestCrewSignal(t *testing.T) {
	for _, first := range []string{"dawn", "dusk"} {
		t.Run(first, func(t *testing.T) {
			f := fresh(t)
			f.questItem("done:mine", 1)
			if first == "dusk" {
				f.questSite(f.place("dawn"))
				if f.Marks["signal:dawn"] != 0 {
					t.Fatal("signal before acceptance")
				}
			}
			f.warp(f.place("shaft").point)
			offer := pulse(f, fieldCommand{Action: "talk:bells"}).Council
			if offer == nil || offer.Errand == nil || !strings.Contains(offer.Errand.Work, "Final toll") || !strings.Contains(offer.Errand.Work, "Shattered chime") {
				t.Fatal("missing choice", offer)
			}
			pulse(f, fieldCommand{Action: "reply:accept:bells"})
			f.questSite(f.place(first))
			if f.Marks["signal:"+first] != 1 {
				t.Fatal("missing signal", f.Progress.Message)
			}
			f = reloadOrders(t, f)
			f.questSite(f.place(first))
			for _, w := range f.reprise.Routes {
				f.questSite(f.place(w.Bell))
				if f.crewWatching(w) || (f.Marks["signal:"+w.Bell] > 0) != (w.Bell == first) {
					t.Fatal("changed crew", w)
				}
			}
			f = reloadOrders(t, f)
			hint := f.crewReturn()
			if !strings.Contains(hint, f.place("shaft").Name) || !strings.Contains(f.vaultHint(), hint) {
				t.Fatal("missing turn-in help", f.vaultHint())
			}
			found := false
			for _, row := range f.frame(false).Quests {
				if row.ID == "bells" && row.Ready && row.TurnInEffect != "" && strings.Contains(hint, row.TurnInEffect) {
					found = true
				}
			}
			for _, w := range f.reprise.Routes {
				if w.Bell == first && (!found || !strings.Contains(hint, w.phase) || !strings.Contains(hint, fmt.Sprintf("+%.1fs", w.Crew.Delay))) {
					t.Fatal("lost the chosen crew's warning", hint)
				}
			}
			f.questSite(f.place("vault_seal"))
			if f.anchor().X <= 285 || !strings.Contains(f.Progress.Message, hint) {
				t.Fatal("missing reminder on early entry", f.Progress.Message)
			}
			f.warp(f.place("shaft").point)
			if !f.questAction("quest:bells") {
				t.Fatal("missing rescue")
			}
			if f.crewReturn() != "" {
				t.Fatal("stale rescue reminder")
			}
			f = reloadOrders(t, f)
			e := f.foe(f.reprise.Boss)
			f.warp(e.point)
			f.Members[0] = e.add(point{1, 0})
			f.rest(&f.Progress)
			for i := range f.Foes {
				if &f.Foes[i] != e {
					continue
				}
				for _, phase := range f.combatSpec(e.fieldEnemy).Phases {
					if phase.Bell == "" {
						continue
					}
					e.endWindup()
					e.HP, e.Chasing, e.Timer, e.Threat[0] = int(float64(e.MaxHP)*phase.Threshold/100), true, 0, 100
					f.advanceFoe(i, .01)
					want := phase.Windup
					if phase.Bell == first {
						want += .4
					}
					if e.Duration != want || e.Cast != phase.Name || strings.Contains(f.Progress.Message, "signal") != (phase.Bell == first) {
						t.Fatal(phase.Name, e.fieldCast, want, f.Progress.Message)
					}
				}
			}
			f.questItem("done:queen", 1)
			for _, w := range f.reprise.Routes {
				if f.crewWatching(w) {
					t.Fatal("help after campaign")
				}
			}
		})
	}
}

func TestQueenFirstEncounter(t *testing.T) {
	for _, mode := range []string{"party", "solo", "fallen", "wall"} {
		t.Run(mode, func(t *testing.T) {
			f := marchingTrio(t)
			f.awardXP(2400)
			f.rest(&f.Progress)
			e := f.foe(f.reprise.Boss)
			i := 0
			for &f.Foes[i] != e {
				i++
			}
			f.warp(e.point)
			f.Members[0] = e.add(point{1, 0})
			f.Members[1] = e.add(point{-4, 0})
			f.Members[2] = e.add(point{0, 6})
			want := 2
			switch mode {
			case "solo":
				f.Progress.Size = 1
				want = 0
			case "fallen":
				f.Progress.HP[2] = 0
				want = 1
			case "wall":
				f.Members[2] = f.place("vault_seal").point
				want = 1
			}
			e.Threat[0] = 100
			e.HP, e.Chasing, e.Timer = e.MaxHP/2, true, 0
			f.advanceFoe(i, .01)
			spot := f.Members[want]
			if e.Cast != "Shattered chime" || (point{e.AOEX, e.AOEZ}) != spot || !strings.Contains(f.Progress.Message, f.hero(f.Lineup[want]).Name) {
				t.Fatalf("missing distant warning %v %s", e, f.Progress.Message)
			}
			e.HP = e.MaxHP / 5
			f.Members[want] = e.add(point{0, -4})
			f.advanceFoe(i, .25)
			if (point{e.AOEX, e.AOEZ}) != spot || e.Cast != "Shattered chime" {
				t.Fatal("mark followed the hero or changed phase")
			}
			hp := f.Progress.HP[want]
			f.advanceFoe(i, e.Remaining)
			if f.Progress.HP[want] != hp || f.Progress.Message != "Shattered chime • Party clear" {
				t.Fatal("escaped hero took damage")
			}
			f.Members[0] = e.add(point{1, 0})
			e.Timer = 0
			f.advanceFoe(i, .01)
			if e.Cast != "Final toll" || (point{e.AOEX, e.AOEZ}) != e.point || !strings.Contains(f.Progress.Message, "Step away") {
				t.Fatalf("missing close warning %v %s", e, f.Progress.Message)
			}
			f.advanceFoe(i, e.Remaining)
			if f.Progress.Message != "Final toll • 1 hit" {
				t.Fatal(f.Progress.Message)
			}
		})
	}
}

func TestBellCampaignDuringReplay(t *testing.T) {
	for i, route := range diverCrew(t).reprise.Routes {
		t.Run(route.Bell, func(t *testing.T) {
			f := diverCrew(t)
			f.questItem("done:mine", 1)
			c := campaign{t: t, f: f, low: 100, walkQuests: true}
			c.tick("")
			c.visit(f.reprise.Chart.ID)
			c.turn("reply:" + c.v.Council.Replies[i].ID)
			f.warp(f.place("shaft").point)
			if f.Replay == nil || !f.questAction("quest:accept:bells") {
				t.Fatal("missing contracts", f.Progress.Message)
			}
			f = reloadOrders(t, f)
			for _, id := range []string{"dawn", "dusk"} {
				site := f.place(id)
				f.warp(site.point)
				if f.Marks["inspect:"+id] == 0 || !f.questSite(site) || f.Marks["inspect:"+id] != 0 {
					t.Fatal("missing inspection", id, f.Progress.Message)
				}
			}
			f.warp(f.place("shaft").point)
			if !f.questAction("quest:bells") || f.Replay == nil || f.Replay.Tuned || f.Replay.Route != i {
				t.Fatal("campaign hand-in changed the replay", f.Progress.Message, f.Replay)
			}
			f = reloadOrders(t, f)
			if !f.crewWatching(f.reprise.Routes[0]) || f.crewWatching(f.reprise.Routes[1]) {
				t.Fatal("untuned contract lost the Dawn crew", f.Marks)
			}
			bell := f.place(route.Bell)
			f.warp(bell.point)
			if !f.questSite(bell) || f.Progress.Message != f.bellTask().Objective {
				t.Fatal("lost replay guidance", f.Progress.Message)
			}
			f.Replay.Tuned = true
			if f.crewWatching(f.reprise.Routes[0]) {
				t.Fatal("campaign signal carried into the tuned fight")
			}
			f.Replay.Ready = true
			if !f.crewWatching(f.reprise.Routes[0]) {
				t.Fatal("unclaimed ledger suppressed campaign signal")
			}
		})
	}
}

func TestBellChoirEcho(t *testing.T) {
	for route := range 2 {
		for first := range 2 {
			f := diverCrew(t)
			f.bellReply(f.bellCard(), fmt.Sprintf("reply:bell:0:route:%d", route))
			r := f.Replay
			p := f.reprise
			w := p.Routes[route]
			f.bellKill(p.Verses[first].Guard)
			f.bellKill(p.Verses[1-first].Guard)
			f.bellKill(w.Watch)
			f.warp(f.place(w.Bell).point)
			card := f.bellCard()
			if !strings.Contains(card.Response, p.Echo) {
				t.Fatal("missing choir", card)
			}
			f.bellReply(card, "reply:"+card.Replies[p.Riddles[r.Riddle].Answer].ID)
			g := reloadOrders(t, f)
			e := g.foe(p.Boss)
			g.warp(e.point)
			if !strings.Contains(g.bellTask().Description, p.Echo) || !g.bellAttack(e) || e.Remaining != w.Windup+p.EchoDelay || !strings.Contains(g.Progress.Message, w.Warning) {
				t.Fatal("lost choir after reload", g.bellTask(), e)
			}
			e.endWindup()
			if g.bellAttack(e) {
				t.Fatal("second opening peal")
			}
		}
	}
}

func TestBellSaveAndAttack(t *testing.T) {
	f := diverCrew(t)
	p := &f.reprise
	for route, w := range p.Routes {
		next := f.nextBell(route)
		f.Replay = &next
		next.Found[next.Verse] = true
		next.Quiet = true
		f.foe(w.Watch).Chasing = true
		f.warp(f.place(w.Bell).point)
		file := filepath.Join(t.TempDir(), "puzzle.json")
		if err := f.save(file); err != nil {
			t.Fatal(err)
		}
		f.foe(w.Watch).Chasing = false
		g, err := testGame(t).newField(fieldShared, file)
		if err != nil {
			t.Fatal(err)
		}
		if g.foe(w.Watch) != nil || g.inBattle() {
			t.Fatal("puzzle reload restored the defeated sentry")
		}
		if g.Replay == nil || *g.Replay != next || g.conversation().Clue != p.Riddles[next.Riddle].Clue {
			t.Fatal("puzzle reset")
		}
		g.reply(fmt.Sprintf("reply:bell:0:note:%d", p.Riddles[next.Riddle].Answer))
		e := g.foe(p.Boss)
		g.warp(e.point)
		g.Members[1].X -= 3
		if !g.bellAttack(e) || e.Cast != w.Cast || e.Remaining != w.Windup {
			t.Fatal("missing peal", e)
		}
		want := e.point
		if w.Aim == "far" {
			want = g.Members[1]
		}
		if want != (point{e.AOEX, e.AOEZ}) {
			t.Fatal("wrong strike", w.Name)
		}
		xp, gold, supply, material := g.Progress.XP, g.Gold, g.count(w.Supply), g.count(w.Material)
		g.bellKill(p.Boss)
		g.bellKill(p.Boss)
		claim := "reply:bell:0:claim"
		g.reply(claim)
		if g.Progress.XP != xp || g.Gold != gold || g.Replays != 0 || g.count(w.Supply) != supply || g.count(w.Material) != material {
			t.Fatal("paid before meeting Ys")
		}
		if err := g.save(file); err != nil {
			t.Fatal(err)
		}
		g, err = testGame(t).newField(fieldShared, file)
		if err != nil {
			t.Fatal(err)
		}
		g.warp(p.Chart.point)
		if q := g.bellTask(); !q.Ready || q.Action != "use:"+p.Chart.ID {
			t.Fatal("lost claim on reload", q)
		}
		g.reply("reply:bell:0:route:1")
		g.reply("reply:bell:0:note:1")
		if g.Replay == nil || !g.Replay.Ready || g.Replays != 0 {
			t.Fatal("stale action replaced claim")
		}
		g.reply(claim)
		g.reply(claim)
		if g.Progress.XP != xp+g.questXP(p.Level, p.XP) || g.Gold != gold+p.Gold || g.Replays != 1 || g.count(w.Supply) != supply+2 || g.count(w.Material) != material+1 {
			t.Fatal("duplicate payout")
		}
		if again := g.nextBell(route); again.Verse == next.Verse || again.Riddle == next.Riddle {
			t.Fatal("same room twice")
		}
	}
}

func TestBellGate(t *testing.T) {
	f := fresh(t)
	f.warp(f.reprise.Chart.point)
	f.reply("reply:bell:0:route:0")
	if f.Replay != nil || f.bellCard() != nil {
		t.Fatal("premature replay")
	}
	f = diverCrew(t)
	f.warp(f.rules.Spawn)
	f.reply("reply:bell:0:route:0")
	if f.Replay != nil {
		t.Fatal("remote replay")
	}
	f.warp(f.reprise.Chart.point)
	f.reply("reply:bell:0:route:0")
	f.reply("reply:bell:0:route:1")
	if f.Replay == nil || f.Replay.Route != 0 {
		t.Fatal("double booking")
	}
	f.questSite(f.place("vault_exit"))
	if f.anchor() != f.quarryLanding.point || f.bellTask().Action != "use:gateway" {
		t.Fatal("lost return route")
	}
	f.Replay.Ready = true
	if f.validBells(&f.expedition) {
		t.Fatal("untuned claim accepted")
	}
	f.Replay.Ready = false
	f.Replay.Verse = 10
	if f.validBells(&f.expedition) {
		t.Fatal("invalid room accepted")
	}
}

func mixedDiverCrew(t *testing.T) *fieldSession {
	f := diverCrew(t)
	p := &f.reprise
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	id := f.Lineup[healer]
	m := f.Masteries[id]
	m.Training = f.rules.Levels[p.Level-1]
	f.Masteries[id] = m
	f.rest(&f.Progress)
	return f
}

func TestBellTraining(t *testing.T) {
	f := mixedDiverCrew(t)
	p := &f.reprise
	id := f.Lineup[healer]
	m := f.Masteries[id]
	offer := f.bellCard()
	company := f.questXP(p.Level, p.XP)
	training := fmt.Sprintf("%s %d XP", f.hero(id).Name, p.XP)
	if company >= p.XP || !strings.Contains(f.bellTask().Reward, training) {
		t.Fatal("expected a mixed-level company", f.bellTask().Reward)
	}
	if !strings.Contains(offer.Reward, f.bellTask().Reward) || !strings.Contains(offer.Reward, fmt.Sprintf("Both verses add %dg", p.Bonus)) {
		t.Fatal("contract hides training or bonus", offer.Reward)
	}
	f.bellReply(offer, "reply:"+offer.Replies[0].ID)
	f.Replay.Found = [2]bool{true, true}
	f.Replay.Quiet, f.Replay.Tuned, f.Replay.Ready = true, true, true
	claim := f.bellCard()
	if claim.Reward != f.journalPrize(p.Level, p.XP, p.Gold+p.Bonus, f.bellReward(p.Routes[0])) {
		t.Fatal("missing personal training at turn-in", claim.Reward)
	}
	f.bellReply(claim, "reply:"+claim.Replies[0].ID)
	if paid := f.Recent[0]; paid.Training != training || paid.XP != company || paid.Gold != p.Gold+p.Bonus || f.Masteries[id].Training != m.Training+p.XP {
		t.Fatal("contract payout differs from offer", paid)
	}
}

func TestBellBonusTracking(t *testing.T) {
	for route := range 2 {
		f := diverCrew(t)
		card := f.bellCard()
		f.bellReply(card, "reply:"+card.Replies[route].ID)
		r := f.Replay
		first, bonus := f.reprise.Verses[r.Verse], f.reprise.Verses[1-r.Verse]
		at := f.anchor()
		q := f.bellTask()
		if q.Action != "use:"+first.Site || q.Label != first.Name+" guard" || len(q.RouteChoices) != 2 || q.RouteChoices[0].ID != "" {
			t.Fatal("missing required verse", q)
		}
		action := q.RouteChoices[1].ID
		f.HideObjective = true
		v := pulse(f, fieldCommand{Action: action})
		if f.HideObjective || v.Pinned != bellQuest || f.anchor() != at || len(v.Path) != 0 || f.bellTask().Action != "use:"+bonus.Site {
			t.Fatal("tracking should only change the bearing", f.bellTask(), v.Path)
		}
		f = reloadOrders(t, f)
		if q = f.bellTask(); q.Action != "use:"+bonus.Site || q.Label != bonus.Name+" guard" {
			t.Fatal("lost bonus on reload", q)
		}
		if route == 1 {
			f.bellKill(first.Guard)
			q = f.bellTask()
			if q.Action != "use:"+bonus.Site || q.Progress != "1 / 3" {
				t.Fatal("lost the optional objective", q)
			}
			pulse(f, fieldCommand{Action: q.RouteChoices[0].ID})
			if f.bellTask().Action != "use:"+f.reprise.Routes[route].Bell {
				t.Fatal("could not switch back to the bell")
			}
		}
		f.bellKill(bonus.Guard)
		pulse(f, fieldCommand{Action: action})
		q = f.bellTask()
		if len(q.RouteChoices) != 0 || f.Replay.TrackBonus || q.Action == "use:"+bonus.Site || f.bellGold() != f.reprise.Gold+f.reprise.Bonus {
			t.Fatal("stale bonus route", q)
		}
	}
}

func TestBellLiftLoot(t *testing.T) {
	f := diverCrew(t)
	lift := f.reprise.Lift
	f.warp(lift.point)
	f.Replay = &bellRun{Found: [2]bool{true, false}, Tuned: true, Quiet: true}
	at := f.foe(f.reprise.Boss).point
	id := f.drop(lootPile{point: at, Gold: 2})
	if _, ok := f.siteAction(lift); ok {
		t.Fatal("loot activated a locked lift")
	}
	f.bellKill(f.reprise.Boss)
	check := func(warn bool) {
		t.Helper()
		a, ok := f.siteAction(lift)
		q := f.bellTask()
		if !ok || q.Action != "use:"+lift.ID || strings.Contains(a.Label, "Loot remains") != warn || strings.Contains(q.Objective, "Loot remains") != warn || strings.Contains(q.Label, "Loot remains") != warn {
			t.Fatal("lift and tracker disagree about unclaimed loot", a, q)
		}
	}
	check(true)
	f.warp(at)
	if len(f.takeLoot(id+":all")) == 0 {
		t.Fatal("could not collect the loot")
	}
	f.warp(lift.point)
	check(false)
}

func TestBellRefit(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(f.rules.Levels[6])
	f.Leader = healer
	f.warpInFormation(f.place("shaft").point)
	f.questItem("done:mine", 1)
	f.questItem("done:drovers", 1)
	f.questItem("heirloom_fit:nettle", 1)
	f.questItem("accepted:nettle", 1)
	f.questItem("done:nettle", 1)
	g := f.questGear("nettle", "", 1, 3)
	f.questReceiptFor("nettle", "A light in the ruins", 22, 19, g.Name, "", g.ID, "")
	f.commerce("equip:" + g.ID)
	step := func(action string) *councilCard {
		t.Helper()
		c := pulse(f, fieldCommand{Action: action}).Council
		if c == nil {
			t.Fatal("missing conversation", action)
		}
		return c
	}
	batch := func(card *councilCard, prefix string) string {
		t.Helper()
		for _, action := range card.Batch {
			if strings.HasPrefix(action.ID, prefix) {
				return "reply:" + action.ID
			}
		}
		t.Fatal("missing batch", prefix, card.Batch, card.Topics)
		return ""
	}
	offer := step("talk:bells")
	if len(offer.Errand.Choices) != 3 {
		t.Fatal("missing off-hand offer", offer.Errand)
	}
	step(batch(offer, "accept_all:"))
	if f.Marks["refit:bells"] != 1 {
		t.Fatal("accept all dropped the refit")
	}
	f.questItem("bells", 2)
	f.questItem("order:smith", 1)
	f.questItem("investigate:smith", 1)
	f.questItem("patrol:levy", 6)
	f.questItem("picked:levy:"+evidenceSource, 1)
	f = reloadOrders(t, f)
	ready := step("talk:bells")
	turn := batch(ready, "turn_in_all:")
	if strings.Contains(turn, "bells") || f.questAction("quest:bells") || f.questChoice("quest:bells", "Fox") {
		t.Fatal("choice bypassed", turn)
	}
	paid := step(turn)
	if !f.done("levy") || !f.done("smith") || f.done("bells") || !strings.Contains(paid.Clue, "Choose reward") {
		t.Fatal("batch missed pending choice", paid.Clue)
	}
	for _, id := range []string{"Oak", "Kingfisher", "Heron"} {
		t.Run(id, func(t *testing.T) {
			copy := reloadOrders(t, f)
			v := pulse(copy, fieldCommand{Action: "talk:bells"})
			var offer errandChoice
			for _, option := range v.Council.Errand.Choices {
				if option.ID == id {
					offer = option
				}
			}
			if !strings.Contains(offer.Summary, "Requires Lv 3") || offer.Slot != "off_hand" || offer.Form != copy.hero("mira").StarterProp {
				t.Fatal("missing class-specific choice", offer)
			}
			n := len(copy.Equipment)
			reply := "reply:complete:bells:" + id
			pulse(copy, fieldCommand{Action: reply})
			pulse(copy, fieldCommand{Action: reply})
			if !copy.done("bells") || len(copy.Equipment) != n+1 {
				t.Fatal("wrong payment count")
			}
			copy = reloadOrders(t, copy)
			item := copy.Equipment[n]
			kit := copy.rewardLoadout(copy.hero("mira"))
			if item.TemplateID != g.TemplateID || item.Rarity != "rare" || item.Level != 5 || item.Affix != id || copy.fitted(item).Name != offer.Name || rewardComparison(copy.comparison(item, &kit)) != offer.Comparison {
				t.Fatal("reward changed", offer, item)
			}
		})
	}
	delete(f.Marks, "refit:bells")
	legacy := step("talk:bells")
	if len(legacy.Errand.Choices) != 0 || legacy.Replies[0].ID != "complete:bells" {
		t.Fatal("old acceptance no longer payable")
	}
}
