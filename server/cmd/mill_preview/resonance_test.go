package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func veteranGuardian(t *testing.T) (*fieldSession, int) {
	t.Helper()
	return guardianAtTier(t, 3)
}

func guardianAtTier(t *testing.T, tier int) (*fieldSession, int) {
	t.Helper()
	f := contractParty(t, "alden")
	f.questItem("contract:alden", tier-1)
	f.Progress.XP = f.rules.Levels[9]
	f.Progress.Weave = 4
	f.rest(&f.Progress)
	d := f.contract("alden")
	f.contractAction(d.ID)
	f.Contract.Index = slices.IndexFunc(d.Stages, func(s contractStage) bool { return s.Elite != "" })
	f.warp(f.contractGoal().point)
	f.spawnWave()
	i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == f.Target })
	e := &f.Foes[i]
	for j := range f.Members {
		f.Members[j] = e.point
	}
	return f, i
}

func TestGuardianDazeRecovery(t *testing.T) {
	for _, tc := range []struct {
		name     string
		hp       int
		duration float64
	}{
		{"opening", 100, 2},
		{"enraged", 45, .8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, i := veteranGuardian(t)
			e := &f.Foes[i]
			e.HP, e.Hits, e.Timer = e.MaxHP*tc.hp/100, 1, 0
			f.advanceFoe(i, .01)
			if !liveBlast(e) {
				t.Fatal("missing opening cast")
			}
			f.resolveCast("interrupt", e)
			if liveBlast(e) || e.Stun != tc.duration {
				t.Fatal("interrupt did not apply the advertised stun", e.Stun)
			}
			hp := f.Progress.HP
			f.advanceFoe(i, tc.duration/2)
			f = reloadOrders(t, f)
			e = &f.Foes[i]
			if e.Stun != tc.duration/2 || liveBlast(e) {
				t.Fatal("lost stun or repeated cast after reload")
			}
			f.advanceFoe(i, tc.duration/2)
			if hp != f.Progress.HP || e.Hits != 2 {
				t.Fatal("guardian hit during stun")
			}
			f.advanceFoe(i, .01)
			if hp == f.Progress.HP || e.Hits != 3 {
				t.Fatalf("guardian still idle after stun: timer %.2f hits %d", e.Timer, e.Hits)
			}
			f.advanceFoe(i, e.Timer)
			phase := f.combatSpec(e.fieldEnemy).Phases[e.Phase-1]
			if e.Cast != phase.Name || e.Remaining != phase.Windup {
				t.Fatal("next strike lost its warning", e.Cast, e.Remaining)
			}
		})
	}
}

func TestOrchardBossDazeRecovery(t *testing.T) {
	dir := trialBandDir(t)
	p := choirPilot(t, dir, true)
	f := p.f
	for _, fight := range []struct{ id, active string }{
		{choirKeeper, choirCall}, {sowBoss, sowActive},
	} {
		t.Run(fight.id, func(t *testing.T) {
			f.questItem(fight.active, 1)
			f.revivePatrol(fight.id)
			e := f.foe(fight.id)
			if e == nil {
				t.Fatal("missing boss")
			}
			f.warpInFormation(e.add(point{X: 1}))
			e.Chasing = true
			for i, phase := range f.combatSpec(e.fieldEnemy).Phases {
				e.Stun, e.Timer, e.Phase = 0, 1.5, i+1
				f.markCast(e, phase.Name, phase.Windup, phase.Radius, f.anchor())
				f.resolveCast("interrupt", e)
				if liveBlast(e) || e.Timer != 0 || e.Stun != f.dazeDuration(tank, i > 0) {
					t.Fatal("unexpected recovery", phase.Name, e.Timer, e.Stun)
				}
			}
			e.disengage()
		})
	}
}

func TestDazeKeepsPatrolRecovery(t *testing.T) {
	for _, tc := range []struct {
		kind  string
		level int
	}{
		{"wolf", 7},
		{"warden_hound", 2},
	} {
		f, e := profileParty(t)
		e.Kind, e.Level = tc.kind, tc.level
		f.markCast(e, "Sweep", 1.5, 2, e.point)
		f.resolveCast("interrupt", e)
		if liveBlast(e) || e.Timer != 1.5 || e.Stun != 2 {
			t.Fatal("patrol or starter recovery changed", tc.kind, e.Timer, e.Stun)
		}
	}
}

func TestGuardianResonanceUsesCreatureLevel(t *testing.T) {
	for _, company := range []int{1, 3, 4, 10} {
		f, i := guardianAtTier(t, 2)
		f.Progress.XP = f.rules.Levels[company-1]
		e := &f.Foes[i]
		e.Hits, e.Timer = 1, 0
		f.advanceFoe(i, .01)
		if !liveBlast(e) {
			t.Fatal("missing guardian windup", company)
		}
		f.advanceFoe(i, e.Remaining)
		r := f.rules.Resonance
		if !e.Aftershock || e.Timer > r.Interval || f.Cooldowns["wound:"+f.Lineup[0]] != r.WoundSeconds {
			t.Fatalf("company level %d changed level %d guardian mechanics", company, e.Level)
		}
	}
}

