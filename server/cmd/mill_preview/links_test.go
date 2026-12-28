package main

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func pairFight(t *testing.T, name string) (*fieldSession, *foeState) {
	t.Helper()
	f := marchingTrio(t)
	f.Progress.Size = 2
	f.Lineup = map[string][3]string{"Breach": {"alden", "rook"}, "Brace": {"alden", "mira"}, "Surge": {"rook", "mira"}}[name]
	if err := f.loadRoster(&f.fieldRoster, 2); err != nil {
		t.Fatal(err)
	}
	f.Progress.XP = f.rules.Levels[2]
	f.Progress.HP = [3]int{12, 21}
	f.Mana = [3]float64{60, 60}
	f.Attack = [3]float64{5, 5}
	e := f.foe("wood_wolf")
	f.warp(e.add(point{X: -1}))
	f.Members[1].Z += 1
	f.Target = e.ID
	e.Chasing, e.Timer = true, 6
	return f, e
}

func TestFirstPair(t *testing.T) {
	for _, name := range []string{"Breach", "Brace", "Surge"} {
		t.Run(name, func(t *testing.T) {
			f, e := pairFight(t, name)
			if dir := os.Getenv("KITHLANDS_PAIR_FIXTURES"); dir != "" {
				path := filepath.Join(dir, name+".json")
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatal("expected unused fixture path")
				}
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
			}
			e.HP, e.MaxHP = 1500, 1500
			l := f.duet()
			if l == nil || l.Name != name {
				t.Fatal("wrong pairing", l)
			}
			f.Progress.XP = f.rules.Levels[1] - 1
			f.resolveCast(l.Start, e)
			if f.Cooldowns[duetWindow] > 0 {
				t.Fatal("early bonus")
			}
			f.Progress.XP = f.rules.Levels[1]
			f.Progress.HP[0] = 8
			f.Cooldowns["guard"] = 9
			f.resolveCast(l.Start, e)
			if f.Cooldowns[duetWindow] != l.Window {
				t.Fatal("missing combo", f.events)
			}
			frame := f.frame(false)
			prompts := 0
			for _, s := range frame.Skills {
				if s.ID == l.Start || s.ID == l.Finish {
					if !strings.Contains(s.Link, name) {
						t.Fatal("missing guide", s.Name, s.Link)
					}
				}
				if s.LinkTime > 0 {
					if s.ID != l.Finish || s.LinkName != name || s.Owner >= 2 {
						t.Fatal("wrong follow-up", s)
					}
					prompts++
				}
			}
			if prompts != 1 {
				t.Fatal("expected one prompt", prompts)
			}
			f.handoff(1)
			f.resolveCast(l.Finish, e)
			if f.Cooldowns[duetWindow] > 0 || !strings.HasPrefix(f.Progress.Message, name) {
				t.Fatal("unresolved", f.Progress.Message, f.events)
			}
			switch name {
			case "Breach":
				last := f.events[len(f.events)-1]
				if last.Kind != "link" || last.Amount != 6 || last.Actor != "1" {
					t.Fatal(last)
				}
			case "Brace":
				if f.Cooldowns["guard"] != 7 {
					t.Fatal("incorrect recharge")
				}
			case "Surge":
				if f.Mana != [3]float64{67, 67} {
					t.Fatal("incorrect mana", f.Mana)
				}
			}
			n := len(f.events)
			f.resolveCast(l.Finish, e)
			for _, event := range f.events[n:] {
				if event.Kind == "link" {
					t.Fatal("repeated damage")
				}
			}
			if name == "Surge" && f.Mana[0] != 67 || name == "Brace" && f.Cooldowns["guard"] != 7 {
				t.Fatal("repeated reward")
			}
		})
	}
}

