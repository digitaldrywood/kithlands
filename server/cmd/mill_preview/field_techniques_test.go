package main

import (
	"math"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func trainCore(t *testing.T, f *fieldSession, id string) {
	t.Helper()
	for _, n := range []int{0, 1, 4, 5} {
		trainNode(t, f, id, n)
	}
}

func TestTechniqueEligibility(t *testing.T) {
	f := marchingTrio(t)
	f.Gold = 1
	id := f.Lineup[0]
	f.awardXP(509)
	trainCore(t, f, id)
	if v := f.talentFrame(id); v.TechniqueRank != 0 || v.Techniques[0].Action != "" || v.TechniqueNext != 510 {
		t.Fatal("premature technique", v)
	}
	f.awardXP(1)
	unlocked := f.talentFrame(id)
	if unlocked.TechniqueRank != 1 || unlocked.Techniques[1].Action == "" || unlocked.Techniques[1].Preview == "" {
		t.Fatal("no technique at 510", unlocked)
	}
	f.warp(f.place("farm").point)
	pulse(f, fieldCommand{Action: unlocked.Techniques[1].Action})
	if f.talentFrame(id).Techniques[1].Learned {
		t.Fatal("specialized away from camp")
	}
	f.warp(f.rules.Spawn)
	pulse(f, fieldCommand{Action: unlocked.Techniques[1].Action})
	pulse(f, fieldCommand{Action: unlocked.Techniques[0].Action})
	pulse(f, fieldCommand{Action: unlocked.Reset})
	if v := f.talentFrame(id); !v.Techniques[1].Learned || v.Techniques[0].Learned || v.Available != f.rules.Mastery.Trees.points(v.XP)-4 || v.Spent != 4 {
		t.Fatal("stale action changed build", v)
	}
	file := filepath.Join(t.TempDir(), "techniques.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	if k, r := g.activeTechnique(0); r != 1 || k.Name != unlocked.Techniques[1].Name {
		t.Fatal("lost build", k, r)
	}
	g.awardXP(680)
	if v := g.talentFrame(id); v.TechniqueRank != 2 || !strings.Contains(v.Techniques[1].Detail, unlocked.Techniques[1].Preview) {
		t.Fatal("rank preview mismatch", v)
	}
	g.awardXP(1810)
	if v := g.talentFrame(id); v.TechniqueRank != 3 || v.TechniqueNext != 0 {
		t.Fatal("last rank", v)
	}
	g.changeClass(id + ":chain")
	if v := g.talentFrame(id); v.Spent != 0 || v.Techniques[0].Action != "" || v.Techniques[1].Learned {
		t.Fatal("specialty leaked into other class", v)
	}
	g.changeClass(id + ":cleave")
	if !g.talentFrame(id).Techniques[1].Learned {
		t.Fatal("lost original specialty")
	}
	pulse(g, fieldCommand{Action: g.talentFrame(id).Reset})
	if v := g.talentFrame(id); v.Available != g.rules.Mastery.Trees.points(v.XP) || v.Techniques[1].Learned {
		t.Fatal("refund retained specialty", v)
	}
	track := g.Masteries[id]
	for _, mask := range []uint8{64, 128, 0xcf, 0x76} {
		track.Builds[0] = mask
		g.Masteries[id] = track
		if err := g.checkTraining(&g.expedition); err == nil {
			t.Fatalf("accepted malformed mask %x", mask)
		}
	}
}

// One representative per career, retaining the original founders and
// exercising every advanced path with no default founder as well.
func trainingCareers(f *fieldSession) []fieldHero {
	out := slices.Clone(f.heroes)
	for _, h := range f.heroes {
		for _, id := range h.Paths {
			if !slices.ContainsFunc(out, func(c fieldHero) bool { return c.ClassID == id }) {
				out = append(out, f.specialize(h, id))
			}
		}
	}
	return out
}

func TestWildfireThreat(t *testing.T) {
	for _, scenario := range []string{"safe", "manual", "risk", "boss"} {
		t.Run(scenario, func(t *testing.T) {
			f := marchingTrio(t)
			f.awardXP(3000)
			trainCore(t, f, "rook")
			pulse(f, fieldCommand{Action: f.talentFrame("rook").Techniques[0].Action})
			k, r := f.activeTechnique(striker)
			if r == 0 || k.Effect != "scatter" {
				t.Fatal("missing Cinder rain")
			}
			p := f.profilePair(striker).Normal
			p.Avoid, p.Damage = true, true
			if scenario == "risk" || scenario == "boss" {
				p.Avoid = false
			}
			setProfile(t, f, striker, "normal", p)
			if scenario == "boss" {
				p.Avoid = true
				setProfile(t, f, striker, "boss", p)
				f.Foes[0] = *f.foe(f.reprise.Boss)
			}
			f.warp(point{})
			f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, nil)
			f.Foes = f.Foes[:6]
			for j := range f.Foes {
				e := &f.Foes[j]
				e.point = point{X: 1, Z: float64(j) / 2}
				e.HP, e.MaxHP, e.Chasing, e.Returning = 900, 900, j != 5, false
				e.Threat = [3]float64{500, 0, 0}
			}
			f.Foes[1].Threat[tank] = 0
			f.Foes[2].Threat[striker] = 520
			if scenario == "boss" {
				f.Foes[0].HP = 1
				if !f.bossEngaged() {
					t.Fatal("boss profile inactive")
				}
			}
			f.resolveOrderedCast("spark", &f.Foes[0], scenario != "manual", "")
			if f.Foes[0].HP == 900 || scenario == "boss" && f.Foes[0].HP != 0 {
				t.Fatal("lost primary")
			}
			for j := 1; j < len(f.Foes); j++ {
				e := f.Foes[j]
				risk := scenario == "manual" || scenario == "risk"
				want := 0
				if risk && j < 3 || !risk && (j == 3 || j == 4) {
					power, _, _ := f.bonus(striker)
					base := f.sparkPower(striker, f.heroLevel("rook")) + power
					want = int(math.Round(float64(base) * k.Power[r-1]))
				}
				if 900-e.HP != want {
					t.Fatalf("enemy %d lost %d HP, want %d", j, 900-e.HP, want)
				}
				initial := 0.
				if j == 2 {
					initial = 520
				}
				if j == 2 && (f.leadingThreat(&e, false) == striker) != risk {
					t.Fatal("wrong enemy focus after splash", e.Threat)
				}
				if math.Abs(e.Threat[striker]-initial-float64(want)*(1-f.talent(striker, "threat"))) > 1e-6 {
					t.Fatalf("enemy %d threat %v", j, e.Threat)
				}
			}
		})
	}
}

