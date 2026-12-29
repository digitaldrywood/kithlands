package main

import "testing"

func heritageWarning(t *testing.T, hero string) (*fieldSession, *foeState) {
	t.Helper()
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.unlock(hero)
	f.awardXP(f.rules.Levels[5])
	f.swap(hero)
	f.handoff(f.roleIndex(f.roleOrder(f.hero(hero).Role)))
	e := positionParty(f, point{X: 2})
	e.HP, e.MaxHP = 900, 900
	f.Cooldowns["interrupt"], f.Cooldowns["guard"] = 8, 8
	f.markCast(e, "Sweep", 1.5, 3, f.anchor())
	return f, e
}

func TestHeritageCounter(t *testing.T) {
	for _, hero := range []string{"brin", "fenn", "kest", "sol", "vara", "alden", "mira", "rook", "oren"} {
		t.Run(hero, func(t *testing.T) {
			f, e := heritageWarning(t, hero)
			f.Cooldowns["spark"] = 8
			s := f.ancestralAbility()
			check := func(want string) {
				t.Helper()
				got := ""
				for _, skill := range f.frame(false).Skills {
					if skill.Counter {
						got += skill.ID
					}
				}
				if got != want {
					t.Fatalf("got %q, want %q, readiness %q", got, want, f.ancestralAbility().Reason)
				}
			}
			switch s.ID {
			case "bedrock", "tide":
				before := f.Progress.HP
				f.Progress.HP[f.Leader] = 1
				if s.ID == "tide" {
					check("tide")
				} else {
					check("")
				}
				if f.Progress.HP[f.Leader] != 1 || f.Shield != 0 || f.Tide != nil {
					t.Fatal("preview applied a defensive skill")
				}
				f.Progress.HP = before
				f.Shield = 3
				check("")
				f.Shield = 0
				e.Remaining = s.Seconds + .1
				check("")
				e.Remaining = 1.5
			case "gale", "quake", "rime":
				near := e.point
				e.X = 12
				check("")
				e.point = near
				f.mesh = makeMesh([]fieldRect{{W: 48, D: 48}}, []fieldRect{{point: point{X: 1}, W: .4, D: 2}})
				check("")
				f.mesh = makeMesh([]fieldRect{{W: 48, D: 48}}, nil)
				idle := *e
				idle.ID, idle.Chasing = "bystander", false
				idle.endWindup()
				f.Foes = append(f.Foes, idle)
				check("")
				f.Foes = f.Foes[:1]
				e = &f.Foes[0]
			default:
				check("")
				return
			}
			check(s.ID)
			f.Cooldowns["interrupt"] = 0
			check("interrupt")
			f.Cooldowns["interrupt"] = 8
			f.Cooldowns[s.ID] = 2
			check("")
			f.Cooldowns[s.ID] = 0
			f.Mana[f.Leader] = 0
			check("")
			f.Mana[f.Leader] = 100
			check(s.ID)
			if !f.expiredCounter(s.ID, e.Remaining) || f.expiredCounter(s.ID, e.Remaining-.01) {
				t.Fatal("incorrect heritage counter deadline", s.ID)
			}
			f.cast(s.ID)
			if f.Cooldowns[s.ID] <= 0 || e.Remaining > 0 && !f.shieldCoversImpact(e) {
				t.Fatal("suggested response failed", s.ID, e.Remaining, f.Shield)
			}
		})
	}
}

func TestVaraCounterBesideBystander(t *testing.T) {
	f, e := heritageWarning(t, "vara")
	idle := *e
	idle.ID, idle.Chasing = "bystander", false
	idle.endWindup()
	f.Foes = append(f.Foes, idle)
	counter := ""
	for _, skill := range f.frame(false).Skills {
		if skill.Counter {
			counter += skill.ID
		}
	}
	if counter != "spark" {
		t.Fatal("expected only Cold Snap", counter)
	}
	f.cast(counter)
	if f.CastID == counter {
		f.finishCast()
	}
	if liveBlast(&f.Foes[0]) || f.Foes[0].Stun <= 0 || f.Foes[1].HP != idle.HP || f.Foes[1].Chasing {
		t.Fatal("Cold Snap failed to isolate the caster")
	}
}

