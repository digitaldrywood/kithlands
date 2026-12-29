package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestGraveyardLiving(t *testing.T) {
	f := fresh(t)
	if f.canReclaim() || len(f.bodyApproach()) != 0 {
		t.Fatal("living hero received a corpse route")
	}
}

func fallenCompany(t *testing.T) *fieldSession {
	t.Helper()
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, "")
	if err != nil {
		t.Fatal(err)
	}
	f.graveyards = true
	pulse(f, fieldCommand{Action: "create:alden:cleave:Rowan"})
	pulse(f, fieldCommand{Action: "story:leave"})
	e := f.foe("ravens")
	f.warp(e.add(point{X: -1.5}))
	waitFor(t, f, f.departed)
	return f
}

func checkGraveyardHits(t *testing.T, f *fieldSession, want ...recoveryHit) {
	t.Helper()
	if f.Afterlife == nil || f.Afterlife.Stage != "fallen" || len(f.Afterlife.Hits) != len(want) {
		t.Fatalf("wanted %d hits while fallen, got %+v", len(want), f.Afterlife)
	}
	for i, expected := range want {
		got := f.Afterlife.Hits[i]
		if got.Cast == "" && got.Impact != nil {
			t.Fatal("basic attack has a blast radius")
		}
		if got.Enemy != expected.Enemy || got.Hero != expected.Hero || got.Cast != expected.Cast || got.Damage != expected.Damage {
			t.Fatalf("hit %d got %+v, want %+v", i, got, expected)
		}
	}
}

func TestGraveyardRecapParty(t *testing.T) {
	f := marchingTrio(t)
	f.graveyards = true
	wolf, jelly := f.foe("ravens"), f.foe("bank")
	f.warp(wolf.point)
	f.hurt(jelly, f.Leader, 2, false)
	var want []recoveryHit
	for i, enemy := range []*foeState{wolf, jelly, wolf} {
		victim := f.Leader
		cast := f.rules.Foes[enemy.Kind].Cast
		if i == 1 {
			cast = ""
		}
		want = append(want, recoveryHit{
			Enemy: enemy.Name, Hero: f.hero(f.Lineup[victim]).Name,
			Cast: cast, Damage: f.Progress.HP[victim],
		})
		if cast == "" {
			f.hurt(enemy, victim, 5000, false)
		} else {
			f.hurtBy(enemy, victim, 5000, true, cast)
		}
		if i == 0 {
			f.hurt(jelly, victim, 5000, false)
		}
	}
	checkGraveyardHits(t, f, want...)
	path := filepath.Join(t.TempDir(), "fallen.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	next, err := f.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	checkGraveyardHits(t, next, want...)
	v := pulse(next, fieldCommand{Action: "recovery:revive"})
	if v.Afterlife == nil || v.Afterlife.Stage != "weak" || len(v.Afterlife.Hits) != 0 {
		t.Fatal("revival retained the previous defeat", v.Afterlife)
	}
}

func TestGraveyardImpactDepth(t *testing.T) {
	for _, guarded := range []bool{false, true} {
		f := fresh(t)
		f.graveyards = true
		i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == "vault_belfry" })
		e := &f.Foes[i]
		f.warp(e.point)
		f.Progress.HP[0] = 1
		e.Chasing = true
		if guarded {
			f.Shield = 2
		}
		phase := f.rules.Foes[e.Kind].Phases[0]
		e.HP = e.MaxHP / 2
		remaining, maximum := e.HP, e.MaxHP
		f.markCast(e, phase.Name, phase.Windup, 1.5, f.anchor().add(point{X: .75}))
		f.advanceFoe(i, e.Remaining)
		check := func(s *fieldSession) {
			t.Helper()
			if !s.departed() || len(s.Afterlife.Hits) != 1 {
				t.Fatal("missing impact")
			}
			last := s.Afterlife.Hits[0]
			if last.EnemyHP != remaining || last.EnemyMaxHP != maximum || last.Enemy != e.Name {
				t.Fatal("lost enemy health at impact", last)
			}
			got := last.Impact
			if got == nil || got.Guarded != guarded || got.Inside != .75 {
				t.Fatal("wrong impact recap", got)
			}
		}
		check(f)
		path := filepath.Join(t.TempDir(), "impact.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		next, err := f.newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		check(next)
	}
}