func TestTechniqueSignatures(t *testing.T) {
	sample := fresh(t)
	for _, h := range trainingCareers(sample) {
		for choice, path := range sample.rules.Mastery.Trees.Techniques.Paths[h.ClassID] {
			t.Run(h.ClassID+"/"+path.Effect, func(t *testing.T) {
				f := marchingTrio(t)
				if h.ClassID != h.Trait {
					for _, hero := range f.heroes {
						f.unlock(hero.ID)
					}
					f.changeClass(h.ID + ":" + h.ClassID)
				} else {
					f.unlock(h.ID)
				}
				f.swap(h.ID)
				f.awardXP(3000)
				trainCore(t, f, h.ID)
				pulse(f, fieldCommand{Action: f.talentFrame(h.ID).Techniques[choice].Action})
				i := f.roleIndex(f.roleOrder(h.Role))
				if _, rank := f.activeTechnique(i); rank != 3 {
					t.Fatal("technique not equipped")
				}
				key := []string{"slash", "spark", "mend"}[i]
				if s := f.trainedSkill(f.ability(f.tacticSkill(key))); !strings.Contains(s.Description, path.Name) {
					t.Fatal("missing tooltip", s)
				}
				f.warp(point{})
				f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, nil)
				f.Foes = f.Foes[:4]
				for j := range f.Foes {
					e := &f.Foes[j]
					e.point = point{X: 1, Z: float64(j)}
					e.HP, e.MaxHP = 1000, 2400
					e.Chasing, e.Returning = j < 3, false
					e.Remaining = 2
					if path.Effect == "snare" || path.Effect == "pin" {
						e.X = 5.5
					}
				}
				if h.ClassID == h.Trait {
					f.Shield = 4
				}
				f.Mana = [3]float64{33, 45, 60}
				for _, n := range []string{"interrupt", "spark", "mend", "guard"} {
					f.Cooldowns[n] = 5
				}
				for j := range f.Progress.Size {
					f.Progress.HP[j] = 1
					if path.Effect == "wave" {
						f.Progress.HP[j] = f.member(f.Progress, j).MaxHP
					}
				}
				protected := f.protectTarget(healer)
				f.events = nil
				f.resolveCast(key, &f.Foes[0])
				if !slices.ContainsFunc(f.events, func(e fieldEvent) bool { return e.Kind == "technique" && e.Label == path.Name }) {
					t.Fatal("missing activation", f.events)
				}
				if f.Foes[3].HP != 1000 || f.Foes[3].Bind > 0 {
					t.Fatal("pulled a neutral")
				}
				v := path.Power[2]
				assert := func(got, want float64) {
					t.Helper()
					if math.Abs(got-want) > .001 {
						t.Fatalf("got %v want %v", got, want)
					}
				}
				if h.ClassID == "song" && (f.Foes[1].HP != 1000 || f.Foes[2].HP != 1000) {
					t.Fatal("Quickstep bounced to an extra enemy")
				}
				switch path.Effect {
				case "hold":
					base := f.classEffect(tank).Seconds + f.talent(tank, "brace")
					assert(f.Foes[0].Bind, base+v)
					assert(f.Foes[1].Bind, base)
					assert(f.Foes[0].Lockdown, base+v)
					assert(f.Foes[1].Lockdown, base)
				case "bulwark":
					assert(f.Cooldowns["guard"], 5-v)
				case "encore":
					assert(f.Haste, f.classEffect(striker).Seconds+v)
					assert(f.frame(false).Party[tank].Quickstep, f.Haste)
				case "vigil":
					assert(f.Cooldowns["intercede:"+f.Lineup[protected]], f.veilDuration(healer)+v)
					assert(f.frame(false).Party[protected].Intercede, f.veilDuration(healer)+v)
				case "tithe":
					assert(f.Mana[tank], 33+fieldMaxMana*v)
				case "sweep":
					assert(f.Cooldowns["interrupt"], 5-v)
				case "rally", "rime":
					assert(f.Mana[1], 45+fieldMaxMana*v)
					assert(f.Mana[2], 60+fieldMaxMana*v)
				case "rampart":
					assert(f.Shield, 4+v)
				case "quake":
					assert(f.Foes[0].Bind, 0)
					assert(f.Foes[1].Bind, v)
				case "bloodgift":
					capacity := max(f.member(f.Progress, striker).MaxHP, f.member(f.Progress, healer).MaxHP)
					assert(float64(f.Progress.HP[1]+f.Progress.HP[2]), 2+math.Round(float64(capacity)*v))
				case "hunger", "shatter", "scatter", "volley", "prism":
					want := map[string]int{"hunger": 1, "shatter": 1, "scatter": 2, "volley": 1, "prism": 3}[path.Effect]
					power, _, _ := f.bonus(i)
					level := f.heroLevel(h.ID)
					base := f.sparkPower(i, level) + power
					switch i {
					case tank:
						base = f.eclipsePower() + power
					case healer:
						base = f.baseHealing(i, f.mendAmounts(i, level, true, false)[i])
					}
					amount := int(math.Round(float64(base) * v))
					count := 0
					for _, event := range f.events {
						if event.Kind == "link" && event.Amount == amount {
							count++
						}
					}
					if count != want {
						t.Fatalf("extra hits=%d want=%d events=%+v", count, want, f.events)
					}
				case "execute":
					assert(f.Cooldowns["spark"], 5-v)
				case "snare", "pin":
					assert(f.Foes[0].Bind, v)
				case "revive":
					assert(f.Cooldowns["mend"], 5-v)
				case "wave":
					assert(f.Haste, v)
				case "refill":
					assert(f.Mana[tank], 33+fieldMaxMana*v)
				case "roots":
					for _, e := range f.Foes[:3] {
						assert(e.Bind, v)
					}
				case "nectar":
					base := f.baseHealing(i, f.mendAmounts(i, f.heroLevel(h.ID), true, false)[i])
					amount := int(math.Round(3 * float64(base) * v))
					if !slices.ContainsFunc(f.events, func(e fieldEvent) bool { return e.Kind == "mend" && e.Amount == -amount }) {
						t.Fatal("missing heal", f.events)
					}
				default:
					t.Fatalf("unexercised path %s", path.Name)
				}
			})
		}
	}
}

