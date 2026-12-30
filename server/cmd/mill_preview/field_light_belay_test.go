package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func saveRig(p *pilgrimage, stage string) {
	if dest := os.Getenv("KITHLANDS_RIG_PROOF"); dest != "" && p.continuous {
		file := filepath.Join(dest, fmt.Sprintf("%d-%s.json", p.f.Progress.Size, stage))
		if _, err := os.Lstat(file); !os.IsNotExist(err) {
			p.t.Fatal(file)
		}
		if err := p.f.save(file); err != nil {
			p.t.Fatal(err)
		}
	}
}

func pilotRigGuard(p *pilgrimage, i, n int, site string, l *spareLine) {
	c := p.campaign
	saveRig(p, l.Guard)
	start, kills, wipes := c.f.Elapsed, c.kills, c.wipes
	card := c.f.pierCard(c.f.place(site))
	if card == nil || card.Clue != l.Warning || len(card.Replies) != 1 {
		c.fail("unguarded manual pickup")
	}
	c.visit(site)
	if c.f.rigGuard(i, n) != nil {
		c.turn("engage:" + l.Guard)
		for k := 0; k < 220 && c.f.rigGuard(i, n) != nil && c.wipes == wipes; k++ {
			if c.v.Combat {
				c.haulTurn()
			} else {
				c.tick("")
			}
		}
	}
	if c.f.rigGuard(i, n) != nil || c.wipes != wipes || c.kills <= kills {
		c.fail("failed to clear " + l.Guard)
	}
	c.t.Logf("Dry guard %s approach and fight %.1fs, kills=%d", l.Guard, c.f.Elapsed-start, c.kills-kills)
}

func pilotBelay(p *pilgrimage, dir string, q questDef, l *spareLine) {
	c := p.campaign
	before := c.f.progress(q)
	start, kills := c.f.Elapsed, c.kills
	side := c.f.Marks[belayFirst]
	for i := c.f.belayMark(belayPhase); i < len(l.Stages); i++ {
		s := l.Stages[i]
		mintGuide(p, q.ID, s.Site, true)
		if c.v.ShoalBelay == nil || c.v.ShoalBelay.Side != side || c.v.ShoalBelay.Phase != i {
			c.fail("wrong belay marker")
		}
		press := func(n int, k int) { pierChoice(c, l.Stages[n].Site, fmt.Sprintf(":belay:%d:%d", n, k)) }
		if !p.continuous {
			press(i, 1-s.Correct)
			if c.f.progress(q) != before || c.f.Marks[belayPhase] != max(0, i-1) {
				c.fail("incorrect slip")
			}
			if i == 1 {
				trialCheckpoint(p, dir)
			}
			if i > 0 {
				press(i-1, l.Stages[i-1].Correct)
			}
		}
		c.visit(s.Site)
		saveRig(p, fmt.Sprintf("post%d", i))
		press(i, s.Correct)
		if i < 2 && c.f.progress(q) != before {
			c.fail("early completion")
		}
	}
	if c.f.progress(q) != before+1 || c.v.ShoalBelay != nil || c.f.Marks[belayPhase] != 0 {
		c.fail("missing load")
	}
	c.t.Logf("Belay %s side=%d %.1fs kills=%d", q.ID, side, c.f.Elapsed-start, c.kills-kills)
}