func TestGraveyardRecapWindup(t *testing.T) {
	f := fresh(t)
	f.graveyards = true
	i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == "vault_belfry" })
	if i < 0 {
		t.Fatal("missing belfry")
	}
	e := &f.Foes[i]
	f.warp(e.point)
	f.Progress.HP[0] = 2
	e.Chasing = true
	spec := f.rules.Foes[e.Kind]
	phase := spec.Phases[0]
	f.markCast(e, phase.Name, phase.Windup, phase.Radius, f.anchor())
	e.HP = 1
	f.advanceFoe(i, e.Remaining)
	checkGraveyardHits(t, f, recoveryHit{Enemy: e.Name, Hero: f.hero(f.Lineup[0]).Name, Cast: phase.Name, Damage: 2})
	pulse(f, fieldCommand{Action: "recovery:release"})
	if f.Afterlife == nil || f.Afterlife.Stage != "spirit" || len(f.Afterlife.Hits) != 0 {
		t.Fatal("spirit retained hit history", f.Afterlife)
	}
}

func TestGraveyardBelfryRecap(t *testing.T) {
	f, boss := belfryTrial(t, 6)
	f.graveyards = true
	boss.HP = boss.MaxHP / 8
	boss.Chasing = true
	remaining, maximum := boss.HP, boss.MaxHP
	for i := range f.Progress.Size {
		f.Progress.HP[i] = 7 + i
	}
	phases := f.rules.Foes[boss.Kind].Phases
	phase := phases[len(phases)-1]
	f.markCast(boss, phase.Name, phase.Windup, phase.Radius, f.anchor())
	f.advanceFoe(slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == boss.ID }), boss.Remaining)
	if !f.departed() || len(f.Afterlife.Hits) != f.Progress.Size {
		t.Fatal("missing party wipe", f.Afterlife)
	}
	for i, hit := range f.Afterlife.Hits {
		if hit.EnemyHP != remaining || hit.EnemyMaxHP != maximum || hit.Cast != phase.Name || hit.SameCast != (i > 0) || hit.Impact == nil {
			t.Fatal("inconsistent boss health or grouping", hit)
		}
	}
	if file := os.Getenv("KITHLANDS_BELFRY_RECAP"); file != "" {
		if err := f.save(file); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGraveyardSharedCast(t *testing.T) {
	for _, separate := range []bool{false, true} {
		f := marchingTrio(t)
		f.graveyards = true
		wolf := f.foe("ravens")
		f.warp(wolf.point)
		cast := f.rules.Foes[wolf.Kind].Cast
		other := *wolf
		other.ID += "_other"
		f.hurtBy(&other, 0, 5000, true, cast)
		f.hurtBy(wolf, 1, 5000, true, cast)
		if separate {
			f.Elapsed += combatStep
		}
		f.hurtBy(wolf, 2, 5000, true, cast)
		if f.Afterlife == nil || len(f.Afterlife.Hits) != 3 {
			t.Fatal("missing party recap")
		}
		hits := f.Afterlife.Hits
		if hits[0].SameCast || hits[1].SameCast || hits[2].SameCast == separate {
			t.Fatal("wrong cast grouping", hits)
		}
	}
}

func TestGraveyardRecapWindow(t *testing.T) {
	f := fresh(t)
	f.graveyards = true
	wolf, jelly := f.foe("ravens"), f.foe("bank")
	f.warp(wolf.point)
	hero := f.hero(f.Lineup[0]).Name
	f.hurt(jelly, 0, 2, false)
	f.Elapsed += .2
	f.Shield = 1
	before := f.Progress.HP[0]
	f.hurt(wolf, 0, 12, false)
	damage := before - f.Progress.HP[0]
	if damage <= 0 || damage >= 12 {
		t.Fatal("expected reduced incoming damage", damage)
	}
	f.Elapsed += 9.9
	f.Shield = 0
	before = f.Progress.HP[0]
	f.hurt(jelly, 0, 5000, false)
	checkGraveyardHits(t, f,
		recoveryHit{Enemy: wolf.Name, Hero: hero, Damage: damage},
		recoveryHit{Enemy: jelly.Name, Hero: hero, Damage: before},
	)
	if ago := f.Afterlife.Hits[0].Ago; ago < 9.89 || ago > 9.91 || f.Afterlife.Hits[1].Ago != 0 {
		t.Fatal("incorrect timing", f.Afterlife.Hits)
	}
	pulse(f, fieldCommand{Action: "recovery:revive"})
	before = f.Progress.HP[0]
	f.hurt(wolf, 0, 5000, false)
	checkGraveyardHits(t, f, recoveryHit{Enemy: wolf.Name, Hero: hero, Damage: before})
}

func TestGraveyardCooldowns(t *testing.T) {
	f := fallenCompany(t)
	f.Cooldowns["guard"] = 1
	f.Cooldowns["interrupt"] = .25
	pulse(f, fieldCommand{Action: "recovery:release"})
	before := f.Elapsed
	pulse(f, fieldCommand{Action: "recovery:walk"})
	for range 4 {
		pulse(f, fieldCommand{})
	}
	if f.Elapsed != before || f.Cooldowns["interrupt"] != 0 || f.Cooldowns["guard"] < .49 || f.Cooldowns["guard"] > .51 {
		t.Fatal("spirit walk should cool abilities while the encounter stays paused", f.Elapsed-before, f.Cooldowns)
	}
	f = reloadOrders(t, f)
	if f.Cooldowns["guard"] < .49 || f.Cooldowns["guard"] > .51 || f.Cooldowns["interrupt"] != 0 {
		t.Fatal("lost cooldowns on spirit reload", f.Cooldowns)
	}
}

func TestGraveyardWalk(t *testing.T) {
	f := fallenCompany(t)
	path := filepath.Join(t.TempDir(), "test.json")
	reload := func() {
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		next, err := f.newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		next.graveyards = true
		f = next
	}
	reload()
	if dir := os.Getenv("KITHLANDS_FALLEN_DIR"); dir != "" {
		out, err := os.MkdirTemp(dir, "fallen-*")
		if err != nil {
			t.Fatal(err)
		}
		if err = f.save(filepath.Join(out, "fallen.json")); err != nil {
			t.Fatal(err)
		}
		t.Log(out)
	}
	body := f.anchor()
	v := pulse(f, fieldCommand{Action: "retreat", DX: 1})
	if v.Afterlife.Stage != "fallen" || v.Party[0].HP != 0 || v.Combat || f.anchor() != body {
		t.Fatal("not fallen", v.Message)
	}
	v = pulse(f, fieldCommand{Action: "recovery:release"})
	if v.Afterlife.Stage != "spirit" || f.anchor() != f.rules.Spawn {
		t.Fatal("missing spirit", v.Message)
	}
	if len(v.Afterlife.Route) == 0 || v.Afterlife.Next == nil || v.Afterlife.Route[len(v.Afterlife.Route)-1].dist(body) > .01 {
		t.Fatal("missing spirit route", v.Afterlife)
	}
	if f.Afterlife.Route != nil || f.Afterlife.Next != nil || len(f.path) != 0 {
		t.Fatal("preview changed recovery or started travel")
	}
	reload()
	pulse(f, fieldCommand{Action: "recovery:reclaim"})
	if !f.departed() {
		t.Fatal("reclaimed from afar")
	}
	pulse(f, fieldCommand{Action: "loot-auto:on"})
	if f.AutoLoot {
		t.Fatal("accepted an ordinary command while dead")
	}
	pulse(f, fieldCommand{Action: "recovery:walk"})
	if len(f.path) == 0 {
		t.Fatal("no path")
	}
	pulse(f, fieldCommand{DX: 1})
	if len(f.path) != 0 {
		t.Fatal("did not override")
	}
	pulse(f, fieldCommand{Action: "recovery:walk"})
	waitFor(t, f, f.canReclaim)
	v = pulse(f, fieldCommand{Action: "recovery:reclaim"})
	if v.Afterlife != nil || v.Party[0].HP != v.Party[0].MaxHP || f.anchor().dist(body) > 3 {
		t.Fatal("failed to reclaim", v.Message)
	}
}

func TestGraveyardRevive(t *testing.T) {
	f := fallenCompany(t)
	v := pulse(f, fieldCommand{Action: "recovery:revive"})
	if v.Afterlife.Stage != "weak" || v.Afterlife.Remaining != weaknessDuration || f.anchor() != f.rules.Spawn {
		t.Fatal("not revived at camp", v.Message)
	}
	path := filepath.Join(t.TempDir(), "weak.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	next, err := f.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if next.Afterlife.Stage != "weak" || next.Afterlife.Remaining != weaknessDuration {
		t.Fatal("lost weakness")
	}
	damage := func(f *fieldSession) int {
		e := f.foe("ravens")
		before := e.HP
		f.hit(e, 0, 10, "link")
		return before - e.HP
	}
	if damage(f) != 8 {
		t.Fatal("weakness did not apply")
	}
	pulse(next, fieldCommand{})
	next.Afterlife.Remaining = .1
	v = pulse(next, fieldCommand{})
	if v.Afterlife != nil || damage(next) != 10 {
		t.Fatal("weakness did not end")
	}
}

func TestGraveyardGuardianRetry(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.graveyards = true
			pulse(f, fieldCommand{Action: "story:" + d.ID})
			f.Chapters[d.ID] = sentinel
			f.warp(f.place(d.stepID(fieldwork)).point)
			use(t, f, d.stepID(fieldwork))
			pulse(f, fieldCommand{Action: "reply:approach:" + d.ID + ":watch"})
			guardian := d.stepID(sentinel)
			waitFor(t, f, func() bool { return f.foe(guardian) != nil })
			e := f.foe(guardian)
			f.warp(e.point)
			waitFor(t, f, func() bool { return e.Remaining > 0 })
			f.Progress.HP[0] = 1
			f.advanceFoe(slices.IndexFunc(f.Foes, func(foe foeState) bool { return foe.ID == guardian }), e.Remaining)
			if !f.departed() {
				t.Fatal("opening cast did not defeat hero")
			}
			last := f.Afterlife.Hits[len(f.Afterlife.Hits)-1]
			if last.Impact == nil || last.Enemy != d.Chronicle.Guard || last.Cast == "" {
				t.Fatal("missing guardian hit", last)
			}
			path := filepath.Join(t.TempDir(), "guardian.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			g, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			pulse(g, fieldCommand{Action: "recovery:release"})
			pulse(g, fieldCommand{Action: "recovery:walk"})
			waitFor(t, g, g.canReclaim)
			frame := pulse(g, fieldCommand{Action: "recovery:reclaim"})
			if g.departed() || g.Chapters[d.ID] != sentinel || g.Marks["approach:"+d.ID] != standWatch || g.Marks["settled:"+d.ID] != 0 || frame.Story.ChoiceSite != "" || frame.Story.ContractBonus != g.guardianBonus(d, standWatch) {
				t.Fatal("lost guardian decision", frame.Message)
			}
			boss := g.foe(guardian)
			if boss == nil || boss.HP != boss.MaxHP || boss.Remaining > 0 || boss.Chasing {
				t.Fatal("guardian failed to reset", boss)
			}
			pulse(g, fieldCommand{Target: guardian})
			waitFor(t, g, func() bool { return boss.Remaining > 0 })
		})
	}
}

