package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Only fixture creation is synthetic. A regular field save supplies a late
// encounter with Scrip and his scribe already engaged. Offset the first swing
// so the browser can render the initial selection before the first hit.
func stewardParty(t *testing.T) *fieldSession {
	t.Helper()
	f := lockCampaign(t).f
	f.Lock = &lockRun{Phase: "steward", Leg: 3, Captains: f.Lineup}
	f.rest(&f.Progress)
	f.wakeLock("captain")
	f.wakeLock("scribe")
	boss, bat := f.foe("lock_captain"), f.foe("lock_scribe")
	f.warp(boss.point.add(point{1.5, 1.5}))
	boss.HP = 124
	boss.Chasing, bat.Chasing = true, true
	boss.Threat[tank], bat.Threat[tank] = 400, 400
	boss.Phase = 3
	boss.Timer, bat.Timer = 8.0, 2.4
	f.Target = bat.ID
	f.Attack = [3]float64{4, 4, 1}
	for i := range f.Progress.Size {
		pair := f.profilePair(i)
		normal, elite := pair.Normal, pair.Boss
		normal.Target, elite.Target = "focus", "wounded"
		for _, p := range []*tacticProfile{&normal, &elite} {
			p.Damage = i != healer
			p.Evade = true
			if i == tank {
				p.Moves = []string{"interrupt", "guard"}
			}
			if i == striker {
				p.Moves = []string{}
			}
		}
		setProfile(t, f, i, "normal", normal)
		setProfile(t, f, i, "boss", elite)
	}
	return f
}

// Stage the real Tempest opening in the steward's hall. With Rook in
// control, Alden must run around the circle to get back into melee.
// Suppress interrupts so neither the test nor the browser can skip it.
func TestStormbreakInterception(t *testing.T) {
	f := stewardParty(t)
	boss := f.foe("lock_captain")
	rule := f.rules.Tempest.Opening
	f.Leader, f.Target, f.Formation = striker, boss.ID, "column"
	f.Members[striker] = boss.point.add(point{X: -3.8})
	f.Members[tank] = f.anchor().add(point{X: -rule.Radius - .5})
	f.Members[healer] = f.anchor().add(point{Z: 2})
	p := f.profilePair(tank).Boss
	p.Moves = []string{}
	setProfile(t, f, tank, "boss", p)
	f.markCast(boss, rule.Name, rule.Windup, rule.Radius, f.anchor())
	if path := os.Getenv("KITHLANDS_DETOUR_FIXTURE"); path != "" {
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
	}
	reached := false
	for tick := 0; tick < 50 && boss.Remaining > 0; tick++ {
		if f.insideImpact(tank, f.anchor(), rule.Radius) || f.Leader != striker || f.Target != boss.ID {
			t.Fatal("lost formation or entered Stormbreak", f.Members)
		}
		if !reached && f.Members[tank].dist(boss.point) < f.attackReach(tank) {
			t.Logf("in reach with %.2fs remaining", boss.Remaining)
			reached = true
		}
		pulse(f, fieldCommand{})
	}
	if !reached || boss.Remaining > 0 {
		t.Fatal("missed interception or unresolved cast", f.Members)
	}
}

