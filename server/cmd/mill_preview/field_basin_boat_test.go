package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReedboat(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[19])
	f.rest(&f.Progress)
	f.warpInFormation(f.place(basinLaunch).point)
	f.questItem("mount:"+f.Lineup[f.Leader], 1)
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100}
	mount := "mount:ride:" + f.Lineup[f.Leader]
	c.turn(mount)
	if f.rider == "" {
		t.Fatal("no ride on dry ground", c.v.Message)
	}
	for i := 0; i < 10 && !c.v.Basin.Boating; i++ {
		c.input(fieldCommand{DZ: 1})
	}
	if !c.v.Basin.Boating || f.rider != "" {
		t.Fatal("failed to board from horseback")
	}
	c.turn(mount)
	if f.rider != "" || c.v.Mount.RideBlocked != f.secondToll.basin.Boat.Ride {
		t.Fatal("rode on raft")
	}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "raft.json"), trialDir: dir}
	trialCheckpoint(p, dir)
	if !c.v.Basin.Boating || c.v.Basin.Passenger != 0 || c.v.Basin.Rescued != 0 {
		c.fail("lost empty raft")
	}
	for _, site := range []string{basinPrefix + "westfloat", basinPrefix + "eastfloat", basinLaunch} {
		boatTravel(c, c.f.place(site).point)
	}
	if c.v.Basin.Boating || len(c.f.path) != 0 {
		c.fail("raft on land")
	}
	c.turn(mount)
	if c.f.rider == "" {
		c.fail("cannot remount after landing")
	}
}

func boatTravel(c *campaign, dest point) {
	c.input(fieldCommand{Go: true, point: dest})
	for k := 0; k < 1000 && len(c.f.path) > 0; k++ {
		if c.v.Basin.Boating {
			for j := 0; j < c.f.Progress.Size; j++ {
				if c.f.Members[j].dist(c.f.anchor()) > 1.5 || !c.f.onReedboat(c.f.Members[j]) {
					c.fail("companion off raft")
				}
			}
		}
		c.tick("")
	}
	host := c.f.hostAt(dest)
	near := c.f.anchor().dist(dest) < .6 || host.ID != "" && c.f.near(host)
	if !near || len(c.f.path) > 0 {
		c.fail(fmt.Sprintf("blocked channel %v from %v", dest, c.f.anchor()))
	}
}

func pilotBoat(p *pilgrimage, dir, label string, i, n, side int, s riverStep, press func(int)) {
	c := p.campaign
	family := side + 1
	if i == basinRelief {
		family = 3 - family
	}
	fixture := func(tag string) {
		if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" {
			path := filepath.Join(root, fmt.Sprintf("%s%s%d.json", label, tag, family))
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				c.t.Fatal("expected unused path", path)
			}
			if err := c.f.save(path); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	switch n {
	case 0:
		if i == basinBoat {
			press(side)
		} else {
			press(0)
		}
		trialCheckpoint(p, dir)
		if !c.v.Basin.Boating || c.v.Basin.Passenger != 0 || c.f.Marks[basinFamily] != family {
			c.fail("wrong crossing")
		}
		fixture("raft")
		for range 4 {
			c.input(fieldCommand{DZ: 1})
		}
	case 1:
		c.visit(s.Site)
		fixture("float")
		press(1 - s.Correct)
		if c.v.Basin.Passenger != 0 {
			c.fail("unsafe boarding")
		}
		press(s.Correct)
		if c.v.Basin.Passenger != family {
			c.fail("missing passenger")
		}
		inlet := c.f.secondToll.basin.Basin.Ferry[1].point
		halfway := c.f.place(s.Site).point
		halfway.X = (inlet.X + halfway.X) / 2
		if family == 1 {
			halfway.Z += 2.5
		} else {
			halfway.Z -= 2.5
		}
		boatTravel(c, halfway)
		trialCheckpoint(p, dir)
		if !c.v.Basin.Boating || c.v.Basin.Passenger != family {
			c.fail("passenger lost on reload")
		}
		fixture("passenger")
	case 2:
		press(0)
		trialCheckpoint(p, dir)
		saved := family
		if i == basinRelief {
			saved = 3
		}
		if c.v.Basin.Rescued != saved || c.v.Basin.Passenger != 0 || c.v.Basin.Boating || len(c.f.path) != 0 {
			c.fail("bad landing")
		}
		fixture("ashore")
	}
}