func TestGraveyardHomeland(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		f := fresh(t)
		f.graveyards = true
		pulse(f, fieldCommand{Action: "story:" + d.ID})
		playChapter(t, f, d, 0)
		e := f.foe(d.stepID(1))
		f.warp(e.point)
		if !f.hurt(e, 0, 5000, false) || !f.departed() {
			t.Fatal("expected graveyard", d.ID)
		}
		v := pulse(f, fieldCommand{Action: "recovery:release"})
		if f.anchor() != d.Start || f.Chapters[d.ID] != 1 || v.Story.ID != d.ID {
			t.Fatal("lost starter", d.ID, v.Message)
		}
		pulse(f, fieldCommand{Action: "recovery:walk"})
		waitFor(t, f, f.canReclaim)
	}
}

func TestGraveyardFront(t *testing.T) {
	f, boss := belfryTrial(t, 6)
	f.graveyards = true
	f.Leader = healer
	f.Formation = "spread"
	at := boss.add(point{X: -6})
	f.warp(at)
	f.Afterlife = &fieldRecovery{Stage: "spirit", point: at}
	f.Facing = point{Z: -1}
	f.recoverStep(fieldCommand{Action: "recovery:reclaim"}, 0)
	if f.Leader != healer || f.anchor() != at || f.Target != "" || f.ReturningGrace <= 0 {
		t.Fatal("reclaim changed the controlled hero or pulled the boss", f.Leader, f.Members)
	}
	if boss.dist(f.Members[tank]) >= boss.dist(f.Members[striker]) || boss.dist(f.Members[tank]) >= boss.dist(at) {
		t.Fatal("tank should be between the party and the Queen", boss.point, f.Members)
	}
	before := f.Members
	f = reloadOrders(t, f)
	for range 5 {
		pulse(f, fieldCommand{})
	}
	if f.Members != before || f.inBattle() {
		t.Fatal("party left the recovery formation", before, f.Members)
	}
}

