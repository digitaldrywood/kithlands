package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBalanceCage(t *testing.T) {
	if fresh(t).foe(yardClinker) != nil {
		t.Fatal("crab before level 17 band")
	}
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	i, e := f.liveFoe(yardClinker)
	if e == nil {
		t.Fatal("missing clinker crab")
	}
	p := f.currentPatrol(i)
	if p.Opener == nil || p.FollowUp == nil {
		t.Fatal("missing cage strikes")
	}
	d := &f.secondToll.coal.Yard
	site := f.place(d.Jobs[3].Steps[1].Site)
	radius := p.Opener.Radius
	away := point{site.X + radius + 1, site.Z}
	hp := e.HP
	f.dropBallast(e, p.FollowUp, away, radius, false)
	f.dropBallast(e, p.FollowUp, away, radius, true)
	if e.HP != hp || e.Cast != "" {
		t.Fatal("throw outside cage triggered ballast")
	}
	e.point = point{site.X + p.FollowUp.Radius + 1, site.Z}
	f.dropBallast(e, p.FollowUp, site.point, radius, true)
	if e.HP != hp {
		t.Fatal("distant crab damaged")
	}
	e.point = site.point
	f.dropBallast(e, p.FollowUp, site.point, radius, true)
	if e.HP != hp-e.MaxHP*d.Cage.Fracture/100 || e.Cast != "" {
		t.Fatal("missed shell fracture")
	}
	e.HP = 2
	f.dropBallast(e, p.FollowUp, site.point, radius, true)
	if e.HP != 1 {
		t.Fatal("ballast bypassed kill credit")
	}
	f.dropBallast(e, p.FollowUp, point{site.X + 1, site.Z}, radius, false)
	if e.Cast != p.FollowUp.Name || e.Remaining != p.FollowUp.Windup || e.AOEX != site.X || e.AOEZ != site.Z {
		t.Fatal("second warning must center on cage")
	}
}

func TestEarnedBalanceCage(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires earned solo183.json and trio183.json at the post-Mint handoff")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, hold := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
			p.continuous, p.provisioned = true, true
			orchardApproach(p, side, side+1, false)
			reserveGear(p, hold)
			pilotYard(p, dir, false, 3)
			pierChoice(p.campaign, coalTram, ":out")
			p.bunk("coal_bay")
			j := p.f.secondToll.coal.Yard.Jobs[3]
			p.acceptQuest(j.Quest.ID)
			pierChoice(p.campaign, j.Steps[0].Site, ":0:0")
			p.bunk("coal_dorm")
			if p.f.progress(j.Quest) != 1 || p.v.Level != 17 || p.downs != 0 {
				t.Fatal("expected level 17 at balance cage")
			}
			path := filepath.Join(t.TempDir(), "plate.json")
			if err := p.f.save(path); err != nil {
				t.Fatal(err)
			}
			if out := os.Getenv("KITHLANDS_DRILL_SAVES"); out != "" {
				if err := p.f.writeSave(filepath.Join(out, name+"-plate.json"), os.Link); err != nil {
					t.Fatal(err)
				}
			}
			modes := []string{"active", "basic"}
			if side == 1 {
				modes = append(modes, "handoff")
			}
			for _, mode := range modes {
				t.Run(mode, func(t *testing.T) { checkBalanceCage(t, dir, path, name, mode) })
			}
		})
	}
}

func checkBalanceCage(t *testing.T, dir, path, name, mode string) {
	p, save := earnedDrillFrom(t, dir, path, "cage-"+name+"-"+mode)
	c, f := p.campaign, p.f
	c.pressure = &partyPressure{}
	c.patrolStops = map[string]int{}
	c.patrolCasts = map[string]int{}
	if mode == "handoff" {
		rook := 1
		c.input(fieldCommand{Leader: &rook})
		if f.Leader != rook || f.Lineup[rook] != "rook" {
			t.Fatal("missing Rook")
		}
	}
	site := f.place(f.secondToll.coal.Yard.Jobs[3].Steps[1].Site)
	c.input(fieldCommand{Go: true, point: site.point})
	for i := 0; i < 450 && !c.v.Combat; i++ {
		c.tick("")
	}
	i, e := f.liveFoe(yardClinker)
	if !c.v.Combat || e == nil || c.v.Target != e.ID {
		t.Fatal("missing crab")
	}
	save("pull")
	start := f.Elapsed
	strike := f.currentPatrol(i)
	overCage := site.dist(point{X: e.AOEX, Z: e.AOEZ}) <= e.Radius
	joined := false
	if mode == "basic" {
		c.tick("engage:" + e.ID)
	}
	for i := 0; i < 480 && c.v.Combat; i++ {
		if kite := f.foe(yardKiteID); !joined && kite != nil && kite.Chasing {
			joined = true
			save("linked")
			t.Logf("kite after %.1fs, crab HP=%d", f.Elapsed-start, e.HP)
		}
		if mode == "basic" {
			c.tick("")
		} else {
			c.fight()
		}
	}
	t.Logf("%.1fs low %d%% damage %d heals %d minimum mana %.1f casts %v stops %v", f.Elapsed-start, c.low, c.pressure.damage, c.pressure.casts, c.pressure.mana, c.patrolCasts, c.patrolStops)
	if c.v.Combat || c.patrolCasts[strike.Opener.Name] != 1 {
		t.Fatal("unresolved opener or fight")
	}
	spill := c.patrolCasts[strike.FollowUp.Name]
	if mode == "basic" {
		if f.Progress.Size == 1 {
			if joined || (spill == 1) != overCage || spill > 1 || c.wipes != 1 {
				t.Fatal("incorrect solo spill or wipe", overCage, spill, c.wipes)
			}
		} else if !joined || spill != 1 || c.pressure.casts == 0 || c.kills != 2 || c.downs != 0 {
			t.Fatal("expected recoverable ballast hit")
		}
		return
	}
	if joined || spill != 0 || c.kills != 1 || c.downs != 0 {
		t.Fatal("failed to clear cage")
	}
	if mode == "handoff" && c.patrolStops[strike.Opener.Name] != 1 {
		t.Fatal("missed interrupt")
	}
}