func ricochetParty(t *testing.T) *fieldSession {
	t.Helper()
	f := marchingTrio(t)
	f.unlock("kest")
	f.swap("kest")
	f.awardXP(510)
	trainCore(t, f, "kest")
	pulse(f, fieldCommand{Action: f.talentFrame("kest").Techniques[1].Action})
	f.warp(point{})
	f.mesh = makeMesh([]fieldRect{{W: 24, D: 24}}, nil)
	f.Foes = f.Foes[:3]
	for j := range f.Foes {
		e := &f.Foes[j]
		e.HP, e.MaxHP = 900, 900
		e.point = point{X: 5, Z: float64(j)}
		e.Chasing = j < 2
	}
	f.Target = f.Foes[0].ID
	return f
}

func TestThirdFlightTrajectory(t *testing.T) {
	for _, tc := range []struct {
		name      string
		third     point
		obstacles []fieldRect
		lethal    bool
		want      int
	}{
		{name: "five metres from second", third: point{X: 5, Z: 9}, want: 2},
		{name: "lethal second", third: point{X: 5, Z: 8}, lethal: true, want: 2},
		{name: "too far from second", third: point{X: 5, Z: -4}, want: 0},
		{name: "wall after second", third: point{X: 8}, obstacles: []fieldRect{{point: point{X: 6.5, Z: 2}, W: .6, D: .6}}, want: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := ricochetParty(t)
			f.mesh = makeMesh([]fieldRect{{W: 24, D: 24}}, tc.obstacles)
			first, second, third := &f.Foes[0], &f.Foes[1], &f.Foes[2]
			second.point = point{X: 5, Z: 4}
			third.point, third.Chasing = tc.third, true
			if tc.lethal {
				second.HP = 1
			}
			f.resolveCast("spark", first)
			if (second.HP == 0) != tc.lethal {
				t.Fatal("unexpected second impact", second.HP)
			}
			count := 0
			for _, ev := range f.events {
				if ev.Kind == "link" {
					count++
					if ev.BounceFrom != second.ID || ev.Target != f.Foes[tc.want].ID {
						t.Fatalf("third arrow from %s hit %s, want %s", ev.BounceFrom, ev.Target, f.Foes[tc.want].ID)
					}
				}
			}
			if count != 1 {
				t.Fatal("expected one third arrow", f.events)
			}
		})
	}
}