func TestGraveyardFormation(t *testing.T) {
	f, _ := belfryTrial(t, 6)
	f.graveyards = true
	f.mesh = makeMesh([]fieldRect{{W: 20, D: 20}}, nil)
	f.Facing = point{1, 0}
	for _, formation := range []string{"column", "wedge", "spread"} {
		f.Formation = formation
		for leader := range 3 {
			f.Leader = leader
			for _, action := range []string{"recovery:revive", "recovery:reclaim"} {
				f.warp(point{2, 0})
				f.Afterlife = &fieldRecovery{Stage: "spirit", point: point{3, 0}, GraveX: -2}
				f.ReturningGrace = 0
				f.recoverStep(fieldCommand{Action: action}, 0)
				want := point{-2, 0}
				if action == "recovery:reclaim" {
					want.X = 2
				}
				if f.anchor() != want || f.Leader != leader || len(f.path) != 0 {
					t.Fatal(action, formation, leader, f.anchor())
				}
				before := f.Members
				for i, p := range before {
					for _, q := range before[:i] {
						if p.dist(q) < 1 || !f.mesh.clear(p, q) {
							t.Fatal(action, formation, leader, before)
						}
					}
				}
				f.move(combatStep)
				if f.Members != before {
					t.Fatal("formation drift", formation, before, f.Members)
				}
			}
		}
	}
}