func TestHeritageStoppedCasts(t *testing.T) {
	seen := map[string]bool{}
	for _, hero := range fresh(t).heroes {
		f, e := heritageWarning(t, hero.ID)
		s := f.ancestralAbility()
		if s.ID != "quake" && s.ID != "rime" && s.ID != "gale" {
			continue
		}
		seen[s.ID] = true
		id := e.ID
		idle, other := *e, *e
		idle.ID, other.ID = "idle", "second"
		idle.endWindup()
		f.markCast(&other, "Volley", 1, 2, f.anchor())
		f.Foes = append(f.Foes, idle, other)
		f.events = nil
		f.useHeritage(s)
		want := map[string]string{id: "Sweep", idle.ID: "", other.ID: "Volley"}
		for _, hit := range f.events {
			if hit.Kind != "attack" {
				continue
			}
			if spell, ok := want[hit.Target]; !ok || hit.StoppedCast != spell {
				t.Fatal(s.ID, hit.Target, hit.StoppedCast, spell)
			}
			delete(want, hit.Target)
		}
		if len(want) > 0 {
			t.Fatal("missing impacts", s.ID, want)
		}
	}
	if len(seen) != 3 {
		t.Fatal("missing counters", seen)
	}
}

func TestHeritageCounterDeadline(t *testing.T) {
	for _, hero := range []string{"brin", "fenn", "kest", "sol", "vara"} {
		t.Run(hero, func(t *testing.T) {
			for _, early := range []bool{false, true} {
				f, e := heritageWarning(t, hero)
				f.Attack = [3]float64{10, 10, 10}
				e.Remaining = fieldPulse.Seconds()
				if early {
					e.Remaining += .001
				}
				s := f.ancestralAbility()
				hp := f.Progress.HP[f.Leader]
				pulse(f, fieldCommand{Action: s.ID})
				used := f.Cooldowns[s.ID] > 0
				if used != early || !early && (f.Progress.HP[f.Leader] >= hp || f.Shield > 0 || e.Stun > 0) {
					t.Fatalf("early=%t used=%t hp=%v shield=%v stun=%v", early, used, f.Progress.HP, f.Shield, e.Stun)
				}
			}
		})
	}
}