func TestFirstPartyPairs(t *testing.T) {
	if os.Getenv("KITHLANDS_FIRST_PAIRS") != "1" {
		t.Skip("set KITHLANDS_FIRST_PAIRS=1 for both recruitment orders of each default pair")
	}
	heroes := fresh(t).heroes
	for _, founder := range heroes {
		for _, ally := range heroes {
			if founder.Role == ally.Role {
				continue
			}
			t.Run(founder.ID+"-"+ally.ID, func(t *testing.T) {
				t.Parallel()
				p := recruitFirstPair(t, founder.ID, ally.ID)
				q := p.f.rules.Watch.Quest
				p.visit(q.NPC)
				p.checkpoint("Pair at Elin")
				if out := os.Getenv("KITHLANDS_FIRST_PAIR"); out != "" && founder.ID == "rook" && ally.ID == "mira" {
					if err := os.Link(p.path, out); err != nil {
						t.Fatal(err)
					}
				}
				p.turn("use:" + q.NPC)
				if p.v.Council == nil || p.v.Council.Selected != q.ID || p.v.Guidance != q.ID || p.v.Pinned != "" {
					p.fail("missing first pair recommendation")
				}
				p.questReply(q.ID, "accept")
				p.checkpoint("First pair")
				for _, mode := range []string{"basic", "combo", "wolf"} {
					t.Run(mode, func(t *testing.T) { playWolfLesson(t, p.path, mode) })
				}
			})
		}
	}
}

func recruitFirstPair(t *testing.T, founder, ally string) *pilgrimage {
	t.Helper()
	f, path := pilgrimWorld(t, 2048, founder)
	p := &pilgrimage{
		campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, collectNearby: true},
		path:     path,
	}
	p.turn("guide:seen")
	p.recruit(founder)
	p.visit("camp")
	p.recruit(ally)
	t.Logf("Recruited %v at %d XP, guidance %q, pin %q", p.f.Lineup, p.f.Progress.XP, p.v.Guidance, p.v.Pinned)
	return p
}

func TestSecondLanternRecruitment(t *testing.T) {
	for _, pair := range []struct{ founder, ally, link string }{
		{"alden", "rook", "Breach"},
		{"alden", "mira", "Brace"},
		{"mira", "rook", "Surge"},
	} {
		t.Run(pair.link, func(t *testing.T) {
			t.Parallel()
			p := recruitFirstPair(t, pair.founder, pair.ally)
			path := p.path
			q := p.f.rules.Watch.Quest
			if l := p.f.duet(); l == nil || l.Name != pair.link || l.Level != 2 || p.v.Level < l.Level || p.v.Level != p.f.activeLevel() {
				t.Fatalf("expected level 2 %s, got level %d with %+v", pair.link, p.v.Level, l)
			}
			if !slices.ContainsFunc(p.v.Quests, func(row journalEntry) bool {
				return row.ID == q.ID && row.Level == 2 && row.Offer && row.Recommended
			}) {
				t.Fatal("missing level 2 pair offer")
			}
			p.visit(q.NPC)
			p.checkpoint("Pair at Elin")
			if p.v.Guidance != q.ID || p.v.Pinned != "" || p.f.Marks["accepted:"+q.ID] != 0 {
				t.Fatal("expected an unpinned offer", p.v.Guidance, p.v.Pinned)
			}
			if out := os.Getenv("KITHLANDS_FIRST_PAIR"); out != "" && pair.link == cmp.Or(os.Getenv("KITHLANDS_PAIR_LINK"), "Breach") {
				if err := os.Link(path, out); err != nil {
					t.Fatal(err)
				}
			}
			p.turn("pin:letter")
			p.checkpoint("Existing pin")
			if p.v.Pinned != "letter" || p.v.Guidance != "letter" {
				t.Fatal("lost existing quest", p.v.Pinned, p.v.Guidance)
			}
			p.questReply(q.ID, "accept")
			p.checkpoint("Second lantern")
			if p.v.Pinned != q.ID || p.f.Marks["accepted:"+q.ID] == 0 || p.f.progress(q) != 0 {
				t.Fatal("lost new pair quest", p.v.Pinned, p.v.Guidance)
			}
			for _, mode := range []string{"basic", "combo", "wolf"} {
				t.Run(mode, func(t *testing.T) {
					playWolfLesson(t, path, mode)
				})
			}
		})
	}
}

