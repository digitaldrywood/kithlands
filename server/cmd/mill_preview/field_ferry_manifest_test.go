package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFerryManifest(t *testing.T) {
	f := fresh(t)
	d := f.story("fenn")
	m := d.Chronicle.Manifest
	pendingHomecoming(t, f, d)
	f = reloadOrders(t, f)
	use(t, f, d.stepID(homecoming))
	f.reply("reply:manifest:test")
	f.reply("reply:manifest:seal:0")
	if f.conversation().Question != m.Hint || f.completedOrigin(d.ID) {
		t.Fatal("missed the seal hint")
	}
	f.reply("reply:homecoming:fenn")
	if f.completedOrigin(d.ID) {
		t.Fatal("stale finish accepted")
	}
	f = reloadOrders(t, f)
	use(t, f, d.stepID(homecoming))
	if f.conversation().Question != m.Hint {
		t.Fatal("lost the evidence")
	}
	f.reply("reply:manifest:back")
	if chapterReply(d.ID, f.conversation()) != "reply:homecoming:fenn" {
		t.Fatal("no way out")
	}
	f.reply("reply:manifest:test")
	f.reply(fmt.Sprintf("reply:manifest:seal:%d", m.Correct))
	if f.ferryDelivery(m.Shop) != nil {
		t.Fatal("service started before finish")
	}
	f = reloadOrders(t, f)
	use(t, f, d.stepID(homecoming))
	if !strings.Contains(f.conversation().Clue, m.Routes[1].Result) {
		t.Fatal("lost decision")
	}
	f.reply("reply:homecoming:fenn")
	if !f.completedOrigin(d.ID) || f.Marks[ferryService] != 2 || !strings.Contains(f.finishedNotes(d)[len(f.finishedNotes(d))-1].Text, m.Routes[1].Benefit) {
		t.Fatal("missing service after camp return")
	}
	if f.ferryDelivery("brine_trade") != nil || f.ferryDelivery(m.Shop).Item != m.Routes[1].Item {
		t.Fatal("wrong order or vendor")
	}
	f = reloadOrders(t, f)
	f.warp(f.place(m.Shop).point)
	r := m.Routes[1]
	f.Gold = 100
	f.commerce("buy:" + m.Routes[0].Item)
	if f.Marks[ferryDay] != 0 {
		t.Fatal("unrelated purchase took the ferry gift")
	}
	for range f.freeSpaces(companyBag) {
		f.rollGear("", 1)
	}
	f.commerce("buy:" + r.Item)
	if f.count(r.Gift) != 1 || f.Marks[ferryDay] != f.provisionDay() {
		t.Fatal("equipment bag blocked provision delivery", f.Progress.Message)
	}
	f = reloadOrders(t, f)
	f.commerce("buy:" + r.Item)
	if f.count(r.Gift) != 1 {
		t.Fatal("duplicate on reload", f.Progress.Message)
	}
	f.RestMinutes += 1440
	f.commerce("buy:" + r.Item)
	if f.count(r.Gift) != 2 || f.localBid(f.material(r.Gift), m.Shop) != 0 {
		t.Fatal("daily refill or resale")
	}
	f.warp(f.place("camp").point)
	if !f.storyAction("story:fenn") {
		t.Fatal("no return")
	}
	if !f.storyAction("story:leave") || f.Marks[ferryService] != 2 || f.Marks[ferryDay] != f.provisionDay() {
		t.Fatal("lost service on replay")
	}
}

func TestFreshFerryManifest(t *testing.T) {
	if os.Getenv("KITHLANDS_FERRY_MANIFEST") != "1" {
		t.Skip("set KITHLANDS_FERRY_MANIFEST=1 to follow both shipments from creation")
	}
	for branch, job := range []string{"barrier", "spring"} {
		t.Run(job, func(t *testing.T) {
			c := ferryCheckpoint(t, filepath.Join(t.TempDir(), job+".json"))
			c.tick("create:fenn:" + job)
			f := c.f
			m := f.story("fenn").Chronicle.Manifest
			r := m.Routes[branch]
			save := func(name string) {
				if dir := os.Getenv("KITHLANDS_DRILL_SAVES"); dir != "" {
					path := filepath.Join(dir, job+"-"+name+".json")
					if _, err := os.Lstat(path); !os.IsNotExist(err) {
						t.Fatal(path)
					}
					if err := f.save(path); err != nil {
						t.Fatal(err)
					}
				}
			}
			for range 480 {
				switch {
				case c.v.Combat:
					c.fight()
				case f.pending != "" || c.v.Remaining > 0:
					c.turn("")
				case c.v.Trial != nil:
					v := c.v.Trial
					route := v.solution(v.Board)
					if route == "" || v.Guided {
						c.fail("no independent solution")
					}
					c.turn(v.Serial + route[:1])
				case c.v.Council != nil && len(c.v.Council.Replies) > 0 && c.v.Council.Replies[0].ID == "homecoming:fenn":
					if len(c.v.Council.Replies) != 3 || !strings.Contains(c.v.Council.Replies[branch].Preview, "Bram") {
						c.fail("missing shipment preview")
					}
					save("choice")
					if branch == 1 {
						c.tick("reply:manifest:test")
						save("test")
						c.tick("reply:manifest:seal:1")
						if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, r.Result) {
							c.fail("no cook")
						}
						save("sealed")
					}
					c.tick("reply:homecoming:fenn")
					if !f.completedOrigin("fenn") || f.Marks[ferryService] != branch+1 || c.downs != 0 {
						c.fail("failed to return")
					}
					c.visit(m.Shop)
					save("stall")
					j := slices.IndexFunc(c.v.Shop, func(g fieldItem) bool { return g.ID == r.Item })
					if j < 0 || !strings.Contains(c.v.Shop[j].Description, r.Benefit) {
						c.fail("missing delivery at Bram")
					}
					price := c.v.Shop[j].Value
					gold := f.Gold
					if branch == 0 {
						c.turn("buy:" + r.Item)
					} else {
						lot := c.v.Shop[j].Lot
						if lot == nil {
							c.fail("missing lot")
						}
						price *= lot.quantity
						c.turn(lot.Command)
					}
					if f.count(r.Gift) != 1 || gold-f.Gold != price {
						c.fail("missing delivery")
					}
					save("paid")
					c.turn("buy:" + r.Item)
					if f.count(r.Gift) != 1 {
						c.fail("repeated daily payoff")
					}
					t.Logf("Fenn %s at %.1fs %d encounters, low %d%%, level %d, +1 %s", job, f.Elapsed, c.kills, c.low, c.v.Level, r.Gift)
					return
				default:
					c.turn(c.storyCommand())
				}
			}
			c.fail("no manifest")
		})
	}
}

func TestFerryProvisions(t *testing.T) {
	f := fresh(t)
	for _, r := range f.story("fenn").Chronicle.Manifest.Routes {
		f.give(r.Gift, 1)
		f.Progress.HP[f.Leader] = 1
		f.Mana[f.Leader] = 0
		f.startSupply(r.Gift)
		if f.supply.Duration != 6 || f.count(r.Gift) != 0 {
			t.Fatal("missing six second dose", r.Gift)
		}
		f.advanceSupply(6)
		if f.supply.Cast != "" || r.Item == "water" && f.Mana[f.Leader] != 70 || r.Item == "ration" && f.Progress.HP[f.Leader] != 1+(f.member(f.Progress, f.Leader).MaxHP*60+50)/100 {
			t.Fatal("incorrect recovery", r.Gift, f.Progress.HP, f.Mana)
		}
	}
}