func TestGraveyardParty(t *testing.T) {
	f, _ := belfryTrial(t, 6)
	first := f.Leader
	second := 0
	if first == second {
		second++
	}
	delete(f.Doctrine, f.Lineup[first])
	delete(f.Profiles, f.Lineup[first])
	f.assignPlan(second, 0)
	e := f.foe("ravens")
	f.warp(e.point)
	f.graveyards = true
	for i := range 3 {
		wiped := f.hurt(e, f.Leader, 5000, true)
		if wiped != (i == 2) || f.departed() != wiped {
			t.Fatal("expected only full wipe to release", i)
		}
	}
	pulse(f, fieldCommand{Action: "recovery:release"})
	v := pulse(f, fieldCommand{Action: "recovery:revive"})
	if f.anchor() != f.rules.Spawn {
		t.Fatal("leader missed graveyard", f.anchor())
	}
	for i, m := range v.Party {
		if m.HP != m.MaxHP || m.dist(f.anchor()) > 3.3 || !f.mesh.clear(f.anchor(), m.point) {
			t.Fatal("failed to restore party", m)
		}
		for _, other := range v.Party[:i] {
			if m.dist(other.point) < .7 {
				t.Fatal("companions overlap at graveyard", m.point, other.point)
			}
		}
	}
	if v.Leader == first || v.Party[first].Tactic.Switch != "auto" {
		t.Fatal("no automatic fallback for the original leader", v.Party[first].Tactic)
	}
	if v.Leader == second || v.Party[second].Tactic.Switch != "preset" || v.Party[second].Tactic.Mode != 0 {
		t.Fatal("explicit manual orders were lost", v.Party[second].Tactic)
	}
}

func TestGraveyardLockCheckpoint(t *testing.T) {
	f := lockCampaign(t).f
	f.graveyards = true
	enemy := &f.Foes[0]
	for range 3 {
		f.hurt(enemy, f.Leader, 5000, true)
	}
	if f.departed() || f.anchor() != f.rules.Spawn || f.Progress.HP[f.Leader] == 0 || f.Lock == nil {
		t.Fatal("lost the lock checkpoint")
	}
}

func TestGraveyardContractDefeat(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			f.graveyards = true
			f.questItem("contract:"+d.ID, 2)
			f.contractAction(d.ID)
			stage := slices.IndexFunc(d.Stages, func(s contractStage) bool { return s.Elite != "" })
			f.Contract.Index = stage
			f.warp(f.contractGoal().point)
			f.spawnWave()
			e := f.contractEnemies()[0]
			e.HP /= 2
			for range 3 {
				f.hurtBy(e, f.Leader, 5000, true, d.Guardian.Phases[0].Name)
			}
			if !f.departed() || f.Contract == nil || f.inBattle() || e.HP != e.MaxHP || len(f.Afterlife.Hits) != 3 {
				t.Fatal("guardian defeat must preserve contract and reset surviving guardian", f.Progress.Message)
			}
			for _, action := range []string{"reclaim", "revive"} {
				g := reloadOrders(t, f)
				pulse(g, fieldCommand{Action: "contract:leave"})
				if g.Contract == nil || !g.departed() {
					t.Fatal("ordinary input while down")
				}
				if action == "reclaim" {
					pulse(g, fieldCommand{Action: "recovery:release"})
					if g.anchor() != g.story(d.ID).Start || g.canReclaim() {
						t.Fatal("wrong graveyard", g.anchor())
					}
					g = reloadOrders(t, g)
					pulse(g, fieldCommand{Action: "recovery:walk"})
					waitFor(t, g, g.canReclaim)
				}
				pulse(g, fieldCommand{Action: "recovery:" + action})
				g = reloadOrders(t, g)
				if g.departed() || g.Contract == nil || g.Contract.Index != stage || g.Contract.Wave != 1 || g.Marks["contract:"+d.ID] != 2 || g.Gold != f.Gold || g.Progress.XP != f.Progress.XP {
					t.Fatal("lost fight or paid twice", action)
				}
				pulse(g, fieldCommand{})
				if action == "revive" && (g.inBattle() || g.Afterlife == nil || g.Afterlife.Stage != "weak" || g.inPatrolRange(g.anchor())) {
					t.Fatal("unsafe revival", g.anchor())
				}
				if action == "reclaim" && (g.Afterlife != nil || g.ReturningGrace <= 0) {
					t.Fatal("missing reclaim protection")
				}
			}
		})
	}
}

