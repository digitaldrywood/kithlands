package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const fieldShared = "../../../shared"

func fresh(t *testing.T) *fieldSession {
	t.Helper()
	f, err := testGame(t).newField(fieldShared, "")
	if err != nil {
		t.Fatal(err)
	}
	f.step(fieldCommand{}, time.Unix(1, 0))
	return f
}

const fieldPulse = 100 * time.Millisecond

func pulse(f *fieldSession, c fieldCommand) fieldFrame {
	return f.step(c, f.last.Add(fieldPulse))
}
func waitFor(t *testing.T, f *fieldSession, ok func() bool) {
	t.Helper()
	for range 300 {
		if ok() {
			return
		}
		pulse(f, fieldCommand{})
	}
	t.Fatalf("timed out at %v, target %q, hp %v, message %q", f.anchor(), f.Target, f.Progress.HP, f.Progress.Message)
}
func use(t *testing.T, f *fieldSession, id string) {
	t.Helper()
	pulse(f, fieldCommand{Action: "use:" + id})
	waitFor(t, f, func() bool { return f.pending == "" })
}

func TestFieldAdventure(t *testing.T) {
	f := fresh(t)
	guaranteeCoins(f, f.Foes[0].Kind)
	at := f.Foes[0].point
	pulse(f, fieldCommand{})
	if at == f.Foes[0].point {
		t.Fatal("patrol did not move")
	}
	use(t, f, "plot")
	use(t, f, "mint")
	pulse(f, fieldCommand{Go: true, point: point{6, 0}})
	waitFor(t, f, func() bool { return f.Foes[0].Chasing })
	if f.Target != f.Foes[0].ID {
		t.Fatal("must automatically select aggro", f.Target)
	}
	waitFor(t, f, func() bool { return f.Foes[0].HP < f.Foes[0].MaxHP })
	pulse(f, fieldCommand{Action: "slash"})
	if f.Cooldowns["slash"] <= 0 || f.Mana[0] >= 100 {
		t.Fatal("no cost")
	}
	mana := f.Mana[0]
	pulse(f, fieldCommand{Action: "slash"})
	if f.Mana[0] < mana {
		t.Fatal("cast through cooldown")
	}
	waitFor(t, f, func() bool { return f.Progress.Wins == 1 })
	if len(f.Drops) != 1 || f.Gold != 0 {
		t.Fatal("expected unclaimed loot")
	}
	id := f.Drops[0].ID
	pulse(f, fieldCommand{Action: "approach-loot:" + id})
	waitFor(t, f, func() bool { return f.inReach(f.Drops[0].point) })
	pulse(f, fieldCommand{Action: "loot:" + id + ":all"})
	if f.Foes[0].Respawn <= 0 || f.Gold <= 0 || f.Progress.XP <= 0 {
		t.Fatal(f.Foes[0])
	}
	use(t, f, "recruit")
	f.unlock("rook")
	use(t, f, "plot")
	use(t, f, "bench")
	if f.Progress.Weave != 0 || len(f.events) == 0 || f.events[len(f.events)-1].Kind != "open" {
		t.Fatal("opening bench should only offer recipes")
	}
	pulse(f, fieldCommand{Action: "make:coat"})
	if f.Progress.Size != 2 || f.Progress.Weave != 1 {
		t.Fatal(f.Progress)
	}
	for range 600 {
		pulse(f, fieldCommand{})
	}
	if f.Foes[0].HP <= 0 || f.Foes[0].Chasing {
		t.Fatal("respawn", f.Foes[0])
	}
}

func TestFieldSelectionAndClock(t *testing.T) {
	f := fresh(t)
	id := f.Foes[0].ID
	if got := pulse(f, fieldCommand{Target: "next"}).Target; got != id {
		t.Fatal(got)
	}
	before := f.anchor()
	f.step(fieldCommand{DX: 1, DZ: 1}, f.last.Add(24*time.Hour))
	if d := before.dist(f.anchor()); d > 1.841 || d == 0 {
		t.Fatal("idle catchup or speed", d)
	}
	f.step(fieldCommand{DX: 1}, f.last)
	if f.anchor().dist(before) > 1.841 {
		t.Fatal("client clock authority")
	}
	pulse(f, fieldCommand{Target: "clear"})
	if f.Target != "" {
		t.Fatal(f.Target)
	}
	f.Progress.XP = f.rules.Levels[2]
	f.Foes[0].point = f.anchor().add(point{1, 0})
	f.Foes[0].Hits = 1
	f.Foes[0].Chasing = true
	pulse(f, fieldCommand{Target: id})
	if f.Foes[0].Remaining <= 0 {
		t.Fatal("no telegraph")
	}
	pulse(f, fieldCommand{Action: "interrupt"})
	if f.Foes[0].Remaining > 0 || f.Foes[0].Stun <= 0 {
		t.Fatal("no interruption")
	}
	pulse(f, fieldCommand{Action: "guard"})
	if f.Shield <= 0 {
		t.Fatal("no shield")
	}
}

