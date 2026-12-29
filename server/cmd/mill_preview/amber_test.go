package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCourtCarvingRoute(t *testing.T) {
	f := fresh(t)
	f.questItem("done:orchard", 1)
	f.questItem("accepted:vesper", 1)
	f.questItem("amber:opened", 1)
	f.Marks["amber:turns"] = int(f.Seed%7) ^ 7
	f.questItem("carving:elm_key", 1)
	f.warp(f.court.Gate.point)
	for i := range f.Foes {
		f.Foes[i].HP, f.Foes[i].Respawn = 0, 600
	}
	check := func(action, objective string) {
		t.Helper()
		for _, row := range f.frame(false).Quests {
			if row.ID == "vesper" && row.Action == action && strings.Contains(row.Objective, objective) && !row.Ready {
				return
			}
		}
		t.Fatal("missing route", action, objective)
	}
	pulse(f, fieldCommand{Action: "lesson:elm_key"})
	at := f.anchor()
	v := pulse(f, fieldCommand{Action: "lesson:track:ash_key"})
	if v.Pinned != "vesper" || f.anchor() != at || len(v.Path) != 0 || f.Marks["carving:ash_key"] != 0 {
		t.Fatal("tracking must only change directions")
	}
	check("use:amber_gate", "Ash")
	f.questSite(f.court.Gate)
	check("use:ash_key", "Read Ash")
	pulse(f, fieldCommand{Action: "lesson:track:yew_key"})
	f = reloadOrders(t, f)
	check("use:yew_key", "Read Yew")
	pulse(f, fieldCommand{Action: "lesson:track:yew_key"})
	check("use:amber_arch", "")
	pulse(f, fieldCommand{Action: "lesson:track:ash_key"})
	if !f.remoteQuestAction("use:ash_key") || len(f.path) != 0 || f.Marks["carving:ash_key"] != 0 {
		t.Fatal("distant carving must require a manual approach")
	}
	c := campaign{t: t, f: f, v: f.frame(false), walkQuests: true}
	c.approachQuest("use:ash_key")
	c.tick("use:ash_key")
	pulse(f, fieldCommand{Action: "lesson:track:ash_key"})
	check("use:amber_arch", "")
	if f.Marks["lesson:elm_key"] != 1 || f.Marks["carving:ash_key"] != 1 || f.Marks["lesson:track:ash_key"] != 0 || f.lights() != 7 {
		t.Fatal("reading a carving changed preparation or puzzle state")
	}
	pulse(f, fieldCommand{Action: "lesson:track:yew_key"})
	c.approachQuest("use:amber_arch")
	c.tick("use:amber_arch")
	if f.anchor().Z >= -34 {
		t.Fatal("did not reach the den")
	}
	pulse(f, fieldCommand{Action: "lesson:track:yew_key"})
	if f.trackedCarving().ID != "" {
		t.Fatal("carving route persisted in the den")
	}
}

func companionCarvingHunt(f *fieldSession, hero string) string {
	f.unlock(hero)
	f.swap(hero)
	f.Chapters = map[string]int{hero: len(f.story(hero).Steps)}
	bond := memoryID(hero, 3)
	f.questItem("done:"+memoryID(hero, 0), 1)
	f.questItem("done:"+memoryID(hero, 2), 1)
	f.questItem("accepted:"+bond, 1)
	f.questItem("done:orchard", 1)
	f.questItem("accepted:vesper", 1)
	f.questItem("amber:opened", 1)
	f.Marks["amber:turns"] = int(f.Seed%7) ^ 7
	f.questItem("carving:elm_key", 1)
	return bond
}

func TestCompanionCarvingLessons(t *testing.T) {
	for _, hero := range []string{"rook", "vara"} {
		t.Run(hero, func(t *testing.T) {
			f := fresh(t)
			bond := companionCarvingHunt(f, hero)
			lesson := func(prefix string) string {
				t.Helper()
				for _, row := range f.frame(false).Quests {
					if row.ID == bond {
						for _, choice := range row.Lessons {
							if strings.HasPrefix(choice.ID, prefix) {
								return choice.ID
							}
						}
					}
				}
				t.Fatal("Missing companion lesson", bond, prefix)
				return ""
			}
			track := lesson("lesson:track:yew_key")
			prepare := lesson("lesson:elm_key")
			f.unlock("kest")
			f.swap("kest")
			if slices.Contains(f.Lineup[:f.Progress.Size], hero) {
				t.Fatal("Companion still in party")
			}
			pulse(f, fieldCommand{Action: track})
			pulse(f, fieldCommand{Action: prepare})
			if f.trackedCarving().ID != "" || f.Marks["lesson:elm_key"] != 0 {
				t.Fatal("Benched companion changed the main hunt")
			}
			f.swap(hero)
			f.Pinned = "vesper"
			v := pulse(f, fieldCommand{Action: track})
			if v.Pinned != bond || f.trackedCarving().ID != "yew_key" {
				t.Fatal("Tracking a companion carving changed chapters", v.Pinned)
			}
			f.questItem("done:vesper", 1)
			pulse(f, fieldCommand{Action: track})
			pulse(f, fieldCommand{Action: prepare})
			if f.trackedCarving().ID != "" || f.Marks["lesson:elm_key"] != 1 {
				t.Fatal("Rematch lost carving controls")
			}
			f.questItem("memory:"+bond, 1)
			pulse(f, fieldCommand{Action: track})
			if f.trackedCarving().ID != "" {
				t.Fatal("Ready chapter accepted a stale route")
			}
		})
	}
}

