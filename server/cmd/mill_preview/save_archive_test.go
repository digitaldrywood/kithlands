package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// Opt in with a folder containing copies of previously playable expeditions.
// The migration and second load only touch the test's disposable copy.
func TestSaveArchive(t *testing.T) {
	root := os.Getenv("KITHLANDS_SAVE_ARCHIVE")
	if root == "" {
		t.Skip("set KITHLANDS_SAVE_ARCHIVE to a directory of expedition JSON files")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	g := testGame(t)
	tmp := filepath.Join(t.TempDir(), "journey.json")
	n := 0
	var counts archiveActivity
	questLevels := make(map[string]int)
	for _, entry := range entries {
		if !entry.Type().IsRegular() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		name := entry.Name()
		n++
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(tmp, data, 0600); err != nil {
			t.Fatal(err)
		}
		a, err := g.newField(fieldShared, tmp)
		if err != nil {
			t.Errorf("%s: load: %v", name, err)
			continue
		}
		if err = a.save(tmp); err != nil {
			t.Fatal(err)
		}
		b, err := g.newField(fieldShared, tmp)
		if err != nil {
			t.Errorf("%s: reload: %v", name, err)
			continue
		}
		if delta := archiveDelta(a, b); delta != "" {
			t.Errorf("%s: migration changed %s", name, delta)
			continue
		}
		counts.play(b)
		if err = b.save(tmp); err != nil {
			t.Fatal(err)
		}
		resumed, err := g.newField(fieldShared, tmp)
		if err != nil {
			t.Errorf("%s: after play: %v", name, err)
			continue
		}
		if delta := archiveDelta(b, resumed); delta != "" {
			t.Errorf("%s: after play changed %s", name, delta)
			continue
		}
		view := resumed.step(fieldCommand{Init: true}, time.Unix(1, 0))
		if _, err := json.Marshal(view); err != nil || len(view.Party) != resumed.Progress.Size || view.Creating {
			t.Errorf("%s: broken resume frame: %v", name, err)
			continue
		}
		for _, q := range view.Quests {
			if previous, seen := questLevels[q.ID]; q.Level < 1 || q.Level > len(resumed.rules.Levels) || seen && previous != q.Level {
				t.Fatalf("%s: quest %s at hero level %d has level %d, previous level %d", name, q.ID, resumed.activeLevel(), q.Level, previous)
			}
			questLevels[q.ID] = q.Level
		}
		counts.Resumed++
		if n%100 == 0 {
			t.Logf("Checked %d, %+v", n, counts)
		}
	}
	if n == 0 {
		t.Fatal("no save files")
	}
	t.Logf("Checked %d historical saves and %d fixed quest levels, %+v", n, len(questLevels), counts)
}

func archiveDelta(a, b *fieldSession) string {
	switch {
	case a.Seed != b.Seed || a.Elapsed != b.Elapsed || a.Members != b.Members || a.Lineup != b.Lineup || a.Leader != b.Leader || a.Formation != b.Formation:
		return "company or position"
	case a.Founder != b.Founder || a.FounderLook != b.FounderLook || a.FounderName != b.FounderName || !maps.Equal(a.Unlocked, b.Unlocked) || !maps.Equal(a.Styles, b.Styles) || !maps.Equal(a.ClassChoices, b.ClassChoices):
		return "hero identity"
	case a.Gold != b.Gold || a.Progress != b.Progress || !maps.Equal(a.Masteries, b.Masteries) || !maps.Equal(a.Trades, b.Trades):
		return "progression"
	case !maps.Equal(a.Marks, b.Marks) || !maps.Equal(a.Chapters, b.Chapters) || !reflect.DeepEqual(a.Lock, b.Lock) || !reflect.DeepEqual(a.Replay, b.Replay) || a.Replays != b.Replays:
		return "quests"
	case a.Mana != b.Mana || a.Support != b.Support || a.Casting != b.Casting || a.CastID != b.CastID || !maps.Equal(a.Cooldowns, b.Cooldowns) || !reflect.DeepEqual(a.Profiles, b.Profiles) || !maps.Equal(a.Doctrine, b.Doctrine):
		return "combat"
	case a.ReturningGrace != b.ReturningGrace || !reflect.DeepEqual(a.Afterlife, b.Afterlife):
		return "graveyard recovery"
	case a.AutoLoot != b.AutoLoot || a.RouteLoot != b.RouteLoot || a.LootSerial != b.LootSerial || !slices.EqualFunc(a.Drops, b.Drops, func(x, y lootPile) bool {
		return reflect.DeepEqual(x, y)
	}):
		return "loot"
	case a.Serial != b.Serial || !slices.Equal(a.Vault, b.Vault) || !maps.Equal(a.BagTiers, b.BagTiers) || !maps.Equal(a.Shelves, b.Shelves) || !maps.Equal(a.PackFilters, b.PackFilters) || a.BagOrder != b.BagOrder:
		return "bags or vault"
	case !slices.Equal(a.Equipment, b.Equipment) || !maps.Equal(a.Goods, b.Goods) || !maps.Equal(a.Beds, b.Beds) || !maps.Equal(a.Prepared, b.Prepared):
		return "equipment or goods"
	}
	return ""
}

type archiveActivity struct {
	Resumed, Solo, Trios, Contracts, Voyages, Combat, Moved, Skills, Guided int
}

func (a *archiveActivity) play(f *fieldSession) {
	if f.soloID() != "" {
		a.Solo++
	}
	if f.Progress.Size == 3 {
		a.Trios++
	}
	if f.Contract != nil {
		a.Contracts++
	}
	if f.Rescue.Active {
		a.Voyages++
	}
	start := f.anchor()
	v := f.step(fieldCommand{Init: true}, time.Unix(1, 0))
	combat := v.Combat
	for tick := range 20 {
		var action string
		switch {
		case v.Combat:
			combat = true
			if tick%5 == 0 {
				for _, s := range v.Skills {
					if s.Learned && s.Reason == "" && s.ID != "potion" && s.ID != "retreat" {
						action = s.ID
						a.Skills++
						break
					}
				}
			}
		case tick == 0:
			if v.Trial != nil {
				action = v.Trial.Serial + "guide"
			} else if strings.HasPrefix(v.Story.Action, "use:") {
				action = v.Story.Action
			} else {
				for _, q := range v.Quests {
					if !q.Done && strings.HasPrefix(q.Action, "use:") {
						action = q.Action
						break
					}
				}
			}
			if action != "" {
				a.Guided++
			}
		}
		v = pulse(f, fieldCommand{Action: action})
	}
	if combat {
		a.Combat++
	}
	if f.anchor().dist(start) > .1 {
		a.Moved++
	}
}

// The historical archive uses version two. Exercise the original
// turn-based format separately, including saves with a downed front line.
func TestLegacyPartyResumesPlay(t *testing.T) {
	for size := 1; size <= 3; size++ {
		for _, xp := range []int{0, 23, 24, 211, 216, 456} {
			t.Run(fmt.Sprintf("party_%d/xp_%d", size, xp), func(t *testing.T) {
				g := testGame(t)
				g.chooseFounder = true
				old := state{Version: 1, Size: size, Wins: size - 1, Battles: size, XP: xp, Potions: 3, Herbs: 2, Crops: 1, Weapon: 1, Weave: 1, Round: 3, EnemyHP: 1}
				g.rest(&old)
				for i := 0; i < size-1; i++ {
					old.HP[i] = 0
				}
				file := filepath.Join(t.TempDir(), "legacy.json")
				if err := persist(file, old); err != nil {
					t.Fatal(err)
				}
				f, err := g.newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				for _, id := range f.Lineup[:size] {
					m := f.Masteries[id]
					if !m.Trained || m.Training != min(xp, f.rules.Mastery.Thresholds[0]) {
						t.Fatalf("%s missing initial training credit: %+v", id, m)
					}
				}
				if f.Leader != size-1 || f.Progress.HP != old.HP || f.Progress.XP != xp || f.Progress.Weapon != old.Weapon || f.Progress.Weave != old.Weave || f.Progress.Potions != old.Potions || f.Progress.Herbs != old.Herbs || f.Progress.Crops != old.Crops || f.Progress.EnemyHP != 0 || f.level() < old.level() {
					t.Fatal("legacy progression lost")
				}
				c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100}
				c.visit("camp")
				for i := range size {
					if f.Progress.HP[i] != f.member(f.Progress, i).MaxHP {
						t.Fatal("camp did not revive company")
					}
				}
				leader := 0
				c.v = pulse(f, fieldCommand{Leader: &leader})
				bat := f.foe("mill_bat")
				full := killXP(f.activeLevel(), bat.Level, f.rules.Foes[bat.Kind].XP)
				share := [...]int{100, 67, 50}[size-1]
				expected := xp + (full*share+50)/100
				c.turn("engage:mill_bat")
				for i := 0; i < 80 && f.Progress.Wins == old.Wins; i++ {
					if c.v.Combat {
						c.fight()
					} else {
						c.turn("")
					}
				}
				if f.Progress.Wins <= old.Wins || f.Progress.XP != expected {
					c.fail("no progress after migration")
				}
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
				next, err := g.newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				if delta := archiveDelta(f, next); delta != "" || next.XPCredit != f.XPCredit {
					t.Fatal("legacy reload changed", delta)
				}
			})
		}
	}
}

