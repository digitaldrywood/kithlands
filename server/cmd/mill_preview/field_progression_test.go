package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestFieldCurveMigration(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.Wins = 2
	f.Progress.Battles = 2
	f.Gold = 144
	f.give("iron", 3)
	f.rollGear("stonecut", 2)
	p := filepath.Join(t.TempDir(), "old-preview.json")
	for _, xp := range []int{0, 12, 24, 32, 100, 211, 216, 456} {
		f.Progress.XP = xp
		f.fieldGrowth = fieldGrowth{}
		f.game.rest(&f.Progress)
		level := f.Progress.level()
		if err := f.save(p); err != nil {
			t.Fatal(err)
		}
		b, err := f.newField(fieldShared, p)
		if err != nil {
			t.Fatal(err)
		}
		if b.level() != level || b.Progress != f.Progress || b.Gold != 144 || b.count("iron") != 3 || len(b.Equipment) != 1 {
			t.Fatalf("lost progress, xp=%d", xp)
		}
		if err = b.save(p); err != nil {
			t.Fatal(err)
		}
		again, err := f.newField(fieldShared, p)
		if err != nil || again.level() != level || again.XPCredit != b.XPCredit {
			t.Fatal("migration repeated")
		}
		if level < 10 {
			delta := b.nextLevelXP() - xp
			if delta <= 0 {
				t.Fatal("invalid next level")
			}
			before := b.Progress.HP[0]
			b.awardXP(delta)
			if b.level() != level+1 || b.Progress.HP[0] != before+hpPerLevel {
				t.Fatal("migration blocked advancement")
			}
		}
	}
}

func TestReducedQuestXPRoundsUp(t *testing.T) {
	for gap, want := range []int{12, 10, 8, 5, 3, 2, 2} {
		hero := 6 + gap
		if got := questRewardXP(hero, 1, 12); got != want {
			t.Fatalf("level %d: got %d XP from 12, want %d", hero, got, want)
		}
		if got := questRewardXP(hero, 1, 0); got != 0 {
			t.Fatalf("unexpected XP for unrewarded quest at level %d", hero)
		}
	}
}

func TestFixedDifficultyExperience(t *testing.T) {
	for gap, want := range []int{100, 100, 100, 100, 100, 100, 80, 60, 40, 20, 10, 10} {
		if got := questRewardXP(2+gap, 2, 100); got != want {
			t.Fatalf("quest gap %d: got %d, want %d", gap, got, want)
		}
	}
	for _, c := range [][3]int{{1, 1, 100}, {1, 2, 105}, {1, 8, 120}, {5, 1, 20}, {6, 1, 0}, {8, 4, 33}, {9, 4, 0}, {10, 5, 28}, {10, 4, 0}, {12, 7, 37}, {15, 9, 0}, {15, 10, 37}} {
		if got := killXP(c[0], c[1], 100); got != c[2] {
			t.Fatalf("level %d vs %d: got %d, want %d", c[0], c[1], got, c[2])
		}
	}
}

func TestValePatrolXP(t *testing.T) {
	for i, share := range []int{12, 8, 6} {
		f := fresh(t)
		for _, id := range []string{"rook", "mira"}[:i] {
			f.unlock(id)
		}
		f.Leader = i
		for _, id := range f.Lineup[:i+1] {
			m := f.Masteries[id]
			m.Rested = 12 * restUnit
			f.Masteries[id] = m
		}
		bat := f.foe("mill_bat")
		f.Target = bat.ID
		for range 2 {
			view := f.frame(false).Focus
			if view == nil || view.KillXP != share || view.RestedXP != share || f.Progress.XP != 0 {
				t.Fatal("incorrect target preview", view)
			}
		}
		f.hit(bat, i, bat.HP, "link")
		if f.Progress.XP != 2*share || f.restedBonus != share || bat.Level != 1 {
			t.Fatalf("size %d earned %d XP, rested %d", i+1, f.Progress.XP, f.restedBonus)
		}
		for _, id := range f.Lineup[:i+1] {
			m := f.Masteries[id]
			if m.Training != 2*share || m.Rested != int64(12-share)*restUnit {
				t.Fatal(id, m.Training, m.Rested)
			}
		}
		g := reloadOrders(t, f)
		if g.Progress.XP != 2*share || g.Progress.Size != i+1 || g.restedBonus != 0 {
			t.Fatal("reload changed the award", g.Progress.XP, g.Progress.Size, g.restedBonus)
		}
		if n, _ := g.awardQuestXP(1, 12); n != 12 || g.Progress.XP != 2*share+12 {
			t.Fatal("party share changed quest XP", n, g.Progress.XP)
		}
	}
}

