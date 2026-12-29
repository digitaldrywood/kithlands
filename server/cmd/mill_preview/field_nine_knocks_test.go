package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func freshCable(c *campaign, aid int) {
	c.tick("create:alden:cleave")
	if c.v.Level != 1 || c.v.XP != 0 || c.f.soloID() != "alden" {
		c.fail("not a new riverfolk hero")
	}
	if aid != 0 {
		pilotBreadOrder(c, [3]int{aid, aid%3 + 1, (aid+1)%3 + 1})
	}
	for range 450 {
		switch {
		case c.v.Combat:
			c.fight()
		case c.f.pending != "" || c.v.Remaining > 0:
			c.turn("")
		case c.v.Trial != nil:
			v := c.v.Trial
			if v.Guided {
				c.fail("trial was guided")
			}
			switch v.Kind {
			case "gears":
				index := strings.IndexAny(v.Board, "123")
				c.turn(v.Serial + fmt.Sprint(index+1))
			case "signal":
				action := "3"
				if v.Needle == int(v.Goal[v.Count]-'0') {
					action = "1"
				}
				c.tick(v.Serial + action)
			default:
				c.fail("unexpected trial " + v.Kind)
			}
		case c.v.Council != nil && len(c.v.Council.Replies) > 0 && c.v.Council.Replies[0].ID == "homecoming:alden":
			if len(c.v.Council.Replies) != 2 || c.v.Council.Replies[1].ID != "nine:work" || !strings.Contains(c.v.Council.Clue, c.f.story("alden").Chronicle.Nine.Aid[aid]) {
				c.fail("missing first basket preview")
			}
			return
		default:
			c.turn(c.storyCommand())
		}
	}
	c.fail("missed Ada")
}

func pilotCable(c *campaign, aid, cargo int, save func(string)) {
	start, xp := c.f.Elapsed, c.f.Progress.XP
	save("offer")
	c.tick("reply:nine:work")
	if c.v.Council == nil || c.v.Council.Errand != nil || len(c.v.Council.Replies) != 3 {
		c.fail("no choice card")
	}
	save("choice")
	c.tick([]string{"", "reply:nine:net", "reply:nine:sieve"}[cargo])
	for leg := 0; leg < 6; leg++ {
		v := c.v.Nine
		if v == nil || v.Rescued != leg/2*3 || v.Cargo != cargo || v.Aid != aid || v.Index < 0 || c.v.Story.Beacon == nil || c.v.Story.Beacon.point != v.Stops[v.Index] {
			c.fail(fmt.Sprintf("missing brake on leg %d: %+v", leg, v))
		}
		if (v.Next >= 0) != (aid == nineLights && leg%2 == 0) {
			c.fail("wrong lantern cue")
		}
		if leg%2 == 1 && v.Duration != c.f.nineWindow(c.f.story("alden").Chronicle.Nine, aid) {
			c.fail("wrong slack")
		}
		save(fmt.Sprintf("leg%d", leg))
		if leg == 1 && aid == ninePin {
			for range 10*v.Duration + 1 {
				c.tick("")
			}
			if c.f.Marks[nineLeg] != leg || !strings.Contains(c.v.Nine.Cue, c.f.story("alden").Chronicle.Nine.Pinned) {
				c.fail("pin failed to catch the load")
			}
			save("pin")
		}
		for range 6 {
			c.tick("")
		}
		c.input(fieldCommand{Go: true, point: c.v.Story.Beacon.point})
		for k := 0; k < 100 && c.f.Marks[nineLeg] == leg; k++ {
			c.tick("")
		}
		if c.f.Marks[nineLeg] != leg+1 {
			c.fail(fmt.Sprintf("missed brake on leg %d: %+v", leg, c.v.Nine))
		}
	}
	if c.v.Nine == nil || c.v.Nine.Rescued != 9 || c.f.Progress.XP != xp || c.f.Marks[nineKept] != 0 {
		c.fail("bad cart exit")
	}
	save("nine")
	c.visit(c.f.story("alden").stepID(homecoming))
	if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, c.f.story("alden").Chronicle.Nine.Cargo[cargo-1].Result) {
		c.fail("no service instructions")
	}
	save("report")
	c.turn("reply:homecoming:alden")
	if c.v.Nine != nil || !c.f.completedOrigin("alden") || c.f.Marks[nineKept] != cargo || c.f.Marks[nineCargo] != 0 {
		c.fail("missed settlement")
	}
	c.t.Logf("first basket %d cargo %d %.1fs on cable and return, %.1fs total", aid, cargo, c.f.Elapsed-start, c.f.Elapsed)
	save("camp")
	pilotNineService(c, cargo, save)
}

