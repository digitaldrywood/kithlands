package main

import (
	"fmt"
	"slices"
)

const (
	bridgeAlarm = "choir:alarm"
	bridgeDry   = 1
	bridgeWet   = 2
	bridgeClear = 3
	bridgeHook  = 128
	bridgeShot  = 256
	bridgeSplit = 512
	bridgeBoth  = bridgeHook | bridgeShot
)

var bridgeCrew = [...]string{"choir_claw", "choir_shard"}

type bridgeDefense struct {
	Bind                                                                                                   float64
	Warning, Approach, Ready, Fight, Split, Hose, Fill, Dry, Failed, Second, Cleared, Hold, Chain, Slinger string
}

func bridgeBit(id string) int {
	switch id {
	case bridgeCrew[0]:
		return bridgeHook
	case bridgeCrew[1]:
		return bridgeShot
	}
	return 0
}

func (d *bridgeDefense) check(f *fieldSession) error {
	if d.Bind <= 0 || d.Bind > 5 || slices.Contains([]string{d.Warning, d.Approach, d.Ready, d.Fight, d.Split, d.Hose, d.Fill, d.Dry, d.Failed, d.Second, d.Cleared, d.Hold, d.Chain, d.Slinger}, "") {
		return fmt.Errorf("missing bridge defense instructions")
	}
	j := f.secondToll.coal.Choir.Jobs[2]
	if len(j.Steps) == 0 {
		return fmt.Errorf("missing first pipe")
	}
	at := f.place(j.Steps[0].Site)
	seen := 0
	for _, p := range f.world.Patrols {
		if bit := bridgeBit(p.ID); bit != 0 {
			if p.Level != j.Quest.Level || p.Opener == nil || !f.inChoir(p.point) || !f.mesh.clear(at.point, p.point) || at.dist(p.point)+interactionReach > pursuitRange {
				return fmt.Errorf("unreachable bridge thief %s", p.ID)
			}
			seen |= bit
		}
	}
	if seen != bridgeBoth {
		return fmt.Errorf("missing chain thieves")
	}
	return nil
}

func (f *fieldSession) bridgeThreat() bool {
	v := f.Marks[bridgeAlarm]
	return f.Marks[lampCrew] == crewBelow && (v == bridgeDry || v == bridgeWet)
}

func (f *fieldSession) bridgeCard(c *councilCard, add func(string, string)) {
	d := &f.secondToll.coal.Choir.Bridge
	c.Clue = d.Approach
	if b := f.builtAwning(); b != nil && f.Marks[awningBridge] == 0 {
		c.Clue = b.Cost
		add("bridge:awning", b.Call)
	}
	if f.Marks[grateResult] == grateWon {
		add("bridge:fight", d.Split)
	} else {
		add("bridge:fight", d.Fight)
	}
	if f.Marks[bridgeAlarm] == bridgeWet {
		add("bridge:hose", d.Hose)
	} else if f.count(f.secondToll.coal.Choir.Lamps.Inlet.Item) > 0 {
		add("bridge:fill", d.Fill)
	} else {
		c.Clue += " " + d.Dry
	}
}

func (f *fieldSession) bridgeReply(site, verb string) {
	if f.Marks[grateWave] != 0 || f.inBattle() || !f.near(f.place(site)) {
		return
	}
	d := &f.secondToll.coal.Choir
	wave := bridgeBoth
	switch verb {
	case "bridge:awning":
		if f.builtAwning() == nil || f.Marks[awningBridge] != 0 {
			return
		}
		f.questItem(awningBridge, 1)
		wave = bridgeShot
		if f.Marks[coalWater] == 2 {
			wave = bridgeHook
		}
	case "bridge:fight":
		if f.Marks[grateResult] == grateWon {
			wave = bridgeHook | bridgeSplit
		}
	case "bridge:hose":
		if f.Marks[bridgeAlarm] != bridgeWet {
			return
		}
		wave = bridgeHook
		f.Marks[bridgeAlarm] = bridgeDry
	case "bridge:fill":
		item := d.Lamps.Inlet.Item
		if f.Marks[bridgeAlarm] != bridgeDry {
			return
		}
		if _, risk := f.supplyRisk("", map[string]int{item: 1}); risk != "" || !f.take(item, 1) {
			f.Progress.Message = d.Bridge.Dry
			return
		}
		wave = bridgeHook
	default:
		return
	}
	f.Marks[grateWave] = wave
	for _, id := range bridgeCrew {
		if wave&bridgeBit(id) != 0 {
			f.callBridgeGuard(id)
			if f.Marks[awningBridge] == 1 && id == bridgeCrew[0] {
				if e := f.foe(id); e != nil {
					e.Stun = d.Bridge.Bind
				}
			}
		}
	}
	f.Progress.Message = d.Bridge.instruction(wave)
	f.dirty = true
}

func (d *bridgeDefense) instruction(wave int) string {
	if wave == bridgeShot {
		return d.Slinger
	}
	if wave&bridgeShot == 0 {
		return d.Chain
	}
	return d.Hold
}

func (f *fieldSession) callBridgeGuard(id string) {
	f.revivePatrol(id)
	if e := f.foe(id); e != nil {
		e.Muster = f.secondToll.coal.Choir.Jobs[2].Steps[0].Site
		e.Chasing = true
		f.Target = id
	}
}

func (f *fieldSession) bridgeDefeat(wave int) {
	d := &f.secondToll.coal.Choir.Bridge
	switch wave {
	case bridgeSplit:
		f.Marks[grateWave] = bridgeShot
		f.callBridgeGuard(bridgeCrew[1])
		if e := f.foe(bridgeCrew[1]); e != nil {
			e.Stun = d.Bind
		}
		f.Progress.Message = d.Second
	case 0:
		delete(f.Marks, grateWave)
		f.Marks[bridgeAlarm] = bridgeClear
		f.Progress.Message = d.Cleared
	default:
		f.Marks[grateWave] = wave
	}
}