func TestCourtLessonSelection(t *testing.T) {
	f := fresh(t)
	f.questItem("done:orchard", 1)
	f.questItem("carving:elm_key", 1)
	f.questItem("carving:ash_key", 1)
	pulse(f, fieldCommand{Action: "lesson:elm_key"})
	if f.Marks["lesson:elm_key"] != 0 {
		t.Fatal("prepared without a quest")
	}
	f.questItem("accepted:vesper", 1)
	pulse(f, fieldCommand{Action: "lesson:elm_key"})
	pulse(f, fieldCommand{Action: "lesson:ash_key"})
	pulse(f, fieldCommand{Action: "lesson:yew_key"})
	f = reloadOrders(t, f)
	if f.Marks["lesson:elm_key"] != 0 || f.Marks["lesson:ash_key"] != 1 || f.Marks["lesson:yew_key"] != 0 {
		t.Fatal("only the last valid lesson should survive")
	}
	if !slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool {
		return row.ID == "vesper" && len(row.Lessons) == 2 && row.Lessons[1].ID == "" && strings.Contains(row.Lessons[1].Label, "Wildfire")
	}) {
		t.Fatal("missing prepared lesson")
	}
	f.Foes[0].Chasing = true
	f.journalAction("lesson:elm_key")
	if f.Marks["lesson:elm_key"] != 0 || len(f.carvingLessons()) != 1 {
		t.Fatal("changed lesson during combat")
	}
}

func TestCourtLessonCounters(t *testing.T) {
	for _, tc := range []struct {
		key, cast string
		hp        int
		stun      float64
	}{
		{"elm_key", "Briar circle", 100, 1.2},
		{"ash_key", "Wildfire", 50, 1.5},
		{"yew_key", "Snap of winter", 20, 2},
	} {
		t.Run(tc.key, func(t *testing.T) {
			f, i := bossWindup(t, "warden_hound", releaseCase{cast: tc.cast, hp: tc.hp})
			e := &f.Foes[i]
			f.questItem("carving:"+tc.key, 1)
			f.questItem("lesson:"+tc.key, 1)
			want := tc.stun
			if tc.key == "ash_key" {
				f.resolveCast("interrupt", e)
				want += .8
			} else {
				for j := range f.Progress.Size {
					f.Members[j].X = e.AOEX + e.Radius + 1
				}
				f.advanceFoe(i, e.Remaining)
			}
			if e.Stun != want || liveBlast(e) {
				t.Fatal("wrong opening", e.Stun, want)
			}
		})
	}
	f, i := bossWindup(t, "warden_hound", releaseCase{cast: "Briar circle", hp: 100})
	f.questItem("carving:elm_key", 1)
	f.questItem("lesson:elm_key", 1)
	e := &f.Foes[i]
	f.Members[0].X = e.AOEX + e.Radius + 1
	f.advanceFoe(i, e.Remaining)
	if e.Stun > 0 {
		t.Fatal("partial dodge earned a stun")
	}
}