func TestTechniquePaidCastAndNoPhantomBounce(t *testing.T) {
	f := ricochetParty(t)
	s := f.readiness(f.ability(f.tacticSkill("spark")))
	f.cast("spark")
	if f.Mana[striker] != 100-float64(s.Cost) || f.Cooldowns["spark"] != s.Cooldown {
		t.Fatal("unpaid shot", s)
	}
	if f.Casting.Remaining > 0 {
		f.finishCast()
	}
	checkFlight := func(targets ...int) {
		t.Helper()
		from := ""
		for _, e := range f.events {
			if e.Kind != "spark" && e.Kind != "link" {
				continue
			}
			if len(targets) == 0 || e.Target != f.Foes[targets[0]].ID || e.BounceFrom != from || e.Projectile != "arrow" {
				t.Fatalf("unexpected flight %+v", f.events)
			}
			from = e.Target
			targets = targets[1:]
		}
		if len(targets) != 0 {
			t.Fatal("missing flight", f.events)
		}
	}
	checkFlight(0, 1, 0)
	links := 0
	for _, e := range f.events {
		if e.Kind == "link" {
			links++
			power, _, _ := f.bonus(striker)
			base := f.sparkPower(striker, f.heroLevel("kest")) + power
			path, rank := f.activeTechnique(striker)
			if e.Target != f.Target || e.Amount != int(math.Round(float64(base)*path.Power[rank-1])) {
				t.Fatal("shot missed return target", e)
			}
		}
	}
	if links != 1 || f.Foes[2].HP != 900 {
		t.Fatal("bad bounce count", f.events)
	}
	f.events = nil
	f.Foes[2].Chasing = true
	f.Foes[1].HP = 1
	f.resolveCast("spark", &f.Foes[0])
	checkFlight(0, 1, 2)
	f.events = nil
	f.Foes[2].Chasing = false
	f.Foes[1].Chasing = false
	f.resolveCast("spark", &f.Foes[0])
	checkFlight(0)
	for _, e := range f.events {
		if e.Kind == "technique" || e.Kind == "link" {
			t.Fatal("no second enemy to bounce from", e)
		}
	}
}