func TestFieldLeashAndDefeat(t *testing.T) {
	f := fresh(t)
	f.Foes[0].Chasing = true
	f.Foes[0].point = point{7, 0}
	pulse(f, fieldCommand{})
	if !f.Foes[0].Returning {
		t.Fatal("no leash")
	}
	f.Foes[0].Returning = false
	f.Foes[0].Chasing = true
	f.Foes[0].point = f.anchor()
	f.Progress.HP[0] = 1
	pulse(f, fieldCommand{})
	if f.Progress.HP[0] <= 1 || f.Foes[0].Chasing || f.anchor() != f.rules.Spawn {
		t.Fatal("no recovery")
	}
}

func TestFieldSaves(t *testing.T) {
	g := testGame(t)
	path := filepath.Join(t.TempDir(), "expedition.json")
	original := state{Version: 1, Size: 2, Wins: 1, Battles: 1, HP: [3]int{0, 10, 0}, Weapon: 1, XP: 12}
	if err := persist(path, original); err != nil {
		t.Fatal(err)
	}
	f, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Progress.XP != 12 || f.Leader != 1 || f.Progress.Size != 2 {
		t.Fatal(f.Progress)
	}
	f.step(fieldCommand{Action: "guard"}, time.Unix(1, 0))
	pulse(f, fieldCommand{DX: 1})
	if err = f.save(path); err != nil {
		t.Fatal(err)
	}
	b, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if b.Foes[0] != f.Foes[0] || b.Progress != f.Progress || f.Members != b.Members {
		t.Fatal("save mismatch")
	}
	if err = os.WriteFile(path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = g.newField(fieldShared, path); err == nil {
		t.Fatal("corrupt save accepted")
	}
}

func TestFieldHTTP(t *testing.T) {
	h, err := testGame(t).fieldHandler(fieldShared, filepath.Join(t.TempDir(), "session.json"))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/step", strings.NewReader(`{"init":true,"action":"use:plot","dt":30,"xp":10000}`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	var frame fieldFrame
	if err = json.Unmarshal(w.Body.Bytes(), &frame); err != nil {
		t.Fatal(err)
	}
	if len(frame.World) == 0 || len(frame.Party) != 1 || !frame.Planted || frame.XP != 0 || frame.Events == nil || frame.Enemies[0].X == 0 {
		t.Fatal("wire contract mismatch")
	}
}

func TestRemoteQuestAction(t *testing.T) {
	h, err := testGame(t).fieldHandler(fieldShared, filepath.Join(t.TempDir(), "session.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"use:warden", "use:mill_span", "use:brine_watch", "use:ash_key", "use:amber_arch", "use:legacy_alden_3", "use:aid_alden_0", "use:cf00", "story:work:alden:hall:go"} {
		req := httptest.NewRequest(http.MethodPost, "/step", strings.NewReader(`{"action":"`+action+`"}`))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		var frame fieldFrame
		if err := json.Unmarshal(w.Body.Bytes(), &frame); err != nil {
			t.Fatal(err)
		}
		if len(frame.Path) != 0 || frame.Council != nil || frame.Message != "Move closer to interact." {
			t.Fatal(action, frame.Path, frame.Message)
		}
	}
}

func TestRemoteQuestChests(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("hermit").point)
	if !f.questAction("quest:accept:cache") {
		t.Fatal("missing watch chest offer")
	}
	for _, id := range []string{"abbey", "cache", "altar", "crown", "strongbox", "reliquary"} {
		site := f.place(id)
		action := "use:" + id
		f.warp(site.point.add(point{X: 2.5}))
		if !f.remoteQuestAction(action) {
			t.Fatal("remote quest chest allowed", id)
		}
		f.useSite(id)
		if f.pending != "" || len(f.path) != 0 {
			t.Fatal("remote quest chest started travel", id)
		}
		f.warp(site.point)
		if f.remoteQuestAction(action) {
			t.Fatal("local quest chest blocked", id)
		}
		f.useSite(id)
		if f.pending != id || len(f.path) != 0 {
			t.Fatal("local quest chest requires movement", id)
		}
	}
}

func TestTrailSearchReach(t *testing.T) {
	f := fresh(t)
	f.Visiting = "vara"
	site := f.place(f.story(f.Visiting).stepID(councilVisit))
	f.warp(site.point.add(point{0, -3}))
	if !site.storyHost() || !f.near(site) {
		t.Fatal("speaker should be in conversation range")
	}
	f.Hunting = map[string]int{rarePrefix + f.Visiting: 1}
	if f.near(site) || !f.remoteQuestAction("use:"+site.ID) {
		t.Fatal("search should require a close approach")
	}
	f.warp(site.point.add(point{0, -1.8}))
	if !f.near(site) || f.remoteQuestAction("use:"+site.ID) {
		t.Fatal("search unavailable at the trail")
	}
}

func TestQuestSiteReach(t *testing.T) {
	f := fresh(t)
	for _, site := range f.world.Sites {
		switch site.Kind {
		case "legacy", "aid", "frontier", "detour", "detour_work", "story", "wild", "secret", "npc", "sigil", "dial", "dungeon":
			action := "use:" + site.ID
			distance := 2.5
			if site.ID == steward {
				f.warp(site.point.add(point{X: distance}))
				if f.remoteQuestAction(action) {
					t.Fatal("cannot release the wheel at the platform edge")
				}
				distance = 2.51
			} else if site.Kind == "npc" || site.storyHost() {
				distance = 3.6
			}
			f.warp(site.point.add(point{distance, 0}))
			if !f.remoteQuestAction(action) {
				t.Fatalf("remote interaction at %s", site.ID)
			}
			f.warp(site.point)
			if f.remoteQuestAction(action) || len(f.siteRoute(site)) != 0 {
				t.Fatalf("local interaction requires movement at %s", site.ID)
			}
		}
	}
}

func TestFieldEngageOrder(t *testing.T) {
	f := fresh(t)
	id := f.Foes[0].ID
	start := f.anchor()
	pulse(f, fieldCommand{Target: id})
	if f.anchor() != start || f.Foes[0].Chasing {
		t.Fatal("selection started combat")
	}
	pulse(f, fieldCommand{Action: "engage:" + id})
	if f.anchor() == start || f.Target != id {
		t.Fatal("attack order failed")
	}
	pulse(f, fieldCommand{DX: -1})
	if f.engaging != "" || len(f.path) > 0 {
		t.Fatal("manual movement must override attack order")
	}
	pulse(f, fieldCommand{Action: "engage:" + id})
	waitFor(t, f, func() bool { return f.Foes[0].HP < f.Foes[0].MaxHP })
}

func TestFieldSkillGuidance(t *testing.T) {
	f := fresh(t)
	v := f.frame(false)
	if v.Skills[2].Role != "DPS" || !v.Skills[2].Locked || v.Skills[2].Reason == "" || v.Skills[8].ShortName == "" {
		t.Fatal(v.Skills)
	}
	f.Mana[0] = 0
	v = f.frame(false)
	if !v.Skills[0].Locked || !v.Skills[8].Locked || v.Skills[7].Locked {
		t.Fatal("mana or retreat check")
	}
}

func TestRestRegroupsFallenCompanions(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	tested := 0
	for _, site := range f.world.Sites {
		if site.Kind != "rest" {
			continue
		}
		f.warp(site.point)
		down := (f.Leader + 1) % f.Progress.Size
		f.Members[down] = f.place("plot").point
		if f.Members[down].dist(site.point) < 6 {
			f.Members[down] = f.place("smith").point
		}
		f.Progress.HP[down] = 0
		f.Mana[down] = 0
		use(t, f, site.ID)
		if f.Progress.HP[down] != f.member(f.Progress, down).MaxHP || f.Mana[down] != 100 {
			t.Fatal(site.ID, "did not restore companion", f.Progress.Message)
		}
		pulse(f, fieldCommand{Leader: &down})
		if f.Leader != down || !f.near(site) {
			t.Fatal(site.ID, "control returned to the battlefield", f.anchor(), site.point)
		}
		tested++
	}
	if tested == 0 {
		t.Fatal("missing rest sites")
	}
}

func TestFieldRestCannotFarm(t *testing.T) {
	f := fresh(t)
	use(t, f, "plot")
	use(t, f, "mint")
	for range 3 {
		use(t, f, "camp")
		use(t, f, "mint")
	}
	if f.Progress.Herbs != 1 || f.Progress.Growth == ripe {
		t.Fatal("rest farm loop")
	}
	f.Elapsed += 30
	use(t, f, "mint")
	if f.Progress.Herbs != 2 || f.Progress.Growth != ripe {
		t.Fatal("failed to regrow")
	}
}

func TestFieldEngageRootedTarget(t *testing.T) {
	f := fresh(t)
	e := &f.Foes[0]
	f.warp(e.add(point{-3.6, 0}))
	e.Bind = 5
	before := e.HP
	pulse(f, fieldCommand{Action: "engage:" + e.ID})
	if !e.Chasing || f.engaging != e.ID || len(f.path) == 0 {
		t.Fatalf("approach cancelled on detection at %.2fm, chasing %t", e.dist(f.anchor()), e.Chasing)
	}
	for range 12 {
		pulse(f, fieldCommand{})
		if e.HP < before {
			break
		}
	}
	if e.HP >= before || e.Bind <= 0 || e.dist(f.anchor()) >= f.attackReach(f.Leader) {
		t.Fatalf("stalled before reaching rooted target at %.2fm", e.dist(f.anchor()))
	}
}

func TestFieldEngageInterruptedByPatrol(t *testing.T) {
	f := fresh(t)
	e := &f.Foes[0]
	f.warp(e.add(point{-3.6, 0}))
	other := &f.Foes[1]
	other.point = f.anchor().add(point{1, 0})
	pulse(f, fieldCommand{Action: "engage:" + e.ID})
	if !other.Chasing || f.engaging != "" || len(f.path) != 0 {
		t.Fatal("different patrol should interrupt approach")
	}
}

func TestExplorationTrail(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, "")
	if err != nil {
		t.Fatal(err)
	}
	if v := pulse(f, fieldCommand{Init: true}); !v.Creating || v.SurveyRev != 0 || len(f.Surveyed) != 0 {
		t.Fatal("creator revealed camp")
	}
	v := pulse(f, fieldCommand{Action: "create:alden:cleave"})
	if v.Creating || v.SurveyRev != 1 || len(v.Surveyed) != 1 || v.Surveyed[0][0] >= 0 {
		t.Fatal("expected only founder's starting cell")
	}
	path := filepath.Join(t.TempDir(), "company.json")
	if err = f.save(path); err != nil {
		t.Fatal(err)
	}
	restored, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(restored.Surveyed, v.Surveyed) {
		t.Fatal("missing trail on reload")
	}
	restored.warp(point{-.1, -4.1})
	var frame fieldFrame
	restored.chartPosition(&frame, 1)
	if frame.SurveyRev != 2 || !slices.Equal(frame.Surveyed, []mapCell{{-1, -2}}) {
		t.Fatalf("unexpected delta %v", frame.Surveyed)
	}
	restored.warp(point{350, 22})
	restored.chartPosition(&frame, 1)
	if frame.SurveyRev != 3 || !slices.Equal(frame.Surveyed, []mapCell{{-1, -2}, {87, 5}}) {
		t.Fatalf("missed response or exposed skipped terrain %v", frame.Surveyed)
	}
	restored.warp(point{-3, -7})
	restored.chartPosition(&frame, 3)
	if frame.SurveyRev != 3 || len(frame.Surveyed) != 0 {
		t.Fatal("resent cells on revisit")
	}
	for _, ack := range []int{-1, 0, 4} {
		restored.chartPosition(&frame, ack)
		if !slices.Equal(frame.Surveyed, restored.Surveyed) {
			t.Fatal("invalid cursor failed to resync")
		}
	}
	first := pulse(f, fieldCommand{Init: true, SurveyRev: 1})
	if first.SurveyRev != 1 || !slices.Equal(first.Surveyed, v.Surveyed) {
		t.Fatal("init missing full survey or leaked another session")
	}
	old := fresh(t)
	old.Surveyed = nil
	if err = old.save(path); err != nil {
		t.Fatal(err)
	}
	migrated, err := old.game.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if len(pulse(migrated, fieldCommand{Init: true}).Surveyed) != 1 {
		t.Fatal("old save did not start at current position")
	}
}