func TestFieldAncestry(t *testing.T) {
	for _, h := range fresh(t).heroes {
		t.Run(h.ID, func(t *testing.T) {
			f := fresh(t)
			f.unlock("rook")
			f.unlock("mira")
			f.unlock(h.ID)
			f.awardXP(f.rules.Levels[5])
			f.swap(h.ID)
			leader := f.roleIndex(f.roleOrder(h.Role))
			v := pulse(f, fieldCommand{Leader: &leader})
			if len(v.Skills) != 9 {
				t.Fatal("missing ancestry action")
			}
			s := v.Skills[8]
			for _, member := range v.Party {
				found := false
				for _, hero := range v.Roster {
					if hero.ID == member.HeroID {
						found = hero.LineageID != "" && hero.LineageID == f.rules.Ancestry[member.HeroID].ID
					}
				}
				if !found {
					t.Fatalf("missing handoff skill for %s", member.HeroID)
				}
			}
			if s.Locked || s.Owner != leader || s.ID != f.rules.Ancestry[h.ID].ID {
				t.Fatal("wrong leader skill", s)
			}
			f.Progress.HP[leader] -= 10
			hp := f.Progress.HP[leader]
			f.Mana[leader] = 48
			for i := range f.Attack {
				f.Attack[i] = 10
			}
			e := &f.Foes[0]
			e.HP = 500
			e.MaxHP = 500
			e.Timer = 10
			e.point = f.anchor().add(point{2, 0})
			before := e.dist(f.anchor())
			v = pulse(f, fieldCommand{Target: e.ID, Action: s.ID})
			if v.Skills[8].Remaining <= 0 || len(v.Events) == 0 || v.Events[0].Kind != s.ID || v.Events[0].Radius <= 0 || v.Events[0].Duration <= 0 {
				t.Fatal("missing cast feedback", v.Message, v.Events)
			}
			switch s.ID {
			case "rally":
				if f.Haste <= 0 {
					t.Fatal("no rally")
				}
			case "caldera":
				after := e.HP
				for range 11 {
					pulse(f, fieldCommand{})
				}
				if e.HP >= after {
					t.Fatal("no second burst")
				}
			case "moonwell":
				if f.Mana[leader] < 80 {
					t.Fatal("no mana")
				}
			case "bedrock":
				if f.Shield <= 0 {
					t.Fatal("no shield")
				}
			case "tide":
				if f.Shield <= 0 || f.Progress.HP[leader] <= hp {
					t.Fatal("no restorative shield")
				}
			case "gale":
				if e.dist(f.anchor()) <= before {
					t.Fatal("no knockback")
				}
			case "rime", "quake":
				if e.Stun <= 0 {
					t.Fatal("no stun")
				}
			case "roots":
				if e.Bind <= 0 || e.Status != "Rooted" {
					t.Fatal("no roots")
				}
			default:
				t.Fatal(s.ID)
			}
			if leader != 0 {
				first := 0
				v = pulse(f, fieldCommand{Leader: &first, Action: s.ID})
				if v.Skills[8].ID == s.ID || v.Skills[8].Remaining != 0 {
					t.Fatal("cooldown followed wrong hero")
				}
				v = pulse(f, fieldCommand{Leader: &leader})
				if v.Skills[8].Remaining == 0 {
					t.Fatal("hero swap reset cooldown")
				}
			}
		})
	}
}

func TestTideCasterSwap(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("fenn")
	f.unlock("brin")
	f.awardXP(f.rules.Levels[5])
	f.swap("fenn")
	f.Leader = healer
	f.rest(&f.Progress)
	f.Progress.HP[0] = 1
	f.useHeritage(f.ancestralAbility())
	if f.Tide == nil {
		t.Fatal("missing surge", f.Progress.Message)
	}
	pulseBefore := *f.Tide
	f.step(fieldCommand{Action: "swap:brin"}, f.last)
	if f.Lineup[tank] != "brin" || f.Tide == nil || *f.Tide != pulseBefore {
		t.Fatal("unrelated swap changed surge", f.Lineup, f.Tide)
	}
	f.step(fieldCommand{Action: "swap:mira"}, f.last)
	if f.Lineup[healer] != "mira" {
		t.Fatal("did not replace Fenn")
	}
	path := t.TempDir() + "/after-swap.json"
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if g.Tide != nil || f.Tide != nil {
		t.Fatal("Mira inherited Fenn’s surge")
	}
	f.Tide = &pulseBefore
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err = testGame(t).newField(fieldShared, path)
	if err != nil || g.Tide != nil || g.Lineup != f.Lineup {
		t.Fatal("stale caster prevented recovery", err)
	}
	f.Tide.Next = -1
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	if _, err := testGame(t).newField(fieldShared, path); err == nil {
		t.Fatal("invalid pulse timer accepted")
	}
}

func TestGlasshouseTideResume(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("fenn")
	f.awardXP(f.rules.Levels[5])
	f.swap("fenn")
	for i, id := range f.Lineup {
		if id == "fenn" {
			f.Leader = i
		}
	}
	f.rest(&f.Progress)
	f.Progress.HP[0] = 1
	f.Progress.HP[1] = 0
	f.useHeritage(f.ancestralAbility())
	if f.Tide == nil || f.Progress.HP[0] <= 1 {
		t.Fatal("missing surge", f.Progress.Message)
	}
	hp := f.Progress.HP[0]
	f.handoff(0)
	f.tideTick(.75)
	path := t.TempDir() + "/tide.json"
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if g.Progress.HP[0] != hp || g.Tide == nil || g.Tide.Next != .25 {
		t.Fatal("lost or repeated surge", g.Tide)
	}
	g.tideTick(.25)
	if g.Progress.HP[0] != hp+2 || g.Tide.Ticks != 2 || g.Progress.HP[1] != 0 {
		t.Fatal("bad first pulse", g.Progress.HP)
	}
	g.tideTick(2)
	if g.Progress.HP[0] != hp+6 || g.Tide != nil || g.Progress.HP[1] != 0 {
		t.Fatal("bad final pulse", g.Progress.HP)
	}
	f.recall()
	if f.Tide != nil {
		t.Fatal("tide survived recall")
	}
}

