package main

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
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
			p, save := earnedDrillPilot(t, dir, source, name, name)
			c, f := p.campaign, p.f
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
			recallDrillPilot(c)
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

func earnedDrillPilot(t *testing.T, dir, source, party, name string) (*pilgrimage, func(string)) {
	t.Helper()
	return earnedDrillFrom(t, dir, filepath.Join(source, party, "roof.json"), name)
}

func earnedDrillFrom(t *testing.T, dir, path, name string) (*pilgrimage, func(string)) {
	t.Helper()
	return earnedDrillWithGame(t, testGame(t), dir, path, name)
}

func earnedDrillWithGame(t *testing.T, g *game, dir, path, name string) (*pilgrimage, func(string)) {
	t.Helper()
	g.chooseFounder = true
	f, err := g.newField(dir, restSaveCopy(t, path))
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
	return p, save
}

func recallDrillPilot(c *campaign) {
	c.t.Helper()
	c.turn("retreat")
	for ticks := 0; ticks < 30 && !c.v.CanSwap; ticks++ {
		c.tick("")
	}
	c.visit("camp")
	if !c.v.CanSwap {
		c.fail("no camp")
	}
}

func TestEarnedStoneTwins(t *testing.T) {
	earnedRookDrill(t, "twins", "ward", "seam", runTwins)
}

func earnedRookDrill(t *testing.T, name, class, style string, pilot func(*campaign, func(string))) {
	t.Helper()
	source := os.Getenv("KITHLANDS_CISTERN_SAVES")
	if source == "" {
		t.Skip("requires earned trio Coal Orchard save")
	}
	dir := trialBandDir(t)
	for _, variant := range []string{"solo", "trio"} {
		t.Run(variant, func(t *testing.T) {
			p, save := earnedDrillPilot(t, dir, source, "trio", name+"-"+variant)
			c, f := p.campaign, p.f
			if f.Lineup != [3]string{"alden", "rook", "mira"} || f.heroLevel("rook") != 20 || !f.done("coal_roof") || len(f.PaidQuests) < 20 {
				t.Fatal("expected an earned trio")
			}
			recallDrillPilot(c)
			if variant == "solo" {
				c.turn("class:mira:cleave")
				c.turn("class:rook:" + class)
			} else {
				c.turn("class:rook:" + class)
				c.turn("class:alden:chain")
				c.turn("swap:alden")
				c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: "rook", Switch: "auto"}})
			}
			c.visit("camp")
			d, q := f.masterDrill("rook")
			if d == nil || d.Class != class || f.done(q.ID) || f.Lineup[f.Leader] != "rook" || variant == "solo" && f.Progress.Size != 1 || variant == "trio" && (!f.signatures() || !f.allAutomatic()) {
				t.Fatalf("formation %s %+v size %d class %s leader %d auto %t", variant, f.Lineup, f.Progress.Size, f.hero("rook").ClassID, f.Leader, f.allAutomatic())
			}
			trialCheckpoint(p, dir)
			start, xp := c.f.Elapsed, c.f.Progress.XP
			save("offer")
			pilot(c, save)
			trialCheckpoint(p, dir)
			save(style)
			var amounts [3]int
			for i := range 3 {
				v := c.f.masteryView("rook").Talents.Stance
				active := i != 1 && variant == "trio"
				if v == nil || v.Chosen != (i != 1) || v.Switch == "" || v.Active != active || v.Effect != d.Description {
					c.fail("wrong stance selection")
				}
				skill := c.f.ability(c.f.tacticSkill(d.Skill))
				power := 8 + c.f.power()
				if class == "leech" && c.f.signatures() {
					power = c.f.eclipsePower()
				}
				amounts[i], _ = c.f.projectAttack(c.f.Leader, &c.f.Foes[0], power, d.Skill)
				if (skill.Name == d.Name) != active || active && skill.AOE {
					c.fail("incorrect stance effect")
				}
				if i < 2 {
					c.tick(v.Switch)
					c.tick(v.Switch)
					trialCheckpoint(p, dir)
					if i == 0 {
						save("original")
					}
				}
			}
			if c.wipes > 0 || !c.f.done(q.ID) || c.f.PaidQuests[q.ID].XP != q.XP {
				c.fail("unearned drill")
			}
			expected := amounts[1]
			if variant == "trio" {
				expected = (expected*75 + 50) / 100
			}
			if expected <= 0 || amounts[0] != expected || amounts[2] != expected {
				c.fail("wrong damage after reload")
			}
			t.Logf("Earned %s %s %.1fs XP %d to %d low %d%%", name, variant, c.f.Elapsed-start, xp, c.f.Progress.XP, c.low)
		})
	}
}

func TestEarnedAsh(t *testing.T) {
	src := os.Getenv("KITHLANDS_CISTERN_SAVES")
	if src == "" {
		t.Skip("requires earned trio Coal Orchard save")
	}
	earnedStrikerDrill(t, filepath.Join(src, "trio", "roof.json"), "rook", "flame", runAsh)
}

func TestEarnedScouts(t *testing.T) {
	src := os.Getenv("KITHLANDS_IRONBOUND_HAVEN")
	if src == "" {
		t.Skip("requires iron-haven.json from TestEarnedIronboundShelf")
	}
	earnedStrikerDrill(t, src, "kest", "chain", runScouts)
}