func TestCourtCarvings(t *testing.T) {
	f := fresh(t)
	f.questItem("done:watch", 1)
	f.warp(f.place("hermit").point)
	if !f.questAction("quest:accept:orchard") {
		t.Fatal("missing orchard")
	}
	f.Marks["amber:turns"] = int(f.Seed % 7)
	f.questSite(f.court.Gate)
	f.questSite(f.place("ash_key"))
	if !strings.Contains(f.Progress.Message, f.court.Carvings["ash_key"].Line) {
		t.Fatal("last turn hid the carving", f.Progress.Message)
	}
	if !slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool {
		return row.ID == "orchard" && row.Ready && strings.Contains(row.Description, f.court.Carvings["ash_key"].Line) && strings.Contains(row.Description, "Optional")
	}) {
		t.Fatal("lost the carving before turn-in")
	}
	if f.lights() != 7 || f.Marks["carving:ash_key"] != 1 || f.Marks["carving:yew_key"] != 0 {
		t.Fatal("lighting all trees must only reveal the one visited")
	}
	f.warp(f.place("hermit").point)
	if !f.questAction("quest:orchard") || !f.questAction("quest:accept:vesper") {
		t.Fatal("optional notes blocked quest")
	}
	f = reloadOrders(t, f)
	for _, id := range []string{"yew_key", "elm_key"} {
		tree := f.place(id)
		f.warp(tree.point)
		if opt, ok := f.siteAction(tree); !ok || !strings.Contains(opt.Label, "Read") {
			t.Fatal("missing carving", id)
		}
		f.questSite(tree)
		if _, ok := f.siteAction(tree); ok || !strings.Contains(f.Progress.Message, f.court.Carvings[id].Line) || f.lights() != 7 || f.Marks["amber:switch"] != 1 {
			t.Fatal("reading changed the puzzle", id)
		}
	}
	f = reloadOrders(t, f)
	seen := 0
	for _, row := range f.frame(false).Quests {
		if row.ID != "orchard" && row.ID != "vesper" {
			continue
		}
		seen++
		for _, note := range f.court.Carvings {
			if !strings.Contains(row.Description, note.Line) || !strings.Contains(row.Description, note.Cast) || strings.Contains(row.Description, "Optional") {
				t.Fatal(row.ID, row.Description)
			}
		}
	}
	if seen != 2 {
		t.Fatal("missing journal entries", seen)
	}
}

func TestCourtLayout(t *testing.T) {
	for range 8 {
		f := fresh(t)
		f.questSite(f.court.Gate)
		f.questSite(f.place("amber_arch"))
		if f.anchor().Z < 0 || f.lights() == 7 {
			t.Fatal("unlocked at start")
		}
		if len(f.mesh.route(f.anchor(), f.place("amber_return").point)) != 0 {
			t.Fatal("unsealed den")
		}
		for _, r := range f.court.Wings {
			if len(f.mesh.route(f.anchor(), f.place(r.Site.ID).point)) == 0 {
				t.Fatal(r.Site.ID)
			}
		}
		f.questSite(f.place("elm_key"))
		path := filepath.Join(t.TempDir(), "field.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		if g.lights() != f.lights() || g.place("yew_key") != f.place("yew_key") {
			t.Fatal("court changed on reload")
		}
		for _, id := range []string{"elm_key", "ash_key", "elm_key", "yew_key", "elm_key", "ash_key", "elm_key"} {
			g.questSite(g.place(id))
		}
		if g.lights() != 7 || g.Marks["amber:opened"] != 1 {
			t.Fatal(g.lights())
		}
		g.questSite(g.place("amber_arch"))
		if g.anchor().Z > -34 {
			t.Fatal("door locked")
		}
		g.questSite(g.place("amber_return"))
		if !g.near(g.court.Gate) {
			t.Fatal("stranded")
		}
	}
}

func TestCourtJournalRoute(t *testing.T) {
	for initial := range 7 {
		f := fresh(t)
		f.questItem("done:watch", 1)
		f.warp(f.place("hermit").point)
		if !f.questAction("quest:accept:orchard") {
			t.Fatal("Tor did not offer the orchard quest")
		}
		f.questSite(f.court.Gate)
		for i := range f.Foes {
			f.Foes[i].HP = 0
			f.Foes[i].Respawn = 600
		}
		f.Marks["amber:turns"] = int(f.Seed%7) ^ initial
		for step := 0; step <= len(f.court.Wings); step++ {
			var task journalEntry
			for _, q := range f.frame(false).Quests {
				if q.ID == "orchard" {
					task = q
					break
				}
			}
			lit := [...]int{0, 1, 1, 2, 1, 2, 2, 3}[f.lights()]
			if want := fmt.Sprintf("%d / %d", lit, len(f.court.Wings)); task.Progress != want || task.Ready != (f.Marks["amber:opened"] > 0) {
				t.Fatalf("lights %03b step %d: got %q ready %v, want %q with arch mark %d", initial, step, task.Progress, task.Ready, want, f.Marks["amber:opened"])
			}
			if task.Ready {
				if task.Action != "use:amber_exit" || f.lights() != 7 {
					t.Fatalf("lights %03b: wrong exit %s", initial, task.Action)
				}
				break
			}
			tree := f.place(strings.TrimPrefix(task.Action, "use:"))
			if tree.Kind != "dial" || step == len(f.court.Wings) {
				t.Fatalf("lights %03b: stuck at %03b following %q", initial, f.lights(), task.Action)
			}
			f.warp(tree.point)
			before := f.lights()
			v := pulse(f, fieldCommand{Action: task.Action})
			if before == f.lights() {
				t.Fatalf("%s did not toggle: %s", task.Action, v.Message)
			}
			if step == 0 {
				path := filepath.Join(t.TempDir(), "court.json")
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				g, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				f = g
				f.step(fieldCommand{}, f.last)
			}
		}
	}
}