func TestRockfallFlank(t *testing.T) {
	f := marchingTrio(t)
	f.journalAction("guide:seen")
	e := f.foe("slate")
	f.warp(e.add(point{X: 1.5}))
	f.Target, e.Chasing, e.Threat[tank] = e.ID, true, 100
	f.Formation = "wedge"
	f.Members[healer] = e.add(point{X: 9.2, Z: -1.35})
	f.Members[striker] = e.add(point{X: 5.84, Z: 1.35})
	f.Attack = [3]float64{5, 5, 5}
	f.Doctrine = map[string]int{f.Lineup[healer]: 3}
	center := f.combatPosition(healer, e, point{Z: -1})
	f.markCast(e, "Rockfall", 1.6, 2.35, center)
	file := filepath.Join(t.TempDir(), "flank.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	game := testGame(t)
	game.chooseFounder = true
	g, err := game.newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	boss := g.foe("slate")
	if !liveBlast(boss) || boss.dist(g.Members[healer]) <= g.attackReach(healer) {
		t.Fatal("missing blocked lane", g.Members)
	}
	reached := false
	for tick := 0; tick < 40 && liveBlast(boss); tick++ {
		pulse(g, fieldCommand{Init: tick == 0})
		if g.insideImpact(healer, center, 2.35) || g.anchor() != f.anchor() {
			t.Fatal("entered warning or moved leader", g.Members)
		}
		at := g.Members[healer]
		if liveBlast(boss) && boss.dist(at) < g.attackReach(healer) && g.mesh.clear(at, boss.point) {
			reached = true
		}
	}
	if !reached || liveBlast(boss) {
		t.Fatal("lost shot before impact", g.Members, center, boss.Remaining)
	}
	if dest := os.Getenv("KITHLANDS_FLANK_FIXTURE"); dest != "" {
		if err := f.save(dest); err != nil {
			t.Fatal(err)
		}
	}
}

func impactChainParty(t *testing.T, first, second string) (*fieldSession, int) {
	t.Helper()
	f := stewardParty(t)
	f.Attack = [3]float64{12, 12, 12}
	total := 0
	for i, id := range []string{first, second} {
		e := f.foe(id)
		spec := f.combatSpec(e.fieldEnemy)
		cast := spec.Cast
		if len(spec.Phases) > 0 {
			cast = spec.Phases[e.Phase-1].Name
		}
		f.markCast(e, cast, 2.5+float64(i)*.8, 2.4, f.anchor())
		total += f.incomingDamage(e, tank, f.announcedPower(e), true, false)
	}
	return f, total
}

func TestImpactRefundFixture(t *testing.T) {
	f, _ := impactChainParty(t, "lock_scribe", "lock_captain")
	f.Shield = 2.9
	key := f.rhythmKey(healer)
	f.Cooldowns[key] = f.rules.Rhythms.Window
	path := filepath.Join(t.TempDir(), "refund.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	game := testGame(t)
	game.chooseFounder = true
	g, err := game.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	opening := g.frame(false).Party[tank]
	if opening.Impact <= 0 || !opening.ImpactGuarded || opening.ImpactDamage != 0 || opening.ImpactTotal <= 0 || opening.ImpactTotal >= opening.HP {
		t.Fatalf("expected a refunded first blast and harmful second blast, got %d and %d total with %d HP", opening.ImpactDamage, opening.ImpactTotal, opening.HP)
	}
	waitFor(t, g, func() bool { return !liveBlast(g.foe("lock_scribe")) })
	next := g.frame(false).Party[tank]
	if next.HP != opening.HP || g.Cooldowns[key] > 0 || next.ImpactDamage != opening.ImpactTotal {
		t.Fatalf("expected Ripple to absorb first blast, got %d HP and %d incoming", next.HP, next.ImpactDamage)
	}
	waitFor(t, g, func() bool { return !liveBlast(g.foe("lock_captain")) })
	if got := g.Progress.HP[tank]; got != opening.HP-opening.ImpactTotal {
		t.Fatalf("expected %d HP after both blasts, got %d", opening.HP-opening.ImpactTotal, got)
	}
	if dest := os.Getenv("KITHLANDS_REFUND_FIXTURE"); dest != "" {
		if err := f.save(dest); err != nil {
			t.Fatal(err)
		}
	}
}

func TestImpactChainFixture(t *testing.T) {
	f, total := impactChainParty(t, "lock_captain", "lock_scribe")
	f.Progress.HP[tank] = total
	if m := f.frame(false).Party[tank]; !m.ChainLethal || m.ImpactLethal || m.ImpactTotal != total {
		t.Fatal("missing lethal chain", m.ImpactTotal, total)
	}
	if path := os.Getenv("KITHLANDS_CHAIN_FIXTURE"); path != "" {
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFinisherBattleFixture(t *testing.T) {
	t.Run("echo", func(t *testing.T) {
		finisherBattle(t, 1, "echo", "KITHLANDS_FINISHER_FIXTURE", 0)
	})
	t.Run("chorus", func(t *testing.T) {
		finisherBattle(t, 0, "chorus", "KITHLANDS_CHORUS_FIXTURE", 1<<healer)
	})
}

func finisherBattle(t *testing.T, tree int, effect, fixture string, recipients uint8) {
	f := stewardParty(t)
	f.awardXP(5020)
	id := f.Lineup[striker]
	slot := f.rules.Mastery.Trees.Classes[f.hero(id).Trait].Slot
	track := f.Masteries[id]
	for local, count := range []int{5, 3, 2, 5, 3, 5, 2, 5, 3, 0, 1, 1} {
		for range count {
			track.advanceTalent(slot, talentIndex(tree, local))
		}
	}
	track.Forks[slot] = true
	f.Masteries[id] = track
	if err := f.checkTraining(&f.expedition); err != nil {
		t.Fatal(err)
	}
	f.Leader, f.Target = striker, "lock_captain"
	f.Attack[striker] = 5
	if effect == "chorus" {
		f.Mana[healer] = 17
		f.Members[healer] = f.anchor().add(point{X: -4, Z: 2})
	}
	candidate := filepath.Join(t.TempDir(), "trained.json")
	if err := f.save(candidate); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, candidate)
	if err != nil {
		t.Fatal(err)
	}
	pulse(g, fieldCommand{Init: true})
	cmd := fieldCommand{Action: "spark"}
	for range 120 {
		v := pulse(g, cmd)
		cmd = fieldCommand{}
		for _, e := range v.Events {
			if e.Finisher == effect && e.Actor == "1" && e.Label != "" {
				if e.Recipients != recipients {
					t.Fatalf("%s recipients %03b, want %03b", effect, e.Recipients, recipients)
				}
				if path := os.Getenv(fixture); path != "" {
					if err := os.Link(candidate, path); err != nil {
						t.Fatal(err)
					}
				}
				return
			}
		}
	}
	t.Fatal("no trained strike during the Steward fight")
}

func TestKilnFixture(t *testing.T) {
	path := os.Getenv("KITHLANDS_KILN_FIXTURE")
	if path == "" {
		t.Skip("set KITHLANDS_KILN_FIXTURE to write the encounter")
	}
	f := stewardParty(t)
	f.handoff(striker)
	f.Target = "lock_captain"
	f.useHeritage(f.ancestralAbility())
	f.emberTick(.5)
	f.handoff(tank)
	if f.Pool.Ticks != 4 || f.Pool.Next != .5 {
		t.Fatal("expected a burning pool", f.Progress.Message, f.Pool)
	}
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
}

func TestPartyBattleFixture(t *testing.T) {
	path := os.Getenv("KITHLANDS_BATTLE_FIXTURE")
	f := stewardParty(t)
	dir := t.TempDir()
	if path != "" {
		dir = filepath.Dir(path)
	}
	work, err := os.MkdirTemp(dir, ".battle-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	candidate := filepath.Join(work, "battle.json")
	if err := f.save(candidate); err != nil {
		t.Fatal(err)
	}
	game := testGame(t)
	game.chooseFounder = true
	g, err := game.newField(fieldShared, candidate)
	if err != nil {
		t.Fatal(err)
	}
	initial := pulse(g, fieldCommand{Init: true})
	if initial.Creating || !initial.Combat || initial.Party[striker].Priority != "wounded" || initial.Target != "lock_scribe" {
		t.Fatal("invalid combat", initial.Creating, initial.Combat, initial.Target, initial.Party[striker].Priority, g.foe("lock_scribe"), g.foe("lock_captain"), g.anchor())
	}
	handoffs := map[int]int{10: healer, 25: tank, 49: striker, 70: tank}
	stage := 0
	for j := 0; j < 350; j++ {
		cmd := fieldCommand{}
		if who, ok := handoffs[j]; ok {
			cmd.Leader = &who
		}
		v := pulse(g, cmd)
		for _, e := range v.Events {
			if e.Actor != "1" || e.Kind != "spark" {
				continue
			}
			t.Log(j, v.Leader, v.Party[striker].Tactic.Active, e.Target, e.Amount)
			switch {
			case stage == 0 && e.Target == "lock_captain" && v.Leader == tank:
				stage++
			case stage == 1 && e.Target == "lock_scribe" && v.Leader == striker:
				stage++
			case stage == 2 && e.Target == "lock_captain" && v.Leader == tank:
				stage++
			case stage == 3 && e.Target == "lock_scribe" && v.Party[striker].Tactic.Active == "normal":
				stage++
			}
		}
		if stage == 4 {
			break
		}
	}
	if stage != 4 {
		t.Fatal("combat rehearsal", stage, g.Progress.Message, g.Progress.HP, g.Target, g.foe("lock_scribe"), g.foe("lock_captain"))
	}
	if path != "" {
		if err := os.Link(candidate, path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMeleeFixture(t *testing.T) {
	path := os.Getenv("KITHLANDS_MELEE_FIXTURE")
	if path == "" {
		t.Skip("set KITHLANDS_MELEE_FIXTURE")
	}
	if err := meleeCompany(t).save(path); err != nil {
		t.Fatal(err)
	}
}

func meleeCompany(t *testing.T) *fieldSession {
	t.Helper()
	f := marchingTrio(t)
	f.unlock("vara")
	f.swap("vara")
	f.journalAction("guide:seen")
	e := f.foe("wood_wolf")
	f.warp(e.add(point{X: 1.25}))
	f.Leader, f.Target = striker, e.ID
	f.Members[tank] = e.add(point{X: 1.25, Z: .35})
	f.Members[healer] = e.add(point{X: 6})
	e.Chasing, e.Threat[tank], e.Timer = true, 300, 5
	f.Attack = [3]float64{5, 5, 5}
	return f
}

func TestMeleePursuitHandoff(t *testing.T) {
	f := meleeCompany(t)
	e := f.foe(f.Target)
	for tick := range 36 {
		if tick == 18 {
			f.handoff(healer)
		}
		pulse(f, fieldCommand{})
		if tick < 5 {
			continue
		}
		gap := f.Members[tank].dist(f.Members[striker])
		if gap < 1.1 || e.dist(f.Members[tank]) >= f.attackReach(tank) || e.dist(f.Members[striker]) >= f.attackReach(striker) || e.dist(f.Members[healer]) < 4.5 {
			t.Fatalf("lost formation at tick %d, gap %.3f, enemy %v, heroes %v", tick, gap, e.point, f.Members)
		}
	}
}

func TestWolfDeadEndHandoff(t *testing.T) {
	f := marchingTrio(t)
	f.journalAction("guide:seen")
	wolf := f.foe("wood_wolf")
	wolf.Chasing, wolf.Threat[tank], wolf.Timer = true, 300, 8
	f.Attack = [3]float64{10, 10, 10}
	f.Formation = "column"
	wolf.point = point{4.2, -6.5}
	f.warp(point{3.2, -6.5})
	f.Members[healer] = wolf.point
	f.Members[striker] = point{9.8, -6.5}
	f.Leader, f.Target = healer, wolf.ID
	path := filepath.Join(t.TempDir(), "passage.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	game := testGame(t)
	game.chooseFounder = true
	g, err := game.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	pulse(g, fieldCommand{Init: true})
	if g.Leader != healer || g.Members != f.Members {
		t.Fatal("lost opening formation", g.Leader, g.Members)
	}
	for range 10 {
		pulse(g, fieldCommand{})
	}
	held := g.Members
	g.handoff(tank)
	enemy := g.foe(wolf.ID)
	for tick := range 36 {
		pulse(g, fieldCommand{})
		if !enemy.Chasing || g.Members[tank] != held[tank] || g.Members[striker].dist(held[striker]) > .5 || !g.aidVisible(healer, tank) {
			t.Fatal("lost support during withdrawal", tick, g.Members)
		}
	}
	if d := enemy.dist(g.Members[healer]); d < 4.5 || d >= g.attackReach(healer) {
		t.Fatal("healer failed to clear the passage", d, g.Members)
	}
}

func TestWolfBreakContact(t *testing.T) {
	f := marchingTrio(t)
	f.journalAction("guide:seen")
	e := f.foe("wood_wolf")
	f.warp(e.add(point{Z: 1.45}))
	f.Members[healer] = e.add(point{Z: -1.2})
	f.Members[striker] = e.add(point{X: 1.9, Z: 4})
	f.Target = e.ID
	e.Chasing, e.Threat[tank], e.Timer = true, 300, 3
	f.Attack = [3]float64{4, 4, 4}
	path := filepath.Join(t.TempDir(), "wolf.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	game := testGame(t)
	game.chooseFounder = true
	g, err := game.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	pulse(g, fieldCommand{Init: true})
	wolf := g.foe(e.ID)
	if distance := wolf.dist(g.Members[healer]); distance > 1.21 || distance < 1.19 {
		t.Fatal("lost opening positions", distance)
	}
	for tick := range 26 {
		pulse(g, fieldCommand{})
		distance := wolf.dist(g.Members[healer])
		if distance <= foeMeleeReach || !g.aidVisible(healer, tank) {
			t.Fatal("unable to withdraw while supporting tank", tick, distance, g.Members)
		}
	}
	if distance := wolf.dist(g.Members[healer]); distance < 4.5 || distance >= g.attackReach(healer) || wolf.HP <= 0 {
		t.Fatal("failed to rejoin ranged formation", distance, wolf.HP)
	}
	if dest := os.Getenv("KITHLANDS_WOLF_FIXTURE"); dest != "" {
		if err := os.Link(path, dest); err != nil {
			t.Fatal(err)
		}
	}
}

func TestNinthLockDefenders(t *testing.T) {
	f := lockCampaign(t).f
	f.Lock = &lockRun{Phase: "steward", Leg: 3, Captains: f.Lineup}
	site := f.place(steward)
	f.warp(site.point)
	for _, id := range []string{"captain", "scribe", "hound"} {
		f.wakeLock(id)
	}
	check := func(want string) {
		t.Helper()
		var frame fieldFrame
		f.lockFrame(&frame)
		if len(frame.Quests) != 1 || frame.Quests[0].Objective != want {
			t.Fatal("wrong counterweight order", frame.Quests)
		}
		o, available := f.lockOption(site)
		if frame.Quests[0].Progress != "Boats secured · 3 / 3" || available != (want == "Release the counterweight") || available && o.Label != want {
			t.Fatal("misleading counterweight prompt", frame.Quests[0], o, available)
		}
	}
	check("Defeat the Iron Steward")
	f.foe("lock_captain").HP = 0
	for _, id := range []string{"lock_scribe", "lock_hound"} {
		e := f.foe(id)
		check("Defeat " + e.Name)
		f.visitLock(site)
		if f.Lock.Phase != "steward" || f.Progress.Message != "Defeat "+e.Name+" before releasing the counterweight." {
			t.Fatal("escort bypass", f.Progress.Message)
		}
		e.HP = 0
	}
	check("Release the counterweight")
	f.Members[f.Leader] = site.point.add(point{X: 2.4})
	if !f.near(site) {
		t.Fatal("cannot reach wheel from its platform")
	}
	f.Members[f.Leader] = site.point.add(point{X: 2.6})
	if f.near(site) {
		t.Fatal("wheel reached beyond the platform")
	}
}

func TestDuskDrawDrill(t *testing.T) {
	f := fresh(t)
	f.creating = true
	f.creationStep(fieldCommand{Action: "create:sol:leech"})
	f.awardXP(f.rules.Levels[f.rules.ApprenticeLevel-1])
	f.journalAction("guide:seen")
	e := &f.Foes[0]
	f.warp(e.add(point{X: -1.75}))
	f.Progress.HP[tank] = 12
	e.HP, e.Timer, e.Chasing, e.Threat[tank] = 8, 10, true, 100
	f.Target, f.Attack[tank] = e.ID, 10
	path := filepath.Join(t.TempDir(), "dusk.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	game := testGame(t)
	game.chooseFounder = true
	g, err := game.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	pulse(g, fieldCommand{Init: true})
	for range 15 {
		pulse(g, fieldCommand{})
	}
	if g.Target != e.ID || g.foe(e.ID) == nil || g.foe(e.ID).HP != 8 || g.Progress.HP[tank] != 12 {
		t.Fatal("lost setup", e.ID, g.Target, g.Progress.HP, g.Foes[0], g.Progress.Message)
	}
	frame := pulse(g, fieldCommand{Action: "slash"})
	drains := 0
	for _, hit := range frame.Events {
		if hit.DrainedFrom == e.ID && hit.Amount == -2 && hit.Actor == "0" && hit.Target == "0" && hit.Passive {
			drains++
		}
	}
	if drains != 1 || g.Progress.HP[tank] != 14 || g.foe(e.ID) != nil {
		t.Fatal("missing drain", frame.Events, g.Progress.HP, g.Progress.Message)
	}
	if dest := os.Getenv("KITHLANDS_DUSK_FIXTURE"); dest != "" {
		if err := f.save(dest); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLandingPatrolEscape(t *testing.T) {
	f := marchingTrio(t)
	f.journalAction("guide:seen")
	bat, wolf := f.foe("mill_bat"), f.foe("wood_wolf")
	bat.point = point{12.89, 0}
	wolf.point, wolf.Pause = point{11, -5}, .8
	f.warp(bat.add(point{X: 1.4}))
	f.Members[healer] = point{11, 0}
	f.Members[striker] = point{17, -1.5}
	f.Target, bat.Chasing, bat.Threat[tank] = bat.ID, true, 100
	f.Formation = "wedge"
	f.Attack = [3]float64{5, 5, 5}
	bat.Timer = 5
	path := filepath.Join(t.TempDir(), "landing.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	bat, wolf = g.foe("mill_bat"), g.foe("wood_wolf")
	for tick := range 35 {
		before := g.Members[healer]
		pulse(g, fieldCommand{Init: tick == 0})
		at := g.Members[healer]
		if wolf.Chasing || at.dist(bat.point) < foeMeleeReach || tick > 0 && wolf.dist(before) < wolf.Aggro && wolf.dist(at) <= wolf.dist(before) {
			t.Fatalf("unsafe escape at tick %d: %v to %v", tick, before, at)
		}
	}
	at := g.Members[healer]
	if d := bat.dist(at); d < 4.5 || d >= g.attackReach(healer) {
		t.Fatal("lost healing lane", g.Members)
	}
	g.handoff(healer)
	g.fight(.05)
	if wolf.Chasing || g.Leader != healer {
		t.Fatal("handoff pulled idle wolf")
	}
	if dest := os.Getenv("KITHLANDS_LANDING_FIXTURE"); dest != "" {
		if err := f.save(dest); err != nil {
			t.Fatal(err)
		}
	}
}