func TestTechniqueBadDefinitions(t *testing.T) {
	f := fresh(t)
	b := f.rules.Mastery.Trees
	k := &b.Techniques.Paths["cleave"][0]
	for _, mutate := range []func(){
		func() { k.Detail = "broken" },
		func() { k.Effect = "scatter" },
		func() { k.Power = []float64{1, 1, 1} },
		func() { k.Power = nil },
	} {
		saved := *k
		mutate()
		if b.checkTechniques(f.heroes[:]) == nil {
			t.Fatal("bad technique accepted", *k)
		}
		*k = saved
	}
}

func TestTechniqueBloodBondFallback(t *testing.T) {
	f := marchingTrio(t)
	f.rest(&f.Progress)
	f.Mana = [3]float64{10, 70, 45}
	bond := techniqueCast{technique: technique{Effect: "bloodgift"}, actor: tank, value: .08}
	if !bond.apply(f, 1, "") || f.Mana != [3]float64{10, 70, 49} {
		t.Fatal("did not direct spare mana to companion", f.Mana)
	}
	capacity := f.member(f.Progress, striker).MaxHP
	f.Progress.HP[striker] = 1
	if !bond.apply(f, 1, "") || f.Mana[healer] != 49 || f.Progress.HP[striker] != 1+int(math.Round(.08*float64(capacity))) {
		t.Fatal("did not prioritize healing")
	}
}

func TestTechniquePercentPreview(t *testing.T) {
	f := marchingTrio(t)
	b := f.rules.Mastery.Trees
	for _, paths := range b.Techniques.Paths {
		for _, k := range paths {
			if !k.percentage() {
				continue
			}
			for rank, power := range k.Power {
				if !strings.Contains(k.detail(rank+1), specialtyNumber(power, true)+"%") {
					t.Fatalf("wrong percentage in %s rank %d: %s", k.Name, rank+1, k.detail(rank+1))
				}
			}
		}
	}
	hunger := b.Techniques.Paths["leech"][1]
	if !strings.Contains(hunger.detail(2), "22.5%") {
		t.Fatal(hunger.detail(2))
	}
	choice := &b.Techniques.Paths["leech"][1]
	saved := *choice
	defer func() { *choice = saved }()
	for _, mutate := range []func(){
		func() { choice.Detail = "Gain # HP" },
		func() { choice.Unit = "damage" },
		func() { choice.Power = []float64{.1, .2, 3} },
	} {
		mutate()
		if b.checkTechniques(f.heroes[:]) == nil {
			t.Fatal("bad percentage technique accepted", *choice)
		}
		*choice = saved
	}
}

func TestTechniqueFractionalSplash(t *testing.T) {
	f := marchingTrio(t)
	f.warp(point{})
	f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, nil)
	f.Foes = f.Foes[:3]
	for i := range f.Foes {
		e := &f.Foes[i]
		e.point = point{X: 1, Z: float64(i)}
		e.HP, e.MaxHP, e.Chasing, e.Returning = 900, 900, true, false
	}
	scatter := techniqueCast{technique: technique{Effect: "scatter"}, actor: striker, target: &f.Foes[0], base: 13, value: .1}
	var deny tacticProfile
	scatter.profile = &deny
	before := partyFractions(f)
	if scatter.apply(f, 1, "") || partyFractions(f) != before {
		t.Fatal("rejected attack advanced a fractional bonus")
	}
	scatter.profile = nil
	for range 10 {
		if !scatter.apply(f, 1, "") || f.Foes[1].HP != f.Foes[2].HP {
			t.Fatal("same splash awarded different amounts", f.events)
		}
	}
	if f.Foes[1].HP != 887 || f.Foes[0].HP != 900 {
		t.Fatal("splash did not carry exactly once per cast", f.events)
	}
	nectar := techniqueCast{technique: technique{Effect: "nectar"}, actor: healer, value: .04, base: 13}
	f.rest(&f.Progress)
	before = partyFractions(f)
	if nectar.apply(f, 3, "") || partyFractions(f) != before {
		t.Fatal("Nectar spent its bonus on a healthy party")
	}
	for range 5 {
		if nectar.nectarAmount(f, 6, false) != 2 || partyFractions(f) != before {
			t.Fatal("Nectar forecast consumed a fraction or exceeded three foes")
		}
	}
	total := 0
	for range 25 {
		total += nectar.nectarAmount(f, 3, true)
	}
	if total != 39 {
		t.Fatal("fractional nectar drift", total)
	}
}

