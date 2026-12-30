package main

import (
	"fmt"
	"os"
	"testing"
)

func (p *pilgrimage) wantAwning() bool {
	return p.roles != nil && p.roles.matched != nil && os.Getenv("KITHLANDS_AWNING") != ""
}

func pilotAwning(p *pilgrimage, q questDef, site string) {
	c := p.campaign
	f := c.f
	start, walked, kills := f.Elapsed, c.walked, c.kills
	d := &f.secondToll.coal.Sounding.Awning
	b := f.awningLine()
	if b == nil || f.Marks[awningWork] != awningPledged {
		c.fail("missing pledge")
	}
	c.visit(site)
	p.saveMintGuide("iron")
	replyPier(c, site, ":awning:start")
	coalGuide(p, q, b.Gather.Site, true)
	c.visit(b.Gather.Site)
	p.saveMintGuide("gather")
	replyPier(c, b.Gather.Site, ":awning:2:1")
	if f.Marks[coalWater] == 2 {
		coalGuide(p, q, d.Join.Site, true)
		c.visit(d.Join.Site)
		p.saveMintGuide("lap")
		replyPier(c, d.Join.Site, fmt.Sprintf(":awning:3:%d", f.awningWidth()-6))
	}
	coalGuide(p, q, site, true)
	c.visit(site)
	p.saveMintGuide("weave")
	replyPier(c, site, ":awning:finish")
	if f.Marks[awningWork] != awningBuilt || f.progress(q) != q.Goal {
		c.fail("lost spare roof")
	}
	c.t.Logf("Awning water %d in %.1fs %.1fm kills %d", f.Marks[coalWater], f.Elapsed-start, c.walked-walked, c.kills-kills)
}

func TestAwningRetry(t *testing.T) {
	dir := trialBandDir(t)
	for _, glass := range []bool{false, true} {
		t.Run(fmt.Sprint(glass), func(t *testing.T) {
			p := choirPilot(t, dir, glass)
			f := p.f
			d := &f.secondToll.coal.Sounding
			q := d.Jobs[2].Quest
			smith := d.Jobs[2].Steps[3].Site
			for i := range 2 {
				f.questItem("done:"+d.Jobs[i].Quest.ID, 1)
			}
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(q.Event, 3)
			b := f.awningLine()
			f.warpInFormation(f.place(smith).point)
			f.emberSowReply(smith, "awning:start")
			if f.Marks[awningWork] != 0 || f.progress(q) != 3 {
				t.Fatal("legacy draft skipped")
			}
			f.questItem(awningWork, awningPledged)
			p.tick("")
			pierChoice(p.campaign, smith, ":awning:start")
			trialCheckpoint(p, dir)
			f = p.f
			if f.Marks[awningWork] != awningGather {
				t.Fatal("lost work")
			}
			f.emberSowReply(b.Gather.Site, "awning:2:1")
			if f.Marks[awningWork] != awningGather {
				t.Fatal("distant pickup")
			}
			f.warpInFormation(f.place(b.Gather.Site).point)
			if glass {
				f.emberSowReply(b.Gather.Site, "awning:2:0")
				trialCheckpoint(p, dir)
				f = p.f
				if f.Marks[awningFront] != 3 {
					t.Fatal("lost tile")
				}
				f.warpInFormation(f.place(d.Awning.Join.Site).point)
				f.emberSowReply(d.Awning.Join.Site, "awning:3:0")
				if f.Marks[awningWork] != awningJoin || f.Progress.Message != d.Awning.Join.Retry {
					t.Fatal("wrong overlap accepted")
				}
				f.emberSowReply(d.Awning.Join.Site, fmt.Sprintf("awning:3:%d", f.awningWidth()-5))
				if f.Marks[awningWork] != awningReturn {
					t.Fatal("lost pair")
				}
			} else {
				f.emberSowReply(b.Gather.Site, "awning:2:0")
				if f.Marks[awningWork] != awningGather || f.Progress.Message != b.Gather.Retry {
					t.Fatal("brittle rods accepted")
				}
				f.emberSowReply(b.Gather.Site, "awning:2:1")
				f.Elapsed += float64(d.Awning.Seconds) + 1
				f.warpInFormation(f.place(smith).point)
				f.emberSowReply(smith, "awning:finish")
				if f.progress(q) != 3 || f.Progress.Message != d.Awning.Retry {
					t.Fatal("stale finish")
				}
				f.emberSowReply(smith, "awning:start")
				if f.Marks[awningWork] != awningGather {
					t.Fatal("retry locked")
				}
			}
			f.warpInFormation(f.place(smith).point)
			f.emberSowReply(smith, "3:0")
			if f.progress(q) != q.Goal || f.Marks[awningWork] != 0 || f.Marks[awningFront] != 0 || f.Marks[awningUntil] != 0 {
				t.Fatal("no ordinary exit")
			}
		})
	}
}

func TestAwningBridge(t *testing.T) {
	dir := trialBandDir(t)
	for _, glass := range []bool{false, true} {
		t.Run(fmt.Sprint(glass), func(t *testing.T) {
			p := choirPilot(t, dir, true)
			f := p.f
			d := &f.secondToll.coal.Choir
			j := d.Jobs[2]
			if !glass {
				f.Marks[coalWater] = 1
			}
			f.questItem("done:"+draftQuest, 1)
			f.questItem("done:"+j.Quest.After, 1)
			f.questItem("accepted:"+j.Quest.ID, 1)
			f.questItem(awningWork, awningBuilt)
			f.Marks[lampCrew] = crewBelow
			f.Marks[bridgeAlarm] = bridgeDry
			at := j.Steps[0].Site
			f.warpInFormation(f.place(at).point)
			p.tick("")
			pierChoice(p.campaign, at, ":bridge:awning")
			trialCheckpoint(p, dir)
			f = p.f
			expected := bridgeShot
			if glass {
				expected = bridgeHook
			}
			if glass && (f.foe(bridgeCrew[0]) == nil || f.foe(bridgeCrew[0]).Stun <= 0) {
				p.fail("missing splinter stun")
			}
			if f.Marks[grateWave] != expected || f.Marks[awningBridge] != 1 {
				p.fail("incorrect ally on reload")
			}
			p.input(fieldCommand{Go: true, point: f.place(choirReturn).point})
			for range 170 {
				p.tick("")
				if !p.v.Combat {
					break
				}
			}
			if f.Marks[grateWave] != 0 || f.Marks[awningBridge] != 0 || !f.bridgeThreat() {
				p.fail("ally lost on retreat")
			}
			f.warpInFormation(f.place(at).point)
			pilotChainThieves(p, "awning", nil)
			if f.Marks[awningBridge] != 1 || f.awningEnd() != "" {
				p.fail("premature roof claim")
			}
			f.Marks[choirRoof] = 1
			if f.awningEnd() != f.awningLine().Spent {
				p.fail("no ally outcome")
			}
			shelter := &f.secondToll.coal.Choir.Shelter
			if lead, crew, finish := f.shelterStory(); lead != shelter.Lead || crew != shelter.Crew[0] || finish != shelter.Finish[0] {
				p.fail("lost the displaced crew after using the awning")
			}
			delete(f.Marks, awningBridge)
			for i := range 2 {
				f.Marks[choirRoof] = i + 1
				if lead, crew, finish := f.shelterStory(); lead != shelter.WatchLead || crew != shelter.WatchCrew || finish != shelter.WatchFinish {
					p.fail("both roofs built but the night watch is missing")
				}
				if f.awningEnd() != f.awningLine().End[i] {
					p.fail("wrong shelter")
				}
			}
		})
	}
}