func TestCourtFight(t *testing.T) {
	initial, path := pilgrimWorld(t, 7331, "alden")
	c := &campaign{f: initial, t: t, v: initial.frame(true), low: 100, walkQuests: true}
	road := pilgrimage{campaign: c, path: path, prepared: true, profiles: true}
	road.turn("guide:seen")
	road.origins([3]string{"alden", "rook", "mira"})
	road.vale()
	f := c.f
	f.awardXP(f.rules.Levels[7] - f.Progress.XP)
	f.warp(f.court.Gate.point)
	c.v = f.frame(true)
	if c.v.Level != 8 || f.Marks["kill:warden_hound"] != 0 {
		c.fail("expected a level eight party on its first visit")
	}
	c.visit("amber_gate")
	for i := 1; i <= 7 && f.lights() != 7; i++ {
		j := 0
		for n := i; n%2 == 0; n /= 2 {
			j++
		}
		c.visit(f.court.Wings[j].Site.ID)
	}
	if f.lights() != 7 {
		c.fail("still locked")
	}
	c.visit("amber_arch")
	c.turn("engage:vault_hound")
	for i := 0; i < 300 && f.Marks["kill:warden_hound"] == 0; i++ {
		c.fight()
	}
	if f.Marks["kill:warden_hound"] != 1 || c.wipes != 0 {
		c.fail("failed to defeat Vesper")
	}
	c.visit("amber_return")
	if !f.near(f.court.Gate) {
		c.fail("could not return")
	}
}

func TestVesperCollar(t *testing.T) {
	for _, counter := range []string{"step", "interrupt", "wait", "dodge", "solo"} {
		t.Run(counter, func(t *testing.T) {
			f := fresh(t)
			if counter != "solo" {
				f.unlock("rook")
				f.unlock("mira")
			}
			i, e := f.liveFoe("vault_hound")
			f.awardXP(f.rules.Levels[e.Level-1])
			f.rest(&f.Progress)
			f.warp(e.point)
			f.Members[tank] = e.add(point{Z: 1})
			if counter != "solo" {
				f.Members[striker] = e.add(point{Z: 5})
				f.Members[healer] = e.add(point{X: 4})
				f.handoff(striker)
			}
			f.Target = e.ID
			e.Chasing, e.Hits, e.Timer, e.HP = true, 1, 0, e.MaxHP/5
			e.Threat[tank] = 100
			f.advanceFoe(i, .05)
			marked := f.Leader
			center := f.anchor()
			c := f.court.Collar
			if e.Cast != c.Trigger || (point{e.AOEX, e.AOEZ}) != center || f.frame(false).Enemies[i].CastWarning == "" {
				t.Fatal("missing lead frost mark", e.fieldCast, center)
			}
			if counter == "dodge" {
				f.Members[marked].X += 3
			}
			if counter != "solo" {
				f.handoff(tank)
			}
			before := f.strikeAmount(e, 0, 100, "attack", false)
			f.Shield = 5
			f.advanceFoe(i, e.Remaining)
			if counter == "dodge" {
				if liveBlast(e) {
					t.Fatal("collar after dodge")
				}
				return
			}
			if !f.thorns(e) || (point{e.AOEX, e.AOEZ}) != center || f.frame(false).Enemies[i].CastWarning != c.Warning || f.strikeAmount(e, 0, 100, "attack", false) >= before {
				t.Fatal("missing shield or shifted ring", e.fieldCast, center)
			}
			if counter == "solo" {
				f = reloadOrders(t, f)
				e = &f.Foes[i]
				if !f.thorns(e) || f.frame(false).Enemies[i].CastWarning != c.Warning {
					t.Fatal("lost collar across save")
				}
			}
			switch counter {
			case "interrupt":
				f.resolveCast("interrupt", e)
			case "wait":
				f.Shield = 0
				hp := f.Progress.HP[marked]
				hits := f.impactWindow(marked, 0, 4, nil, 0)
				f.advanceFoe(i, e.Remaining)
				if got := hp - f.Progress.HP[marked]; got <= 0 || got != hits.total {
					t.Fatal("wrong collar forecast", got, hits.total)
				}
			default:
				f.Members[marked].X += 3
				f.advanceFoe(i, .05)
			}
			if liveBlast(e) || f.strikeAmount(e, 0, 100, "attack", false) < before || strings.Contains(f.Progress.Message, c.Warning) {
				t.Fatal("lingering collar", e.fieldCast, f.Progress.Message)
			}
		})
	}
}
