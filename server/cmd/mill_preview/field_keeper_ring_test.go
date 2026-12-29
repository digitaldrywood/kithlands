package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestKeeperRing(t *testing.T) {
	for branch, name := range []string{"family", "archive"} {
		t.Run(name, func(t *testing.T) {
			f, path := pilgrimWorld(t, 2048, "vara")
			p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}, path: path, bonds: branch + 1, continuous: true}
			save := func(tag string) {
				if out := os.Getenv("KITHLANDS_RING_SAVES"); out != "" {
					file := filepath.Join(out, name+"-"+tag+".json")
					if _, err := os.Stat(file); !os.IsNotExist(err) {
						t.Fatal("existing", file)
					}
					if err := f.save(file); err != nil {
						t.Fatal(err)
					}
				}
			}
			for range 600 {
				card := p.v.Council
				if card != nil && len(card.Replies) == 3 && card.Replies[1].ID == "keeper:0" {
					break
				}
				switch {
				case p.v.Combat:
					p.fight()
				case f.pending != "" || p.v.Remaining > 0:
					p.turn("")
				case p.v.Trial != nil:
					b := p.v.Trial
					p.turn(b.Serial + b.solution(b.Board)[:1])
				case card != nil && len(card.Replies) == 2 && strings.HasPrefix(card.Replies[0].ID, "pledge:"):
					p.turn("reply:" + card.Replies[branch].ID)
				case card != nil && len(card.Replies) == 3 && strings.HasPrefix(card.Replies[0].ID, "vow:"):
					p.turn("reply:" + card.Replies[f.vow(f.story("vara")).Correct].ID)
				default:
					p.turn(p.storyCommand())
				}
			}
			c := p.v.Council
			if c == nil || len(c.Replies) != 3 || chapterReply("vara", c) != "reply:homecoming:vara" {
				p.fail("no ring choice")
			}
			save("offer")
			p.turn("reply:" + c.Replies[branch+1].ID)
			p.turn("reply:" + c.Replies[2-branch].ID)
			if f.Marks[keeperVoice] != branch+1 || p.v.Council == nil || len(p.v.Council.Replies) != 1 {
				p.fail("wrong voice")
			}
			save("voice")
			p.turn("reply:homecoming:vara")
			if f.memoryBranch("vara") != branch || !f.completedOrigin("vara") {
				p.fail("wrong opening")
			}
			save("camp")
			t.Logf("home at %.1fs level %d", f.Elapsed, f.level())
			for _, chapter := range []int{branch, 2} {
				id := memoryID("vara", chapter)
				var q questDef
				for _, v := range f.openBook() {
					if v.ID == id {
						q = v
					}
				}
				if q.ID == "" {
					p.fail("missing " + id)
				}
				p.visit(q.NPC)
				p.acceptQuest(id)
				p.harvestInvestigation(q, "solo")
				p.approachQuest("use:" + q.To)
				p.visit(q.To)
				if f.hostStatus(q) != "ready" {
					p.fail("not investigated " + id)
				}
				if chapter == 2 {
					p.visit(q.NPC)
					p.tick("talk:" + id)
					save("punch")
					c := p.v.Council
					if c == nil || len(c.Replies) != 2 || f.questAction("quest:"+id) {
						p.fail("missing evidence review")
					}
					p.turn("reply:" + c.Replies[1-branch].ID)
					if f.Marks[keeperRetry] != 1 || f.Marks[keeperCut] != 0 {
						p.fail("wrong punch accepted")
					}
					p.turn("reply:" + c.Replies[branch].ID)
					if f.Marks[keeperCut] != 1 || p.v.Council == nil || len(p.v.Council.Replies) != 1 {
						p.fail("matching punch rejected")
					}
					save("strike")
				}
				p.claim(id)
				t.Logf("kept %s at %.1fs level %d low %d deaths %d", id, f.Elapsed, f.level(), p.low, p.downs)
			}
			save("paid")
			p.continuous = false
			p.checkpoint("Linn’s ring")
			f = p.f
			p.prepared = true
			p.refit()
			p.visit("hermit")
			id := memoryID("vara", 3)
			p.acceptQuest(id)
			line := f.keeperLine("vara")
			if line == nil {
				t.Fatal("missing ring on reload")
			}
			p.route("amber_gate", line.Site)
			action := "lesson:" + line.Site + ":" + id
			for _, row := range p.v.Quests {
				if row.ID == id {
					for _, choice := range row.Lessons {
						if choice.ID == action {
							p.turn(action)
						}
					}
				}
			}
			if f.Marks["lesson:"+line.Site] != 1 {
				p.fail("lesson unavailable " + action)
			}
			t.Logf("prepared %s at %.1fs L%d low %d downs %d", line.Label, f.Elapsed, f.level(), p.low, p.downs)
			save("prepared")
			testKeeperCounter(t, f, *line)

		})
	}
}

func testKeeperCounter(t *testing.T, f *fieldSession, line keeperLine) {
	t.Helper()
	e := f.foe("vault_hound")
	note := f.court.Carvings[line.Site]
	primary := ""
	for _, s := range f.rules.Skills {
		if _, ok := f.rules.BasicSkills[s.ID]; ok && f.roleIndex(s.Owner) == 0 {
			primary = s.ID
			break
		}
	}
	if primary == "" {
		t.Fatal("no starter attack")
	}
	f.Progress.HP[0] = f.member(f.Progress, 0).MaxHP - 16
	hp := f.Progress.HP[0]
	f.Cooldowns[primary] = 5
	f.carvingOpening(e, note.Cast, "miss")
	if e.RingHeard || f.Progress.HP[0] != hp || f.Cooldowns[primary] != 5 {
		t.Fatal("reward for a missed counter")
	}
	for range 2 {
		f.carvingOpening(e, note.Cast, note.Counter)
		if !e.RingHeard || f.Progress.HP[0] != hp+line.Benefit.Mend || f.Cooldowns[primary] != 5-line.Benefit.Recharge {
			t.Fatalf("unexpected ring response %t, %d HP, %.1fs", e.RingHeard, f.Progress.HP[0]-hp, 5-f.Cooldowns[primary])
		}
	}
	e.disengage()
	if e.RingHeard {
		t.Fatal("used ring carried into next attempt")
	}
}