func playWolfLesson(t *testing.T, path, mode string) {
	t.Helper()
	c := ferryCheckpoint(t, path)
	link := c.f.duet()
	q := c.f.rules.Watch.Quest
	foe := c.f.foe(c.f.rules.Watch.Patrol)
	var hits, damage, absorbed, staggers int
	step := func(cmd fieldCommand) {
		c.input(cmd)
		for _, event := range c.v.Events {
			if event.Kind == "technique" && event.Target == foe.ID && event.Label == c.f.rules.Watch.StaggerLabel {
				staggers++
				if foe.Stun <= 0 || !event.Passive || event.Amount != 0 {
					c.fail("stagger feedback")
				}
			}
			if event.Kind == "hit" && event.Actor == foe.ID {
				hits++
				damage += event.Amount
				absorbed += event.Absorbed
			}
		}
	}
	turn := func(action string) {
		idle := 8
		if action == link.Start || mode == "wolf" && foe.Chasing && action == "" {
			idle = 3
		}
		step(fieldCommand{Action: action})
		for range idle {
			step(fieldCommand{})
		}
	}
	if mode == "wolf" && link.Start == "mend" {
		for _, skill := range c.v.Skills {
			if skill.ID == link.Finish {
				step(fieldCommand{Leader: &skill.Owner})
				break
			}
		}
	}
	for range 120 {
		if foe.HP <= 0 || c.wipes > 0 {
			break
		}
		if !c.v.Combat {
			if foe.dist(c.f.anchor()) > 10 {
				step(fieldCommand{Go: true, point: c.f.place(q.To).point})
			} else {
				turn("engage:" + foe.ID)
			}
			continue
		}
		action := ""
		if mode == "combo" && c.f.Marks[q.Event+":link"] == 0 || mode == "wolf" && foe.Chasing && c.f.Marks[q.Event+":stagger"] == 0 {
			want := link.Start
			if c.f.Cooldowns[duetWindow] > 0 {
				want = link.Finish
			}
			if mode == "wolf" && link.Finish == "mend" && want == link.Start && foe.dist(c.f.anchor()) > foeMeleeReach {
				turn("")
				continue
			}
			for _, s := range c.v.Skills {
				if s.ID == want && s.Reason == "" && (want != "mend" || c.f.visiblePatient(s.Owner, 0) >= 0) {
					action = want
				}
			}
		}
		turn(action)
	}
	t.Logf("WOLF %s %s combat=%d low=%d downs=%d patrol=%d combo=%d hits=%d hpLost=%d absorbed=%d staggers=%d", link.Name, mode, c.combat, c.low, c.downs, c.f.Marks[q.Event+":patrol"], c.f.Marks[q.Event+":link"], hits, damage, absorbed, staggers)
	if staggers > 1 || mode == "wolf" && staggers != 1 || mode == "basic" && staggers > 0 {
		c.fail("wolf stagger")
	}
	if foe.HP > 0 || c.wipes > 0 || c.f.Marks[q.Event+":patrol"] != 1 || (c.f.Marks[q.Event+":link"] == 1) != (mode != "basic") {
		c.fail("wolf lesson")
	}
	if mode == "basic" {
		retry := filepath.Join(t.TempDir(), "retry.json")
		if err := c.f.save(retry); err != nil {
			t.Fatal(err)
		}
		c = ferryCheckpoint(t, retry)
		practice := c.f.rules.Watch.Practice
		lesson := c.f.watchQuest(nil)[0]
		if c.f.progress(q) != 1 || lesson.To != practice || !strings.Contains(lesson.Description, c.f.rules.Watch.PracticeAdvice) || len(c.f.path) > 0 {
			c.fail("lost practice lead after wolf")
		}
		if out := os.Getenv("KITHLANDS_PAIR_PRACTICE"); out != "" {
			if err := os.Link(retry, out); err != nil {
				t.Fatal(err)
			}
		}
	}
	if mode != "basic" {
		c.visit(q.NPC)
		if out := os.Getenv("KITHLANDS_PAIR_RETURN"); out != "" && link.Name == "Breach" && mode == "combo" {
			ready := filepath.Join(t.TempDir(), "return.json")
			if err := c.f.save(ready); err != nil {
				t.Fatal(err)
			}
			if err := os.Link(ready, out); err != nil {
				t.Fatal(err)
			}
		}
		c.claim(q.ID)
		if c.v.Level != 3 || c.v.Guidance != "night_ferry" || c.f.done("letter") || c.f.Marks["accepted:night_ferry"] > 0 {
			c.fail("expected optional level three ferry lead")
		}
		c.acceptQuest("night_ferry")
		next := c.f.questLead("night_ferry")
		if next.ID != "night_ferry" || c.f.patrolDestination(next).ID != next.Alternate || c.f.previousQuest(next) != q.ID {
			c.fail("expected shore after second lantern")
		}
		if os.Getenv("KITHLANDS_FERRY_TRIOS") == "1" {
			c.input(fieldCommand{Formation: "spread"})
			if err := c.f.save(path); err != nil {
				t.Fatal(err)
			}
			c = ferryCheckpoint(t, path)
			if c.f.previousQuest(c.f.questLead(next.ID)) != q.ID {
				c.fail("forgot the lantern introduction on reload")
			}
			completeFerryShore(c)
		}
	}
}

