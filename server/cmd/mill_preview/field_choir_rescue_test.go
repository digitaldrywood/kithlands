package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOrrRescue(t *testing.T) {
	dir := trialBandDir(t)
	p := choirPilot(t, dir, true)
	f := p.f
	d := &f.secondToll.coal.Choir
	for _, j := range d.Jobs[:3] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	q := d.Jobs[3].Quest
	f.questItem("accepted:"+q.ID, 1)
	bell := d.Jobs[3].Steps[0].Site
	f.warpInFormation(f.place(bell).point)
	answer := func(verb string) { f.kilnChoirReply(bell, verb) }
	answer("launch")
	answer("rescue")
	answer("decline")
	answer("launch")
	if f.Marks[choirCall] != 0 || f.progress(q) != 0 {
		t.Fatal("called without confirmation")
	}
	launch := func() {
		answer("rescue")
		answer("launch")
		if f.Marks[choirCall] != choirRescue || f.progress(q) != 1 {
			t.Fatal("no rescue")
		}
	}
	launch()
	_, e := f.liveFoe(choirKeeper)
	f.warpInFormation(e.point)
	e.Chasing = true
	f.markLevy(e, d.Phases[0], tank)
	f.stopCast(e)
	if e.CrewBeat != 1 {
		t.Fatal("ignored interrupt")
	}
	e.disengage()
	if e.CrewBeat != 0 || e.CrewPatient != 0 {
		t.Fatal("kept progress on retreat")
	}
	f.warpInFormation(f.place(bell).point)
	answer("0:1")
	if f.Marks[choirCall] != pipeDamped || f.progress(q) != 1 {
		t.Fatal("could not switch to duel")
	}
}

func TestOrrRescueNotes(t *testing.T) {
	dir := trialBandDir(t)
	p := choirPilot(t, dir, true)
	f := p.f
	d := &f.secondToll.coal.Choir
	for _, j := range d.Jobs[:3] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	q := d.Jobs[3].Quest
	f.questItem("accepted:"+q.ID, 1)
	bell := d.Jobs[3].Steps[0].Site
	launch := func() {
		f.warpInFormation(f.place(bell).point)
		f.kilnChoirReply(bell, "rescue")
		f.kilnChoirReply(bell, "launch")
		i, e := f.liveFoe(choirKeeper)
		f.warpInFormation(e.point)
		e.Chasing = true
		f.markLevy(e, d.Phases[0], tank)
		if cue := f.frame(false).Enemies[i]; !cue.PriorityWarning || cue.CastWarning != d.Rescue.Warning[0] {
			t.Fatal("no rescue cue", cue.CastWarning)
		}
	}
	launch()
	i, e := f.liveFoe(choirKeeper)
	f.Target = choirKeeper
	f.Shield = d.Phases[0].Windup + 1
	if cue := f.frame(false).Enemies[i]; cue.ExposedSlots&(1<<tank) == 0 {
		t.Fatal("guard hid an endangered rigger")
	}
	f.advanceFoe(i, d.Phases[0].Windup)
	f.Shield = 0
	if f.Marks[choirCall] != 0 || f.progress(q) != 0 || f.Marks[choirRetry] != 1 || e.LootID != "" {
		t.Fatal("lost retry", f.Marks[choirCall], f.progress(q))
	}
	trialCheckpoint(p, dir)
	f = p.f
	launch()
	i, e = f.liveFoe(choirKeeper)
	f.stopCast(e)
	for j := range f.Progress.Size {
		f.Mana[j] = 40
		f.Members[j] = e.point
	}
	f.rest(&f.Progress)
	f.Mana[striker] = 100
	f.Members[striker].X += 5
	f.markLevy(e, d.Phases[1], tank)
	if e.CrewBeat != 1 || e.Marked != 1<<striker {
		t.Fatalf("bad pitch setup beat %d mask %d mana %v pos %v hp %v cast %s", e.CrewBeat, e.Marked, f.Mana, f.Members, f.Progress.HP, e.Cast)
	}
	f.advanceFoe(i, d.Phases[1].Windup)
	if e.CrewPatient != striker+1 || e.CrewBeat != 2 {
		t.Fatal("wrong patient", e.CrewPatient, e.CrewBeat, f.Progress.HP, f.Marks[choirCall], e.Status, f.Progress.Message)
	}
	f.markLevy(e, d.Phases[2], tank)
	trialCheckpoint(p, dir)
	f = p.f
	i, e = f.liveFoe(choirKeeper)
	if cue := f.frame(false).Enemies[i]; !cue.PriorityWarning || !strings.Contains(cue.CastWarning, f.impactName(striker)) {
		t.Fatal("lost patient", cue.CastWarning)
	}
	f.restoreHealth(healer, striker, 2, true, "")
	if e.CrewPatient == 0 {
		t.Fatal("passive recovery counted")
	}
	f.restoreHealth(healer, striker, 8, false, "")
	if e.CrewPatient != 0 {
		t.Fatal("healing ignored")
	}
	for j := range f.Progress.Size {
		f.Members[j].X = e.X + 6
	}
	f.advanceFoe(i, d.Phases[2].Windup)
	if e.CrewBeat != 3 {
		t.Fatal("crew stranded")
	}
	pile := &lootPile{}
	f.choirDrop(pile)
	f.choirDrop(pile)
	if f.Marks[choirRescueWon] != 1 || f.progress(q) != q.Goal || len(pile.Items) != 1 {
		t.Fatal("missing or repeated award")
	}
}

