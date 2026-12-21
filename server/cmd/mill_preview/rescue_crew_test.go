package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRescueCrew(t *testing.T) {
	for _, index := range []int{3, 7, 13} {
		f := contractParty(t, "alden")
		f.Progress.Battles = 1
		f.Progress.Wins = 1
		f.Progress.BossWins = 1
		f.Rescue = rescueState{Active: true, Index: index, Secured: map[string]bool{}}
		s := f.frontierStage()
		f.warp(f.place(f.rescue.Stages[index-1].ID).point)
		f.deployFrontier()
		f.walkCrew(.05)
		e := f.foe(s.Patrol)
		if !s.Escort || f.crewCover(e, 0) != s.Relief {
			t.Fatal("missing protection", s.ID)
		}
		f.frontierAction("frontier:crew:haul:unknown")
		if f.crewDuty(s).Hauling {
			t.Fatal("stale order")
		}
		f.frontierAction("frontier:crew:haul:" + s.ID)
		if f.crewCover(e, 0) != 0 || !f.crewDuty(s).Hauling {
			t.Fatal("stacking benefits")
		}
		e.Chasing = true
		f.walkCrew(.05)
		e.Chasing = false
		f.frontierAction("frontier:crew:aid:" + s.ID)
		if !f.crewDuty(s).Hauling {
			t.Fatal("switched after combat")
		}
		path := filepath.Join(t.TempDir(), "crew.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		b, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		if v := b.frame(true).Frontier.Crew; v == nil || !v.Committed || !v.Hauling || v.point != f.Rescue.Follower.point || v.Range < .85 {
			t.Fatal("lost order on reload", v)
		}
		goal := b.place(s.ID)
		b.Rescue.Secured[s.Patrol] = true
		b.warp(goal.point)
		if prompt := b.frontierPrompt(s); !strings.HasPrefix(prompt, "Wait for crew · ") {
			t.Fatal("missing escort distance", s.ID, prompt)
		}
		b.frontierSite(goal)
		if b.Rescue.Index != index {
			t.Fatal("left crew behind")
		}
		for i := 0; i < 700 && b.Rescue.Follower.dist(goal.point) > 3; i++ {
			prev := b.Rescue.Follower.point
			b.walkCrew(.05)
			next := b.Rescue.Follower.point
			if !b.mesh.clear(prev, next) || prev.dist(next) > .261 {
				t.Fatal("crew shortcut", s.ID, prev, next)
			}
		}
		if prompt := b.frontierPrompt(s); prompt != s.Prompt {
			t.Fatal("crew arrived", s.ID, prompt)
		}
		prev := b.count(s.Cargo)
		b.frontierSite(goal)
		b.frontierSite(goal)
		if b.Rescue.Index != index+1 || b.count(s.Cargo) != prev+1 {
			t.Fatal("escort arrival", s.ID, b.Rescue.Follower.point, b.Progress.Message)
		}
	}
}