func TestLightBelay(t *testing.T) {
	dir := trialBandDir(t)
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	c := &campaign{t: t, f: f, walkQuests: true, dodgeWarnings: true, low: 100}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "winch.json")}
	trialCheckpoint(p, dir)
	f = c.f
	f.awardXP(f.rules.Levels[17] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.shoals
	j := d.Jobs[12]
	post := j.Steps[2].Site
	f.questItem("done:"+j.Quest.After, 1)
	f.questItem("accepted:"+j.Quest.ID, 1)
	f.questItem(j.Quest.Event, 2)
	f.questItem(lightPort, 1)
	f.warpInFormation(f.place(post).point)
	trialCheckpoint(p, dir)
	press := func(k int) { pierChoice(c, post, fmt.Sprintf(":2:%d:%d", k, c.f.shoalToken())) }
	press(1)
	if c.f.Marks[belayFirst] != 0 || c.f.shoalToken() != 9 {
		c.fail("legacy rope changed")
	}
	pierChoice(c, post, ":rerig:9")
	if c.f.shoalToken() != 0 {
		c.fail("did not slack the ropes")
	}
	press(1)
	press(0)
	pierChoice(c, post, ":rerig:9")
	if c.f.Marks[belayFirst] != 0 || c.f.shoalToken() != 0 {
		c.fail("old rig retained")
	}
	preview := d.Lightship.Belay.Lead + " " + c.f.lightReadout()
	if s := c.f.shoalStep(12, 2); s.Line != preview || s.Choices[0] != d.Lightship.Belay.Set[0] || s.Choices[1] != d.Lightship.Belay.Set[1] {
		t.Fatal("missing first-turn tradeoff", s)
	}
	for range d.Lightship.Tension {
		press(0)
		press(1)
	}
	c.visit(j.Quest.NPC)
	c.claim(j.Quest.ID)
	trialCheckpoint(p, dir)
	if c.f.Marks[belayFirst] != 1 || c.f.rigGuard(13, 1) == nil || c.f.rigGuard(14, 0) == nil {
		c.fail("wrong side or missing guards")
	}
}

func TestEarnedManualRig(t *testing.T) {
	root := os.Getenv("KITHLANDS_RIG_REPLAY")
	if root == "" {
		t.Skip("set KITHLANDS_RIG_REPLAY to earned winch and post saves")
	}
	dir := trialBandDir(t)
	for _, size := range []string{"1", "3"} {
		t.Run(size, func(t *testing.T) {
			start, save := earnedDrillFrom(t, dir, filepath.Join(root, size+"-winch.json"), size)
			d := start.f.secondToll.shoals
			winch := d.Jobs[12].Steps[2].Site
			pilotDockRig(start.campaign, winch)
			start.visit(winch)
			lead := d.Lightship.Belay.Lead
			if hand := start.f.deckhand(); hand != nil {
				lead = hand.Winch
			}
			if c := start.v.Council; c == nil || c.Clue != lead+" "+start.f.lightReadout() || len(c.Replies) != 2 || c.Replies[0].Label != d.Lightship.Belay.Set[0] || c.Replies[1].Label != d.Lightship.Belay.Set[1] {
				start.fail("missing load choice")
			}
			save("turn")
			pierChoice(start.campaign, winch, ":2:1:0")
			save("set")
			p, _ := earnedDrillFrom(t, dir, filepath.Join(root, size+"-post1.json"), size)
			l, q := p.f.activeBelay()
			if l == nil || p.f.Marks[belayPhase] != 1 {
				p.fail("lost partial load")
			}
			i, n := 15-p.f.Marks[belayFirst], p.f.progress(*q)
			s := p.f.shoalStep(i, n)
			if g := p.f.rigGuard(i, n); g != nil {
				pilotRigGuard(p, i, n, s.Site, g)
			}
			pierChoice(p.campaign, s.Site, ":"+p.f.shoalAnswer(i, n, s.Correct, s))
			trialCheckpoint(p, dir)
			if p.f.progress(*q) != n+1 || p.f.Marks[belayPhase] != 0 || p.v.ShoalBelay != nil || p.f.pierCard(p.f.place(l.Stages[1].Site)) != nil {
				p.fail("duplicate manual pickup")
			}
		})
	}
}