func TestSecondLanternStagger(t *testing.T) {
	f, e := pairFight(t, "Breach")
	watch := f.rules.Watch
	q := watch.Quest
	e.HP, e.MaxHP = 1500, 1500
	f.markCast(e, "Howling leap", 1, 2, e.point)
	f.staggerPatrol(1, e, false)
	if e.Stun > 0 || !liveBlast(e) {
		t.Fatal("stagger before acceptance")
	}
	f.Marks = map[string]int{"accepted:" + q.ID: 1}
	f.creditWatch("link")
	f.staggerPatrol(1, f.foe("mill_bat"), false)
	if e.Stun > 0 || !liveBlast(e) {
		t.Fatal("another target stopped the wolf")
	}
	f.resolveCast("slash", e)
	f.resolveCast("spark", e)
	last := f.events[len(f.events)-1]
	if last.StoppedCast != "Howling leap" || last.Target != e.ID || last.Label != watch.StaggerLabel || last.Amount != 0 || !last.Passive || e.Stun != watch.Stagger || e.Remaining != 0 || e.Radius != 0 || f.progress(q) != 1 {
		t.Fatalf("expected one clean stop after earlier combo credit, got %+v %+v", last, e)
	}
	e.Stun = 0
	f.markCast(e, "Howling leap", 1, 2, e.point)
	f.resolveCast("slash", e)
	f.resolveCast("spark", e)
	if e.Stun > 0 || !liveBlast(e) {
		t.Fatal("second combo stopped another leap")
	}
}

func TestSecondLanternBraceRange(t *testing.T) {
	f, e := pairFight(t, "Brace")
	f.Marks = map[string]int{"accepted:" + f.rules.Watch.Quest.ID: 1}
	e.point = f.Members[0].add(point{X: 10})
	f.staggerPatrol(1, nil, true)
	if e.Stun > 0 {
		t.Fatal("heal staggered a distant wolf")
	}
	e.point = f.Members[1]
	e.Stun = f.rules.Watch.Stagger + 1
	f.staggerPatrol(1, nil, true)
	if e.Stun != f.rules.Watch.Stagger+1 || f.Marks[f.rules.Watch.Quest.Event+":stagger"] != 1 {
		t.Fatal("close heal failed or shortened stronger stun")
	}
}