func TestContractReclaimDelay(t *testing.T) {
	f := contractParty(t, "alden")
	f.graveyards = true
	f.contractAction("alden")
	f.Contract.Index = 1
	f.warp(f.contractGoal().point)
	f.spawnWave()
	for _, e := range f.contractEnemies() {
		f.hit(e, tank, e.HP, "link")
	}
	if !f.fall() {
		t.Fatal("missing recovery during reinforcement delay")
	}
	pulse(f, fieldCommand{Action: "recovery:release"})
	pulse(f, fieldCommand{Action: "recovery:walk"})
	waitFor(t, f, f.canReclaim)
	pulse(f, fieldCommand{Action: "recovery:reclaim"})
	for range 30 {
		v := pulse(f, fieldCommand{})
		if v.Reinforcements != nil || v.Combat || v.Target != "" {
			t.Fatal("reinforcements during protection")
		}
	}
	f = reloadOrders(t, f)
	waitFor(t, f, func() bool { return f.frame(false).Reinforcements != nil })
	waitFor(t, f, f.inBattle)
	if f.Contract.Wave != 2 || f.ReturningGrace > 0 {
		t.Fatal("failed to resume wave")
	}
}

func TestContractWipeKeepsLoot(t *testing.T) {
	f := contractParty(t, "mira")
	f.graveyards = true
	f.contractAction("mira")
	f.Contract.Index = 2
	f.warp(f.contractGoal().point)
	f.spawnWave()
	boss := f.contractEnemies()[0]
	f.hit(boss, tank, boss.HP, "link")
	f.warp(f.contractGoal().point)
	f.spawnWave()
	pair := f.contractEnemies()
	f.hit(pair[0], tank, pair[0].HP, "link")
	if len(f.Drops) != 1 {
		t.Fatal("missing first drop")
	}
	drop, xp := f.Drops[0].ID, f.Progress.XP
	for range 3 {
		f.hurt(pair[1], f.Leader, 5000, true)
	}
	f = reloadOrders(t, f)
	pulse(f, fieldCommand{Action: "recovery:revive"})
	if f.Contract == nil || f.contractEnemies()[0].HP != 0 || f.Progress.XP != xp || len(f.Drops) != 1 || f.Drops[0].ID != drop {
		t.Fatal("first defeat or drop lost")
	}
	last := f.contractEnemies()[1]
	f.hit(last, tank, last.HP, "link")
	if last.HP <= 0 || f.Contract.Delay > 0 {
		t.Fatal("graveyard weakness did not reduce damage")
	}
	f.hit(last, tank, 2*last.HP, "link")
	f.contractTick(reinforcementDelay)
	if f.Contract.Wave != 2 || len(f.Drops) != 1 || f.Drops[0].ID != drop || !f.Drops[0].ContractDrop {
		t.Fatal("missing next wave or duplicate payout")
	}
}

func TestGraveyardRescueDefeat(t *testing.T) {
	f := fresh(t)
	f.graveyards = true
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.Battles = 2
	f.Progress.Wins = 2
	f.Progress.BossWins = 1
	f.awardXP(1100)
	f.Rescue = rescueState{Index: 5, Secured: map[string]bool{"cf_pat03": true}}
	f.frontierAction("frontier:go")
	if !f.Rescue.Active {
		t.Fatal("rescue did not start")
	}
	for range 3 {
		f.hurt(&f.Foes[0], f.Leader, 5000, true)
	}
	if !f.departed() || !f.Rescue.Active || f.Rescue.Index != 5 || !f.Rescue.Secured["cf_pat03"] {
		t.Fatal("rescue progress lost")
	}
	for i, stage := range f.rescue.Stages {
		t.Run(stage.ID, func(t *testing.T) {
			g := marchingTrio(t)
			g.graveyards = true
			g.Rescue = rescueState{Active: true, Index: i, Reckoning: i >= g.rescue.Boundary, Secured: map[string]bool{"cf_pat03": i > 2}}
			g.deployFrontier()
			g.warp(g.place(stage.ID).point)
			g.Rescue.Channel = stage.Seconds
			g.walkCrew(.1)
			if stage.Escort {
				g.directCrew("frontier:crew:haul:" + stage.ID)
			}
			follower := g.Rescue.Follower
			if !g.fall() || g.Rescue.Channel != 0 {
				t.Fatal("failed to stop at defeat")
			}
			start := 0
			if g.Rescue.Reckoning {
				start = g.rescue.Boundary
			}
			grave := g.place(g.rescue.Stages[max(start, i-1)].ID).point
			h := reloadOrders(t, g)
			pulse(h, fieldCommand{Action: "recovery:revive"})
			if h.anchor() != grave || h.inPatrolRange(grave) || !h.Rescue.Active || h.Rescue.Index != i || h.Afterlife == nil || h.Afterlife.Stage != "weak" {
				t.Fatal("unsafe checkpoint", grave, h.anchor(), h.Progress.Message)
			}
			if crew := h.crewDuty(stage); stage.Escort && (crew == nil || !crew.Hauling || crew.Range > 3) {
				t.Fatal("escort missing at revival", crew)
			}
			pulse(g, fieldCommand{Action: "recovery:release"})
			g = reloadOrders(t, g)
			if g.anchor() != grave || !g.departed() {
				t.Fatal("spirit lost checkpoint")
			}
			pulse(g, fieldCommand{Action: "recovery:walk"})
			for step := 0; step < 600 && !g.canReclaim(); step++ {
				pulse(g, fieldCommand{})
			}
			pulse(g, fieldCommand{Action: "recovery:reclaim"})
			if !g.Rescue.Active || g.Rescue.Index != i || g.Rescue.Secured["cf_pat03"] != (i > 2) || g.ReturningGrace <= 0 || g.departed() {
				t.Fatal("lost voyage on return")
			}
			if stage.Escort && (g.Rescue.Follower != follower || !g.crewDuty(stage).Hauling) {
				t.Fatal("escort lost on return")
			}
		})
	}
}