func TestValePatrolExceptions(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	check := func(e *foeState, base, want int) {
		t.Helper()
		if n := f.companyKillXP(e, base); n != want {
			t.Fatalf("%s gave %d company XP, expected %d", e.ID, n, want)
		}
	}
	bat := f.foe("mill_bat")
	check(bat, 1, 1)
	check(f.foe("drowned"), 20, 12)
	check(f.foe("vault_belfry"), 20, 24)
	boss := *bat
	boss.Kind = "boss"
	check(&boss, 12, 12)
	other := *bat
	other.ID = "outside"
	check(&other, 12, 12)
	f.Contract = &contractRun{Backup: [2]foeState{*bat}}
	check(bat, 12, 12)
	f.Contract = nil
	f.Initiate = f.Lineup[1]
	check(bat, 12, 12)
	f.Initiate = ""
	f.Hunting = map[string]int{"mine": 1}
	check(f.foe("mine"), 20, 23)
	f.awardXP(f.rules.Levels[5])
	check(bat, 12, 0)
	check(f.foe("watch"), 19, 8)
}

func TestOriginStoryProtection(t *testing.T) {
	f := fresh(t)
	pulse(f, fieldCommand{Action: "story:alden"})
	bat := f.foe(f.story("alden").stepID(1))
	for _, heavy := range []bool{false, true} {
		got := f.incomingDamage(bat, tank, 10, heavy, false)
		want := f.incomingDamage(f.foe("mill_bat"), tank, 6, heavy, false)
		if got != want {
			t.Fatalf("starter heavy=%t took %d, want %d", heavy, got, want)
		}
	}
}

func TestHomelandPatrolXP(t *testing.T) {
	for i, share := range []int{7, 5, 4} {
		f := fresh(t)
		for _, id := range []string{"rook", "mira"}[:i] {
			f.unlock(id)
		}
		f.awardXP(f.rules.Levels[2])
		d := f.story("alden")
		f.Chapters = map[string]int{d.ID: len(d.Steps)}
		f.questItem("council:"+d.ID, 1)
		if !f.travelHome(d.ID) {
			t.Fatal(f.Progress.Message)
		}
		f = reloadOrders(t, f)
		bat := f.foe(d.stepID(1))
		if bat.Level != 1 || bat.MaxHP != 35 || f.Progress.Size != i+1 {
			t.Fatal("unexpected homeland encounter", bat, f.Lineup)
		}
		for _, heavy := range []bool{false, true} {
			got := f.incomingDamage(bat, tank, 10, heavy, false)
			want := f.incomingDamage(f.foe("mill_bat"), tank, 10, heavy, false)
			if got != want {
				t.Fatalf("returning party size %d heavy=%t took %d, want %d", i+1, heavy, got, want)
			}
		}
		f.Target = bat.ID
		if view := f.frame(false).Focus; view == nil || view.KillXP != share {
			t.Fatalf("party size %d expected %d XP, got %+v", i+1, share, view)
		}
		before := f.Progress.XP
		f.hit(bat, tank, bat.HP, "link")
		if got := f.Progress.XP - before; got != share {
			t.Fatalf("party size %d earned %d XP, expected %d", i+1, got, share)
		}
	}
}

func TestValeRecruitCatchUp(t *testing.T) {
	f := fresh(t)
	f.awardXP(20)
	f.unlock("rook")
	f.unlock("mira")
	f.Leader = 1
	bat := f.foe("mill_bat")
	f.Target = bat.ID
	if view := f.frame(false).Focus; view == nil || view.KillXP != 12 {
		t.Fatal("missing catch-up preview", view)
	}
	f.hit(bat, 1, bat.HP, "link")
	if f.Progress.XP != 26 || f.Masteries["alden"].Training != 26 || f.Masteries["rook"].Training != 12 || f.Masteries["mira"].Training != 12 {
		t.Fatal("recruit training must close the gap without multiplying company XP", f.Progress.XP, f.Masteries)
	}
}

