package main

import (
	"fmt"
	"testing"
)

func TestCodCoils(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(f.rules.Levels[17])
	f.rest(&f.Progress)
	d := &f.secondToll.shoals
	h := d.Hawser
	for _, id := range []string{wreckHound, "shoal_raider", "shoal_eel"} {
		t.Run(id, func(t *testing.T) {
			job, n := coilWatch(id)
			j := d.Jobs[job]
			f.questItem(j.Quest.Event, n)
			post := f.place(j.Steps[n].Site).point
			i, e := f.liveFoe(id)
			if e == nil {
				t.Fatal("missing guard")
			}
			e.Hits = 0
			e.Chasing = true
			f.warpInFormation(post)
			f.Members = [3]point{post, post.add(point{X: 1}), post.add(point{X: -1})}
			if f.catchCoils(e) {
				t.Fatal("snagged an unrelated patrol")
			}
			f.questItem("accepted:"+j.Quest.ID, 1)
			f.Progress.Size = 1
			if f.catchCoils(e) {
				t.Fatal("snagged a lone hero")
			}
			f.Progress.Size = 3
			if !f.catchCoils(e) || !f.lineTaut(e) || f.currentPatrol(i).FollowUp.Name != h.Snap.Name {
				t.Fatal("missing coil")
			}
			warning := f.frame(false).Enemies[i]
			if !warning.PriorityWarning || warning.CastWarning != fmt.Sprintf(h.Snap.Warning, h.Brace) || warning.ImpactSlots != 7 {
				t.Fatalf("misleading warning %q %d", warning.CastWarning, warning.ImpactSlots)
			}
			f.orderFormation("wedge")
			f.orderFormation("spread")
			if f.Cooldowns["spread"] < e.Remaining {
				t.Fatal("spread order ignored")
			}
			f.stopCast(e)
			if !e.BraceSpent || f.lineTaut(e) || f.catchCoils(e) {
				t.Fatal("missed interrupt")
			}
			e.BraceSpent = false
			f.Members = [3]point{post, post.add(point{X: h.Snap.Radius + .5}), post.add(point{X: -h.Snap.Radius - .5})}
			if f.catchCoils(e) {
				t.Fatal("snagged spaced party")
			}
			e.BraceSpent = false
			far := post.add(point{Z: h.Reach + 1})
			f.Members = [3]point{far, far, far}
			if f.catchCoils(e) {
				t.Fatal("line reached beyond its post")
			}
			e.Chasing = false
		})
	}
}