func TestEarnedSong(t *testing.T) {
	src := os.Getenv("KITHLANDS_SKALD_HAVEN")
	if src == "" {
		t.Skip("requires skald-haven.json from TestEarnedSkaldRecruit")
	}
	earnedStrikerDrill(t, src, "fenn", "song", runSong)
}

func TestEarnedSkate(t *testing.T) {
	src := os.Getenv("KITHLANDS_IRONBOUND_HAVEN")
	if src == "" {
		t.Skip("requires iron-haven.json from TestEarnedIronboundShelf")
	}
	earnedStrikerDrill(t, src, "kest", "frost", runSkate)
}

func earnedStrikerDrill(t *testing.T, src, hero, class string, pilot func(*campaign, func(string))) {
	t.Helper()
	dir := trialBandDir(t)
	for _, variant := range []string{"solo", "trio"} {
		t.Run(variant, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, src, class+"-"+variant)
			c := p.campaign
			if !c.f.done("coal_roof") || !c.f.completedOrigin(hero) || c.f.heroLevel(hero) != 20 {
				c.fail("expected earned " + hero)
			}
			recallDrillPilot(c)
			if c.f.hero(hero).ClassID != class {
				c.turn("class:" + hero + ":" + class)
			}
			if variant == "solo" {
				c.turn("class:mira:chain")
				c.turn("class:alden:chain")
				c.turn("swap:" + hero)
			} else {
				i := c.f.roleIndex(striker)
				c.input(fieldCommand{Leader: &i})
				c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: hero, Switch: "auto"}})
			}
			c.visit("camp")
			trialCheckpoint(p, dir)
			d, q := c.f.masterDrill(hero)
			if d == nil || d.Class != class || c.f.Lineup[c.f.Leader] != hero || variant == "solo" && c.f.Progress.Size != 1 || variant == "trio" && (!c.f.signatures() || !c.f.allAutomatic()) {
				c.fail("formation")
			}
			if v := c.f.masterLesson(hero); v == nil || v.Status != "offered" || v.ID != q.ID {
				c.fail("no lesson offer")
			}
			c.provisioned = true
			start := c.f.Elapsed
			save("offer")
			pilot(c, save)
			trialCheckpoint(p, dir)
			save("stance")
			var amounts [3]int
			for n := range 3 {
				f := c.f
				v := f.masteryView(hero).Talents.Stance
				active := variant == "trio" && n != 1
				if v == nil || v.Chosen != (n != 1) || v.Active != active || v.Switch == "" || v.Effect != d.Description {
					c.fail("invalid selection")
				}
				skill := f.trainedSkill(f.ability(f.tacticSkill(d.Skill)))
				reach := f.tacticSkill(d.Skill).Range
				if class == "frost" {
					reach = f.attackReach(f.Leader)
					duration := f.rules.Traits["frost"].Seconds + f.talent(f.Leader, "freeze")
					if active {
						duration += .8
					}
					if f.freezeDuration(f.Leader, false) != duration {
						c.fail("lost freeze duration")
					}
				} else if class == "song" && variant == "trio" {
					probe := *f
					probe.Cooldowns = maps.Clone(f.Cooldowns)
					probe.quicken(f.Leader, 0)
					left, bonus := probe.roadBeat()
					if active && (left != 7 || bonus != .3 || probe.Haste != 0) || !active && (left != 0 || probe.Haste != 3) {
						c.fail("wrong party haste")
					}

				} else if active {
					reach = d.Range
				}
				if skill.Range != reach || skill.Owner != f.Leader || (skill.Name == d.Name) != active || skill.AOE != (variant == "trio" && (class == "chain" && !active || class == "song")) {
					t.Fatalf("wrong attack %s reach %g aoe %t", skill.Name, skill.Range, skill.AOE)
				}
				amounts[n], _ = f.projectAttack(f.Leader, &f.Foes[0], f.sparkPower(f.Leader, 20), d.Skill)
				if n < 2 {
					c.tick(v.Switch)
					trialCheckpoint(p, dir)
					if n == 0 {
						save("original")
					}
				}
			}
			want := amounts[1]
			if variant == "trio" && class == "flame" {
				want = (want*120 + 50) / 100
			} else if variant == "trio" && class == "frost" {
				want = (want*80 + 50) / 100
			}
			if want <= 0 || amounts[0] != want || amounts[2] != want {
				t.Fatalf("wrong damage %v", amounts)
			}
			if c.wipes != 0 || !c.f.done(q.ID) || c.f.PaidQuests[q.ID].XP != q.XP {
				c.fail("drill not earned")
			}
			t.Logf("Earned %s %s %.1fs low %d%%", class, variant, c.f.Elapsed-start, c.low)
		})
	}
}

func drillSpellCue(c *campaign, target string) bool {
	c.t.Helper()
	for _, skill := range c.v.Skills {
		if !skill.Counter {
			continue
		}
		if skill.ID != "spark" {
			c.fail("wrong ranged counter " + skill.ID)
		}
		for _, foe := range c.v.Enemies {
			if foe.ID == target && strings.Contains(foe.DrillHint, skill.Name) {
				return true
			}
		}
		c.fail("missing cast cue")
	}
	return false
}