func TestGraveyardDungeon(t *testing.T) {
	for _, tc := range []struct{ enemy, exit string }{
		{"vault_dawn", "vault_exit"},
		{"vault_belfry", "vault_return"},
		{"vault_ash", "amber_exit"},
		{"vault_hound", "amber_return"},
	} {
		t.Run(tc.enemy, func(t *testing.T) {
			f := fresh(t)
			f.graveyards = true
			f.unlock("rook")
			f.unlock("mira")
			f.awardXP(f.rules.Levels[6])
			f.rest(&f.Progress)
			enemy := f.foe(tc.enemy)
			body := enemy.point
			f.warp(body)
			enemy.Chasing = true
			for range 3 {
				f.hurt(enemy, f.Leader, 5000, true)
			}
			v := f.frame(false)
			if v.Afterlife == nil || v.Afterlife.Stage != "fallen" || v.Afterlife.point != body {
				t.Fatal("no local release", v.Message)
			}
			grave := point{v.Afterlife.GraveX, v.Afterlife.GraveZ}
			if grave.dist(f.place(tc.exit).point) > 1.1 {
				t.Fatal("wrong grave", grave)
			}
			reload := func() *fieldSession {
				t.Helper()
				path := filepath.Join(t.TempDir(), "party.json")
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				loaded, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				loaded.graveyards = true
				return loaded
			}
			f = reload()
			spirit := pulse(f, fieldCommand{Action: "recovery:release"})
			if spirit.Afterlife == nil || spirit.Afterlife.Stage != "spirit" || f.anchor() != grave || spirit.Afterlife.GraveX != grave.X || spirit.Afterlife.GraveZ != grave.Z {
				t.Fatal("wrong spirit location", f.anchor())
			}
			revived := reload()
			pulse(revived, fieldCommand{Action: "recovery:revive"})
			if revived.anchor() != grave || !revived.near(revived.place(tc.exit)) {
				t.Fatal("revival out of reach", revived.anchor())
			}
			for range 320 {
				revived.fight(combatStep)
				if revived.inBattle() || revived.departed() {
					t.Fatal("graveyard in patrol range", grave)
				}
			}
			f = reload()
			pulse(f, fieldCommand{Action: "recovery:walk"})
			waitFor(t, f, func() bool { return len(f.path) == 0 })
			stop := f.anchor()
			if !f.canReclaim() || stop.dist(body) < 2.5 {
				t.Fatalf("spirit stopped %.2fm from body %v at %v", stop.dist(body), body, stop)
			}
			v = pulse(f, fieldCommand{Action: "recovery:reclaim"})
			if v.ReturningGrace != 5 || v.Afterlife != nil || f.anchor() != stop || len(v.Path) != 0 {
				t.Fatal("failed to reclaim in place", v.Message, f.anchor(), stop)
			}
			v = pulse(f, fieldCommand{})
			if f.anchor() != stop || len(v.Path) != 0 {
				t.Fatal("party moved without a command", f.anchor(), stop)
			}
			if tc.enemy != "vault_belfry" && tc.enemy != "vault_hound" {
				return
			}
			if v.Escape == nil {
				t.Fatal("no escape direction beside boss", stop, grave)
			}
			safeDuringGrace := false
			for range 60 {
				var cmd fieldCommand
				if v.Escape != nil && len(v.Path) == 0 {
					if v.Escape.dist(grave) >= f.anchor().dist(grave) {
						t.Fatal("escape points away from grave", f.anchor(), *v.Escape, grave)
					}
					cmd = fieldCommand{Go: true, point: *v.Escape}
				}
				v = pulse(f, cmd)
				if v.Combat || v.Afterlife != nil {
					t.Fatal("escape drew patrol", f.anchor(), v.Message)
				}
				if v.ReturningGrace > 0 && v.Escape == nil {
					if f.inPatrolRange(f.anchor()) {
						t.Fatal("escape marker disappeared inside aggro range", f.anchor())
					}
					safeDuringGrace = true
				}
			}
			if !safeDuringGrace || v.ReturningGrace != 0 || v.Escape != nil || f.anchor().dist(grave) >= stop.dist(grave) || len(v.Party) != 3 {
				t.Fatal("failed to reach safety", f.anchor(), grave, v.ReturningGrace, v.Escape)
			}
			for _, member := range v.Party {
				if member.HP != member.MaxHP {
					t.Fatal("party injured during escape", member)
				}
			}
		})
	}
}