func TestFreshNineKnocks(t *testing.T) {
	root := os.Getenv("KITHLANDS_NINE_SAVES")
	if root == "" {
		t.Skip("set KITHLANDS_NINE_SAVES to an empty proof directory")
	}
	for aid, name := range []string{"direct", "gull", "driftwood", "lock"} {
		t.Run(name, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(fieldShared, "")
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, low: 100, walkQuests: true, dodgeWarnings: true}
			freshCable(c, aid)
			save := func(stage string) {
				path := filepath.Join(root, name+"-"+stage+".json")
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatal(path)
				}
				if err := c.f.save(path); err != nil {
					t.Fatal(err)
				}
			}
			pilotCable(c, aid, 1+aid%2, save)
		})
	}
}

func pilotNineService(c *campaign, cargo int, save func(string)) {
	p := &pilgrimage{campaign: c, path: filepath.Join(c.t.TempDir(), "post.json")}
	p.checkpoint("Millers safe")
	f := c.f
	xp := f.Progress.XP
	c.tick("reply:homecoming:alden")
	if f.Marks[nineKept] != cargo || f.Progress.XP != xp {
		c.fail("settlement replay")
	}
	r := f.story("alden").Chronicle.Nine
	if cargo == nineNet {
		p.learnSecondary("Fishing")
		p.visit(r.Bank)
		w := f.economy.Husbandry.Waters[r.Bank]
		before := f.count("trout")
		for k := 0; k <= len(w.Pulls); k++ {
			cmd := ""
			for _, v := range c.v.Angling {
				if v.ID != r.Bank || v.Command == "" {
					continue
				}
				cmd = v.Command + lineChoice(f.Lines[r.Bank], w)
				if k == len(w.Pulls) {
					if v.First != fmt.Sprintf("Land ×%d", w.Land+1) {
						c.fail("net yield " + v.First)
					}
					save("land")
					cmd = v.Command + "a"
				}
				break
			}
			if cmd == "" {
				c.fail("no line at Crossing")
			}
			c.tick(cmd)
			c.tick(cmd)
		}
		if f.count("trout") != before+w.Land+1 {
			c.fail("incorrect net yield")
		}
	} else {
		p.learnSecondary("Cooking")
		p.visit("market")
		for i := 0; i < 3 && f.count("apple") < 3; i++ {
			c.turn("buy:apple")
		}
		p.visit("camp")
		p.turn("story:visit:alden")
		p.visit(r.Oven)
		before, craft := f.count("ration"), f.Marks["craft:ration"]
		save("cook")
		p.turn("make:ration")
		if f.count("ration") != before+2 {
			c.fail("sieve failed on a single ration")
		}
		var cmd string
		for _, v := range c.v.Recipes {
			if v.ID == r.Recipe && strings.Contains(v.Description, r.Bake) && v.Lot != nil && strings.Contains(v.Lot.Detail, "Make 4 ") {
				cmd = v.Lot.Command
			}
		}
		if cmd == "" {
			c.fail(fmt.Sprintf("no two-batch order at oven with %d apples", f.count("apple")))
		}
		c.tick(cmd)
		c.tick(cmd)
		c.tick("make:ration")
		if f.count("ration") != before+6 || f.count("apple") != 0 || f.Marks["craft:ration"] != craft+3 {
			c.fail("sieve repeated a batch")
		}
	}
	p.checkpoint("Millers at work")
	save("service")
}

