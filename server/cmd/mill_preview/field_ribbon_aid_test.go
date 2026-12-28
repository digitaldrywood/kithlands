package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestRibbonAid(t *testing.T) {
	for _, cover := range []bool{false, true} {
		f := fresh(t)
		foe := f.foe("hedge")
		l := &f.studiesB.aid
		q := orderTrial(t, f, "ribbon_aid", l, &l.tradeOrder)
		rules := stagedReliefRules(t, f.rules.Levels)
		save := func() {
			t.Helper()
			path := filepath.Join(t.TempDir(), "relief.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			next, err := testGame(t).newField(rules, path)
			if err != nil {
				t.Fatal(err)
			}
			f = next
			l = &f.studiesB.aid
			f.Foes = nil
		}
		post := l.Post
		shelter := l.Extra[1]
		at := func(id string) { s := f.place(id); f.warp(s.point); f.visitWorkshop(s) }
		reply := func(index int) { t.Helper(); f.kilnReply(trialReply(t, f, index)) }
		if !f.mesh.clear(f.place(post).point, f.place(shelter).point) {
			t.Fatal("escort crosses obstacle")
		}
		f.Gold = 0
		f.setCount(l.Fruit, 2)
		at(post)
		reply(0)
		f.warp(f.place(q.To).point)
		f.commerce("trade:train:First Aid:150:alden")
		if f.Gold != 0 || f.needsRank(&l.reliefOrder) {
			t.Fatal(f.Progress.Message)
		}
		for id, n := range l.pattern.Needs {
			f.setCount(id, n)
		}
		f.commerce("make:" + l.Recipe)
		if f.count(l.pattern.Output) != 1 {
			t.Fatal("failed dressing", f.Progress.Message)
		}
		if cover {
			at(post)
			reply(1)
			at(l.Extra[0])
			reply(0)
		}
		start := func() {
			t.Helper()
			at(post)
			reply(0)
			if !f.supply.patient || f.supply.Remaining != 6 {
				t.Fatal(f.Progress.Message)
			}
		}
		start()
		pulse(f, fieldCommand{DX: 1})
		pulse(f, fieldCommand{})
		if f.supply.patient || f.count(l.pattern.Output) != 1 || f.Marks[q.Event] != 0 {
			t.Fatal("walk interruption")
		}
		start()
		f.hurt(foe, 0, 25, true)
		if f.supply.patient || f.count(l.pattern.Output) != 1 || f.Marks[q.Event] != 0 {
			t.Fatal("hit interruption")
		}
		f.rest(&f.Progress)
		start()
		f.advanceSupply(2)
		save()
		if !f.supply.patient || f.supply.Remaining != 4 {
			t.Fatal("lost treatment", f.supply)
		}
		hp := f.Progress.HP[0]
		waitFor(t, f, func() bool { return f.supply.Cast == "" })
		if f.Marks[q.Event] != 1 || f.count(l.pattern.Output) != 0 || f.Progress.HP[0] != hp || f.patientPosition() == nil {
			t.Fatal("misdirected treatment", f.Progress.Message, f.Marks[q.Event])
		}
		initial := f.place(post).point
		at(shelter)
		f.walkPatient(1)
		if f.place(post).point != initial || len(f.ribbonCard().Replies) != 0 {
			t.Fatal("remote escort")
		}
		f.detourHost = ""
		dest := f.place(shelter)
		f.warp(initial)
		for i := range 260 {
			patient := f.place(post)
			cmd := fieldCommand{}
			if f.anchor().dist(dest.point) > 1 && f.anchor().Z > patient.Z-2 {
				cmd.DZ = -1
			}
			pulse(f, cmd)
			if i == 15 {
				before := f.place(post).point
				save()
				if before != f.place(post).point {
					t.Fatal("lost escort", before, f.place(post))
				}
			}
			if patient.dist(dest.point) < 1.5 {
				break
			}
		}
		if !f.near(dest) || f.place(post).dist(dest.point) >= 1.5 {
			t.Fatal("unable to reach hayloft", f.anchor(), f.place(post).point)
		}
		f.visitWorkshop(dest)
		n := f.count(l.Cloth)
		act := trialReply(t, f, 0)
		f.kilnReply(act)
		f.kilnReply(act)
		if cover {
			n++
		}
		if f.count(l.Cloth) != n || f.count(l.pattern.Output) != 1 || f.Marks[q.Event] != 2 || f.patientPosition() != nil {
			t.Fatal("wrong shelter supplies")
		}
		f.warp(f.place(q.NPC).point)
		if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
			t.Fatal("duplicate turn in")
		}
	}
}
func TestRibbonCooldown(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	f.openSchool()
	f.saveTraining("First Aid", tradeTraining{Skill: 50, Cap: 150})
	f.Progress.HP[0] = 1
	f.setCount("honey_wrap", 2)
	f.startSupply("honey_wrap")
	if f.supply.Cast == "" {
		t.Fatal(f.Progress.Message)
	}
	for _, lead := range []int{1, 0} {
		pulse(f, fieldCommand{Leader: &lead})
	}
	f.startSupply("honey_wrap")
	if f.supply.Cast != "" || f.count("honey_wrap") != 1 || f.Cooldowns["bandage:alden"] <= 0 {
		t.Fatal("leader cooldown bypass")
	}
}
func TestFounderRescue(t *testing.T) {
	if os.Getenv("KITHLANDS_RESCUE") != "1" {
		t.Skip("set KITHLANDS_RESCUE=1 for First Aid 50")
	}
	c := pilotFounder(t, "cleave")
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "aid.json")}
	c.collectNearby = true
	pilotSupply(c)
	p.checkpoint("Before aid practice")
	pilotReliefCrop(c, "flax", 11)
	p.supply("honey", 2)
	p.visit("bench")
	for range 9 {
		p.turn("make:bandage")
	}
	for range 2 {
		p.turn("make:honey_wrap")
	}
	p.turn("trade:train:First Aid:150:alden")
	f := c.f
	if f.secondarySkill("First Aid") < 50 || f.training("First Aid").Cap != 150 || len(f.Studies["alden"].Primaries) != 0 || !f.done("weavers_wrap_alden") {
		t.Fatal(f.training("First Aid"), f.Progress.Message)
	}
	pilotSkirmish(c, "hedge")
	pilotConsume(c, "honey_wrap")
	p.checkpoint("TR13 Journeyman First Aid")
	if f.count("honey_wrap") != 1 || len(f.rules.Levels) < 20 && len(f.appendRibbonAid(nil)) != 0 {
		t.Fatal("missing spare or early rescue")
	}
}

func stagedReliefRules(t *testing.T, levels []int) string {
	t.Helper()
	base, err := filepath.Abs(fieldShared)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	for _, entry := range entries {
		src, dst := filepath.Join(base, entry.Name()), filepath.Join(out, entry.Name())
		if entry.Name() != "field_combat.json" {
			if err := os.Symlink(src, dst); err != nil {
				t.Fatal(err)
			}
			continue
		}
		raw, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		var rules map[string]json.RawMessage
		if err := json.Unmarshal(raw, &rules); err != nil {
			t.Fatal(err)
		}
		rules["levels"], err = json.Marshal(levels)
		if err != nil {
			t.Fatal(err)
		}
		raw, err = json.Marshal(rules)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return out
}
