package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Neighbours keep a watch schedule at the first square or regional camp.
// Recollections are shared by the company. A positive number records a promise,
// its negative the corresponding keepsake once the neighbours have finished.
type streetCircle struct {
	point
	Race  string   `json:"race"`
	Hosts []string `json:"hosts"`
	Roles []string `json:"roles"`
	Begin int      `json:"begin"`
	End   int      `json:"end"`
	Title string   `json:"title"`
	Hours []struct {
		Act  string `json:"act"`
		Line string `json:"line"`
	} `json:"hours"`
	Ask     string `json:"ask"`
	Choices []struct {
		Label string `json:"label"`
		Token string `json:"token"`
		Tint  string `json:"tint"`
		Reply string `json:"reply"`
	} `json:"choices"`
}

func (f *fieldSession) readCircles(dir string) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_circles.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(raw, &f.almanac.Circles); err != nil {
		return err
	}
	if d := &f.secondToll.basin; len(d.Jobs) > 0 {
		f.almanac.Circles["basin"] = d.Circle
	}
	if d := &f.secondToll.wood; len(d.Jobs) > 0 {
		f.almanac.Circles["wood"] = d.Circle
	}
	if d := &f.secondToll.shelf; len(d.Jobs) > 0 {
		f.almanac.Circles["shelf"] = d.Circle
	}
	if len(f.almanac.Circles) != len(f.almanac.Places) {
		return fmt.Errorf("local circles do not match the almanac")
	}
	for id := range f.almanac.Places {
		c := f.almanac.Circles[id]
		if c.Title == "" || c.Ask == "" || len(c.Hosts) != 2 || len(c.Roles) != 2 ||
			len(c.Choices) != 2 || len(c.Hours) != 4 ||
			c.Begin < 0 || c.Begin > 3 || c.End < 0 || c.End > 3 || c.Begin == c.End ||
			f.hero(c.Race).ID == "" || c.dist(point{}) > 5 {
			return fmt.Errorf("invalid gathering at %s", id)
		}
		for i, a := range c.Choices {
			_, err := strconv.ParseUint(a.Tint, 16, 24)
			if err != nil || len(a.Tint) != 6 || a.Label == "" || a.Token == "" || a.Reply == "" || c.Hosts[i] == "" ||
				!slices.Contains([]string{"Miner", "Trader", "Weaver", "Warden", "Hermit", "Courier"}, c.Roles[i]) {
				return fmt.Errorf("invalid gift or host %s %d", id, i)
			}
		}
		for _, h := range c.Hours {
			if h.Line == "" || !slices.Contains([]string{"tell", "pass", "haul", "measure"}, h.Act) {
				return fmt.Errorf("invalid routine at %s", id)
			}
		}
	}
	return nil
}

func (f *fieldSession) circleAction(r skyReport, action string) {
	// Bind the reply to the open conversation. A delayed input must never
	// answer another question after a warp, fast travel or a change of watch.
	reply, ok := strings.CutPrefix(action, "circle:"+r.Place+":")
	if !ok || !r.Gather {
		return
	}
	c := f.almanac.Circles[r.Place]
	mark := f.Recollections[r.Place]
	switch {
	case mark == 0 && r.Watch == c.Begin && (reply == "1" || reply == "2"):
		if f.Recollections == nil {
			f.Recollections = make(map[string]int)
		}
		f.Recollections[r.Place] = int(reply[0] - '0')
		f.Progress.Message = c.Hosts[1] + " • Return at " + strings.ToLower(f.almanac.Watches[c.End].Name) + "."
	case mark > 0 && r.Watch == c.End && reply == "return":
		f.Recollections[r.Place] = -mark
		f.Gold += f.almanac.Reward
		f.Progress.Message = fmt.Sprintf("%s • %s • +%d gold", c.Hosts[1], c.Choices[mark-1].Token, f.almanac.Reward)
	default:
		return
	}
	f.dirty = true
}