func TestNineKnocksRecovery(t *testing.T) {
	f := fresh(t)
	d := f.story("alden")
	r := d.Chronicle.Nine
	pendingHomecoming(t, f, d)
	use(t, f, d.stepID(homecoming))
	act := func(action string) fieldFrame { return pulse(f, fieldCommand{Action: action}) }
	act("reply:nine:work")
	v := act("reply:nine:sieve")
	if v.Nine == nil || v.Nine.Index != 0 {
		t.Fatal("failed to start winch")
	}
	checkPrompt := func(want string) {
		t.Helper()
		for _, o := range f.frame(false).Nearby {
			if o.ID == d.stepID(homecoming) && o.Label == want {
				return
			}
		}
		t.Fatal("missing homecoming prompt", want)
	}
	checkPrompt(r.Review)
	f.warp(r.Stops[0])
	f.rider = "alden"
	for range 9 {
		v = act("")
	}
	if v.Nine == nil || !strings.Contains(v.Nine.Cue, r.Foot) || f.Marks[nineLeg] != 0 {
		t.Fatal("mounted winch")
	}
	f.rider = ""
	waitFor(t, f, func() bool { return f.Marks[nineLeg] == 1 })
	for range 10*r.Window + 15 {
		v = act("")
	}
	if v.Nine == nil || v.Nine.Index != 0 || v.Nine.Duration != 0 || !strings.Contains(v.Nine.Cue, r.Miss) {
		t.Fatalf("missed brake silently restarted %+v", v.Nine)
	}
	f.warp(r.Stops[1])
	act("")
	f.warp(r.Stops[0])
	waitFor(t, f, func() bool { return f.Marks[nineLeg] == 1 })
	f.warp(r.Stops[2])
	waitFor(t, f, func() bool { return f.Marks[nineLeg] == 2 })
	f = reloadOrders(t, f)
	v = act("")
	if v.Nine == nil || v.Nine.Rescued != 3 || v.Story.Beacon == nil || v.Story.Beacon.point != r.Stops[1] {
		t.Fatal("lost first lift")
	}
	f.storyDefeat()
	if v = act(""); v.Nine != nil || v.Story.Beacon != nil {
		t.Fatal("rescue at camp")
	}
	if v = act("story:rook"); f.soloID() != "rook" || v.Nine != nil || v.Story.Beacon != nil {
		t.Fatal("Alden overlay in Rook's story", f.soloID())
	}
	act("story:leave")
	v = act("story:alden")
	if v.Story.Beacon == nil || v.Story.Beacon.point != r.Stops[1] {
		t.Fatal("missing return marker")
	}
	use(t, f, d.stepID(homecoming))
	v = act("reply:homecoming:alden")
	if f.completedOrigin(d.ID) || v.Nine == nil {
		t.Fatal("stale reply accepted")
	}
	v = act("reply:nine:leave")
	if v.Nine != nil || v.Council == nil || chapterReply(d.ID, v.Council) != "reply:homecoming:alden" {
		t.Fatal("no default exit")
	}
	act("reply:homecoming:alden")
	if !f.completedOrigin(d.ID) || f.Marks[nineCargo] != 0 || f.Marks[nineKept] != 0 {
		t.Fatal("bad default exit")
	}
}

func TestNineKnocksLocalServices(t *testing.T) {
	f := fresh(t)
	r := f.story("alden").Chronicle.Nine
	w := f.economy.Husbandry.Waters[r.Bank]
	line := lineRun{Marks: w.Marks}
	if f.nineLand(r.Bank, line, w) != w.Land {
		t.Fatal("net on older save")
	}
	f.Marks = map[string]int{nineKept: nineNet}
	if f.nineLand("millrace", line, w) != w.Land || f.nineLand(r.Bank, lineRun{}, w) != w.Land || f.nineLand(r.Bank, line, w) != w.Land+1 {
		t.Fatal("net should require a steady line at Crossing")
	}
	f.Marks[nineKept] = nineSieve
	if f.nineLand(r.Bank, line, w) != w.Land {
		t.Fatal("sieve granted the net")
	}
	for range f.freeSpaces(companyBag) {
		f.Equipment = append(f.Equipment, fieldItem{})
	}
	for _, recipe := range f.economy.Recipes {
		if recipe.ID != r.Recipe {
			continue
		}
		f.warp(f.place("hearth").point)
		if f.cargoYield(recipe) != 1 {
			t.Fatal("sieve at camp")
		}
		f.warp(f.place(r.Oven).point)
		if f.cargoYield(recipe) != 2 {
			t.Fatal("missing sieve at Lin’s")
		}
		f.give("apple", 1)
		before := f.count("ration")
		f.commerce("make:ration")
		if f.count("ration") != before+2 || f.freeSpaces(companyBag) != 0 {
			t.Fatal("full equipment bag changed goods capacity", f.Progress.Message)
		}
		return
	}
	t.Fatal("missing ration")
}