func TestFixedWorldAcrossLevels(t *testing.T) {
	f := fresh(t)
	type difficulty struct{ level, health, power int }
	patrols := make(map[string]difficulty)
	quests := make(map[string]int)
	check := func() {
		t.Helper()
		grayThrough := [...]int{0, 0, 0, 0, 0, 0, 1, 2, 3, 4, 4, 5, 6, 7, 8, 9}
		hero := f.activeLevel()
		if hero >= len(grayThrough) {
			t.Fatalf("missing gray threshold for hero level %d", hero)
		}
		for _, e := range f.Foes {
			d := difficulty{e.Level, e.MaxHP, f.combatSpec(e.fieldEnemy).Power}
			if previous, ok := patrols[e.ID]; d.level < 1 || ok && d != previous {
				t.Fatalf("hero %d, patrol %s: got %v, expected %v", f.activeLevel(), e.ID, d, patrols[e.ID])
			}
			if xp := killXP(hero, e.Level, 100); (xp == 0) != (e.Level <= grayThrough[hero]) {
				t.Fatalf("hero %d vs %s level %d earned %d%%, gray through %d", hero, e.ID, e.Level, xp, grayThrough[hero])
			}
			patrols[e.ID] = d
		}
		for _, q := range f.frame(false).Quests {
			if level, ok := quests[q.ID]; q.Level < 1 || ok && level != q.Level {
				t.Fatalf("hero %d, quest %s: got level %d, expected %d", f.activeLevel(), q.ID, q.Level, level)
			}
			quests[q.ID] = q.Level
		}
	}
	for i, threshold := range f.rules.Levels {
		f.awardXP(threshold - f.Progress.XP)
		if f.activeLevel() != i+1 {
			t.Fatalf("expected level %d, got %d", i+1, f.activeLevel())
		}
		check()
	}
	file := filepath.Join(t.TempDir(), "company.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	var err error
	f, err = testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	check()
	t.Logf("%d patrols and %d journal entries across %d levels", len(patrols), len(quests), len(f.rules.Levels))
}

func TestRegionalQuestDifficulty(t *testing.T) {
	f := fresh(t)
	levels := make(map[string]int)
	for _, p := range f.world.Patrols {
		levels[p.ID] = p.Level
	}
	check := func(name string, level int, patrols []string) {
		t.Helper()
		for _, id := range patrols {
			enemy, ok := levels[id]
			if !ok {
				t.Fatalf("%s missing patrol %s", name, id)
			}
			if gap := enemy - level; gap < -2 || gap > 2 {
				t.Errorf("%s (level %d) requires %s (level %d) outside its yellow range", name, level, id, enemy)
			}
		}
	}
	for _, book := range [][]questDef{f.questBook, f.court.Dock.Homecoming, f.memories} {
		for _, q := range book {
			check(q.Name, q.Level, q.Patrols)
		}
	}
	for _, r := range f.wild.Regions {
		check(r.Hunt.Title, r.Level, r.Hunt.Patrols)
		for _, p := range f.world.Patrols {
			if !f.inHuntDistrict(r, p.point) {
				continue
			}
			district, level := r.Name, r.Level
			switch p.ID {
			case bellEast, bellWest:
				if !f.saltCeasefire(p.ID) {
					t.Errorf("%s hunts before the bell coat encounter", p.ID)
				}
				q := f.secondToll.tern.Bell.Quest
				district, level = q.Name, q.Level
			case chainHound, chainSlinger:
				if !f.encounterDormant(p.ID) {
					t.Errorf("%s hunts before the collar encounter", p.ID)
				}
				q := f.secondToll.collar.Quest
				district, level = q.Name, q.Level
			}
			check(district, level, []string{p.ID})
		}
	}
}

func TestEveryQuarryAcrossLevels(t *testing.T) {
	type difficulty struct{ level, health, power, xp int }
	baseline := make(map[string]difficulty)
	levels := fresh(t).rules.Levels
	for i, threshold := range levels {
		f := fresh(t)
		f.awardXP(threshold - f.Progress.XP)
		if f.activeLevel() != i+1 {
			t.Fatalf("expected level %d, got %d", i+1, f.activeLevel())
		}
		for id, h := range f.economy.Hunts.bySite {
			f.callQuarry(id)
			e := f.foe(id)
			if e == nil || e.Level != h.baseLevel || e.MaxHP != h.Health || e.HP != e.MaxHP {
				t.Fatalf("hero %d, expected %s at level %d with %d HP, got %+v", i+1, id, h.baseLevel, h.Health, e)
			}
			row := f.huntEntry(h, "", h.Ground)
			if row.Level != e.Level || row.Action != "" {
				t.Fatalf("hero %d, %s mismatch in journal %+v", i+1, id, row)
			}
			spec := f.combatSpec(e.fieldEnemy)
			got := difficulty{e.Level, e.MaxHP, spec.Power, spec.XP}
			if i == 0 {
				baseline[id] = got
			} else if got != baseline[id] {
				t.Errorf("hero %d, %s got %v, expected %v", i+1, id, got, baseline[id])
			}
		}
		if len(baseline) != len(f.economy.Hunts.Targets)+len(f.storyDefs) {
			t.Fatal("incomplete hunt catalogue")
		}
	}
	t.Logf("%d rare hunts across %d levels", len(baseline), len(levels))
}

func TestHomelandQuestPair(t *testing.T) {
	f := fresh(t)
	for _, d := range f.storyDefs {
		total := d.Detour.XP + d.Fellow.XP
		if total < f.rules.Levels[1] {
			t.Errorf("%s grants %d XP for both local jobs, need %d to reach level two", d.ID, total, f.rules.Levels[1])
		}
	}
}

func TestEveryJournalLevel(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Lock = &lockRun{Phase: "done", Leg: 3, Captains: f.Lineup}
	f.questItem("done:"+lockQuest, 1)
	f.questItem("bells", 2)
	f.questItem("kill:boss", 1)
	payout := [...]int{100, 80, 60, 40, 20, 10}
	type reward struct{ level, xp int }
	crossing, delta := f.wild.Crossing, f.wild.Delta.Tale
	expected := map[string]reward{
		lockQuest:   {f.court.Dock.Level, f.court.Dock.XP},
		bellQuest:   {f.reprise.Level, f.reprise.XP},
		crossing.ID: {crossing.Level, crossing.XP},
		delta.ID:    {delta.Level, delta.XP},
	}
	for _, book := range [][]questDef{f.questBook, f.court.Dock.Homecoming, f.memories} {
		for _, q := range book {
			expected[q.ID] = reward{q.Level, q.XP}
			f.questItem("accepted:"+q.ID, 1)
			if q.Companion == "" && q.After != "" {
				f.questItem("done:"+q.After, 1)
			}
		}
	}
	for _, r := range f.wild.Regions {
		expected[r.ID] = reward{r.Level, r.XP}
		expected[r.Hunt.Host] = reward{r.Level, r.Hunt.XP}
		f.questItem(r.Hunt.Host, 1)
	}
	for _, d := range f.storyDefs {
		expected[detourID(d.ID)] = reward{d.Detour.Level, d.Detour.XP}
		expected[fellowID(d.ID, 0)] = reward{d.Fellow.Level, d.Fellow.XP}
	}
	for i, threshold := range f.rules.Levels {
		f.awardXP(threshold - f.Progress.XP)
		if f.activeLevel() != i+1 {
			t.Fatalf("expected hero level %d", i+1)
		}
		if f.signatures() {
			q := f.rules.Watch.Quest
			expected[q.ID] = reward{q.Level, q.XP}
		}
		view := fieldFrame{}
		checkReach := func(rows []journalEntry) {
			t.Helper()
			for _, q := range rows {
				if id, ok := strings.CutPrefix(q.Action, "use:"); ok && !f.near(f.place(id)) && !f.remoteQuestAction(q.Action) {
					t.Fatalf("level %d, %s allowed travel to %s", i+1, q.ID, id)
				}
			}
		}
		f.questFrame(&view)
		f.wildFrame(&view)
		checkReach(view.Quests)
		leader := f.Lineup[0]
		for _, d := range f.storyDefs {
			var local fieldFrame
			f.detourFrame(d, &local)
			f.fellowEntry(d, &local)
			checkReach(local.Quests)
			view.Quests = append(view.Quests, local.Quests...)
			f.Lineup[0] = d.ID
			f.Marks["completed_origin:"+d.ID] = 1
			for branch := range 2 {
				f.Marks["done:"+memoryID(d.ID, branch)] = 1
				f.Marks["done:"+memoryID(d.ID, 2)] = 1
				start := len(view.Quests)
				f.questFrame(&view)
				checkReach(view.Quests[start:])
				delete(f.Marks, "done:"+memoryID(d.ID, branch))
				delete(f.Marks, "done:"+memoryID(d.ID, 2))
			}
			delete(f.Marks, "completed_origin:"+d.ID)
		}
		f.Lineup[0] = leader
		seen := make(map[string]bool)
		for _, q := range view.Quests {
			want := expected[q.ID]
			if q.Level < 1 || q.Level > len(f.rules.Levels) || q.Level != want.level {
				t.Fatalf("hero %d, %s level %d, expected %d", i+1, q.ID, q.Level, want.level)
			}
			reduction := min(len(payout)-1, max(0, i+1-want.level-5))
			xp := (want.xp*payout[reduction] + 99) / 100
			unit := "XP"
			if strings.Contains(q.Reward, "\nTraining · ") {
				unit = "company XP"
			}
			if !strings.HasPrefix(q.Reward, fmt.Sprintf("%d %s", xp, unit)) {
				t.Fatalf("hero %d, %s expected %d XP, got %q", i+1, q.ID, xp, q.Reward)
			}
			seen[q.ID] = true
		}
		for id := range expected {
			if !seen[id] {
				t.Errorf("hero %d missing %s", i+1, id)
			}
		}
		if t.Failed() {
			return
		}
	}
	t.Logf("%d journal entries across %d levels", len(expected), len(f.rules.Levels))
}

func TestHomelandDamageAcrossVisits(t *testing.T) {
	f := fresh(t)
	guardian := f.foe(f.story("alden").stepID(sentinel))
	bat := f.foe("mill_bat")
	if guardian == nil || bat == nil {
		t.Fatal("missing patrols")
	}
	bat.Level = guardian.Level
	damage := func(e *foeState, home *homeTeam, heavy bool) int {
		f.Home = home
		hp := f.Progress.HP[0]
		f.hurt(e, 0, 12, heavy)
		loss := hp - f.Progress.HP[0]
		f.Progress.HP[0] = hp
		return loss
	}
	for _, heavy := range []bool{false, true} {
		first, later := damage(guardian, &homeTeam{}, heavy), damage(guardian, nil, heavy)
		vale := damage(bat, nil, heavy)
		f.Visiting = "alden"
		visit := damage(guardian, nil, heavy)
		f.Visiting = ""
		if visit != vale {
			t.Fatalf("return visit inherited starter damage %d, want %d", visit, vale)
		}
		f.Contract = &contractRun{Backup: [2]foeState{*guardian, *bat}}
		contract := damage(guardian, nil, heavy)
		f.Contract = nil
		if contract != vale {
			t.Fatalf("contract inherited starter damage %d, want %d", contract, vale)
		}
		if first <= 0 || first != later || later >= vale || damage(bat, &homeTeam{}, heavy) != vale {
			t.Fatalf("heavy %v first %d later %d vale %d", heavy, first, later, vale)
		}
	}
}

func TestMixedVeteranKillXP(t *testing.T) {
	f := mentoringParty(t)
	f.awardXP(f.rules.Levels[13])
	f.swap("brin")
	f.Leader = 0
	for _, id := range f.Lineup {
		track := f.Masteries[id]
		track.Rested = 50 * restUnit
		f.Masteries[id] = track
	}
	before, senior, bench := f.Progress.XP, f.Masteries["mira"], f.Masteries["alden"]
	if f.heroLevel("brin") != 10 || f.heroLevel("mira") != 14 {
		t.Fatal(f.Lineup, f.Masteries)
	}
	frame := f.frame(false)
	if frame.LeaderGray != 4 || frame.PartyGray != 4 {
		t.Fatal("wrong catch-up cutoff", frame.LeaderGray, frame.PartyGray)
	}
	xp, rest := f.grantXP(21, 8)
	if xp != 15 || rest != 15 || f.Masteries["brin"].Training != 30 || f.Masteries["brin"].Rested != 35*restUnit {
		t.Fatal("catch-up training", xp, rest, f.Masteries["brin"])
	}
	if f.Progress.XP != before || f.Masteries["mira"] != senior || f.Masteries["alden"] != bench {
		t.Fatal("gray kill paid the company, veteran or bench")
	}
	f.Leader = 1
	frame = f.frame(false)
	if frame.LeaderGray != 8 || frame.PartyGray != 4 {
		t.Fatal("swapping leaders changed party cutoff", frame.LeaderGray, frame.PartyGray)
	}
	if xp, rest := f.grantXP(21, 8); xp != 0 || rest != 0 || f.Masteries["brin"].Training != 60 {
		t.Fatal("changing leaders altered training", xp, rest, f.Masteries)
	}
	path := filepath.Join(t.TempDir(), "mixed.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := f.newField(fieldShared, path)
	if err != nil || g.Masteries["brin"] != f.Masteries["brin"] || g.Progress.XP != before {
		t.Fatal("mixed party reload", err)
	}
}

func TestMixedVeteranQuestXP(t *testing.T) {
	for _, leader := range []int{0, 1} {
		f := mentoringParty(t)
		f.awardXP(f.rules.Levels[14])
		f.swap("brin")
		f.Leader = leader
		track := f.Masteries["brin"]
		track.Rested = 50 * restUnit
		f.Masteries["brin"] = track
		before, senior := f.Progress.XP, f.Masteries["mira"].Training
		if f.heroLevel("brin") != 10 || f.heroLevel("mira") != 15 {
			t.Fatal(f.Lineup, f.Masteries)
		}
		if xp, training := f.awardQuestXP(6, 10); training != f.hero("brin").Name+" 10 XP" || xp != 2 || f.Progress.XP != before+2 || f.Masteries["mira"].Training != senior+2 {
			t.Fatal("company reward", xp, f.Progress.XP-before, f.Masteries["mira"])
		}
		if f.Masteries["brin"].Training != track.Training+10 || f.Masteries["brin"].Rested != track.Rested {
			t.Fatal("personal training", f.Masteries["brin"])
		}
		f.warp(f.place("warden").point)
		f.questSite(f.place("warden"))
		if !f.questAction("quest:accept:letter") {
			t.Fatal("missing letter offer")
		}
		f.questKill(f.foe("barley"))
		f.questKill(f.foe("bank"))
		if !f.questAction("quest:letter") || f.Progress.XP != before+4 || f.Recent[0].XP != 2 {
			t.Fatal("company receipt", f.Recent)
		}
		if f.Masteries["brin"].Training != track.Training+13 || f.Masteries["brin"].Rested != track.Rested {
			t.Fatal("letter training", f.Masteries["brin"])
		}
		path := filepath.Join(t.TempDir(), "party.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		g, err := f.newField(fieldShared, path)
		if err != nil || g.Masteries["brin"] != f.Masteries["brin"] || g.Progress.XP != f.Progress.XP || g.questAction("quest:letter") {
			t.Fatal("mixed quest reload", err)
		}
	}
}

func TestVeteranCatchUpLimit(t *testing.T) {
	f := mentoringParty(t)
	f.awardXP(f.rules.Levels[13])
	f.swap("brin")
	f.Leader = 0
	for _, gap := range []int{1, 2, 3, 10, 100} {
		for _, level := range []int{8, 9, 14, 15} {
			f.Progress.XP = f.rules.Levels[13]
			track := f.Masteries["brin"]
			track.Training = f.Progress.XP - gap
			track.Rested = 50 * restUnit
			f.Masteries["brin"] = track
			before := f.Progress.XP
			earned, bonus := f.grantXP(24, level)
			after := f.Masteries["brin"]
			company := killXP(14, level, 24)
			if f.Progress.XP-before != company+min(company, bonus) || after.Training > f.Progress.XP {
				t.Fatalf("gap %d level %d training %d lifetime %d", gap, level, after.Training, f.Progress.XP)
			}
			if after.Training-track.Training != earned+bonus || track.Rested-after.Rested != int64(bonus)*restUnit {
				t.Fatalf("gap %d level %d personal %d bonus %d training %d reserve %d", gap, level, earned, bonus, after.Training, after.Rested)
			}
			if level == 8 && gap == 1 && (earned != 1 || bonus != 0 || f.heroLevel("brin") != 14) {
				t.Fatal("rest spent after reaching the company level", earned, bonus, after)
			}
		}
	}
}

func TestVeteranValeRewards(t *testing.T) {
	f := fresh(t)
	f.awardXP(f.rules.Levels[10])
	e := f.foe("mill_bat")
	f.warp(e.point)
	before := f.Progress.XP
	f.hit(e, 0, e.HP+100, "attack")
	if e.HP > 0 || f.Progress.XP != before || e.Level != 1 {
		t.Fatal("gray bat changed experience or level", e.Level, e.HP, f.Progress.XP-before)
	}
	w := f.place("warden")
	f.warp(w.point)
	f.questSite(w)
	for _, q := range f.frame(false).Quests {
		if q.Level <= 0 {
			t.Fatal("missing fixed level", q.ID)
		}
		if q.ID == "letter" && (q.Level != 1 || q.Reward != "2 XP · 8 gold") {
			t.Fatal("wrong preview", q)
		}
	}
	if !f.questAction("quest:accept:letter") {
		t.Fatal("missing letter offer")
	}
	f.questKill(f.foe("barley"))
	f.questKill(f.foe("bank"))
	if !f.questAction("quest:letter") || f.Progress.XP != before+2 {
		t.Fatal("wrong veteran quest reward", f.Progress.XP-before)
	}
}