func TestTideTalentForecast(t *testing.T) {
	for _, ticks := range []int{0, 1, 2} {
		for _, survives := range []bool{false, true} {
			f := marchingTrio(t)
			f.unlock("fenn")
			f.swap("fenn")
			f.awardXP(5020)
			trainNode(t, f, "fenn", 0)
			f.handoff(healer)
			f.rest(&f.Progress)
			s := f.ancestralAbility()
			burst := f.tideBurst(s, healer)
			base := f.baseHealing(healer, burst)
			healing := base + ticks*s.Pulse
			carry := 49 - healing
			if survives {
				carry++
			}
			f.talentDelta(healer, spellHealing, carry, .01, true)
			e := positionParty(f, point{X: 2})
			f.Members[tank] = point{X: 8}
			f.Members[healer] = point{X: 7}
			f.Members[striker] = point{}
			f.Progress.HP[striker] = 1
			delay := max(.5, float64(ticks))
			f.markCast(e, "Sweep", delay, 3, point{})
			for e.Level < 200 && f.incomingDamage(e, striker, f.announcedPower(e), true, true) < healing+1 {
				e.Level++
			}
			f.Cooldowns["interrupt"], f.Cooldowns["guard"] = 8, 8
			before, hp := partyFractions(f), f.Progress.HP
			suggested := ""
			for _, skill := range f.frame(false).Skills {
				if skill.Counter {
					suggested += skill.ID
				}
			}
			if survives && suggested != s.ID || !survives && suggested != "" {
				t.Errorf("suggested %q for survival %t", suggested, survives)
			}
			got := f.forecastGuard(e, s.Seconds, burst)
			if before != partyFractions(f) || hp != f.Progress.HP {
				t.Fatal("preview spent healing or changed health")
			}
			f.useHeritage(s)
			f.tideTick(delay)
			f.applyHit(e, striker, f.announcedPower(e), true, e.Cast, 0)
			if (f.Progress.HP[striker] > 0) != survives || (got.casualties == 0) != survives || got.survivors+got.casualties != 1 {
				t.Errorf("expected survival %t, landed HP %v, forecast %+v, base %d, readiness %q", survives, f.Progress.HP, got, healing, s.Reason)
			}
		}
	}
}

func TestTidePulseScaling(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("fenn")
	f.swap("fenn")
	f.awardXP(5020)
	for range 5 {
		trainNode(t, f, "fenn", 0)
	}
	f.rest(&f.Progress)
	f.Progress.HP[striker] = 0
	total := 0
	for range 100 {
		f.Progress.HP[tank] = 1
		f.Tide = &tidePulse{Hero: "fenn", Owner: healer, Ticks: 1, Next: 1}
		f.tideTick(1)
		total += f.Progress.HP[tank] - 1
	}
	if total != 210 || f.Progress.HP[striker] != 0 {
		t.Fatalf("expected 210 healing without reviving fallen allies, got %d and %v", total, f.Progress.HP)
	}
}