func TestSecondLanternCompany(t *testing.T) {
	p := recruitFirstPair(t, "rook", "mira")
	q := p.f.rules.Watch.Quest
	p.visit(q.NPC)
	p.questReply(q.ID, "accept")
	p.visit("camp")
	p.recruit("alden")
	p.checkpoint("Third recruit")
	l := p.f.duet()
	if p.v.Level != 3 || p.v.Pinned != q.ID || p.v.Guidance != q.ID || l == nil || l.Name != "Surge" {
		p.fail("lost the accepted pair lesson after recruiting a tank")
	}
	if out := os.Getenv("KITHLANDS_THIRD_RECRUIT"); out != "" {
		if err := os.Link(p.path, out); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSecondLanternThirdRecruit(t *testing.T) {
	for _, tc := range []struct{ link, recruit string }{
		{"Breach", "mira"}, {"Brace", "rook"}, {"Surge", "alden"},
	} {
		t.Run(tc.link, func(t *testing.T) {
			f, wolf := pairFight(t, tc.link)
			q := f.rules.Watch.Quest
			wolf.Chasing = false
			f.Target = ""
			f.warp(f.place(q.NPC).add(point{Z: 1.5}))
			c := campaign{t: t, f: f, v: pulse(f, fieldCommand{})}
			c.questReply(q.ID, "accept")
			objective := f.watchObjective()
			f.questKill(wolf)
			f.unlock(tc.recruit)
			path := filepath.Join(t.TempDir(), "company.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			f, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			l := f.duet()
			if l == nil || l.Name != tc.link || f.Progress.Size != 3 || f.signatures() || f.Pinned != q.ID || f.progress(q) != 1 || f.watchObjective() != objective || f.watchQuest(nil)[0].To != f.rules.Watch.Practice {
				t.Fatal("lost pair lesson", l, f.Lineup, f.Pinned, f.watchObjective())
			}
			delete(f.Marks, l.lessonKey(q))
			if legacy := f.duet(); legacy == nil || legacy.Name != f.rules.Duets[0].Name {
				t.Fatal("older save has no practice combo")
			}
			f.Marks[l.lessonKey(q)] = 1
			e := f.foe("mill_bat")
			f.warp(e.add(point{X: -1}))
			e.Chasing, f.Target = true, e.ID
			f.Progress.HP = [3]int{12, 15, 12}
			f.Mana = [3]float64{60, 60, 60}
			f.Cooldowns["guard"] = 8
			f.resolveCast(l.Start, e)
			if f.Cooldowns[duetWindow] <= 0 {
				t.Fatal("no combo opening")
			}
			f.resolveCast(l.Finish, e)
			if f.progress(q) != q.Goal || f.duet() != nil || f.Cooldowns[duetWindow] > 0 {
				t.Fatal("lesson did not end", f.progress(q), f.duet())
			}
			if tc.link == "Surge" && f.Mana[0] != 60 {
				t.Fatal("third recruit received a pair reward")
			}
		})
	}
}

func TestSecondLantern(t *testing.T) {
	for _, name := range []string{"Breach", "Brace", "Surge"} {
		t.Run(name, func(t *testing.T) {
			f, e := pairFight(t, name)
			q := f.rules.Watch.Quest
			dir := os.Getenv("KITHLANDS_LANTERN_FIXTURES")
			save := func(stage string) {
				t.Helper()
				if dir == "" || name != "Breach" {
					return
				}
				file := filepath.Join(dir, stage+".json")
				if _, err := os.Stat(file); !os.IsNotExist(err) {
					t.Fatal("fixture exists")
				}
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
			}
			move := func() {
				e.Chasing = false
				f.Target = ""
				f.warp(f.place(q.NPC).add(point{Z: 1.5}))
			}
			reply := func(verb string) {
				t.Helper()
				c := campaign{t: t, f: f, v: pulse(f, fieldCommand{})}
				c.questReply(q.ID, verb)
			}
			f.creditWatch("link")
			f.questKill(e)
			move()
			f.Progress.XP = f.rules.Levels[1] - 1
			if f.questAction("quest:accept:" + q.ID) {
				t.Fatal("premature offer")
			}
			f.Progress.XP = f.rules.Levels[1]
			save("offer")
			reply("accept")
			if f.progress(q) != 0 || f.Pinned != q.ID {
				t.Fatal("prior deeds counted")
			}
			f.warp(e.add(point{X: -1}))
			e.Chasing = true
			f.Target = e.ID
			save("hunt")
			l := f.duet()
			combo := func() {
				f.Cooldowns["guard"] = 8
				f.resolveCast(l.Start, e)
				f.resolveCast(l.Finish, e)
			}
			if name == "Breach" {
				combo()
				if f.progress(q) != 1 {
					t.Fatal("missing combo")
				}
				f.hit(e, tank, 5000, "slash")
			} else {
				f.questKill(e)
				f.questKill(e)
				if f.progress(q) != 1 {
					t.Fatal("duplicate credit")
				}
				if name == "Brace" {
					move()
					f.unlock("rook")
					f.Progress.XP = f.rules.Levels[3]
					if got := f.watchObjective(); !strings.Contains(got, "Bulwark") || !strings.Contains(got, "Springwell") {
						t.Fatal(got)
					}
					f.warp(e.point)
					e.Chasing = true
				}
				combo()
			}
			if f.progress(q) != 2 || f.hostStatus(q) != "ready" {
				t.Fatal("missing objective", f.progress(q), f.Progress.Message)
			}
			if f.questAction("quest:" + q.ID) {
				t.Fatal("remote reward")
			}
			move()
			save("return")
			path := filepath.Join(t.TempDir(), "ready.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			g, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			f = g
			if f.frame(false).WatchLit {
				t.Fatal("lantern already lit")
			}
			gold, xp := f.Gold, f.Progress.XP
			reply("complete")
			if f.Gold != gold+q.Gold || f.Progress.XP != xp+q.XP || f.questAction("quest:"+q.ID) {
				t.Fatal("reward mismatch", f.Gold, gold, f.Progress.XP, xp)
			}
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			resumed, err := testGame(t).newField(fieldShared, path)
			if err != nil || !resumed.frame(false).WatchLit {
				t.Fatal("watch did not resume", err)
			}
		})
	}
}

func TestLanternFinishingBlow(t *testing.T) {
	for _, tc := range []struct {
		name, start, window string
	}{
		{"Breach", "slash", duetWindow},
		{"Fracture", "interrupt", "link:interrupt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, e := pairFight(t, "Breach")
			if tc.name == "Fracture" {
				f.unlock("mira")
				f.awardXP(600)
			}
			q := f.rules.Watch.Quest
			f.questItem("accepted:"+q.ID, 1)
			f.resolveCast(tc.start, e)
			if f.Cooldowns[tc.window] <= 0 || f.progress(q) != 0 {
				t.Fatal("opening move", f.Cooldowns, f.progress(q))
			}
			e.HP = 1
			first := len(f.events)
			f.resolveCast("spark", e)
			if f.progress(q) != 2 || f.Cooldowns[tc.window] > 0 || e.HP != 0 {
				t.Fatal("lost the final combo", f.progress(q), f.Cooldowns, e.HP)
			}
			if !strings.Contains(f.Progress.Message, e.Name) {
				t.Fatal("lost the kill notice", f.Progress.Message)
			}
			for _, event := range f.events[first:] {
				if event.Kind == "link" {
					t.Fatal("struck a dead target")
				}
			}
		})
	}
}

func TestSurgeLastHit(t *testing.T) {
	f, e := pairFight(t, "Surge")
	f.resolveCast("mend", e)
	e.HP = 1
	f.resolveCast("spark", e)
	if f.Mana[0] != 67 || f.Mana[1] != 67 || e.HP != 0 || f.Cooldowns[duetWindow] > 0 || !strings.Contains(f.Progress.Message, e.Name) {
		t.Fatal(f.Mana, e.HP, f.Progress.Message)
	}
}

func TestPairAutoAndReload(t *testing.T) {
	f, e := pairFight(t, "Breach")
	p := f.profilePair(striker).Normal
	p.Damage, p.Avoid, p.Threat = true, true, 80
	setProfile(t, f, striker, "normal", p)
	f.resolveCast("slash", e)
	file := filepath.Join(t.TempDir(), "duo.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	foe := g.foe(e.ID)
	if a := g.frame(false).Skills[2]; a.LinkName != "Breach" || a.LinkTime != 5 {
		t.Fatal("lost link", a.LinkTime)
	}
	foe.Threat[tank], foe.Threat[striker] = 100-tankThreat, 75
	before := foe.HP + 1
	g.resolveDuet("spark", foe, before, 0, true)
	if foe.HP != before-1 || g.Cooldowns[duetWindow] != 5 {
		t.Fatal("unsafe automatic damage")
	}
	foe.Threat[striker] = 70
	g.resolveDuet("spark", foe, before, 0, true)
	if foe.HP != before-7 || g.Cooldowns[duetWindow] != 0 {
		t.Fatal("missed safe follow-up")
	}
	f.resetActions()
	if f.Cooldowns[duetWindow] != 0 {
		t.Fatal("link survived party change")
	}
}

func TestPairBreaks(t *testing.T) {
	f, e := pairFight(t, "Breach")
	e.Returning = true
	f.resolveCast("slash", e)
	if f.Cooldowns[duetWindow] > 0 {
		t.Fatal("miss opened a link")
	}
	e.Returning = false
	f.resolveCast("slash", e)
	f.fight(5.1)
	if f.Cooldowns[duetWindow] > 0 {
		t.Fatal("expired link retained")
	}
	f.resolveCast("slash", e)
	f.hurt(e, 1, 5000, false)
	if f.Cooldowns[duetWindow] > 0 {
		t.Fatal("link survived defeat")
	}
	g, enemy := pairFight(t, "Surge")
	for i := range 2 {
		g.Progress.HP[i] = g.member(g.Progress, i).MaxHP
	}
	g.resolveCast("mend", enemy)
	if g.Cooldowns[duetWindow] > 0 {
		t.Fatal("empty heal started link")
	}
}

func TestHavenStartDeadline(t *testing.T) {
	for _, early := range []bool{true, false} {
		f := marchingTrio(t)
		f.awardXP(600)
		f.grow()
		f.Progress.HP[tank] = 15
		e := f.foe("wood_wolf")
		f.warp(e.point)
		f.Target = e.ID
		e.Chasing, e.Timer = true, 8
		f.Attack = [3]float64{8, 8, 8}
		f.cast("guard")
		heal := f.frame(false).Skills[3]
		if heal.LinkName != "Haven" || heal.LinkBy <= 0 || heal.LinkBy >= heal.LinkTime {
			t.Fatal("missing cast deadline", heal)
		}
		offset := 0.1
		if early {
			offset = -offset
		}
		f.fight(heal.LinkBy + offset)
		if prompt := f.frame(false).Skills[3]; (prompt.LinkName == "Haven") != early {
			t.Fatal("incorrect deadline prompt", early, prompt)
		}
		f.cast("mend")
		if f.CastID != "mend" {
			t.Fatal("could not start heal", f.Progress.Message)
		}
		f.fight(heal.Duration)
		if f.Progress.HP[tank] <= 15 || strings.Contains(f.Progress.Message, "Haven") != early {
			t.Fatal("heal result did not match prompt", early, f.Progress.HP, f.Progress.Message)
		}
	}
}

func TestBraceInjuryWindow(t *testing.T) {
	f, _ := pairFight(t, "Brace")
	f.rest(&f.Progress)
	f.Cooldowns[duetWindow] = 4
	if s := f.frame(false).Skills[3]; s.ID != "mend" || s.LinkTime != 0 || s.LinkName != "" {
		t.Fatal("unusable heal highlighted", s)
	}
	f.Progress.HP[0]--
	f.Cooldowns[duetWindow] = 3
	if s := f.frame(false).Skills[3]; s.LinkTime != 3 || s.LinkName != "Brace" {
		t.Fatal("missing remaining heal window", s)
	}
}

func TestComboPromptAvailability(t *testing.T) {
	for _, combo := range []string{"Breach", "Fracture"} {
		t.Run(combo, func(t *testing.T) {
			f, e := pairFight(t, "Breach")
			key := duetWindow
			if combo == "Fracture" {
				f.unlock("mira")
				f.awardXP(600)
				key = "link:interrupt"
			}
			f.Cooldowns[key] = 4
			e.Chasing = true
			check := func(want bool) fieldSkill {
				t.Helper()
				s := f.frame(false).Skills[2]
				if s.ID != "spark" || !strings.Contains(s.Link, map[string]string{"Breach": "30%", "Fracture": "25%"}[combo]) || (s.LinkTime > 0) != want || (s.LinkName == combo) != want {
					t.Fatalf("want prompt %t, got %q %.2f, %s", want, s.LinkName, s.LinkTime, s.Reason)
				}
				if want && s.LinkBy != s.LinkTime-s.Duration || !want && s.LinkBy != 0 {
					t.Fatal("wrong time to start casting", s.LinkTime, s.LinkBy, s.Duration)
				}
				return s
			}
			s := check(true)
			at := f.Members[s.Owner]
			f.Members[s.Owner] = f.place("cf01").point
			if blocked := check(false); blocked.Approach == "" || blocked.Reason == "" {
				t.Fatal("missing instructions for a blocked combo", blocked)
			}
			f.Members[s.Owner] = at
			check(true)
			f.Cooldowns[s.ID] = 4 - s.Duration
			check(false)
			f.Cooldowns[s.ID] -= 0.5
			check(true)
			f.Mana[s.Owner] = 0
			check(false)
			f.Mana[s.Owner] = 100
			check(true)
			f.Progress.HP[s.Owner] = 0
			check(false)
			f.Progress.HP[s.Owner] = 1
			e.Chasing = false
			check(false)
		})
	}
}

func TestFollowUpLimit(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(600)
	e := &f.Foes[0]
	f.warp(e.point)
	e.Chasing = true
	e.MaxHP, e.HP = 1500, 1500
	p := f.profilePair(striker).Normal
	p.Damage, p.Avoid, p.Threat = true, true, 80
	e.Threat[tank] = 100 - tankThreat
	e.Threat[striker] = 68
	f.decisions[striker] = "Casting"
	f.Cooldowns["link:interrupt"] = 3
	before := partyFractions(f)
	f.resolveLinks("spark", e, 1501, &p)
	if partyFractions(f) != before || e.HP != 1500 || f.Cooldowns["link:interrupt"] != 3 || f.decisions[striker] != "Casting" {
		t.Fatal("unsafe follow-up consumed the window", e.HP, f.decisions)
	}
	e.Threat[striker] = 67
	f.resolveLinks("spark", e, 1501, &p)
	if e.HP != 1487 || e.Threat[striker] != 80 || f.Cooldowns["link:interrupt"] != 0 {
		t.Fatal("safe follow-up lost or amplified", e.HP, e.Threat)
	}
}

func TestPartyLinks(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	e := &f.Foes[0]
	f.warp(e.point)
	e.Chasing = true
	e.MaxHP, e.HP = 1500, 1500
	f.resolveCast("guard", e)
	if f.Cooldowns["link:guard"] != 0 {
		t.Fatal("early combo")
	}
	f.awardXP(600)
	f.resolveCast("guard", e)
	for i := range f.Mana {
		f.Mana[i] = 50
	}
	f.resolveCast("mend", e)
	if f.Mana != [3]float64{57, 57, 57} {
		t.Fatal("shared mana", f.Mana)
	}
	f.resolveCast("mend", e)
	if f.Mana[0] != 57 {
		t.Fatal("double activation")
	}
	f.resolveCast("interrupt", e)
	v := f.frame(false)
	if v.Skills[2].LinkTime <= 0 || v.Skills[2].LinkName == "" {
		t.Fatal("no prompt")
	}
	f.resolveCast("spark", e)
	last := f.events[len(f.events)-1]
	if last.Kind != "link" || last.Amount != 13 {
		t.Fatal("no follow-up", last)
	}
	f.Shield = 0
	f.resolveCast("slash", e)
	if f.Shield != 1 {
		t.Fatal("no shield", f.Shield)
	}
	f.resolveCast("interrupt", e)
	f.fight(4.1)
	if f.Cooldowns["link:interrupt"] != 0 {
		t.Fatal("expired link retained")
	}
	f.resolveCast("guard", e)
	f.recall()
	if f.Cooldowns["link:guard"] != 0 {
		t.Fatal("carried link to camp")
	}
}

func TestComboScaling(t *testing.T) {
	for _, size := range []int{2, 3} {
		for _, level := range []int{7, 15, 50, 60} {
			f, e := pairFight(t, "Breach")
			rate, key := 30, duetWindow
			if size == 3 {
				f.unlock("mira")
				rate, key = 25, "link:interrupt"
			}
			f.Progress.XP = 0
			trainToVeteranLevel(f, level)
			if f.heroLevel("rook") != level || f.Progress.Size != size {
				t.Fatal("wrong level or party size", f.heroLevel("rook"), f.Progress.Size)
			}
			e.HP, e.MaxHP = 1000000, 1000000
			unarmed, _, _ := f.bonus(striker)
			for _, gear := range []int{0, 51} {
				if gear > 0 {
					f.Equipment = append(f.Equipment, fieldItem{OwnerID: "rook", Equipped: true, Power: gear})
				}
				power, _, _ := f.bonus(striker)
				if gear > 0 && power <= unarmed {
					t.Fatal("missing equipment bonus")
				}
				before := e.HP
				for range 100 {
					f.Cooldowns[key] = 3
					if size == 2 {
						f.resolveDuet("spark", e, e.HP+1, 0, false)
					} else {
						f.resolveLinks("spark", e, e.HP+1, nil)
					}
				}
				want := (f.sparkPower(striker, level) + power) * rate
				t.Logf("party %d level %d gear %d: %d damage over 100 combos", size, level, gear, before-e.HP)
				if before-e.HP != want {
					t.Fatal("combo damage", before-e.HP, "want", want)
				}
			}
		}
	}
}