func TestLightBelayBounds(t *testing.T) {
	dir := trialBandDir(t)
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	c := &campaign{t: t, f: f, walkQuests: true, dodgeWarnings: true, low: 100}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "rig.json")}
	trialCheckpoint(p, dir)
	f = c.f
	f.awardXP(f.rules.Levels[18] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.shoals
	q := d.Jobs[13].Quest
	post := d.Lightship.Belay.Lines[1].Stages[0]
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, 1)
	f.warpInFormation(f.place(post.Site).point)
	for _, bad := range []int{-1, 99} {
		c.f.Marks[belayFirst] = bad
		if c.f.belayView() != nil || c.f.rigGuard(13, 1) != nil {
			c.fail("invalid side retained")
		}
		c.f.Marks[belayFirst] = 2
		c.f.Marks[belayPhase] = bad
		c.f.Marks[belayRetry] = bad
		trialCheckpoint(p, dir)
		mintGuide(p, q.ID, post.Site, true)
		c.visit(post.Site)
		if c.v.ShoalBelay == nil || c.v.ShoalBelay.Phase != 0 || c.v.Council == nil || c.v.Council.Question != post.Task {
			c.fail("invalid progress did not recover at hook")
		}
		pierChoice(c, post.Site, fmt.Sprintf(":belay:0:%d", post.Correct))
		if c.f.Marks[belayPhase] != 1 || c.f.Marks[belayRetry] != 0 || c.f.progress(q) != 1 {
			c.fail("load did not resume")
		}
	}
}

func TestLightWickApproach(t *testing.T) {
	dir := trialBandDir(t)
	for _, place := range []string{"sack", "wick"} {
		t.Run(place, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[18])
			f.rest(&f.Progress)
			d := f.secondToll.shoals
			f.warpInFormation(f.place(shoalPrefix + place).point)
			rat, thief := f.foe(d.Muster.Foes[0]), f.foe(d.Muster.Foes[1])
			if rat == nil || thief == nil || rat.Level != d.Jobs[14].Quest.Level {
				t.Fatal("missing on-level guard")
			}
			pulse(f, fieldCommand{Init: true})
			pulse(f, fieldCommand{})
			if thief.Chasing || rat.Chasing != (place == "sack") {
				t.Fatal("unsafe deck outside combat")
			}
			if place == "wick" {
				rat.Chasing = true
				rat.point = f.anchor()
			}
			pulse(f, fieldCommand{})
			if thief.Chasing != (place == "wick") || thief.Muster != "" {
				t.Fatal("only a live chase near the wick should draw the thief without starting a muster")
			}
		})
	}
}