func TestResonanceCounterplay(t *testing.T) {
	for _, mode := range []string{"stack", "guard", "roll", "interrupt", "early", "spread", "reload"} {
		t.Run(mode, func(t *testing.T) {
			f, i := guardianAtTier(t, 2)
			e := &f.Foes[i]
			if mode == "early" {
				e.Level = f.rules.Resonance.Level - 1
			}
			e.Hits = 1
			e.Timer = 0
			f.advanceFoe(i, .01)
			if !liveBlast(e) {
				t.Fatal("expected first windup")
			}
			if mode == "spread" {
				f.Members[1] = e.add(point{e.Radius + 1, 0})
				f.Members[2] = e.add(point{0, e.Radius + 1})
			}
			f.advanceFoe(i, e.Remaining)
			if mode == "spread" || mode == "early" {
				if e.Remaining > 0 {
					t.Fatal("unexpected echo", e)
				}
				return
			}
			if !e.Aftershock || !liveBlast(e) || e.Cast != f.rules.Resonance.Name || e.Duration != f.rules.Resonance.Windup {
				t.Fatal("missing forecast", e)
			}
			if mode == "reload" {
				file := filepath.Join(t.TempDir(), "echo.json")
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
				re, err := testGame(t).newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				if *re.foe(e.ID) != *e {
					t.Fatal("cast changed on reload")
				}
				f, e = re, re.foe(e.ID)
			}
			hp := f.Progress.HP
			duration := e.Remaining
			switch mode {
			case "roll":
				for j := range f.Members {
					f.Members[j] = e.add(point{e.Radius + 1, 0})
				}
			case "interrupt":
				f.resolveCast("interrupt", e)
			case "guard":
				f.resolveCast("guard", e)
			}
			f.advanceFoe(i, duration)
			if liveBlast(e) || e.Aftershock {
				t.Fatal("recursive or stale echo")
			}
			for j, before := range hp {
				loss := before - f.Progress.HP[j]
				switch mode {
				case "interrupt", "roll":
					if loss != 0 {
						t.Fatal("avoided echo still hit", loss)
					}
				case "guard":
					if loss <= 0 || loss > before/3 {
						t.Fatal("guard should soften impact", loss, before)
					}
				default:
					if loss <= before/3 {
						t.Fatal("stacked group felt little pressure", loss, before)
					}
				}
			}
		})
	}
}

func TestResonanceTactics(t *testing.T) {
	var clustered int
	for _, strategy := range []string{"idle", "wedge", "spread"} {
		active := strategy != "idle"
		f, i := veteranGuardian(t)
		e := &f.Foes[i]
		formation := "wedge"
		if strategy == "spread" {
			formation = strategy
		}
		if active {
			boss := f.profilePair(healer).Boss
			boss.Evade = true
			setProfile(t, f, healer, "boss", boss)
		}
		c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Formation: formation}), low: 100}
		for c.ticks < 900 && e.HP > 0 && f.Contract != nil && c.downs == 0 {
			if active {
				c.fight()
			} else {
				c.turn("")
			}
		}
		c.report(strategy)
		if active {
			claimGuardianVictory(t, f)
		}
		if strategy == "wedge" {
			clustered = c.aftershocks
		}
		if strategy == "spread" && c.aftershocks >= clustered {
			t.Errorf("spread party triggered %d aftershocks versus %d in wedge", c.aftershocks, clustered)
		}
		if active && (f.Marks["contract:alden"] != 3 || c.downs != 0) {
			t.Error("reactive party should win", e.HP)
		}
		if !active && c.downs == 0 {
			t.Error("stacking and ignoring blasts should endanger party", e.HP)
		}
	}
}

// The same three heroes begin inside the same windup. Let the actual
// movement and profile code decide who is still inside at impact.
func TestBossProfileAftershock(t *testing.T) {
	for _, evade := range []bool{true, false} {
		f, index := veteranGuardian(t)
		e := &f.Foes[index]
		e.Hits, e.Timer = 1, 0
		f.advanceFoe(index, .01)
		if !liveBlast(e) || e.Marked != 7 {
			t.Fatal("expected a forecast covering all three heroes", e.Marked)
		}
		for i := range f.Progress.Size {
			boss := f.profilePair(i).Boss
			boss.Evade = evade
			setProfile(t, f, i, "boss", boss)
			if f.tacticCard(i).Active != "boss" {
				t.Fatal("did not engage boss profile", i)
			}
		}
		for liveBlast(e) && !e.Aftershock {
			dt := min(.05, e.Remaining)
			f.move(dt)
			f.advanceFoe(index, dt)
		}
		if e.Aftershock == evade {
			t.Fatalf("evade=%v aftershock=%v party=%v", evade, e.Aftershock, f.Members)
		}
	}
}

