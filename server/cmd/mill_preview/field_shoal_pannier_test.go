package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPannier(t *testing.T) {
	dir := trialBandDir(t)
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	p := &pilgrimage{campaign: &campaign{t: t, f: f, low: 100}, path: filepath.Join(t.TempDir(), "pannier.json")}
	trialCheckpoint(p, dir)
	f = p.f
	f.awardXP(f.rules.Levels[15] - f.Progress.XP)
	f.rest(&f.Progress)
	d := &f.secondToll.shoals
	q := d.Jobs[3].Quest
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	i, slug := f.liveFoe(shaleSlug)
	_, hound := f.liveFoe(loftHound)
	patrol := f.currentPatrol(i)
	op := patrol.Opener
	hound.point = slug.add(point{Z: 7})
	f.warpInFormation(slug.add(point{X: 4}))
	f.Members[1] = slug.add(point{X: 8})
	f.Members[2] = slug.add(point{X: 5, Z: 2})
	f.Target = slug.ID
	slug.Chasing = true
	slug.Hits = 2
	slug.Threat[0] = 1
	if j, _ := f.pannierTarget(slug, op); j != -1 {
		t.Fatal("unlinked volley")
	}
	hound.Chasing = true
	hound.Threat[0] = 1
	f.Members[0] = slug.add(point{X: 1})
	if j, paired := f.pannierTarget(slug, op); !paired || j != -1 {
		t.Fatal("could not pin slug")
	}
	f.Members[0] = slug.add(point{X: 4})
	active := f.Progress.Size
	f.Progress.Size = 1
	if j, _ := f.pannierTarget(slug, op); j != -1 {
		t.Fatal("solo exposed to rear shot")
	}
	f.Progress.Size = active
	f.markCast(slug, op.Name, .1, op.Radius, slug.add(point{X: -3}))
	warning := f.frame(false).Enemies[i]
	if !warning.PriorityWarning || !strings.Contains(warning.CastWarning, f.impactName(1)) {
		t.Fatal("missing rear warning", warning.CastWarning)
	}
	f.advanceFoe(i, .1)
	if slug.Cast != patrol.FollowUp.Name || slug.AOEX != f.Members[1].X || slug.AOEZ != f.Members[1].Z {
		t.Fatal("rear volley missed after clean dodge", slug.Cast)
	}
	f.stopCast(slug)
	f.resolveHit(hound, 0, hound.HP+1000, "attack", "", false)
	if slug.PairedQuest != lostPannier || f.Marks[lostPannier] != 0 {
		t.Fatal("premature or missing tag")
	}
	if j, _ := f.pannierTarget(slug, op); j != -1 {
		t.Fatal("dead hound enabled volley")
	}
	trialCheckpoint(p, dir)
	f = p.f
	slug = f.foe(shaleSlug)
	if slug.PairedQuest != lostPannier {
		t.Fatal("tag lost on reload")
	}
	retreat := *slug
	retreat.disengage()
	if retreat.PairedQuest != "" {
		t.Fatal("tag survived retreat")
	}
	f.resolveHit(slug, 0, slug.HP+1000, "attack", "", false)
	if f.Marks[lostPannier] != 1 || slug.LootID == "" || f.count(d.Pannier.Prize) != 0 {
		t.Fatal("missing or auto-collected pannier")
	}
	id := slug.LootID
	trialCheckpoint(p, dir)
	f = p.f
	r := f.secondToll.shoals.Pannier
	if !strings.Contains(f.shoalStep(3, 0).Line, r.Found) {
		t.Fatal("lost barrel clue")
	}
	found := 0
	for _, pile := range f.Drops {
		if pile.ID != id {
			continue
		}
		for _, item := range pile.Items {
			if item.ID == r.Prize {
				found += item.Quantity
			}
		}
	}
	if found != r.Portions {
		t.Fatal("wrong number of meals", found)
	}
	repeat := lootPile{}
	f.pannierDrop(slug, &repeat)
	if len(repeat.Items) > 0 {
		t.Fatal("repeat award")
	}
	delete(f.Marks, lostPannier)
	f.questItem(q.Event, 1)
	f.pannierDrop(slug, &repeat)
	if len(repeat.Items) > 0 {
		t.Fatal("late award after taking salt")
	}
}