func TestEarnedWickSolo(t *testing.T) {
	root := os.Getenv("KITHLANDS_RIG_REPLAY")
	if root == "" {
		t.Skip("set KITHLANDS_RIG_REPLAY to the earned starboard post saves")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillFrom(t, dir, filepath.Join(root, "1-post2.json"), "wick")
	c := p.campaign
	l, q := c.f.activeBelay()
	if c.f.Progress.Size != 1 || l == nil || q.ID != "shoal_tiller" || c.f.Marks[belayPhase] != 2 {
		c.fail("expected solo load at last starboard post")
	}
	last := l.Stages[2]
	pierChoice(c, last.Site, fmt.Sprintf(":belay:2:%d", last.Correct))
	s := c.f.shoalStep(13, 2)
	pierChoice(c, s.Site, ":"+c.f.shoalAnswer(13, 2, s.Correct, s))
	c.visit(q.NPC)
	p.turnInFitting(*q, 0)
	c.fitBandWeapon(*q)
	optic := c.f.secondToll.shoals.Jobs[14].Quest
	c.acceptQuest(optic.ID)
	trialCheckpoint(p, dir)
	save("solo")
	l = c.f.rigGuard(14, 0)
	if l == nil {
		c.fail("missing rat")
	}
	s = c.f.shoalStep(14, 0)
	c.pressure = &partyPressure{}
	pilotRigGuard(p, 14, 0, s.Site, l)
	if c.kills != 1 || c.downs != 0 || c.v.Combat {
		c.fail("unsafe solo pull")
	}
	pierChoice(c, s.Site, ":"+c.f.shoalAnswer(14, 0, s.Correct, s))
	trialCheckpoint(p, dir)
	if c.f.progress(optic) != 1 || c.f.rigGuard(14, 0) != nil {
		c.fail("lost the wick on reload")
	}
}

func TestShiftSpareLine(t *testing.T) {
	dir := trialBandDir(t)
	f, err := trialGame20(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	pulse(f, fieldCommand{})
	f.openSchool()
	f.awardXP(f.rules.Levels[18] - f.Progress.XP)
	f.rest(&f.Progress)
	d := &f.secondToll.shoals
	q := d.Jobs[13].Quest
	site := d.Jobs[12].Steps[2].Site
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, 1)
	f.Marks[dockRigPlan] = dockRigSlow
	f.Marks[belayFirst] = 1
	if !f.canShiftLine() {
		t.Fatal("no spare line at port")
	}
	f.belayReply(site, "belay:shift")
	if f.Marks[belayFirst] != 1 {
		t.Fatal("moved a distant line")
	}
	f.warpInFormation(f.place(site).point)
	for _, key := range []string{"rig:clear:" + d.Lightship.Belay.Lines[0].Guard, "rig:clear:" + d.Lightship.Belay.Lines[1].Guard, "alarm:" + q.ID, belayPhase} {
		f.Marks[key] = 1
		f.belayReply(site, "belay:shift")
		if f.Marks[belayFirst] != 1 {
			t.Fatal("shifted despite", key)
		}
		delete(f.Marks, key)
	}
	f.Marks[dockRigPlan] = dockRigRun
	if f.canShiftLine() {
		t.Fatal("bypassed fast launch")
	}
	f.Marks[dockRigPlan] = dockRigSlow
	f.belayReply(site, "belay:shift")
	if f.Marks[belayFirst] != 2 || f.progress(q) != 1 || f.dockRigAssist() {
		t.Fatal("incorrect starboard transfer")
	}
}

func TestEarnedShiftSpareLine(t *testing.T) {
	path := os.Getenv("KITHLANDS_BELAY_RECOVER")
	if path == "" {
		t.Skip("requires port-first earned trio at the rudder approach")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillWithGame(t, trialGame20(t), dir, path, "winch")
	c, f := p.campaign, p.f
	f.graveyards = true
	d := &f.secondToll.shoals
	j := d.Jobs[13]
	q := j.Quest
	winch := d.Jobs[12].Steps[2].Site
	if !f.canShiftLine() {
		p.fail("wrong departure")
	}
	p.input(fieldCommand{Go: true, point: f.place(j.Steps[1].Site).point})
	for range 490 {
		if p.v.Afterlife != nil {
			break
		}
		p.tick("")
	}
	if p.v.Afterlife == nil || p.v.Afterlife.Stage != "fallen" {
		p.fail("missed defeat")
	}
	save("fallen")
	p.tick("recovery:release")
	p.tick("recovery:revive")
	row := mintGuideEntry(t, p.v, q.ID)
	shift := d.Lightship.Belay.Shift
	if row.Objective != shift.Tracker || !strings.Contains(row.Description, shift.Hint) {
		t.Fatal("no route after defeat", row.Objective, row.Description)
	}
	save("bunk")
	p.visit(winch)
	if p.v.Council == nil || p.v.Council.Clue != shift.Cost {
		p.fail("missing tradeoff")
	}
	save("offer")
	xp := f.Progress.XP
	replyPier(c, winch, ":belay:shift")
	trialCheckpoint(p, dir)
	l, job := c.f.activeBelay()
	if l == nil || job.ID != q.ID || c.f.progress(q) != 1 || c.f.Marks[belayFirst] != 2 || c.f.Progress.XP != xp || c.f.dockRigAssist() {
		p.fail("shift lost or credited early")
	}
	c.turn("reply:toll:" + winch + ":belay:shift")
	save("moved")
	pilotBelay(p, dir, q, l)
	s := j.Steps[2]
	pierChoice(c, s.Site, ":"+c.f.shoalAnswer(13, 2, s.Correct, s))
	p.visit(q.NPC)
	p.turnInFitting(q, 0)
	c.fitBandWeapon(q)
	optic := d.Jobs[14]
	p.acceptQuest(optic.Quest.ID)
	target := optic.Steps[0].Site
	guard := c.f.rigGuard(14, 0)
	if guard == nil || c.f.canShiftLine() || c.f.dockRigAssist() {
		p.fail("unearned clear or help")
	}
	pilotRigGuard(p, 14, 0, target, guard)
	if p.wipes != 1 || c.f.dockRigAssist() || c.f.Marks["rig:clear:"+l.Guard] != 0 || c.f.Marks["rig:clear:"+guard.Guard] != 1 {
		p.fail("bad recovery outcome")
	}
	save("clear")
}