// Exercise one archived company per distinct homeland and saved chapter,
// including old in-progress journeys. Read the header first to avoid replaying
// hundreds of identical first objectives. Only write to a fresh temp folder.
func TestResumeArchivedStories(t *testing.T) {
	root := os.Getenv("KITHLANDS_SAVE_ARCHIVE")
	if root == "" {
		t.Skip("set KITHLANDS_SAVE_ARCHIVE to historical expedition JSON files")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	g := testGame(t)
	g.chooseFounder = true
	seen := map[string]bool{}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		var header struct {
			Home     *homeTeam
			Lineup   [3]string
			Chapters map[string]int `json:"chapters"`
		}
		if err := json.Unmarshal(data, &header); err != nil {
			t.Fatal(err)
		}
		if header.Home == nil {
			continue
		}
		id := header.Lineup[0]
		key := fmt.Sprintf("%s/chapter_%d", id, header.Chapters[id])
		if seen[key] {
			continue
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "story.json")
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			f, err := g.newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			v := f.step(fieldCommand{Init: true}, time.Unix(1, 0))
			if header.Chapters[id] == len(f.story(id).Steps) {
				if f.soloID() != "" || !v.CanSwap || !f.unlocked(id) || !f.completedOrigin(id) {
					t.Fatal("stranded at final chapter")
				}
			} else if f.soloID() != id || v.Story.ID != id {
				t.Fatal("lost active journey", v.Message)
			}
			p := &pilgrimage{campaign: &campaign{t: t, f: f, v: v, low: 100, walkQuests: true}, path: path}
			p.recruit(id)
			p.checkpoint("Archived journey")
			if !p.f.unlocked(id) || !p.f.completedOrigin(id) || p.f.Home != nil || !p.v.CanSwap {
				t.Fatal("failed to return to camp")
			}
			t.Logf("ticks=%d encounters=%d downs=%d", p.ticks, p.encounters, p.downs)
		})
	}
	if len(seen) == 0 {
		t.Fatal("no archived starter stories")
	}
	t.Logf("Replayed %d distinct starter checkpoints", len(seen))
}