func TestFollowThroughHealingTalents(t *testing.T) {
	for _, id := range []string{"mira", "oren"} {
		for _, wound := range []string{"healthy", "wounded", "deep"} {
			t.Run(id+"/"+wound, func(t *testing.T) {
				f := marchingTrio(t)
				if id == "oren" {
					f.unlock(id)
					f.swap(id)
				}
				trainToVeteranLevel(f, 15)
				for range 5 {
					trainNode(t, f, id, 0)
				}
				for range 3 {
					trainNode(t, f, id, 1)
				}
				f.rest(&f.Progress)
				base := f.signatureBase(healer)
				nectar := techniqueCast{technique: technique{Effect: "nectar"}, actor: healer, base: base, value: .12}
				percent := 20
				if id == "oren" {
					percent = 12
				}
				if wound != "healthy" {
					f.Cooldowns["wound:"+f.Lineup[tank]] = 10
				}
				if wound == "deep" {
					f.Cooldowns["deep:"+f.Lineup[tank]] = 10
				}
				total, untrained := 0, 0
				for previous := range 100 {
					f.Progress.HP[tank] = 1
					running := ((previous+1)*base*percent + 50) / 100
					power := running - (previous*base*percent+50)/100
					untrained += f.afterWound(tank, power)
					before := partyFractions(f)
					var predicted int
					if id == "oren" {
						pulse := nectar.nectarAmount(f, 1, false)
						projected := f.projectHealing(healer, [enemyID]int{}, pulse)
						predicted = projected.HP[tank] - 1
					} else {
						balance := f.talentBalance(healer)
						predicted = f.rippleAmount(tank, 1, &balance)
					}
					if before != partyFractions(f) {
						t.Fatal("preview spent a healing fraction")
					}
					if id == "oren" {
						nectar.apply(f, 1, "")
					} else {
						f.Cooldowns[f.rhythmKey(healer)] = f.rules.Rhythms.Window
						f.ripple(tank)
					}
					event := f.events[len(f.events)-1]
					if id == "mira" {
						event = f.events[len(f.events)-2]
					}
					effect := map[string]string{"mira": "ripple", "oren": "nectar"}[id]
					if event.Pulse != effect || !event.Passive || event.Actor != "2" || event.Target != "0" || event.Amount != -predicted {
						t.Fatalf("wrong recipient or follow-through: %+v", event)
					}
					if gain := f.Progress.HP[tank] - 1; gain != predicted {
						t.Fatalf("expected %d healing, got %d", predicted, gain)
					}
					total += predicted
				}
				if want := (untrained*111 + 50) / 100; total != want {
					t.Fatalf("base %d at %d%% with 5%% restore and 6%% rescue gave %d, want %d", base, percent, total, want)
				}
			})
		}
	}
}

func TestTechniqueChangingCrowds(t *testing.T) {
	for _, tc := range []struct {
		effect               string
		actor, base, percent int
	}{
		{"scatter", striker, 44, 8},
		{"prism", healer, 15, 30},
	} {
		t.Run(tc.effect, func(t *testing.T) {
			f := marchingTrio(t)
			f.warp(point{})
			f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, nil)
			f.Members[tc.actor] = point{}
			f.Foes = f.Foes[:3]
			for i := range f.Foes {
				e := &f.Foes[i]
				e.point = point{X: 1, Z: float64(i)}
				e.HP, e.MaxHP, e.Chasing, e.Returning = 900, 900, true, false
			}
			k := techniqueCast{technique: technique{Effect: tc.effect}, actor: tc.actor, target: &f.Foes[0], base: tc.base, value: float64(tc.percent) / 100}
			for i := range 100 {
				f.Foes[2].Chasing = i%10 == 0
				if !k.apply(f, 1, "") {
					t.Fatal("no eligible targets")
				}
			}
			for i, hits := range []int{100, 100, 10} {
				if i == 0 && tc.effect == "scatter" {
					hits = 0
				}
				got, want := 900-f.Foes[i].HP, (hits*tc.base*tc.percent+50)/100
				if got != want {
					t.Errorf("foe %d received %d damage over %d hits, expected %d", i, got, hits, want)
				}
			}
		})
	}
}