func TestGuardianWound(t *testing.T) {
	for _, mode := range []string{"hit", "spread", "guard", "interrupt", "early", "reload", "rest", "expire"} {
		t.Run(mode, func(t *testing.T) {
			f, i := veteranGuardian(t)
			e := &f.Foes[i]
			if mode == "early" {
				e.Level = f.rules.Resonance.Level - 1
			}
			e.Hits, e.Timer = 1, 0
			f.advanceFoe(i, .01)
			if !liveBlast(e) {
				t.Fatal("expected guardian warning")
			}
			duration := e.Remaining
			switch mode {
			case "spread":
				f.Members[1] = e.add(point{e.Radius + 1, 0})
			case "guard", "interrupt":
				f.resolveCast(mode, e)
			}
			f.advanceFoe(i, duration)
			if mode == "reload" {
				file := filepath.Join(t.TempDir(), "wounded.json")
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
				var err error
				f, err = testGame(t).newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
			}
			frame := f.frame(false)
			for j, m := range frame.Party {
				wounded := mode != "guard" && mode != "interrupt" && mode != "early" && (mode != "spread" || j != 1)
				if wounded {
					if m.Wound != 4 || m.HealLoss != 30 {
						t.Fatalf("member %d wound %.2f loss %d", j, m.Wound, m.HealLoss)
					}
				} else if m.Wound != 0 || m.HealLoss != 0 {
					t.Fatalf("unexpected wound on %d", j)
				}
			}
			switch mode {
			case "rest":
				f.recall()
			case "expire":
				f.Foes = nil
				for range 41 {
					f.fight(.1)
				}
			}
			for j, m := range f.frame(false).Party {
				if (mode == "rest" || mode == "expire") && m.Wound != 0 {
					t.Fatal("wound persisted", m.Wound)
				}
				f.Progress.HP[j] = m.MaxHP - 20
				want := 10
				if m.Wound > 0 {
					want = 7
				}
				if got := -f.aid(&f.Progress, healer, j, 10).Amount; got != want {
					t.Fatalf("heal %d expected %d", got, want)
				}
				if got := -f.aid(&f.Progress, healer, j, 1).Amount; got != 1 {
					t.Fatal("lost small heal")
				}
				if got := -f.aid(&f.Progress, healer, j, 100).Amount; got != 19-want {
					t.Fatal("healing capped too early", got)
				}
			}
		})
	}
}

func TestGuardianNoticeLifetime(t *testing.T) {
	f, i := veteranGuardian(t)
	e := &f.Foes[i]
	e.Hits, e.Timer = 1, 0
	f.advanceFoe(i, .01)
	if f.frame(false).Message != f.rules.Resonance.Warning {
		t.Fatal("missing warning", f.frame(false).Message)
	}
	f.advanceFoe(i, e.Remaining)
	if f.frame(false).Message != f.rules.Resonance.Alert {
		t.Fatal("missing aftershock alert")
	}
	e.endWindup()
	if f.frame(false).Message != "" {
		t.Fatal("stale aftershock alert")
	}
	f.Progress.Message = "Loot"
	if f.frame(false).Message != "Loot" {
		t.Fatal("lost unrelated notice")
	}
}

func TestPatrolOpeningWound(t *testing.T) {
	base := fresh(t)
	for _, id := range []string{"load_pump_2", flockWolf, "load_sieve_1"} {
		t.Run(id, func(t *testing.T) {
			seed := copyCareer(t, base)
			seed.revivePatrol(id)
			i, enemy := seed.liveFoe(id)
			if enemy == nil {
				t.Fatal("missing patrol", id)
			}
			seed.Progress.XP = seed.rules.Levels[enemy.Level-1]
			seed.rest(&seed.Progress)
			seed.warp(enemy.add(point{X: 2}))
			seed.Target = id
			enemy.Chasing = true
			seed.advanceFoe(i, .05)
			opener := seed.currentPatrol(i).Opener
			if !liveBlast(enemy) || enemy.Cast != opener.Name {
				t.Fatal("opener missing", enemy.fieldCast)
			}
			for _, mode := range []string{"hit", "guard", "dodge", "interrupt"} {
				t.Run(mode, func(t *testing.T) {
					f := copyCareer(t, seed)
					e := &f.Foes[i]
					duration := e.Remaining
					switch mode {
					case "guard", "interrupt":
						f.resolveCast(mode, e)
					case "dodge":
						f.Members[0] = point{e.AOEX + e.Radius + 1, e.AOEZ}
					}
					var preview impactParty
					if liveBlast(e) {
						preview.blast(f, e, f.Shield)
					}
					projected := preview[0].afterWound(f, 0, 100, impactTick(duration))
					expected := mode == "hit" && opener.WoundOnHit
					hp := f.Progress.HP[0]
					f.advanceFoe(i, duration)
					wounded := f.Cooldowns["wound:"+f.Lineup[0]] > 0
					if expected != wounded || expected != (preview[0].woundUntil > 0) || projected != f.afterWound(0, 100) {
						t.Fatalf("wanted wound %t, projected until %.2f, actual %t", expected, preview[0].woundUntil, wounded)
					}
					if f.Progress.HP[0] != hp && (mode == "dodge" || mode == "interrupt") {
						t.Fatal("avoided opener dealt damage")
					}
				})
			}
		})
	}
}
