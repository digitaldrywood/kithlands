package main

import "testing"

func TestShoalHandoff(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.questItem("done:"+diveFinal, 1)
	f.questItem("done:salt_wages", 1)
	jobs := f.secondToll.shoals.Jobs
	check := func(id, site string) {
		t.Helper()
		f.warpInFormation(f.place(site).point)
		v := f.frame(false)
		if v.Guidance != id || v.Pinned != "" || f.Marks["accepted:"+id] != 0 || len(f.path) != 0 {
			t.Fatalf("after %s at %s got %q pin %q wanted offer %s", f.Recent[0].Name, site, v.Guidance, v.Pinned, id)
		}
		q := mintGuideEntry(t, v, id)
		if !q.Offer {
			t.Fatal("missing offer", id)
		}
	}
	route := []int{10, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15}
	for i, k := range route[1:] {
		prev, next := jobs[route[i]].Quest, jobs[k].Quest
		f.awardXP(f.rules.Levels[next.Level-1] - f.Progress.XP)
		f.questItem("done:"+prev.ID, 1)
		f.questReceipt(prev.ID, prev.Name, prev.XP, prev.Gold, "", "", "")
		check(next.ID, prev.NPC)
		switch next.ID {
		case "shoal_snag":
			check(next.ID, shoalFerry)
			check(next.ID, shoalReturn)
		case "shoal_hold":
			check(next.ID, shoalCoast)
			check(next.ID, "salt_out")
			check(next.ID, lightFerry)
			check(next.ID, lightReturn)
		}
		check(next.ID, next.NPC)
	}
}

func TestChainHandoff(t *testing.T) {
	f := fresh(t)
	prev, next := questDef{ID: "from", Name: "From"}, questDef{ID: "to", Level: 15}
	f.questItem("done:"+prev.ID, 1)
	f.questReceipt(prev.ID, prev.Name, 0, 0, "", "", "")
	for _, guard := range []string{"unlocked", "pinned", "hidden", "ready", "active", "lower", "not offered", "frontier", "other receipt"} {
		var v fieldFrame
		v.Level = 15
		v.Guidance = "other"
		v.Quests = []journalEntry{{ID: "other", Offer: true}, {ID: next.ID, Offer: true}}
		switch guard {
		case "pinned":
			v.Pinned = v.Guidance
		case "hidden":
			v.HideObjective = true
		case "ready":
			v.Quests[0].Ready = true
		case "active":
			v.Quests[0].Offer = false
		case "lower":
			v.Level--
		case "not offered":
			v.Quests = v.Quests[:1]
		case "frontier":
			v.Guidance = "@frontier"
		case "other receipt":
			f.questReceipt("elsewhere", "Elsewhere", 0, 0, "", "", "")
		}
		original := v.Guidance
		if changed := f.chainHandoff(&v, prev, next); changed != (guard == "unlocked") || changed && v.Guidance != next.ID || !changed && v.Guidance != original {
			t.Fatal(guard, v.Guidance)
		}
	}
}

func TestLightshipMirrorHandoff(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[18] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.shoals
	j := d.Jobs[14]
	q := j.Quest
	mirror, beams := f.place(j.Steps[1].Site).point, f.place(j.Steps[2].Site).point
	for _, site := range []string{j.Steps[0].Site, d.Lightship.Belay.Lines[0].Stages[2].Site} {
		start := f.place(site).point
		if extra := start.dist(mirror) + mirror.dist(beams) - start.dist(beams); extra > 8 || !f.mesh.clear(start, mirror) || !f.mesh.clear(mirror, beams) {
			t.Fatalf("mirror detour from %s adds %.1f m or leaves the planks", site, extra)
		}
	}
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, 1)
	f.Pinned = q.ID
	f.warpInFormation(point{X: 68, Z: 1614})
	c := &campaign{t: t, f: f, walkQuests: true, dodgeWarnings: true, low: 100}
	p := &pilgrimage{campaign: c, path: t.TempDir() + "/mirror.json", trialDir: dir}
	trialCheckpoint(p, dir)
	mintGuide(p, q.ID, j.Steps[1].Site, true)
	pierChoice(c, j.Steps[1].Site, ":1:0:0")
	trialCheckpoint(p, dir)
	mintGuide(p, q.ID, j.Steps[2].Site, true)
	if c.v.Pinned != q.ID || c.f.progress(q) != 2 || c.f.Marks[lightLens] != 0 {
		t.Fatal("mirror skipped the lens choice")
	}
}
