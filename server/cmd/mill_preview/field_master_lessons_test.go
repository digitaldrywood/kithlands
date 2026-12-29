package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestEarnedGangplank(t *testing.T) {
	source := os.Getenv("KITHLANDS_CISTERN_SAVES")
	if source == "" {
		t.Skip("requires earned solo and trio Coal Orchard saves")
	}
	dir := trialBandDir(t)
	for _, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(dir, restSaveCopy(t, filepath.Join(source, name, "roof.json")))
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "drill.json"), trialDir: dir}
			save := func(stage string) {
				if dir := os.Getenv("KITHLANDS_DRILL_SAVES"); dir != "" {
					path := filepath.Join(dir, name+"-"+stage+".json")
					if _, err := os.Lstat(path); !os.IsNotExist(err) {
						t.Fatal(path)
					}
					if err := c.f.save(path); err != nil {
						t.Fatal(err)
					}
				}
			}
			id := f.Lineup[f.Leader]
			d, q := f.masterDrill(id)
			if d == nil || d.Class != "cleave" || f.done(q.ID) || !f.done("coal_roof") || len(f.PaidQuests) < 20 {
				t.Fatal("expected an earned Mill Warden")
			}
			start, xp := f.Elapsed, f.Progress.XP
			lesson := f.masteryView(id).Talents.Drill
			if lesson == nil || lesson.Status != "offered" || lesson.ID != q.ID {
				c.fail("lost offer outside Hearthvale")
			}
			if f.Progress.Size == 3 {
				for _, ally := range f.Lineup[1:] {
					if v := f.masterLesson(ally); v == nil || v.Status != "lead" {
						c.fail("no companion lead hint")
					}
				}
			}
			journal := false
			for _, row := range c.v.Quests {
				if row.ID == q.ID {
					journal = true
				}
			}
			if !journal {
				c.fail("no gangplank journal offer outside Hearthvale")
			}
			save("away")
			c.turn("retreat")
			for ticks := 0; ticks < 30 && !c.v.CanSwap; ticks++ {
				c.tick("")
			}
			c.visit("camp")
			if !c.v.CanSwap {
				c.fail("no camp")
			}
			save("offer")
			pilotGangplank(c)
			trialCheckpoint(p, dir)
			save("focused")
			for turn := range 3 {
				v := c.f.masteryView(id).Talents.Stance
				if v == nil || v.Chosen != (turn != 1) || v.Switch == "" || v.Effect != d.Description {
					c.fail("lost style")
				}
				s := c.f.ability(c.f.tacticSkill(d.Skill))
				active := c.f.signatures() && v.Chosen
				if active != v.Active || c.f.masterLesson(id) != nil {
					c.fail("style status disagrees after reload")
				}
				base := c.f.damageThreat(c.f.Leader, 25)
				threat := c.f.strikeThreat(c.f.Leader, 25, d.Skill)
				if active && (s.AOE || s.Name != d.Name || threat != 2*base) || !active && (s.Name == d.Name || threat != base || s.AOE != c.f.signatures()) {
					c.fail("wrong attack after camp selection")
				}
				if turn < 2 {
					c.tick(v.Switch)
					c.tick(v.Switch)
					trialCheckpoint(p, dir)
					if turn == 0 {
						save("original")
					}
				}
			}
			if c.wipes > 0 || !c.f.done(q.ID) || c.f.PaidQuests[q.ID].XP != q.XP {
				c.fail("missing drill or wipe")
			}
			t.Logf("Earned %s %.1fs %dm XP %d to %d low %d%%", name, c.f.Elapsed-start, int(c.walked), xp, c.f.Progress.XP, c.low)
		})
	}
}

func TestMasterLesson(t *testing.T) {
	f := fresh(t)
	f.awardXP(f.rules.Levels[14])
	if f.masterLesson(f.Lineup[0]) != nil {
		t.Fatal("lesson leaked into live game")
	}
	dir := trialBandDir(t)
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(dir, founderCamp(t, g, "alden"))
	if err != nil {
		t.Fatal(err)
	}
	f.changeClass("alden:cleave")
	f.awardXP(f.rules.Levels[14] - 1 - f.Progress.XP)
	if f.masterLesson("alden") != nil {
		t.Fatal("early preview")
	}
	f.awardXP(1)
	check := func(status string) {
		t.Helper()
		v := f.masteryView("alden").Talents
		l := v.Drill
		if v.Stance != nil || l == nil || l.Status != status || l.ID != "single_file_alden" || l.Level != 20 || l.Effect == "" || l.Guide == "" || l.Original != "Crescent" || l.Trainer != f.place("warden").Name {
			t.Fatalf("lesson %s %+v", status, l)
		}
		if out := os.Getenv("KITHLANDS_DRILL_SAVES"); out != "" {
			path := filepath.Join(out, "staged-"+status+".json")
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Fatal(path)
			}
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
		}
	}
	check("locked")
	if f.drillBook(nil) != nil {
		t.Fatal("early invite")
	}
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	check("offered")
	f.warpInFormation(f.place("warden").point)
	_, q := f.masterDrill("alden")
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("drill was not offered")
	}
	check("active")
	f.questItem(q.Event, q.Goal)
	check("ready")
}