func TestKilnLime(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	d := &f.secondToll.coal.Yard
	j := &d.Jobs[3]
	q := j.Quest
	f.questItem("accepted:"+q.ID, 1)
	f.Marks[q.Event] = 2
	i, kite := f.liveFoe(yardKiteID)
	f.Progress.Size = 3
	for k := range 3 {
		f.Progress.HP[k] = 10
		f.Members[k] = point{kite.X - float64(k+1), kite.Z}
	}
	patrol := f.currentPatrol(i)
	kite.Cast = patrol.FollowUp.Name
	if warning, _, _, _ := f.openingWarning(i, kite, 0); warning == f.rules.Origin.Clear {
		t.Fatal("predicted a stun after lime")
	}
	kite.Cast = patrol.Opener.Name
	warning, _, _, _ := f.openingWarning(i, kite, 0)
	if f.kilnLimeTarget(kite) != 2 || warning != d.Cage.LimeWarning || f.hoistStep(j, 2).Task != d.Cage.LimeTask {
		t.Fatalf("lime warning at progress %d target %d", f.progress(q), f.kilnLimeTarget(kite))
	}
	f.Progress.HP[2] = 0
	if f.kilnLimeTarget(kite) != 1 {
		t.Fatal("targeted fallen ally")
	}
	f.Progress.HP[1] = 0
	if f.kilnLimeTarget(kite) != -1 {
		t.Fatal("last survivor under crossfire")
	}
	f.Progress.HP[1] = 10
	f.Marks[q.Event] = 1
	if f.kilnLimeTarget(kite) != -1 {
		t.Fatal("lime before ballast")
	}
	a, crab := f.liveFoe(yardClinker)
	cage := f.place(j.Steps[1].Site)
	crab.point = cage.point
	f.dropBallast(crab, f.currentPatrol(a).FollowUp, cage.point, 3, true)
	f.Marks[q.Event] = 2
	warning, _, _, _ = f.openingWarning(i, kite, 1)
	if f.Marks[yardSealed] != 1 || f.kilnLimeTarget(kite) != -1 || warning == d.Cage.LimeWarning || f.hoistStep(j, 2).Task == d.Cage.LimeTask {
		t.Fatal("lime after closing chute")
	}
}

func TestCageRails(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	d := &f.secondToll.coal.Yard
	j := &d.Jobs[3]
	f.questItem("accepted:"+j.Quest.ID, 1)
	f.Marks[j.Quest.Event] = 1
	site := f.place(j.Steps[1].Site).point
	i, crab := f.liveFoe(yardClinker)
	k, kite := f.liveFoe(yardKiteID)
	crab.Cast = f.currentPatrol(i).Opener.Name
	f.Progress.Size = 2
	f.Progress.HP[0], f.Progress.HP[1] = 50, 50
	f.Members[0], f.Members[1] = site, site
	if warning, _, _, _ := f.openingWarning(i, crab, 1); warning != d.Cage.Spread || !crab.PriorityWarning || f.hoistStep(j, 1).Task != d.Cage.Alert {
		t.Fatal("missing warning before impact", warning, f.hoistStep(j, 1).Task)
	}
	hit := func() { f.sowImpact(crab, crab.Cast, site, 1) }
	f.sowImpact(crab, crab.Cast, site, 0)
	f.sowImpact(crab, "", site, 1)
	f.Members[1].Z -= d.Cage.RailReach + 0.1
	hit()
	f.Members[1] = site
	f.Progress.HP[1] = 0
	hit()
	if kite.Chasing {
		t.Fatal("kite joined without a hit on crowded rails")
	}
	f.Progress.HP[1] = 50
	hit()
	if !kite.Chasing || kite.Muster != d.Signal.anchor || f.Progress.Message != d.Cage.Incoming {
		t.Fatal("no reinforcement on crowded rails")
	}
	kite.Timer = 0.1
	hit()
	if kite.Timer != 0.1 {
		t.Fatal("restarted pursuit")
	}
	f.Members[0].Z -= musterRadius + 0.1
	f.advanceFoe(k, 0.1)
	f.Members[0] = site
	hit()
	if kite.Chasing || kite.Muster != "" || !kite.Returning {
		t.Fatal("retreat failed")
	}
	kite.Returning, kite.HP = false, 0
	hit()
	if kite.Chasing || kite.HP != 0 {
		t.Fatal("revived dead kite")
	}
}