func TestCalderaScaling(t *testing.T) {
	for _, level := range []int{6, 10, 15} {
		for _, gear := range []int{0, 6, 20} {
			f, e := heritageWarning(t, "rook")
			f.awardXP(f.rules.Levels[level-1] - f.Progress.XP)
			s := f.ancestralAbility()
			if s.ID != "caldera" || s.Reason != "" || f.heroLevel("rook") != level {
				t.Fatal("expected a ready kiln", s, f.heroLevel("rook"))
			}
			start, _, _ := f.bonus(f.Leader)
			f.Equipment = append(f.Equipment, fieldItem{OwnerID: "rook", Equipped: true, Power: gear})
			power, _, _ := f.bonus(f.Leader)
			if gear > 0 && power <= start {
				t.Fatal("missing gear power", power, start, gear)
			}
			before := e.HP
			f.useHeritage(s)
			ticks := int(s.Seconds)
			for tick := 1; tick <= ticks; tick++ {
				want := tick*s.Strength + (tick*(level+power)+ticks/2)/ticks
				if got := before - e.HP; got != want {
					t.Errorf("level %d gear %d pulse %d dealt %d cumulative, want %d", level, gear, tick, got, want)
				}
				for step := 0; step < int(1/combatStep); step++ {
					f.emberTick(combatStep)
				}
			}
			if f.Pool.Ticks != 0 || before-e.HP != s.Strength*ticks+level+power {
				t.Errorf("level %d gear %d dealt %d total with %d pulses left", level, gear, before-e.HP, f.Pool.Ticks)
			}
			t.Logf("level %d gear %d power %d dealt %d total", level, gear, power, before-e.HP)
		}
	}
}

func TestCalderaMovement(t *testing.T) {
	f, e := heritageWarning(t, "rook")
	s := f.ancestralAbility()
	f.Foes = append(f.Foes, *e)
	still, moving := &f.Foes[0], &f.Foes[1]
	moving.ID = "visitor"
	before := still.HP
	f.useHeritage(s)
	if still.HP != moving.HP || moving.HP >= before {
		t.Fatal("first pulse must hit both targets")
	}
	moving.X += s.Radius + 1
	hp := moving.HP
	f.emberTick(1)
	f.emberTick(1)
	if moving.HP != hp || still.HP >= hp {
		t.Fatal("leaving the pool must avoid its pulses")
	}
	moving.point = still.point
	gap := moving.HP - still.HP
	f.emberTick(1)
	f.emberTick(1)
	if moving.HP >= hp || moving.HP-still.HP != gap {
		t.Fatal("returning must resume damage without catching up missed pulses")
	}
}

func TestCalderaResume(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(f.rules.Levels[5])
	f.swap("rook")
	f.handoff(f.roleIndex(f.roleOrder(f.hero("rook").Role)))
	f.rest(&f.Progress)
	e := &f.Foes[0]
	e.point = f.anchor().add(point{X: 2})
	f.Target = e.ID
	f.useHeritage(f.ancestralAbility())
	f.handoff(0)
	f.emberTick(.75)
	if f.Pool.Ticks != 4 || f.Pool.Next != .25 {
		t.Fatal("missing pool before save", f.Pool, f.Progress.Message)
	}
	path := t.TempDir() + "/caldera.json"
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	v := g.frame(true)
	if len(v.Events) != 1 || v.Events[0].Kind != "caldera" || !v.Events[0].Passive || v.Events[0].Age != .75 || len(g.frame(false).Events) != 0 {
		t.Fatal("expected a silent resume marker only on arrival", v.Events)
	}
	if g.Pool != f.Pool {
		t.Fatal("lost pool during reload", g.Pool)
	}
	for _, session := range []*fieldSession{f, g} {
		target := positionParty(session, session.Pool.Center)
		target.HP, target.MaxHP = 900, 900
		session.emberTick(.25)
	}
	if len(g.events) != 1 || !g.events[0].Passive || g.events[0].Projectile != "" {
		t.Fatal("pool damage replayed the attack", g.events)
	}
	if g.Pool.Ticks != 3 || g.Foes[0].HP != f.Foes[0].HP || g.Foes[0].HP >= 900 {
		t.Fatal("wrong pulse after resume", g.Pool, g.Foes[0].HP, f.Foes[0].HP)
	}
}