// Some saves reached the final step while the previous company was still
// stowed. Recover the party once, preserving subsequent voluntary replays.
func TestCompletedJourneyHandoffOnLoad(t *testing.T) {
	f := fresh(t)
	first := f.Lineup[0]
	const recruit = "rook"
	if v := pulse(f, fieldCommand{Action: "story:" + recruit}); v.Story.ID != recruit {
		t.Fatal("could not start journey", v.Message)
	}
	f.Chapters[recruit] = len(f.story(recruit).Steps)
	g := testGame(t)
	file := filepath.Join(t.TempDir(), "handoff.json")
	reload := func(f *fieldSession) *fieldSession {
		t.Helper()
		if err := f.save(file); err != nil {
			t.Fatal(err)
		}
		next, err := g.newField(fieldShared, file)
		if err != nil {
			t.Fatal(err)
		}
		next.step(fieldCommand{Init: true}, time.Unix(1, 0))
		return next
	}
	home := reload(f)
	if !home.canSwap() || home.Home != nil || !home.unlocked(recruit) || !slices.Contains(home.Lineup[:home.Progress.Size], first) || !slices.Contains(home.Lineup[:home.Progress.Size], recruit) || home.Gold != f.Gold || home.Progress.XP != f.Progress.XP {
		t.Fatal("failed to recover company without duplicate rewards", home.Lineup, home.Progress)
	}
	if delta := archiveDelta(home, reload(home)); delta != "" {
		t.Fatal("handoff changed on reload", delta)
	}
	pulse(home, fieldCommand{Action: "story:" + recruit})
	replay := reload(home)
	if replay.soloID() != recruit || !replay.completedOrigin(recruit) || replay.Chapters[recruit] != 0 {
		t.Fatal("interrupted a valid replay")
	}
}