func TestEarnedOrrRescue(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESCUE_DIR")
	if root == "" {
		t.Skip("requires earned glass striker parties")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"preset", "auto", "handoffs"} {
		t.Run(mode, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(root, "direct-"+mode+"-start.json"), "rescue-"+mode)
			c := p.campaign
			d := &c.f.secondToll.coal.Choir
			q := d.Jobs[3].Quest
			site := d.Jobs[3].Steps[0].Site
			c.visit(site)
			save("choice")
			replyPier(c, site, ":rescue")
			save("plan")
			replyPier(c, site, ":launch")
			trialCheckpoint(p, dir)
			c.input(fieldCommand{Formation: "spread"})
			i, e := c.f.liveFoe(choirKeeper)
			start := c.f.Elapsed
			c.input(fieldCommand{Go: true, point: c.f.place(d.Jobs[3].Steps[1].Site).point})
			for k := 0; k < 60 && e.dist(c.f.anchor()) > 12 && !c.v.Combat; k++ {
				c.turn("")
			}
			c.turn("engage:" + choirKeeper)
			c.pressure = &partyPressure{}
			seen := -1
			for k := 0; k < 750 && c.f.Marks[choirCall] != 0 && c.wipes == 0; k++ {
				if c.f.rescuing(e) && liveBlast(e) {
					if e.Cast == d.Phases[e.CrewBeat].Name && seen != e.CrewBeat {
						seen = e.CrewBeat
						save(fmt.Sprintf("note-%d", seen))
						t.Logf("cue %s %.1fs %s aimed %d", e.Cast, e.Remaining, c.v.Enemies[i].CastWarning, e.Marked)
					}
					if e.CrewBeat == 0 && e.Cast == d.Phases[0].Name && e.Remaining > 1.5 {
						c.tick("interrupt")
						continue
					}
					if exit := c.v.Party[c.f.Leader].DodgeExit; exit != nil {
						c.input(fieldCommand{Go: true, point: *exit})
					} else {
						c.tick("")
					}
					continue
				}
				c.fight()
			}
			t.Logf("Orr %.1fs HP %v low %d%% damage %d healing %d last %s", c.f.Elapsed-start, c.f.Progress.HP, c.low, c.pressure.damage, c.pressure.heal, c.f.Progress.Message)
			if seen < 0 || c.wipes != 0 || e.LootID == "" || c.f.progress(q) != q.Goal || c.f.Marks[choirRescueWon] != 1 {
				t.Fatal("lost rescue", e.HP, c.f.progress(q))
			}
			trialCheckpoint(p, dir)
			save("won")
		})
	}
}