func TestGraveyardGrace(t *testing.T) {
	f := fallenCompany(t)
	pulse(f, fieldCommand{Action: "recovery:release"})
	pulse(f, fieldCommand{Action: "recovery:walk"})
	waitFor(t, f, f.canReclaim)
	v := pulse(f, fieldCommand{Action: "recovery:reclaim"})
	if v.Afterlife != nil || v.ReturningGrace != 5 || v.Combat {
		t.Fatal("missing grace", v.Message)
	}
	enemyHP := f.foe("ravens").HP
	for range 20 {
		pulse(f, fieldCommand{})
	}
	path := filepath.Join(t.TempDir(), "protected.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	next, err := f.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	v = pulse(next, fieldCommand{Init: true})
	if v.ReturningGrace < 2.99 || v.ReturningGrace > 3.01 {
		t.Fatal("protection reset on reload", v.ReturningGrace)
	}
	for range 29 {
		v = pulse(next, fieldCommand{})
	}
	if v.Combat || v.ReturningGrace <= 0 || next.foe("ravens").HP != enemyHP || v.Party[0].HP != v.Party[0].MaxHP {
		t.Fatal("unprotected", v.Message, v.ReturningGrace)
	}
	pulse(next, fieldCommand{})
	v = pulse(next, fieldCommand{})
	if !v.Combat || v.ReturningGrace != 0 {
		t.Fatal("patrol failed to reengage", v.Message)
	}
	for _, cmd := range []fieldCommand{{Target: "ravens"}, {Action: "engage:ravens"}, {Action: "slash"}, {Action: "use:mint"}} {
		restored, err := f.newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		restored.dirty = false
		v = pulse(restored, cmd)
		if v.ReturningGrace != 0 || !restored.dirty {
			t.Fatal("command kept protection", cmd)
		}
	}
	before := f.anchor()
	v = pulse(f, fieldCommand{DX: -1})
	if v.ReturningGrace == 0 || before == f.anchor() {
		t.Fatal("movement cancelled grace")
	}
	f.ReturningGrace = 6
	if err = f.save(path); err != nil {
		t.Fatal(err)
	}
	if _, err = f.newField(fieldShared, path); err == nil {
		t.Fatal("invalid timer accepted")
	}
}

func TestGraveyardPossessions(t *testing.T) {
	for _, choice := range []string{"reclaim", "revive"} {
		t.Run(choice, func(t *testing.T) {
			f := fallenCompany(t)
			f.Gold = 43
			f.Goods["mint"] = 9
			f.rollGear("weirguard_head", 1)
			gear, goods := slices.Clone(f.Equipment), maps.Clone(f.Goods)
			path := filepath.Join(t.TempDir(), "fallen.json")
			for _, action := range []string{"release", choice, choice} {
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				next, err := f.newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				f = next
				f.graveyards = true
				if action == "reclaim" && f.departed() {
					pulse(f, fieldCommand{Action: "recovery:walk"})
					waitFor(t, f, f.canReclaim)
				}
				pulse(f, fieldCommand{Action: "recovery:" + action})
				if f.Gold != 43 || !maps.Equal(goods, f.Goods) || !slices.Equal(gear, f.Equipment) {
					t.Fatalf("possessions changed on %s: %d %v %v", action, f.Gold, f.Goods, f.Equipment)
				}
			}
			if f.departed() {
				t.Fatal("failed to recover")
			}
		})
	}
}

func TestGraveyardLongPatrol(t *testing.T) {
	f := fresh(t)
	i, e := f.liveFoe("ravens")
	if e == nil {
		t.Fatal("missing ravens")
	}
	for n := range f.Foes {
		if n != i {
			f.Foes[n].HP = 0
		}
	}
	at := e.point
	reach := f.patrolReach(e.ID, f.combatSpec(e.fieldEnemy).Aggro)
	p := &f.world.Patrols[i]
	p.point = at.add(point{X: reach + 20})
	p.ToX, p.ToZ = at.X, at.Z
	e.point = p.point
	if f.patrolThreatens(at, true) {
		t.Fatal("distant patrol called for a retreat")
	}
	e.point = at.add(point{X: reach + 1})
	if f.inPatrolRange(at) || !f.patrolThreatens(at, true) {
		t.Fatal("no warning for approaching patrol")
	}
}
